package configurationstore

import (
	"context"
	"database/sql"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configuration"
	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/dsdred/universal-websocket-platform/internal/workspace"
	"github.com/go-chi/chi/v5"
)

type repositories struct {
	workspaces     workspaces
	configurations configurations
	versions       versions
}

func (s *Store) repositories(ctx context.Context, tx *sql.Tx) repositories {
	base := repository{ctx: ctx, tx: tx}
	return repositories{workspaces{base}, configurations{base, &s.key}, versions{base}}
}

// RegisterRoutes exposes the existing domain API through a transaction per operation.
func (s *Store) RegisterRoutes(router chi.Router) {
	workspace.NewHandler(workspaceOperations{s}).RegisterRoutes(router)
	configuration.NewHandler(configurationOperations{s}).RegisterRoutes(router)
	configurationversion.NewHandler(configurationversionOperations{s}).RegisterRoutes(router)
}

func execute[T any](ctx context.Context, store *Store, operation func(repositories) (T, error)) (T, error) {
	var value T
	err := inTransaction(ctx, store, func(tx *sql.Tx) error {
		var err error
		value, err = operation(store.repositories(ctx, tx))
		return err
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return value, nil
}

type metadata struct {
	configuration.Configuration
	etag string
}

type workspaceOperations struct{ store *Store }

func (s workspaceOperations) Create(input workspace.CreateWorkspace) (workspace.Workspace, error) {
	return execute(context.Background(), s.store, func(repos repositories) (workspace.Workspace, error) {
		return workspace.NewWorkspaceService(repos.workspaces, repos.configurations, time.Now).Create(input)
	})
}

func (s workspaceOperations) Get(id uint64) (workspace.Workspace, error) {
	return execute(context.Background(), s.store, func(repos repositories) (workspace.Workspace, error) {
		return workspace.NewWorkspaceService(repos.workspaces, repos.configurations, time.Now).Get(id)
	})
}

func (s workspaceOperations) List() ([]workspace.Workspace, error) {
	return execute(context.Background(), s.store, func(repos repositories) ([]workspace.Workspace, error) {
		return workspace.NewWorkspaceService(repos.workspaces, repos.configurations, time.Now).List()
	})
}

func (s workspaceOperations) Update(id uint64, input workspace.UpdateWorkspace) (workspace.Workspace, error) {
	return execute(context.Background(), s.store, func(repos repositories) (workspace.Workspace, error) {
		return workspace.NewWorkspaceService(repos.workspaces, repos.configurations, time.Now).Update(id, input)
	})
}

func (s workspaceOperations) Delete(ctx context.Context, id uint64) error {
	_, err := execute(ctx, s.store, func(repos repositories) (struct{}, error) {
		return struct{}{}, workspace.NewWorkspaceService(repos.workspaces, repos.configurations, time.Now).Delete(ctx, id)
	})
	return err
}

type configurationOperations struct{ store *Store }

func (s configurationOperations) Create(ctx context.Context, workspaceID uint64, input configuration.CreateConfiguration) (configuration.Configuration, error) {
	return execute(ctx, s.store, func(repos repositories) (configuration.Configuration, error) {
		return configuration.NewService(repos.configurations, repos.workspaces, time.Now).Create(ctx, workspaceID, input)
	})
}

func (s configurationOperations) GetWithETag(ctx context.Context, workspaceID, configurationID uint64) (configuration.Configuration, string, error) {
	result, err := execute(ctx, s.store, func(repos repositories) (metadata, error) {
		value, tag, err := configuration.NewService(repos.configurations, repos.workspaces, time.Now).GetWithETag(ctx, workspaceID, configurationID)
		return metadata{value, tag}, err
	})
	return result.Configuration, result.etag, err
}

func (s configurationOperations) List(ctx context.Context, workspaceID uint64) ([]configuration.Configuration, error) {
	return execute(ctx, s.store, func(repos repositories) ([]configuration.Configuration, error) {
		return configuration.NewService(repos.configurations, repos.workspaces, time.Now).List(ctx, workspaceID)
	})
}

func (s configurationOperations) UpdateWithIfMatch(ctx context.Context, workspaceID, configurationID uint64, input configuration.UpdateConfiguration, ifMatch []string) (configuration.Configuration, error) {
	return execute(ctx, s.store, func(repos repositories) (configuration.Configuration, error) {
		return configuration.NewService(repos.configurations, repos.workspaces, time.Now).UpdateWithIfMatch(ctx, workspaceID, configurationID, input, ifMatch)
	})
}

func (s configurationOperations) Delete(ctx context.Context, workspaceID, configurationID uint64) error {
	_, err := execute(ctx, s.store, func(repos repositories) (struct{}, error) {
		return struct{}{}, configuration.NewService(repos.configurations, repos.workspaces, time.Now).Delete(ctx, workspaceID, configurationID)
	})
	return err
}

type configurationversionOperations struct{ store *Store }

func (s configurationversionOperations) Create(ctx context.Context, workspaceID, configurationID uint64) (configurationversion.ConfigurationVersion, error) {
	return execute(ctx, s.store, func(repos repositories) (configurationversion.ConfigurationVersion, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).Create(ctx, workspaceID, configurationID)
	})
}

func (s configurationversionOperations) CreateFromVersion(ctx context.Context, workspaceID, configurationID, sourceID uint64) (configurationversion.ConfigurationVersion, error) {
	return execute(ctx, s.store, func(repos repositories) (configurationversion.ConfigurationVersion, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).CreateFromVersion(ctx, workspaceID, configurationID, sourceID)
	})
}

func (s configurationversionOperations) ReadMessageHandlers(ctx context.Context, workspaceID, configurationID, versionID uint64) (configurationversion.MessageHandlerSettings, error) {
	return execute(ctx, s.store, func(repos repositories) (configurationversion.MessageHandlerSettings, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).ReadMessageHandlers(ctx, workspaceID, configurationID, versionID)
	})
}

func (s configurationversionOperations) UpdateMessageHandlers(ctx context.Context, workspaceID, configurationID, versionID uint64, settings configurationversion.MessageHandlerSettings) (configurationversion.MessageHandlerSettings, error) {
	return execute(ctx, s.store, func(repos repositories) (configurationversion.MessageHandlerSettings, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).UpdateMessageHandlers(ctx, workspaceID, configurationID, versionID, settings)
	})
}

func (s configurationversionOperations) UpdateRouting(ctx context.Context, workspaceID, configurationID, versionID uint64, settings *configurationversion.RoutingSettings) (configurationversion.ConfigurationVersion, error) {
	return execute(ctx, s.store, func(repos repositories) (configurationversion.ConfigurationVersion, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).UpdateRouting(ctx, workspaceID, configurationID, versionID, settings)
	})
}

func (s configurationversionOperations) UpdateAuthentication(ctx context.Context, workspaceID, configurationID, versionID uint64, settings configurationversion.AuthenticationSettings) (configurationversion.ConfigurationVersion, error) {
	return execute(ctx, s.store, func(repos repositories) (configurationversion.ConfigurationVersion, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).UpdateAuthentication(ctx, workspaceID, configurationID, versionID, settings)
	})
}

func (s configurationversionOperations) UpdateTimeouts(ctx context.Context, workspaceID, configurationID, versionID uint64, settings configurationversion.TimeoutSettings) (configurationversion.ConfigurationVersion, error) {
	return execute(ctx, s.store, func(repos repositories) (configurationversion.ConfigurationVersion, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).UpdateTimeouts(ctx, workspaceID, configurationID, versionID, settings)
	})
}

func (s configurationversionOperations) UpdateTLS(ctx context.Context, workspaceID, configurationID, versionID uint64, settings configurationversion.TLSSettings) (configurationversion.ConfigurationVersion, error) {
	return execute(ctx, s.store, func(repos repositories) (configurationversion.ConfigurationVersion, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).UpdateTLS(ctx, workspaceID, configurationID, versionID, settings)
	})
}

func (s configurationversionOperations) UpdateListener(ctx context.Context, workspaceID, configurationID, versionID uint64, settings configurationversion.ListenerSettings) (configurationversion.ConfigurationVersion, error) {
	return execute(ctx, s.store, func(repos repositories) (configurationversion.ConfigurationVersion, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).UpdateListener(ctx, workspaceID, configurationID, versionID, settings)
	})
}

func (s configurationversionOperations) Archive(ctx context.Context, workspaceID, configurationID, versionID uint64) (configurationversion.ConfigurationVersion, error) {
	return execute(ctx, s.store, func(repos repositories) (configurationversion.ConfigurationVersion, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).Archive(ctx, workspaceID, configurationID, versionID)
	})
}

func (s configurationversionOperations) Publish(ctx context.Context, workspaceID, configurationID, versionID uint64) (configurationversion.ConfigurationVersion, error) {
	return execute(ctx, s.store, func(repos repositories) (configurationversion.ConfigurationVersion, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).Publish(ctx, workspaceID, configurationID, versionID)
	})
}

func (s configurationversionOperations) List(ctx context.Context, workspaceID, configurationID uint64) ([]configurationversion.ConfigurationVersion, error) {
	return execute(ctx, s.store, func(repos repositories) ([]configurationversion.ConfigurationVersion, error) {
		return configurationversion.NewService(repos.versions, repos.configurations, time.Now).List(ctx, workspaceID, configurationID)
	})
}
