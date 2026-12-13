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
	"strings"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecoordination"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimerecoveryassessment"
)

type legacyProducerFixture struct {
	Path         string
	Config       runtimecontainment.LocalConfig
	Expected     runtimecontainment.OperationalStorageIdentity
	InstanceID   string
	Prior        string
	Cut          string
	Claim        legacyClaimReceipt
	Corrupt      bool
	Restart      bool
	NativeReopen bool
	NativeStop   bool
}

func TestLegacyInventoryProvesActualTerminatedProducer(t *testing.T) {
	for _, cut := range []string{"bound", "stopping", "stop-failed", "shutdown", "claim", "permit-fatal", "permit-cancel", "ordinary-start", "ordinary-stop", "ordinary-fatal", "ordinary-storage-fatal", "reconcile-bound", "reconcile-shutdown", "reconcile-stale", "reconcile-kill-attempt", "reconcile-kill-commands",
		"reconcile-command-only", "reconcile-unbound", "reconcile-corrupt-pin",
		"release-live", "release-only", "release-reopen"} {
		t.Run(cut, func(t *testing.T) { proveLegacyClassification(t, cut) })
	}
}

func proveLegacyClassification(t *testing.T, cut string) {
	t.Helper()
	f, path := createFixture(t)
	seed(t, f)
	wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
	wantResponse(t, f.request("POST", versionsPath+"/1/publish", "", ""), 200)
	ctx := context.Background()
	if err := f.store.ConfigureOperator(ctx, "verifier", false); err != nil {
		t.Fatal(err)
	}
	if err := f.store.EnableRuntimeOperationalStorage(ctx); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}

	root := filepath.Join(filepath.Dir(path), "origin-containment")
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
	fixture := legacyProducerFixture{Path: path, Config: config, Expected: expected, Cut: cut}
	output := runLegacyProducerChild(t, fixture)
	_, records, found := strings.Cut(output, "LEGACY_ORIGIN ")
	line, _, _ := strings.Cut(records, "\n")
	if !found || json.Unmarshal([]byte(line), &fixture) != nil || fixture.Prior == "" || fixture.InstanceID == "" {
		t.Fatalf("the old native process did not emit its exact facts: %s", output)
	}
	if err := MigrateRuntimeRecoveryStorage(ctx, path, config, expected); err != nil {
		t.Fatal(err)
	}
	if cut == "claim" || strings.HasPrefix(cut, "reconcile-kill-") || cut == "release-only" || cut == "release-reopen" {
		output = killLegacyClaimProducer(t, fixture)
	} else {
		output = runLegacyProducerChild(t, fixture)
	}
	if !strings.Contains(output, "LEGACY_PRODUCER_TERMINATED") {
		t.Fatalf("successor did not prove the old producer: %s", output)
	}
	if cut == "release-only" || cut == "release-reopen" {
		fixture.Restart = true
		if output := runLegacyProducerChild(t, fixture); !strings.Contains(output, "LEGACY_RELEASE_VERIFIED") {
			t.Fatalf("successor did not verify Release: %s", output)
		}
		if cut == "release-reopen" {
			fixture.NativeReopen = true
			if output := runLegacyProducerChild(t, fixture); !strings.Contains(output, "NATIVE_PENDING_RECOVERED") {
				t.Fatalf("native pending successor failed: %s", output)
			}
		}
	}
	if strings.HasPrefix(cut, "reconcile-kill-") {
		fixture.Restart = true
		if output := runLegacyProducerChild(t, fixture); !strings.Contains(output, "LEGACY_RECONCILIATION_RETAINED") {
			t.Fatalf("successor did not retain the progress cut: %s", output)
		}
	}
	if cut == "ordinary-stop" {
		fixture.NativeStop = true
		if result := runLegacyProducerChild(t, fixture); !strings.Contains(result, "NATIVE_STOP_SATISFIED") {
			t.Fatalf("historical native Stop successor failed: %s", result)
		}
	}

	if cut == "claim" {
		_, receipt, found := strings.Cut(output, "LEGACY_CLAIM_RECEIPT ")
		line, _, _ := strings.Cut(receipt, "\n")
		if !found || json.Unmarshal([]byte(line), &fixture.Claim) != nil || fixture.Claim.ID == "" {
			t.Fatalf("no exact claim receipt: %s", output)
		}
		output = runLegacyProducerChild(t, fixture)
		_, receipt, found = strings.Cut(output, "LEGACY_RESUMED_RECEIPT ")
		line, _, _ = strings.Cut(receipt, "\n")
		if !strings.Contains(output, "LEGACY_CLAIM_RETAINED") || !found || json.Unmarshal([]byte(line), &fixture.Claim) != nil {
			t.Fatalf("successor did not retain and take over the prior claim: %s", output)
		}
		fixture.Corrupt = true
		if output := runLegacyProducerChild(t, fixture); !strings.Contains(output, "LEGACY_GAPPED_CHAIN_BLOCKED") {
			t.Fatalf("successor did not reject a gapped chain: %s", output)
		}
	}
}

func runLegacyProducerChild(t *testing.T, fixture legacyProducerFixture) string {
	t.Helper()
	payload, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLegacyProducerChild$")
	cmd.Env = append(os.Environ(), "UWP_TEST_LEGACY_PRODUCER="+string(payload))
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native producer subprocess: %v\n%s", err, output)
	}
	return string(output)
}

func killLegacyClaimProducer(t *testing.T, fixture legacyProducerFixture) string {
	t.Helper()
	payload, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLegacyProducerChild$")
	cmd.Env = append(os.Environ(), "UWP_TEST_LEGACY_PRODUCER="+string(payload), "UWP_TEST_LEGACY_HARD_KILL=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	scanner := bufio.NewScanner(stdout)
	committed := false
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Fprintln(&output, line)
		if line == "LEGACY_PRODUCER_TERMINATED" {
			committed = true
			break
		}
	}
	killErr := cmd.Process.Kill()
	waitErr := cmd.Wait()
	var exitErr *exec.ExitError
	if !committed || killErr != nil || !errors.As(waitErr, &exitErr) {
		t.Fatalf("claim producer did not reach the hard-kill cut: %v, %v, output=%s stderr=%s",
			killErr, waitErr, output.String(), stderr.String())
	}
	return output.String()
}

func TestLegacyProducerChild(t *testing.T) {
	raw := os.Getenv("UWP_TEST_LEGACY_PRODUCER")
	if raw == "" {
		return
	}
	var f legacyProducerFixture
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	domain, err := runtimecontainment.ParseDomain(f.Config.ExpectedDomain)
	if err != nil {
		t.Fatal(err)
	}
	authority, ok := runtimecontainment.AcquireProcessContainment(domain, f.Config).Authority()
	if !ok {
		t.Fatal("no authoritative native keeper")
	}
	store, err := OpenQualifiedOperationalStorage(ctx, f.Path, f.Config, f.Expected)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	scope := RuntimeScope{WorkspaceID: 1, ConfigurationID: 1}
	if f.Prior == "" {
		current := runtimeidentity.ExecutionGeneration(authority.CurrentGeneration())
		claimed, err := store.ClaimRuntimeCommand(ctx, RuntimeCommandRequest{
			Scope: scope, Key: "legacy-start", VersionID: 1, Generation: current,
		})
		if err != nil {
			t.Fatal(err)
		}
		if f.Cut == "reconcile-command-only" {
			emitLegacyFixture(t, f, current, claimed.InstanceID)
			return
		}
		identities := runtimeidentity.NewDurableStore(store)
		attempt, err := identities.ConditionalClaimLaunchAttempt(claimed.InstanceID, 1, "legacy-attempt", 1)
		if err != nil || !attempt.Committed() {
			t.Fatalf("attempt: %v, %v", attempt, err)
		}
		if f.Cut == "reconcile-unbound" {
			emitLegacyFixture(t, f, current, claimed.InstanceID)
			return
		}
		bound, err := identities.ConditionalBindExecutionGeneration(claimed.InstanceID, attempt.Revision(), "legacy-attempt", current)
		if err != nil || !bound.Committed() {
			t.Fatalf("bind: %v, %v", bound, err)
		}
		if f.Cut != "bound" && f.Cut != "claim" && f.Cut != "permit-fatal" && f.Cut != "permit-cancel" &&
			f.Cut != "reconcile-bound" && f.Cut != "reconcile-stale" && f.Cut != "reconcile-corrupt-pin" && !strings.HasPrefix(f.Cut, "reconcile-kill-") && !strings.HasPrefix(f.Cut, "release-") {
			running, err := identities.ConditionalPublishRunning(claimed.InstanceID, bound.Revision(), "legacy-attempt")
			if err != nil || !running.Committed() {
				t.Fatalf("running: %v, %v", running, err)
			}
			scope.InstanceID = claimed.InstanceID
			if _, err := store.CompleteRuntimeCommand(ctx, claimed.ExecutionPermit(), RuntimeCommandResult{
				Outcome: "succeeded", Attempt: "legacy-attempt",
			}); err != nil {
				t.Fatal(err)
			}
			stop, err := store.ClaimRuntimeCommand(ctx, RuntimeCommandRequest{
				Scope: scope, Key: "legacy-stop", ExpectedAttempt: "legacy-attempt", Generation: current,
			})
			if err != nil {
				t.Fatal(err)
			}
			stopping, err := identities.ConditionalClaimStop(claimed.InstanceID, running.Revision(), "legacy-attempt")
			if err != nil || !stopping.Committed() {
				t.Fatalf("stopping: %v, %v", stopping, err)
			}
			if f.Cut == "stop-failed" {
				failed, err := identities.OwnerTerminalPublisher().ConditionalPublishStopFailure(
					claimed.InstanceID, stopping.Revision(), "legacy-attempt")
				if err != nil || !failed.Committed() {
					t.Fatalf("stop failure: %v, %v", failed, err)
				}
				if _, err := store.CompleteRuntimeCommand(ctx, stop.ExecutionPermit(), RuntimeCommandResult{
					Outcome: "failed", Attempt: "legacy-attempt",
				}); err != nil {
					t.Fatal(err)
				}
			}
			if f.Cut == "shutdown" || f.Cut == "reconcile-shutdown" || strings.HasPrefix(f.Cut, "ordinary-") {
				stopped, err := identities.OwnerTerminalPublisher().ConditionalPublishShutdownCompleted(
					claimed.InstanceID, stopping.Revision(), "legacy-attempt")
				if err != nil || !stopped.Committed() {
					t.Fatalf("owner shutdown: %v, %v", stopped, err)
				}
				if strings.HasPrefix(f.Cut, "ordinary-") {
					_, err := store.CompleteRuntimeCommand(ctx, stop.ExecutionPermit(), RuntimeCommandResult{
						Outcome: "succeeded", Attempt: "legacy-attempt",
					})
					if err != nil {
						t.Fatal(err)
					}
				}
			}
		}
		emitLegacyFixture(t, f, current, claimed.InstanceID)
		return
	}
	scope.InstanceID = runtimeconfigload.RuntimeInstanceID(f.InstanceID)
	if f.NativeStop {
		report, err := store.RecoverLegacyAtStartup(ctx, f.Path, f.Config, f.Expected, authority)
		if err != nil || report.Released != 1 || report.Deferred != 0 {
			t.Fatalf("could not qualify prior pending native Stop: %#v %v", report, err)
		}
		command, err := store.RuntimeCommand(ctx, scope, "stop", "native-command")
		if err != nil || command.Outcome != "satisfied" || command.Reason != "recovered_already_stopped" ||
			command.Attempt != "legacy-attempt" || command.ExecutionPermit() != nil {
			t.Fatalf("historical Stop settlement: %#v %v", command, err)
		}
		fmt.Println("NATIVE_STOP_SATISFIED")
		return
	}
	if f.NativeReopen {
		proveNativePendingRecovery(t, ctx, store, scope, f, authority)
		fmt.Println("NATIVE_PENDING_RECOVERED")
		return
	}
	if strings.HasPrefix(f.Cut, "release-") {
		proveLegacyRelease(t, ctx, store, scope, f, authority, domain)
		if f.Restart {
			fmt.Println("LEGACY_RELEASE_VERIFIED")
		} else {
			waitForLegacyHardKill(t)
		}
		return
	}
	if f.Restart {
		proveLegacyReconciliationRestart(t, ctx, store, scope, f, authority, domain)
		fmt.Println("LEGACY_RECONCILIATION_RETAINED")
		return
	}
	observation, err := store.ObserveLegacyProducerOrigins(ctx, scope, f.Path, f.Config, f.Expected, authority)
	if err != nil {
		t.Fatal(err)
	}
	prior := observation.TerminatedGenerations()
	if observation.Scope() != scope || len(prior) != 1 || string(prior[0]) != f.Prior {
		t.Fatalf("unrelated provenance: %#v", observation)
	}
	snapshot, err := store.ReadLegacyRecoverySnapshot(ctx, scope, f.Path, f.Config, f.Expected, authority)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(f.Cut, "ordinary-") {
		proveLegacyOrdinaryOrdering(t, ctx, store, scope, f, authority, domain)
		fmt.Println("LEGACY_PRODUCER_TERMINATED")
		return
	}
	if strings.HasPrefix(f.Cut, "reconcile-") {
		proveLegacyReconciliation(t, ctx, store, scope, f, authority, snapshot)
		waitForLegacyHardKill(t)
		return
	}
	commandCount := 1
	wantClassification := runtimerecoveryassessment.ExecutionTerminated
	if f.Cut == "stopping" || f.Cut == "stop-failed" {
		commandCount, wantClassification = 2, runtimerecoveryassessment.ResourceAbsence
	}
	if f.Cut == "shutdown" {
		commandCount, wantClassification = 2, runtimerecoveryassessment.ShutdownCompleted
	}
	if f.Claim.ID != "" {
		if len(snapshot.Claims) != 1 || snapshot.Claims[0].ID != f.Claim.ID || snapshot.Claims[0].Revision != f.Claim.Revision ||
			snapshot.Claims[0].IssuerGeneration != f.Claim.IssuerGeneration || snapshot.Claims[0].InstanceRevision != f.Claim.InstanceRevision ||
			snapshot.Claims[0].Stage != "claimed" || snapshot.Claims[0].Release != nil ||
			authority.ReadGeneration(ctx, domain, string(f.Claim.IssuerGeneration)).Kind() != runtimecontainment.EvidenceGenerationTerminated {
			t.Fatalf("exact claim was not retained: %#v", snapshot.Claims)
		}
		if _, err := store.commitLegacyRecoveryClaim(ctx, scope, f.Path, f.Config, f.Expected, authority); !errors.Is(err, ErrRuntimeBlocked) {
			t.Fatalf("existing claim allowed direct reissue: %v", err)
		}
		if f.Corrupt {
			err := inTransaction(ctx, store, func(tx *sql.Tx) error {
				result, err := tx.ExecContext(ctx, "DELETE FROM runtime_recovery_takeovers WHERE instance_id=? AND claim_id=?", scope.InstanceID, f.Claim.ID)
				return requireRow(result, err, ErrRuntimeConflict)
			})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := store.acquireLegacyRecoveryPermit(ctx, scope, f.Path, f.Config, f.Expected, authority, true); !errors.Is(err, ErrRuntimeConflict) {
				t.Fatalf("gapped takeover history was accepted: %v", err)
			}
			fmt.Println("LEGACY_GAPPED_CHAIN_BLOCKED")
			return
		}
		permit, err := store.acquireLegacyRecoveryPermit(ctx, scope, f.Path, f.Config, f.Expected, authority, true)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.acquireLegacyRecoveryPermit(ctx, scope, f.Path, f.Config, f.Expected, authority, true); !errors.Is(err, ErrRuntimeBlocked) {
			t.Fatalf("same-generation takeover: %v", err)
		}
		copyOfPermit := permit
		var receipt legacyClaimReceipt
		err = store.useLegacyRecoveryPermit(ctx, scope, permit, func(_ *sql.Tx, observed legacyClaimReceipt) error {
			receipt = observed
			return nil
		})
		if err != nil || receipt.ID != f.Claim.ID || receipt.Revision != f.Claim.Revision+1 ||
			receipt.Incarnation == f.Claim.Incarnation || receipt.IssuerGeneration == f.Claim.IssuerGeneration {
			t.Fatalf("takeover did not advance exact issuer: %#v %v", receipt, err)
		}
		if err := store.useLegacyRecoveryPermit(ctx, scope, copyOfPermit, func(*sql.Tx, legacyClaimReceipt) error {
			t.Fatal("duplicate permit entered cut")
			return nil
		}); !errors.Is(err, ErrRuntimeBlocked) {
			t.Fatalf("copied permit was accepted twice: %v", err)
		}
		resumed, err := json.Marshal(receipt)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println("LEGACY_RESUMED_RECEIPT", string(resumed))
		fmt.Println("LEGACY_CLAIM_RETAINED")
		return
	}
	if snapshot.Aggregate.WorkspaceID != 1 || snapshot.Aggregate.ConfigurationID != 1 ||
		len(snapshot.Aggregate.Attempts) != 1 || len(snapshot.Attempts) != 1 || len(snapshot.Commands) != commandCount || len(snapshot.Claims) != 0 ||
		snapshot.Attempts[0].ID != "legacy-attempt" || snapshot.Attempts[0].Ordinal != 1 || snapshot.Attempts[0].Ready != (f.Cut != "bound" && f.Cut != "claim" && f.Cut != "permit-fatal" && f.Cut != "permit-cancel") ||
		snapshot.Commands[0].StartAttempt != "legacy-attempt" || snapshot.Commands[0].ExecutionPermit() != nil ||
		snapshot.Producers.Scope() != scope {
		t.Fatalf("incomplete or authoritative legacy snapshot: %#v", snapshot)
	}
	classification, err := store.AssessLegacyRecovery(ctx, scope, f.Path, f.Config, f.Expected, authority)
	if err != nil || classification != wantClassification {
		t.Fatalf("bound legacy classification: %v, %v", classification, err)
	}
	foreign := f.Config
	foreign.StorageAuthorityID = strings.Repeat("a", 64)
	if _, err := store.ObserveLegacyProducerOrigins(ctx, scope, f.Path, foreign, f.Expected, authority); !errors.Is(err, ErrRuntimeBlocked) {
		t.Fatalf("foreign keeper expectation error: %v", err)
	}
	if f.Cut == "claim" {
		proveLegacyClaimPublication(t, ctx, store, scope, f, authority)
	}
	if f.Cut == "permit-cancel" {
		lifetime, cancel := context.WithCancel(ctx)
		permit, err := store.acquireLegacyRecoveryPermit(lifetime, scope, f.Path, f.Config, f.Expected, authority, false)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		if err := store.useLegacyRecoveryPermit(ctx, scope, permit, func(*sql.Tx, legacyClaimReceipt) error {
			t.Fatal("canceled permit entered conditional cut")
			return nil
		}); !errors.Is(err, ErrRuntimeBlocked) {
			t.Fatalf("canceled owner allowed first use: %v", err)
		}
	}
	if f.Cut == "permit-fatal" {
		permit, err := store.acquireLegacyRecoveryPermit(ctx, scope, f.Path, f.Config, f.Expected, authority, false)
		if err != nil {
			t.Fatal(err)
		}
		root, err := authority.CoordinationRoot(domain)
		if err != nil {
			t.Fatal(err)
		}
		root.BeginFatalPublication().Close()
		if err := store.useLegacyRecoveryPermit(ctx, scope, permit, func(*sql.Tx, legacyClaimReceipt) error {
			t.Fatal("fenced permit entered cut")
			return nil
		}); !errors.Is(err, runtimecoordination.ErrClosed) {
			t.Fatalf("issued permit survived fatal authority: %v", err)
		}
	}
	waitForLegacyHardKill(t)
}

func waitForLegacyHardKill(t *testing.T) {
	t.Helper()
	fmt.Println("LEGACY_PRODUCER_TERMINATED")
	if os.Getenv("UWP_TEST_LEGACY_HARD_KILL") == "1" {
		time.Sleep(25 * time.Second)
		t.Fatal("parent did not hard-kill the claim issuer")
	}
}

func proveLegacyClaimPublication(t *testing.T, ctx context.Context, store *Store, scope RuntimeScope,
	f legacyProducerFixture, authority *runtimecontainment.ActiveAuthority) {
	t.Helper()
	publish := func() (legacyClaimReceipt, error) {
		return store.commitLegacyRecoveryClaim(ctx, scope, f.Path, f.Config, f.Expected, authority)
	}
	runSQL := func(query string) {
		t.Helper()
		if err := inTransaction(ctx, store, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, query)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	runSQL(`CREATE TRIGGER reject_test_recovery_claim AFTER INSERT ON runtime_recovery_claims
		BEGIN SELECT RAISE(ABORT, 'fixture rejected claim'); END`)
	if receipt, err := publish(); err == nil || receipt.ID != "" {
		t.Fatalf("injected claim abort produced a receipt: %#v, %v", receipt, err)
	}
	runSQL("DROP TRIGGER reject_test_recovery_claim")
	snapshot, err := store.ReadLegacyRecoverySnapshot(ctx, scope, f.Path, f.Config, f.Expected, authority)
	if err != nil || len(snapshot.Claims) != 0 {
		t.Fatalf("an aborted publication left a claim: %#v, %v", snapshot.Claims, err)
	}
	domain, err := runtimecontainment.ParseDomain(f.Config.ExpectedDomain)
	if err != nil {
		t.Fatal(err)
	}
	root, err := authority.CoordinationRoot(domain)
	if err != nil {
		t.Fatal(err)
	}
	current, err := authority.InspectCoordination(ctx, domain)
	if err != nil {
		t.Fatal(err)
	}
	stale := legacyClaimAssessment{Format: 1, Scope: scope, Storage: f.Expected, Inventory: snapshot.inventory}
	stale.Inventory[0] ^= 0xff
	if err := store.insertLegacyRecoveryClaim(ctx, f.Path, f.Config, stale, legacyClaimReceipt{}, nil, root, current); !errors.Is(err, ErrRuntimeConflict) {
		t.Fatalf("changed inventory was not rejected by the conditional cut: %v", err)
	}
	type result struct {
		receipt legacyClaimReceipt
		err     error
	}
	results := make(chan result, 2)
	for range 2 {
		go func() {
			receipt, err := publish()
			results <- result{receipt, err}
		}()
	}
	var winner legacyClaimReceipt
	for range 2 {
		received := <-results
		if received.err == nil {
			if winner.ID != "" || received.receipt.ID == "" || received.receipt.Incarnation == "" {
				t.Fatalf("additional or incomplete receipt: %#v", received.receipt)
			}
			winner = received.receipt
		} else if !errors.Is(received.err, ErrRuntimeBlocked) && !errors.Is(received.err, ErrRuntimeConflict) {
			t.Fatalf("unexpected competing claim failure: %v", received.err)
		}
	}
	if winner.ID == "" || winner.InstanceRevision != snapshot.Aggregate.Revision || winner.Revision != 1 ||
		winner.IssuerGeneration != runtimeidentity.ExecutionGeneration(authority.CurrentGeneration()) {
		t.Fatalf("incomplete committed claim: %#v", winner)
	}
	var captured []byte
	err = inTransaction(ctx, store, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, "SELECT assessment FROM runtime_recovery_claims WHERE instance_id=? AND id=?",
			scope.InstanceID, winner.ID).Scan(&captured)
	})
	var pin legacyClaimAssessment
	if err != nil || json.Unmarshal(captured, &pin) != nil || pin.Format != 1 || pin.Scope != scope || pin.Storage != f.Expected ||
		pin.Classification != runtimerecoveryassessment.ExecutionTerminated || pin.Inventory != snapshot.inventory ||
		len(pin.Commands) != 1 || pin.Commands[0].StartAttempt != "legacy-attempt" ||
		len(pin.Producers) != 1 || string(pin.Producers[0]) != f.Prior {
		t.Fatalf("incomplete original claim facts: %#v, %v", pin, err)
	}
	if _, err := store.ClaimRuntimeCommand(ctx, RuntimeCommandRequest{
		Scope: scope, Key: "next", VersionID: 1, Generation: winner.IssuerGeneration,
	}); !errors.Is(err, ErrRuntimeBlocked) {
		t.Fatalf("initial claim allowed admission: %v", err)
	}
	if err := store.commitLegacyOrdinaryCommand(ctx, RuntimeCommandRequest{
		Scope: scope, Key: "next", VersionID: 1,
	}, f.Path, f.Config, f.Expected, authority); !errors.Is(err, ErrRuntimeBlocked) {
		t.Fatalf("initial claim allowed qualified ordinary admission: %v", err)
	}
	lostAcknowledgment := errors.New("fixture lost commit acknowledgment")
	readback, err := store.finishLegacyRecoveryClaim(ctx, f.Path, f.Config, pin, winner, captured,
		authority, root, current, lostAcknowledgment)
	if err != nil || readback != winner {
		t.Fatalf("committed claim did not converge after lost acknowledgment: %#v, %v", readback, err)
	}
	absent := winner
	absent.ID = ""
	if receipt, err := store.finishLegacyRecoveryClaim(ctx, f.Path, f.Config, pin, absent, captured,
		authority, root, current, lostAcknowledgment); !errors.Is(err, lostAcknowledgment) || receipt.ID != "" {
		t.Fatalf("absent candidate returned success: %#v, %v", receipt, err)
	}
	root.BeginFatalPublication().Close()
	if receipt, err := store.finishLegacyRecoveryClaim(ctx, f.Path, f.Config, pin, winner, captured,
		authority, root, current, nil); !errors.Is(err, runtimecoordination.ErrClosed) || receipt.ID != "" {
		t.Fatalf("fatal authority returned a receipt: %#v, %v", receipt, err)
	}
	data, err := json.Marshal(winner)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("LEGACY_CLAIM_RECEIPT %s\n", data)
}

func proveLegacyOrdinaryOrdering(t *testing.T, ctx context.Context, store *Store, scope RuntimeScope,
	f legacyProducerFixture, authority *runtimecontainment.ActiveAuthority, domain runtimecontainment.Domain) {
	t.Helper()
	if f.Cut == "ordinary-storage-fatal" {
		if err := store.AttachNativeRuntime(ctx, f.Path, f.Config, f.Expected, authority); err != nil {
			t.Fatal(err)
		}
		owner := store.nativeRuntime.Load()
		owner.storage.FileIdentity = "invalidated"
		request := RuntimeCommandRequest{Scope: scope, Key: "first", VersionID: 1,
			Generation: runtimeidentity.ExecutionGeneration(authority.CurrentGeneration())}
		if result, err := store.ClaimRuntimeCommand(ctx, request); !errors.Is(err, errOperationalStorageIdentity) || result.ExecutionPermit() != nil {
			t.Fatalf("invalid held storage was not detected: %#v %v", result, err)
		}
		owner.storage = f.Expected
		if authority.IsAuthoritative() {
			t.Fatal("keeper watcher still saw live authority after observed storage loss")
		}
		request.Key = "later"
		if result, err := store.ClaimRuntimeCommand(ctx, request); err == nil || result.ExecutionPermit() != nil {
			t.Fatalf("restored expected identity reopened the shared gate: %#v %v", result, err)
		}
		return
	}
	request := RuntimeCommandRequest{Scope: scope, Key: "native-command", VersionID: 1}
	operation := "start"
	if f.Cut == "ordinary-stop" {
		request.VersionID, request.ExpectedAttempt, operation = 0, "legacy-attempt", "stop"
	}
	if _, err := store.commitLegacyRecoveryClaim(ctx, scope, f.Path, f.Config, f.Expected, authority); !errors.Is(err, ErrRuntimeBlocked) {
		t.Fatalf("clean source allowed a Recovery Claim: %v", err)
	}
	if f.Cut == "ordinary-fatal" {
		root, err := authority.CoordinationRoot(domain)
		if err != nil {
			t.Fatal(err)
		}
		root.BeginFatalPublication().Close()
	}
	err := store.commitLegacyOrdinaryCommand(ctx, request, f.Path, f.Config, f.Expected, authority)
	if f.Cut == "ordinary-fatal" {
		if !errors.Is(err, runtimecoordination.ErrClosed) {
			t.Fatalf("fatal authority did not block ordinary admission: %v", err)
		}
	} else if err != nil {
		t.Fatal(err)
	}
	err = inTransaction(ctx, store, func(tx *sql.Tx) error {
		var origins, commands int
		err := tx.QueryRowContext(ctx, `SELECT
			(SELECT count(*) FROM runtime_v4_command_origins WHERE instance_id=?1 AND operation=?2 AND command_key=?3 AND issuer_generation=?4),
			(SELECT count(*) FROM runtime_commands WHERE instance_id=?1 AND operation=?2 AND command_key=?3 AND claim_generation=?4)`,
			scope.InstanceID, operation, request.Key, authority.CurrentGeneration()).Scan(&origins, &commands)
		if err != nil {
			return err
		}
		want := 1
		if f.Cut == "ordinary-fatal" {
			want = 0
		}
		if origins != want || commands != want {
			t.Fatalf("ordinary command and native issuer origin disagree: %d %d want %d", origins, commands, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if f.Cut != "ordinary-fatal" {
		if _, err := store.commitLegacyRecoveryClaim(ctx, scope, f.Path, f.Config, f.Expected, authority); !errors.Is(err, ErrRuntimeBlocked) {
			t.Fatalf("ordinary publication allowed legacy takeover on a changed inventory: %v", err)
		}
	}
}

func emitLegacyFixture(t *testing.T, f legacyProducerFixture, generation runtimeidentity.ExecutionGeneration,
	instance runtimeconfigload.RuntimeInstanceID) {
	t.Helper()
	f.Prior, f.InstanceID = string(generation), string(instance)
	data, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("LEGACY_ORIGIN", string(data))
}

func proveLegacyReconciliation(t *testing.T, ctx context.Context, store *Store, scope RuntimeScope,
	f legacyProducerFixture, authority *runtimecontainment.ActiveAuthority, before LegacyRecoverySnapshot) {
	t.Helper()
	permit, err := store.acquireLegacyRecoveryPermit(ctx, scope, f.Path, f.Config, f.Expected, authority, false)
	if err != nil {
		t.Fatal(err)
	}
	if f.Cut == "reconcile-stale" {
		err := inTransaction(ctx, store, func(tx *sql.Tx) error {
			result, err := tx.ExecContext(ctx, `UPDATE runtime_commands SET outcome='failed', outcome_reason='test_stale'
				WHERE instance_id=? AND command_key='legacy-start' AND outcome IS NULL`, scope.InstanceID)
			return requireRow(result, err, ErrRuntimeConflict)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if f.Cut == "reconcile-corrupt-pin" {
		err := inTransaction(ctx, store, func(tx *sql.Tx) error {
			var encoded []byte
			if err := tx.QueryRowContext(ctx, "SELECT assessment FROM runtime_recovery_claims WHERE instance_id=?", scope.InstanceID).Scan(&encoded); err != nil {
				return err
			}
			var pin legacyClaimAssessment
			if err := json.Unmarshal(encoded, &pin); err != nil {
				return err
			}
			pin.Classification = runtimerecoveryassessment.CommandOnly
			encoded, err := json.Marshal(pin)
			if err != nil {
				return err
			}
			result, err := tx.ExecContext(ctx, "UPDATE runtime_recovery_claims SET assessment=? WHERE instance_id=?", encoded, scope.InstanceID)
			return requireRow(result, err, ErrRuntimeConflict)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if f.Cut == "reconcile-kill-attempt" {
		cut, err := store.resolveLegacyClaimAttempt(ctx, scope, permit)
		if err != nil || cut.stage != "attempt_resolved" {
			t.Fatalf("Attempt cut before hard kill: %#v %v", cut, err)
		}
		return
	}
	err = store.reconcileLegacyRecovery(ctx, scope, permit)
	if f.Cut == "reconcile-stale" || f.Cut == "reconcile-corrupt-pin" {
		if !errors.Is(err, ErrRuntimeConflict) {
			t.Fatalf("same-revision changed command did not stop reconciliation: %v", err)
		}
	} else if err != nil {
		t.Fatal(err)
	}
	err = inTransaction(ctx, store, func(tx *sql.Tx) error {
		r := repository{ctx: ctx, tx: tx}
		aggregate, err := r.readRuntimeAggregate(scope.InstanceID)
		if err != nil {
			return err
		}
		if f.Cut == "reconcile-command-only" {
			var stage string
			if err := tx.QueryRowContext(ctx, "SELECT stage FROM runtime_recovery_claims WHERE instance_id=?", scope.InstanceID).Scan(&stage); err != nil {
				return err
			}
			command, err := r.readRuntimeCommand(scope.InstanceID, "start", "legacy-start")
			if err != nil {
				return err
			}
			if stage != "commands_resolved" || len(aggregate.Attempts) != 0 || aggregate.Revision != before.Aggregate.Revision ||
				command.Outcome != "failed" || command.Reason != "recovered_no_mutation" || command.Attempt != "" {
				t.Fatalf("command-only reconciliation mismatch: %s %#v %#v", stage, aggregate, command)
			}
			return nil
		}
		var stage string
		var ready bool
		if err := tx.QueryRowContext(ctx, `SELECT c.stage, a.ready FROM runtime_recovery_claims c
			JOIN runtime_attempts a ON a.instance_id=c.instance_id AND a.id='legacy-attempt'
			WHERE c.instance_id=?`, scope.InstanceID).Scan(&stage, &ready); err != nil {
			return err
		}
		start, err := r.readRuntimeCommand(scope.InstanceID, "start", "legacy-start")
		if err != nil {
			return err
		}
		last := aggregate.Attempts[0]
		original := before.Aggregate.Attempts[0]
		if last.ID != original.ID || last.VersionID != original.VersionID || last.Generation != original.Generation || ready != before.Attempts[0].Ready {
			t.Fatalf("Attempt history changed: before=%#v after=%#v ready=%v", original, last, ready)
		}
		switch f.Cut {
		case "reconcile-stale":
			if stage != "claimed" || last != original || aggregate.Revision != before.Aggregate.Revision || start.Reason != "test_stale" {
				t.Fatalf("blocked reconciliation wrote facts: stage=%s aggregate=%#v command=%#v", stage, aggregate, start)
			}
		case "reconcile-corrupt-pin":
			if stage != "claimed" || last != original || aggregate.Revision != before.Aggregate.Revision || start.Outcome != "" {
				t.Fatalf("altered pin reached a durable cut: %s %#v %#v", stage, aggregate, start)
			}
		case "reconcile-unbound":
			if stage != "commands_resolved" || last.Generation != "" || last.TerminalBasis != runtimeidentity.TerminalCompletionRecoveryReconciled ||
				start.Outcome != "failed" || start.Reason != "recovered_before_preparation" || start.Attempt != last.ID {
				t.Fatalf("unbound reconciliation mismatch: %s %#v %#v", stage, aggregate, start)
			}
		case "reconcile-bound", "reconcile-kill-commands":
			if stage != "commands_resolved" || last.Phase != runtimeidentity.AttemptPhaseFailed ||
				last.TerminalBasis != runtimeidentity.TerminalCompletionRecoveryReconciled || aggregate.Revision != before.Aggregate.Revision+1 ||
				start.Outcome != "failed" || start.Reason != "interrupted_recovered" || start.Attempt != last.ID {
				t.Fatalf("bound reconciliation mismatch: stage=%s aggregate=%#v command=%#v", stage, aggregate, start)
			}
		case "reconcile-shutdown":
			stop, err := r.readRuntimeCommand(scope.InstanceID, "stop", "legacy-stop")
			if err != nil {
				return err
			}
			if stage != "commands_resolved" || last != original || aggregate.Revision != before.Aggregate.Revision ||
				start.Outcome != "succeeded" || stop.Outcome != "satisfied" || stop.Reason != "recovered_already_stopped" || stop.Attempt != last.ID {
				t.Fatalf("Owner terminal was not preserved: stage=%s aggregate=%#v start=%#v stop=%#v", stage, aggregate, start, stop)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func proveLegacyReconciliationRestart(t *testing.T, ctx context.Context, store *Store, scope RuntimeScope,
	f legacyProducerFixture, authority *runtimecontainment.ActiveAuthority, domain runtimecontainment.Domain) {
	t.Helper()
	var firstIssuer string
	var revision runtimeidentity.Revision
	err := inTransaction(ctx, store, func(tx *sql.Tx) error {
		var stage string
		var raw []byte
		err := tx.QueryRowContext(ctx, `SELECT stage, issuer_generation, instance_revision
			FROM runtime_recovery_claims WHERE instance_id=?`, scope.InstanceID).Scan(&stage, &firstIssuer, &raw)
		if err != nil {
			return err
		}
		expected := "commands_resolved"
		if f.Cut == "reconcile-kill-attempt" {
			expected = "attempt_resolved"
		}
		if stage != expected {
			t.Fatalf("wrong retained stage: %s", stage)
		}
		revision, err = decodeRecoveryRevision(raw)
		return err
	})
	if err != nil || authority.ReadGeneration(ctx, domain, firstIssuer).Kind() != runtimecontainment.EvidenceGenerationTerminated {
		t.Fatalf("no native proof of terminated reconciliation issuer: %v", err)
	}
	if f.Cut == "reconcile-kill-attempt" {
		permit, err := store.acquireLegacyRecoveryPermit(ctx, scope, f.Path, f.Config, f.Expected, authority, true)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.reconcileLegacyRecovery(ctx, scope, permit); err != nil {
			t.Fatal(err)
		}
	}
	err = inTransaction(ctx, store, func(tx *sql.Tx) error {
		r := repository{ctx: ctx, tx: tx}
		aggregate, err := r.readRuntimeAggregate(scope.InstanceID)
		if err != nil {
			return err
		}
		command, err := r.readRuntimeCommand(scope.InstanceID, "start", "legacy-start")
		if err != nil {
			return err
		}
		var stage string
		if err := tx.QueryRowContext(ctx, "SELECT stage FROM runtime_recovery_claims WHERE instance_id=?", scope.InstanceID).Scan(&stage); err != nil {
			return err
		}
		if stage != "commands_resolved" || aggregate.Revision != revision ||
			aggregate.Attempts[0].TerminalBasis != runtimeidentity.TerminalCompletionRecoveryReconciled ||
			command.Outcome != "failed" || command.Reason != "interrupted_recovered" {
			t.Fatalf("reopened cut changed the accepted facts: %s %#v %#v", stage, aggregate, command)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
