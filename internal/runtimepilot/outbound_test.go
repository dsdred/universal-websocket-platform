package runtimepilot

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/dsdred/universal-websocket-platform/internal/httpreply"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfig"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
)

func TestDecodeBasicBundle(t *testing.T) {
	for _, tc := range []struct {
		raw      string
		password string
	}{
		{`{"username":"service","password":""}`, ""},
		{`{"username":"service","password":"sample"}`, "sample"},
	} {
		got, err := decodeBasicBundle([]byte(tc.raw))
		if err != nil || got.Username != "service" || got.Password != tc.password {
			t.Fatalf("valid Basic bundle: unexpected credentials or error %v", err)
		}
	}

	for i, raw := range []string{
		`{"password":""}`,
		`{"username":"service"}`,
		`{"username":null,"password":""}`,
		`{"username":"service","password":null}`,
		`{"username":1,"password":""}`,
		`{"username":"service","password":false}`,
		`{"username":"service","password":[]}`,
		`{"username":"service","password":{}}`,
		`{"username":"service","password":"","extra":""}`,
		`{"username":"service","username":"other","password":""}`,
		`{"username":"service","password":"sample","password":""}`,
		`{"Username":"service","password":""}`,
		`{"username":"service","Password":""}`,
		`{"username":"service","password":"","PASSWORD":"sample"}`,
		`{"username":"service","password":""} {}`,
		`{"username":"service","password":"` + string([]byte{0xff}) + `"}`,
		`{"username":"service","password":""}` + strings.Repeat(" ", maximumCredentialBundleBytes),
	} {
		if _, err := decodeBasicBundle([]byte(raw)); !errors.Is(err, errOutboundPolicy) {
			t.Errorf("invalid Basic bundle %d: error = %v", i, err)
		}
	}
}

func TestPrepareOutboundBasicCredentials(t *testing.T) {
	limit := strings.Repeat("é", 512)
	for _, tc := range []struct {
		name     string
		username string
		password string
		valid    bool
	}{
		{"empty password", "service", "", true},
		{"byte limits", limit, limit, true},
		{"empty username", "", "sample", false},
		{"username colon", "user:name", "", false},
		{"username control", "user\nname", "", false},
		{"password control", "service", "sample\t", false},
		{"username too long", limit + "a", "", false},
		{"password too long", "service", limit + "a", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deployment, root := outboundDeployment(t, policyDocument(false))
			bundle := fmt.Sprintf(`{"username":%q,"password":%q}`, tc.username, tc.password)
			if err := os.WriteFile(filepath.Join(root, "basic.json"), []byte(bundle), 0o600); err != nil {
				t.Fatal(err)
			}
			prepare := PrepareOutbound(deployment, "outbound/policy")
			handlers, err := prepare(context.Background(), outboundSnapshot(t), nil, func(string) httpreply.AdmitFunc {
				return func(context.Context, string) (httpreply.Permit, error) {
					t.Fatal("preparation dispatched an exchange")
					return httpreply.Permit{}, errors.New("dispatched")
				}
			})
			if tc.valid {
				if err != nil || len(handlers) != 1 || handlers["inventory"] == nil {
					t.Fatalf("handlers=%d err=%v", len(handlers), err)
				}
			} else if !errors.Is(err, errOutboundPolicy) {
				t.Fatalf("invalid Basic credentials: error = %v", err)
			}
		})
	}
}

func TestOutboundPolicyPinsAndDoesNotDispatch(t *testing.T) {
	deployment, root := outboundDeployment(t, policyDocument(false))
	snapshot := outboundSnapshot(t)
	prepare := PrepareOutbound(deployment, "outbound/policy")
	ctx := context.Background()
	admissions := 0
	handlers, err := prepare(ctx, snapshot, nil, func(string) httpreply.AdmitFunc {
		return func(context.Context, string) (httpreply.Permit, error) {
			admissions++
			return httpreply.Permit{}, errors.New("dispatched")
		}
	})
	if err != nil || len(handlers) != 1 || admissions != 0 {
		t.Fatalf("handlers=%d admissions=%d err=%v", len(handlers), admissions, err)
	}

	if err := os.WriteFile(filepath.Join(root, "policy.json"), []byte(policyDocument(true)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := prepare(ctx, snapshot, nil, func(string) httpreply.AdmitFunc {
		t.Fatal("a rejected reload admitted a handler")
		return nil
	}); !errors.Is(err, errOutboundPolicy) || handlers["inventory"] == nil {
		t.Fatalf("reload = %v", err)
	}
	if admissions != 0 {
		t.Fatal("policy reload dispatched an exchange")
	}
}

func TestOutboundPolicyRejectsReuseAndReportsSafeReason(t *testing.T) {
	deployment, root := outboundDeployment(t, policyDocument(false))
	reused := strings.Replace(policyDocument(false), `"credentialRef":"outbound/basic"`, `"credentialRef":"secrets/jwt/key"`, 1)
	if err := os.WriteFile(filepath.Join(root, "policy.json"), []byte(reused), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := PrepareOutbound(deployment, "outbound/policy")(context.Background(), outboundSnapshot(t), nil, func(string) httpreply.AdmitFunc {
		return func(context.Context, string) (httpreply.Permit, error) {
			return httpreply.Permit{}, nil
		}
	})
	if !errors.Is(err, errOutboundPolicy) {
		t.Fatalf("reused inbound reference = %v", err)
	}
	if reason := failureReason(fmt.Errorf("build Runtime Message Router: %w", errOutboundPolicy)); reason != "policy_rejected" {
		t.Fatalf("failure reason = %s", reason)
	}
	if _, err := parseOutboundPolicy([]byte(`{"schema":"uwp.outbound-policy","schema":"uwp.outbound-policy"}`)); !errors.Is(err, errOutboundPolicy) {
		t.Fatalf("duplicate policy key = %v", err)
	}
}

func outboundDeployment(t *testing.T, policy string) (*secretresolver.Deployment, string) {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, "private")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(name string, value []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), value, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("policy.json", []byte(policy))
	write("ca.pem", testCertificate(t))
	write("basic.json", []byte(`{"username":"service","password":"sample"}`))
	write("jwt", []byte("inbound-key"))
	manifest := filepath.Join(base, "map.json")
	if err := os.WriteFile(manifest, []byte(`{"outbound/policy":"policy.json","outbound/ca":"ca.pem","outbound/basic":"basic.json","secrets/jwt/key":"jwt"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	deployment, err := secretresolver.NewDeployment(root, manifest)
	if err != nil {
		t.Fatal(err)
	}
	return deployment, root
}

func policyDocument(deny bool) string {
	url := "https://upstream.example.test/inventory"
	if deny {
		url = "https://other.example.test/inventory"
	}
	credential := "outbound/basic"
	return `{
		"schema":"uwp.outbound-policy","version":1,"dns":"192.0.2.53:53","denied":[],
		"trustProfiles":[{"name":"corporate","certificateRef":"outbound/ca"}],
		"grants":[{"workspaceId":1,"configurationId":1,"url":"` + url + `","query":[{"name":"warehouse","value":"a"}],
			"method":"GET","allowed":["203.0.113.10/32"],"trustProfile":"corporate","credentialRef":"` + credential + `"}]
	}`
}

func outboundSnapshot(t *testing.T) runtimeconfig.Snapshot {
	t.Helper()
	version := configurationversion.ConfigurationVersion{
		ID: 2, ConfigurationID: 1, Number: 1, State: configurationversion.Published,
		Listener: configurationversion.ListenerSettings{
			Host: "127.0.0.1", Port: 8080,
			TLS:      configurationversion.TLSSettings{MinVersion: "1.2"},
			Timeouts: configurationversion.TimeoutSettings{HandshakeSeconds: 10, ReadSeconds: 30, WriteSeconds: 10, IdleSeconds: 60},
		},
		Authentication: configurationversion.AuthenticationSettings{Providers: []configurationversion.AuthenticationProvider{{
			Name: "jwt", Type: configurationversion.AuthenticationProviderJWT, Enabled: true, Priority: 1,
			JWT: &configurationversion.JWTSettings{
				SigningKeys:       []configurationversion.JWTSigningKey{{Name: "primary", SecretRef: "secrets/jwt/key"}},
				AllowedAlgorithms: []configurationversion.JWTAlgorithm{configurationversion.RS256},
				AllowedIssuers:    []string{"issuer"}, AllowedAudiences: []string{"audience"},
			},
		}}},
		Handlers: []configurationversion.HandlerDefinition{{
			ID: "inventory", Type: configurationversion.HandlerTypeHTTPRequestReply,
			HTTPRequestReply: &configurationversion.HTTPRequestReplySettings{
				URL: "https://upstream.example.test/inventory", Method: "GET",
				Query: []configurationversion.FixedQueryParameter{{Name: "warehouse", Value: "a"}},
				Auth:  &configurationversion.HTTPHandlerAuth{Mode: "basic", SecretRef: "outbound/basic"},
			},
		}},
		Routing: &configurationversion.RoutingSettings{DefaultHandlerRef: "inventory"},
	}
	request := runtimeconfigload.NewLoadRequest(1, version.ConfigurationID, version.ID, "runtime", "attempt")
	snapshot, diagnostics := runtimeconfig.NewBuilder().Build(runtimeconfigload.NewDetachedLoadResult(request, version, version.Number, true, "uwp.configuration", 1))
	if len(diagnostics) != 0 {
		t.Fatalf("snapshot diagnostics = %#v", diagnostics)
	}
	return snapshot
}

func testCertificate(t *testing.T) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}
