package configurationstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimerecoveryassessment"
)

// RuntimeRecoveryStatus is an operator-facing observation. It carries no
// physical identity, issuer identifier, command capability or storage path.
type RuntimeRecoveryStatus struct {
	State          string                                  `json:"state"`
	CurrentRelease bool                                    `json:"-"`
	AttemptID      runtimeconfigload.LaunchAttemptID       `json:"historicalAttemptId,omitempty"`
	Basis          runtimeidentity.TerminalCompletionBasis `json:"historicalBasis,omitempty"`
}

type recoveryStatusCut struct {
	status     RuntimeRecoveryStatus
	generation runtimeidentity.ExecutionGeneration
	current    bool
	inventory  [32]byte
}

// ObserveRuntimeRecovery reads v4 status without performing a Recovery cut or
// consuming a command key. available is the durable/source admission check;
// the Controller also applies the current live lifecycle restrictions.
func (s *Store) ObserveRuntimeRecovery(ctx context.Context, scope RuntimeScope) (*RuntimeRecoveryStatus, bool, error) {
	owner := s.nativeRuntime.Load()
	if owner == nil {
		return nil, true, nil
	}
	unavailable := &RuntimeRecoveryStatus{State: "deferred"}
	if !owner.authority.MatchesOperationalDeployment(ctx, owner.config) {
		return unavailable, false, nil
	}
	currentGeneration := runtimeidentity.ExecutionGeneration(owner.authority.CurrentGeneration())
	read := func() (recoveryStatusCut, error) {
		var cut recoveryStatusCut
		err := inTransaction(ctx, s, func(tx *sql.Tx) error {
			if err := owner.checkStorageIdentity(); err != nil {
				return err
			}
			r := repository{ctx: ctx, tx: tx}
			instance, err := r.resolveRuntimeScope(scope)
			if err != nil || instance == "" {
				return err
			}
			err = tx.QueryRowContext(ctx, `SELECT coalesce((SELECT generation FROM runtime_v4_owner_state
				WHERE instance_id=?), '')`, instance).Scan(&cut.generation)
			if err != nil {
				return err
			}
			if cut.generation != "" {
				cut.inventory, err = r.nativeInventoryDigest(instance)
			} else {
				cut.inventory, err = legacyInventoryDigest(ctx, tx, instance)
			}
			if err != nil {
				return err
			}
			if cut.generation == currentGeneration {
				cut.current = r.checkNativeOwnerState(instance, currentGeneration) == nil
			}
			var stage string
			var release bool
			var recorded []byte
			err = tx.QueryRowContext(ctx, `SELECT c.stage, c.assessment, r.claim_id IS NOT NULL,
				c.instance_revision=(SELECT revision FROM runtime_instances WHERE id=c.instance_id)
				FROM runtime_recovery_claims c
				LEFT JOIN runtime_recovery_releases r ON r.instance_id=c.instance_id AND r.claim_id=c.id
				AND r.claim_revision=c.revision AND r.instance_revision=c.instance_revision AND r.release_generation=c.issuer_generation
				WHERE c.instance_id=? ORDER BY c.ordinal DESC LIMIT 1`, instance).Scan(&stage, &recorded, &release, &cut.status.CurrentRelease)
			if errors.Is(err, sql.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			if stage != "released" || !release {
				cut.status.State = "deferred"
				cut.current = false
				return nil
			}
			cut.status.State = "verified_release"
			var pin legacyClaimAssessment
			if err := json.Unmarshal(recorded, &pin); err != nil {
				return err
			}
			if pin.Scope.InstanceID != instance || pin.Scope.WorkspaceID != scope.WorkspaceID || pin.Scope.ConfigurationID != scope.ConfigurationID {
				return ErrRuntimeConflict
			}
			if pin.Classification == runtimerecoveryassessment.CommandOnly || len(pin.Aggregate.Attempts) == 0 {
				return nil
			}
			projected, err := projectedLegacyAttempt(pin)
			if err != nil {
				return err
			}
			history := projected.Attempts[len(projected.Attempts)-1]
			cut.status.AttemptID, cut.status.Basis = history.ID, history.TerminalBasis
			return nil
		})
		return cut, err
	}
	first, err := read()
	if err != nil {
		if startupRecoveryFatal(err) {
			return unavailable, false, nil
		}
		return nil, false, err
	}
	available := first.current
	if !available && first.status.State != "deferred" {
		if first.generation != "" {
			_, err = s.qualifyNativeCleanScope(ctx, scope, owner.path, owner.config, owner.storage, owner.authority)
			available = err == nil
		} else {
			var classification runtimerecoveryassessment.Classification
			classification, err = s.AssessLegacyRecovery(ctx, scope, owner.path, owner.config, owner.storage, owner.authority)
			available = err == nil && classification == runtimerecoveryassessment.Clean
		}
		if startupRecoveryFatal(err) {
			owner.fenceStorageError(err)
			return unavailable, false, nil
		}
		if !available && first.status.State == "verified_release" {
			_, err = s.verifyLegacyRelease(ctx, scope, owner.path, owner.config, owner.storage, owner.authority)
			available = err == nil
			if startupRecoveryFatal(err) {
				owner.fenceStorageError(err)
				return unavailable, false, nil
			}
		}
	}
	second, err := read()
	if err != nil || first != second || owner.root.RevalidateCurrentObservation(owner.current) != nil || !available {
		return unavailable, false, nil
	}
	if first.status.State == "" {
		return nil, true, nil
	}
	return &first.status, true, nil
}

// RuntimeProjectionStamp is a detached, comparable stamp for a v4 GET.
type RuntimeProjectionStamp struct {
	instance      runtimeconfigload.RuntimeInstanceID
	inventory     [32]byte
	generation    runtimeidentity.ExecutionGeneration
	claimID       string
	claimStage    string
	claimRev      runtimeidentity.Revision
	currentSource bool
}

// ReadRuntimeProjectionStamp guards a composed lifecycle, recovery and command
// observation against changes to the complete durable scope.
func (s *Store) ReadRuntimeProjectionStamp(ctx context.Context, scope RuntimeScope) (RuntimeProjectionStamp, error) {
	var stamp RuntimeProjectionStamp
	owner := s.nativeRuntime.Load()
	if owner == nil {
		return stamp, nil
	}
	err := inTransaction(ctx, s, func(tx *sql.Tx) error {
		if err := owner.checkStorageIdentity(); err != nil {
			return err
		}
		stamp.currentSource = owner.root.RevalidateCurrentObservation(owner.current) == nil
		r := repository{ctx: ctx, tx: tx}
		var err error
		stamp.instance, err = r.resolveRuntimeScope(scope)
		if err != nil || stamp.instance == "" {
			return err
		}
		stamp.inventory, err = r.nativeInventoryDigest(stamp.instance)
		if err != nil {
			return err
		}
		err = tx.QueryRowContext(ctx, `SELECT coalesce((SELECT generation FROM runtime_v4_owner_state
			WHERE instance_id=?), '')`, stamp.instance).Scan(&stamp.generation)
		if err != nil {
			return err
		}
		var rev []byte
		err = tx.QueryRowContext(ctx, `SELECT id, stage, revision FROM runtime_recovery_claims
			WHERE instance_id=? ORDER BY ordinal DESC LIMIT 1`, stamp.instance).Scan(&stamp.claimID, &stamp.claimStage, &rev)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		stamp.claimRev, err = decodeRecoveryRevision(rev)
		return err
	})
	return stamp, err
}
