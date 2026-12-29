package httpoutbound

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

func TestPeerDenyPrecedenceAndObservedAddress(t *testing.T) {
	denied := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/24")}
	policy, err := NewPolicy(nil, denied, nil)
	if err != nil {
		t.Fatal(err)
	}
	denied[0] = netip.MustParsePrefix("172.16.0.0/16")
	allowed := []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0"), netip.MustParsePrefix("::/0")}
	for _, ip := range []string{"127.0.0.1", "::ffff:127.0.0.1", "::ffff:10.20.30.40%test", "fe80::4", "::", "0.0.0.0", "224.1.1.1", "255.255.255.255",
		"100.100.100.200", "fd00:ec2::254", "64:ff9b::a14:1e28", "2001::a14:1e28", "2002:a14:1e28::", "10.0.0.17"} {
		if policy.peerAllowed(netip.MustParseAddr(ip), allowed) {
			t.Errorf("deny rule lost to grant for %s", ip)
		}
	}
	for _, ip := range []string{"10.20.30.40", "::ffff:10.20.30.40", "fd01::42"} {
		if !policy.peerAllowed(netip.MustParseAddr(ip), allowed) {
			t.Errorf("exact grant failed for %s", ip)
		}
	}
	peer := netip.MustParseAddrPort("10.20.30.40:443")
	for _, remote := range []string{"10.20.30.40:444", "10.20.30.41:443", "[::ffff:10.20.30.40%test]:443"} {
		if matchesPeer(net.TCPAddrFromAddrPort(netip.MustParseAddrPort(remote)), peer) {
			t.Errorf("wrong observed peer %s", remote)
		}
	}
	if !matchesPeer(net.TCPAddrFromAddrPort(netip.MustParseAddrPort("[::ffff:10.20.30.40]:443")), peer) {
		t.Fatal("equivalent mapped peer denied")
	}
}

func TestDNSObservationRejectsAmbiguousAnswerSets(t *testing.T) {
	q := dnsmessage.Question{Name: dnsmessage.MustNewName("original.example.test."), Type: dnsmessage.TypeAAAA, Class: dnsmessage.ClassINET}
	target := dnsmessage.MustNewName("target.example.test.")
	id := uint16(33)
	reply := func(records ...dnsmessage.Resource) []byte {
		t.Helper()
		message := dnsmessage.Message{Header: dnsmessage.Header{ID: id, Response: true}, Questions: []dnsmessage.Question{q}, Answers: records}
		raw, err := message.Pack()
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	record := func(name dnsmessage.Name, data dnsmessage.ResourceBody) dnsmessage.Resource {
		return dnsmessage.Resource{Header: dnsmessage.ResourceHeader{Name: name, Class: dnsmessage.ClassINET}, Body: data}
	}
	alias := record(q.Name, &dnsmessage.CNAMEResource{CNAME: target})
	ip := netip.MustParseAddr("::ffff:10.20.30.40")
	address := record(target, &dnsmessage.AAAAResource{AAAA: ip.As16()})
	cycle := record(target, &dnsmessage.CNAMEResource{CNAME: q.Name})
	wrongFamily := record(target, &dnsmessage.AResource{A: [4]byte{10, 0, 0, 2}})
	for label, records := range map[string][]dnsmessage.Resource{
		"unrelated owner": {address}, "cycle": {alias, cycle}, "repeated CNAME": {alias, alias, address},
		"wrong family": {alias, wrongFamily}, "too many answers": slices.Repeat([]dnsmessage.Resource{address}, maximumDNSAnswers+1),
	} {
		t.Run(label, func(t *testing.T) {
			if _, err := readDNSObservation(reply(records...), id, q); err == nil {
				t.Fatal("invalid DNS observation accepted")
			}
		})
	}
	if _, err := readDNSObservation(reply(alias, address), id+1, q); err == nil {
		t.Fatal("incorrect transaction accepted")
	}
	if got, err := readDNSObservation(reply(alias, address), id, q); err != nil || !slices.Equal(got, []netip.Addr{ip.Unmap()}) {
		t.Fatalf("mapped and aliased address: %v, %v", got, err)
	}
	if got, err := readDNSObservation(reply(alias), id, q); err != nil || len(got) != 0 {
		t.Fatalf("expected well-formed NODATA: %v, %v", got, err)
	}
}

func TestSharedHTTPHeaderAndResponseBodyLimits(t *testing.T) {
	interim := "HTTP/1.1 103 Early Hints\r\nX-Interim: value\r\n\r\n"
	finalStart := "HTTP/1.1 200 OK\r\nContent-Length: 2\r\nX-Pad: "
	finalEnd := "\r\n\r\n"
	padding := maximumHeaderBytes - len(interim) - len(finalStart) - len(finalEnd)
	for name, row := range map[string]struct {
		wire   string
		code   Code
		status int
		body   string
	}{
		"exact shared cap":        {interim + finalStart + strings.Repeat("x", padding) + finalEnd + "OK", "", 200, "OK"},
		"over shared cap":         {interim + finalStart + strings.Repeat("x", padding+1) + finalEnd + "OK", CodeInvalidResponse, 0, ""},
		"informational only":      {interim, CodeTransportError, 0, ""},
		"switching protocols":     {"HTTP/1.1 101 Switching Protocols\r\n\r\n", CodeInvalidResponse, 0, ""},
		"invalid protocol":        {"HTTP/3.0 200 Fake\r\n\r\n", CodeInvalidResponse, 0, ""},
		"declared large body":     {fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Length: %d\r\n\r\n", MaximumBodyBytes+1), CodeResponseTooLarge, 200, ""},
		"streamed large body":     {"HTTP/1.1 200 OK\r\nConnection: close\r\n\r\n" + strings.Repeat("b", MaximumBodyBytes+1), CodeResponseTooLarge, 200, ""},
		"incomplete header":       {"HTTP/1.1 200 OK\r\nContent-Length: 3\r\n", CodeTransportError, 0, ""},
		"incomplete body":         {"HTTP/1.1 200 OK\r\nContent-Length: 3\r\n\r\n12", CodeTransportError, 200, ""},
		"later compressed header": {"HTTP/1.1 200 OK\r\nContent-Encoding: identity\r\nContent-Encoding: gzip\r\nContent-Length: 0\r\n\r\n", CodeInvalidResponse, 200, ""},
		"suppressed 403 body":     {"HTTP/1.1 403 Forbidden\r\nContent-Length: 16385\r\n\r\nprivate", "", 403, ""},
	} {
		t.Run(name, func(t *testing.T) {
			got := readResponse(context.Background(), strings.NewReader(row.wire), &http.Request{Method: "GET"})
			if got.Status != row.status || got.Code != row.code || string(got.Body) != row.body {
				t.Fatalf("status=%d code=%q len=%d, want %d %q len=%d", got.Status, got.Code, len(got.Body), row.status, row.code, len(row.body))
			}
		})
	}
}
