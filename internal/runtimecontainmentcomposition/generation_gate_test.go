package runtimecontainmentcomposition

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/dsdred/universal-websocket-platform/internal/configurationloader"
	runtimeplatform "github.com/dsdred/universal-websocket-platform/internal/runtime"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecommandidempotency"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimelifecycle"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeorchestrationbinding"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeorchestrationcontinuation"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
)

const generationProofConfig = "UWP_TEST_GENERATION_GATE_DESCRIPTOR"

func TestNativeGenerationGateBeforeManagedLoad(t *testing.T) {
	if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		t.Skip("native adapter not supported")
	}
	if encoded := os.Getenv(generationProofConfig); encoded != "" {
		exerciseNativeGenerationGate(t, encoded)
		return
	}
	config, err := runtimecontainment.Provision(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	run := func(prior string) string {
		t.Helper()
		child := exec.Command(os.Args[0], "-test.run=^TestNativeGenerationGateBeforeManagedLoad$", "-test.v")
		child.Env = append(os.Environ(), generationProofConfig+"="+string(encoded), "UWP_TEST_PRIOR_GENERATION="+prior)
		out, err := child.CombinedOutput()
		if err != nil {
			t.Fatalf("generation proof child: %v\n%s", err, out)
		}
		for _, line := range strings.Split(string(out), "\n") {
			if after, ok := strings.CutPrefix(strings.TrimSpace(line), "GENERATION "); ok {
				return after
			}
		}
		t.Fatalf("missing committed generation: %s", out)
		return ""
	}
	first := run("")
	if next := run(first); next == first {
		t.Fatal("restart reused execution generation")
	}
}

func exerciseNativeGenerationGate(t *testing.T, encoded string) {
	t.Helper()
	ctx := context.Background()
	var config runtimecontainment.LocalConfig
	if err := json.Unmarshal([]byte(encoded), &config); err != nil {
		t.Fatal(err)
	}
	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil {
		t.Fatal(err)
	}
	gate, err := NewGenerationGate(ctx, domain, runtimecontainment.AcquireProcessContainment(domain, config))
	if err != nil {
		t.Fatal(err)
	}
	generation, err := gate.Current(ctx)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("GENERATION " + string(generation))
	prior := runtimeorchestrationbinding.ExecutionGeneration(os.Getenv("UWP_TEST_PRIOR_GENERATION"))
	if prior != "" {
		testManagedGeneration(t, gate, config.ExpectedDomain, prior, 0)
	}
	testManagedGeneration(t, gate, config.ExpectedDomain, generation, 1)
}

type testGenerationSource func(uint64, uint64, uint64) (configurationloader.SourceObservation, error)

func (source testGenerationSource) LoadExact(workspace, config, version uint64) (configurationloader.SourceObservation, error) {
	return source(workspace, config, version)
}

func testManagedGeneration(t *testing.T, gate *GenerationGate, domain string, generation runtimeorchestrationbinding.ExecutionGeneration, wantLoads int) {
	t.Helper()
	ctx := context.Background()
	const instance runtimeconfigload.RuntimeInstanceID = "proof-instance"
	const attempt runtimeconfigload.LaunchAttemptID = "proof-attempt"
	identity := runtimeidentity.NewStore()
	if err := identity.CreateRuntimeInstance(11, 22, instance); err != nil {
		t.Fatal(err)
	}
	boundary, err := runtimecommandidempotency.NewBoundary(runtimecommandidempotency.NewMemoryStorage())
	if err != nil {
		t.Fatal(err)
	}
	continuation, err := runtimeorchestrationcontinuation.New(boundary, identity)
	if err != nil {
		t.Fatal(err)
	}
	resolver, err := secretresolver.NewMemory(nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := runtimelifecycle.NewOwner(11, 22, instance, func() (runtimeconfigload.LaunchAttemptID, error) {
		return attempt, nil
	}, &runtimeplatform.DependencyBindings{SecretResolver: resolver})
	if err != nil {
		t.Fatal(err)
	}
	loads := 0
	loader := configurationloader.New(testGenerationSource(func(w, c, v uint64) (configurationloader.SourceObservation, error) {
		loads++
		history, err := identity.ReadLaunchAttemptHistory(instance)
		if w != 11 || c != 22 || v != 33 || err != nil || len(history) != 1 ||
			history[0].LaunchAttemptID() != attempt || history[0].ExecutionGeneration() != runtimeidentity.ExecutionGeneration(generation) {
			t.Fatalf("LoadExact ran before exact DP-014 binding: %v/%v", history, err)
		}
		return configurationloader.SourceObservation{}, configurationloader.ErrSourceUnavailable
	}))
	flow, err := gate.NewManagedFlow(owner, loader, continuation)
	if err != nil {
		t.Fatal(err)
	}
	scope, _ := runtimecommandidempotency.NewScope(domain, 11, 22, instance, runtimecommandidempotency.OperationStart)
	intent, _ := runtimecommandidempotency.NewStartIntent(33)
	_, _ = boundary.ExecuteManagedStart(ctx, scope, "start", intent, 1, generation,
		func(context.Context, runtimeorchestrationbinding.OrchestrationAuthorizationRequest) error { return nil },
		func(binding runtimeorchestrationbinding.StartExecutionBinding) (runtimecommandidempotency.TerminalOutcome, error) {
			_, startErr := flow.StartManaged(ctx, runtimelifecycle.NewStartRequest(11, 22, 33), binding)
			if wantLoads == 0 && !errors.Is(startErr, errContainmentUnavailable) {
				t.Fatalf("stale generation was not rejected by the live gate: %v", startErr)
			}
			return runtimecommandidempotency.TerminalOutcome{}, errors.New("proof ends at load")
		})
	if loads != wantLoads {
		t.Fatalf("LoadExact calls: got %d want %d", loads, wantLoads)
	}
	if wantLoads == 0 {
		history, err := identity.ReadLaunchAttemptHistory(instance)
		if err != nil || len(history) != 0 {
			t.Fatalf("stale generation claimed an attempt: %v/%v", history, err)
		}
	}
}
