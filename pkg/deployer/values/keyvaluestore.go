package values

import (
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/zeitlos/lucity/pkg/usererror"
)

var (
	keyValueStoreVersions = []string{"8", "9"}
	maxKeyValueStoreSize  = resource.MustParse("128Gi")
)

type Valkey struct {
	Size        string            `yaml:"size,omitempty"`
	Version     string            `yaml:"version,omitempty"`
	Password    string            `yaml:"password,omitempty"`
	Resources   Resources         `yaml:"resources,omitempty"`
	Labels      map[string]string `yaml:"labels,omitempty"`
	Annotations map[string]string `yaml:"annotations,omitempty"`
}

type KeyValueStoreSpec struct {
	DisplayName string
	Version     string
	Size        resource.Quantity
	Password    string
	Resources   Resources
}

func CreateKeyValueStore(env *Env, name string, spec KeyValueStoreSpec) error {
	if _, ok := env.Databases.Valkey[name]; ok {
		// To keep this function idempotent, don't return an error if the store already exists.
		return nil
	}

	if env.Databases.Valkey == nil {
		env.Databases.Valkey = map[string]Valkey{}
	}

	env.Databases.Valkey[name] = Valkey{
		Version:     spec.Version,
		Size:        spec.Size.String(),
		Password:    spec.Password,
		Resources:   spec.Resources,
		Labels:      map[string]string{labelKeyValueStore: name},
		Annotations: withDisplayName(nil, spec.DisplayName),
	}

	return nil
}

func DeleteKeyValueStore(env *Env, name string) error {
	if _, ok := env.Databases.Valkey[name]; !ok {
		return usererror.Errorf("key-value store %q not found", name)
	}

	delete(env.Databases.Valkey, name)

	return nil
}
