package configurationstore

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"strings"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
)

const recoverySchemaVersion = 4

//go:embed runtime_recovery_schema.sql
var recoveryRecordsSchema string

//go:embed runtime_recovery_migration.sql
var recoveryTransfer string

// recoveryAttemptsSchema derives the v4 attempt table from the unchanged v3
// declaration. Both versions use the identical identity and lifecycle columns.
func recoveryAttemptsSchema() string {
	const ownerBases = "IN ('OwnerShutdownCompleted', 'NoHostProduced')"
	const allBases = "IN ('OwnerShutdownCompleted', 'NoHostProduced', 'RecoveryReconciled')"
	const terminalCheck = "CHECK ((phase IN ('stopped', 'failed')) = (terminal_basis IS NOT NULL)),"
	const failedOnly = "CHECK (terminal_basis IS NOT 'RecoveryReconciled' OR phase = 'failed'),"
	withRecovery := strings.Replace(runtimeAttemptSchema, ownerBases, allBases, 1)
	return strings.Replace(withRecovery, terminalCheck, terminalCheck+"\n    "+failedOnly, 1)
}

// MigrateRuntimeRecoveryStorage prepares an independently qualified v3 database
// for Recovery. It exclusively opens and closes its own offline store, so a
// running Store cannot migrate underneath its existing callers or permits.
func MigrateRuntimeRecoveryStorage(ctx context.Context, path string, config runtimecontainment.LocalConfig, expected runtimecontainment.OperationalStorageIdentity) (err error) {
	store, err := OpenQualifiedOperationalStorage(ctx, path, config, expected)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	return inTransaction(ctx, store, func(tx *sql.Tx) error {
		if err := checkOperationalStorageIdentity(store.file, path, config, expected); err != nil {
			return err
		}
		return migrateRuntimeRecoveryStorage(ctx, tx)
	})
}

func migrateRuntimeRecoveryStorage(ctx context.Context, tx *sql.Tx) error {
	version, err := readSchemaVersion(ctx, tx)
	if err != nil {
		return err
	}
	switch version {
	case recoverySchemaVersion:
		if err := checkSchema(ctx, tx); err != nil {
			return err
		}
		return checkForeignKeys(ctx, tx)
	case runtimeSchemaVersion:
	default:
		return errors.New("Runtime Recovery migration requires operational schema v3")
	}
	if err := checkSchema(ctx, tx); err != nil {
		return err
	}
	legacy, err := captureLegacyInventory(ctx, tx)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, recoveryTransfer); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, recoveryAttemptsSchema()+runtimeCommandSchema+recoveryRecordsSchema); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, recoveryRestore); err != nil {
		return err
	}
	for _, entry := range legacy {
		if _, err := tx.ExecContext(ctx, "INSERT INTO runtime_legacy_inventory(instance_id, fingerprint) VALUES(?, ?)", entry.instance, entry.digest[:]); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "PRAGMA user_version=4"); err != nil {
		return err
	}
	if err := checkSchema(ctx, tx); err != nil {
		return err
	}
	return checkForeignKeys(ctx, tx)
}

const recoveryRestore = `
INSERT INTO main.runtime_attempts
    (instance_id, id, ordinal, version_id, execution_generation, phase, ready, stop_claimed_from, terminal_basis)
SELECT instance_id, id, ordinal, version_id, execution_generation, phase, ready, stop_claimed_from, terminal_basis
FROM main.uwp_recovery_v3_attempts;

INSERT INTO main.runtime_commands
    (instance_id, operation, command_key, claim_generation, start_version, start_attempt, expected_attempt,
     outcome, outcome_reason, outcome_attempt)
SELECT instance_id, operation, command_key, claim_generation, start_version, start_attempt, expected_attempt,
       outcome, outcome_reason, outcome_attempt
FROM main.uwp_recovery_v3_commands;

DROP TABLE main.uwp_recovery_v3_commands;
DROP TABLE main.uwp_recovery_v3_attempts;
`
