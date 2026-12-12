package configuration

import (
	"context"
	"errors"
	"time"
)

// ErrConfigurationNotFound indicates that a Configuration does not exist in the requested Workspace.
var ErrConfigurationNotFound = errors.New("configuration not found")

// ErrRuntimeInstanceAssigned reports that the pilot still owns Runtime identity for this Configuration.
var ErrRuntimeInstanceAssigned = errors.New("configuration owns a Runtime Instance")

// ErrWorkspaceNotFound indicates that the parent Workspace does not exist.
var ErrWorkspaceNotFound = errors.New("workspace not found")

// ErrMetadataChanged indicates that the supplied validator no longer matches.
var ErrMetadataChanged = errors.New("configuration metadata changed")

// WorkspaceExistenceChecker checks whether a Workspace exists.
type WorkspaceExistenceChecker interface {
	Exists(context.Context, uint64) (bool, error)
}

// ConfigurationRepository stores Configuration entities.
type ConfigurationRepository interface {
	Create(Configuration) (Configuration, error)
	GetWithETag(uint64) (Configuration, string, error)
	ListByWorkspace(uint64) ([]Configuration, error)
	UpdateMetadata(workspaceID, id uint64, input UpdateConfiguration, ifMatch []string, now func() time.Time) (Configuration, error)
	Delete(uint64) error
	ExistsByWorkspace(context.Context, uint64) (bool, error)
}
