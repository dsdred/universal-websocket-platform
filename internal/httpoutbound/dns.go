package httpoutbound

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"strings"

	"golang.org/x/net/dns/dnsmessage"
)

const maximumDNSFrame = 8192
const maximumDNSAnswers = 16

var errDNSObservation = errors.New("outbound DNS observation failed")

// DNSResolver sends one query per address family to an explicitly provisioned
// numeric TCP DNS resolver. It uses no system resolver or background worker.
type DNSResolver struct {
	peer netip.AddrPort
}

// NewDNSResolver configures the protected deployment's recursive DNS peer.
// A numeric resolver is required so its own connection never invokes DNS.
func NewDNSResolver(peer netip.AddrPort) (*DNSResolver, error) {
	if !peer.IsValid() || peer.Port() == 0 || peer.Addr().Zone() != "" ||
		peer.Addr().IsUnspecified() || peer.Addr().IsMulticast() {
		return nil, errInvalidPolicy
	}
	return &DNSResolver{peer: netip.AddrPortFrom(peer.Addr().Unmap(), peer.Port())}, nil
}

func (r *DNSResolver) lookup(ctx context.Context, hostname string) ([]netip.Addr, error) {
	name, err := dnsmessage.NewName(hostname + ".")
	if err != nil {
		return nil, errDNSObservation
	}
	var addresses []netip.Addr
	for _, family := range []dnsmessage.Type{dnsmessage.TypeA, dnsmessage.TypeAAAA} {
		found, err := r.query(ctx, dnsmessage.Question{Name: name, Type: family, Class: dnsmessage.ClassINET})
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, found...)
	}
	if len(addresses) == 0 || len(addresses) > maximumDNSAnswers {
		return nil, errDNSObservation
	}
	return addresses, nil
}

func (r *DNSResolver) query(ctx context.Context, question dnsmessage.Question) ([]netip.Addr, error) {
	var transaction [2]byte
	if _, err := rand.Read(transaction[:]); err != nil {
		return nil, errDNSObservation
	}
	id := binary.BigEndian.Uint16(transaction[:])
	query := dnsmessage.Message{
		Header:    dnsmessage.Header{ID: id, RecursionDesired: true},
		Questions: []dnsmessage.Question{question},
	}
	payload, err := query.Pack()
	if err != nil {
		return nil, errDNSObservation
	}
	frame := binary.BigEndian.AppendUint16(make([]byte, 0, len(payload)+2), uint16(len(payload)))
	frame = append(frame, payload...)

	conn, err := dialNumericPeer(ctx, r.peer)
	if err != nil {
		return nil, err
	}
	cleanup, err := ownSocket(ctx, conn)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	if err := writeOnce(conn, frame); err != nil {
		return nil, err
	}
	var size [2]byte
	if _, err := io.ReadFull(conn, size[:]); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint16(size[:])
	if length == 0 || length > maximumDNSFrame {
		return nil, errDNSObservation
	}
	message := make([]byte, int(length))
	if _, err := io.ReadFull(conn, message); err != nil {
		return nil, err
	}
	return readDNSObservation(message, id, question)
}

func readDNSObservation(payload []byte, id uint16, question dnsmessage.Question) ([]netip.Addr, error) {
	var response dnsmessage.Message
	if err := response.Unpack(payload); err != nil || !response.Response || response.ID != id ||
		response.OpCode != 0 || response.Truncated || response.RCode != dnsmessage.RCodeSuccess ||
		len(response.Questions) != 1 || len(response.Answers) > maximumDNSAnswers {
		return nil, errDNSObservation
	}
	received := response.Questions[0]
	if received.Type != question.Type || received.Class != question.Class || !strings.EqualFold(received.Name.String(), question.Name.String()) {
		return nil, errDNSObservation
	}

	aliases := make(map[string]string)
	answers := make(map[string][]netip.Addr)
	for _, answer := range response.Answers {
		owner := canonicalDNSName(answer.Header.Name)
		if answer.Header.Class != dnsmessage.ClassINET {
			return nil, errDNSObservation
		}
		switch record := answer.Body.(type) {
		case *dnsmessage.CNAMEResource:
			if _, duplicate := aliases[owner]; duplicate {
				return nil, errDNSObservation
			}
			aliases[owner] = canonicalDNSName(record.CNAME)
		case *dnsmessage.AResource:
			if question.Type != dnsmessage.TypeA {
				return nil, errDNSObservation
			}
			answers[owner] = append(answers[owner], netip.AddrFrom4(record.A))
		case *dnsmessage.AAAAResource:
			if question.Type != dnsmessage.TypeAAAA {
				return nil, errDNSObservation
			}
			answers[owner] = append(answers[owner], netip.AddrFrom16(record.AAAA).Unmap())
		default:
			return nil, errDNSObservation
		}
	}

	// Follow only the complete chain present in this reply. Never issue an
	// extra lookup for an alias or accept addresses unrelated to the question.
	owner := canonicalDNSName(question.Name)
	visited := make(map[string]bool, len(aliases))
	for len(aliases) > 0 {
		target, ok := aliases[owner]
		visited[owner] = true
		if !ok || visited[target] || len(answers[owner]) != 0 {
			return nil, errDNSObservation
		}
		delete(aliases, owner)
		owner = target
	}
	if len(answers) > 1 || len(answers) == 1 && len(answers[owner]) == 0 {
		return nil, errDNSObservation
	}
	return answers[owner], nil
}

func canonicalDNSName(name dnsmessage.Name) string {
	return strings.ToLower(name.String())
}

func dialNumericPeer(ctx context.Context, peer netip.AddrPort) (net.Conn, error) {
	if _, ok := ctx.Deadline(); !ok {
		return nil, errNoDeadline
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", peer.String())
	if err != nil {
		return nil, err
	}
	if !matchesPeer(conn.RemoteAddr(), peer) {
		_ = conn.Close()
		return nil, errDestinationDenied
	}
	return conn, nil
}

func matchesPeer(address net.Addr, expected netip.AddrPort) bool {
	actual, ok := address.(*net.TCPAddr)
	if !ok || actual == nil || actual.Zone != "" {
		return false
	}
	return actual.AddrPort().Addr().Unmap() == expected.Addr().Unmap() && actual.Port == int(expected.Port())
}

var errNoDeadline = errors.New("outbound operation requires a deadline")

// ownSocket joins the cancellation callback if it has started. On return
// from cleanup, both the socket and any cancellation work have terminated.
func ownSocket(ctx context.Context, conn net.Conn) (func(), error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		_ = conn.Close()
		return nil, errNoDeadline
	}
	if err := conn.SetDeadline(deadline); err != nil {
		_ = conn.Close()
		return nil, err
	}
	finished := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = conn.Close()
		close(finished)
	})
	return func() {
		if stop() {
			_ = conn.Close()
		} else {
			<-finished
		}
	}, nil
}

func writeOnce(w io.Writer, data []byte) error {
	written, err := w.Write(data)
	if err == nil && written != len(data) {
		return io.ErrShortWrite
	}
	return err
}
