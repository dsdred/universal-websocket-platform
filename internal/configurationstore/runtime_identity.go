package configurationstore

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

func (s *Store) ReadRuntimeAggregate(id runtimeconfigload.RuntimeInstanceID) (runtimeidentity.StoredAggregate, error) {
	return execute(context.Background(), s, func(repos repositories) (runtimeidentity.StoredAggregate, error) {
		return repos.configurations.repository.readRuntimeAggregate(id)
	})
}

func (s *Store) UpdateRuntimeAggregate(id runtimeconfigload.RuntimeInstanceID, apply func(*runtimeidentity.StoredAggregate) error) error {
	ctx := context.Background()
	return inTransaction(ctx, s, func(tx *sql.Tx) error {
		r := repository{ctx: ctx, tx: tx}
		version, err := readSchemaVersion(ctx, tx)
		if err != nil {
			return err
		}
		if version == recoverySchemaVersion {
			return ErrRuntimeBlocked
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
		if after.ID != id || before.ConfigurationID != after.ConfigurationID || before.WorkspaceID != after.WorkspaceID ||
			after.Revision != before.Revision+1 || len(after.Attempts) < len(before.Attempts) || len(after.Attempts) > len(before.Attempts)+1 {
			return runtimeidentity.ErrIncoherentAttemptSnapshot
		}
		if err := r.saveRuntimeAttempts(before, after); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `UPDATE runtime_instances SET desired=?, actual=?, revision=? WHERE id=? AND revision=?`,
			after.Desired, after.Actual, key(uint64(after.Revision)), id, key(uint64(before.Revision)))
		return requireRow(result, err, runtimeidentity.ErrStaleRevision)
	})
}

func (r repository) readRuntimeAggregate(id runtimeconfigload.RuntimeInstanceID) (runtimeidentity.StoredAggregate, error) {
	aggregate := runtimeidentity.StoredAggregate{ID: id}
	var workspace, config, revision []byte
	err := r.tx.QueryRowContext(r.ctx, `SELECT c.workspace_id, c.id, i.revision, i.desired, i.actual
		FROM runtime_instances i JOIN configurations c ON c.id=i.configuration_id WHERE i.id=?`, id).
		Scan(&workspace, &config, &revision, &aggregate.Desired, &aggregate.Actual)
	if errors.Is(err, sql.ErrNoRows) {
		err = runtimeidentity.ErrInstanceNotFound
	}
	if err != nil {
		return aggregate, err
	}
	if aggregate.WorkspaceID, err = decodeKey(workspace); err != nil {
		return aggregate, err
	}
	if aggregate.ConfigurationID, err = decodeKey(config); err != nil {
		return aggregate, err
	}
	rev, err := decodeKey(revision)
	if err != nil {
		return aggregate, err
	}
	aggregate.Revision = runtimeidentity.Revision(rev)
	aggregate.Attempts, err = listRows(r, `SELECT id, version_id, phase, coalesce(stop_claimed_from, ''),
		coalesce(execution_generation, ''), coalesce(terminal_basis, '') FROM runtime_attempts
		WHERE instance_id=? ORDER BY ordinal`, scanRuntimeAttempt, id)
	return aggregate, err
}

func scanRuntimeAttempt(row scanner) (runtimeidentity.StoredAttempt, error) {
	var attempt runtimeidentity.StoredAttempt
	var encodedVersion []byte
	err := row.Scan(&attempt.ID, &encodedVersion, &attempt.Phase, &attempt.StopClaimedFrom, &attempt.Generation, &attempt.TerminalBasis)
	if err == nil {
		attempt.VersionID, err = decodeKey(encodedVersion)
	}
	return attempt, err
}

func (r repository) saveRuntimeAttempts(before, after runtimeidentity.StoredAggregate) error {
	for i, attempt := range after.Attempts {
		if i >= len(before.Attempts) {
			result, err := r.tx.ExecContext(r.ctx, `INSERT INTO runtime_attempts(instance_id, id, ordinal, version_id, phase)
				SELECT ?, ?, ?, v.id, ? FROM versions v WHERE v.configuration_id=? AND v.id=?
				AND EXISTS(SELECT 1 FROM runtime_commands cmd WHERE cmd.instance_id=? AND
					cmd.operation='start' AND cmd.outcome IS NULL AND cmd.start_version=v.id AND cmd.start_attempt IS NULL)`,
				after.ID, attempt.ID, i+1, attempt.Phase, key(after.ConfigurationID), key(attempt.VersionID), after.ID)
			if err := requireRow(result, err, ErrRuntimeBlocked); err != nil {
				return err
			}
			linked, err := r.tx.ExecContext(r.ctx, `UPDATE runtime_commands SET start_attempt=?1
				WHERE instance_id=?2 AND operation='start' AND outcome IS NULL AND start_version=?3 AND start_attempt IS NULL`,
				attempt.ID, after.ID, key(attempt.VersionID))
			if err := requireRow(linked, err, ErrRuntimeBlocked); err != nil {
				return err
			}
			continue
		}
		previous := before.Attempts[i]
		if previous == attempt {
			continue
		}
		if previous.ID != attempt.ID || previous.VersionID != attempt.VersionID || previous.TerminalBasis != "" ||
			(previous.Generation != "" && previous.Generation != attempt.Generation) {
			return runtimeidentity.ErrIncoherentAttemptSnapshot
		}
		if previous.Generation != attempt.Generation {
			var claimed bool
			err := r.tx.QueryRowContext(r.ctx, `SELECT EXISTS(SELECT 1 FROM runtime_commands
				WHERE instance_id=? AND operation='start' AND outcome IS NULL AND start_attempt=? AND claim_generation=?)`,
				after.ID, attempt.ID, attempt.Generation).Scan(&claimed)
			if err != nil {
				return err
			}
			if !claimed {
				return ErrRuntimeBlocked
			}
		}
		result, err := r.tx.ExecContext(r.ctx, `UPDATE runtime_attempts SET phase=?, ready=MAX(ready, ?='running'), stop_claimed_from=NULLIF(?, ''),
			execution_generation=NULLIF(?, ''), terminal_basis=NULLIF(?, '') WHERE instance_id=? AND id=?`,
			attempt.Phase, attempt.Phase, attempt.StopClaimedFrom, attempt.Generation, attempt.TerminalBasis, after.ID, attempt.ID)
		if err := requireRow(result, err, runtimeidentity.ErrAttemptNotFound); err != nil {
			return err
		}
	}
	return nil
}
