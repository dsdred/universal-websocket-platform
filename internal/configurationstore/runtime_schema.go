package configurationstore

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
)

const runtimeSchemaVersion = 3

//go:embed runtime_schema.sql
var runtimeInstanceSchema string

//go:embed runtime_attempt_schema.sql
var runtimeAttemptSchema string

//go:embed runtime_command_schema.sql
var runtimeCommandSchema string

var runtimeSchema = runtimeInstanceSchema + runtimeAttemptSchema + runtimeCommandSchema

// RuntimeOperationalStorage reports whether the Runtime command path is enabled.
func (s *Store) RuntimeOperationalStorage(ctx context.Context) (bool, error) {
	return execute(ctx, s, func(repos repositories) (bool, error) {
		version, err := readSchemaVersion(ctx, repos.configurations.repository.tx)
		return version == runtimeSchemaVersion || (version == recoverySchemaVersion && s.nativeRuntime.Load() != nil), err
	})
}

// EnableRuntimeOperationalStorage adds the Runtime facts schema to an operator
// database under its existing process lock and transaction boundary.
func (s *Store) EnableRuntimeOperationalStorage(ctx context.Context) error {
	return inTransaction(ctx, s, func(tx *sql.Tx) error {
		version, err := readSchemaVersion(ctx, tx)
		if err != nil {
			return err
		}
		switch version {
		case runtimeSchemaVersion:
			return nil
		case recoverySchemaVersion:
			return ErrRuntimeBlocked
		case operatorSchemaVersion:
		default:
			return ErrOperatorUninitialized
		}
		if _, err := tx.ExecContext(ctx, runtimeSchema); err != nil {
			return errors.New("could not create Runtime operational schema")
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version=3"); err != nil {
			return errors.New("could not advance Runtime operational schema")
		}
		return checkSchema(ctx, tx)
	})
}
