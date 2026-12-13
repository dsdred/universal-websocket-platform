package configurationstore

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecoordination"
	"github.com/dsdred/universal-websocket-platform/internal/runtimerecoveryassessment"
)

// LegacyStartupRecovery reports bounded recovery dispositions for a qualified
// v4 Store. It grants no Runtime execution authority.
type LegacyStartupRecovery struct {
	Clean    int
	Released int
	Deferred int
}

// RuntimeRecoveryStorage reports whether the open Store has the v4 schema.
func (s *Store) RuntimeRecoveryStorage(ctx context.Context) (bool, error) {
	return execute(ctx, s, func(repos repositories) (bool, error) {
		version, err := readSchemaVersion(ctx, repos.configurations.repository.tx)
		return version == recoverySchemaVersion, err
	})
}

// RecoverLegacyAtStartup reconciles only proven imported Runtime facts under
// their original deployment and the actual current process authority.
func (s *Store) RecoverLegacyAtStartup(ctx context.Context, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (LegacyStartupRecovery, error) {
	var summary LegacyStartupRecovery
	if !authority.MatchesOperationalDeployment(ctx, config) {
		return summary, ErrRuntimeBlocked
	}
	scopes, err := execute(ctx, s, func(repos repositories) ([]RuntimeScope, error) {
		r := repos.configurations.repository
		if err := checkOperationalStorageIdentity(s.file, path, config, expected); err != nil {
			return nil, err
		}
		version, err := readSchemaVersion(ctx, r.tx)
		if err != nil {
			return nil, err
		}
		if version != recoverySchemaVersion {
			return nil, ErrRuntimeBlocked
		}
		return listRows(r, `SELECT f.workspace_id, f.id, i.id FROM runtime_instances i
			JOIN configurations f ON f.id=i.configuration_id ORDER BY f.workspace_id, f.id, i.id`,
			func(row scanner) (RuntimeScope, error) {
				var scope RuntimeScope
				var workspace, configuration []byte
				if err := row.Scan(&workspace, &configuration, &scope.InstanceID); err != nil {
					return scope, err
				}
				var err error
				if scope.WorkspaceID, err = decodeKey(workspace); err != nil {
					return scope, err
				}
				scope.ConfigurationID, err = decodeKey(configuration)
				return scope, err
			})
	})
	if err != nil {
		return summary, err
	}
	for _, scope := range scopes {
		if ctx.Err() != nil {
			return summary, ctx.Err()
		}
		if !authority.MatchesOperationalDeployment(ctx, config) {
			return summary, ErrRuntimeBlocked
		}
		if _, err := s.verifyLegacyRelease(ctx, scope, path, config, expected, authority); err == nil {
			summary.Released++
			continue
		} else if startupRecoveryFatal(err) {
			return summary, err
		}
		if _, err := s.qualifyNativeCleanScope(ctx, scope, path, config, expected, authority); err == nil {
			summary.Clean++
			continue
		} else if startupRecoveryFatal(err) {
			return summary, err
		}
		classification, err := s.AssessLegacyRecovery(ctx, scope, path, config, expected, authority)
		if startupRecoveryFatal(err) {
			return summary, err
		}
		if err == nil && classification == runtimerecoveryassessment.Clean {
			summary.Clean++
			continue
		}
		var resume bool
		err = inTransaction(ctx, s, func(tx *sql.Tx) error {
			return tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM runtime_recovery_claims
				WHERE instance_id=? AND stage <> 'released')`, scope.InstanceID).Scan(&resume)
		})
		if err != nil {
			return summary, err
		}
		permit, err := s.acquireLegacyRecoveryPermit(ctx, scope, path, config, expected, authority, resume)
		if err == nil {
			err = s.finishLegacyRecovery(ctx, scope, permit)
		}
		if startupRecoveryFatal(err) {
			return summary, err
		}
		if err != nil {
			summary.Deferred++
			continue
		}
		summary.Released++
	}
	if !authority.MatchesOperationalDeployment(ctx, config) {
		return summary, ErrRuntimeBlocked
	}
	err = inTransaction(ctx, s, func(*sql.Tx) error {
		return checkOperationalStorageIdentity(s.file, path, config, expected)
	})
	return summary, err
}

func startupRecoveryFatal(err error) bool {
	return errors.Is(err, errOperationalStorageIdentity) || errors.Is(err, runtimecoordination.ErrClosed) ||
		errors.Is(err, sql.ErrConnDone) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
