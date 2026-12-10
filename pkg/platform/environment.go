package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"

	"github.com/zeitlos/lucity/pkg/usererror"
)

type Environment struct {
	ID        EnvironmentID
	Name      string
	CreatedAt time.Time
}

type EnvironmentID struct {
	Workspace string
	Project   string
	Name      string
}

func ParseEnvironmentID(s string) (EnvironmentID, error) {
	ws, rest, ok := strings.Cut(s, "/")

	if !ok || ws == "" {
		return EnvironmentID{}, usererror.Errorf("invalid environment id %q", s)
	}

	proj, name, ok := strings.Cut(rest, "/")

	if !ok || !validEnvironmentPath(ws, proj, name) {
		return EnvironmentID{}, usererror.Errorf("invalid environment id %q", s)
	}

	return EnvironmentID{Workspace: ws, Project: proj, Name: name}, nil
}

func (e EnvironmentID) LogValue() slog.Value {
	return slog.StringValue(e.String())
}

func (e EnvironmentID) String() string {
	return e.Workspace + "/" + e.Project + "/" + e.Name
}

func (e EnvironmentID) ProjectID() ProjectID {
	return ProjectID{Workspace: e.Workspace, Name: e.Project}
}

const (
	namespaceHashLen     = 10
	namespaceReadableLen = 63 - 1 - namespaceHashLen
)

func (e EnvironmentID) Namespace() string {
	// Suffixing with hash of canonical env id to avoid namespace collisions which could result in a takeover.
	sum := sha256.Sum256([]byte(e.String()))
	readable := e.Workspace + "-" + e.Project + "-" + e.Name

	if len(readable) > namespaceReadableLen {
		readable = strings.TrimRight(readable[:namespaceReadableLen], "-")
	}

	return readable + "-" + hex.EncodeToString(sum[:])[:namespaceHashLen]
}

func (e EnvironmentID) WorkspaceID() string {
	return e.Workspace
}

func (e *EnvironmentID) UnmarshalGQL(val interface{}) error {
	str, ok := val.(string)

	if !ok {
		return usererror.New("EnvironmentID must be a string")
	}

	parsed, err := ParseEnvironmentID(str)

	if err != nil {
		return err
	}

	*e = parsed

	return nil
}

func (e EnvironmentID) MarshalGQL(w io.Writer) {
	graphql.MarshalString(e.String()).MarshalGQL(w)
}

var (
	_ WorkspaceScoped     = (*EnvironmentID)(nil)
	_ graphql.Marshaler   = EnvironmentID{}
	_ graphql.Unmarshaler = (*EnvironmentID)(nil)
)
