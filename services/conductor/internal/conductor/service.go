package conductor

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	containername "github.com/google/go-containerregistry/pkg/name"
	gh "github.com/google/go-github/v92/github"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/zeitlos/lucity/pkg/auth"
	"github.com/zeitlos/lucity/pkg/deployer"
	ghpkg "github.com/zeitlos/lucity/pkg/github"
	"github.com/zeitlos/lucity/pkg/imageref"
	"github.com/zeitlos/lucity/pkg/platform"
	"github.com/zeitlos/lucity/pkg/resources"
	"github.com/zeitlos/lucity/pkg/tenant"
	"github.com/zeitlos/lucity/pkg/usererror"
	"github.com/zeitlos/lucity/services/conductor/internal/buildjob"
	"github.com/zeitlos/lucity/services/conductor/internal/metrics"
	"github.com/zeitlos/lucity/services/conductor/internal/planner"
)

var (
	minServiceCPU        = resource.MustParse("250m")
	minServiceMemory     = resource.MustParse("256Mi")
	defaultServiceCPU    = resources.DefaultCPULimit
	defaultServiceMemory = resources.DefaultMemoryLimit
)

func (c *Client) ServiceUsage(ctx context.Context, id platform.ServiceID, kinds []metrics.Kind, window metrics.Window, perReplica bool) ([]metrics.Series, error) {
	return c.metrics.ServiceUsage(ctx, id.Namespace(), id.Name, kinds, window, perReplica)
}

func randCrockford32(n int) string {
	const alphabet = "0123456789abcdefghjkmnpqrstvwxyz"

	b := make([]byte, n)
	_, _ = rand.Read(b)

	for i, v := range b {
		b[i] = alphabet[v&31]
	}

	return string(b)
}

type ServiceID = platform.ServiceID
type DeploymentID = platform.DeploymentID
type Service = platform.Service
type Plan = planner.Plan

const defaultAutoDeployEnvironment = "development"

func (c *Client) Services(ctx context.Context, environmentID EnvironmentID) ([]Service, error) {
	cached, err := c.cachedPlatform.Services(ctx, environmentID)

	if err != nil {
		return nil, err
	}

	services := slices.Clone(cached)

	for i := range services {
		c.settleFirstBuildStatus(ctx, &services[i])
	}

	return services, nil
}

func (c *Client) Service(ctx context.Context, id ServiceID) (*Service, error) {
	service, err := c.platform.Service(ctx, id)

	if err != nil {
		return nil, err
	}

	c.settleFirstBuildStatus(ctx, service)

	return service, nil
}

func (c *Client) settleFirstBuildStatus(ctx context.Context, service *Service) {
	if service.Status != platform.ServiceBuilding || service.SourceURL == "" {
		return
	}

	builds, err := c.buildjob.List(ctx, service.ID)

	if err != nil {
		slog.WarnContext(ctx, "first build lookup failed", "service", service.ID, "error", err)
		return
	}

	var newest *Build

	for i := range builds {
		if newest == nil || builds[i].CreatedAt.After(newest.CreatedAt) {
			newest = &builds[i]
		}
	}

	if newest != nil && (newest.Status == buildjob.StatusFailed || newest.Status == buildjob.StatusCancelled) {
		service.Status = platform.ServiceFailed
	}
}

const (
	detectionTimeout  = 45 * time.Second
	maxDetectionBytes = 500 << 20
)

func (c *Client) DetectServices(ctx context.Context, repositoryURL, contextPath string) ([]Plan, error) {
	workspace, err := tenant.FromContext(ctx)

	if err != nil {
		return nil, usererror.New("workspace not specified")
	}

	if _, running := c.detections.LoadOrStore(workspace, struct{}{}); running {
		return nil, usererror.New("already inspecting a repository for this workspace; try again in a moment")
	}

	defer c.detections.Delete(workspace)

	ctx, cancel := context.WithTimeout(ctx, detectionTimeout)
	defer cancel()

	repository, err := repositoryFromURL(repositoryURL)

	if err != nil {
		return nil, err
	}

	installationID, err := c.authorizeRepository(ctx, repository)

	if err != nil {
		return nil, err
	}

	sourceURL, err := c.resolveRepositoryURL(ctx, installationID, repository)

	if err != nil {
		return nil, err
	}

	commit, err := c.source.Commit(ctx, sourceURL, "")

	if err != nil {
		return nil, err
	}

	size, err := c.source.TreeSize(ctx, sourceURL, commit.SHA)

	if errors.Is(err, ghpkg.ErrTreeTruncated) {
		return nil, usererror.New("this repository has too many files to inspect")
	}

	if err != nil {
		return nil, err
	}

	if size > maxDetectionBytes {
		return nil, usererror.New("this repository is larger than 500 MiB, too large to inspect; add its services one by one instead")
	}

	token, err := c.source.Token(ctx, sourceURL)

	if err != nil {
		return nil, err
	}

	services, err := c.planner.Plan(ctx, sourceURL, commit.SHA, token, contextPath)

	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, usererror.New("inspecting this repository took too long; add its services one by one instead")
	}

	return services, err
}

func (c *Client) RepositoryBranches(ctx context.Context, repositoryURL string) ([]string, error) {
	repository, err := repositoryFromURL(repositoryURL)

	if err != nil {
		return nil, err
	}

	if _, err := c.authorizeRepository(ctx, repository); err != nil {
		return nil, err
	}

	return c.source.Branches(ctx, repositoryURL)
}

func repositoryFromURL(repositoryURL string) (string, error) {
	parsed, err := url.Parse(repositoryURL)

	if err != nil {
		return "", fmt.Errorf("parse repository url %q: %w", repositoryURL, err)
	}

	return strings.TrimSuffix(strings.Trim(parsed.Path, "/"), ".git"), nil
}

func (c *Client) AddService(ctx context.Context, environmentID platform.EnvironmentID, id, name, repository, contextPath string, externalImage string, variables map[string]string, refs map[string]platform.VariableID, cpu, memory string, user *int64) (*Service, error) {
	if cpu == "" {
		cpu = defaultServiceCPU.String()
	}

	if memory == "" {
		memory = defaultServiceMemory.String()
	}

	capabilities, err := c.Capabilities(ctx, environmentID.Workspace)

	if err != nil {
		return nil, err
	}

	if err := capabilities.Services.allow("Creating a service"); err != nil {
		return nil, err
	}

	resources, err := validateResources(cpu, memory, capabilities.Services.CPU, capabilities.Services.Memory, nil)

	if err != nil {
		return nil, err
	}

	workspace := environmentID.Workspace
	projectID := environmentID.Project

	if _, err := c.platform.Environment(ctx, environmentID); err != nil {
		return nil, err
	}

	if name == "" && repository != "" {
		name = strings.TrimSuffix(repository[strings.LastIndex(repository, "/")+1:], ".git")
	}

	if name == "" && externalImage != "" {
		name = deriveServiceName(externalImage)
	}

	id, err = c.newResourceID(ctx, environmentID, id, name, "service")

	if err != nil {
		return nil, err
	}

	serviceID := platform.ServiceID{
		Workspace:   workspace,
		Project:     projectID,
		Environment: environmentID.Name,
		Name:        id,
	}

	specRefs, err := c.variableRefs(ctx, serviceID, refs)

	if err != nil {
		return nil, err
	}

	spec := deployer.ServiceSpec{
		DisplayName: name,
		ContextPath: contextPath,
		Env:         variables,
		Refs:        specRefs,
		Resources:   resources,
	}

	if repository != "" {
		if err := c.checkQueue(ctx, workspace); err != nil {
			return nil, err
		}

		spec.Port = 8080
		spec.AutoDeploy = environmentID.Name == defaultAutoDeployEnvironment

		installationID, err := c.authorizeRepository(ctx, repository)

		if err != nil {
			return nil, err
		}

		spec.GitHubInstallationID = installationID
		spec.SourceURL, err = c.resolveRepositoryURL(ctx, installationID, repository)

		if err != nil {
			return nil, err
		}

		spec.Image = c.config.RegistryPullURL + "/" + serviceID.ImageRepository()
	} else if externalImage != "" {
		if _, err := containername.ParseReference(externalImage); err != nil {
			return nil, usererror.Errorf("invalid image reference %q: %v", externalImage, err)
		}

		if err := imageref.Validate(externalImage, workspace, c.config.RegistryPullURL); err != nil {
			return nil, usererror.New(err.Error())
		}

		spec.Image = ensureImageTag(externalImage)
		spec.Port = c.imageExposedPort(ctx, spec.Image)
	} else {
		return nil, usererror.New("either repository or external image must be set to create a new service")
	}

	if user != nil {
		if repository != "" {
			return nil, usererror.New("user can only be set on image-based services, not repository-built ones")
		}

		spec.SecurityContext = securityContextFor(user)
	}

	if _, err := c.deployer.Services().Create(ctx, environmentID, id, spec); err != nil {
		return nil, fmt.Errorf("create service: %w", err)
	}

	service := &platform.Service{
		ID:          serviceID,
		Name:        name,
		Status:      platform.ServiceDeploying,
		Port:        spec.Port,
		SourceURL:   spec.SourceURL,
		ContextPath: spec.ContextPath,
		Resources:   platform.Resources{CPU: resources.CPU, Memory: resources.Memory},
	}

	if spec.SourceURL != "" {
		service.Status = platform.ServiceBuilding

		commit, err := c.source.Commit(ctx, spec.SourceURL, "")

		if err != nil {
			slog.Warn("initial commit lookup failed", "project", projectID, "service", id, "error", err)
			return service, nil
		}

		token, err := c.source.Token(ctx, spec.SourceURL)

		if err != nil {
			slog.Warn("source token mint failed", "project", projectID, "service", id, "error", err)
			return service, nil
		}

		claims, _ := auth.FromContext(ctx)
		release := deployer.NewRelease(deployer.TriggerManual, actorFromClaims(claims))

		imageName := serviceID.ImageRepository()

		build, err := c.buildjob.Start(ctx, buildjob.StartOptions{
			Service:          serviceID,
			RepoURL:          spec.SourceURL,
			Commit:           commit.SHA,
			CommitMessage:    commit.Message,
			ContextPath:      contextPath,
			TargetImageNames: []string{imageName},
			Token:            token,
			BuildVars:        variables,
			ReleaseID:        release.ID,
		})

		if err != nil {
			slog.Warn("initial build start failed", "project", projectID, "service", id, "error", err)
			return service, nil
		}

		if _, err := c.startDeploy(ctx, service.ID, build.ID.Name, commit.Message, release); err != nil {
			slog.Warn("initial deploy start failed", "project", projectID, "service", id, "error", err)
		}

		c.startScan(ctx, service.ID, build.ID.Name, spec.SourceURL, commit.SHA, token, release.ID)
	}

	return service, nil
}

func (c *Client) RemoveService(ctx context.Context, svc platform.ServiceID) (bool, error) {
	service, err := c.platform.Service(ctx, svc)

	if err != nil {
		slog.WarnContext(ctx, "remove service: endpoints unavailable, edge hostnames stay registered", "service", svc, "error", err)
	}

	if err := c.deployer.Services().Delete(ctx, svc); err != nil {
		return false, fmt.Errorf("delete service: %w", err)
	}

	if service != nil {
		for _, endpoint := range service.Endpoints {
			c.domains.Unregister(ctx, svc.Workspace, endpoint.Host)
		}
	}

	return true, nil
}

func (c *Client) SetCustomStartCommand(ctx context.Context, svc platform.ServiceID, command string) (*Service, error) {
	if _, err := c.deployer.Services().SetCommand(ctx, svc, command); err != nil {
		return nil, fmt.Errorf("set command: %w", err)
	}

	return c.Service(ctx, svc)
}

func (c *Client) SetServicePort(ctx context.Context, svc platform.ServiceID, port int) (*Service, error) {
	if _, err := c.deployer.Services().SetPort(ctx, svc, port); err != nil {
		return nil, fmt.Errorf("set port: %w", err)
	}

	return c.Service(ctx, svc)
}

func (c *Client) SetServiceBranch(ctx context.Context, svc platform.ServiceID, branch string) (*Service, error) {
	if _, err := c.deployer.Services().SetBranch(ctx, svc, branch); err != nil {
		return nil, fmt.Errorf("set branch: %w", err)
	}

	return c.Service(ctx, svc)
}

func (c *Client) SetServiceContextPath(ctx context.Context, svc platform.ServiceID, contextPath string) (*Service, error) {
	current, err := c.platform.Service(ctx, svc)

	if err != nil {
		return nil, err
	}

	if current.SourceURL == "" {
		return nil, usererror.New("only a service built from a repository has a build directory")
	}

	if _, err := c.deployer.Services().SetContextPath(ctx, svc, contextPath); err != nil {
		return nil, fmt.Errorf("set context path: %w", err)
	}

	return c.Service(ctx, svc)
}

func (c *Client) RestartService(ctx context.Context, svc platform.ServiceID) (*Service, error) {
	if _, err := c.deployer.Services().Restart(ctx, svc); err != nil {
		return nil, fmt.Errorf("restart service: %w", err)
	}

	return c.Service(ctx, svc)
}

func (c *Client) SetAutoDeploy(ctx context.Context, svc platform.ServiceID, enabled bool) (*Service, error) {
	if _, err := c.deployer.Services().SetAutoDeploy(ctx, svc, enabled); err != nil {
		return nil, fmt.Errorf("set autodeploy: %w", err)
	}

	return c.Service(ctx, svc)
}

func (c *Client) SetCIDeploy(ctx context.Context, svc platform.ServiceID, enabled bool) (*Service, error) {
	if _, err := c.deployer.Services().SetCIDeploy(ctx, svc, enabled); err != nil {
		return nil, fmt.Errorf("set ci-deploy: %w", err)
	}

	return c.Service(ctx, svc)
}

func (c *Client) SetServiceResources(ctx context.Context, service platform.ServiceID, cpu, memory string) (*Service, error) {
	capabilities, err := c.Capabilities(ctx, service.Workspace)

	if err != nil {
		return nil, err
	}

	current, err := c.platform.Service(ctx, service)

	if err != nil {
		return nil, err
	}

	spec, err := validateResources(cpu, memory, capabilities.Services.CPU, capabilities.Services.Memory, &current.Resources)

	if err != nil {
		return nil, err
	}

	if _, err := c.deployer.Services().SetResources(ctx, service, spec); err != nil {
		return nil, fmt.Errorf("set resources: %w", err)
	}

	return c.Service(ctx, service)
}

// SetServiceUser sets the run-as user id for an image-based service. The same id
// becomes the run-as group and the owner of mounted volumes. A nil id clears the
// setting. It is rejected for source-built services, whose runtime user is
// managed by the build.
func (c *Client) SetServiceUser(ctx context.Context, serviceID platform.ServiceID, user *int64) (*Service, error) {
	service, err := c.Service(ctx, serviceID)

	if err != nil {
		return nil, err
	}

	if service.SourceURL != "" {
		return nil, usererror.New("user can only be set on image-based services, not repository-built ones")
	}

	if _, err := c.deployer.Services().SetSecurityContext(ctx, serviceID, securityContextFor(user)); err != nil {
		return nil, fmt.Errorf("set security context: %w", err)
	}

	return c.Service(ctx, serviceID)
}

// securityContextFor derives the pod security context from a single user id.
// Images conventionally give a user a matching group, so the id serves as
// runAsUser, runAsGroup, and the fsGroup owning mounted volumes.
func securityContextFor(user *int64) deployer.SecurityContext {
	return deployer.SecurityContext{
		RunAsUser:  user,
		RunAsGroup: user,
		FsGroup:    user,
	}
}

func (c *Client) Rollback(ctx context.Context, deploymentID DeploymentID) (bool, error) {
	deployment, err := c.platform.Deployment(ctx, deploymentID)

	if err != nil {
		return false, fmt.Errorf("read deployment: %w", err)
	}

	serviceID := platform.ServiceID{
		Workspace:   deploymentID.Workspace,
		Project:     deploymentID.Project,
		Environment: deploymentID.Environment,
		Name:        deploymentID.Service,
	}

	provenance := deployer.ImageProvenance{
		Commit:        deployment.Commit,
		CommitMessage: deployment.CommitMessage,
		ContextPath:   deployment.ContextPath,
		BuildID:       deployment.BuildID,
	}

	claims, _ := auth.FromContext(ctx)
	release := deployer.NewRelease(deployer.TriggerRollback, actorFromClaims(claims))

	if _, err := c.deployer.Services().SetImage(ctx, serviceID, deployment.Image, provenance, release); err != nil {
		return false, fmt.Errorf("rollback set image: %w", err)
	}

	return true, nil
}

func (c *Client) GenerateDomain(ctx context.Context, serviceID platform.ServiceID) (*Service, error) {
	hostname := fmt.Sprintf("%s-%s-%s.%s",
		serviceID.Name,
		serviceID.Environment,
		randCrockford32(5),
		c.config.WorkloadDomain,
	)

	if _, err := c.deployer.Services().AddDomain(ctx, serviceID, hostname, deployer.DomainOptions{}); err != nil {
		return nil, fmt.Errorf("add platform domain: %w", err)
	}

	if _, err := c.deployer.Services().AttachDomain(ctx, serviceID, hostname, true); err != nil {
		return nil, fmt.Errorf("verify platform domain: %w", err)
	}

	c.domains.Register(ctx, serviceID, hostname)

	return c.Service(ctx, serviceID)
}

func (c *Client) AddCustomDomain(ctx context.Context, serviceID platform.ServiceID, hostname, redirectTo string) (*Service, error) {
	hostname = strings.ToLower(hostname)
	redirectTo = strings.ToLower(redirectTo)

	if err := validateHostname(hostname); err != nil {
		return nil, usererror.Errorf("invalid hostname: %v", err)
	}

	if c.hostname.IsPlatform(hostname) || c.hostname.IsInternal(hostname) {
		return nil, usererror.New("invalid domain")
	}

	if redirectTo != "" {
		if err := validateHostname(redirectTo); err != nil {
			return nil, usererror.Errorf("invalid redirect target: %v", err)
		}

		if redirectTo == hostname || c.hostname.IsInternal(redirectTo) {
			return nil, usererror.New("invalid redirect target")
		}
	}

	current, err := c.platform.Service(ctx, serviceID)

	if err != nil {
		return nil, err
	}

	updated := slices.Clone(current.Endpoints)

	if i := slices.IndexFunc(updated, func(endpoint platform.Endpoint) bool { return endpoint.Host == hostname }); i >= 0 {
		updated[i].RedirectTo = redirectTo
	} else {
		updated = append(updated, platform.Endpoint{Host: hostname, RedirectTo: redirectTo})
	}

	if c.countedDomains(updated) > c.countedDomains(current.Endpoints) {
		capabilities, err := c.freshCapabilities(ctx, serviceID.Workspace)

		if err != nil {
			return nil, err
		}

		if err := capabilities.CustomDomains.allow("Another custom domain"); err != nil {
			return nil, err
		}
	}

	defer c.forgetCapabilities(serviceID.Workspace)

	if _, err := c.deployer.Services().AddDomain(ctx, serviceID, hostname, deployer.DomainOptions{RedirectTo: redirectTo, OwnListener: true}); err != nil {
		return nil, err
	}

	verified, err := c.domains.Verified(ctx, serviceID.Workspace, hostname, redirectTo != "")

	if err != nil {
		slog.WarnContext(ctx, "failed to verify domain", "error", err, "service", serviceID, "domain", hostname)
	}

	if verified {
		if _, err := c.deployer.Services().AttachDomain(ctx, serviceID, hostname, verified); err != nil {
			// This will be re-tried by the reconcile loop, therefore we don't surface the error.
			slog.WarnContext(ctx, "failed to set domain to verified", "error", err, "service", serviceID, "domain", hostname)
		} else if c.domains.UsesEdge(ctx, hostname, redirectTo != "") {
			c.domains.Register(ctx, serviceID, hostname)
		}
	}

	return c.Service(ctx, serviceID)
}

func (c *Client) RemoveDomain(ctx context.Context, serviceID platform.ServiceID, hostname string) (*Service, error) {
	if _, err := c.deployer.Services().RemoveDomain(ctx, serviceID, hostname); err != nil {
		return nil, err
	}

	c.domains.Unregister(ctx, serviceID.Workspace, hostname)
	c.forgetCapabilities(serviceID.Workspace)

	return c.Service(ctx, serviceID)
}

// deriveServiceName extracts a service name from an image reference.
// e.g., "nginx:1.25" → "nginx", "ghcr.io/foo/my-app:v1" → "my-app"
func deriveServiceName(imageRef string) string {
	name := imageRef

	if i := strings.LastIndex(name, ":"); i >= 0 {
		if j := strings.LastIndex(name, "/"); i > j {
			name = name[:i]
		}
	}

	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}

	return name
}

var repositoryPattern = regexp.MustCompile(`^[a-zA-Z0-9._-]+/[a-zA-Z0-9._-]+$`)

func validateRepository(repository string) (owner, repo string, err error) {
	if !repositoryPattern.MatchString(repository) {
		return "", "", usererror.New("repository must be in owner/repo format (e.g. \"acme/myapp\")")
	}

	parts := strings.SplitN(repository, "/", 2)

	return parts[0], parts[1], nil
}

// resolveRepositoryURL verifies that repository, already authorized with
// authorizeRepository, is accessible through the given GitHub App installation,
// and returns the HTTPS clone URL. The URL is constructed server-side from the
// verified owner/repo, never from user input.
func (c *Client) resolveRepositoryURL(ctx context.Context, installationID int64, repository string) (string, error) {
	owner, repo, _ := strings.Cut(repository, "/")

	token, err := c.gitHubApp.InstallationToken(ctx, installationID)

	if err != nil {
		return "", fmt.Errorf("authenticate with GitHub: %w", err)
	}

	client, err := gh.NewClient(gh.WithAuthToken(token))

	if err != nil {
		return "", err
	}

	ghRepo, _, err := client.Repositories.Get(ctx, owner, repo)

	if err != nil {
		return "", usererror.Errorf("repository %q not accessible via this GitHub App installation", repository)
	}

	cloneURL := ghRepo.GetCloneURL()

	if cloneURL == "" {
		cloneURL = "https://github.com/" + owner + "/" + repo
	}

	return cloneURL, nil
}

// validateHostname checks that a hostname is a valid domain name.
func validateHostname(hostname string) error {
	for _, prefix := range []string{"https://", "http://", "www."} {
		hostname = strings.TrimPrefix(hostname, prefix)
	}

	hostname = strings.TrimSuffix(hostname, ".")
	hostname = strings.TrimRight(hostname, "/")

	if len(hostname) < 4 || len(hostname) > 253 {
		return fmt.Errorf("hostname must be between 4 and 253 characters")
	}

	if !strings.Contains(hostname, ".") {
		return fmt.Errorf("hostname must be a fully qualified domain name (e.g. api.example.com)")
	}

	labels := strings.Split(hostname, ".")

	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return fmt.Errorf("each part of the hostname must be between 1 and 63 characters")
		}

		if label[0] == '-' || label[len(label)-1] == '-' {
			return fmt.Errorf("hostname labels cannot start or end with a hyphen")
		}

		for _, ch := range label {
			if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-') {
				return fmt.Errorf("hostname contains invalid character %q — only letters, digits, and hyphens are allowed", ch)
			}
		}
	}

	return nil
}

func ensureImageTag(ref string) string {
	lastComponent := ref[strings.LastIndex(ref, "/")+1:]

	if strings.ContainsAny(lastComponent, ":@") {
		return ref
	}

	return ref + ":latest"
}
