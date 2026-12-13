//go:build windows || linux

package configurationstore

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

func TestRuntimeRecoveryMigrationPreservesV3AndRollsBack(t *testing.T) {
	ctx := context.Background()
	f, path := createFixture(t)
	seed(t, f)
	wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
	wantResponse(t, f.request("POST", versionsPath+"/1/publish", "", ""), 200)
	if err := f.store.ConfigureOperator(ctx, "verifier", false); err != nil {
		t.Fatal(err)
	}
	if err := f.store.EnableRuntimeOperationalStorage(ctx); err != nil {
		t.Fatal(err)
	}
	input := RuntimeCommandRequest{
		Scope: RuntimeScope{WorkspaceID: 1, ConfigurationID: 1},
		Key:   "original-start", VersionID: 1, Generation: "original-generation",
	}
	started, err := f.store.ClaimRuntimeCommand(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	identities := runtimeidentity.NewDurableStore(f.store)
	claimed, err := identities.ConditionalClaimLaunchAttempt(started.InstanceID, 1, "original-attempt", 1)
	if err != nil || !claimed.Committed() {
		t.Fatalf("claim: %v, %v", claimed, err)
	}
	bound, err := identities.ConditionalBindExecutionGeneration(started.InstanceID, claimed.Revision(), "original-attempt", input.Generation)
	if err != nil || !bound.Committed() {
		t.Fatalf("binding: %v, %v", bound, err)
	}
	running, err := identities.ConditionalPublishRunning(started.InstanceID, bound.Revision(), "original-attempt")
	if err != nil || !running.Committed() {
		t.Fatalf("running: %v, %v", running, err)
	}
	if _, err := f.store.CompleteRuntimeCommand(ctx, started.ExecutionPermit(), RuntimeCommandResult{Outcome: "succeeded", Attempt: "original-attempt"}); err != nil {
		t.Fatal(err)
	}
	const unresolved = "original-stop"
	input.Scope.InstanceID = started.InstanceID
	if _, err := f.store.ClaimRuntimeCommand(ctx, RuntimeCommandRequest{
		Scope: input.Scope, Key: unresolved, ExpectedAttempt: "original-attempt", Generation: input.Generation,
	}); err != nil {
		t.Fatal(err)
	}
	before := recoveryMigrationFacts(t, f.store)
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}

	root := filepath.Join(filepath.Dir(path), "containment")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	config, err := runtimecontainment.Provision(root)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := ObserveOperationalStorageIdentity(path, config)
	if err != nil {
		t.Fatal(err)
	}
	openQualified := func() *Store {
		t.Helper()
		store, err := OpenQualifiedOperationalStorage(ctx, path, config, expected)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		return store
	}
	foreign := expected
	foreign.Deployment += "1"
	if err := MigrateRuntimeRecoveryStorage(ctx, path, config, foreign); !errors.Is(err, errOperationalStorageIdentity) {
		t.Fatalf("unqualified migration error: %v", err)
	}
	store := openQualified()
	if err := MigrateRuntimeRecoveryStorage(ctx, path, config, expected); err == nil {
		t.Fatal("migration opened a database already owned by a Store")
	}
	stop := errors.New("stop after migrating, before commit")
	if err := inTransaction(ctx, store, func(tx *sql.Tx) error {
		if err := migrateRuntimeRecoveryStorage(ctx, tx); err != nil {
			return err
		}
		return stop
	}); !errors.Is(err, stop) {
		t.Fatalf("rollback test did not reach v4: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	v3, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("v3 open after rollback: %v", err)
	}
	if enabled, err := v3.RuntimeOperationalStorage(ctx); err != nil || !enabled {
		t.Fatalf("v3 disabled after rollback: %v, %v", enabled, err)
	}
	if !reflect.DeepEqual(recoveryMigrationFacts(t, v3), before) {
		t.Fatal("rolled back migration changed v3 facts")
	}
	if err := v3.Close(); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := MigrateRuntimeRecoveryStorage(ctx, path, config, expected); err != nil {
			t.Fatal(err)
		}
	}
	if unqualified, err := Open(ctx, path); !errors.Is(err, errOperationalStorageIdentity) {
		if unqualified != nil {
			_ = unqualified.Close()
		}
		t.Fatalf("unqualified v4 open error: %v", err)
	}
	store = openQualified()
	if enabled, err := store.RuntimeOperationalStorage(ctx); err != nil || enabled {
		t.Fatalf("v4 should remain offline: enabled=%v, err=%v", enabled, err)
	}
	if err := store.EnableRuntimeOperationalStorage(ctx); !errors.Is(err, ErrRuntimeBlocked) {
		t.Fatalf("v3 activation on v4 error: %v", err)
	}
	if _, err := store.ClaimRuntimeCommand(ctx, input); !errors.Is(err, ErrRuntimeBlocked) {
		t.Fatalf("normal command admission on v4 error: %v", err)
	}
	if matches, err := store.LegacyRuntimeInventoryMatches(ctx, input.Scope); err != nil || !matches {
		t.Fatalf("migrated inventory not recognized: %v, %v", matches, err)
	}
	foreignScope := input.Scope
	foreignScope.WorkspaceID++
	if _, err := store.LegacyRuntimeInventoryMatches(ctx, foreignScope); !errors.Is(err, ErrRuntimeScope) {
		t.Fatalf("foreign scope error: %v", err)
	}
	if err := store.UpdateRuntimeAggregate(started.InstanceID, func(*runtimeidentity.StoredAggregate) error {
		t.Fatal("ordinary Owner reached a v4 update")
		return nil
	}); !errors.Is(err, ErrRuntimeBlocked) {
		t.Fatalf("v4 Owner update error: %v", err)
	}
	if !reflect.DeepEqual(recoveryMigrationFacts(t, store), before) {
		t.Fatal("v4 did not preserve v3 values")
	}
	if err := inTransaction(ctx, store, func(tx *sql.Tx) error {
		var count int
		// The migration must not turn any legacy fact into a recovery claim.
		err := tx.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM runtime_recovery_claims)+(SELECT count(*) FROM runtime_recovery_releases)").Scan(&count)
		if err != nil {
			return err
		}
		if count != 0 {
			t.Fatal("migration synthesized Recovery records")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := inTransaction(ctx, store, func(tx *sql.Tx) error {
		// Modify only an imported fact, without updating the instance's
		// revision. Exact membership, including command content, must fail.
		_, err := tx.ExecContext(ctx, "UPDATE runtime_commands SET outcome_reason='changed' WHERE instance_id=? AND command_key=?", started.InstanceID, input.Key)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if matches, err := store.LegacyRuntimeInventoryMatches(ctx, input.Scope); err != nil || matches {
		t.Fatalf("changed inventory qualified: %v, %v", matches, err)
	}
	if err := inTransaction(ctx, store, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "DELETE FROM runtime_legacy_inventory WHERE instance_id=?", started.InstanceID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if matches, err := store.LegacyRuntimeInventoryMatches(ctx, input.Scope); err != nil || matches {
		t.Fatalf("missing inventory inferred as legacy: %v, %v", matches, err)
	}
}

func recoveryMigrationFacts(t *testing.T, store *Store) map[string][][]any {
	t.Helper()
	facts := make(map[string][][]any)
	err := inTransaction(context.Background(), store, func(tx *sql.Tx) error {
		for _, table := range []string{
			"store_metadata", "counters", "workspaces", "configurations", "versions",
			"operator_security", "runtime_instances", "runtime_attempts", "runtime_commands",
		} {
			rows, err := tx.Query("SELECT * FROM " + table + " ORDER BY rowid")
			if err != nil {
				return err
			}
			columns, err := rows.Columns()
			if err != nil {
				rows.Close()
				return err
			}
			for rows.Next() {
				values, destinations := make([]any, len(columns)), make([]any, len(columns))
				for i := range values {
					destinations[i] = &values[i]
				}
				if err := rows.Scan(destinations...); err != nil {
					rows.Close()
					return err
				}
				facts[table] = append(facts[table], values)
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				return err
			}
			if err := rows.Close(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return facts
}

func TestRuntimeRecoveryMigrationRollsBackHotJournal(t *testing.T) {
	ctx := context.Background()
	f, path := createFixture(t)
	if err := f.store.ConfigureOperator(ctx, "verifier", false); err != nil {
		t.Fatal(err)
	}
	if err := f.store.EnableRuntimeOperationalStorage(ctx); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(filepath.Dir(path), "crash-containment")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	config, err := runtimecontainment.Provision(root)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := ObserveOperationalStorageIdentity(path, config)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(v4CrashFixture{Path: path, Config: config, Expected: expected})
	if err != nil {
		t.Fatal(err)
	}
	waitCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(waitCtx, os.Args[0], "-test.run=^TestRuntimeRecoveryMigrationCrashChild$")
	cmd.Env = append(os.Environ(), "UWP_TEST_V4_CRASH_FIXTURE="+string(payload))
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	defer func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	scanner := bufio.NewScanner(output)
	if !scanner.Scan() || scanner.Text() != "v4-before-commit" {
		t.Fatalf("no pre-commit checkpoint: %q, %v", scanner.Text(), scanner.Err())
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	waited = true

	journal, err := os.ReadFile(path + "-journal")
	if err != nil {
		t.Fatal(err)
	}
	magic := []byte{0xd9, 0xd5, 0x05, 0xf9, 0x20, 0xa1, 0x63, 0xd7}
	if len(journal) < 512 || !bytes.Equal(journal[:len(magic)], magic) {
		t.Fatal("crash did not leave a rollback journal with a valid header")
	}
	store, err := OpenQualifiedOperationalStorage(ctx, path, config, expected)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if enabled, err := store.RuntimeOperationalStorage(ctx); err != nil || !enabled {
		t.Fatalf("v3 was not recovered after the crash: %v, %v", enabled, err)
	}
	if _, err := os.Stat(path + "-journal"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("rollback journal survived recovery: %v", err)
	}
	if got, err := store.OperatorVerifier(ctx); err != nil || got != "verifier" {
		t.Fatalf("v3 verifier changed across interrupted upgrade: %q, %v", got, err)
	}
}

type v4CrashFixture struct {
	Path     string
	Config   runtimecontainment.LocalConfig
	Expected runtimecontainment.OperationalStorageIdentity
}

func TestRuntimeRecoveryMigrationCrashChild(t *testing.T) {
	raw := os.Getenv("UWP_TEST_V4_CRASH_FIXTURE")
	if raw == "" {
		return
	}
	var fixture v4CrashFixture
	if err := json.Unmarshal([]byte(raw), &fixture); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	store, err := OpenQualifiedOperationalStorage(ctx, fixture.Path, fixture.Config, fixture.Expected)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.conn.ExecContext(ctx, "PRAGMA cache_size=1; PRAGMA cache_spill=ON"); err != nil {
		t.Fatal(err)
	}
	err = inTransaction(ctx, store, func(tx *sql.Tx) error {
		if err := migrateRuntimeRecoveryStorage(ctx, tx); err != nil {
			return err
		}
		fmt.Println("v4-before-commit")
		time.Sleep(45 * time.Second)
		return errors.New("parent did not kill the migration")
	})
	t.Fatal(err)
}
