package runtime

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/dsdred/universal-websocket-platform/internal/listener"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfig"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
)

func TestRuntimeSnapshotFieldSupportMatrixIsExhaustive(t *testing.T) {
	decisions := map[string]string{
		"provenance.WorkspaceID":                                 "ARCH-005 provenance: declarative owner",
		"provenance.ConfigurationID":                             "Runtime identity: validated before composition",
		"provenance.ConfigurationVersionID":                      "Runtime identity: validated before composition",
		"provenance.ConfigurationVersionNumber":                  "ARCH-005 provenance: exact declarative version",
		"provenance.SchemaIdentity":                              "Builder-supported Configuration schema",
		"provenance.SchemaVersion":                               "Builder-supported Configuration schema version",
		"provenance.RuntimeInstanceID":                           "ARCH-004 operational identity",
		"provenance.LaunchAttemptID":                             "ARCH-004 execution identity",
		"listener.Host":                                          "Listener: executed by net.Listen",
		"listener.Port":                                          "Listener: executed by net.Listen",
		"listener.TLS.Enabled":                                   "Runtime composition: startup TLS preparation and Listener transport",
		"listener.TLS.CertificateRef":                            "TLS: resolved once per enabled startup",
		"listener.TLS.PrivateKeyRef":                             "TLS: resolved once per enabled startup",
		"listener.TLS.MinVersion":                                "TLS: enforced for enabled Listener",
		"listener.Timeouts.HandshakeSeconds":                     "Handshake: executed as pre-Upgrade deadline",
		"listener.Timeouts.ReadSeconds":                          "Session Run: fresh budget for each complete application message",
		"listener.Timeouts.WriteSeconds":                         "Session Send: one budget for serialization and network write",
		"listener.Timeouts.IdleSeconds":                          "Session Run: successful application I/O inactivity policy",
		"authentication.Enabled":                                 "Authentication Bootstrap: service or anonymous identity",
		"authentication.Providers[].Name":                        "Authentication Factory: provider identity",
		"authentication.Providers[].Type":                        "Authentication Registry: executed or explicitly rejected",
		"authentication.Providers[].Enabled":                     "Authentication Bootstrap: active provider selection",
		"authentication.Providers[].Priority":                    "Authentication Bootstrap: evaluation order",
		"authentication.Providers[].APIKey.Header":               "API Key Provider: request header",
		"authentication.Providers[].APIKey.SecretRef":            "API Key Provider: request-time secret resolution",
		"authentication.Providers[].JWT.SigningKeys[].Name":      "JWT Provider: signing key identity",
		"authentication.Providers[].JWT.SigningKeys[].SecretRef": "JWT Provider: request-time secret resolution",
		"authentication.Providers[].JWT.AllowedAlgorithms[]":     "JWT Provider: algorithm policy",
		"authentication.Providers[].JWT.AllowedIssuers[]":        "JWT Provider: issuer policy",
		"authentication.Providers[].JWT.AllowedAudiences[]":      "JWT Provider: audience policy",
		"authentication.Providers[].JWT.RequiredClaims[].Name":   "JWT Provider: required claim name",
		"authentication.Providers[].JWT.RequiredClaims[].Value":  "JWT Provider: required claim value",
		"authentication.Providers[].JWT.ClockSkewSeconds":        "JWT Provider: clock skew policy",
		"authentication.Providers[].Basic.Realm":                 "Authentication Registry: Basic rejected in this build",
		"authentication.Providers[].Basic.SecretRef":             "Authentication Registry: Basic rejected in this build",
		"messageHandlers.definitions[]":                          "ADR-0008: validate and preflight all bindings before listener startup",
		"routing.routes[].id":                                    "DP-005 Router compiler: immutable Route identity",
		"routing.routes[].enabled":                               "DP-005 Router compiler: disabled Route exclusion",
		"routing.routes[].priority":                              "DP-005 Router compiler: ascending selection order",
		"routing.routes[].matchers[].matcherType":                "DP-005 Router compiler: supported Matcher selection",
		"routing.routes[].matchers[].value":                      "DP-005 Router compiler: exact Matcher value",
		"routing.routes[].handlerRef":                            "Runtime composition: active Handler resolution",
		"routing.defaultHandlerRef":                              "Runtime composition: optional Default Handler resolution",
		"routing.defaultHandlerRefPresent":                       "DP-008: Default Handler presence is observable",
	}

	fields := snapshotLeafFields(reflect.TypeOf(runtimeconfig.Snapshot{}), "", nil)
	slices.Sort(fields)
	if !reflect.DeepEqual(fields, mapKeys(decisions)) {
		t.Fatalf("Snapshot fields = %v, support decisions = %v", fields, mapKeys(decisions))
	}
}

func TestValidateExecutableSnapshotRejectsZeroSnapshot(t *testing.T) {
	if err := validateExecutableSnapshot(runtimeconfig.Snapshot{}); !errors.Is(err, ErrInvalidRuntimeConfiguration) {
		t.Fatalf("validateExecutableSnapshot(zero) error = %v", err)
	}
}

func TestValidateExecutableSnapshotAcceptsBuilderSnapshot(t *testing.T) {
	if err := validateExecutableSnapshot(validSnapshot()); err != nil {
		t.Fatalf("validateExecutableSnapshot() error = %v", err)
	}
}

func TestWriteSecondsSnapshotBounds(t *testing.T) {
	for _, seconds := range []uint32{0, 1, 300, 301, ^uint32(0)} {
		t.Run(fmt.Sprint(seconds), func(t *testing.T) {
			snapshot, diagnostics := buildSnapshotForTest(func(version *configurationversion.ConfigurationVersion) {
				version.Listener.Timeouts.WriteSeconds = seconds
			})
			if seconds >= 1 && seconds <= 300 {
				if len(diagnostics) != 0 || validateExecutableSnapshot(snapshot) != nil {
					t.Fatalf("valid bound rejected: %v", diagnostics)
				}
			} else if len(diagnostics) == 0 {
				t.Fatal("invalid timeout produced executable Snapshot")
			}
		})
	}
}

func TestReadSecondsSnapshotBounds(t *testing.T) {
	for _, seconds := range []uint32{0, 1, 86400, 86401, ^uint32(0)} {
		t.Run(fmt.Sprint(seconds), func(t *testing.T) {
			snapshot, diagnostics := buildSnapshotForTest(func(version *configurationversion.ConfigurationVersion) {
				version.Listener.Timeouts.ReadSeconds = seconds
			})
			if seconds <= 86400 {
				if len(diagnostics) != 0 || validateExecutableSnapshot(snapshot) != nil {
					t.Fatalf("valid bound rejected: %v", diagnostics)
				}
			} else if len(diagnostics) == 0 {
				t.Fatal("Builder accepted invalid read timeout")
			}
		})
	}
}

// Exercise the actual Runtime scalar guard separately from Builder rejection.
// Immutable Snapshot has no public means of constructing an invalid bound.
func TestValidateReadSecondsDefensiveGuard(t *testing.T) {
	for _, seconds := range []uint32{0, 1, 86400, 86401, ^uint32(0)} {
		err := validateReadSeconds(seconds)
		if seconds <= 86400 {
			if err != nil {
				t.Fatalf("valid duration %d: %v", seconds, err)
			}
		} else if !errors.Is(err, ErrInvalidRuntimeConfiguration) || !strings.Contains(err.Error(), "read timeout") {
			t.Fatalf("invalid duration %d: %v", seconds, err)
		}
	}
}

func TestIdleSecondsSnapshotBoundsAndDefensiveGuard(t *testing.T) {
	for _, seconds := range []uint32{0, 1, 86400, 86401, ^uint32(0)} {
		t.Run(fmt.Sprint(seconds), func(t *testing.T) {
			snapshot, diagnostics := buildSnapshotForTest(func(version *configurationversion.ConfigurationVersion) {
				version.Listener.Timeouts.IdleSeconds = seconds
			})
			err := validateIdleSeconds(seconds)
			if seconds <= 86400 {
				if err != nil || len(diagnostics) != 0 || validateExecutableSnapshot(snapshot) != nil {
					t.Fatalf("valid idle bound: guard %v, diagnostics %v", err, diagnostics)
				}
			} else {
				if len(diagnostics) == 0 {
					t.Fatal("Builder accepted invalid idle timeout")
				}
				if !errors.Is(err, ErrInvalidRuntimeConfiguration) || !strings.Contains(err.Error(), "idle timeout") {
					t.Fatalf("invalid idle guard: %v", err)
				}
			}
		})
	}
}

func TestValidateExecutableSnapshotAcceptsTLSMetadataWithoutResolvingReferences(t *testing.T) {
	snapshot, diagnostics := buildSnapshotForTest(func(version *configurationversion.ConfigurationVersion) {
		version.Listener.TLS = configurationversion.TLSSettings{
			Enabled:        true,
			CertificateRef: "safe-cert-ref",
			PrivateKeyRef:  "credential-that-must-not-leak",
			MinVersion:     "1.2",
		}
	})
	if len(diagnostics) != 0 {
		t.Fatalf("Builder diagnostics = %#v", diagnostics)
	}
	err := validateExecutableSnapshot(snapshot)
	if err != nil {
		t.Fatalf("validateExecutableSnapshot() error = %v", err)
	}
}

func TestHandshakeTimeoutHandlerUsesConfiguredDuration(t *testing.T) {
	for _, seconds := range []uint32{1, 2} {
		t.Run((time.Duration(seconds) * time.Second).String(), func(t *testing.T) {
			snapshot, diagnostics := buildSnapshotForTest(func(version *configurationversion.ConfigurationVersion) {
				version.Listener.Timeouts.HandshakeSeconds = seconds
			})
			if len(diagnostics) != 0 {
				t.Fatalf("Builder diagnostics = %#v", diagnostics)
			}
			configured := time.Duration(snapshot.Listener().Timeouts.HandshakeSeconds) * time.Second
			var remaining time.Duration
			next := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				deadline, ok := request.Context().Deadline()
				if !ok {
					t.Fatal("Handshake request context has no deadline")
				}
				remaining = time.Until(deadline)
				response.WriteHeader(http.StatusNoContent)
			})
			handler := handshakeTimeoutHandler{next: next, timeout: configured}
			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/ws", nil))
			if remaining <= configured-250*time.Millisecond || remaining > configured {
				t.Fatalf("deadline remaining = %v, want configured duration near %v", remaining, configured)
			}
		})
	}
}

func TestTLSMaterialFailureBeforeSocketAndPreservesSnapshot(t *testing.T) {
	snapshot, diagnostics := buildSnapshotForTest(func(version *configurationversion.ConfigurationVersion) {
		version.Listener.Port = availablePort(t)
		version.Listener.TLS = configurationversion.TLSSettings{
			Enabled:        true,
			CertificateRef: "certificates/runtime",
			PrivateKeyRef:  "credential-that-must-not-leak",
			MinVersion:     "1.3",
		}
	})
	if len(diagnostics) != 0 {
		t.Fatalf("Builder diagnostics = %#v", diagnostics)
	}
	wantSnapshot := snapshot
	outcome := Bootstrap(&BootstrapRequest{
		Snapshot:       snapshot,
		StartupContext: context.Background(),
		Dependencies:   &DependencyBindings{SecretResolver: emptyResolver(t)},
	})
	failure, ok := outcome.StartupFailure()
	if !ok || !errors.Is(failure, listener.ErrInvalidListenerConfiguration) ||
		!errors.Is(failure, ErrInvalidRuntimeConfiguration) || !errors.Is(failure, secretresolver.ErrSecretNotFound) {
		t.Fatalf("Bootstrap() StartupFailure = (%v, %t), want classified missing TLS material", failure, ok)
	}
	if strings.Contains(failure.Error(), "credential-that-must-not-leak") {
		t.Fatal("StartupFailure error exposed a Secret Reference")
	}
	if host, ok := outcome.Success(); ok || host != nil {
		t.Fatal("failed Bootstrap published a partial Host")
	}
	if !reflect.DeepEqual(snapshot, wantSnapshot) {
		t.Fatal("validation mutated Snapshot")
	}
	assertPortAvailable(t, snapshot.Listener().Port)
}

func TestDefaultPublishedConfigurationStarts(t *testing.T) {
	repository := configurationversion.NewMemoryConfigurationVersionRepository()
	service := configurationversion.NewService(repository, configurationExists{}, time.Now)
	version, err := service.Create(context.Background(), 1, 1)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	version, err = service.UpdateListener(context.Background(), 1, 1, version.ID, configurationversion.ListenerSettings{
		Host: "127.0.0.1",
		Port: availablePort(t),
	})
	if err != nil {
		t.Fatalf("UpdateListener() error = %v", err)
	}
	version, err = service.Publish(context.Background(), 1, 1, version.ID)
	if err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	request := runtimeconfigload.NewLoadRequest(1, 1, version.ID, "runtime-default", "attempt-default")
	input := runtimeconfigload.NewDetachedLoadResult(
		request, version, version.Number, true, "uwp.configuration", 1,
	)
	snapshot, diagnostics := runtimeconfig.NewBuilder().Build(input)
	if len(diagnostics) != 0 {
		t.Fatalf("runtimeconfig.Build() diagnostics = %#v", diagnostics)
	}
	outcome := Bootstrap(&BootstrapRequest{
		Snapshot:       snapshot,
		StartupContext: context.Background(),
		Dependencies:   &DependencyBindings{SecretResolver: emptyResolver(t)},
	})
	host, ok := outcome.Success()
	if !ok {
		t.Fatalf("Bootstrap() = %#v, want Success", outcome)
	}
	if !host.Running() || !host.Ready() || !host.CanAccept() || host.RuntimeContext() == nil {
		t.Fatal("default Published Configuration did not become Ready")
	}
	if err := host.Stop(context.Background()); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}
}

type configurationExists struct{}

func (configurationExists) Exists(context.Context, uint64, uint64) (bool, error) { return true, nil }

func snapshotLeafFields(typ reflect.Type, prefix string, seen map[reflect.Type]bool) []string {
	if seen == nil {
		seen = make(map[reflect.Type]bool)
	}
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice {
		if typ.Kind() == reflect.Slice {
			prefix += "[]"
		}
		typ = typ.Elem()
	}
	if typ.PkgPath() != reflect.TypeOf(runtimeconfig.Snapshot{}).PkgPath() || typ.Kind() != reflect.Struct {
		return []string{strings.TrimPrefix(prefix, ".")}
	}
	if seen[typ] {
		return nil
	}
	seen[typ] = true
	defer delete(seen, typ)
	var result []string
	for index := 0; index < typ.NumField(); index++ {
		field := typ.Field(index)
		result = append(result, snapshotLeafFields(field.Type, prefix+"."+field.Name, seen)...)
	}
	return result
}

func mapKeys(values map[string]string) []string {
	result := make([]string, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	slices.Sort(result)
	return result
}
