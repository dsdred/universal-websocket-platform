package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/dsdred/universal-websocket-platform/internal/httpoutbound"
	"github.com/dsdred/universal-websocket-platform/internal/httpreply"
)

type httpReplySessionConn struct {
	read   func(context.Context) (websocket.MessageType, []byte, error)
	write  func(context.Context, websocket.MessageType, []byte) error
	close  func()
	closes atomic.Int32
}

func (c *httpReplySessionConn) Read(ctx context.Context) (websocket.MessageType, []byte, error) {
	return c.read(ctx)
}

func (c *httpReplySessionConn) Write(ctx context.Context, typ websocket.MessageType, data []byte) error {
	return c.write(ctx, typ, data)
}

func (c *httpReplySessionConn) Close(websocket.StatusCode, string) error {
	c.closes.Add(1)
	if c.close != nil {
		c.close()
	}
	return nil
}

func (*httpReplySessionConn) CloseNow() error { return nil }

type httpReplySessionExchange func(context.Context, httpoutbound.Request, func() bool) httpoutbound.Result

func (e httpReplySessionExchange) Exchange(ctx context.Context, req httpoutbound.Request, authorize func() bool) httpoutbound.Result {
	return e(ctx, req, authorize)
}

type testHTTPSlots struct {
	inFlight   atomic.Int32
	acquired   atomic.Int32
	authorized atomic.Int32
	released   atomic.Int32
}

func (s *testHTTPSlots) admit(ctx context.Context, _ string) (httpreply.Permit, error) {
	s.inFlight.Add(1)
	s.acquired.Add(1)
	return httpreply.Permit{
		AuthorizeFirstWrite: func() error {
			s.authorized.Add(1)
			return ctx.Err()
		},
		Release: func() {
			s.inFlight.Add(-1)
			s.released.Add(1)
		},
	}, nil
}

func startHTTPReplyTestSession(t *testing.T, conn *httpReplySessionConn, exchange httpReplySessionExchange, slots *testHTTPSlots) (*DefaultSession, context.CancelFunc, <-chan error) {
	t.Helper()
	handler, err := httpreply.New("POST", time.Second, exchange, slots.admit)
	if err != nil {
		t.Fatal(err)
	}
	s, err := newWithConnectionDependencies(conn, validPrincipal(), "192.0.2.1:4321", generateID, nil, handler)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	if err := s.Start(ctx); err != nil {
		t.Fatal(err)
	}
	run := make(chan error, 1)
	go func() { run <- s.Run(ctx) }()
	return s, cancel, run
}

func TestHTTPReplySessionFIFOThroughBlockedReply(t *testing.T) {
	payloads := [][]byte{[]byte("first text"), {0, 255, 7}}
	firstWriteEntered, releaseFirstWrite := make(chan struct{}), make(chan struct{})
	var reads, exchanges, writes, frames atomic.Int32
	var slots testHTTPSlots
	frameData := make(chan []byte, 2)
	conn := &httpReplySessionConn{
		read: func(context.Context) (websocket.MessageType, []byte, error) {
			switch reads.Add(1) {
			case 1:
				return websocket.MessageText, payloads[0], nil
			case 2:
				if frames.Load() != 1 || slots.released.Load() != 1 {
					t.Error("second message reached Read before first reply completed and released its permit")
				}
				return websocket.MessageBinary, payloads[1], nil
			default:
				return 0, nil, websocket.CloseError{Code: websocket.StatusNormalClosure}
			}
		},
		write: func(ctx context.Context, typ websocket.MessageType, data []byte) error {
			if typ != websocket.MessageText {
				t.Errorf("wire reply frame type = %v, want text", typ)
			}
			deadline, ok := ctx.Deadline()
			if left := time.Until(deadline); !ok || left <= 0 || left > 2*time.Second {
				t.Errorf("Session Sender did not receive a live reply deadline capped at 2s: %v, present=%t", left, ok)
			}
			if writes.Add(1) == 1 {
				close(firstWriteEntered)
				select {
				case <-releaseFirstWrite:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			frames.Add(1)
			select {
			case frameData <- bytes.Clone(data):
			default:
				t.Error("unexpected extra WebSocket frame")
			}
			return nil
		},
	}
	exchange := func(_ context.Context, req httpoutbound.Request, authorize func() bool) httpoutbound.Result {
		n := exchanges.Add(1)
		if n > 2 {
			t.Errorf("unexpected extra exchange %d", n)
			return httpoutbound.Result{Code: httpoutbound.CodeTransportError}
		}
		if !bytes.Equal(req.Body, payloads[n-1]) || req.Binary != (n == 2) {
			t.Errorf("exchange %d did not preserve WebSocket payload bytes/type", n)
		}
		if !authorize() {
			t.Error("valid first write authorization rejected")
			return httpoutbound.Result{Code: httpoutbound.CodeTransportError, PermitDenied: true}
		}
		if n == 1 {
			return httpoutbound.Result{Status: 200, Code: httpoutbound.CodeResponseTooLarge, RequestMayHaveBeenSent: true}
		}
		return httpoutbound.Result{Status: 200, Body: payloads[1], RequestMayHaveBeenSent: true}
	}
	_, _, run := startHTTPReplyTestSession(t, conn, exchange, &slots)
	waitSessionSignal(t, firstWriteEntered, "first HTTP reply's WebSocket write")
	if reads.Load() != 1 || exchanges.Load() != 1 || frames.Load() != 0 ||
		slots.inFlight.Load() != 1 || slots.released.Load() != 0 {
		t.Error("blocked first reply allowed another read/exchange or released its permit")
	}
	close(releaseFirstWrite)
	if err := waitSessionResult(t, run, "HTTP reply Session completion"); err != nil {
		t.Fatalf("Session.Run() = %v", err)
	}
	if reads.Load() != 3 || exchanges.Load() != 2 || writes.Load() != 2 || frames.Load() != 2 ||
		slots.inFlight.Load() != 0 || slots.released.Load() != 2 || slots.authorized.Load() != 2 {
		t.Fatalf("unexpected FIFO counters: reads=%d exchanges=%d writes=%d frames=%d permits=%d/%d/%d",
			reads.Load(), exchanges.Load(), writes.Load(), frames.Load(), slots.inFlight.Load(), slots.released.Load(), slots.authorized.Load())
	}
	wantFirst := `{"type":"http-reply.v1","handler":{"state":"failed","code":"response_too_large"},"http":{"status":200},"operation":"unknown"}`
	wantSecond := `{"type":"http-reply.v1","handler":{"state":"completed"},"http":{"status":200,"bodyBase64":"AP8H"},"operation":"unknown"}`
	requireHTTPReplyFrame(t, <-frameData, wantFirst)
	requireHTTPReplyFrame(t, <-frameData, wantSecond)
}

func TestHTTPReplySessionStopSignalDropsSyntheticFrame(t *testing.T) {
	for _, dispatched := range []bool{false, true} {
		name := "before first write"
		if dispatched {
			name = "after possible first write"
		}
		t.Run(name, func(t *testing.T) {
			exchangeEntered, sessionClosing := make(chan struct{}), make(chan struct{})
			var reads, exchanges, writes atomic.Int32
			var slots testHTTPSlots
			conn := &httpReplySessionConn{
				read: func(context.Context) (websocket.MessageType, []byte, error) {
					if reads.Add(1) > 1 {
						return 0, nil, websocket.CloseError{Code: websocket.StatusNormalClosure}
					}
					return websocket.MessageText, []byte("effect"), nil
				},
				write: func(context.Context, websocket.MessageType, []byte) error {
					writes.Add(1)
					return nil
				},
				close: func() { close(sessionClosing) },
			}
			exchange := func(ctx context.Context, _ httpoutbound.Request, authorize func() bool) httpoutbound.Result {
				exchanges.Add(1)
				if dispatched && !authorize() {
					t.Error("first write should be admitted before cancellation")
				}
				close(exchangeEntered)
				<-ctx.Done()
				return httpoutbound.Result{Code: httpoutbound.CodeTransportError, RequestMayHaveBeenSent: dispatched}
			}
			s, cancel, run := startHTTPReplyTestSession(t, conn, exchange, &slots)
			waitSessionSignal(t, exchangeEntered, "outbound exchange")
			stopped := make(chan error, 1)
			go func() { stopped <- s.Stop(context.Background()) }()
			waitSessionSignal(t, sessionClosing, "Session close")
			// In the managed path the Runtime Execution Owner cancels this Run
			// context. The Handler receives that signal, not a second WS reader.
			cancel()
			err := waitSessionResult(t, run, "cancelled HTTP reply Session")
			var canceled *httpreply.CanceledError
			if !errors.Is(err, context.Canceled) || !errors.As(err, &canceled) ||
				canceled.RequestMayHaveBeenSent != dispatched {
				t.Fatalf("Session.Run() = %v; wrong terminal cause or possible operation flag", err)
			}
			if err := waitSessionResult(t, stopped, "HTTP reply Session stop"); err != nil {
				t.Fatalf("Session.Stop() = %v", err)
			}
			wantAuthorizations := int32(0)
			if dispatched {
				wantAuthorizations = 1
			}
			if reads.Load() != 1 || exchanges.Load() != 1 || writes.Load() != 0 || conn.closes.Load() != 1 ||
				slots.inFlight.Load() != 0 || slots.released.Load() != 1 || slots.authorized.Load() != wantAuthorizations {
				t.Fatalf("terminal Session sent a reply, retried, or retained its permit: reads=%d exchanges=%d writes=%d closes=%d permits=%d/%d/%d",
					reads.Load(), exchanges.Load(), writes.Load(), conn.closes.Load(), slots.inFlight.Load(), slots.released.Load(), slots.authorized.Load())
			}
		})
	}
}

func TestHTTPReplySessionDetectsPeerDisconnectOnWrite(t *testing.T) {
	exchangeEntered, peerDisconnected := make(chan struct{}), make(chan struct{})
	var reads, exchanges, writes, completedFrames atomic.Int32
	var slots testHTTPSlots
	conn := &httpReplySessionConn{
		read: func(context.Context) (websocket.MessageType, []byte, error) {
			if reads.Add(1) > 1 {
				return 0, nil, websocket.CloseError{Code: websocket.StatusNormalClosure}
			}
			return websocket.MessageText, []byte("commit externally"), nil
		},
		write: func(context.Context, websocket.MessageType, []byte) error {
			writes.Add(1)
			select {
			case <-peerDisconnected:
				return net.ErrClosed
			default:
				completedFrames.Add(1)
				return nil
			}
		},
	}
	exchange := func(ctx context.Context, _ httpoutbound.Request, authorize func() bool) httpoutbound.Result {
		exchanges.Add(1)
		if !authorize() {
			t.Error("first write should be admitted before peer disconnect")
		}
		close(exchangeEntered)
		select {
		case <-peerDisconnected:
		case <-ctx.Done():
			t.Error("fixture did not observe disconnect")
		}
		// Commit occurred, but the upstream reply and later the WebSocket
		// transport were both lost. The first Send exposes the closed peer.
		return httpoutbound.Result{Code: httpoutbound.CodeTransportError, RequestMayHaveBeenSent: true}
	}
	_, _, run := startHTTPReplyTestSession(t, conn, exchange, &slots)
	waitSessionSignal(t, exchangeEntered, "HTTP exchange before silent disconnect")
	close(peerDisconnected)
	err := waitSessionResult(t, run, "HTTP reply write to disconnected peer")
	var writeError *httpreply.ReplyError
	if !errors.As(err, &writeError) || writeError == nil || !writeError.RequestMayHaveBeenSent ||
		errors.Is(err, net.ErrClosed) || strings.Contains(err.Error(), net.ErrClosed.Error()) {
		t.Fatalf("Session.Run() = %v, want a sanitized terminal Send error with unknown external outcome", err)
	}
	if reads.Load() != 1 || exchanges.Load() != 1 || writes.Load() != 1 || completedFrames.Load() != 0 ||
		slots.inFlight.Load() != 0 || slots.released.Load() != 1 {
		t.Fatalf("disconnected peer received a frame, retried or retained a permit: reads=%d exchanges=%d writes=%d delivered=%d permits=%d/%d",
			reads.Load(), exchanges.Load(), writes.Load(), completedFrames.Load(), slots.inFlight.Load(), slots.released.Load())
	}
}

func requireHTTPReplyFrame(t *testing.T, payload []byte, expected string) {
	t.Helper()
	var got, want any
	decoder := json.NewDecoder(bytes.NewReader(payload))
	if err := decoder.Decode(&got); err != nil {
		t.Fatalf("could not decode HTTP reply: %v", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		t.Fatalf("extra data after HTTP reply: %v", err)
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("reply = %s, want %s", payload, expected)
	}
}
