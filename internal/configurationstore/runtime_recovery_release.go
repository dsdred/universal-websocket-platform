package configurationstore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

func (s *Store) finishLegacyRecovery(ctx context.Context, scope RuntimeScope, permit legacyRecoveryPermit) error {
	release, err := s.commitLegacyRelease(ctx, scope, permit)
	return s.completeLegacyRelease(ctx, permit.state, release, err)
}

func (s *Store) commitLegacyRelease(ctx context.Context, scope RuntimeScope, permit legacyRecoveryPermit) (legacyReconciliationCut, error) {
	if permit.state == nil || permit.state.scope != scope {
		return legacyReconciliationCut{}, ErrRuntimeBlocked
	}
	state := permit.state
	commandsCut := legacyReconciliationCut{claim: state.claim, stage: state.stage, inventory: state.progress}
	resumed := state.stage == "commands_resolved"
	if !resumed {
		cut, err := s.reconcileLegacyRecoveryCuts(ctx, scope, permit)
		if err != nil {
			return legacyReconciliationCut{}, err
		}
		commandsCut = cut
	}
	var release legacyReconciliationCut
	work := func(tx *sql.Tx, claim legacyClaimReceipt) error {
		r := repository{ctx: ctx, tx: tx}
		pin, progress, err := readPinnedLegacyReconciliation(r, state, claim)
		if err != nil {
			return err
		}
		digest, err := legacyInventoryDigest(ctx, tx, scope.InstanceID)
		if err != nil {
			return err
		}
		if digest != commandsCut.inventory || !bytes.Equal(progress, digest[:]) {
			return ErrRuntimeConflict
		}
		if err := revalidateLegacyReconciliationProjection(r, pin, true, true); err != nil {
			return err
		}
		if err := r.checkNativeRecoveredCommands(pin, claim.ID); err != nil {
			return err
		}
		candidate, err := advanceLegacyReconciliation(r, scope, claim, claim.InstanceRevision, "commands_resolved", "released")
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO runtime_recovery_releases
			(instance_id, claim_id, claim_revision, instance_revision, release_generation) VALUES (?, ?, ?, ?, ?)`,
			scope.InstanceID, candidate.claim.ID, key(uint64(candidate.claim.Revision)), key(uint64(candidate.claim.InstanceRevision)),
			candidate.claim.IssuerGeneration)
		if err != nil {
			return err
		}
		release = candidate
		return nil
	}
	var err error
	if resumed {
		err = s.useLegacyRecoveryPermit(ctx, scope, permit, work)
	} else {
		err = s.runLegacyRecoveryCut(ctx, state, commandsCut.claim, commandsCut.stage, work)
	}
	return release, err
}

func (s *Store) completeLegacyRelease(ctx context.Context, state *legacyRecoveryPermitState,
	release legacyReconciliationCut, publicationErr error) error {
	if err := s.confirmLegacyReconciliation(ctx, state, release, publicationErr); err != nil {
		return err
	}
	readCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	verified, err := s.verifyLegacyRelease(readCtx, state.scope, state.path, state.config, state.storage, state.authority)
	if err != nil || verified != release {
		return errors.Join(ErrRuntimeConflict, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := state.lifetime.Err(); err != nil {
		return err
	}
	return state.root.RevalidateCurrentObservation(state.current)
}

type legacyReleaseProof struct {
	cut       legacyReconciliationCut
	producers []runtimeidentity.ExecutionGeneration
	history   []legacyTakeover
}

// verifyLegacyRelease observes the immutable terminal handoff under the
// current qualified storage and source. It does not create execution rights.
func (s *Store) verifyLegacyRelease(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (legacyReconciliationCut, error) {
	var zero legacyReconciliationCut
	if !authority.MatchesOperationalDeployment(ctx, config) {
		return zero, ErrRuntimeBlocked
	}
	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil {
		return zero, err
	}
	first, err := s.readLegacyReleaseProof(ctx, scope, path, config, expected)
	if err != nil {
		return zero, err
	}
	for _, producer := range first.producers {
		if authority.ReadGeneration(ctx, domain, string(producer)).Kind() != runtimecontainment.EvidenceGenerationTerminated {
			return zero, ErrRuntimeBlocked
		}
	}
	for _, edge := range first.history {
		if authority.ReadGeneration(ctx, domain, string(edge.priorGeneration)).Kind() != runtimecontainment.EvidenceGenerationTerminated {
			return zero, ErrRuntimeBlocked
		}
	}
	generation := authority.ReadGeneration(ctx, domain, string(first.cut.claim.IssuerGeneration)).Kind()
	if generation != runtimecontainment.EvidenceGenerationLive && generation != runtimecontainment.EvidenceGenerationTerminated {
		return zero, ErrRuntimeBlocked
	}
	second, err := s.readLegacyReleaseProof(ctx, scope, path, config, expected)
	if err != nil {
		return zero, err
	}
	if !reflect.DeepEqual(first, second) || !authority.MatchesOperationalDeployment(ctx, config) {
		return zero, ErrRuntimeConflict
	}
	return second.cut, nil
}

func (s *Store) readLegacyReleaseProof(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity) (legacyReleaseProof, error) {
	var proof legacyReleaseProof
	err := inTransaction(ctx, s, func(tx *sql.Tx) error {
		var err error
		proof, err = s.readLegacyReleaseTx(ctx, tx, scope, path, config, expected)
		return err
	})
	return proof, err
}

func (s *Store) readLegacyReleaseTx(ctx context.Context, tx *sql.Tx, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity) (legacyReleaseProof, error) {
	var proof legacyReleaseProof
	proof.cut.stage = "released"
	err := func() error {
		if err := checkOperationalStorageIdentity(s.file, path, config, expected); err != nil {
			return err
		}
		claim := &proof.cut.claim
		var creation runtimeidentity.ExecutionGeneration
		var rev, instance, raw, progress []byte
		err := tx.QueryRowContext(ctx, `SELECT c.id, c.issuer_generation, c.issuer_incarnation, c.revision, c.instance_revision,
			c.assessment, c.progress_inventory, c.creation_generation
			FROM runtime_recovery_claims c JOIN runtime_recovery_releases r ON r.instance_id=c.instance_id AND r.claim_id=c.id
			JOIN runtime_instances i ON i.id=c.instance_id JOIN configurations f ON f.id=i.configuration_id
			WHERE f.workspace_id=? AND f.id=? AND c.instance_id=? AND c.stage='released'
			AND r.claim_revision=c.revision AND r.instance_revision=c.instance_revision AND c.instance_revision=i.revision
			AND r.release_generation=c.issuer_generation
			AND c.ordinal=(SELECT max(ordinal) FROM runtime_recovery_claims newest WHERE newest.instance_id=c.instance_id)`,
			key(scope.WorkspaceID), key(scope.ConfigurationID), scope.InstanceID).
			Scan(&claim.ID, &claim.IssuerGeneration, &claim.Incarnation, &rev, &instance, &raw, &progress, &creation)
		if err != nil {
			return err
		}
		if claim.Revision, err = decodeRecoveryRevision(rev); err != nil {
			return err
		}
		if claim.InstanceRevision, err = decodeRecoveryRevision(instance); err != nil {
			return err
		}
		claim.AssessmentHash = sha256.Sum256(raw)
		var pin legacyClaimAssessment
		if err := json.Unmarshal(raw, &pin); err != nil {
			return err
		}
		if (pin.Format != 1 && pin.Format != 2) || pin.Scope != scope || pin.Storage != expected || pin.Aggregate.ID != scope.InstanceID {
			return ErrRuntimeConflict
		}
		r := repository{ctx: ctx, tx: tx}
		if err := verifyPinnedRecoveryProvenance(r, pin, claim.ID); err != nil {
			return err
		}
		if err := revalidateLegacyReconciliationProjection(r, pin, true, true); err != nil {
			return err
		}
		if err := r.checkNativeRecoveredCommands(pin, claim.ID); err != nil {
			return err
		}
		proof.cut.inventory, err = legacyInventoryDigest(ctx, tx, scope.InstanceID)
		if err != nil {
			return err
		}
		if !bytes.Equal(proof.cut.inventory[:], progress) {
			return ErrRuntimeConflict
		}
		proof.history, err = readLegacyTakeovers(r, scope, claim.ID)
		if err != nil {
			return err
		}
		if !validLegacyTakeoverChainAtStage(creation, *claim, proof.history, legacyClosureCount("released")) {
			return ErrRuntimeConflict
		}
		proof.producers = pin.Producers
		return nil
	}()
	return proof, err
}
