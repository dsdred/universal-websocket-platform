package configurationstore

import (
	"context"
	"crypto/sha256"
	"database/sql"

	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

// LegacyRecoverySnapshot is detached, read-only assessment input. The
// observations hold no permit or continuing execution authority.
type LegacyRecoverySnapshot struct {
	Aggregate        runtimeidentity.StoredAggregate
	Attempts         []RecoveryAttemptDetail
	Commands         []RuntimeCommand
	Claims           []RecoveryClaimHistory
	Producers        LegacyProducerObservation
	inventory        [sha256.Size]byte
	nativeInventory  [sha256.Size]byte
	nativeProvenance [sha256.Size]byte
}

// RecoveryAttemptDetail carries v3 facts not present in the aggregate view.
type RecoveryAttemptDetail struct {
	ID      runtimeconfigload.LaunchAttemptID
	Ordinal int
	Ready   bool
}

// RecoveryClaimHistory carries each observed claim and its optional release,
// including exact revisions for future conditional operations.
type RecoveryClaimHistory struct {
	ID               string
	IssuerGeneration runtimeidentity.ExecutionGeneration
	Revision         runtimeidentity.Revision
	InstanceRevision runtimeidentity.Revision
	Stage            string
	Release          *RecoveryReleaseFact
}

// RecoveryReleaseFact contains the durable release identity and final revisions.
type RecoveryReleaseFact struct {
	Generation       runtimeidentity.ExecutionGeneration
	ClaimRevision    runtimeidentity.Revision
	InstanceRevision runtimeidentity.Revision
}

// ReadLegacyRecoverySnapshot reads complete scoped owner, primitive command,
// claim and release facts at one qualified SQLite transaction cut. Only
// unchanged imported legacy facts and their verified prior producers are
// supported by this entry point.
func (s *Store) ReadLegacyRecoverySnapshot(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (LegacyRecoverySnapshot, error) {
	producers, err := s.ObserveLegacyProducerOrigins(ctx, scope, path, config, expected, authority)
	if err != nil {
		return LegacyRecoverySnapshot{}, err
	}
	snapshot := LegacyRecoverySnapshot{Producers: producers}
	err = inTransaction(ctx, s, func(tx *sql.Tx) error {
		if err := s.checkMatchedLegacyInventory(ctx, tx, scope, path, config, expected); err != nil {
			return err
		}
		var err error
		snapshot, err = (repository{ctx: ctx, tx: tx}).readRecoveryFacts(scope)
		snapshot.Producers = producers
		return err
	})
	if err != nil {
		return LegacyRecoverySnapshot{}, err
	}
	if !authority.MatchesOperationalDeployment(ctx, config) {
		return LegacyRecoverySnapshot{}, ErrRuntimeBlocked
	}
	return snapshot, nil
}

func (r repository) readRecoveryFacts(scope RuntimeScope) (LegacyRecoverySnapshot, error) {
	var snapshot LegacyRecoverySnapshot
	var err error
	snapshot.inventory, err = legacyInventoryDigest(r.ctx, r.tx, scope.InstanceID)
	if err != nil {
		return LegacyRecoverySnapshot{}, err
	}
	snapshot.Aggregate, err = r.readRuntimeAggregate(scope.InstanceID)
	if err != nil {
		return LegacyRecoverySnapshot{}, err
	}
	snapshot.Attempts, err = listRows(r, "SELECT id, ordinal, ready FROM runtime_attempts WHERE instance_id=? ORDER BY ordinal",
		func(row scanner) (RecoveryAttemptDetail, error) {
			var detail RecoveryAttemptDetail
			err := row.Scan(&detail.ID, &detail.Ordinal, &detail.Ready)
			return detail, err
		}, scope.InstanceID)
	if err != nil {
		return LegacyRecoverySnapshot{}, err
	}
	snapshot.Commands, err = listRows(r, runtimeCommandFacts+" WHERE instance_id=? ORDER BY operation, command_key",
		func(row scanner) (RuntimeCommand, error) { return scanRuntimeCommand(row, scope.InstanceID) }, scope.InstanceID)
	if err != nil {
		return LegacyRecoverySnapshot{}, err
	}
	snapshot.Claims, err = listRows(r, recoveryClaimFacts, scanRecoveryClaim, scope.InstanceID)
	return snapshot, err
}

const recoveryClaimFacts = `SELECT c.id, c.issuer_generation, c.revision, c.instance_revision, c.stage,
	r.release_generation, r.claim_revision, r.instance_revision
	FROM runtime_recovery_claims c
	LEFT JOIN runtime_recovery_releases r ON r.instance_id=c.instance_id AND r.claim_id=c.id
	WHERE c.instance_id=? ORDER BY c.id`

func scanRecoveryClaim(row scanner) (RecoveryClaimHistory, error) {
	var claim RecoveryClaimHistory
	var generation sql.NullString
	var revision, instanceRevision, releasedClaim, releasedInstance []byte
	err := row.Scan(&claim.ID, &claim.IssuerGeneration, &revision, &instanceRevision, &claim.Stage,
		&generation, &releasedClaim, &releasedInstance)
	if err != nil {
		return RecoveryClaimHistory{}, err
	}
	if claim.Revision, err = decodeRecoveryRevision(revision); err != nil {
		return RecoveryClaimHistory{}, err
	}
	if claim.InstanceRevision, err = decodeRecoveryRevision(instanceRevision); err != nil {
		return RecoveryClaimHistory{}, err
	}
	if generation.Valid {
		release := &RecoveryReleaseFact{Generation: runtimeidentity.ExecutionGeneration(generation.String)}
		if release.ClaimRevision, err = decodeRecoveryRevision(releasedClaim); err != nil {
			return RecoveryClaimHistory{}, err
		}
		if release.InstanceRevision, err = decodeRecoveryRevision(releasedInstance); err != nil {
			return RecoveryClaimHistory{}, err
		}
		claim.Release = release
	}
	return claim, nil
}

func decodeRecoveryRevision(raw []byte) (runtimeidentity.Revision, error) {
	revision, err := decodeKey(raw)
	return runtimeidentity.Revision(revision), err
}
