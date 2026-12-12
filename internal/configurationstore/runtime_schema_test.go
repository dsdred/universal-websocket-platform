package configurationstore

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestRuntimeOperationalMigrationPreservesOperatorAndRollsBack(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "control.sqlite")
	if err := Initialize(ctx, path); err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.ConfigureOperator(ctx, "previous-verifier", false); err != nil {
		t.Fatal(err)
	}
	if _, err := store.conn.ExecContext(ctx, "CREATE TABLE runtime_commands (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	if err := store.EnableRuntimeOperationalStorage(ctx); err == nil {
		t.Fatal("migration with a conflicting table succeeded")
	}
	if err := inTransaction(ctx, store, func(tx *sql.Tx) error {
		version, err := readSchemaVersion(ctx, tx)
		if err != nil || version != operatorSchemaVersion {
			t.Fatalf("rolled-back version = %d, %v", version, err)
		}
		var count int
		err = tx.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE name IN ('runtime_instances', 'runtime_attempts')").Scan(&count)
		if err != nil || count != 0 {
			t.Fatalf("partial tables survived rollback: %d, %v", count, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.conn.ExecContext(ctx, "DROP TABLE runtime_commands"); err != nil {
		t.Fatal(err)
	}
	if err := store.EnableRuntimeOperationalStorage(ctx); err != nil {
		t.Fatal(err)
	}
	if err := store.EnableRuntimeOperationalStorage(ctx); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if verifier, err := reopened.OperatorVerifier(ctx); err != nil || verifier != "previous-verifier" {
		t.Fatalf("operator verifier changed: %q, %v", verifier, err)
	}
	if err := reopened.ConfigureOperator(ctx, "updated-verifier", true); err != nil {
		t.Fatal(err)
	}
}
