package configurationstore

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

func TestDurableRuntimeClaimAttemptAndCommandReplay(t *testing.T) {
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
	scope := RuntimeScope{WorkspaceID: 1, ConfigurationID: 1}
	if id, err := f.store.RuntimeIdentity(ctx, scope); err != nil || id != "" {
		t.Fatalf("read provisioned an identity: %q, %v", id, err)
	}
	input := RuntimeCommandRequest{Scope: scope, Key: "start-a", VersionID: 1, Generation: "generation-a"}
	var first, second RuntimeCommand
	var firstErr, secondErr error
	var wait sync.WaitGroup
	wait.Add(2)
	go func() { defer wait.Done(); first, firstErr = f.store.ClaimRuntimeCommand(ctx, input) }()
	go func() { defer wait.Done(); second, secondErr = f.store.ClaimRuntimeCommand(ctx, input) }()
	wait.Wait()
	if firstErr != nil || secondErr != nil || first.NewClaim == second.NewClaim || first.InstanceID == "" || first.InstanceID != second.InstanceID {
		t.Fatalf("duplicate claims: %#v/%v %#v/%v", first, firstErr, second, secondErr)
	}
	pending, err := f.store.RuntimeCommand(ctx, scope, "start", input.Key)
	if err != nil || !pending.Pending() || pending.ExecutionPermit() != nil {
		t.Fatalf("durable pending read exposed execution authority or lost status: %#v %v", pending, err)
	}
	startPermit := first.ExecutionPermit()
	if startPermit == nil {
		startPermit = second.ExecutionPermit()
	}
	input.Scope.InstanceID = first.InstanceID
	identities := runtimeidentity.NewDurableStore(f.store)
	claim, err := identities.ConditionalClaimLaunchAttempt(first.InstanceID, 1, "attempt-a", 1)
	if err != nil || !claim.Committed() {
		t.Fatalf("attempt claim: %v, %v", claim, err)
	}
	bound, err := identities.ConditionalBindExecutionGeneration(first.InstanceID, claim.Revision(), "attempt-a", "generation-a")
	if err != nil || !bound.Committed() {
		t.Fatalf("attempt binding: %v, %v", bound, err)
	}
	running, err := identities.ConditionalPublishRunning(first.InstanceID, bound.Revision(), "attempt-a")
	if err != nil || !running.Committed() {
		t.Fatalf("Running publication: %v, %v", running, err)
	}
	wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
	wantResponse(t, f.request("POST", versionsPath+"/2/publish", "", ""), 200)
	wantResponse(t, f.request("DELETE", configurationPath, "", ""), 409)
	if replay, err := f.store.ClaimRuntimeCommand(ctx, input); err != nil ||
		replay.NewClaim || replay.VersionID != 1 || replay.Outcome != "" {
		t.Fatalf("Published → Archived changed committed replay: %#v, %v", replay, err)
	}
	conflict := input
	conflict.VersionID = 2
	if _, err := f.store.ClaimRuntimeCommand(ctx, conflict); !errors.Is(err, ErrRuntimeConflict) {
		t.Fatalf("different intent using same key: %v", err)
	}
	stop := RuntimeCommandRequest{Scope: input.Scope, Key: "stop-a", ExpectedAttempt: "attempt-a", Generation: input.Generation}
	stopClaim, err := f.store.ClaimRuntimeCommand(ctx, stop)
	if err != nil {
		t.Fatal(err)
	}
	stopping, err := identities.ConditionalClaimStop(first.InstanceID, running.Revision(), "attempt-a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := identities.OwnerTerminalPublisher().ConditionalPublishShutdownCompleted(first.InstanceID, stopping.Revision(), "attempt-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.CompleteRuntimeCommand(ctx, stopClaim.ExecutionPermit(), RuntimeCommandResult{Outcome: "succeeded", Attempt: "attempt-a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.CompleteRuntimeCommand(ctx, startPermit, RuntimeCommandResult{Outcome: "succeeded", Attempt: "attempt-a"}); err != nil {
		t.Fatalf("Start's confirmed Ready result was lost after Stop: %v", err)
	}
	settled, err := f.store.RuntimeCommand(ctx, scope, "start", input.Key)
	if err != nil || settled.Pending() || settled.Outcome != "succeeded" || !pending.Pending() {
		t.Fatalf("completion changed a prior exact observation or lost terminal facts: %#v %v", settled, err)
	}
	later := input
	later.Key = "later-start"
	later.VersionID = 2
	laterClaim, err := f.store.ClaimRuntimeCommand(ctx, later)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.CompleteRuntimeCommand(ctx, laterClaim.ExecutionPermit(), RuntimeCommandResult{Outcome: "succeeded", Attempt: "attempt-a"}); !errors.Is(err, ErrRuntimeConflict) {
		t.Fatalf("new Start used earlier Ready fact: %v", err)
	}
	if _, err := f.store.CompleteRuntimeCommand(ctx, laterClaim.ExecutionPermit(), RuntimeCommandResult{Outcome: "failed", Reason: "startup_failed"}); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if prior, err := reopened.RuntimeCommand(ctx, input.Scope, "stop", "stop-a"); err != nil || prior.Outcome != "succeeded" {
		t.Fatalf("terminal result was lost at reopen: %#v, %v", prior, err)
	}
	restart := RuntimeCommandRequest{Scope: scope, Key: "start-b", VersionID: 2, Generation: "generation-b"}
	if next, err := reopened.ClaimRuntimeCommand(ctx, restart); err != nil || !next.NewClaim || next.InstanceID != first.InstanceID {
		t.Fatalf("new generation did not retain Instance identity: %#v, %v", next, err)
	}
}

func TestRuntimeCrashBarrierAndDeleteRace(t *testing.T) {
	ctx := context.Background()
	f, path := createFixture(t)
	seed(t, f)
	for _, target := range []struct{ path, create string }{
		{versionsPath, ""},
		{"/api/v1/workspaces/1/configurations/2/versions", `{"name":"Independent Runtime"}`},
		{"/api/v1/workspaces/1/configurations/3/versions", `{"name":"Racing Runtime"}`},
	} {
		if target.create != "" {
			wantResponse(t, f.request("POST", "/api/v1/workspaces/1/configurations", target.create, ""), 201)
		}
		wantResponse(t, f.request("POST", target.path, "", ""), 201)
	}
	wantResponse(t, f.request("POST", versionsPath+"/1/publish", "", ""), 200)
	wantResponse(t, f.request("POST", "/api/v1/workspaces/1/configurations/2/versions/2/publish", "", ""), 200)
	wantResponse(t, f.request("POST", "/api/v1/workspaces/1/configurations/3/versions/3/publish", "", ""), 200)
	if err := f.store.ConfigureOperator(ctx, "verifier", false); err != nil {
		t.Fatal(err)
	}
	if err := f.store.EnableRuntimeOperationalStorage(ctx); err != nil {
		t.Fatal(err)
	}
	scope := RuntimeScope{WorkspaceID: 1, ConfigurationID: 1}
	pending := RuntimeCommandRequest{Scope: scope, Key: "old-command", VersionID: 1, Generation: "old-generation"}
	oldClaim, err := f.store.ClaimRuntimeCommand(ctx, pending)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if _, err := reopened.CompleteRuntimeCommand(ctx, oldClaim.ExecutionPermit(), RuntimeCommandResult{Outcome: "failed"}); !errors.Is(err, ErrRuntimeBlocked) {
		t.Fatalf("reopened store restored an execution permit: %v", err)
	}
	retry := RuntimeCommandRequest{Scope: scope, Key: "fresh-command", VersionID: 1, Generation: "new-generation"}
	if _, err := reopened.ClaimRuntimeCommand(ctx, retry); !errors.Is(err, ErrRuntimeBlocked) {
		t.Fatalf("earlier command did not fence its Instance: %v", err)
	}
	if replay, err := reopened.ClaimRuntimeCommand(ctx, pending); err != nil || replay.NewClaim || replay.Outcome != "" {
		t.Fatalf("pending replay recreated execution permit: %#v, %v", replay, err)
	}
	retry.Scope.ConfigurationID, retry.VersionID = 2, 2
	if result, err := reopened.ClaimRuntimeCommand(ctx, retry); err != nil || !result.NewClaim {
		t.Fatalf("crash barrier blocked another Configuration: %#v, %v", result, err)
	}
	retry.Scope.ConfigurationID, retry.VersionID = 3, 3
	var claimErr, deleteErr error
	var wait sync.WaitGroup
	wait.Add(2)
	go func() { defer wait.Done(); _, claimErr = reopened.ClaimRuntimeCommand(ctx, retry) }()
	go func() { defer wait.Done(); deleteErr = (configurationOperations{reopened}).Delete(ctx, 1, 3) }()
	wait.Wait()
	if (claimErr == nil) == (deleteErr == nil) {
		t.Fatalf("Delete and first claim were not serialized: %v, %v", claimErr, deleteErr)
	}
}

func TestPendingStartStopRequiresLiveExactAttempt(t *testing.T) {
	ctx := context.Background()
	f, _ := createFixture(t)
	seed(t, f)
	wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
	wantResponse(t, f.request("POST", versionsPath+"/1/publish", "", ""), 200)
	if err := f.store.ConfigureOperator(ctx, "verifier", false); err != nil {
		t.Fatal(err)
	}
	if err := f.store.EnableRuntimeOperationalStorage(ctx); err != nil {
		t.Fatal(err)
	}
	first := RuntimeCommandRequest{
		Scope: RuntimeScope{WorkspaceID: 1, ConfigurationID: 1},
		Key:   "first-start", VersionID: 1, Generation: "current-generation",
	}
	claim, err := f.store.ClaimRuntimeCommand(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	first.Scope.InstanceID = claim.InstanceID
	identities := runtimeidentity.NewDurableStore(f.store)
	oldAttempt, err := identities.ConditionalClaimLaunchAttempt(claim.InstanceID, 1, "old-attempt", 1)
	if err != nil {
		t.Fatal(err)
	}
	failed, err := identities.OwnerTerminalPublisher().ConditionalPublishNoHostProduced(claim.InstanceID, oldAttempt.Revision(), "old-attempt", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.CompleteRuntimeCommand(ctx, claim.ExecutionPermit(), RuntimeCommandResult{Outcome: "failed", Attempt: "old-attempt", Reason: "compiler_rejected"}); err != nil {
		t.Fatal(err)
	}

	current := first
	current.Key = "current-start"
	currentClaim, err := f.store.ClaimRuntimeCommand(ctx, current)
	if err != nil {
		t.Fatal(err)
	}
	stop := RuntimeCommandRequest{Scope: first.Scope, Key: "stop", ExpectedAttempt: "old-attempt", Generation: first.Generation}
	if _, err := f.store.ClaimRuntimeCommand(ctx, stop); !errors.Is(err, ErrRuntimeConflict) {
		t.Fatalf("historical attempt occupied pending Stop: %v", err)
	}
	prepared, err := identities.ConditionalClaimLaunchAttempt(claim.InstanceID, failed.Revision(), "new-attempt", 1)
	if err != nil {
		t.Fatal(err)
	}
	if blocked, err := f.store.RuntimeCrashBarrier(ctx, first.Scope, first.Generation); err != nil || blocked {
		t.Fatalf("live attempt before bind was marked stale: %v/%v", blocked, err)
	}
	stop.ExpectedAttempt = "new-attempt"
	accepted, err := f.store.ClaimRuntimeCommand(ctx, stop)
	if err != nil || accepted.ExecutionPermit() == nil {
		t.Fatalf("exact unbound current attempt did not admit Stop: %v", err)
	}
	f.store.ReleaseRuntimeCommandPermit(currentClaim.ExecutionPermit())
	stop.Key = "another-stop"
	if _, err := f.store.ClaimRuntimeCommand(ctx, stop); !errors.Is(err, ErrRuntimeBlocked) {
		t.Fatalf("abandoned Start still admitted an unbound Stop: %v", err)
	}
	if _, err := f.store.CompleteRuntimeCommand(ctx, accepted.ExecutionPermit(),
		RuntimeCommandResult{Outcome: "conflict", Attempt: stop.ExpectedAttempt, Reason: "attempt_conflict"}); err != nil {
		t.Fatal(err)
	}
	bound, err := identities.ConditionalBindExecutionGeneration(claim.InstanceID, prepared.Revision(), stop.ExpectedAttempt, first.Generation)
	if err != nil || !bound.Committed() {
		t.Fatalf("bind: %v %v", bound, err)
	}
	ready, err := identities.ConditionalPublishRunning(claim.InstanceID, bound.Revision(), stop.ExpectedAttempt)
	if err != nil || !ready.Committed() {
		t.Fatalf("ready: %v %v", ready, err)
	}
	if exact, err := f.store.ClaimRuntimeCommand(ctx, stop); err != nil || exact.ExecutionPermit() == nil {
		t.Fatalf("loss of Start result unnecessarily fenced the exact Ready Host's Stop: %v", err)
	}
}
