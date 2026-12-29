package httpreply

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/httpoutbound"
	"github.com/dsdred/universal-websocket-platform/internal/message"
)

type testExchange func(context.Context, httpoutbound.Request, func() bool) httpoutbound.Result

func (e testExchange) Exchange(ctx context.Context, input httpoutbound.Request, authorize func() bool) httpoutbound.Result {
	return e(ctx, input, authorize)
}

type testSender func(context.Context, message.Message) error

func (s testSender) Send(ctx context.Context, frame message.Message) error {
	return s(ctx, frame)
}

func testMessageContext(t *testing.T, kind message.Type, data []byte, sender message.Sender) message.Context {
	t.Helper()
	msg, err := message.New(kind, data)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := message.NewContext(&msg, sender, "session", true, false, "api-key", "original-provider")
	if err != nil {
		t.Fatal(err)
	}
	return ctx
}

func TestApprovedReplyScenarios(t *testing.T) {
	const prefix = `{"type":"http-reply.v1","handler":`
	const done = `{"state":"completed"}`
	const failed = `{"state":"failed","code":`
	table := []struct {
		name, method string
		binary       bool
		payload      []byte
		result       httpoutbound.Result
		cancel       bool
		want         string
	}{
		{"GET 200", "GET", false, nil, httpoutbound.Result{Status: 200, Body: []byte("OK"), RequestMayHaveBeenSent: true}, false,
			prefix + done + `,"http":{"status":200,"bodyBase64":"T0s="},"operation":"unknown"}`},
		{"POST binary 204", "POST", true, []byte{0, 1, 255}, httpoutbound.Result{Status: 204, RequestMayHaveBeenSent: true}, false,
			prefix + done + `,"http":{"status":204,"bodyBase64":""},"operation":"unknown"}`},
		{"POST 400", "POST", false, []byte(`{"id":42}`), httpoutbound.Result{Status: 400, RequestMayHaveBeenSent: true}, false,
			prefix + done + `,"http":{"status":400},"operation":"unknown"}`},
		{"POST 500", "POST", false, []byte("текст"), httpoutbound.Result{Status: 500, RequestMayHaveBeenSent: true}, false,
			prefix + done + `,"http":{"status":500},"operation":"unknown"}`},
		{"timeout after send", "POST", false, []byte(`{"id":42}`), httpoutbound.Result{Code: httpoutbound.CodeTimeout, RequestMayHaveBeenSent: true}, false,
			prefix + failed + `"timeout"},"operation":"unknown"}`},
		{"refused", "GET", false, nil, httpoutbound.Result{Code: httpoutbound.CodeConnectionRefused}, false,
			prefix + failed + `"connection_refused"},"operation":"not_sent"}`},
		{"TLS verification", "GET", false, nil, httpoutbound.Result{Code: httpoutbound.CodeTLSVerificationFailed}, false,
			prefix + failed + `"tls_verification_failed"},"operation":"not_sent"}`},
		{"oversize known status", "GET", false, nil, httpoutbound.Result{Status: 200, Code: httpoutbound.CodeResponseTooLarge, RequestMayHaveBeenSent: true}, false,
			prefix + failed + `"response_too_large"},"http":{"status":200},"operation":"unknown"}`},
		{"observed Session loss", "POST", false, []byte(`{"id":42}`), httpoutbound.Result{Code: httpoutbound.CodeTransportError, RequestMayHaveBeenSent: true}, true, ""},
		{"response lost after send", "POST", false, []byte(`{"id":42}`), httpoutbound.Result{Code: httpoutbound.CodeTransportError, RequestMayHaveBeenSent: true}, false,
			prefix + failed + `"transport_error"},"operation":"unknown"}`},
		{"redirect status", "GET", false, nil, httpoutbound.Result{Status: 302, RequestMayHaveBeenSent: true}, false,
			prefix + done + `,"http":{"status":302},"operation":"unknown"}`},
		{"switching protocols", "GET", false, nil, httpoutbound.Result{Code: httpoutbound.CodeInvalidResponse, RequestMayHaveBeenSent: true}, false,
			prefix + failed + `"invalid_response"},"operation":"unknown"}`},
	}
	for _, row := range table {
		t.Run(row.name, func(t *testing.T) {
			parent, cancel := context.WithCancel(context.Background())
			defer cancel()
			admissions, permits, exchanges, releases, sends := 0, 0, 0, 0, 0
			admit := func(ctx context.Context, id string) (Permit, error) {
				admissions++
				deadline, ok := ctx.Deadline()
				if id != "session" || !ok || time.Until(deadline) <= 0 || time.Until(deadline) > 3*time.Second {
					t.Fatal("admission did not receive session and default budget")
				}
				return Permit{AuthorizeFirstWrite: func() error { permits++; return nil }, Release: func() { releases++ }}, nil
			}
			exchange := testExchange(func(ctx context.Context, request httpoutbound.Request, authorize func() bool) httpoutbound.Result {
				exchanges++
				if !bytes.Equal(request.Body, row.payload) || request.Binary != row.binary || ctx.Err() != nil {
					t.Fatal("input payload or active context changed")
				}
				if row.result.RequestMayHaveBeenSent && !authorize() {
					t.Fatal("expected authorized first write")
				}
				if row.cancel {
					cancel()
				}
				return row.result
			})
			h, err := New(row.method, 0, exchange, admit)
			if err != nil {
				t.Fatal(err)
			}
			sender := testSender(func(ctx context.Context, reply message.Message) error {
				sends++
				if releases != 0 || reply.Type() != message.TypeText || string(reply.Data()) != row.want {
					t.Fatalf("unexpected frame %s, released=%d", reply.Data(), releases)
				}
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) <= 0 || time.Until(deadline) > maximumReplyTime {
					t.Fatal("unbounded reply deadline")
				}
				return nil
			})
			kind := message.TypeText
			if row.binary {
				kind = message.TypeBinary
			}
			err = h.Handle(parent, testMessageContext(t, kind, row.payload, sender))
			if row.cancel {
				var canceled *CanceledError
				if !errors.As(err, &canceled) || !errors.Is(err, context.Canceled) || !canceled.RequestMayHaveBeenSent || sends != 0 {
					t.Fatalf("cancellation was not terminal and unknown: %v, sends=%d", err, sends)
				}
			} else if err != nil || sends != 1 {
				t.Fatalf("result %v, sends=%d", err, sends)
			}
			if admissions != 1 || exchanges != 1 || releases != 1 || (permits == 1) != row.result.RequestMayHaveBeenSent {
				t.Fatalf("admission=%d exchange=%d release=%d first-write=%d", admissions, exchanges, releases, permits)
			}
		})
	}
}

func TestHTTPDeadlineDoesNotConsumeReplyBudget(t *testing.T) {
	parent, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var httpCtx context.Context
	released := false
	admit := func(_ context.Context, _ string) (Permit, error) {
		return Permit{AuthorizeFirstWrite: func() error { return nil }, Release: func() { released = true }}, nil
	}
	exchange := testExchange(func(ctx context.Context, _ httpoutbound.Request, _ func() bool) httpoutbound.Result {
		httpCtx = ctx
		<-ctx.Done()
		return httpoutbound.Result{Code: httpoutbound.CodeTimeout}
	})
	h, err := New("GET", 100*time.Millisecond, exchange, admit)
	if err != nil {
		t.Fatal(err)
	}
	sends := 0
	sender := testSender(func(replyCtx context.Context, frame message.Message) error {
		sends++
		replyDeadline, _ := replyCtx.Deadline()
		parentDeadline, _ := parent.Deadline()
		if !errors.Is(httpCtx.Err(), context.DeadlineExceeded) || replyCtx.Err() != nil ||
			!replyDeadline.Equal(parentDeadline) || released ||
			string(frame.Data()) != `{"type":"http-reply.v1","handler":{"state":"failed","code":"timeout"},"operation":"not_sent"}` {
			t.Fatalf("unexpected timeout reply %q", frame.Data())
		}
		return nil
	})
	if err := h.Handle(parent, testMessageContext(t, message.TypeText, nil, sender)); err != nil || !released || sends != 1 {
		t.Fatalf("timeout reply: err=%v released=%v sends=%d", err, released, sends)
	}
}

func TestInvalidInputAndBusyFailBeforeExchange(t *testing.T) {
	for _, row := range []struct {
		name, method string
		kind         message.Type
		body         []byte
		code         string
	}{
		{"binary GET", "GET", message.TypeBinary, nil, "invalid_message"},
		{"nonempty GET", "GET", message.TypeText, []byte("x"), "invalid_message"},
		{"invalid UTF-8", "POST", message.TypeText, []byte{255}, "invalid_message"},
		{"over cap", "POST", message.TypeBinary, make([]byte, httpoutbound.MaximumBodyBytes+1), "invalid_message"},
		{"exact cap but busy", "POST", message.TypeBinary, make([]byte, httpoutbound.MaximumBodyBytes), "busy"},
	} {
		t.Run(row.name, func(t *testing.T) {
			admissions := 0
			admit := func(_ context.Context, _ string) (Permit, error) { admissions++; return Permit{}, ErrBusy }
			exchange := testExchange(func(context.Context, httpoutbound.Request, func() bool) httpoutbound.Result {
				t.Fatal("unexpected exchange")
				return httpoutbound.Result{}
			})
			h, err := New(row.method, time.Second, exchange, admit)
			if err != nil {
				t.Fatal(err)
			}
			sender := testSender(func(_ context.Context, reply message.Message) error {
				want := `{"type":"http-reply.v1","handler":{"state":"failed","code":"` + row.code + `"},"operation":"not_sent"}`
				if string(reply.Data()) != want {
					t.Fatalf("reply = %s, want %s", reply.Data(), want)
				}
				return nil
			})
			if err := h.Handle(context.Background(), testMessageContext(t, row.kind, row.body, sender)); err != nil ||
				(admissions == 1) != (row.code == "busy") {
				t.Fatalf("result=%v admissions=%d", err, admissions)
			}
		})
	}
}

func TestClosedReplyShapeRejectsInvalidExchangeResults(t *testing.T) {
	for _, result := range []httpoutbound.Result{
		{},
		{Status: 200},
		{Status: 100, RequestMayHaveBeenSent: true},
		{Status: 600, RequestMayHaveBeenSent: true},
		{Code: "raw fixture error"},
		{Status: 200, Code: httpoutbound.CodeTransportError, Body: []byte("partial"), RequestMayHaveBeenSent: true},
		{Status: 400, Body: []byte("private"), RequestMayHaveBeenSent: true},
		{Status: 204, Body: []byte("unexpected"), RequestMayHaveBeenSent: true},
		{Status: 200, Body: make([]byte, httpoutbound.MaximumBodyBytes+1), RequestMayHaveBeenSent: true},
		{Code: httpoutbound.CodeResponseTooLarge, RequestMayHaveBeenSent: true},
	} {
		if _, ok := project(result); ok {
			t.Fatalf("invalid result accepted (status=%d code=%q len=%d)", result.Status, result.Code, len(result.Body))
		}
	}
}

func TestPrewriteStopAndProtocolViolationAreTerminal(t *testing.T) {
	for _, closed := range []bool{false, true} {
		admissionCalls, releases := 0, 0
		admit := func(_ context.Context, _ string) (Permit, error) {
			return Permit{AuthorizeFirstWrite: func() error {
				admissionCalls++
				if closed {
					return ErrAdmissionClosed
				}
				return nil
			}, Release: func() { releases++ }}, nil
		}
		exchange := testExchange(func(_ context.Context, _ httpoutbound.Request, authorize func() bool) httpoutbound.Result {
			approved := authorize()
			if closed {
				if approved {
					t.Fatal("closed Attempt authorized write")
				}
				return httpoutbound.Result{Code: httpoutbound.CodeTransportError, PermitDenied: true}
			}
			if !approved || authorize() {
				t.Fatal("one-shot authorization violated")
			}
			return httpoutbound.Result{Status: 204, RequestMayHaveBeenSent: true}
		})
		h, err := New("GET", time.Second, exchange, admit)
		if err != nil {
			t.Fatal(err)
		}
		sender := testSender(func(context.Context, message.Message) error {
			t.Fatal("synthesized a terminal reply")
			return nil
		})
		err = h.Handle(context.Background(), testMessageContext(t, message.TypeText, nil, sender))
		if closed {
			var canceled *CanceledError
			if !errors.As(err, &canceled) || !errors.Is(err, ErrAdmissionClosed) || canceled.RequestMayHaveBeenSent {
				t.Fatalf("expected terminal not_sent, got %v", err)
			}
		} else if !errors.Is(err, errInvariant) {
			t.Fatalf("inconsistent Exchange did not terminate: %v", err)
		}
		if admissionCalls != 1 || releases != 1 {
			t.Fatalf("write authorizations=%d releases=%d", admissionCalls, releases)
		}
	}
}

func TestSendFailureRetainsSafeExternalOperationObservation(t *testing.T) {
	terminal := errors.New("private wire fixture diagnostic")
	for _, sendFailure := range []error{terminal, context.DeadlineExceeded} {
		sends, releases := 0, 0
		h, err := New("GET", time.Second, testExchange(func(_ context.Context, _ httpoutbound.Request, authorize func() bool) httpoutbound.Result {
			if !authorize() {
				t.Fatal("write authorization unavailable")
			}
			return httpoutbound.Result{Status: 200, RequestMayHaveBeenSent: true}
		}), func(_ context.Context, _ string) (Permit, error) {
			return Permit{AuthorizeFirstWrite: func() error { return nil }, Release: func() { releases++ }}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		sender := testSender(func(context.Context, message.Message) error {
			sends++
			if releases != 0 {
				t.Fatal("slots released before reply")
			}
			return sendFailure
		})
		err = h.Handle(context.Background(), testMessageContext(t, message.TypeText, nil, sender))
		var failed *ReplyError
		if !errors.As(err, &failed) || !failed.RequestMayHaveBeenSent ||
			errors.Is(err, context.DeadlineExceeded) != (sendFailure == context.DeadlineExceeded) ||
			errors.Is(err, terminal) || err.Error() == terminal.Error() || sends != 1 || releases != 1 {
			t.Fatalf("unsafe or inaccurate terminal reply error: %v, sends=%d releases=%d", err, sends, releases)
		}
	}
}

func TestCancellationDoesNotInferNotSentFromContradictoryExchange(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	h, err := New("GET", time.Second, testExchange(func(_ context.Context, _ httpoutbound.Request, authorize func() bool) httpoutbound.Result {
		if !authorize() {
			t.Fatal("expected write authorization")
		}
		cancel()
		return httpoutbound.Result{Code: httpoutbound.CodeTransportError}
	}), func(_ context.Context, _ string) (Permit, error) {
		return Permit{AuthorizeFirstWrite: func() error { return nil }, Release: func() {}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sender := testSender(func(context.Context, message.Message) error {
		t.Fatal("canceled Session received a synthetic reply")
		return nil
	})
	err = h.Handle(parent, testMessageContext(t, message.TypeText, nil, sender))
	var stopped *CanceledError
	if !errors.As(err, &stopped) || !stopped.RequestMayHaveBeenSent || !errors.Is(err, context.Canceled) {
		t.Fatalf("inconsistent outbound report incorrectly proved not_sent: %v", err)
	}
}
