package configurationstore

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecoordination"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimerecoveryassessment"
)

// checkLegacyAdmissionWindow is shared by ordinary command and initial
// Recovery publication. It runs inside the Store's SQLite serialization,
// using a short current-source comparison without holding the source gate
// across database I/O. Both callers retain fail-closed readback semantics.
func (s *Store) checkLegacyAdmissionWindow(ctx context.Context, tx *sql.Tx, path string, config runtimecontainment.LocalConfig,
	pin legacyClaimAssessment, root *runtimecoordination.AuthorityFence, current runtimecoordination.CurrentObservation) error {
	if err := s.checkOriginalClaimInventory(ctx, tx, path, config, pin); err != nil {
		return err
	}
	inventory, err := legacyInventoryDigest(ctx, tx, pin.Scope.InstanceID)
	if err != nil {
		return err
	}
	if inventory != pin.Inventory {
		return ErrRuntimeConflict
	}
	var occupied bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM runtime_recovery_claims
		WHERE instance_id=? AND (?=1 OR stage<>'released'))`, pin.Scope.InstanceID, pin.Format).Scan(&occupied)
	if err != nil {
		return err
	}
	if occupied {
		return ErrRuntimeConflict
	}
	return root.RevalidateCurrentObservation(current)
}

// commitLegacyOrdinaryCommand implements the first ordinary claim cut for a
// clean imported Instance. Startup and the ordinary execution permit path
// remain fenced until the v4 Owner and verified release paths are composed.
func (s *Store) commitLegacyOrdinaryCommand(ctx context.Context, request RuntimeCommandRequest, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) error {
	operation, ok := request.operation()
	if !ok || request.Scope.InstanceID == "" || request.Generation != "" {
		return ErrRuntimeScope
	}
	snapshot, classification, err := s.assessLegacyRecovery(ctx, request.Scope, path, config, expected, authority)
	var released legacyReconciliationCut
	instanceRevision := snapshot.Aggregate.Revision
	if err != nil || classification != runtimerecoveryassessment.Clean {
		released, err = s.verifyLegacyRelease(ctx, request.Scope, path, config, expected, authority)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRuntimeBlocked
		}
		if err != nil {
			return err
		}
		instanceRevision = released.claim.InstanceRevision
	}
	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil {
		return err
	}
	current, err := authority.InspectCoordination(ctx, domain)
	if err != nil {
		return err
	}
	root, err := authority.CoordinationRoot(domain)
	if err != nil {
		return err
	}
	request.Generation = runtimeidentity.ExecutionGeneration(authority.CurrentGeneration())
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	incarnation := hex.EncodeToString(nonce[:])
	pin := legacyClaimAssessment{Format: 1, Scope: request.Scope, Storage: expected, Inventory: snapshot.inventory}
	err = inTransaction(ctx, s, func(tx *sql.Tx) error {
		r := repository{ctx: ctx, tx: tx}
		var version any
		var attempt any
		if operation == "start" {
			if err := r.checkRuntimeVersion(request.Scope.ConfigurationID, request.VersionID); err != nil {
				return err
			}
			version = key(request.VersionID)
		} else {
			attempt = request.ExpectedAttempt
		}
		if err := r.checkRuntimeAdmission(request.Scope.InstanceID, request, operation, false); err != nil {
			return err
		}
		if released.claim.ID == "" {
			if err := s.checkLegacyAdmissionWindow(ctx, tx, path, config, pin, root, current); err != nil {
				return err
			}
		} else {
			proof, err := s.readLegacyReleaseTx(ctx, tx, request.Scope, path, config, expected)
			if err != nil {
				return err
			}
			if proof.cut != released {
				return ErrRuntimeConflict
			}
			if err := root.RevalidateCurrentObservation(current); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO runtime_commands
			(instance_id, operation, command_key, claim_generation, start_version, expected_attempt)
			VALUES (?, ?, ?, ?, ?, ?)`, request.Scope.InstanceID, operation, request.Key, request.Generation, version, attempt)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO runtime_v4_command_origins
			(instance_id, operation, command_key, issuer_generation, issuer_incarnation, instance_revision)
			VALUES (?, ?, ?, ?, ?, ?)`, request.Scope.InstanceID, operation, request.Key, request.Generation,
			incarnation, key(uint64(instanceRevision)))
		if err != nil {
			return err
		}
		inventory, err := r.nativeInventoryDigest(request.Scope.InstanceID)
		if err != nil {
			return err
		}
		if released.claim.ID != "" {
			result, err := tx.ExecContext(ctx, `INSERT INTO runtime_v4_owner_state(instance_id, generation, inventory) VALUES (?, ?, ?)
				ON CONFLICT(instance_id) DO UPDATE SET generation=excluded.generation, inventory=excluded.inventory`,
				request.Scope.InstanceID, request.Generation, inventory[:])
			return requireRow(result, err, ErrRuntimeConflict)
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO runtime_v4_owner_state(instance_id, generation, inventory) VALUES (?, ?, ?)`,
			request.Scope.InstanceID, request.Generation, inventory[:])
		return err
	})
	publicationErr := err
	readCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	err = inTransaction(readCtx, s, func(tx *sql.Tx) error {
		if err := checkOperationalStorageIdentity(s.file, path, config, expected); err != nil {
			return err
		}
		r := repository{ctx: readCtx, tx: tx}
		observed, err := r.readRuntimeCommand(request.Scope.InstanceID, operation, request.Key)
		if err != nil {
			return err
		}
		var origin bool
		err = tx.QueryRowContext(readCtx, `SELECT EXISTS (SELECT 1 FROM runtime_v4_command_origins
			WHERE instance_id=? AND operation=? AND command_key=? AND issuer_generation=?
			AND issuer_incarnation=? AND instance_revision=?)`, request.Scope.InstanceID, operation, request.Key,
			request.Generation, incarnation, key(uint64(instanceRevision))).Scan(&origin)
		if err != nil {
			return err
		}
		if !origin || observed.Generation != request.Generation || observed.VersionID != request.VersionID ||
			observed.ExpectedAttempt != request.ExpectedAttempt || observed.Outcome != "" || observed.StartAttempt != "" {
			return ErrRuntimeConflict
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) && publicationErr != nil {
			return publicationErr
		}
		return errors.Join(publicationErr, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !authority.MatchesOperationalDeployment(ctx, config) {
		return ErrRuntimeBlocked
	}
	return root.RevalidateCurrentObservation(current)
}
