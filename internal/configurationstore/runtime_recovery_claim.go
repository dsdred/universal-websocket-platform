package configurationstore

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecoordination"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimerecoveryassessment"
)

// legacyClaimAssessment retains the original classified facts after Recovery
// changes the legacy inventory. The fingerprint covers the complete byte-exact
// inventory, and the typed facts retain the original links needed by later cuts.
type legacyClaimAssessment struct {
	Format           int
	Scope            RuntimeScope
	Storage          runtimecontainment.OperationalStorageIdentity
	Classification   runtimerecoveryassessment.Classification
	Inventory        [32]byte
	NativeInventory  [32]byte
	NativeProvenance [32]byte
	Aggregate        runtimeidentity.StoredAggregate
	Attempts         []RecoveryAttemptDetail
	Commands         []RuntimeCommand
	Producers        []runtimeidentity.ExecutionGeneration
}

// legacyClaimReceipt is scoped durable identity only.
type legacyClaimReceipt struct {
	ID               string
	IssuerGeneration runtimeidentity.ExecutionGeneration
	Incarnation      string
	Revision         runtimeidentity.Revision
	InstanceRevision runtimeidentity.Revision
	AssessmentHash   [sha256.Size]byte
}

// commitLegacyRecoveryClaim publishes the first durable claim in a fenced v4
// Store. It is an internal storage cut with no permit or startup caller.
func (s *Store) commitLegacyRecoveryClaim(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (legacyClaimReceipt, error) {
	var zero legacyClaimReceipt
	native, err := s.hasNativeRecoveryScope(ctx, scope)
	if err != nil {
		return zero, err
	}
	assess := s.assessLegacyRecovery
	if native {
		assess = s.assessNativeRecovery
	}
	snapshot, classification, err := assess(ctx, scope, path, config, expected, authority)
	if err != nil {
		return zero, err
	}
	switch classification {
	case runtimerecoveryassessment.CommandOnly, runtimerecoveryassessment.UnboundAttempt,
		runtimerecoveryassessment.ExecutionTerminated, runtimerecoveryassessment.ResourceAbsence,
		runtimerecoveryassessment.ShutdownCompleted:
	default:
		return zero, ErrRuntimeBlocked
	}

	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil {
		return zero, err
	}
	current, err := authority.InspectCoordination(ctx, domain)
	if err != nil {
		return zero, err
	}
	root, err := authority.CoordinationRoot(domain)
	if err != nil {
		return zero, err
	}
	pin := newClaimAssessment(scope, expected, snapshot, classification)
	assessment, err := json.Marshal(pin)
	if err != nil {
		return zero, err
	}
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return zero, err
	}
	candidate := legacyClaimReceipt{
		ID: hex.EncodeToString(nonce[:16]), IssuerGeneration: runtimeidentity.ExecutionGeneration(authority.CurrentGeneration()),
		Incarnation: hex.EncodeToString(nonce[16:]), Revision: 1, InstanceRevision: snapshot.Aggregate.Revision,
		AssessmentHash: sha256.Sum256(assessment),
	}
	if !authority.MatchesOperationalDeployment(ctx, config) {
		return zero, ErrRuntimeBlocked
	}
	err = s.insertLegacyRecoveryClaim(ctx, path, config, pin, candidate, assessment, root, current)
	return s.finishLegacyRecoveryClaim(ctx, path, config, pin, candidate, assessment, authority, root, current, err)
}

func newClaimAssessment(scope RuntimeScope, expected runtimecontainment.OperationalStorageIdentity, snapshot LegacyRecoverySnapshot,
	classification runtimerecoveryassessment.Classification) legacyClaimAssessment {
	format := 1
	if snapshot.nativeInventory != ([32]byte{}) {
		format = 2
	}
	return legacyClaimAssessment{
		Format: format, Scope: scope, Storage: expected, Classification: classification, Inventory: snapshot.inventory,
		NativeInventory: snapshot.nativeInventory, NativeProvenance: snapshot.nativeProvenance, Aggregate: snapshot.Aggregate,
		Attempts: snapshot.Attempts, Commands: snapshot.Commands, Producers: snapshot.Producers.TerminatedGenerations(),
	}
}

func (s *Store) checkOriginalClaimInventory(ctx context.Context, tx *sql.Tx, path string, config runtimecontainment.LocalConfig, pin legacyClaimAssessment) error {
	if err := checkOperationalStorageIdentity(s.file, path, config, pin.Storage); err != nil {
		return err
	}
	return verifyPinnedRecoveryProvenance(repository{ctx: ctx, tx: tx}, pin, "")
}

func (s *Store) finishLegacyRecoveryClaim(ctx context.Context, path string, config runtimecontainment.LocalConfig, pin legacyClaimAssessment,
	candidate legacyClaimReceipt, assessment []byte, authority *runtimecontainment.ActiveAuthority, root *runtimecoordination.AuthorityFence,
	current runtimecoordination.CurrentObservation, publicationErr error) (legacyClaimReceipt, error) {
	return s.finishLegacyClaimTransition(ctx, path, config, pin, candidate, candidate.IssuerGeneration, nil, assessment, authority, root, current, publicationErr)
}

func (s *Store) finishLegacyClaimTransition(ctx context.Context, path string, config runtimecontainment.LocalConfig, pin legacyClaimAssessment,
	candidate legacyClaimReceipt, creation runtimeidentity.ExecutionGeneration, prior *legacyClaimReceipt, assessment []byte, authority *runtimecontainment.ActiveAuthority,
	root *runtimecoordination.AuthorityFence, current runtimecoordination.CurrentObservation, publicationErr error) (legacyClaimReceipt, error) {
	var zero legacyClaimReceipt
	// Inspect the exact candidate after an ambiguous acknowledgment as well.
	// Bound the database operation; the Store still serializes its connection.
	readCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if readErr := s.confirmLegacyRecoveryClaim(readCtx, path, config, pin, candidate, creation, prior, assessment); readErr != nil {
		if errors.Is(readErr, sql.ErrNoRows) && publicationErr != nil {
			return zero, publicationErr
		}
		return zero, errors.Join(publicationErr, readErr)
	}
	if ctx.Err() != nil {
		return zero, ctx.Err()
	}
	if !authority.MatchesOperationalDeployment(ctx, config) {
		return zero, ErrRuntimeBlocked
	}
	if err := root.RevalidateCurrentObservation(current); err != nil {
		return zero, err
	}
	return candidate, nil
}

func (s *Store) insertLegacyRecoveryClaim(ctx context.Context, path string, config runtimecontainment.LocalConfig, pin legacyClaimAssessment,
	candidate legacyClaimReceipt, assessment []byte, root *runtimecoordination.AuthorityFence, current runtimecoordination.CurrentObservation) error {
	return inTransaction(ctx, s, func(tx *sql.Tx) error {
		if err := s.checkLegacyAdmissionWindow(ctx, tx, path, config, pin, root, current); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO runtime_recovery_claims
			(instance_id, id, ordinal, creation_generation, issuer_incarnation, assessment, issuer_generation, revision, instance_revision, stage)
			SELECT i.id, ?, (SELECT coalesce(max(ordinal), 0)+1 FROM runtime_recovery_claims WHERE instance_id=i.id),
				?, ?, ?, ?, ?, i.revision, 'claimed'
			FROM runtime_instances i
			WHERE i.id=? AND i.revision=? AND NOT EXISTS (
				SELECT 1 FROM runtime_recovery_claims c WHERE c.instance_id=i.id AND c.stage<>'released')`,
			candidate.ID, candidate.IssuerGeneration, candidate.Incarnation, assessment, candidate.IssuerGeneration,
			key(uint64(candidate.Revision)), pin.Scope.InstanceID, key(uint64(candidate.InstanceRevision)))
		return requireRow(result, err, ErrRuntimeConflict)
	})
}

func (s *Store) confirmLegacyRecoveryClaim(ctx context.Context, path string, config runtimecontainment.LocalConfig, pin legacyClaimAssessment,
	candidate legacyClaimReceipt, createdBy runtimeidentity.ExecutionGeneration, prior *legacyClaimReceipt, assessment []byte) error {
	return inTransaction(ctx, s, func(tx *sql.Tx) error {
		if err := s.checkOriginalClaimInventory(ctx, tx, path, config, pin); err != nil {
			return err
		}
		actual, err := legacyInventoryDigest(ctx, tx, pin.Scope.InstanceID)
		if err != nil {
			return err
		}
		if actual != pin.Inventory {
			return ErrRuntimeConflict
		}
		var observed legacyClaimReceipt
		var creation, stage string
		var claimRev, instanceRev, storedAssessment []byte
		var released bool
		err = tx.QueryRowContext(ctx, `SELECT c.id, c.creation_generation, c.issuer_generation, c.issuer_incarnation,
			c.revision, c.instance_revision, c.stage, c.assessment, r.claim_id IS NOT NULL
			FROM runtime_recovery_claims c LEFT JOIN runtime_recovery_releases r
			ON r.instance_id=c.instance_id AND r.claim_id=c.id
			WHERE c.instance_id=? AND c.id=?`, pin.Scope.InstanceID, candidate.ID).Scan(
			&observed.ID, &creation, &observed.IssuerGeneration, &observed.Incarnation,
			&claimRev, &instanceRev, &stage, &storedAssessment, &released)
		if err != nil {
			return err
		}
		if observed.Revision, err = decodeRecoveryRevision(claimRev); err != nil {
			return err
		}
		if observed.InstanceRevision, err = decodeRecoveryRevision(instanceRev); err != nil {
			return err
		}
		observed.AssessmentHash = sha256.Sum256(storedAssessment)
		if released || observed != candidate || creation != string(createdBy) ||
			stage != "claimed" || !bytes.Equal(storedAssessment, assessment) {
			return ErrRuntimeConflict
		}
		if prior != nil {
			var matched bool
			err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM runtime_recovery_takeovers
				WHERE instance_id=? AND claim_id=? AND prior_revision=? AND prior_generation=? AND prior_incarnation=?
				AND new_revision=? AND new_generation=? AND new_incarnation=?)`,
				pin.Scope.InstanceID, candidate.ID, key(uint64(prior.Revision)), prior.IssuerGeneration, prior.Incarnation,
				key(uint64(candidate.Revision)), candidate.IssuerGeneration, candidate.Incarnation).Scan(&matched)
			if err != nil {
				return err
			}
			if !matched {
				return ErrRuntimeConflict
			}
		}
		return nil
	})
}
