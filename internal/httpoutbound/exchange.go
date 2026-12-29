package httpoutbound

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"
)

// MaximumBodyBytes is the per-exchange request and successful response cap.
const MaximumBodyBytes = 16 << 10

const maximumHeaderBytes = 16 << 10

// Request contains only the input Message payload and its WebSocket type.
// Host, TLS identity, method, headers and URL come from the pinned operation.
type Request struct {
	Body   []byte
	Binary bool
}

// Code is a safe and stable exchange failure category, or empty on success.
type Code string

// Supported failure categories do not contain peer or upstream details.
const (
	CodeInvalidMessage        Code = "invalid_message"
	CodeDestinationDenied     Code = "destination_denied"
	CodeTimeout               Code = "timeout"
	CodeConnectionRefused     Code = "connection_refused"
	CodeTLSVerificationFailed Code = "tls_verification_failed"
	CodeInvalidResponse       Code = "invalid_response"
	CodeResponseTooLarge      Code = "response_too_large"
	CodeTransportError        Code = "transport_error"
)

// Result carries only the application status and complete successful body.
// A zero status means that no final application status was established.
type Result struct {
	Status                 int
	Body                   []byte
	Code                   Code
	RequestMayHaveBeenSent bool
	PermitDenied           bool
}

// Operation is one deployment-approved HTTPS operation pinned to its Attempt.
type Operation struct {
	binding       Binding
	authorization string
	tlsConfig     *tls.Config
}

type peerDialer func(context.Context, netip.AddrPort) (net.Conn, error)

// Exchange performs one fresh HTTP/1.1 exchange under the supplied deadline.
// authorizeFirstWrite is called once, after peer and TLS verification and
// before any HTTP bytes. A denied permit authorizes no application write.
func (o *Operation) Exchange(ctx context.Context, input Request, authorizeFirstWrite func() bool) Result {
	return o.exchange(ctx, input, authorizeFirstWrite, dialNumericPeer)
}

func (o *Operation) exchange(ctx context.Context, input Request, authorizeFirstWrite func() bool, dial peerDialer) Result {
	if o == nil || o.tlsConfig == nil || o.binding.policy == nil {
		return Result{Code: CodeDestinationDenied}
	}
	if len(input.Body) > MaximumBodyBytes ||
		o.binding.method == "GET" && (len(input.Body) != 0 || input.Binary) ||
		!input.Binary && !utf8.Valid(input.Body) {
		return Result{Code: CodeInvalidMessage}
	}
	if _, ok := ctx.Deadline(); !ok {
		return Result{Code: CodeTransportError}
	}
	if ctx.Err() != nil {
		return Result{Code: classifyTransportError(ctx, ctx.Err())}
	}
	request, wire, err := o.prepareRequest(input)
	if err != nil {
		return Result{Code: CodeTransportError}
	}
	peer, err := o.selectPeer(ctx)
	if err != nil {
		if code := classifyTransportError(ctx, err); code == CodeTimeout {
			return Result{Code: code}
		}
		return Result{Code: CodeDestinationDenied}
	}
	conn, err := dial(ctx, peer)
	if err != nil {
		return Result{Code: classifyTransportError(ctx, err)}
	}
	if !matchesPeer(conn.RemoteAddr(), peer) {
		_ = conn.Close()
		return Result{Code: CodeDestinationDenied}
	}
	cleanup, err := ownSocket(ctx, conn)
	if err != nil {
		return Result{Code: classifyTransportError(ctx, err)}
	}
	defer cleanup()

	secure := tls.Client(conn, o.tlsConfig)
	if err := secure.HandshakeContext(ctx); err != nil {
		return Result{Code: classifyTransportError(ctx, err)}
	}
	if ctx.Err() != nil {
		return Result{Code: classifyTransportError(ctx, ctx.Err())}
	}
	if authorizeFirstWrite == nil || !authorizeFirstWrite() {
		return Result{Code: CodeTransportError, PermitDenied: true}
	}

	// A TLS write can fail after submitting encrypted bytes to the socket
	// even when its return count is zero. Only denying the write proves none.
	if err := writeOnce(secure, wire); err != nil {
		return Result{Code: classifyTransportError(ctx, err), RequestMayHaveBeenSent: true}
	}
	result := readResponse(ctx, secure, request)
	result.RequestMayHaveBeenSent = true
	return result
}

func (o *Operation) selectPeer(ctx context.Context) (netip.AddrPort, error) {
	binding := o.binding
	host := binding.target.Hostname()
	address, err := netip.ParseAddr(host)
	addresses := []netip.Addr{address}
	if err != nil {
		addresses, err = binding.policy.resolver.lookup(ctx, host)
		if err != nil {
			return netip.AddrPort{}, err
		}
	}
	for _, answer := range addresses {
		if !binding.policy.peerAllowed(answer, binding.rule.allowed) {
			return netip.AddrPort{}, errDestinationDenied
		}
	}
	return netip.AddrPortFrom(addresses[0].Unmap(), binding.port), nil
}

func (o *Operation) prepareRequest(input Request) (*http.Request, []byte, error) {
	binding := o.binding
	request := &http.Request{
		Method: binding.method, URL: &binding.target, Host: binding.target.Host,
		Close: true, Header: make(http.Header), ContentLength: int64(len(input.Body)),
	}
	request.Header.Set("Accept-Encoding", "identity")
	if binding.accept != "" {
		request.Header.Set("Accept", binding.accept)
	}
	if o.authorization != "" {
		request.Header.Set("Authorization", o.authorization)
	}
	if binding.method == "POST" {
		if len(input.Body) != 0 {
			request.Body = io.NopCloser(bytes.NewReader(input.Body))
		}
		contentType := binding.contentType
		if contentType == "" {
			contentType = "text/plain; charset=utf-8"
			if input.Binary {
				contentType = "application/octet-stream"
			}
		}
		request.Header.Set("Content-Type", contentType)
	}
	var wire bytes.Buffer
	if err := request.Write(&wire); err != nil {
		return nil, nil, err
	}
	return request, wire.Bytes(), nil
}

func readResponse(ctx context.Context, stream io.Reader, request *http.Request) Result {
	// Keep the same limiter across every interim response and the final one.
	// Bytes buffered ahead of the final separator remain available for body.
	budget := &io.LimitedReader{R: stream, N: maximumHeaderBytes}
	reader := bufio.NewReader(budget)
	var response *http.Response
	for {
		current, err := http.ReadResponse(reader, request)
		if err != nil {
			if budget.N == 0 && classifyTransportError(ctx, err) != CodeTimeout {
				return Result{Code: CodeInvalidResponse}
			}
			return Result{Code: classifyResponseError(ctx, err)}
		}
		if current.ProtoMajor != 1 || current.ProtoMinor > 1 || current.StatusCode < 100 ||
			current.StatusCode == http.StatusSwitchingProtocols || current.StatusCode > 599 {
			return Result{Code: CodeInvalidResponse}
		}
		if current.StatusCode >= 200 {
			response = current
			break
		}
	}

	// The body is a view of stream, which the exchange closes directly. Do
	// not call Body.Close on an unread response: net/http may drain to EOF.
	result := Result{Status: response.StatusCode}
	if !identityEncoding(response.Header) {
		result.Code = CodeInvalidResponse
		return result
	}
	if response.StatusCode >= 300 {
		return result
	}
	if response.ContentLength > MaximumBodyBytes {
		result.Code = CodeResponseTooLarge
		return result
	}
	budget.N = math.MaxInt64
	body, err := io.ReadAll(io.LimitReader(response.Body, MaximumBodyBytes+1))
	switch {
	case len(body) > MaximumBodyBytes:
		result.Code = CodeResponseTooLarge
	case err != nil:
		result.Code = classifyResponseError(ctx, err)
	default:
		result.Body = body
	}
	return result
}

func identityEncoding(header http.Header) bool {
	for _, value := range header.Values("Content-Encoding") {
		for _, encoding := range strings.Split(value, ",") {
			if !strings.EqualFold(strings.TrimSpace(encoding), "identity") {
				return false
			}
		}
	}
	return true
}

func classifyResponseError(ctx context.Context, err error) Code {
	if classifyTransportError(ctx, err) == CodeTimeout {
		return CodeTimeout
	}
	var networkError *net.OpError
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &networkError) {
		return CodeTransportError
	}
	return CodeInvalidResponse
}

func classifyTransportError(ctx context.Context, err error) Code {
	var network net.Error
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) ||
		errors.As(err, &network) && network.Timeout() {
		return CodeTimeout
	}
	var verification *tls.CertificateVerificationError
	if errors.As(err, &verification) {
		return CodeTLSVerificationFailed
	}
	// Windows reports the Winsock errno rather than POSIX ECONNREFUSED.
	if errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.Errno(10061)) {
		return CodeConnectionRefused
	}
	if errors.Is(err, errDestinationDenied) {
		return CodeDestinationDenied
	}
	return CodeTransportError
}

// BasicCredentials holds resolved attempt-local material for outbound Basic
// authentication. Configuration and deployment grants only contain references.
type BasicCredentials struct {
	Username string
	Password string
}

// Pin produces the attempt-owned HTTPS operation from the provisioned CA
// profile and, when required by the grant, the resolved Basic credential.
func (b Binding) Pin(caPEM []byte, basic *BasicCredentials) (*Operation, error) {
	if b.policy == nil || (basic == nil) != (b.rule.credentialRef == "") {
		return nil, errInvalidPins
	}
	roots, err := pinnedRoots(caPEM)
	if err != nil {
		return nil, err
	}
	var authorization string
	if basic != nil {
		if basic.Username == "" || !validCredentialField(basic.Username) || !validCredentialField(basic.Password) || strings.Contains(basic.Username, ":") {
			return nil, errInvalidPins
		}
		authorization = "Basic " + base64.StdEncoding.EncodeToString([]byte(basic.Username+":"+basic.Password))
	}
	return &Operation{
		binding: b, authorization: authorization,
		tlsConfig: &tls.Config{
			MinVersion: tls.VersionTLS12, RootCAs: roots,
			ServerName: b.target.Hostname(), NextProtos: []string{"http/1.1"},
		},
	}, nil
}

// MaximumTrustBundleBytes is the cap for one deployment CA profile.
const MaximumTrustBundleBytes = 64 << 10

func pinnedRoots(bundle []byte) (*x509.CertPool, error) {
	const begin = "-----BEGIN CERTIFICATE-----"
	const end = "-----END CERTIFICATE-----"
	if len(bundle) > MaximumTrustBundleBytes {
		return nil, errInvalidPins
	}
	bundle = bytes.TrimSpace(bundle)
	if len(bundle) == 0 {
		return nil, errInvalidPins
	}

	// A fresh explicit pool keeps certificate verification in Go, including
	// on Windows where the system pool may do native untracked I/O.
	roots := x509.NewCertPool()
	for len(bundle) > 0 {
		endOffset := bytes.Index(bundle, []byte(end))
		if !bytes.HasPrefix(bundle, []byte(begin)) || endOffset < len(begin) ||
			bytes.Contains(bundle[len(begin):endOffset], []byte(begin)) {
			return nil, errInvalidPins
		}
		boundary := endOffset + len(end)
		block, rest := pem.Decode(bundle[:boundary])
		if block == nil || block.Type != "CERTIFICATE" || len(block.Headers) != 0 || len(rest) != 0 {
			return nil, errInvalidPins
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil || !cert.BasicConstraintsValid || !cert.IsCA {
			return nil, errInvalidPins
		}
		roots.AddCert(cert)
		bundle = bytes.TrimSpace(bundle[boundary:])
	}
	return roots, nil
}

func validCredentialField(value string) bool {
	return len(value) <= 1024 && utf8.ValidString(value) && !strings.ContainsFunc(value, unicode.IsControl)
}
