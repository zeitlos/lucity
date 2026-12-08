package helm

import (
	"context"

	"github.com/zeitlos/lucity/pkg/deployer"
	"github.com/zeitlos/lucity/pkg/deployer/values"
	"github.com/zeitlos/lucity/pkg/platform"
)

type keyValueStoreClient struct {
	client *Client
}

func (k *keyValueStoreClient) Create(ctx context.Context, env platform.EnvironmentID, name string, spec deployer.KeyValueStoreSpec) (deployer.RevisionID, error) {
	if err := validateResources(spec.Resources); err != nil {
		return "", err
	}

	return k.client.applyEnv(ctx, env, func(e *values.Env) error {
		return values.CreateKeyValueStore(e, name, values.KeyValueStoreSpec{
			DisplayName: spec.DisplayName,
			Version:     spec.Version,
			Size:        spec.Size,
			Password:    spec.Password,
			Resources:   deriveRequestsAndLimtis(spec.Resources),
		})
	})
}

func (k *keyValueStoreClient) SetDisplayName(ctx context.Context, id platform.KeyValueStoreID, displayName string) (deployer.RevisionID, error) {
	return k.client.applyEnv(ctx, id.EnvironmentID(), func(e *values.Env) error {
		return values.SetKeyValueStoreDisplayName(e, id.Name, displayName)
	})
}

func (k *keyValueStoreClient) Delete(ctx context.Context, id platform.KeyValueStoreID) error {
	_, err := k.client.applyEnv(ctx, id.EnvironmentID(), func(e *values.Env) error {
		return values.DeleteKeyValueStore(e, id.Name)
	})

	return err
}

var _ deployer.KeyValueStoreClient = (*keyValueStoreClient)(nil)
