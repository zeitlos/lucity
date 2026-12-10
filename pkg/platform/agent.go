package platform

import (
	"io"
	"log/slog"
	"regexp"
	"slices"
	"strings"

	"github.com/99designs/gqlgen/graphql"

	"github.com/zeitlos/lucity/pkg/usererror"
)

var (
	sessionNameRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	triggerNameRe = regexp.MustCompile(`^[a-z0-9]{1,32}$`)
)

type ModelProviderID struct {
	Workspace string
	Name      string
}

func ParseModelProviderID(s string) (ModelProviderID, error) {
	workspace, name, ok := strings.Cut(s, "/")

	if !ok || !ValidWorkspaceID(workspace) || name == "" || strings.Contains(name, "/") {
		return ModelProviderID{}, usererror.Errorf("invalid model provider id %q", s)
	}

	return ModelProviderID{Workspace: workspace, Name: name}, nil
}

func (m ModelProviderID) LogValue() slog.Value {
	return slog.StringValue(m.String())
}

func (m ModelProviderID) String() string {
	return m.Workspace + "/" + m.Name
}

func (m ModelProviderID) WorkspaceID() string {
	return m.Workspace
}

func (m *ModelProviderID) UnmarshalGQL(val interface{}) error {
	str, ok := val.(string)

	if !ok {
		return usererror.New("ModelProviderID must be a string")
	}

	parsed, err := ParseModelProviderID(str)

	if err != nil {
		return err
	}

	*m = parsed

	return nil
}

func (m ModelProviderID) MarshalGQL(w io.Writer) {
	graphql.MarshalString(m.String()).MarshalGQL(w)
}

type ConnectorID struct {
	Workspace string
	Name      string
}

func ParseConnectorID(s string) (ConnectorID, error) {
	workspace, name, ok := strings.Cut(s, "/")

	if !ok || !ValidWorkspaceID(workspace) || name == "" || strings.Contains(name, "/") {
		return ConnectorID{}, usererror.Errorf("invalid connector id %q", s)
	}

	return ConnectorID{Workspace: workspace, Name: name}, nil
}

func (c ConnectorID) LogValue() slog.Value {
	return slog.StringValue(c.String())
}

func (c ConnectorID) String() string {
	return c.Workspace + "/" + c.Name
}

func (c ConnectorID) WorkspaceID() string {
	return c.Workspace
}

func (c *ConnectorID) UnmarshalGQL(val interface{}) error {
	str, ok := val.(string)

	if !ok {
		return usererror.New("ConnectorID must be a string")
	}

	parsed, err := ParseConnectorID(str)

	if err != nil {
		return err
	}

	*c = parsed

	return nil
}

func (c ConnectorID) MarshalGQL(w io.Writer) {
	graphql.MarshalString(c.String()).MarshalGQL(w)
}

type ChatAppID struct {
	Workspace string
	Name      string
}

func ParseChatAppID(s string) (ChatAppID, error) {
	workspace, name, ok := strings.Cut(s, "/")

	if !ok || !ValidWorkspaceID(workspace) || name == "" || strings.Contains(name, "/") {
		return ChatAppID{}, usererror.Errorf("invalid chat app id %q", s)
	}

	return ChatAppID{Workspace: workspace, Name: name}, nil
}

func (c ChatAppID) LogValue() slog.Value {
	return slog.StringValue(c.String())
}

func (c ChatAppID) String() string {
	return c.Workspace + "/" + c.Name
}

func (c ChatAppID) WorkspaceID() string {
	return c.Workspace
}

func (c *ChatAppID) UnmarshalGQL(val interface{}) error {
	str, ok := val.(string)

	if !ok {
		return usererror.New("ChatAppID must be a string")
	}

	parsed, err := ParseChatAppID(str)

	if err != nil {
		return err
	}

	*c = parsed

	return nil
}

func (c ChatAppID) MarshalGQL(w io.Writer) {
	graphql.MarshalString(c.String()).MarshalGQL(w)
}

type AgentID struct {
	Workspace   string
	Project     string
	Environment string
	Name        string
}

func ParseAgentID(s string) (AgentID, error) {
	parts := strings.SplitN(s, "/", 4)

	if len(parts) != 4 || slices.Contains(parts, "") || !validEnvironmentPath(parts[0], parts[1], parts[2]) || strings.Contains(parts[3], "/") {
		return AgentID{}, usererror.Errorf("invalid agent id %q", s)
	}

	return AgentID{
		Workspace: parts[0], Project: parts[1],
		Environment: parts[2], Name: parts[3],
	}, nil
}

func (a AgentID) LogValue() slog.Value {
	return slog.StringValue(a.String())
}

func (a AgentID) String() string {
	return a.Workspace + "/" + a.Project + "/" + a.Environment + "/" + a.Name
}

func (a AgentID) EnvironmentID() EnvironmentID {
	return EnvironmentID{Workspace: a.Workspace, Project: a.Project, Name: a.Environment}
}

func (a AgentID) Namespace() string {
	return a.EnvironmentID().Namespace()
}

func (a AgentID) WorkspaceID() string {
	return a.Workspace
}

func (a *AgentID) UnmarshalGQL(val interface{}) error {
	str, ok := val.(string)

	if !ok {
		return usererror.New("AgentID must be a string")
	}

	parsed, err := ParseAgentID(str)

	if err != nil {
		return err
	}

	*a = parsed

	return nil
}

func (a AgentID) MarshalGQL(w io.Writer) {
	graphql.MarshalString(a.String()).MarshalGQL(w)
}

// AgentSessionID names one session of an agent. Session is the id the
// agent's runner gave the session.
type AgentSessionID struct {
	Agent   AgentID
	Session string
}

func ParseAgentSessionID(s string) (AgentSessionID, error) {
	agent, session, ok := cutLast(s, "/")

	if !ok || !IsValidSessionName(session) {
		return AgentSessionID{}, usererror.Errorf("invalid agent session id %q", s)
	}

	agentID, err := ParseAgentID(agent)

	if err != nil {
		return AgentSessionID{}, usererror.Errorf("invalid agent session id %q", s)
	}

	return AgentSessionID{Agent: agentID, Session: session}, nil
}

// IsValidSessionName reports whether name is a session id a runner may hand
// out: short, and safe as a URL path segment.
func IsValidSessionName(name string) bool {
	return sessionNameRe.MatchString(name)
}

func cutLast(s, sep string) (before, after string, found bool) {
	i := strings.LastIndex(s, sep)

	if i < 0 {
		return s, "", false
	}

	return s[:i], s[i+len(sep):], true
}

func (a AgentSessionID) LogValue() slog.Value {
	return slog.StringValue(a.String())
}

func (a AgentSessionID) String() string {
	return a.Agent.String() + "/" + a.Session
}

func (a AgentSessionID) WorkspaceID() string {
	return a.Agent.Workspace
}

func (a AgentSessionID) Namespace() string {
	return a.Agent.Namespace()
}

func (a *AgentSessionID) UnmarshalGQL(val interface{}) error {
	str, ok := val.(string)

	if !ok {
		return usererror.New("AgentSessionID must be a string")
	}

	parsed, err := ParseAgentSessionID(str)

	if err != nil {
		return err
	}

	*a = parsed

	return nil
}

func (a AgentSessionID) MarshalGQL(w io.Writer) {
	graphql.MarshalString(a.String()).MarshalGQL(w)
}

// AgentTriggerID names one trigger of an agent. Trigger is unique across
// the platform, so it alone also finds the trigger.
type AgentTriggerID struct {
	Agent   AgentID
	Trigger string
}

func ParseAgentTriggerID(s string) (AgentTriggerID, error) {
	agent, trigger, ok := cutLast(s, "/")

	if !ok || !IsValidTriggerName(trigger) {
		return AgentTriggerID{}, usererror.Errorf("invalid agent trigger id %q", s)
	}

	agentID, err := ParseAgentID(agent)

	if err != nil {
		return AgentTriggerID{}, usererror.Errorf("invalid agent trigger id %q", s)
	}

	return AgentTriggerID{Agent: agentID, Trigger: trigger}, nil
}

// IsValidTriggerName reports whether name can name a trigger: lowercase
// letters and digits, safe in a URL, a Kubernetes name and a label.
func IsValidTriggerName(name string) bool {
	return triggerNameRe.MatchString(name)
}

func (a AgentTriggerID) LogValue() slog.Value {
	return slog.StringValue(a.String())
}

func (a AgentTriggerID) String() string {
	return a.Agent.String() + "/" + a.Trigger
}

func (a AgentTriggerID) WorkspaceID() string {
	return a.Agent.Workspace
}

func (a AgentTriggerID) Namespace() string {
	return a.Agent.Namespace()
}

func (a *AgentTriggerID) UnmarshalGQL(val interface{}) error {
	str, ok := val.(string)

	if !ok {
		return usererror.New("AgentTriggerID must be a string")
	}

	parsed, err := ParseAgentTriggerID(str)

	if err != nil {
		return err
	}

	*a = parsed

	return nil
}

func (a AgentTriggerID) MarshalGQL(w io.Writer) {
	graphql.MarshalString(a.String()).MarshalGQL(w)
}

var (
	_ WorkspaceScoped     = AgentTriggerID{}
	_ graphql.Marshaler   = AgentTriggerID{}
	_ graphql.Unmarshaler = (*AgentTriggerID)(nil)
	_ WorkspaceScoped     = ModelProviderID{}
	_ WorkspaceScoped     = ConnectorID{}
	_ WorkspaceScoped     = ChatAppID{}
	_ WorkspaceScoped     = AgentID{}
	_ WorkspaceScoped     = AgentSessionID{}
	_ graphql.Marshaler   = ModelProviderID{}
	_ graphql.Marshaler   = ConnectorID{}
	_ graphql.Marshaler   = ChatAppID{}
	_ graphql.Marshaler   = AgentID{}
	_ graphql.Marshaler   = AgentSessionID{}
	_ graphql.Unmarshaler = (*ModelProviderID)(nil)
	_ graphql.Unmarshaler = (*ConnectorID)(nil)
	_ graphql.Unmarshaler = (*ChatAppID)(nil)
	_ graphql.Unmarshaler = (*AgentID)(nil)
	_ graphql.Unmarshaler = (*AgentSessionID)(nil)
)
