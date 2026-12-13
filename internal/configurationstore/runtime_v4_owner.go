package configurationstore

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"reflect"

	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecoordination"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

// nativeRuntimeOwner is the qualified backend for typed DP-014 Owner calls.
// The ordinary unqualified Store continues to reject all v4 Owner writes.
type nativeRuntimeOwner struct {
	*Store
	path      string
	config    runtimecontainment.LocalConfig
	storage   runtimecontainment.OperationalStorageIdentity
	authority *runtimecontainment.ActiveAuthority
	root      *runtimecoordination.AuthorityFence
	current   runtimecoordination.CurrentObservation
}

func (s *Store) nativeOwner(ctx context.Context, path string, config runtimecontainment.LocalConfig,
	storage runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (*nativeRuntimeOwner, error) {
	if !authority.MatchesOperationalDeployment(ctx, config) {
		return nil, ErrRuntimeBlocked
	}
	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil {
		return nil, err
	}
	current, err := authority.InspectCoordination(ctx, domain)
	if err != nil {
		return nil, err
	}
	root, err := authority.CoordinationRoot(domain)
	if err != nil {
		return nil, err
	}
	return &nativeRuntimeOwner{s, path, config, storage, authority, root, current}, nil
}

func (o *nativeRuntimeOwner) fenceStorageError(err error) error {
	if errors.Is(err, errOperationalStorageIdentity) {
		o.authority.FenceOperationalDeployment(o.config)
	}
	return err
}

func (o *nativeRuntimeOwner) checkStorageIdentity() error {
	return o.fenceStorageError(checkOperationalStorageIdentity(o.file, o.path, o.config, o.storage))
}

func (o *nativeRuntimeOwner) UpdateRuntimeAggregate(id runtimeconfigload.RuntimeInstanceID, apply func(*runtimeidentity.StoredAggregate) error) error {
	ctx := context.Background()
	if !o.authority.MatchesOperationalDeployment(ctx, o.config) {
		return ErrRuntimeBlocked
	}
	generation := runtimeidentity.ExecutionGeneration(o.authority.CurrentGeneration())
	var observedCandidate runtimeidentity.StoredAggregate
	var candidateOperation string
	var candidateAttempt runtimeconfigload.LaunchAttemptID
	err := inTransaction(ctx, o.Store, func(tx *sql.Tx) error {
		if err := o.checkStorageIdentity(); err != nil {
			return err
		}
		r := repository{ctx: ctx, tx: tx}
		if err := r.checkNativeOwnerState(id, generation); err != nil {
			return err
		}
		before, err := r.readRuntimeAggregate(id)
		if err != nil {
			return err
		}
		after := before
		after.Attempts = append([]runtimeidentity.StoredAttempt(nil), before.Attempts...)
		if err := apply(&after); err != nil {
			return err
		}
		if before.Revision == after.Revision {
			return nil
		}
		if before.ID != after.ID || before.ConfigurationID != after.ConfigurationID || before.WorkspaceID != after.WorkspaceID ||
			after.Revision != before.Revision+1 {
			return runtimeidentity.ErrIncoherentAttemptSnapshot
		}
		attempt, operation, err := nativeOwnerOperation(before, after, generation)
		if err != nil {
			return err
		}
		if err := o.root.RevalidateCurrentObservation(o.current); err != nil {
			return err
		}
		if err := r.saveRuntimeAttempts(before, after); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `UPDATE runtime_instances SET desired=?, actual=?, revision=? WHERE id=? AND revision=?`,
			after.Desired, after.Actual, key(uint64(after.Revision)), id, key(uint64(before.Revision)))
		if err := requireRow(result, err, ErrRuntimeConflict); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO runtime_v4_owner_origins
			(instance_id, attempt_id, operation, generation, before_revision, after_revision) VALUES (?, ?, ?, ?, ?, ?)`,
			id, attempt, operation, generation, key(uint64(before.Revision)), key(uint64(after.Revision)))
		if err != nil {
			return err
		}
		if err := r.updateNativeOwnerState(id, generation); err != nil {
			return err
		}
		if err := o.root.RevalidateCurrentObservation(o.current); err != nil {
			return err
		}
		observedCandidate, candidateOperation, candidateAttempt = after, operation, attempt
		return nil
	})
	if candidateOperation == "" {
		return err
	}
	readErr := inTransaction(ctx, o.Store, func(tx *sql.Tx) error {
		if err := o.checkStorageIdentity(); err != nil {
			return err
		}
		r := repository{ctx: ctx, tx: tx}
		if err := r.checkNativeOwnerState(id, generation); err != nil {
			return err
		}
		actual, err := r.readRuntimeAggregate(id)
		if err != nil {
			return err
		}
		var exact bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM runtime_v4_owner_origins
			WHERE instance_id=? AND attempt_id=? AND operation=? AND generation=? AND before_revision=? AND after_revision=?)`,
			id, candidateAttempt, candidateOperation, generation, key(uint64(observedCandidate.Revision-1)), key(uint64(observedCandidate.Revision))).Scan(&exact)
		if err != nil {
			return err
		}
		if !exact || !reflect.DeepEqual(actual, observedCandidate) {
			return ErrRuntimeConflict
		}
		return nil
	})
	if readErr != nil {
		return errors.Join(err, readErr)
	}
	if !o.authority.MatchesOperationalDeployment(ctx, o.config) {
		return ErrRuntimeBlocked
	}
	return o.root.RevalidateCurrentObservation(o.current)
}

func (r repository) checkNativeOwnerState(id runtimeconfigload.RuntimeInstanceID, generation runtimeidentity.ExecutionGeneration) error {
	var expected []byte
	err := r.tx.QueryRowContext(r.ctx, `SELECT n.inventory FROM runtime_v4_owner_state n
		WHERE n.instance_id=? AND n.generation=? AND NOT EXISTS (SELECT 1 FROM runtime_recovery_claims c
		WHERE c.instance_id=n.instance_id AND c.stage<>'released')`, id, generation).Scan(&expected)
	if err != nil {
		return err
	}
	current, err := r.nativeInventoryDigest(id)
	if err != nil {
		return err
	}
	if !bytes.Equal(current[:], expected) {
		return ErrRuntimeConflict
	}
	return nil
}

func (r repository) updateNativeOwnerState(id runtimeconfigload.RuntimeInstanceID, generation runtimeidentity.ExecutionGeneration) error {
	inventory, err := r.nativeInventoryDigest(id)
	if err != nil {
		return err
	}
	result, err := r.tx.ExecContext(r.ctx, "UPDATE runtime_v4_owner_state SET inventory=? WHERE instance_id=? AND generation=?", inventory[:], id, generation)
	return requireRow(result, err, ErrRuntimeConflict)
}

func nativeOwnerOperation(before, after runtimeidentity.StoredAggregate, generation runtimeidentity.ExecutionGeneration) (runtimeconfigload.LaunchAttemptID, string, error) {
	oldCount, newCount := len(before.Attempts), len(after.Attempts)
	if newCount == 0 || newCount < oldCount || newCount > oldCount+1 {
		return "", "", ErrRuntimeConflict
	}
	current := after.Attempts[newCount-1]
	if current.Generation != "" && current.Generation != generation {
		return "", "", ErrRuntimeConflict
	}
	oldHistory := oldCount
	if newCount == oldCount {
		oldHistory--
	}
	for i := 0; i < oldHistory; i++ {
		if before.Attempts[i] != after.Attempts[i] {
			return "", "", ErrRuntimeConflict
		}
	}
	if newCount == oldCount+1 && current.Phase == runtimeidentity.AttemptPhaseClaimed && current.Generation == "" {
		return current.ID, "claim", nil
	}
	if newCount != oldCount || before.Attempts[oldCount-1].ID != current.ID {
		return "", "", ErrRuntimeConflict
	}
	prior := before.Attempts[oldCount-1]
	switch {
	case prior.Generation == "" && current.Generation == generation && prior.Phase == current.Phase:
		return current.ID, "bind", nil
	case current.Phase == runtimeidentity.AttemptPhaseRunning && current.Generation == generation:
		return current.ID, "ready", nil
	case current.Phase == runtimeidentity.AttemptPhaseStopping && prior.Phase != current.Phase:
		return current.ID, "stop", nil
	case current.Phase == runtimeidentity.AttemptPhaseStopping && after.Actual == runtimeidentity.ActualStateFailed:
		return current.ID, "stop_failed", nil
	case current.TerminalBasis == runtimeidentity.TerminalCompletionOwnerShutdownCompleted && current.Generation == generation:
		return current.ID, "shutdown_completed", nil
	case current.TerminalBasis == runtimeidentity.TerminalCompletionNoHostProduced:
		return current.ID, "no_host_produced", nil
	default:
		return "", "", ErrRuntimeBlocked
	}
}
