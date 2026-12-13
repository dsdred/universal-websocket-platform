package configurationstore

import (
	"context"
	"database/sql"
	"slices"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

// LegacyProducerObservation proves only the producer facts observed at one
// scoped storage cut. It carries neither a recovery permit nor an attempt's
// resource termination evidence.
type LegacyProducerObservation struct {
	scope      RuntimeScope
	terminated []runtimeidentity.ExecutionGeneration
}

// Scope returns the exact instance whose legacy facts were inspected.
func (o LegacyProducerObservation) Scope() RuntimeScope { return o.scope }

// TerminatedGenerations returns a detached copy of the proven prior producers.
func (o LegacyProducerObservation) TerminatedGenerations() []runtimeidentity.ExecutionGeneration {
	return slices.Clone(o.terminated)
}

// ObserveLegacyProducerOrigins matches the imported legacy inventory and
// proves every recorded command producer's prior generation from the live
// keeper. The caller must independently establish the stock database's
// legitimate deployment history and provide its pre-established expectation.
func (s *Store) ObserveLegacyProducerOrigins(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (LegacyProducerObservation, error) {
	var zero LegacyProducerObservation
	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil || !authority.MatchesOperationalDeployment(ctx, config) {
		return zero, ErrRuntimeBlocked
	}

	readMatched := func(tx *sql.Tx) error {
		return s.checkMatchedLegacyInventory(ctx, tx, scope, path, config, expected)
	}
	var producers []runtimeidentity.ExecutionGeneration
	err = inTransaction(ctx, s, func(tx *sql.Tx) error {
		if err := readMatched(tx); err != nil {
			return err
		}
		producers, err = coherentLegacyGenerations(ctx, tx, scope)
		return err
	})
	if err != nil {
		return zero, err
	}
	for _, producer := range producers {
		if authority.ReadGeneration(ctx, domain, string(producer)).Kind() != runtimecontainment.EvidenceGenerationTerminated {
			return zero, ErrRuntimeBlocked
		}
	}
	if err := inTransaction(ctx, s, readMatched); err != nil {
		return zero, err
	}
	if !authority.MatchesOperationalDeployment(ctx, config) {
		return zero, ErrRuntimeBlocked
	}
	return LegacyProducerObservation{scope: scope, terminated: producers}, nil
}

func coherentLegacyGenerations(ctx context.Context, tx *sql.Tx, scope RuntimeScope) ([]runtimeidentity.ExecutionGeneration, error) {
	// Stock v3 created each attempt and linked its unique Start in one
	// transaction. Binding required the exact Start generation. A legacy
	// command or attempt without those relationships is unresolved.
	const coherent = `SELECT NOT EXISTS (
		SELECT 1 FROM runtime_attempts a WHERE a.instance_id=?1 AND
			((SELECT count(*) FROM runtime_commands c
				WHERE c.instance_id=a.instance_id AND c.operation='start' AND c.start_attempt=a.id) <> 1
			OR NOT EXISTS (SELECT 1 FROM runtime_commands c
				WHERE c.instance_id=a.instance_id AND c.operation='start' AND c.start_attempt=a.id
				AND c.start_version=a.version_id
				AND (a.execution_generation IS NULL OR c.claim_generation=a.execution_generation)))
	) AND NOT EXISTS (
		SELECT 1 FROM runtime_commands c WHERE c.instance_id=?1 AND (
			(c.operation='start' AND NOT EXISTS (
				SELECT 1 FROM versions v WHERE v.id=c.start_version AND v.configuration_id=?2))
			OR (c.operation='stop' AND NOT EXISTS (
				SELECT 1 FROM runtime_attempts a WHERE a.instance_id=c.instance_id AND a.id=c.expected_attempt)))
	)`
	var matches bool
	if err := tx.QueryRowContext(ctx, coherent, scope.InstanceID, key(scope.ConfigurationID)).Scan(&matches); err != nil {
		return nil, err
	}
	if !matches {
		return nil, ErrRuntimeBlocked
	}
	return listRows(repository{ctx: ctx, tx: tx},
		`SELECT DISTINCT claim_generation FROM runtime_commands WHERE instance_id=? ORDER BY claim_generation`,
		func(row scanner) (runtimeidentity.ExecutionGeneration, error) {
			var generation runtimeidentity.ExecutionGeneration
			err := row.Scan(&generation)
			return generation, err
		}, scope.InstanceID)
}

func (s *Store) checkMatchedLegacyInventory(ctx context.Context, tx *sql.Tx, scope RuntimeScope, path string,
	config runtimecontainment.LocalConfig, expected runtimecontainment.OperationalStorageIdentity) error {
	if err := checkOperationalStorageIdentity(s.file, path, config, expected); err != nil {
		return err
	}
	matches, err := legacyInventoryMatches(ctx, tx, scope)
	if err != nil {
		return err
	}
	if !matches {
		return ErrRuntimeBlocked
	}
	return nil
}
