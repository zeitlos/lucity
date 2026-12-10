// Package releases converges every tenant environment's namespace
// scaffolding and Helm release: the embedded chart version, the placement of
// the workspace's plan, and whether billing standing or an abuse flag
// suspends the workspace. It also upgrades every workspace release to the
// embedded chart version.
package releases

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/zeitlos/lucity/pkg/billing"
	"github.com/zeitlos/lucity/pkg/deployer"
	"github.com/zeitlos/lucity/pkg/deployer/values"
	"github.com/zeitlos/lucity/pkg/environment"
	"github.com/zeitlos/lucity/pkg/logto"
	"github.com/zeitlos/lucity/pkg/metrics"
	"github.com/zeitlos/lucity/pkg/platform"
	"github.com/zeitlos/lucity/services/stagehand/workspaces"
)

const (
	customerKey  = "stripeCustomerId"
	suspendedKey = "suspended"
	abuseKey     = "abuse"

	maxNewSuspensions = 50
)

type Worker struct {
	environment  environment.Interface
	environments deployer.EnvironmentClient
	workspaces   deployer.WorkspaceClient
	directory    *workspaces.Directory
	billing      *billing.Client
	defaults     values.Placement
	paid         values.Placement
	interval     time.Duration
	dryRun       bool

	loops            *metrics.Loops
	workspaceCount   *prometheus.GaugeVec
	environmentCount prometheus.Gauge
	applyFailures    prometheus.Gauge
}

type verdict struct {
	plan      string
	paid      bool
	judged    bool
	suspended bool
	reason    string
}

// New returns a worker that converges environments every interval. With a
// nil billing client every environment gets the default placement and only
// the abuse flag suspends. With nil workspace releases, they are left alone.
func New(environment environment.Interface, environments deployer.EnvironmentClient, workspaceReleases deployer.WorkspaceClient, directory *workspaces.Directory, billing *billing.Client, defaults, paid values.Placement, interval time.Duration, dryRun bool, loops *metrics.Loops, registry prometheus.Registerer) *Worker {
	w := &Worker{
		environment:  environment,
		environments: environments,
		workspaces:   workspaceReleases,
		directory:    directory,
		billing:      billing,
		defaults:     defaults,
		paid:         paid,
		interval:     interval,
		dryRun:       dryRun,
		loops:        loops,
		workspaceCount: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "lucity_workspaces",
			Help: "Workspaces by plan and billing standing.",
		}, []string{"plan", "standing"}),
		environmentCount: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "lucity_environments",
			Help: "Environments of known workspaces.",
		}),
		applyFailures: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "lucity_release_apply_failures",
			Help: "Environments whose release failed to read or apply in the last pass.",
		}),
	}

	registry.MustRegister(w.workspaceCount, w.environmentCount, w.applyFailures)

	return w
}

func (w *Worker) Run(ctx context.Context) {
	for {
		start := time.Now()
		err := w.reconcile(ctx)
		w.loops.Observe("releases", start, err)

		if err != nil && ctx.Err() == nil {
			slog.Error("release pass skipped", "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(w.interval):
		}
	}
}

func (w *Worker) reconcile(ctx context.Context) error {
	organizations, err := w.directory.Organizations(ctx)

	if err != nil {
		return err
	}

	verdicts, placementFrozen := w.verdicts(ctx, organizations)
	suspend, resume := changes(organizations, verdicts)

	if !placementFrozen {
		w.count(organizations, verdicts)
	}

	w.mark(ctx, suspend, verdicts, true)

	environments, err := w.directory.Environments(ctx)

	if err != nil {
		return err
	}

	w.environmentCount.Set(float64(len(environments)))

	desired := func(id platform.EnvironmentID, current deployer.EnvironmentState) deployer.EnvironmentState {
		verdict := verdicts[id.Workspace]
		state := current

		if !placementFrozen {
			state.Placement = w.defaults

			if verdict.paid {
				state.Placement = w.paid
			}
		}

		if verdict.judged {
			state.Suspended = verdict.suspended
		}

		return state
	}

	applied, planned, failed := 0, 0, 0
	done := map[platform.EnvironmentID]bool{}

	for _, environment := range environments {
		if err := ctx.Err(); err != nil {
			return err
		}

		verdict := verdicts[environment.ID.Workspace]

		if !verdict.judged {
			continue
		}

		current, err := w.environments.State(ctx, environment.ID)

		if err != nil || current == nil || current.Suspended == verdict.suspended {
			continue
		}

		outdated, err := w.environments.Outdated(ctx, environment.ID)

		if err != nil {
			continue
		}

		done[environment.ID] = true

		if err := w.apply(ctx, environment.ID, verdict, *current, desired(environment.ID, *current), outdated); err != nil {
			failed++
		} else if w.dryRun {
			planned++
		} else {
			applied++
		}
	}

	w.mark(ctx, resume, verdicts, false)

	for _, environment := range environments {
		if err := ctx.Err(); err != nil {
			return err
		}

		id := environment.ID

		if err := w.environment.Ensure(ctx, id); err != nil {
			slog.Warn("release: failed to ensure scaffolding", "environment", id, "error", err)
		}

		if done[id] {
			continue
		}

		current, err := w.environments.State(ctx, id)

		if err != nil {
			slog.Warn("release: failed to read release", "environment", id, "error", err)
			failed++
			continue
		}

		if current == nil {
			continue
		}

		outdated, err := w.environments.Outdated(ctx, id)

		if err != nil {
			slog.Warn("release: failed to read chart version", "environment", id, "error", err)
			failed++
			continue
		}

		state := desired(id, *current)

		if !outdated && state.Placement.Equal(current.Placement) && state.Suspended == current.Suspended {
			continue
		}

		if err := w.apply(ctx, id, verdicts[id.Workspace], *current, state, outdated); err != nil {
			failed++
		} else if w.dryRun {
			planned++
		} else {
			applied++
		}
	}

	w.applyFailures.Set(float64(failed))

	upgraded := w.upgradeWorkspaces(ctx)

	if applied > 0 || planned > 0 || failed > 0 || upgraded > 0 || len(suspend) > 0 || len(resume) > 0 {
		slog.Info("release pass done", "applied", applied, "planned", planned, "failed", failed, "workspaces", upgraded, "suspended", len(suspend), "resumed", len(resume))
	}

	return nil
}

func (w *Worker) upgradeWorkspaces(ctx context.Context) int {
	if w.workspaces == nil {
		return 0
	}

	names, err := w.workspaces.Workspaces(ctx)

	if err != nil {
		slog.Warn("release: failed to list workspace releases", "error", err)
		return 0
	}

	upgraded := 0

	for _, name := range names {
		if ctx.Err() != nil {
			return upgraded
		}

		outdated, err := w.workspaces.Outdated(ctx, name)

		if err != nil {
			slog.Warn("release: failed to read workspace chart version", "workspace", name, "error", err)
			continue
		}

		if !outdated {
			continue
		}

		if w.dryRun {
			slog.Info("release: would upgrade workspace", "workspace", name)
			continue
		}

		if err := w.workspaces.Upgrade(ctx, name); err != nil {
			slog.Warn("release: failed to upgrade workspace", "workspace", name, "error", err)
			continue
		}

		slog.Info("release: upgraded workspace", "workspace", name)
		upgraded++
	}

	return upgraded
}

func (w *Worker) apply(ctx context.Context, id platform.EnvironmentID, verdict verdict, current, desired deployer.EnvironmentState, outdated bool) error {
	log := slog.With("environment", id, "paid", verdict.paid, "outdated", outdated, "move", !current.Placement.Equal(desired.Placement), "suspended", desired.Suspended)

	if w.dryRun {
		log.Info("release: would apply")
		return nil
	}

	revision, err := w.environments.SetState(ctx, id, desired)

	if err != nil {
		log.Warn("release: failed to apply", "error", err)
		return err
	}

	log.Info("release: applied", "revision", revision)

	return nil
}

func (w *Worker) verdicts(ctx context.Context, organizations []logto.Organization) (map[string]verdict, bool) {
	verdicts := make(map[string]verdict, len(organizations))

	for _, organization := range organizations {
		if abuse, _ := organization.CustomData[abuseKey].(bool); abuse {
			verdicts[organization.Name] = verdict{judged: true, suspended: true, reason: "abuse"}
		}
	}

	if w.billing == nil {
		return verdicts, false
	}

	subscriptions, err := w.billing.Subscriptions(ctx)

	if err != nil {
		slog.Error("placement and suspension frozen for this pass", "error", fmt.Errorf("read subscriptions: %w", err))
		return verdicts, true
	}

	paid := 0

	for _, organization := range organizations {
		customer, _ := organization.CustomData[customerKey].(string)
		subscription := subscriptions[customer]

		if customer == "" || subscription == nil {
			continue
		}

		verdict := verdicts[organization.Name]
		verdict.plan = planLabel(w.billing.Plan(subscription))

		if w.billing.Paid(subscription) {
			verdict.paid = true
			paid++

			if verdict.reason == "abuse" {
				verdict.judged = false
				verdict.suspended = false
				verdict.reason = ""
			}
		}

		verdicts[organization.Name] = verdict
	}

	if paid == 0 {
		slog.Error("placement and suspension frozen for this pass", "error", errors.New("no workspace has a paid plan, check the plan price IDs"))
		return abuseOnly(verdicts), true
	}

	methods, err := w.billing.PaymentMethods(ctx)

	if err != nil {
		slog.Error("suspension frozen for this pass", "error", fmt.Errorf("read payment methods: %w", err))
		return verdicts, false
	}

	now := time.Now()
	newlySuspended := 0

	for _, organization := range organizations {
		verdict := verdicts[organization.Name]

		if verdict.reason == "abuse" {
			continue
		}

		customer, _ := organization.CustomData[customerKey].(string)
		subscription := subscriptions[customer]

		switch {
		case customer == "":
			verdict.reason = "no customer"
		case subscription == nil:
			verdict.reason = "no subscription"
		default:
			standing := w.billing.Standing(subscription, methods[customer], now)
			verdict.judged = true
			verdict.suspended = !standing.Good
			verdict.reason = standing.Reason

			if flagged, _ := organization.CustomData[suspendedKey].(bool); verdict.suspended && !flagged {
				newlySuspended++
			}
		}

		verdicts[organization.Name] = verdict
	}

	if newlySuspended > maxNewSuspensions {
		slog.Error("suspension frozen for this pass", "error", fmt.Errorf("%d workspaces would be newly suspended, more than %d", newlySuspended, maxNewSuspensions))
		return abuseOnly(verdicts), false
	}

	return verdicts, false
}

func abuseOnly(verdicts map[string]verdict) map[string]verdict {
	for name, current := range verdicts {
		if current.reason != "abuse" {
			verdicts[name] = verdict{plan: current.plan, paid: current.paid}
		}
	}

	return verdicts
}

func changes(organizations []logto.Organization, verdicts map[string]verdict) (suspend, resume []logto.Organization) {
	for _, organization := range organizations {
		verdict := verdicts[organization.Name]

		if !verdict.judged {
			continue
		}

		flagged, _ := organization.CustomData[suspendedKey].(bool)

		switch {
		case verdict.suspended && !flagged:
			suspend = append(suspend, organization)
		case !verdict.suspended && flagged:
			resume = append(resume, organization)
		}
	}

	return suspend, resume
}

func (w *Worker) mark(ctx context.Context, organizations []logto.Organization, verdicts map[string]verdict, suspended bool) {
	for _, organization := range organizations {
		if w.dryRun {
			slog.Info("suspension: would mark", "workspace", organization.Name, "suspended", suspended, "reason", verdicts[organization.Name].reason)
			continue
		}

		if err := w.directory.MarkSuspended(ctx, organization, suspended); err != nil {
			slog.Warn("suspension: failed to mark workspace", "workspace", organization.Name, "suspended", suspended, "error", err)
			continue
		}

		slog.Info("suspension: workspace marked", "workspace", organization.Name, "suspended", suspended, "reason", verdicts[organization.Name].reason)
	}
}

func (w *Worker) count(organizations []logto.Organization, verdicts map[string]verdict) {
	counts := map[[2]string]int{}

	for _, organization := range organizations {
		verdict := verdicts[organization.Name]
		plan, standing := verdict.plan, "good"

		if plan == "" {
			plan = "none"
		}

		switch {
		case verdict.reason == "abuse":
			standing = "abuse"
		case verdict.suspended:
			standing = "billing"
		}

		counts[[2]string{plan, standing}]++
	}

	w.workspaceCount.Reset()

	for key, count := range counts {
		w.workspaceCount.WithLabelValues(key[0], key[1]).Set(float64(count))
	}
}

func planLabel(plan billing.Plan) string {
	if plan == billing.PlanNone {
		return "trial"
	}

	return string(plan)
}
