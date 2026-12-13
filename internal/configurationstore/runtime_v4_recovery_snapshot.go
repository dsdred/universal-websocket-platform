package configurationstore

import (
	"bytes"
	"context"
	"database/sql"
	"reflect"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimerecoveryassessment"
)

func (s *Store) assessNativeRecovery(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (LegacyRecoverySnapshot, runtimerecoveryassessment.Classification, error) {
	return s.assessRecoveryScope(ctx, scope, config, authority, true, func() (LegacyRecoverySnapshot, error) {
		return s.readNativeRecoverySnapshot(ctx, scope, path, config, expected, authority)
	})
}

func (s *Store) readNativeRecoverySnapshot(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (LegacyRecoverySnapshot, error) {
	var zero LegacyRecoverySnapshot
	if !authority.MatchesOperationalDeployment(ctx, config) {
		return zero, ErrRuntimeBlocked
	}
	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil {
		return zero, err
	}
	read := func() (LegacyRecoverySnapshot, error) {
		var snapshot LegacyRecoverySnapshot
		err := inTransaction(ctx, s, func(tx *sql.Tx) error {
			if err := checkOperationalStorageIdentity(s.file, path, config, expected); err != nil {
				return err
			}
			var err error
			snapshot, err = (repository{ctx: ctx, tx: tx}).readNativeRecoveryFacts(scope)
			return err
		})
		return snapshot, err
	}
	before, err := read()
	if err != nil {
		return zero, err
	}
	for _, producer := range before.Producers.terminated {
		if authority.ReadGeneration(ctx, domain, string(producer)).Kind() != runtimecontainment.EvidenceGenerationTerminated {
			return zero, ErrRuntimeBlocked
		}
	}
	after, err := read()
	if err != nil {
		return zero, err
	}
	if !reflect.DeepEqual(before, after) || !authority.MatchesOperationalDeployment(ctx, config) {
		return zero, ErrRuntimeConflict
	}
	return after, nil
}

func (r repository) readNativeRecoveryFacts(scope RuntimeScope) (LegacyRecoverySnapshot, error) {
	var zero LegacyRecoverySnapshot
	var generation runtimeidentity.ExecutionGeneration
	var marked []byte
	err := r.tx.QueryRowContext(r.ctx, `SELECT n.generation, n.inventory FROM runtime_v4_owner_state n
		JOIN runtime_instances i ON i.id=n.instance_id JOIN configurations f ON f.id=i.configuration_id
		WHERE f.workspace_id=? AND f.id=? AND n.instance_id=?
		AND NOT EXISTS (
			SELECT 1 FROM runtime_commands c LEFT JOIN runtime_v4_command_origins o
			ON c.instance_id=o.instance_id AND c.operation=o.operation AND c.command_key=o.command_key
			WHERE c.instance_id=i.id AND c.outcome IS NULL
			AND (o.command_key IS NULL OR c.claim_generation<>n.generation OR o.issuer_generation<>n.generation))
		AND NOT EXISTS (
			SELECT 1 FROM runtime_attempts a WHERE a.instance_id=i.id AND a.terminal_basis IS NULL AND (
				(a.execution_generation IS NOT NULL AND a.execution_generation<>n.generation)
				OR NOT EXISTS (SELECT 1 FROM runtime_v4_owner_origins o WHERE o.instance_id=i.id AND o.attempt_id=a.id
					AND o.operation='claim' AND o.generation=n.generation)
				OR (a.execution_generation IS NOT NULL AND NOT EXISTS (
					SELECT 1 FROM runtime_v4_owner_origins o WHERE o.instance_id=i.id AND o.attempt_id=a.id
					AND o.operation='bind' AND o.generation=n.generation))))
		AND NOT EXISTS (
			SELECT 1 FROM runtime_v4_command_origins o JOIN runtime_commands c
			ON c.instance_id=o.instance_id AND c.operation=o.operation AND c.command_key=o.command_key
			LEFT JOIN runtime_v4_command_results r
			ON r.instance_id=o.instance_id AND r.operation=o.operation AND r.command_key=o.command_key
			WHERE o.instance_id=i.id AND (o.issuer_generation<>c.claim_generation OR (c.outcome IS NOT NULL AND (
				(r.command_key IS NULL OR r.issuer_generation<>o.issuer_generation OR r.issuer_incarnation<>o.issuer_incarnation) AND NOT EXISTS (
					SELECT 1 FROM runtime_v4_recovered_results recovered JOIN runtime_recovery_releases release
					ON release.instance_id=recovered.instance_id AND release.claim_id=recovered.claim_id
					WHERE recovered.instance_id=o.instance_id AND recovered.operation=o.operation AND recovered.command_key=o.command_key)))))`,
		key(scope.WorkspaceID), key(scope.ConfigurationID), scope.InstanceID).Scan(&generation, &marked)
	if err != nil {
		return zero, err
	}
	snapshot, err := r.readRecoveryFacts(scope)
	if err != nil {
		return zero, err
	}
	snapshot.nativeInventory, err = r.nativeInventoryDigest(scope.InstanceID)
	if err != nil {
		return zero, err
	}
	if !bytes.Equal(snapshot.nativeInventory[:], marked) {
		return zero, ErrRuntimeConflict
	}
	snapshot.nativeProvenance, err = r.nativeProvenanceDigest(scope.InstanceID, "")
	if err != nil {
		return zero, err
	}
	producers, err := coherentLegacyGenerations(r.ctx, r.tx, scope)
	if err != nil {
		return zero, err
	}
	if len(producers) == 0 || generation == "" {
		return zero, ErrRuntimeConflict
	}
	snapshot.Producers = LegacyProducerObservation{scope: scope, terminated: producers}
	return snapshot, nil
}

func (s *Store) hasNativeRecoveryScope(ctx context.Context, scope RuntimeScope) (bool, error) {
	var exists bool
	err := inTransaction(ctx, s, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM runtime_v4_owner_state WHERE instance_id=?)", scope.InstanceID).Scan(&exists)
	})
	return exists, err
}

func (s *Store) readOriginalRecoveryScope(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (LegacyRecoverySnapshot, error) {
	native, err := s.hasNativeRecoveryScope(ctx, scope)
	if err != nil {
		return LegacyRecoverySnapshot{}, err
	}
	if native {
		return s.readNativeRecoverySnapshot(ctx, scope, path, config, expected, authority)
	}
	return s.ReadLegacyRecoverySnapshot(ctx, scope, path, config, expected, authority)
}

func verifyPinnedRecoveryProvenance(r repository, pin legacyClaimAssessment, excludeRelease string) error {
	switch pin.Format {
	case 1:
		var fingerprint []byte
		err := r.tx.QueryRowContext(r.ctx, "SELECT fingerprint FROM runtime_legacy_inventory WHERE instance_id=?", pin.Scope.InstanceID).Scan(&fingerprint)
		if err != nil {
			return err
		}
		if !bytes.Equal(fingerprint, pin.Inventory[:]) {
			return ErrRuntimeConflict
		}
	case 2:
		var fingerprint []byte
		err := r.tx.QueryRowContext(r.ctx, "SELECT inventory FROM runtime_v4_owner_state WHERE instance_id=?", pin.Scope.InstanceID).Scan(&fingerprint)
		if err != nil {
			return err
		}
		if !bytes.Equal(fingerprint, pin.NativeInventory[:]) {
			return ErrRuntimeConflict
		}
		actual, err := r.nativeProvenanceDigest(pin.Scope.InstanceID, excludeRelease)
		if err != nil {
			return err
		}
		if actual != pin.NativeProvenance {
			return ErrRuntimeConflict
		}
	default:
		return ErrRuntimeConflict
	}
	return nil
}
