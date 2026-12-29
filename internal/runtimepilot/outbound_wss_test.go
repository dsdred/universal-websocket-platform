package runtimepilot

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/dsdred/universal-websocket-platform/internal/runtime"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfig"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
)

// TestOutboundWSSFixedGETStopsAndRejectsPolicyMismatch is a local synthetic
// Bootstrap proof: one authenticated WSS text frame causes one fixed GET.
// It is not a Control Service UI end-to-end test and not a Recovery proof.
func TestOutboundWSSFixedGETStopsAndRejectsPolicyMismatch(t *testing.T) {
	address := outboundWSSPrivateIPv4(t)
	requests := &atomic.Int32{}
	late := make(chan int32, 1)
	var seenMu sync.Mutex
	var seen struct {
		method, path, rawQuery, user, password string
		accepted                               bool
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(address.String(), "0"))
	if err != nil {
		t.Fatal(err)
	}
	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		listener.Close()
		t.Fatal("ephemeral private listener")
	}
	caPEM, leaf := outboundWSSCertificates(t, address)
	tlsListener := tls.NewListener(listener, &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{leaf}})
	server := &http.Server{ReadHeaderTimeout: 2 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := requests.Add(1)
		user, password, basicOK := r.BasicAuth()
		accepted := basicOK && r.Method == http.MethodGet && r.URL.Path == "/inventory" && r.URL.RawQuery == "warehouse=a" && user == "service" && password == "sample"
		seenMu.Lock()
		seen.method, seen.path, seen.rawQuery, seen.user, seen.password, seen.accepted = r.Method, r.URL.Path, r.URL.RawQuery, user, password, accepted
		seenMu.Unlock()
		if n != 1 {
			select {
			case late <- n:
			default:
			}
		}
		if !accepted {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})}
	serveDone := make(chan struct{})
	go func() {
		defer close(serveDone)
		_ = server.Serve(tlsListener)
	}()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
		<-serveDone
	})

	endpoint := "https://" + net.JoinHostPort(address.String(), strconv.Itoa(tcpAddr.Port)) + "/inventory"
	wssPort := outboundWSSFreePort(t)
	certPEM, keyPEM, client := outboundWSSInboundClient(t)
	t.Cleanup(client.CloseIdleConnections)
	header := make(http.Header)
	header.Set("X-API-Key", "wss-sample-key")
	deployment, root := outboundDeployment(t, outboundWSSPolicy(endpoint, address, false))
	if err := os.WriteFile(filepath.Join(root, "ca.pem"), caPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	host := outboundWSSBootstrap(t, outboundWSSSnapshot(t, wssPort, endpoint), deployment, certPEM, keyPEM)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		_ = host.Stop(ctx)
	})
	if !host.Running() || !host.Ready() {
		t.Fatal("WSS host did not become ready")
	}
	if requests.Load() != 0 {
		t.Fatal("HTTPS request before WSS message")
	}

	dialCtx, dialCancel := context.WithTimeout(context.Background(), 4*time.Second)
	conn, response, err := websocket.Dial(dialCtx, "wss://127.0.0.1:"+strconv.Itoa(wssPort)+"/ws", &websocket.DialOptions{HTTPClient: client, HTTPHeader: header})
	dialCancel()
	if response != nil && response.Body != nil {
		response.Body.Close()
	}
	if err != nil {
		t.Fatalf("WSS dial: %v", err)
	}
	if requests.Load() != 0 {
		conn.CloseNow()
		t.Fatal("HTTPS request before WSS message")
	}
	// GET accepts only an empty text frame. Reject a nonempty frame without
	// dispatch, then prove a valid empty trigger reaches the external service.
	invalidCtx, invalidCancel := context.WithTimeout(context.Background(), 4*time.Second)
	if err := conn.Write(invalidCtx, websocket.MessageText, []byte("{}")); err != nil {
		invalidCancel()
		conn.CloseNow()
		t.Fatal(err)
	}
	invalidKind, invalidPayload, invalidErr := conn.Read(invalidCtx)
	invalidCancel()
	if invalidErr != nil || invalidKind != websocket.MessageText ||
		string(invalidPayload) != `{"type":"http-reply.v1","handler":{"state":"failed","code":"invalid_message"},"operation":"not_sent"}` || requests.Load() != 0 {
		conn.CloseNow()
		t.Fatal("nonempty GET trigger did not fail before dispatch")
	}
	writeCtx, writeCancel := context.WithTimeout(context.Background(), 4*time.Second)
	err = conn.Write(writeCtx, websocket.MessageText, nil)
	writeCancel()
	if err != nil {
		conn.CloseNow()
		t.Fatal(err)
	}
	readCtx, readCancel := context.WithTimeout(context.Background(), 4*time.Second)
	kind, payload, err := conn.Read(readCtx)
	readCancel()
	if err != nil {
		conn.CloseNow()
		t.Fatal(err)
	}
	if kind != websocket.MessageText {
		conn.CloseNow()
		t.Fatalf("reply kind %v", kind)
	}
	var reply struct {
		Type    string `json:"type"`
		Handler struct {
			State string `json:"state"`
			Code  string `json:"code"`
		} `json:"handler"`
		HTTP *struct {
			Status     int     `json:"status"`
			BodyBase64 *string `json:"bodyBase64"`
		} `json:"http"`
		Operation string `json:"operation"`
	}
	if err := json.Unmarshal(payload, &reply); err != nil {
		conn.CloseNow()
		t.Fatal(err)
	}
	if reply.Type != "http-reply.v1" || reply.Handler.State != "completed" || reply.Handler.Code != "" || reply.Operation != "unknown" || reply.HTTP == nil || reply.HTTP.Status != http.StatusOK || reply.HTTP.BodyBase64 == nil {
		conn.CloseNow()
		t.Fatalf("typed reply = %s", payload)
	}
	body, err := base64.StdEncoding.DecodeString(*reply.HTTP.BodyBase64)
	if err != nil || string(body) != `{"ok":true}` {
		conn.CloseNow()
		t.Fatalf("reply body %q err=%v", body, err)
	}
	seenMu.Lock()
	accepted := seen.accepted
	method, path, rawQuery := seen.method, seen.path, seen.rawQuery
	seenMu.Unlock()
	if requests.Load() != 1 || !accepted || method != http.MethodGet || path != "/inventory" || rawQuery != "warehouse=a" {
		conn.CloseNow()
		t.Fatalf("GET count=%d accepted=%v method=%s path=%s query=%s", requests.Load(), accepted, method, path, rawQuery)
	}
	_ = conn.Close(websocket.StatusNormalClosure, "")
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 4*time.Second)
	err = host.Stop(stopCtx)
	stopCancel()
	if err != nil {
		t.Fatal(err)
	}
	if host.Running() {
		t.Fatal("host still running after Stop")
	}
	select {
	case n := <-late:
		t.Fatalf("HTTPS request after Stop: %d", n)
	case <-time.After(200 * time.Millisecond):
	}
	if requests.Load() != 1 {
		t.Fatalf("HTTPS count after Stop = %d", requests.Load())
	}

	negativePort := outboundWSSFreePort(t)
	negativeDeployment, negativeRoot := outboundDeployment(t, outboundWSSPolicy(endpoint, address, true))
	if err := os.WriteFile(filepath.Join(negativeRoot, "ca.pem"), caPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	negative := runtime.Bootstrap(&runtime.BootstrapRequest{
		Snapshot: outboundWSSSnapshot(t, negativePort, endpoint), StartupContext: context.Background(),
		Dependencies: &runtime.DependencyBindings{
			SecretResolver: outboundWSSResolver(t, certPEM, keyPEM), PrepareHandlers: PrepareOutbound(negativeDeployment, "outbound/policy"), OutboundLimiter: runtime.NewOutboundLimiter(),
		},
	})
	if _, succeeded := negative.Success(); succeeded {
		t.Fatal("policy mismatch reached Running")
	}
	startup, failed := negative.StartupFailure()
	if !failed || startup == nil || failureReason(startup) != "policy_rejected" {
		t.Fatal("policy mismatch did not fail Start with policy_rejected before listener")
	}
	if requests.Load() != 1 {
		t.Fatalf("policy mismatch issued HTTPS: %d", requests.Load())
	}
	refusedCtx, refusedCancel := context.WithTimeout(context.Background(), time.Second)
	refused, refusedResponse, refusedErr := websocket.Dial(refusedCtx, "wss://127.0.0.1:"+strconv.Itoa(negativePort)+"/ws", &websocket.DialOptions{HTTPClient: client, HTTPHeader: header})
	refusedCancel()
	if refusedResponse != nil && refusedResponse.Body != nil {
		refusedResponse.Body.Close()
	}
	if refused != nil {
		refused.CloseNow()
		t.Fatal("policy mismatch opened a WSS listener")
	}
	if refusedErr == nil {
		t.Fatal("policy mismatch opened a WSS listener")
	}
}

func outboundWSSBootstrap(t *testing.T, snapshot runtimeconfig.Snapshot, deployment *secretresolver.Deployment, certPEM, keyPEM []byte) runtime.Host {
	t.Helper()
	outcome := runtime.Bootstrap(&runtime.BootstrapRequest{
		Snapshot: snapshot, StartupContext: context.Background(),
		Dependencies: &runtime.DependencyBindings{
			SecretResolver: outboundWSSResolver(t, certPEM, keyPEM), PrepareHandlers: PrepareOutbound(deployment, "outbound/policy"), OutboundLimiter: runtime.NewOutboundLimiter(),
		},
	})
	host, ok := outcome.Success()
	if !ok {
		if failure, failed := outcome.BootstrapFailure(); failed {
			t.Fatalf("bootstrap stage %s", failure.Stage())
		}
		startup, _ := outcome.StartupFailure()
		t.Fatalf("startup %#v", startup)
	}
	return host
}

func outboundWSSResolver(t *testing.T, certPEM, keyPEM []byte) secretresolver.Resolver {
	t.Helper()
	resolver, err := secretresolver.NewMemory(map[string][]byte{"certificates/wss-tls": certPEM, "secrets/wss-tls-key": keyPEM, "secrets/api-key/wss": []byte("wss-sample-key")})
	if err != nil {
		t.Fatal(err)
	}
	return resolver
}

func outboundWSSSnapshot(t *testing.T, port int, endpoint string) runtimeconfig.Snapshot {
	t.Helper()
	timeout := uint32(3000)
	version := configurationversion.ConfigurationVersion{
		ID: 2, ConfigurationID: 1, Number: 1, State: configurationversion.Published,
		Listener: configurationversion.ListenerSettings{
			Host: "127.0.0.1", Port: uint16(port),
			TLS:      configurationversion.TLSSettings{Enabled: true, CertificateRef: "certificates/wss-tls", PrivateKeyRef: "secrets/wss-tls-key", MinVersion: "1.2"},
			Timeouts: configurationversion.TimeoutSettings{HandshakeSeconds: 5, ReadSeconds: 5, WriteSeconds: 5, IdleSeconds: 5},
		},
		Authentication: configurationversion.AuthenticationSettings{Enabled: true, Providers: []configurationversion.AuthenticationProvider{{
			Name: "wss-key", Type: configurationversion.AuthenticationProviderAPIKey, Enabled: true, Priority: 1,
			APIKey: &configurationversion.APIKeySettings{Header: "X-API-Key", SecretRef: "secrets/api-key/wss"},
		}}},
		Handlers: []configurationversion.HandlerDefinition{{
			ID: "inventory", Type: configurationversion.HandlerTypeHTTPRequestReply,
			HTTPRequestReply: &configurationversion.HTTPRequestReplySettings{
				URL: endpoint, Method: "GET", TimeoutMS: &timeout,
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

func outboundWSSPolicy(endpoint string, address netip.Addr, mismatch bool) string {
	url := endpoint
	if mismatch {
		url = strings.Replace(endpoint, "/inventory", "/denied", 1)
	}
	return fmt.Sprintf(`{"schema":"uwp.outbound-policy","version":1,"dns":"192.0.2.53:53","denied":[],"trustProfiles":[{"name":"corporate","certificateRef":"outbound/ca"}],"grants":[{"workspaceId":1,"configurationId":1,"url":%q,"query":[{"name":"warehouse","value":"a"}],"method":"GET","allowed":[%q],"trustProfile":"corporate","credentialRef":"outbound/basic"}]}`, url, address.String()+"/32")
}

func outboundWSSFreePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return port
}

func outboundWSSPrivateIPv4(t *testing.T) netip.Addr {
	t.Helper()
	interfaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, adapter := range interfaces {
		if adapter.Flags&net.FlagUp == 0 || adapter.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, err := adapter.Addrs()
		if err != nil {
			continue
		}
		for _, candidate := range addresses {
			prefix, err := netip.ParsePrefix(candidate.String())
			if err != nil {
				continue
			}
			address := prefix.Addr().Unmap()
			if address.Is4() && address.IsPrivate() && address.IsGlobalUnicast() {
				return address
			}
		}
	}
	t.Skip("synthetic WSS proof requires an active nonloopback private IPv4 interface")
	return netip.Addr{}
}

func outboundWSSCertificates(t *testing.T, address netip.Addr) ([]byte, tls.Certificate) {
	t.Helper()
	rootPublic, rootPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	root := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "synthetic outbound CA"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign}
	rootDER, err := x509.CreateCertificate(rand.Reader, root, root, rootPublic, rootPrivate)
	if err != nil {
		t.Fatal(err)
	}
	parsedRoot, err := x509.ParseCertificate(rootDER)
	if err != nil {
		t.Fatal(err)
	}
	leafPublic, leafPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), NotBefore: root.NotBefore, NotAfter: root.NotAfter, IPAddresses: []net.IP{net.IP(address.AsSlice())}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, parsedRoot, leafPublic, rootPrivate)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootDER}), tls.Certificate{Certificate: [][]byte{leafDER}, PrivateKey: leafPrivate}
}

func outboundWSSInboundClient(t *testing.T) ([]byte, []byte, *http.Client) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	certificate := &x509.Certificate{SerialNumber: big.NewInt(107), Subject: pkix.Name{CommonName: "synthetic loopback WSS"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, certificate, certificate, public, private)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(certPEM) {
		t.Fatal("inbound trust fixture")
	}
	transport := &http.Transport{Proxy: nil, TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}
	return certPEM, keyPEM, &http.Client{Transport: transport, Timeout: 5 * time.Second}
}
