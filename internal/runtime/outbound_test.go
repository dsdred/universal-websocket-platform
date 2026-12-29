package runtime

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/dsdred/universal-websocket-platform/internal/httpreply"
	"github.com/dsdred/universal-websocket-platform/internal/message"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfig"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
)

var errPreflightDenied = errors.New("preflight denied")

func TestOutboundAdmissionQuotasAndSingleWrite(t *testing.T) {
	host := runningOutboundHost(t, validSnapshot())
	ctx := context.Background()
	admit := host.admitOutbound("inventory")

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := admit(canceled, "canceled"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled admission = %v", err)
	}

	host.closeOutboundAdmission()
	if _, err := admit(ctx, "stopped"); !errors.Is(err, httpreply.ErrAdmissionClosed) {
		t.Fatalf("closed admission = %v", err)
	}
	host.openOutboundAdmission()

	permit, err := admit(ctx, "session")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admit(ctx, "session"); !errors.Is(err, httpreply.ErrBusy) {
		t.Fatalf("second in-flight admission = %v", err)
	}
	if err := permit.AuthorizeFirstWrite(); err != nil {
		t.Fatal(err)
	}
	if err := permit.AuthorizeFirstWrite(); !errors.Is(err, errHandlerBindings) {
		t.Fatalf("second write authorization = %v", err)
	}
	permit.Release()
	if err := permit.AuthorizeFirstWrite(); !errors.Is(err, errHandlerBindings) {
		t.Fatalf("authorization after release = %v", err)
	}

	var held []httpreply.Permit
	for index := 0; index < outboundPerHandler; index++ {
		permit, err := admit(ctx, fmt.Sprintf("handler-%d", index))
		if err != nil {
			t.Fatal(err)
		}
		held = append(held, permit)
	}
	if _, err := admit(ctx, "handler-overflow"); !errors.Is(err, httpreply.ErrBusy) {
		t.Fatalf("handler cap = %v", err)
	}
	held[0].Release()
	replacement, err := admit(ctx, "handler-replacement")
	if err != nil {
		t.Fatal(err)
	}
	replacement.Release()
	for _, permit := range held[1:] {
		permit.Release()
	}
}

func TestOutboundStopWinsBeforeFirstWrite(t *testing.T) {
	host := runningOutboundHost(t, validSnapshot())
	permit, err := host.admitOutbound("inventory")(context.Background(), "pending")
	if err != nil {
		t.Fatal(err)
	}
	host.closeOutboundAdmission()
	if err := permit.AuthorizeFirstWrite(); !errors.Is(err, httpreply.ErrAdmissionClosed) {
		t.Fatalf("write after Stop = %v", err)
	}
	permit.Release()
	host.openOutboundAdmission()
	granted, err := host.admitOutbound("inventory")(context.Background(), "granted")
	if err != nil {
		t.Fatal(err)
	}
	if err := granted.AuthorizeFirstWrite(); err != nil {
		t.Fatal(err)
	}
	host.closeOutboundAdmission()
	if _, err := host.admitOutbound("inventory")(context.Background(), "later"); !errors.Is(err, httpreply.ErrAdmissionClosed) {
		t.Fatalf("admission after granted write = %v", err)
	}
	granted.Release()
}

func TestOutboundAdmissionHasNoStopDeadlock(t *testing.T) {
	host := runningOutboundHost(t, validSnapshot())
	done := make(chan struct{})
	go func() {
		defer close(done)
		for index := 0; index < 200; index++ {
			permit, err := host.admitOutbound("inventory")(context.Background(), fmt.Sprintf("session-%d", index))
			if err == nil {
				_ = permit.AuthorizeFirstWrite()
				permit.Release()
			}
		}
	}()
	for index := 0; index < 200; index++ {
		host.closeOutboundAdmission()
		host.openOutboundAdmission()
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("admission and Stop synchronization deadlocked")
	}
}

func TestOutboundProcessQuotaIsShared(t *testing.T) {
	limiter := NewOutboundLimiter()
	first := runningOutboundHost(t, validSnapshot())
	second := runningOutboundHost(t, validSnapshot())
	first.outbound.process = limiter
	second.outbound.process = limiter
	var held []httpreply.Permit
	fill := func(host *DefaultHost, name string) {
		t.Helper()
		for index := 0; index < outboundPerAttempt; index++ {
			permit, err := host.admitOutbound(fmt.Sprintf("%s-%d", name, index%outboundPerHandler))(context.Background(), fmt.Sprintf("%s-%d", name, index))
			if err != nil {
				t.Fatalf("%s admission %d = %v", name, index, err)
			}
			held = append(held, permit)
		}
	}
	fill(first, "one")
	fill(second, "two")
	if _, err := first.admitOutbound("extra")(context.Background(), "extra-session"); !errors.Is(err, httpreply.ErrBusy) {
		t.Fatalf("process cap = %v", err)
	}
	held[0].Release()
	permit, err := first.admitOutbound("one-0")(context.Background(), "released-session")
	if err != nil {
		t.Fatal(err)
	}
	permit.Release()
	for _, permit := range held[1:] {
		permit.Release()
	}
}

func TestHandlerPreflightPreservesFailureAndLegacyRoute(t *testing.T) {
	resolver, err := secretresolver.NewMemory(nil)
	if err != nil {
		t.Fatal(err)
	}
	legacyHost, err := NewHost(validSnapshot(), resolver, message.NewEchoHandler())
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := legacyHost.prepareMessageRouter(context.Background(), legacyHost.snapshot, resolver)(nil, message.NewEchoHandler())
	if err != nil || legacy == nil {
		t.Fatalf("legacy router = %v, %v", legacy, err)
	}

	snapshot := handlerSnapshot(t)
	host, err := NewHost(snapshot, resolver, message.NewEchoHandler())
	if err != nil {
		t.Fatal(err)
	}
	host.outbound.process = NewOutboundLimiter()
	routing, present := snapshot.Routing()
	if !present {
		t.Fatal("handler snapshot lost Routing")
	}
	if _, err := host.prepareMessageRouter(context.Background(), snapshot, resolver)(&routing, message.NewEchoHandler()); !errors.Is(err, errHandlerBindings) {
		t.Fatalf("missing preparer = %v", err)
	}
	host.prepareHandlers = func(context.Context, runtimeconfig.Snapshot, secretresolver.Resolver, func(string) httpreply.AdmitFunc) (map[string]message.Handler, error) {
		return nil, errPreflightDenied
	}
	if _, err := host.prepareMessageRouter(context.Background(), snapshot, resolver)(&routing, message.NewEchoHandler()); !errors.Is(err, errPreflightDenied) {
		t.Fatalf("preflight error = %v", err)
	}
	host.prepareHandlers = func(context.Context, runtimeconfig.Snapshot, secretresolver.Resolver, func(string) httpreply.AdmitFunc) (map[string]message.Handler, error) {
		return map[string]message.Handler{"inventory": recordingHandler{}}, nil
	}
	resolved, err := host.prepareMessageRouter(context.Background(), snapshot, resolver)(&routing, message.NewEchoHandler())
	if err != nil || resolved == nil {
		t.Fatalf("resolved router = %v, %v", resolved, err)
	}

	if err := host.Build(); err != nil {
		t.Fatal(err)
	}
	host.prepareHandlers = func(context.Context, runtimeconfig.Snapshot, secretresolver.Resolver, func(string) httpreply.AdmitFunc) (map[string]message.Handler, error) {
		return nil, errPreflightDenied
	}
	if err := host.Start(context.Background()); !errors.Is(err, errPreflightDenied) || host.Running() || host.CanAccept() {
		t.Fatalf("Start() = %v running=%t accepting=%t", err, host.Running(), host.CanAccept())
	}
}

func TestHandlerSnapshotDefinitionsAreDetached(t *testing.T) {
	snapshot := handlerSnapshot(t)
	first := snapshot.HandlerDefinitions()
	first[0].HTTPRequestReply.URL = "https://replaced.example/inventory"
	first[0].HTTPRequestReply.Query[0].Value = "changed"
	second := snapshot.HandlerDefinitions()
	if second[0].HTTPRequestReply.URL != "https://upstream.example.test:443/inventory" || second[0].HTTPRequestReply.Query[0].Value != "a" {
		t.Fatalf("snapshot changed with its reader: %#v", second[0].HTTPRequestReply)
	}
}

func runningOutboundHost(t *testing.T, snapshot runtimeconfig.Snapshot) *DefaultHost {
	t.Helper()
	resolver, err := secretresolver.NewMemory(nil)
	if err != nil {
		t.Fatal(err)
	}
	host, err := NewHost(snapshot, resolver, message.NewEchoHandler())
	if err != nil {
		t.Fatal(err)
	}
	host.openOutboundAdmission()
	host.outbound.process = NewOutboundLimiter()
	return host
}

func (host *DefaultHost) openOutboundAdmission() {
	host.mu.Lock()
	host.state = hostRunning
	host.admission.allow()
	host.mu.Unlock()
}

func (host *DefaultHost) closeOutboundAdmission() {
	host.mu.Lock()
	host.admission.close()
	host.state = hostStopping
	host.mu.Unlock()
}

func handlerSnapshot(t *testing.T) runtimeconfig.Snapshot {
	t.Helper()
	snapshot, diagnostics := buildSnapshotForTest(func(version *configurationversion.ConfigurationVersion) {
		version.Handlers = []configurationversion.HandlerDefinition{{
			ID: "inventory", Type: configurationversion.HandlerTypeHTTPRequestReply,
			HTTPRequestReply: &configurationversion.HTTPRequestReplySettings{
				URL: "https://upstream.example.test/inventory", Method: "GET",
				Query: []configurationversion.FixedQueryParameter{{Name: "warehouse", Value: "a"}},
			},
		}}
		version.Routing = &configurationversion.RoutingSettings{DefaultHandlerRef: "inventory"}
	})
	if len(diagnostics) != 0 {
		t.Fatalf("handler snapshot diagnostics = %#v", diagnostics)
	}
	return snapshot
}

type recordingHandler struct{}

func (recordingHandler) Handle(context.Context, message.Context) error { return nil }
