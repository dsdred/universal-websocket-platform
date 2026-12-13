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
	"github.com/dsdred/universal-websocket-platform/internal/runtimecoordination"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

// resumeInitialLegacyClaim takes over a claim whose lifecycle and command
// records have not yet been changed. Later stages need their own validators.
func (s *Store) resumeInitialLegacyClaim(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (legacyClaimReceipt, error) {
	var zero legacyClaimReceipt
	snapshot, err := s.readOriginalRecoveryScope(ctx, scope, path, config, expected, authority)
	if err != nil {
		return zero, err
	}
	var claim RecoveryClaimHistory
	for _, observed := range snapshot.Claims {
		if observed.Stage == "released" {
			continue
		}
		if claim.ID != "" || observed.Stage != "claimed" || observed.Release != nil {
			return zero, ErrRuntimeBlocked
		}
		claim = observed
	}
	if claim.ID == "" {
		return zero, ErrRuntimeBlocked
	}
	prior := legacyClaimReceipt{ID: claim.ID, Revision: claim.Revision, IssuerGeneration: claim.IssuerGeneration, InstanceRevision: claim.InstanceRevision}
	var creation runtimeidentity.ExecutionGeneration
	var recorded []byte
	var history []legacyTakeover
	err = inTransaction(ctx, s, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `SELECT creation_generation, issuer_incarnation, assessment
			FROM runtime_recovery_claims WHERE instance_id=? AND id=? AND revision=? AND issuer_generation=?
			AND instance_revision=? AND stage='claimed'`, scope.InstanceID, prior.ID, key(uint64(prior.Revision)),
			prior.IssuerGeneration, key(uint64(prior.InstanceRevision))).Scan(&creation, &prior.Incarnation, &recorded)
		if err != nil {
			return err
		}
		history, err = readLegacyTakeovers(repository{ctx: ctx, tx: tx}, scope, prior.ID)
		return err
	})
	if err != nil {
		return zero, err
	}
	prior.AssessmentHash = sha256.Sum256(recorded)
	var original legacyClaimAssessment
	if err := json.Unmarshal(recorded, &original); err != nil {
		return zero, err
	}
	pin := newClaimAssessment(scope, expected, snapshot, original.Classification)
	encoded, err := json.Marshal(pin)
	if err != nil {
		return zero, err
	}
	if !bytes.Equal(encoded, recorded) || pin.Aggregate.Revision != prior.InstanceRevision || prior.Revision == ^runtimeidentity.Revision(0) {
		return zero, ErrRuntimeConflict
	}
	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil {
		return zero, err
	}
	if !validLegacyTakeoverChain(creation, prior, history) {
		return zero, ErrRuntimeConflict
	}
	for _, entry := range history {
		if authority.ReadGeneration(ctx, domain, string(entry.priorGeneration)).Kind() != runtimecontainment.EvidenceGenerationTerminated {
			return zero, ErrRuntimeBlocked
		}
	}
	if authority.ReadGeneration(ctx, domain, string(prior.IssuerGeneration)).Kind() != runtimecontainment.EvidenceGenerationTerminated {
		return zero, ErrRuntimeBlocked
	}
	current, err := authority.InspectCoordination(ctx, domain)
	if err != nil {
		return zero, err
	}
	root, err := authority.CoordinationRoot(domain)
	if err != nil {
		return zero, err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return zero, err
	}
	next := prior
	next.Revision++
	next.IssuerGeneration = runtimeidentity.ExecutionGeneration(authority.CurrentGeneration())
	next.Incarnation = hex.EncodeToString(nonce[:])
	err = s.updateLegacyClaimIssuer(ctx, path, config, pin, prior, next, creation, history, encoded, "claimed", nil, snapshot.inventory, root, current)
	return s.finishLegacyClaimTransition(ctx, path, config, pin, next, creation, &prior, encoded, authority, root, current, err)
}

func (s *Store) updateLegacyClaimIssuer(ctx context.Context, path string, config runtimecontainment.LocalConfig, pin legacyClaimAssessment,
	prior, next legacyClaimReceipt, creation runtimeidentity.ExecutionGeneration, history []legacyTakeover, assessment []byte, stage string, progress []byte, inventoryHash [32]byte, root *runtimecoordination.AuthorityFence,
	current runtimecoordination.CurrentObservation) error {
	return inTransaction(ctx, s, func(tx *sql.Tx) error {
		if err := checkOperationalStorageIdentity(s.file, path, config, pin.Storage); err != nil {
			return err
		}
		if err := verifyPinnedRecoveryProvenance(repository{ctx: ctx, tx: tx}, pin, ""); err != nil {
			return err
		}
		inventory, err := legacyInventoryDigest(ctx, tx, pin.Scope.InstanceID)
		if err != nil {
			return err
		}
		if inventory != inventoryHash {
			return ErrRuntimeConflict
		}
		now, err := readLegacyTakeovers(repository{ctx: ctx, tx: tx}, pin.Scope, prior.ID)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(history, now) {
			return ErrRuntimeConflict
		}
		if err := root.RevalidateCurrentObservation(current); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `UPDATE runtime_recovery_claims
			SET revision=?, issuer_generation=?, issuer_incarnation=?
			WHERE instance_id=? AND id=? AND stage=? AND progress_inventory IS ? AND revision=? AND instance_revision=?
			AND issuer_generation=? AND issuer_incarnation=? AND creation_generation=? AND assessment=?
			AND NOT EXISTS (SELECT 1 FROM runtime_recovery_releases r
				WHERE r.instance_id=runtime_recovery_claims.instance_id AND r.claim_id=runtime_recovery_claims.id)`,
			key(uint64(next.Revision)), next.IssuerGeneration, next.Incarnation, pin.Scope.InstanceID, prior.ID, stage, progress,
			key(uint64(prior.Revision)), key(uint64(prior.InstanceRevision)), prior.IssuerGeneration, prior.Incarnation, creation, assessment)
		if err := requireRow(result, err, ErrRuntimeConflict); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO runtime_recovery_takeovers
			(instance_id, claim_id, prior_revision, prior_generation, prior_incarnation, new_revision, new_generation, new_incarnation)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, pin.Scope.InstanceID, prior.ID, key(uint64(prior.Revision)), prior.IssuerGeneration,
			prior.Incarnation, key(uint64(next.Revision)), next.IssuerGeneration, next.Incarnation)
		return err
	})
}

type legacyTakeover struct {
	priorRevision    runtimeidentity.Revision
	priorGeneration  runtimeidentity.ExecutionGeneration
	priorIncarnation string
	newRevision      runtimeidentity.Revision
	newGeneration    runtimeidentity.ExecutionGeneration
	newIncarnation   string
}

func readLegacyTakeovers(r repository, scope RuntimeScope, id string) ([]legacyTakeover, error) {
	return listRows(r, `SELECT prior_revision, prior_generation, prior_incarnation, new_revision, new_generation, new_incarnation
		FROM runtime_recovery_takeovers WHERE instance_id=? AND claim_id=? ORDER BY new_revision`,
		func(row scanner) (legacyTakeover, error) {
			var entry legacyTakeover
			var prior, next []byte
			if err := row.Scan(&prior, &entry.priorGeneration, &entry.priorIncarnation,
				&next, &entry.newGeneration, &entry.newIncarnation); err != nil {
				return legacyTakeover{}, err
			}
			var err error
			if entry.priorRevision, err = decodeRecoveryRevision(prior); err != nil {
				return legacyTakeover{}, err
			}
			entry.newRevision, err = decodeRecoveryRevision(next)
			return entry, err
		}, scope.InstanceID, id)
}

func validLegacyTakeoverChain(creation runtimeidentity.ExecutionGeneration, current legacyClaimReceipt, history []legacyTakeover) bool {
	return validLegacyTakeoverChainAtStage(creation, current, history, 0)
}

func validLegacyTakeoverChainAtStage(creation runtimeidentity.ExecutionGeneration, current legacyClaimReceipt, history []legacyTakeover, closureCuts runtimeidentity.Revision) bool {
	revision, generation := runtimeidentity.Revision(1), creation
	incarnation := current.Incarnation
	if len(history) > 0 {
		incarnation = history[0].priorIncarnation
	}
	seen := map[runtimeidentity.ExecutionGeneration]bool{creation: true}
	for _, edge := range history {
		if edge.priorRevision < revision || edge.priorRevision-revision > closureCuts ||
			edge.priorGeneration != generation || edge.priorIncarnation != incarnation ||
			edge.priorRevision == ^runtimeidentity.Revision(0) || edge.newRevision != edge.priorRevision+1 || seen[edge.newGeneration] || edge.newIncarnation == incarnation {
			return false
		}
		closureCuts -= edge.priorRevision - revision
		seen[edge.newGeneration] = true
		revision, generation, incarnation = edge.newRevision, edge.newGeneration, edge.newIncarnation
	}
	return current.Revision >= revision && current.Revision-revision == closureCuts && current.IssuerGeneration == generation && current.Incarnation == incarnation
}
