package httpoutbound

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
)

type faultingPeer struct {
	net.Conn
	peer        netip.AddrPort
	armed       bool
	prefixBytes int
	appWrites   int
}

func (c *faultingPeer) RemoteAddr() net.Addr { return net.TCPAddrFromAddrPort(c.peer) }

func (c *faultingPeer) Write(data []byte) (int, error) {
	if !c.armed {
		return c.Conn.Write(data)
	}
	c.appWrites++
	written, err := c.Conn.Write(data[:min(len(data), 7)])
	c.prefixBytes += written
	if err != nil {
		return written, err
	}
	return written, io.ErrUnexpectedEOF
}

func testCA(t *testing.T, ip netip.Addr) ([]byte, []byte, tls.Certificate) {
	t.Helper()
	now := time.Now()
	rootKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	root := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign,
	}
	rootDER, err := x509.CreateCertificate(rand.Reader, root, root, &rootKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(2), NotBefore: root.NotBefore, NotAfter: root.NotAfter,
		IPAddresses: []net.IP{net.IP(ip.AsSlice())}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, root, &leafKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	encode := func(der []byte) []byte {
		return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	}
	return encode(rootDER), encode(leafDER), tls.Certificate{Certificate: [][]byte{leafDER, rootDER}, PrivateKey: leafKey}
}

func TestExplicitTrustBundleValidation(t *testing.T) {
	root, leaf, _ := testCA(t, netip.MustParseAddr("10.20.30.40"))
	for name, bundle := range map[string][]byte{
		"empty": nil, "leaf": leaf, "trailing": append(append([]byte(nil), root...), 'x'),
		"oversized":           append(append([]byte(nil), root...), make([]byte, MaximumTrustBundleBytes)...),
		"garbled first block": append([]byte("-----BEGIN CERTIFICATE-----\nnot base64\n"), root...),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := pinnedRoots(bundle); err == nil {
				t.Fatal("invalid CA bundle accepted")
			}
		})
	}
	if _, err := pinnedRoots(append(append([]byte(nil), root...), root...)); err != nil {
		t.Fatal(err)
	}
}

func TestPartialApplicationWriteIsUnknownAndNeverRetried(t *testing.T) {
	peer := netip.MustParseAddrPort("10.20.30.40:443")
	root, _, certificate := testCA(t, peer.Addr())
	scope := Scope{WorkspaceID: 1, ConfigurationID: 2}
	endpoint := "https://" + peer.String() + "/fixture"
	policy, err := NewPolicy([]Grant{{
		Scope: scope, URL: endpoint, Method: "POST",
		Allowed: []netip.Prefix{netip.PrefixFrom(peer.Addr(), 32)}, TrustProfile: "fixture",
	}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	binding, err := policy.Match(scope, configurationversion.HTTPRequestReplySettings{URL: endpoint, Method: "POST"})
	if err != nil {
		t.Fatal(err)
	}
	operation, err := binding.Pin(root, nil)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	local, remote := net.Pipe()
	defer remote.Close()
	wrapped := &faultingPeer{Conn: local, peer: peer}
	serverDone := make(chan error, 1)
	go func() {
		defer remote.Close()
		server := tls.Server(remote, &tls.Config{
			MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{certificate}, SessionTicketsDisabled: true,
		})
		if err := server.HandshakeContext(ctx); err != nil {
			serverDone <- err
			return
		}
		_, err := server.Read(make([]byte, 1))
		serverDone <- err
	}()
	dials, permits := 0, 0
	result := operation.exchange(ctx, Request{Body: []byte("bounded request")}, func() bool {
		permits++
		wrapped.armed = true
		return true
	}, func(_ context.Context, actual netip.AddrPort) (net.Conn, error) {
		dials++
		if actual != peer {
			return nil, errors.New("wrong numeric target")
		}
		return wrapped, nil
	})
	select {
	case err := <-serverDone:
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("server did not observe a partial TLS record: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("server did not converge")
	}
	if result.Code != CodeTransportError || !result.RequestMayHaveBeenSent || result.Status != 0 ||
		dials != 1 || permits != 1 || wrapped.appWrites != 1 || wrapped.prefixBytes == 0 {
		t.Fatalf("partial application write: %+v, dials=%d permits=%d writes=%d prefix=%d",
			result, dials, permits, wrapped.appWrites, wrapped.prefixBytes)
	}
}
