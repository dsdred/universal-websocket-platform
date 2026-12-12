package runtimepilot

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/dsdred/universal-websocket-platform/internal/message"
	"github.com/dsdred/universal-websocket-platform/internal/runtime"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfig"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainmentcomposition"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimelifecycle"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
	"github.com/go-chi/chi/v5"
)

func TestManagedStopDuringStartUsesExactAttempt(t *testing.T) {
	if goruntime.GOOS != "windows" && goruntime.GOOS != "linux" {
		t.Skip("native containment is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	const descriptorEnv = "UWP_TEST_EXACT_STOP_DESCRIPTOR"
	encoded := os.Getenv(descriptorEnv)
	if encoded == "" {
		config, err := runtimecontainment.Provision(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		value, err := json.Marshal(config)
		if err != nil {
			t.Fatal(err)
		}
		child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestManagedStopDuringStartUsesExactAttempt$", "-test.v")
		child.Env = append(os.Environ(), descriptorEnv+"="+string(value))
		if output, err := child.CombinedOutput(); err != nil {
			t.Fatalf("managed child: %v\n%s", err, output)
		}
		return
	}
	var config runtimecontainment.LocalConfig
	if err := json.Unmarshal([]byte(encoded), &config); err != nil {
		t.Fatal(err)
	}
	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil {
		t.Fatal(err)
	}
	authority, err := runtimecontainmentcomposition.NewGenerationGate(ctx, domain, runtimecontainment.AcquireProcessContainment(domain, config))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "db.sqlite")
	if err := configurationstore.Initialize(ctx, path); err != nil {
		t.Fatal(err)
	}
	store, err := configurationstore.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.ConfigureOperator(ctx, "verifier", false); err != nil {
		t.Fatal(err)
	}
	if err := store.EnableRuntimeOperationalStorage(ctx); err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	store.RegisterRoutes(router)
	send := func(method, path, body string, status int) {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/workspaces"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, res.Code, res.Body)
		}
	}
	const versions = "/1/configurations/1/versions"
	send(http.MethodPost, "", `{"name":"Workspace"}`, 201)
	send(http.MethodPost, "/1/configurations", `{"name":"Configuration"}`, 201)
	send(http.MethodPost, versions, "", 201)
	send(http.MethodPut, versions+"/1/listener/tls", `{"enabled":true,"certificateRef":"cert","privateKeyRef":"key","minVersion":"1.2"}`, 200)
	send(http.MethodPut, versions+"/1/authentication", `{"enabled":true,"providers":[{"name":"key","enabled":true,"type":"api-key","priority":1,"apiKey":{"header":"X-API-Key","secretRef":"api"}}]}`, 200)
	send(http.MethodPost, versions+"/1/publish", "", 200)

	preparing := make(chan struct{})
	resolver, err := secretresolver.NewMemory(nil)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := New(store, authority, &runtime.DependencyBindings{
		SecretResolver: resolver,
		PrepareSecrets: func(launch context.Context, _ runtimeconfig.Snapshot) (secretresolver.Resolver, error) {
			close(preparing)
			select {
			case <-launch.Done():
				return nil, launch.Err()
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Shutdown(ctx)
	scope := configurationstore.RuntimeScope{WorkspaceID: 1, ConfigurationID: 1}
	start := configurationstore.RuntimeCommandRequest{Scope: scope, Key: "start", VersionID: 1}
	result, err := controller.submit(ctx, start, false)
	if err != nil || !result.NewClaim {
		t.Fatalf("Start claim: %v %v", result, err)
	}
	select {
	case <-preparing:
	case <-ctx.Done():
		t.Fatal("Start never reached managed bootstrap")
	}
	scope.InstanceID = result.InstanceID
	startRecord, err := store.RuntimeCommand(ctx, scope, "start", start.Key)
	if err != nil || startRecord.StartAttempt == "" || startRecord.Outcome != "" {
		t.Fatalf("exact pending Start: %v %v", startRecord, err)
	}
	stop := configurationstore.RuntimeCommandRequest{Scope: scope, Key: "stop", ExpectedAttempt: startRecord.StartAttempt}
	result, err = controller.submit(ctx, stop, false)
	if err != nil || !result.NewClaim {
		t.Fatalf("Stop claim: %v %v", result, err)
	}
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		stopRecord, stopErr := store.RuntimeCommand(ctx, scope, "stop", stop.Key)
		startRecord, startErr := store.RuntimeCommand(ctx, scope, "start", start.Key)
		if stopErr != nil || startErr != nil {
			t.Fatalf("exact status: %v %v", stopErr, startErr)
		}
		if stopRecord.Outcome != "" && startRecord.Outcome != "" {
			if stopRecord.Outcome != "succeeded" || startRecord.Outcome != "stopped_before_running" ||
				startRecord.Attempt != stop.ExpectedAttempt || stopRecord.Attempt != stop.ExpectedAttempt {
				t.Fatalf("wrong convergence: Start %v Stop %v", startRecord, stopRecord)
			}
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("pending Stop never converged: Start %v Stop %v", startRecord, stopRecord)
		case <-ticker.C:
		}
	}
	view, err := controller.identity.ReadRuntimeInstance(scope.InstanceID)
	if err != nil || view.ActualState() != "stopped" {
		t.Fatalf("managed result: %v %v", view, err)
	}

	t.Run("Owner cleanup after Ready is refused", func(t *testing.T) {
		const exact = runtimeconfigload.LaunchAttemptID("ready-refused-attempt")
		generation, err := authority.Current(ctx)
		if err != nil {
			t.Fatal(err)
		}
		command, err := store.ClaimRuntimeCommand(ctx, configurationstore.RuntimeCommandRequest{
			Scope: scope, Key: "ready-refused", VersionID: 1, Generation: runtimeidentity.ExecutionGeneration(generation),
		})
		if err != nil || command.ExecutionPermit() == nil {
			t.Fatalf("cleanup fixture claim: %v %v", command, err)
		}
		defer store.ReleaseRuntimeCommandPermit(command.ExecutionPermit())
		attempt, err := controller.identity.ConditionalClaimLaunchAttempt(scope.InstanceID, view.Revision(), exact, 1)
		if err != nil || !attempt.Committed() {
			t.Fatalf("fixture attempt: %v %v", attempt, err)
		}
		bound, err := controller.identity.ConditionalBindExecutionGeneration(scope.InstanceID, attempt.Revision(), exact, runtimeidentity.ExecutionGeneration(generation))
		if err != nil || !bound.Committed() {
			t.Fatalf("fixture binding: %v %v", bound, err)
		}
		portListener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		port := uint16(portListener.Addr().(*net.TCPAddr).Port)
		portListener.Close()
		rejected := errors.New("fixture refuses Ready")
		owner, err := runtimelifecycle.NewManagedOwner(1, 1, scope.InstanceID,
			func() (runtimeconfigload.LaunchAttemptID, error) { return exact, nil },
			&runtime.DependencyBindings{SecretResolver: resolver, LegacyMessageHandler: message.NewEchoHandler()},
			runtimelifecycle.ManagedHooks{Ready: func(runtimelifecycle.AttemptFact, runtimeconfig.ListenerSnapshot) error {
				return rejected
			}})
		if err != nil {
			t.Fatal(err)
		}
		preparation, err := owner.PrepareStart(runtimelifecycle.NewStartRequest(1, 1, 1))
		if err != nil {
			t.Fatal(err)
		}
		version := configurationversion.ConfigurationVersion{ID: 1, ConfigurationID: 1, Number: 1, State: configurationversion.Published,
			Listener: configurationversion.ListenerSettings{Host: "127.0.0.1", Port: port,
				TLS:      configurationversion.TLSSettings{MinVersion: "1.2"},
				Timeouts: configurationversion.TimeoutSettings{HandshakeSeconds: 10, ReadSeconds: 30, WriteSeconds: 20, IdleSeconds: 60}}}
		snapshot, diagnostics := runtimeconfig.NewBuilder().Build(runtimeconfigload.NewDetachedLoadResult(
			preparation.LoadRequest(), version, 1, true, "uwp.configuration", 1))
		if len(diagnostics) != 0 {
			t.Fatalf("fixture snapshot: %v", diagnostics)
		}
		outcome, err := owner.Start(ctx, preparation, runtimelifecycle.PreparedSnapshot(snapshot))
		if !errors.Is(err, rejected) || outcome.Attempt().TerminalKind() != runtimelifecycle.AttemptStopped {
			t.Fatalf("expected shutdown after refusing Ready: %v %v", outcome.Kind(), err)
		}
		fixture := &instance{scope: scope, owner: owner}
		result, err := controller.stop(ctx, fixture, exact)
		if err != nil || result.Outcome != "succeeded" {
			t.Fatalf("exact Stop failed to publish authentic Owner cleanup: %v %v", result, err)
		}
		if err := controller.publishTerminal(fixture, outcome.Attempt()); err != nil {
			t.Fatalf("late Start could not observe the same cleanup: %v", err)
		}
		clean, err := controller.identity.ReadRuntimeInstance(scope.InstanceID)
		if err != nil || clean.ActualState() != runtimeidentity.ActualStateStopped {
			t.Fatalf("durable cleanup was not recorded: %v %v", clean, err)
		}
	})
}
