package httpoutbound

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"golang.org/x/net/dns/dnsmessage"
)

const nativeFixtureTimeout = 5 * time.Second
const nativeFixtureDNSName = "erp.test."

type wireObservation struct {
	host, uri, method, tlsName, authorization string
	body                                      []byte
}

type wireFixture struct {
	address          netip.AddrPort
	roots            []byte
	accepted         atomic.Int32
	requests         atomic.Int32
	completeRequests atomic.Int32
	closed           chan struct{}
	seen             chan wireObservation
}

func startWireFixture(t *testing.T, address netip.Addr, certificateName string, withIPSAN bool, reply func(net.Conn, wireObservation)) *wireFixture {
	t.Helper()
	listener, err := net.Listen("tcp", netip.AddrPortFrom(address, 0).String())
	if err != nil {
		t.Fatal(err)
	}
	endpoint := listener.Addr().(*net.TCPAddr).AddrPort()
	roots, certificate := wireCertificates(t, certificateName, address, withIPSAN)
	f := &wireFixture{
		address: endpoint,
		roots:   roots,
		closed:  make(chan struct{}, 16),
		seen:    make(chan wireObservation, 16),
	}
	if reply == nil {
		reply = func(conn net.Conn, _ wireObservation) {
			_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\nok")
		}
	}
	serveNativeListener(t, listener, func(raw net.Conn) {
		f.accepted.Add(1)
		defer func() { notifyNativeFixture(f.closed, struct{}{}) }()
		conn := tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12})
		defer conn.Close()
		request, err := http.ReadRequest(bufio.NewReader(conn))
		if err != nil {
			return
		}
		f.requests.Add(1)
		defer request.Body.Close()
		payload, err := io.ReadAll(io.LimitReader(request.Body, 16385))
		if err != nil {
			return
		}
		f.completeRequests.Add(1)
		observed := wireObservation{
			host: request.Host, uri: request.RequestURI, method: request.Method,
			tlsName: conn.ConnectionState().ServerName, authorization: request.Header.Get("Authorization"), body: payload,
		}
		notifyNativeFixture(f.seen, observed)
		reply(conn, observed)
	})
	return f
}

// serveNativeListener tracks the fixture's own accept loop and every connected
// peer. It bounds all fixture I/O and waits for terminal state on cleanup.
func serveNativeListener(t *testing.T, listener net.Listener, serve func(net.Conn)) {
	t.Helper()
	done := make(chan struct{})
	var handlers sync.WaitGroup
	go func() {
		defer close(done)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			handlers.Add(1)
			go func() {
				defer handlers.Done()
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(nativeFixtureTimeout))
				serve(conn)
			}()
		}
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		<-done
		handlers.Wait()
	})
}

func wireCertificates(t *testing.T, dnsName string, address netip.Addr, withIPSAN bool) ([]byte, tls.Certificate) {
	t.Helper()
	rootPublic, rootPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	rootTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Isolated wire fixture CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), IsCA: true,
		BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	rootDER, err := x509.CreateCertificate(rand.Reader, rootTemplate, rootTemplate, rootPublic, rootPrivate)
	if err != nil {
		t.Fatal(err)
	}
	root, err := x509.ParseCertificate(rootDER)
	if err != nil {
		t.Fatal(err)
	}
	leafPublic, leafPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(2), NotBefore: root.NotBefore, NotAfter: root.NotAfter,
		DNSNames: []string{strings.TrimSuffix(dnsName, ".")}, KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	if withIPSAN {
		leaf.IPAddresses = []net.IP{net.IP(address.AsSlice())}
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, root, leafPublic, rootPrivate)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootDER}), tls.Certificate{Certificate: [][]byte{leafDER}, PrivateKey: leafPrivate}
}

func nativePrivateAddress(t *testing.T, wantIPv6 bool) netip.Addr {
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
			if err == nil {
				ip := prefix.Addr().Unmap()
				if ip.IsPrivate() && ip.Is6() == wantIPv6 {
					return ip
				}
			}
		}
	}
	t.Skipf("no active native private IPv6=%t interface address", wantIPv6)
	return netip.Addr{}
}

type dnsWireFixture struct {
	address  netip.AddrPort
	queries  chan dnsmessage.Question
	finished chan struct{}
}

func startDNSWireFixture(t *testing.T, address netip.Addr, answer func(net.Conn, dnsmessage.Question) []netip.Addr) *dnsWireFixture {
	t.Helper()
	listener, err := net.Listen("tcp", netip.AddrPortFrom(address, 0).String())
	if err != nil {
		t.Fatal(err)
	}
	f := &dnsWireFixture{
		address: listener.Addr().(*net.TCPAddr).AddrPort(),
		queries: make(chan dnsmessage.Question, 16), finished: make(chan struct{}, 16),
	}
	serveNativeListener(t, listener, func(conn net.Conn) {
		defer func() { notifyNativeFixture(f.finished, struct{}{}) }()
		var length uint16
		if binary.Read(conn, binary.BigEndian, &length) != nil || length < 12 {
			return
		}
		encoded := make([]byte, int(length))
		if _, err := io.ReadFull(conn, encoded); err != nil {
			return
		}
		var query dnsmessage.Message
		if err := query.Unpack(encoded); err != nil || len(query.Questions) != 1 {
			return
		}
		question := query.Questions[0]
		notifyNativeFixture(f.queries, question)
		message := dnsmessage.Message{
			Header: dnsmessage.Header{
				ID: query.ID, Response: true, Authoritative: true, RecursionAvailable: true,
				RecursionDesired: query.RecursionDesired,
			},
			Questions: query.Questions,
		}
		for _, ip := range answer(conn, question) {
			resource := dnsmessage.Resource{Header: dnsmessage.ResourceHeader{Name: question.Name, Class: dnsmessage.ClassINET, TTL: 0}}
			switch question.Type {
			case dnsmessage.TypeA:
				resource.Body = &dnsmessage.AResource{A: ip.As4()}
			case dnsmessage.TypeAAAA:
				resource.Body = &dnsmessage.AAAAResource{AAAA: ip.As16()}
			default:
				return
			}
			message.Answers = append(message.Answers, resource)
		}
		reply, err := message.Pack()
		if err == nil {
			prefix := binary.BigEndian.AppendUint16(nil, uint16(len(reply)))
			_, _ = conn.Write(append(prefix, reply...))
		}
	})
	return f
}

func wireTarget(host string, port uint16) string {
	return "https://" + net.JoinHostPort(strings.TrimSuffix(host, "."), fmt.Sprint(port)) + "/v1/items"
}

func wireOperation(t *testing.T, target, method string, query []configurationversion.FixedQueryParameter, allowed []netip.Prefix, resolver *DNSResolver, roots []byte, credentials *BasicCredentials) *Operation {
	t.Helper()
	scope := Scope{WorkspaceID: 1, ConfigurationID: 2}
	grant := Grant{Scope: scope, URL: target, Method: method, Query: query, Allowed: allowed, TrustProfile: "fixture-corporate"}
	settings := configurationversion.HTTPRequestReplySettings{URL: target, Method: method, Query: query}
	if credentials != nil {
		grant.CredentialRef = "fixture/credential"
		settings.Auth = &configurationversion.HTTPHandlerAuth{Mode: "basic", SecretRef: grant.CredentialRef}
	}
	policy, err := NewPolicy([]Grant{grant}, nil, resolver)
	if err != nil {
		t.Fatal(err)
	}
	binding, err := policy.Match(scope, settings)
	if err != nil {
		t.Fatal(err)
	}
	operation, err := binding.Pin(roots, credentials)
	if err != nil {
		t.Fatal(err)
	}
	return operation
}

func singleWirePeer(f *wireFixture) []netip.Prefix {
	address := f.address.Addr().Unmap()
	return []netip.Prefix{netip.PrefixFrom(address, address.BitLen())}
}

func nativeContext(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), nativeFixtureTimeout)
	t.Cleanup(cancel)
	return ctx, cancel
}

func waitNativeEvent[T any](t *testing.T, event <-chan T) T {
	t.Helper()
	select {
	case value := <-event:
		return value
	case <-time.After(nativeFixtureTimeout):
		t.Fatal("wire fixture did not reach expected event")
		var zero T
		return zero
	}
}

func waitClosedPeer(t *testing.T, f *wireFixture, wantConnections, wantRequests int32) {
	t.Helper()
	for index := int32(0); index < wantConnections; index++ {
		waitNativeEvent(t, f.closed)
	}
	if f.accepted.Load() != wantConnections || f.requests.Load() != wantRequests || f.completeRequests.Load() != wantRequests {
		t.Fatalf("wire counts = connects %d, requests %d, complete %d; want %d/%d/%d",
			f.accepted.Load(), f.requests.Load(), f.completeRequests.Load(), wantConnections, wantRequests, wantRequests)
	}
}

func requireDNSFamilies(t *testing.T, f *dnsWireFixture) {
	t.Helper()
	twoFamilies := make(map[dnsmessage.Type]bool, 2)
	for index := 0; index < 2; index++ {
		question := waitNativeEvent(t, f.queries)
		waitNativeEvent(t, f.finished)
		if question.Name.String() != nativeFixtureDNSName || question.Class != dnsmessage.ClassINET || twoFamilies[question.Type] {
			t.Fatalf("unexpected DNS question: %v", question)
		}
		twoFamilies[question.Type] = true
	}
	if !twoFamilies[dnsmessage.TypeA] || !twoFamilies[dnsmessage.TypeAAAA] {
		t.Fatalf("DNS did not observe classic A and AAAA exactly once: %v", twoFamilies)
	}
	select {
	case extra := <-f.queries:
		t.Fatalf("unexpected extra DNS lookup: %v", extra)
	default:
	}
}

func dnsForNativeFixture(t *testing.T, dns netip.AddrPort) *DNSResolver {
	t.Helper()
	resolver, err := NewDNSResolver(dns)
	if err != nil {
		t.Fatal(err)
	}
	return resolver
}

func TestNativeOutboundFixedQueryDNSCorporateCAAndFreshConnections(t *testing.T) {
	address := nativePrivateAddress(t, false)
	var clientClosed atomic.Int32
	fixture := startWireFixture(t, address, nativeFixtureDNSName, false, func(conn net.Conn, _ wireObservation) {
		_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok")
		var oneByte [1]byte
		if n, err := conn.Read(oneByte[:]); n == 0 && errors.Is(err, io.EOF) {
			clientClosed.Add(1)
		}
	})
	dns := startDNSWireFixture(t, address, func(_ net.Conn, query dnsmessage.Question) []netip.Addr {
		if query.Type == dnsmessage.TypeAAAA {
			// A mapped AAAA candidate must resolve to the one native IPv4 peer.
			return []netip.Addr{netip.AddrFrom16(address.As16())}
		}
		return nil
	})
	query := []configurationversion.FixedQueryParameter{{Name: "warehouse", Value: "A & B"}, {Name: "a", Value: "literal"}}
	operation := wireOperation(t, wireTarget(nativeFixtureDNSName, fixture.address.Port()), "GET", query,
		singleWirePeer(fixture), dnsForNativeFixture(t, dns.address), fixture.roots,
		&BasicCredentials{Username: "test-user", Password: "sample-pass"})
	for index := 0; index < 2; index++ {
		ctx, cancel := nativeContext(t)
		result := operation.Exchange(ctx, Request{}, func() bool { return true })
		cancel()
		if result.Status != 200 || string(result.Body) != "ok" || result.Code != "" || !result.RequestMayHaveBeenSent {
			t.Fatalf("unexpected HTTPS result: %+v", result)
		}
		observed := waitNativeEvent(t, fixture.seen)
		wantHost := net.JoinHostPort(strings.TrimSuffix(nativeFixtureDNSName, "."), fmt.Sprint(fixture.address.Port()))
		if observed.host != wantHost || observed.tlsName != strings.TrimSuffix(nativeFixtureDNSName, ".") ||
			observed.method != "GET" || observed.uri != "/v1/items?a=literal&warehouse=A%20%26%20B" ||
			observed.authorization != "Basic dGVzdC11c2VyOnNhbXBsZS1wYXNz" || len(observed.body) != 0 {
			t.Fatalf("unexpected origin request: host=%q SNI=%q method=%q target=%q payload=%d",
				observed.host, observed.tlsName, observed.method, observed.uri, len(observed.body))
		}
		requireDNSFamilies(t, dns)
	}
	waitClosedPeer(t, fixture, 2, 2)
	if clientClosed.Load() != 2 {
		t.Fatalf("keep-alive-capable fixture observed %d client-initiated EOFs, want 2", clientClosed.Load())
	}
}

func TestNativeOutboundDNSChangeDeniesMixedAddressSet(t *testing.T) {
	address := nativePrivateAddress(t, false)
	fixture := startWireFixture(t, address, nativeFixtureDNSName, false, nil)
	var changed atomic.Bool
	dns := startDNSWireFixture(t, address, func(_ net.Conn, query dnsmessage.Question) []netip.Addr {
		switch {
		case query.Type == dnsmessage.TypeA:
			return []netip.Addr{address}
		case query.Type == dnsmessage.TypeAAAA && changed.Load():
			return []netip.Addr{netip.IPv6Loopback()}
		default:
			return nil
		}
	})
	operation := wireOperation(t, wireTarget(nativeFixtureDNSName, fixture.address.Port()), "GET", nil,
		singleWirePeer(fixture), dnsForNativeFixture(t, dns.address), fixture.roots, nil)
	ctx, _ := nativeContext(t)
	result := operation.Exchange(ctx, Request{}, func() bool { return true })
	if result.Code != "" || result.Status != 200 {
		t.Fatalf("initial granted DNS observation failed: %+v", result)
	}
	observed := waitNativeEvent(t, fixture.seen)
	if observed.authorization != "" {
		t.Fatal("omitted external authentication emitted an authorization header")
	}
	requireDNSFamilies(t, dns)
	changed.Store(true)
	ctx, _ = nativeContext(t)
	result = operation.Exchange(ctx, Request{}, func() bool {
		t.Error("mixed disallowed addresses reached first-write authorization")
		return true
	})
	if result.Code != "destination_denied" || result.Status != 0 || result.RequestMayHaveBeenSent {
		t.Fatalf("mixed address set was not denied before dispatch: %+v", result)
	}
	requireDNSFamilies(t, dns)
	waitClosedPeer(t, fixture, 1, 1)
}

func TestNativeOutboundProxyIgnoredRedirectNotFollowed(t *testing.T) {
	address := nativePrivateAddress(t, false)
	trap := startWireFixture(t, address, nativeFixtureDNSName, true, nil)
	proxyListener, err := net.Listen("tcp", netip.AddrPortFrom(address, 0).String())
	if err != nil {
		t.Fatal(err)
	}
	var proxyHits atomic.Int32
	serveNativeListener(t, proxyListener, func(conn net.Conn) {
		proxyHits.Add(1)
		_, _ = io.WriteString(conn, "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\n\r\n")
	})
	for _, name := range []string{"HTTP_PROXY", "HTTPS_PROXY", "http_proxy", "https_proxy"} {
		t.Setenv(name, "http://"+proxyListener.Addr().String())
	}
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	fixture := startWireFixture(t, address, nativeFixtureDNSName, true, func(conn net.Conn, _ wireObservation) {
		_, _ = fmt.Fprintf(conn, "HTTP/1.1 302 Found\r\nLocation: https://%s/redirect\r\nContent-Length: 3\r\n\r\nbad", trap.address)
	})
	operation := wireOperation(t, wireTarget(address.String(), fixture.address.Port()), "GET", nil,
		singleWirePeer(fixture), nil, fixture.roots, nil)
	ctx, _ := nativeContext(t)
	result := operation.Exchange(ctx, Request{}, func() bool { return true })
	if result.Status != 302 || result.Code != "" || len(result.Body) != 0 || !result.RequestMayHaveBeenSent {
		t.Fatalf("redirect status or body policy: %+v", result)
	}
	waitClosedPeer(t, fixture, 1, 1)
	if proxyHits.Load() != 0 || trap.accepted.Load() != 0 || trap.requests.Load() != 0 {
		t.Fatalf("unexpected downstream peers: proxy=%d redirect=%d", proxyHits.Load(), trap.accepted.Load())
	}
}

func TestNativeOutboundTLSRejectsUntrustedOrWrongIdentity(t *testing.T) {
	address := nativePrivateAddress(t, false)
	for _, test := range []struct {
		name      string
		dns       bool
		certName  string
		withIPSAN bool
		useOwnCA  bool
	}{
		{name: "unknown CA", certName: nativeFixtureDNSName, withIPSAN: true},
		{name: "wrong hostname", dns: true, certName: "wrong.test", useOwnCA: true},
		{name: "absent IP SAN", certName: nativeFixtureDNSName, useOwnCA: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := startWireFixture(t, address, test.certName, test.withIPSAN, nil)
			roots := fixture.roots
			if !test.useOwnCA {
				roots, _ = wireCertificates(t, nativeFixtureDNSName, address, true)
			}
			target := wireTarget(address.String(), fixture.address.Port())
			var resolver *DNSResolver
			if test.dns {
				dns := startDNSWireFixture(t, address, func(_ net.Conn, question dnsmessage.Question) []netip.Addr {
					if question.Type == dnsmessage.TypeA {
						return []netip.Addr{address}
					}
					return nil
				})
				resolver = dnsForNativeFixture(t, dns.address)
				target = wireTarget(nativeFixtureDNSName, fixture.address.Port())
			}
			operation := wireOperation(t, target, "GET", nil, singleWirePeer(fixture), resolver, roots, nil)
			ctx, _ := nativeContext(t)
			result := operation.Exchange(ctx, Request{}, func() bool {
				t.Error("failed TLS reached first-write authorization")
				return true
			})
			if result.Code != "tls_verification_failed" || result.Status != 0 || result.RequestMayHaveBeenSent {
				t.Fatalf("TLS failure was not fail-closed: %+v", result)
			}
			waitClosedPeer(t, fixture, 1, 0)
		})
	}
}

func TestNativeOutboundIPv6LiteralVerifiedPeer(t *testing.T) {
	address := nativePrivateAddress(t, true)
	fixture := startWireFixture(t, address, nativeFixtureDNSName, true, nil)
	operation := wireOperation(t, wireTarget(address.String(), fixture.address.Port()), "GET", nil,
		singleWirePeer(fixture), nil, fixture.roots, nil)
	ctx, _ := nativeContext(t)
	result := operation.Exchange(ctx, Request{}, func() bool { return true })
	if result.Status != 200 || result.Code != "" || !result.RequestMayHaveBeenSent {
		t.Fatalf("native IPv6 peer did not complete: %+v", result)
	}
	observed := waitNativeEvent(t, fixture.seen)
	if observed.host != fixture.address.String() || observed.tlsName != "" {
		t.Fatalf("IPv6 raw authority or IP-SAN verification used unexpected TLS name: %#v", observed)
	}
	waitClosedPeer(t, fixture, 1, 1)
}

func TestNativeOutboundRefusedNoWriteAndPostWithoutResponse(t *testing.T) {
	address := nativePrivateAddress(t, false)
	t.Run("connection refused", func(t *testing.T) {
		listener, err := net.Listen("tcp", netip.AddrPortFrom(address, 0).String())
		if err != nil {
			t.Fatal(err)
		}
		port := listener.Addr().(*net.TCPAddr).AddrPort().Port()
		_ = listener.Close()
		roots, _ := wireCertificates(t, nativeFixtureDNSName, address, true)
		operation := wireOperation(t, wireTarget(address.String(), port), "GET", nil,
			[]netip.Prefix{netip.PrefixFrom(address, address.BitLen())}, nil, roots, nil)
		ctx, _ := nativeContext(t)
		result := operation.Exchange(ctx, Request{}, func() bool {
			t.Error("refused peer reached first-write authorization")
			return true
		})
		if result.Code != "connection_refused" || result.Status != 0 || result.RequestMayHaveBeenSent {
			t.Fatalf("refused peer result: %+v", result)
		}
	})
	t.Run("operation received then HTTP EOF", func(t *testing.T) {
		fixture := startWireFixture(t, address, nativeFixtureDNSName, true, func(net.Conn, wireObservation) {})
		operation := wireOperation(t, wireTarget(address.String(), fixture.address.Port()), "POST", nil,
			singleWirePeer(fixture), nil, fixture.roots, nil)
		ctx, _ := nativeContext(t)
		input := []byte{0x00, 0xff, 0x17, 0x21}
		result := operation.Exchange(ctx, Request{Body: input, Binary: true}, func() bool { return true })
		if result.Code == "" || result.Status != 0 || !result.RequestMayHaveBeenSent {
			t.Fatalf("lost response reported a known business outcome: %+v", result)
		}
		observed := waitNativeEvent(t, fixture.seen)
		if observed.method != "POST" || string(observed.body) != string(input) {
			t.Fatalf("external operation did not receive exact POST bytes: %#v", observed)
		}
		waitClosedPeer(t, fixture, 1, 1)
	})
}

func TestNativeOutboundWritePermissionDenialAfterTLS(t *testing.T) {
	address := nativePrivateAddress(t, false)
	fixture := startWireFixture(t, address, nativeFixtureDNSName, true, nil)
	operation := wireOperation(t, wireTarget(address.String(), fixture.address.Port()), "GET", nil,
		singleWirePeer(fixture), nil, fixture.roots, nil)
	ctx, _ := nativeContext(t)
	calls := 0
	result := operation.Exchange(ctx, Request{}, func() bool {
		calls++
		return false
	})
	if result.Status != 0 || result.RequestMayHaveBeenSent || !result.PermitDenied || calls != 1 {
		t.Fatalf("one-shot denial failed before first HTTP write: calls=%d result=%+v", calls, result)
	}
	waitClosedPeer(t, fixture, 1, 0)
}

func TestNativeOutboundCancellationClosesDNSAndResponseWorkers(t *testing.T) {
	address := nativePrivateAddress(t, false)
	t.Run("DNS blocked after query", func(t *testing.T) {
		fixture := startWireFixture(t, address, nativeFixtureDNSName, false, nil)
		closed := make(chan error, 1)
		dns := startDNSWireFixture(t, address, func(conn net.Conn, _ dnsmessage.Question) []netip.Addr {
			var oneByte [1]byte
			_, err := conn.Read(oneByte[:])
			notifyNativeFixture(closed, err)
			return nil
		})
		operation := wireOperation(t, wireTarget(nativeFixtureDNSName, fixture.address.Port()), "GET", nil,
			singleWirePeer(fixture), dnsForNativeFixture(t, dns.address), fixture.roots, nil)
		ctx, cancel := nativeContext(t)
		result := make(chan Result, 1)
		go func() { result <- operation.Exchange(ctx, Request{}, func() bool { return true }) }()
		waitNativeEvent(t, dns.queries)
		cancel()
		got := waitNativeEvent(t, result)
		if got.Status != 0 || got.RequestMayHaveBeenSent {
			t.Fatalf("DNS cancellation admitted an HTTP write: %+v", got)
		}
		if err := waitNativeEvent(t, closed); !errors.Is(err, io.EOF) {
			t.Fatalf("DNS worker did not observe a promptly closed TCP stream: %v", err)
		}
		waitNativeEvent(t, dns.finished)
		waitClosedPeer(t, fixture, 0, 0)
		select {
		case extra := <-dns.queries:
			t.Fatalf("DNS issued a further query after cancellation: %v", extra)
		default:
		}
	})
	t.Run("read blocked after committed POST", func(t *testing.T) {
		closed := make(chan error, 1)
		fixture := startWireFixture(t, address, nativeFixtureDNSName, true, func(conn net.Conn, _ wireObservation) {
			var oneByte [1]byte
			_, err := conn.Read(oneByte[:])
			notifyNativeFixture(closed, err)
		})
		operation := wireOperation(t, wireTarget(address.String(), fixture.address.Port()), "POST", nil,
			singleWirePeer(fixture), nil, fixture.roots, nil)
		ctx, cancel := nativeContext(t)
		result := make(chan Result, 1)
		go func() {
			result <- operation.Exchange(ctx, Request{Body: []byte("effect committed")}, func() bool { return true })
		}()
		waitNativeEvent(t, fixture.seen)
		cancel()
		got := waitNativeEvent(t, result)
		if got.Status != 0 || !got.RequestMayHaveBeenSent {
			t.Fatalf("cancelled read lost the conservative operation outcome: %+v", got)
		}
		if err := waitNativeEvent(t, closed); !errors.Is(err, io.EOF) {
			t.Fatalf("HTTP worker did not observe a promptly closed TLS stream: %v", err)
		}
		waitClosedPeer(t, fixture, 1, 1)
	})
}

func TestNativeOutboundCancellationClosesTLSHandshakeWorker(t *testing.T) {
	address := nativePrivateAddress(t, false)
	listener, err := net.Listen("tcp", netip.AddrPortFrom(address, 0).String())
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).AddrPort().Port()
	started := make(chan struct{}, 1)
	closed := make(chan error, 1)
	var peers atomic.Int32
	serveNativeListener(t, listener, func(conn net.Conn) {
		peers.Add(1)
		var clientHelloPrefix [5]byte
		if _, err := io.ReadFull(conn, clientHelloPrefix[:]); err != nil || clientHelloPrefix[0] != 22 {
			return
		}
		notifyNativeFixture(started, struct{}{})
		_, err := io.Copy(io.Discard, conn)
		notifyNativeFixture(closed, err)
	})
	roots, _ := wireCertificates(t, nativeFixtureDNSName, address, true)
	operation := wireOperation(t, wireTarget(address.String(), port), "GET", nil,
		[]netip.Prefix{netip.PrefixFrom(address, address.BitLen())}, nil, roots, nil)
	ctx, cancel := nativeContext(t)
	done := make(chan Result, 1)
	var writeAuthorization atomic.Int32
	go func() {
		done <- operation.Exchange(ctx, Request{}, func() bool {
			writeAuthorization.Add(1)
			return true
		})
	}()
	waitNativeEvent(t, started)
	cancel()
	result := waitNativeEvent(t, done)
	if err := waitNativeEvent(t, closed); err != nil {
		t.Fatalf("TLS handshake worker did not promptly close its connection: %v", err)
	}
	if peers.Load() != 1 || writeAuthorization.Load() != 0 || result.Status != 0 || result.RequestMayHaveBeenSent {
		t.Fatalf("cancelled TLS handshake crossed the write barrier: peers=%d authorization=%d result=%+v",
			peers.Load(), writeAuthorization.Load(), result)
	}
}

func notifyNativeFixture[T any](event chan<- T, value T) {
	select {
	case event <- value:
	default:
	}
}

func TestNativeOutboundBoundsAcrossResponseHeadersAndBody(t *testing.T) {
	address := nativePrivateAddress(t, false)
	const bodyLimit = 16 * 1024
	for _, test := range []struct {
		name       string
		response   string
		wantCode   string
		wantStatus int
		wantSize   int
	}{
		{
			name:       "identity body at limit",
			response:   fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Length: %d\r\n\r\n%s", bodyLimit, strings.Repeat("x", bodyLimit)),
			wantStatus: 200, wantSize: bodyLimit,
		},
		{
			name:       "declared body overflow",
			response:   fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Length: %d\r\n\r\n", bodyLimit+1),
			wantStatus: 200, wantCode: "response_too_large",
		},
		{
			name:       "unknown length overflow",
			response:   "HTTP/1.1 200 OK\r\nConnection: close\r\n\r\n" + strings.Repeat("x", bodyLimit+1),
			wantStatus: 200, wantCode: "response_too_large",
		},
		{
			name: "aggregate interim header overflow",
			response: "HTTP/1.1 103 Early Hints\r\nX-Proof: " + strings.Repeat("x", 9000) + "\r\n\r\n" +
				"HTTP/1.1 103 Early Hints\r\nX-Proof: " + strings.Repeat("x", 9000) + "\r\n\r\n" +
				"HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n",
			wantCode: "invalid_response",
		},
		{
			name:       "compressed body rejected",
			response:   "HTTP/1.1 200 OK\r\nContent-Encoding: gzip\r\nContent-Length: 5\r\n\r\nopaque",
			wantStatus: 200, wantCode: "invalid_response",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := startWireFixture(t, address, nativeFixtureDNSName, true, func(conn net.Conn, _ wireObservation) {
				_, _ = io.WriteString(conn, test.response)
			})
			operation := wireOperation(t, wireTarget(address.String(), fixture.address.Port()), "GET", nil,
				singleWirePeer(fixture), nil, fixture.roots, nil)
			ctx, _ := nativeContext(t)
			got := operation.Exchange(ctx, Request{}, func() bool { return true })
			if got.Status != test.wantStatus || string(got.Code) != test.wantCode || len(got.Body) != test.wantSize || !got.RequestMayHaveBeenSent {
				t.Fatalf("wire bounds: status=%d code=%q body size=%d dispatch possible=%t", got.Status, got.Code, len(got.Body), got.RequestMayHaveBeenSent)
			}
			waitClosedPeer(t, fixture, 1, 1)
		})
	}
}

func TestNativeOutboundChecksActualPeerBeforeTLS(t *testing.T) {
	address := nativePrivateAddress(t, false)
	for _, change := range []string{"IP", "port"} {
		t.Run(change, func(t *testing.T) {
			fixture := startWireFixture(t, address, nativeFixtureDNSName, true, nil)
			expectedAddress, expectedPort := address, fixture.address.Port()
			if change == "IP" {
				expectedAddress = netip.MustParseAddr("192.168.248.9")
				if address == expectedAddress {
					expectedAddress = netip.MustParseAddr("10.75.8.9")
				}
			} else {
				expectedPort--
				if expectedPort == 0 {
					expectedPort = 2
				}
			}
			operation := wireOperation(t, wireTarget(expectedAddress.String(), expectedPort), "GET", nil,
				[]netip.Prefix{netip.PrefixFrom(expectedAddress, expectedAddress.BitLen())}, nil, fixture.roots, nil)
			ctx, _ := nativeContext(t)
			var dialed int
			result := operation.exchange(ctx, Request{}, func() bool {
				t.Error("wrong socket peer reached first-write authorization")
				return true
			}, func(ctx context.Context, selected netip.AddrPort) (net.Conn, error) {
				dialed++
				if selected != netip.AddrPortFrom(expectedAddress, expectedPort) {
					t.Errorf("selected unexpected grant peer: %v", selected)
				}
				return dialNumericPeer(ctx, fixture.address)
			})
			if result.Code != CodeDestinationDenied || result.Status != 0 || result.RequestMayHaveBeenSent || dialed != 1 {
				t.Fatalf("mismatched socket peer was not rejected after one dial: %+v dials=%d", result, dialed)
			}
			waitClosedPeer(t, fixture, 1, 0)
		})
	}
}

func TestNativeOutboundPartialTLSWriteAndPeerResetDoNotRetry(t *testing.T) {
	address := nativePrivateAddress(t, false)
	t.Run("partial encrypted write", func(t *testing.T) {
		fixture := startWireFixture(t, address, nativeFixtureDNSName, true, nil)
		operation := wireOperation(t, wireTarget(address.String(), fixture.address.Port()), "POST", nil,
			singleWirePeer(fixture), nil, fixture.roots, nil)
		ctx, _ := nativeContext(t)
		var conn *wireShortWriteConn
		var calls, dials int
		result := operation.exchange(ctx, Request{Body: []byte("effect")}, func() bool {
			calls++
			conn.armed = true
			return true
		}, func(ctx context.Context, peer netip.AddrPort) (net.Conn, error) {
			dials++
			raw, err := dialNumericPeer(ctx, peer)
			if err != nil {
				return nil, err
			}
			conn = &wireShortWriteConn{Conn: raw}
			return conn, nil
		})
		if conn == nil || conn.forwarded != 8 || calls != 1 || dials != 1 ||
			result.Code != CodeTransportError || result.Status != 0 || !result.RequestMayHaveBeenSent {
			t.Fatalf("native partial TLS write outcome: conn=%v authorization=%d dials=%d result=%+v", conn != nil, calls, dials, result)
		}
		waitClosedPeer(t, fixture, 1, 0)
	})
	t.Run("native reset after committed request", func(t *testing.T) {
		reset := make(chan error, 1)
		fixture := startWireFixture(t, address, nativeFixtureDNSName, true, func(conn net.Conn, _ wireObservation) {
			raw := conn.(*tls.Conn).NetConn().(*net.TCPConn)
			err := raw.SetLinger(0)
			notifyNativeFixture(reset, errors.Join(err, raw.Close()))
		})
		operation := wireOperation(t, wireTarget(address.String(), fixture.address.Port()), "POST", nil,
			singleWirePeer(fixture), nil, fixture.roots, nil)
		ctx, _ := nativeContext(t)
		result := operation.Exchange(ctx, Request{Body: []byte("effect")}, func() bool { return true })
		if err := waitNativeEvent(t, reset); err != nil {
			t.Fatalf("could not reset the native TCP socket: %v", err)
		}
		if result.Code != CodeTransportError || result.Status != 0 || !result.RequestMayHaveBeenSent {
			t.Fatalf("pre-header TCP reset outcome: %+v", result)
		}
		waitClosedPeer(t, fixture, 1, 1)
	})
}

// Register an actual short native write only after TLS handshake and write
// authorization. The peer receives the beginning of one encrypted record.
type wireShortWriteConn struct {
	net.Conn
	armed     bool
	forwarded int
}

func (c *wireShortWriteConn) Write(data []byte) (int, error) {
	if !c.armed {
		return c.Conn.Write(data)
	}
	if len(data) <= 8 {
		return 0, io.ErrShortWrite
	}
	n, err := c.Conn.Write(data[:8])
	c.forwarded += n
	return n, errors.Join(err, io.ErrShortWrite)
}
