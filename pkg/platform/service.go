package platform

import (
	"io"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/zeitlos/lucity/pkg/usererror"
)

type Service struct {
	ID   ServiceID
	Name string

	Status      ServiceStatus
	Replicas    ReplicaCount
	Autoscaling *AutoscalingSettings

	Port      int
	Endpoints []Endpoint

	SourceURL       string
	Branch          string
	AutoDeploy      bool
	CIDeploy        bool
	ContextPath     string
	Resources       Resources
	Command         string
	HealthCheck     *HealthCheck
	SecurityContext SecurityContext

	ActiveDeployment *Deployment
	Deployments      []Deployment

	LastDeployedAt time.Time
	CreatedAt      time.Time
}

type RepoService struct {
	ID             ServiceID
	Branch         string
	AutoDeploy     bool
	CIDeploy       bool
	InstallationID int64
}

type Resources struct {
	CPU    resource.Quantity
	Memory resource.Quantity
}

// SecurityContext reflects the run-as user/group and volume-owning group
// (fsGroup) applied to a service's pod. Nil fields mean unset (image default).
type SecurityContext struct {
	RunAsUser  *int64
	RunAsGroup *int64
	FsGroup    *int64
}

type HealthCheck struct {
	Path                    string
	Port                    int
	InitialDelaySeconds     int
	PeriodSeconds           int
	TimeoutSeconds          int
	FailureThreshold        int
	StartupFailureThreshold int
}

type Endpoint struct {
	Enabled    bool
	Host       string
	Port       int
	Protocol   Protocol
	RedirectTo string
}

// PendingDomain is a domain of a service whose route isn't attached to the
// gateway yet.
type PendingDomain struct {
	Service    ServiceID
	Host       string
	RedirectTo string
}

type Protocol string

const (
	ProtocolHTTP  Protocol = "http"
	ProtocolHTTPS Protocol = "https"
	ProtocolTCP   Protocol = "tcp"
)

type ReplicaCount struct {
	Desired int
	Ready   int
}

type AutoscalingSettings struct {
	MinReplicas int
	MaxReplicas int
	TargetCPU   int // percent
}

type ServiceStatus string

const (
	ServiceHealthy   ServiceStatus = "healthy"
	ServiceDegraded  ServiceStatus = "degraded" // some replicas not ready
	ServiceDeploying ServiceStatus = "deploying"
	ServiceFailed    ServiceStatus = "failed"  // no working replicas
	ServiceStopped   ServiceStatus = "stopped" // intentionally scaled to 0
	ServiceBuilding  ServiceStatus = "building"
)

type ServiceID struct {
	Workspace   string
	Project     string
	Environment string
	Name        string
}

func ParseServiceID(s string) (ServiceID, error) {
	parts := strings.SplitN(s, "/", 4)

	if len(parts) != 4 || slices.Contains(parts, "") || !validEnvironmentPath(parts[0], parts[1], parts[2]) {
		return ServiceID{}, usererror.Errorf("invalid service id %q", s)
	}

	return ServiceID{
		Workspace: parts[0], Project: parts[1],
		Environment: parts[2], Name: parts[3],
	}, nil
}

func (s ServiceID) LogValue() slog.Value {
	return slog.StringValue(s.String())
}

func (s ServiceID) String() string {
	return s.Workspace + "/" + s.Project + "/" + s.Environment + "/" + s.Name
}

func (s ServiceID) EnvironmentID() EnvironmentID {
	return EnvironmentID{Workspace: s.Workspace, Project: s.Project, Name: s.Environment}
}

func (s ServiceID) ImageRepository() string {
	return s.Workspace + "/" + s.Project + "/" + s.Environment + "/" + s.Name
}

func (s ServiceID) Namespace() string {
	return s.EnvironmentID().Namespace()
}

func (s ServiceID) WorkspaceID() string {
	return s.Workspace
}

func (s *ServiceID) UnmarshalGQL(val interface{}) error {
	str, ok := val.(string)

	if !ok {
		return usererror.New("ServiceID must be a string")
	}

	parsed, err := ParseServiceID(str)

	if err != nil {
		return err
	}

	*s = parsed

	return nil
}

func (s ServiceID) MarshalGQL(w io.Writer) {
	graphql.MarshalString(s.String()).MarshalGQL(w)
}

var (
	_ WorkspaceScoped     = (*ServiceID)(nil)
	_ graphql.Marshaler   = ServiceID{}
	_ graphql.Unmarshaler = (*ServiceID)(nil)
)
