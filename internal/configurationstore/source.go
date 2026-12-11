package configurationstore

import (
	"context"
	"errors"

	"github.com/dsdred/universal-websocket-platform/internal/configuration"
	"github.com/dsdred/universal-websocket-platform/internal/configurationloader"
	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
)

var _ configurationloader.Source = (*Store)(nil)

// LoadExact reads the requested Published source and its parent chain in one snapshot.
func (s *Store) LoadExact(workspaceID, configurationID, versionID uint64) (configurationloader.SourceObservation, error) {
	return execute(context.Background(), s, func(repos repositories) (configurationloader.SourceObservation, error) {
		version, err := repos.versions.Get(versionID)
		if errors.Is(err, configurationversion.ErrConfigurationVersionNotFound) {
			return configurationloader.SourceObservation{}, configurationloader.ErrSourceNotFound
		}
		if err != nil {
			return configurationloader.SourceObservation{}, mapSourceFailure(err)
		}
		if version.ID != versionID || version.ConfigurationID != configurationID {
			return configurationloader.SourceObservation{}, configurationloader.ErrIdentityMismatch
		}
		switch version.State {
		case configurationversion.Published:
		case configurationversion.Draft, configurationversion.Validated, configurationversion.Archived:
			return configurationloader.SourceObservation{}, configurationloader.ErrVersionNotPublished
		default:
			return configurationloader.SourceObservation{}, configurationloader.ErrSourceIntegrity
		}
		if version.Number == 0 {
			return configurationloader.SourceObservation{}, configurationloader.ErrSourceIntegrity
		}
		parent, err := repos.configurations.get(configurationID)
		if errors.Is(err, configuration.ErrConfigurationNotFound) {
			return configurationloader.SourceObservation{}, configurationloader.ErrSourceNotFound
		}
		if err != nil {
			return configurationloader.SourceObservation{}, mapSourceFailure(err)
		}
		if parent.ID != configurationID || parent.WorkspaceID != workspaceID {
			return configurationloader.SourceObservation{}, configurationloader.ErrIdentityMismatch
		}
		exists, err := repos.workspaces.Exists(context.Background(), workspaceID)
		if err != nil {
			return configurationloader.SourceObservation{}, mapSourceFailure(err)
		}
		if !exists {
			return configurationloader.SourceObservation{}, configurationloader.ErrSourceIntegrity
		}
		return configurationloader.SourceObservation{
			WorkspaceID:            workspaceID,
			Configuration:          parent.Configuration,
			ConfigurationVersion:   version,
			SchemaIdentity:         "uwp.configuration",
			SchemaVersion:          1,
			RepresentationComplete: true,
		}, nil
	})
}

func mapSourceFailure(err error) error {
	if errors.Is(err, errInvalidPayload) {
		return configurationloader.ErrSourceIntegrity
	}
	return configurationloader.ErrSourceUnavailable
}
