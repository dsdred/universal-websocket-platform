package configurationstore

import (
	"context"
	"database/sql"
	"errors"
)

const operatorSchemaVersion = 2

const operatorSchema = `CREATE TABLE operator_security (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    verifier TEXT NOT NULL CHECK (length(verifier) BETWEEN 1 AND 256),
    revision INTEGER NOT NULL CHECK (revision > 0)
) STRICT;`

// ErrOperatorUninitialized means the offline operator init step is required.
var ErrOperatorUninitialized = errors.New("operator is not configured; run control-service operator init while the service is stopped")

// OperatorVerifier returns the sole administrator's configured password verifier.
func (s *Store) OperatorVerifier(ctx context.Context) (string, error) {
	var verifier string
	err := inTransaction(ctx, s, func(tx *sql.Tx) error {
		version, err := readSchemaVersion(ctx, tx)
		if err != nil {
			return err
		}
		if version != operatorSchemaVersion && version != runtimeSchemaVersion && version != recoverySchemaVersion {
			return ErrOperatorUninitialized
		}
		return tx.QueryRowContext(ctx, "SELECT verifier FROM operator_security WHERE id=1").Scan(&verifier)
	})
	return verifier, err
}

func readSchemaVersion(ctx context.Context, tx *sql.Tx) (int, error) {
	var version int
	err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version)
	return version, err
}

// ConfigureOperator installs or replaces the offline-computed verifier under
// the database owner's lock. Initial setup commits schema and identity together.
func (s *Store) ConfigureOperator(ctx context.Context, verifier string, reset bool) error {
	return inTransaction(ctx, s, func(tx *sql.Tx) error {
		version, err := readSchemaVersion(ctx, tx)
		if err != nil {
			return err
		}
		switch {
		case reset:
			if version != operatorSchemaVersion && version != runtimeSchemaVersion && version != recoverySchemaVersion {
				return ErrOperatorUninitialized
			}
			result, err := tx.ExecContext(ctx, "UPDATE operator_security SET verifier=?, revision=revision+1 WHERE id=1", verifier)
			return requireRow(result, err, ErrOperatorUninitialized)
		case version != schemaVersion:
			return errors.New("operator is already configured")
		}
		if _, err := tx.ExecContext(ctx, operatorSchema); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO operator_security VALUES(1,?,1)", verifier); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version=2"); err != nil {
			return err
		}
		return checkSchema(ctx, tx)
	})
}
