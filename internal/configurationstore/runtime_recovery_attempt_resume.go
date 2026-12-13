package configurationstore

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"reflect"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

func (s *Store) legacyResolvedStage(ctx context.Context, scope RuntimeScope) (string, error) {
	var stage string
	err := inTransaction(ctx, s, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `SELECT coalesce((SELECT c.stage FROM runtime_recovery_claims c
			JOIN runtime_instances i ON i.id=c.instance_id JOIN configurations f ON f.id=i.configuration_id
			WHERE f.workspace_id=? AND f.id=? AND c.instance_id=?
			AND c.stage IN ('attempt_resolved', 'commands_resolved')), '')`,
			key(scope.WorkspaceID), key(scope.ConfigurationID), scope.InstanceID).Scan(&stage)
	})
	return stage, err
}

// resumeLegacyAfterClosure qualifies the durable Attempt closure separately
// from pristine v3 facts. The complete primitive command set must still be
// identical to the one pinned before the first Claim.
func (s *Store) resumeLegacyAfterClosure(ctx context.Context, state *legacyRecoveryPermitState,
	domain runtimecontainment.Domain, stage string) (legacyReconciliationCut, error) {
	var zero legacyReconciliationCut
	var prior legacyClaimReceipt
	var pin legacyClaimAssessment
	var creation runtimeidentity.ExecutionGeneration
	var recorded, progress []byte
	var digest [32]byte
	var history []legacyTakeover
	err := inTransaction(ctx, s, func(tx *sql.Tx) error {
		if err := checkOperationalStorageIdentity(s.file, state.path, state.config, state.storage); err != nil {
			return err
		}
		var rev, instance []byte
		err := tx.QueryRowContext(ctx, `SELECT c.id, c.issuer_generation, c.issuer_incarnation, c.revision, c.instance_revision,
			c.assessment, c.progress_inventory, c.creation_generation
			FROM runtime_recovery_claims c JOIN runtime_instances i ON i.id=c.instance_id
			JOIN configurations f ON f.id=i.configuration_id
			WHERE f.workspace_id=? AND f.id=? AND i.id=? AND c.stage=? AND c.instance_revision=i.revision
			AND NOT EXISTS (SELECT 1 FROM runtime_recovery_releases r
				WHERE r.instance_id=c.instance_id AND r.claim_id=c.id)`,
			key(state.scope.WorkspaceID), key(state.scope.ConfigurationID), state.scope.InstanceID, stage).Scan(
			&prior.ID, &prior.IssuerGeneration, &prior.Incarnation, &rev, &instance, &recorded, &progress, &creation)
		if err != nil {
			return err
		}
		if prior.Revision, err = decodeRecoveryRevision(rev); err != nil {
			return err
		}
		if prior.InstanceRevision, err = decodeRecoveryRevision(instance); err != nil {
			return err
		}
		prior.AssessmentHash = sha256.Sum256(recorded)
		if err := json.Unmarshal(recorded, &pin); err != nil {
			return err
		}
		if (pin.Format != 1 && pin.Format != 2) || pin.Scope != state.scope || pin.Storage != state.storage ||
			pin.Aggregate.ID != state.scope.InstanceID {
			return ErrRuntimeConflict
		}
		r := repository{ctx: ctx, tx: tx}
		if err := verifyPinnedRecoveryProvenance(r, pin, ""); err != nil {
			return err
		}
		if err := revalidateLegacyReconciliationProjection(r, pin, true, stage == "commands_resolved"); err != nil {
			return err
		}
		if stage == "commands_resolved" {
			if err := r.checkNativeRecoveredCommands(pin, prior.ID); err != nil {
				return err
			}
		}
		digest, err = legacyInventoryDigest(ctx, tx, state.scope.InstanceID)
		if err != nil {
			return err
		}
		if !bytes.Equal(digest[:], progress) {
			return ErrRuntimeConflict
		}
		history, err = readLegacyTakeovers(r, state.scope, prior.ID)
		return err
	})
	if err != nil {
		return zero, err
	}
	if !validLegacyTakeoverChainAtStage(creation, prior, history, legacyClosureCount(stage)) || prior.Revision == ^runtimeidentity.Revision(0) {
		return zero, ErrRuntimeConflict
	}
	for _, generation := range pin.Producers {
		if state.authority.ReadGeneration(ctx, domain, string(generation)).Kind() != runtimecontainment.EvidenceGenerationTerminated {
			return zero, ErrRuntimeBlocked
		}
	}
	for _, edge := range history {
		if state.authority.ReadGeneration(ctx, domain, string(edge.priorGeneration)).Kind() != runtimecontainment.EvidenceGenerationTerminated {
			return zero, ErrRuntimeBlocked
		}
	}
	if state.authority.ReadGeneration(ctx, domain, string(prior.IssuerGeneration)).Kind() != runtimecontainment.EvidenceGenerationTerminated ||
		!state.authority.MatchesOperationalDeployment(ctx, state.config) {
		return zero, ErrRuntimeBlocked
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return zero, err
	}
	next := prior
	next.Revision++
	next.IssuerGeneration = runtimeidentity.ExecutionGeneration(state.authority.CurrentGeneration())
	next.Incarnation = hex.EncodeToString(nonce[:])
	cut := legacyReconciliationCut{claim: next, stage: stage, inventory: digest}
	err = s.updateLegacyClaimIssuer(ctx, state.path, state.config, pin, prior, next, creation, history, recorded,
		cut.stage, progress, digest, state.root, state.current)
	if err := s.confirmLegacyReconciliation(ctx, state, cut, err); err != nil {
		return zero, err
	}
	confirmed := append(history, legacyTakeover{
		priorRevision: prior.Revision, priorGeneration: prior.IssuerGeneration, priorIncarnation: prior.Incarnation,
		newRevision: next.Revision, newGeneration: next.IssuerGeneration, newIncarnation: next.Incarnation,
	})
	err = inTransaction(ctx, s, func(tx *sql.Tx) error {
		history, err := readLegacyTakeovers(repository{ctx: ctx, tx: tx}, state.scope, next.ID)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(history, confirmed) {
			return ErrRuntimeConflict
		}
		return nil
	})
	return cut, err
}
