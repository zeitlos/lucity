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

type KeyValueStore struct {
	ID        KeyValueStoreID
	Name      string
	Version   string
	Status    DatabaseStatus
	Size      resource.Quantity
	CreatedAt time.Time
}

type KeyValueStoreCredentials struct {
	Host     string
	Port     string
	Password string
	URI      string
}

type KeyValueStoreID struct {
	Workspace   string
	Project     string
	Environment string
	Name        string
}

func ParseKeyValueStoreID(s string) (KeyValueStoreID, error) {
	parts := strings.SplitN(s, "/", 4)

	if len(parts) != 4 || slices.Contains(parts, "") || !validEnvironmentPath(parts[0], parts[1], parts[2]) {
		return KeyValueStoreID{}, usererror.Errorf("invalid key-value store id %q", s)
	}

	return KeyValueStoreID{
		Workspace: parts[0], Project: parts[1],
		Environment: parts[2], Name: parts[3],
	}, nil
}

func (k KeyValueStoreID) LogValue() slog.Value {
	return slog.StringValue(k.String())
}

func (k KeyValueStoreID) String() string {
	return k.Workspace + "/" + k.Project + "/" + k.Environment + "/" + k.Name
}

func (k KeyValueStoreID) EnvironmentID() EnvironmentID {
	return EnvironmentID{Workspace: k.Workspace, Project: k.Project, Name: k.Environment}
}

func (k KeyValueStoreID) Namespace() string {
	return k.EnvironmentID().Namespace()
}

func (k KeyValueStoreID) WorkspaceID() string {
	return k.Workspace
}

func (k *KeyValueStoreID) UnmarshalGQL(val interface{}) error {
	str, ok := val.(string)

	if !ok {
		return usererror.New("KeyValueStoreID must be a string")
	}

	parsed, err := ParseKeyValueStoreID(str)

	if err != nil {
		return err
	}

	*k = parsed

	return nil
}

func (k KeyValueStoreID) MarshalGQL(w io.Writer) {
	graphql.MarshalString(k.String()).MarshalGQL(w)
}

var (
	_ WorkspaceScoped     = (*KeyValueStoreID)(nil)
	_ graphql.Marshaler   = KeyValueStoreID{}
	_ graphql.Unmarshaler = (*KeyValueStoreID)(nil)
)
