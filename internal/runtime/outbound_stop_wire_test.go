package runtime

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"os"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/dsdred/universal-websocket-platform/internal/httpoutbound"
	"github.com/dsdred/universal-websocket-platform/internal/httpreply"
)

const outboundStopWireTimeout = 15 * time.Second
const outboundStopWirePath = "/stop-wire"

func TestHostStopAtOutboundTLSFirstWrite(t *testing.T) {
	address := outboundStopWirePrivateIPv4(t)
	t.Run("stop_wins", func(t *testing.T) {
		testOutboundStopWire(t, address, false)
	})
	t.Run("authorized_write_wins", func(t *testing.T) {
		testOutboundStopWire(t, address, true)
	})
}

func testOutboundStopWire(t *testing.T, address netip.Addr, authorizeBeforeStop bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), outboundStopWireTimeout)
	t.Cleanup(cancel)
	host, limiter, stop := startOutboundStopWireHost(t, ctx)
	runtimeContext := host.RuntimeContext()
	deadline, _ := ctx.Deadline()
	exchangeContext, cancelExchange := context.WithDeadline(runtimeContext, deadline)
	t.Cleanup(cancelExchange)

	listener, err := net.ListenTCP("tcp4", net.TCPAddrFromAddrPort(netip.AddrPortFrom(address, 0)))
	if err != nil {
		t.Fatalf("listen on local private IPv4 %s: %v", address, err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	peer := listener.Addr().(*net.TCPAddr).AddrPort()
	roots, certificate := outboundStopWireCertificates(t, address)
	target := "https://" + peer.String() + outboundStopWirePath
	scope := httpoutbound.Scope{WorkspaceID: 1, ConfigurationID: 1}
	policy, err := httpoutbound.NewPolicy([]httpoutbound.Grant{{
		Scope: scope, URL: target, Method: http.MethodGet,
		Allowed: []netip.Prefix{netip.PrefixFrom(address, 32)}, TrustProfile: "stop-wire-ca",
	}}, nil, nil)
	if err != nil {
		t.Fatalf("NewPolicy: %v", err)
	}
	binding, err := policy.Match(scope, configurationversion.HTTPRequestReplySettings{URL: target, Method: http.MethodGet})
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	operation, err := binding.Pin(roots, nil)
	if err != nil {
		t.Fatalf("Pin: %v", err)
	}

	fixture := &outboundStopWireFixture{
		handshake: make(chan struct{}), firstByte: make(chan struct{}),
		request: make(chan outboundStopWireRequest, 1), drainPeer: make(chan struct{}),
		peerDone: make(chan struct{}), done: make(chan struct{}),
	}
	permit, err := host.admitOutbound("stop-wire")(exchangeContext, "stop-wire-session")
	if err != nil {
		t.Fatalf("admit outbound: %v", err)
	}
	entered := make(chan struct{})
	allowAuthorization := make(chan struct{})
	authorization := make(chan error, 1)
	exchangeDone := make(chan struct{})
	var result httpoutbound.Result
	var callbackCalls int
	go fixture.serve(ctx, listener, certificate)
	go func() {
		defer close(exchangeDone)
		defer permit.Release()
		result = operation.Exchange(exchangeContext, httpoutbound.Request{}, func() bool {
			callbackCalls++
			firstCall := callbackCalls == 1
			if firstCall {
				close(entered)
			}
			// The fixture deadline bounds this gate independently of Host.Stop.
			select {
			case <-allowAuthorization:
			case <-ctx.Done():
				return false
			}
			err := permit.AuthorizeFirstWrite()
			if firstCall {
				authorization <- err
			}
			return err == nil
		})
	}()
	t.Cleanup(func() {
		cancelExchange()
		cancel()
		_ = listener.Close()
		cleanup, finish := context.WithTimeout(context.Background(), outboundStopWireTimeout)
		defer finish()
		select {
		case <-exchangeDone:
		case <-cleanup.Done():
			t.Error("outbound exchange did not terminate during cleanup")
		}
		select {
		case <-fixture.done:
		case <-cleanup.Done():
			t.Error("TLS fixture did not terminate during cleanup")
		}
	})

	waitOutboundStopWire(t, ctx, entered, "first-write callback entry")
	waitOutboundStopWire(t, ctx, fixture.handshake, "server TLS handshake")
	if got := len(limiter.slots); got != 1 {
		t.Fatalf("process slots held at the write gate = %d, want 1", got)
	}
	wantRequests := 0
	if authorizeBeforeStop {
		close(allowAuthorization)
		if err := waitOutboundStopWire(t, ctx, authorization, "permit authorization"); err != nil {
			t.Fatalf("authorize while Host is running: %v", err)
		}
		waitOutboundStopWire(t, ctx, fixture.firstByte, "first decrypted HTTP byte")
		request := waitOutboundStopWire(t, ctx, fixture.request, "complete GET request")
		want := outboundStopWireRequest{method: http.MethodGet, host: peer.String(), uri: outboundStopWirePath, protocol: "HTTP/1.1"}
		if request != want {
			t.Fatalf("request on the wire = %+v, want %+v", request, want)
		}
		wantRequests = 1
		select {
		case <-exchangeDone:
			t.Fatalf("exchange returned while Host was running and response was held: %+v", result)
		default:
		}
	}

	if err := stop(ctx); err != nil {
		t.Fatalf("Host.Stop: %v", err)
	}
	if err := runtimeContext.Err(); !errors.Is(err, context.Canceled) {
		t.Fatalf("Host runtime context after Stop = %v, want cancellation", err)
	}
	if !authorizeBeforeStop {
		close(allowAuthorization)
		err := waitOutboundStopWire(t, ctx, authorization, "permit authorization after Stop")
		if !errors.Is(err, httpreply.ErrAdmissionClosed) && !errors.Is(err, context.Canceled) {
			t.Fatalf("authorize after Host.Stop = %v, want admission denial or cancellation", err)
		}
	}
	waitOutboundStopWire(t, ctx, exchangeDone, "exchange completion and permit release")
	if callbackCalls != 1 || result.Status != 0 || result.Code == "" ||
		result.RequestMayHaveBeenSent != authorizeBeforeStop || result.PermitDenied == authorizeBeforeStop {
		t.Fatalf("exchange result = %+v, callback calls = %d, authorized before Stop = %t", result, callbackCalls, authorizeBeforeStop)
	}

	// The server withholds its response through exchange completion. Drain the
	// first peer to shutdown before checking for further accepted connections.
	close(fixture.drainPeer)
	waitOutboundStopWire(t, ctx, fixture.peerDone, "first peer shutdown")
	if err := listener.SetDeadline(time.Now().Add(250 * time.Millisecond)); err != nil {
		t.Fatalf("bound the listener accept drain: %v", err)
	}
	waitOutboundStopWire(t, ctx, fixture.done, "listener accept drain")
	if !errors.Is(fixture.acceptErr, os.ErrDeadlineExceeded) {
		t.Fatalf("listener accept drain ended with %v, want deadline expiry", fixture.acceptErr)
	}
	if fixture.peerErr != nil {
		t.Fatalf("TLS peer observation: %v", fixture.peerErr)
	}
	if fixture.connections != 1 || fixture.requests != wantRequests || fixture.trailingBytes != 0 ||
		(fixture.applicationBytes > 0) != authorizeBeforeStop {
		t.Fatalf("wire counts = %d connections, %d requests, %d decrypted bytes, %d trailing bytes, authorized before Stop = %t",
			fixture.connections, fixture.requests, fixture.applicationBytes, fixture.trailingBytes, authorizeBeforeStop)
	}
	host.mu.RLock()
	sessions, handlers := len(host.outbound.sessions), len(host.outbound.handlers)
	host.mu.RUnlock()
	if slots := len(limiter.slots); slots != 0 || sessions != 0 || handlers != 0 {
		t.Fatalf("permit still held after exchange: process slots=%d sessions=%d handlers=%d", slots, sessions, handlers)
	}
}

func startOutboundStopWireHost(t *testing.T, ctx context.Context) (*DefaultHost, *OutboundLimiter, func(context.Context) error) {
	t.Helper()
	snapshot, diagnostics := buildSnapshotForTest(func(version *configurationversion.ConfigurationVersion) {
		version.Listener.Port = availablePort(t)
	})
	if len(diagnostics) != 0 {
		t.Fatalf("Builder diagnostics = %#v", diagnostics)
	}
	host, err := NewHost(snapshot, emptyResolver(t), nil)
	if err != nil {
		t.Fatalf("NewHost: %v", err)
	}
	if err := host.Build(); err != nil {
		t.Fatalf("Host.Build: %v", err)
	}
	limiter := NewOutboundLimiter()
	host.outbound.process = limiter
	if err := host.Start(ctx); err != nil {
		t.Fatalf("Host.Start: %v", err)
	}

	stopped := make(chan struct{})
	var stopStarted bool
	var stopErr error
	stop := func(waitContext context.Context) error {
		if !stopStarted {
			stopStarted = true
			go func() {
				defer close(stopped)
				stopContext, cancel := context.WithTimeout(context.Background(), outboundStopWireTimeout)
				defer cancel()
				stopErr = host.Stop(stopContext)
			}()
		}
		select {
		case <-stopped:
			return stopErr
		case <-waitContext.Done():
			return waitContext.Err()
		}
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), outboundStopWireTimeout)
		defer cancel()
		if err := stop(cleanup); err != nil {
			t.Errorf("Host.Stop during cleanup: %v", err)
		}
	})
	return host, limiter, stop
}

func waitOutboundStopWire[T any](t *testing.T, ctx context.Context, event <-chan T, name string) T {
	t.Helper()
	select {
	case value := <-event:
		return value
	case <-ctx.Done():
		t.Fatalf("waiting for %s: %v", name, ctx.Err())
		var zero T
		return zero
	}
}

type outboundStopWireRequest struct {
	method, host, uri, protocol string
}

type outboundStopWireFixture struct {
	handshake chan struct{}
	firstByte chan struct{}
	request   chan outboundStopWireRequest
	drainPeer chan struct{}
	peerDone  chan struct{}
	done      chan struct{}

	// The server goroutine owns these fields until done closes.
	connections      int
	requests         int
	applicationBytes int64
	trailingBytes    int64
	peerErr          error
	acceptErr        error
}

func (f *outboundStopWireFixture) serve(ctx context.Context, listener *net.TCPListener, certificate tls.Certificate) {
	defer close(f.done)
	for {
		raw, err := listener.AcceptTCP()
		if err != nil {
			f.acceptErr = err
			return
		}
		f.connections++
		if f.connections == 1 {
			f.peerErr = f.observePeer(ctx, raw, certificate)
			close(f.peerDone)
			continue
		}
		_ = raw.Close()
	}
}

func (f *outboundStopWireFixture) observePeer(ctx context.Context, raw *net.TCPConn, certificate tls.Certificate) error {
	defer raw.Close()
	deadline, _ := ctx.Deadline()
	if err := raw.SetDeadline(deadline); err != nil {
		return fmt.Errorf("set peer deadline: %w", err)
	}
	secure := tls.Server(raw, &tls.Config{
		Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12,
		NextProtos: []string{"http/1.1"},
	})
	if err := secure.HandshakeContext(ctx); err != nil {
		return fmt.Errorf("TLS handshake: %w", err)
	}
	close(f.handshake)

	// Count decrypted application bytes beneath the parser so a partial HTTP
	// request is observable even when ReadRequest rejects it.
	application := &outboundStopWireReader{Reader: secure, firstByte: f.firstByte}
	defer func() { f.applicationBytes = application.bytes }()
	reader := bufio.NewReader(application)
	request, err := http.ReadRequest(reader)
	if err != nil {
		if application.bytes == 0 && outboundStopWirePeerDisconnected(err) {
			return nil
		}
		return fmt.Errorf("read HTTP request: %w", err)
	}
	f.requests++
	f.request <- outboundStopWireRequest{method: request.Method, host: request.Host, uri: request.RequestURI, protocol: request.Proto}
	select {
	case <-f.drainPeer:
	case <-ctx.Done():
		return ctx.Err()
	}
	// Use the same buffered reader to catch replay bytes already read ahead.
	f.trailingBytes, err = io.Copy(io.Discard, reader)
	if err != nil && !outboundStopWirePeerDisconnected(err) {
		return fmt.Errorf("drain HTTP peer: %w", err)
	}
	return nil
}

type outboundStopWireReader struct {
	io.Reader
	firstByte chan struct{}
	bytes     int64
}

func (r *outboundStopWireReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if n > 0 {
		if r.bytes == 0 {
			close(r.firstByte)
		}
		r.bytes += int64(n)
	}
	return n, err
}

func outboundStopWirePeerDisconnected(err error) bool {
	if errors.Is(err, io.EOF) {
		return true
	}
	// A raw socket close can appear as a read-side reset on the peer.
	var networkError *net.OpError
	return errors.As(err, &networkError) && networkError.Op == "read" && !networkError.Timeout()
}

func outboundStopWirePrivateIPv4(t *testing.T) netip.Addr {
	t.Helper()
	interfaces, err := net.Interfaces()
	if err != nil {
		t.Fatalf("list local network interfaces: %v", err)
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
	t.Skip("native TLS wire proof requires an active nonloopback private IPv4 interface")
	return netip.Addr{}
}

func outboundStopWireCertificates(t *testing.T, address netip.Addr) ([]byte, tls.Certificate) {
	t.Helper()
	rootPublic, rootPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate test CA key: %v", err)
	}
	now := time.Now()
	root := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Outbound Stop wire test CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign,
	}
	rootDER, err := x509.CreateCertificate(rand.Reader, root, root, rootPublic, rootPrivate)
	if err != nil {
		t.Fatalf("create test CA certificate: %v", err)
	}
	parsedRoot, err := x509.ParseCertificate(rootDER)
	if err != nil {
		t.Fatalf("parse test CA certificate: %v", err)
	}
	leafPublic, leafPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate test TLS key: %v", err)
	}
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(2), NotBefore: root.NotBefore, NotAfter: root.NotAfter,
		IPAddresses: []net.IP{net.IP(address.AsSlice())}, KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, parsedRoot, leafPublic, rootPrivate)
	if err != nil {
		t.Fatalf("create test TLS certificate: %v", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootDER}),
		tls.Certificate{Certificate: [][]byte{leafDER}, PrivateKey: leafPrivate}
}
