package configurationstore

import (
	"bytes"
	"context"
	"database/sql"
	"reflect"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

type nativeCleanScope struct {
	generation runtimeidentity.ExecutionGeneration
	inventory  [32]byte
	producers  []runtimeidentity.ExecutionGeneration
}

func (s *Store) qualifyNativeCleanScope(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	storage runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (nativeCleanScope, error) {
	var zero nativeCleanScope
	if !authority.MatchesOperationalDeployment(ctx, config) {
		return zero, ErrRuntimeBlocked
	}
	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil {
		return zero, err
	}
	read := func() (nativeCleanScope, error) {
		var observation nativeCleanScope
		err := inTransaction(ctx, s, func(tx *sql.Tx) error {
			if err := checkOperationalStorageIdentity(s.file, path, config, storage); err != nil {
				return err
			}
			var err error
			observation, err = (repository{ctx: ctx, tx: tx}).readNativeCleanScope(scope)
			return err
		})
		return observation, err
	}
	before, err := read()
	if err != nil {
		return zero, err
	}
	for _, producer := range before.producers {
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

func (r repository) readNativeCleanScope(scope RuntimeScope) (nativeCleanScope, error) {
	var observation nativeCleanScope
	var marked []byte
	err := r.tx.QueryRowContext(r.ctx, `SELECT n.generation, n.inventory FROM runtime_v4_owner_state n
		JOIN runtime_instances i ON i.id=n.instance_id JOIN configurations f ON f.id=i.configuration_id
		WHERE f.workspace_id=? AND f.id=? AND n.instance_id=?
		AND i.desired='stopped' AND i.actual IN ('stopped','failed')
		AND NOT EXISTS (SELECT 1 FROM runtime_attempts a WHERE a.instance_id=i.id AND a.terminal_basis IS NULL)
		AND NOT EXISTS (SELECT 1 FROM runtime_commands c WHERE c.instance_id=i.id AND c.outcome IS NULL)
		AND NOT EXISTS (SELECT 1 FROM runtime_recovery_claims c WHERE c.instance_id=i.id AND c.stage<>'released')
		AND NOT EXISTS (
			SELECT 1 FROM runtime_v4_command_origins o JOIN runtime_commands c
			ON c.instance_id=o.instance_id AND c.operation=o.operation AND c.command_key=o.command_key
			LEFT JOIN runtime_v4_command_results r
			ON r.instance_id=o.instance_id AND r.operation=o.operation AND r.command_key=o.command_key
			WHERE o.instance_id=i.id AND ((r.command_key IS NULL OR r.issuer_generation<>o.issuer_generation
				OR r.issuer_incarnation<>o.issuer_incarnation) AND NOT EXISTS (
					SELECT 1 FROM runtime_v4_recovered_results recovered JOIN runtime_recovery_releases release
					ON release.instance_id=recovered.instance_id AND release.claim_id=recovered.claim_id
					WHERE recovered.instance_id=o.instance_id AND recovered.operation=o.operation AND recovered.command_key=o.command_key) OR o.issuer_generation<>c.claim_generation))`,
		key(scope.WorkspaceID), key(scope.ConfigurationID), scope.InstanceID).Scan(&observation.generation, &marked)
	if err != nil {
		return observation, err
	}
	observation.inventory, err = r.nativeInventoryDigest(scope.InstanceID)
	if err != nil {
		return observation, err
	}
	if !bytes.Equal(observation.inventory[:], marked) {
		return observation, ErrRuntimeConflict
	}
	observation.producers, err = listRows(r, `SELECT generation FROM runtime_v4_owner_state WHERE instance_id=?1
		UNION SELECT generation FROM runtime_v4_owner_origins WHERE instance_id=?1
		UNION SELECT issuer_generation FROM runtime_v4_command_origins WHERE instance_id=?1
		UNION SELECT claim_generation FROM runtime_commands WHERE instance_id=?1
		ORDER BY 1`, func(row scanner) (runtimeidentity.ExecutionGeneration, error) {
		var producer runtimeidentity.ExecutionGeneration
		err := row.Scan(&producer)
		return producer, err
	}, scope.InstanceID)
	return observation, err
}
