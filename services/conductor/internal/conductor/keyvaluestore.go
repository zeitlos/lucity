package conductor

import (
	"context"
	"errors"
	"fmt"

	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/zeitlos/lucity/pkg/deployer"
	"github.com/zeitlos/lucity/pkg/platform"
	"github.com/zeitlos/lucity/pkg/resources"
	"github.com/zeitlos/lucity/pkg/usererror"
)

var (
	defaultKeyValueStoreCPU    = resources.DefaultCPULimit
	defaultKeyValueStoreMemory = resources.DefaultMemoryLimit
)

type KeyValueStoreID = platform.KeyValueStoreID
type KeyValueStore = platform.KeyValueStore

type KeyValueStoreCredentials struct {
	Type     EndpointType
	Host     string
	Port     string
	Password string
	URI      string
}

func (c *Client) KeyValueStores(ctx context.Context, environment EnvironmentID) ([]KeyValueStore, error) {
	return c.cachedPlatform.KeyValueStores(ctx, environment)
}

func (c *Client) KeyValueStore(ctx context.Context, id KeyValueStoreID) (*KeyValueStore, error) {
	return c.platform.KeyValueStore(ctx, id)
}

func (c *Client) CreateKeyValueStore(ctx context.Context, environment platform.EnvironmentID, id, name, size string) (*KeyValueStore, error) {
	const version = "8"

	capabilities, err := c.Capabilities(ctx, environment.Workspace)

	if err != nil {
		return nil, err
	}

	if err := capabilities.KeyValueStores.allow("Creating a key-value store"); err != nil {
		return nil, err
	}

	if size == "" {
		size = "1Gi"
	}

	parsedSize, err := resource.ParseQuantity(size)

	if err != nil {
		return nil, usererror.Errorf("invalid size %q", size)
	}

	if err := capabilities.KeyValueStores.Size.check("Size", parsedSize, nil); err != nil {
		return nil, err
	}

	id, err = c.newResourceID(ctx, environment, id, name, "store")

	if err != nil {
		return nil, err
	}

	if _, err := c.deployer.KeyValueStores().Create(ctx, environment, id, deployer.KeyValueStoreSpec{
		DisplayName: name,
		Version:     version,
		Size:        parsedSize,
		Password:    randCrockford32(32),
		Resources: deployer.Resources{
			CPU:    defaultKeyValueStoreCPU,
			Memory: defaultKeyValueStoreMemory,
		},
	}); err != nil {
		return nil, fmt.Errorf("create key-value store: %w", err)
	}

	return &KeyValueStore{
		ID:      platform.KeyValueStoreID{Workspace: environment.Workspace, Project: environment.Project, Environment: environment.Name, Name: id},
		Name:    name,
		Version: version,
		Status:  platform.DatabasePending,
		Size:    parsedSize,
	}, nil
}

func (c *Client) DeleteKeyValueStore(ctx context.Context, store platform.KeyValueStoreID) (bool, error) {
	if err := c.deployer.KeyValueStores().Delete(ctx, store); err != nil {
		return false, fmt.Errorf("delete key-value store: %w", err)
	}

	return true, nil
}

func (c *Client) KeyValueStoreCredentials(ctx context.Context, store platform.KeyValueStoreID) ([]KeyValueStoreCredentials, error) {
	creds, err := c.platform.KeyValueStoreCredentials(ctx, store)

	if errors.Is(err, platform.ErrDatabaseProvisioning) {
		return nil, &DatabaseProvisioningError{}
	}

	if err != nil {
		return nil, fmt.Errorf("read credentials: %w", err)
	}

	return []KeyValueStoreCredentials{{
		Type:     InternalEndpoint,
		Host:     creds.Host,
		Port:     creds.Port,
		Password: creds.Password,
		URI:      creds.URI,
	}}, nil
}
