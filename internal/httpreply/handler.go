// Package httpreply implements the bounded HTTP Request–Reply Message Handler.
package httpreply

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/dsdred/universal-websocket-platform/internal/httpoutbound"
	"github.com/dsdred/universal-websocket-platform/internal/message"
)

const maximumReplyTime = 2 * time.Second

var (
	// ErrBusy signals that the attempt cannot immediately acquire all slots.
	ErrBusy = errors.New("HTTP exchange admission busy")
	// ErrAdmissionClosed signals that the exact Attempt no longer admits work.
	ErrAdmissionClosed = errors.New("HTTP exchange admission closed")

	errInvalidHandler = errors.New("invalid HTTP Request–Reply Handler configuration")
	errInvariant      = errors.New("HTTP Request–Reply Handler invariant violated")
)

// Exchange performs one synchronous operation using the supplied deadline.
// It may call the first-write capability at most once and must return after
// cleanup with no ongoing workers.
type Exchange interface {
	Exchange(context.Context, httpoutbound.Request, func() bool) httpoutbound.Result
}

// AdmitFunc registers the exchange with its exact Attempt and reserves its
// slots without waiting. The context includes the hard HTTP deadline. On
// rejection the Attempt returns no permit and retains no partial reservation.
type AdmitFunc func(context.Context, string) (Permit, error)

// Permit is the Attempt's one-shot write authorization and cleanup handoff.
// AuthorizeFirstWrite returns ErrAdmissionClosed when Stop wins. It returns
// the context cause when the live Attempt denies an expired operation.
// Release returns all slots after transport cleanup and bounded reply. Canceling the HTTP context alone must not release the slots.
type Permit struct {
	AuthorizeFirstWrite func() error
	Release             func()
}

// CanceledError describes the local terminal outcome when cancellation has
// been observed. It carries no assertion about the external business result.
type CanceledError struct {
	RequestMayHaveBeenSent bool
	cause                  error
}

func (e *CanceledError) Error() string { return "HTTP Request–Reply canceled" }

// Unwrap reports the Session or admission cancellation cause.
func (e *CanceledError) Unwrap() error { return e.cause }

// Handler processes one Message against an immutable exchange binding.
type Handler struct {
	method   string
	timeout  time.Duration
	exchange Exchange
	admit    AdmitFunc
}

var _ message.Handler = (*Handler)(nil)

// New binds the Handler to its pinned transport and its Attempt admission.
func New(method string, timeout time.Duration, exchange Exchange, admit AdmitFunc) (*Handler, error) {
	if timeout == 0 {
		timeout = 3 * time.Second
	}
	if method != "GET" && method != "POST" || timeout < 100*time.Millisecond || timeout > 10*time.Second ||
		exchange == nil || admit == nil {
		return nil, errInvalidHandler
	}
	return &Handler{method: method, timeout: timeout, exchange: exchange, admit: admit}, nil
}

// Handle runs one exchange and returns only after its bounded reply or a
// terminal outcome. Session.Run owns ordering and invokes it synchronously.
func (h *Handler) Handle(ctx context.Context, runtimeContext message.Context) error {
	if err := ctx.Err(); err != nil {
		return canceled(err, false)
	}
	sender, sessionID := runtimeContext.Sender(), runtimeContext.SessionID()
	if sender == nil || sessionID == "" {
		return errInvariant
	}
	request, valid := h.request(runtimeContext)
	if !valid {
		return send(ctx, sender, failure(string(httpoutbound.CodeInvalidMessage)), false)
	}

	httpCtx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()
	permit, err := h.admit(httpCtx, sessionID)
	if permit.Release != nil {
		defer permit.Release()
	}
	if err != nil {
		if permit.Release != nil || permit.AuthorizeFirstWrite != nil {
			return errInvariant
		}
		if ctx.Err() != nil {
			return canceled(ctx.Err(), false)
		}
		switch {
		case errors.Is(err, ErrAdmissionClosed), errors.Is(err, context.Canceled):
			return canceled(err, false)
		case errors.Is(err, context.DeadlineExceeded):
			return send(ctx, sender, failure(string(httpoutbound.CodeTimeout)), false)
		case errors.Is(err, ErrBusy):
			return send(ctx, sender, failure("busy"), false)
		default:
			return errInvariant
		}
	}
	if permit.Release == nil || permit.AuthorizeFirstWrite == nil {
		return errInvariant
	}
	if err := httpCtx.Err(); err != nil {
		if ctx.Err() != nil {
			return canceled(ctx.Err(), false)
		}
		return send(ctx, sender, failure(string(httpoutbound.CodeTimeout)), false)
	}

	result, writeErr, consistent := h.run(httpCtx, request, permit.AuthorizeFirstWrite)
	cancel()
	if ctx.Err() != nil {
		return canceled(ctx.Err(), result.RequestMayHaveBeenSent)
	}
	if !consistent {
		return errInvariant
	}
	if result.PermitDenied {
		switch {
		case errors.Is(writeErr, ErrAdmissionClosed), errors.Is(writeErr, context.Canceled):
			return canceled(writeErr, false)
		case errors.Is(writeErr, context.DeadlineExceeded):
			return send(ctx, sender, failure(string(httpoutbound.CodeTimeout)), false)
		default:
			return errInvariant
		}
	}
	reply, valid := project(result)
	if !valid {
		return errInvariant
	}
	return send(ctx, sender, reply, result.RequestMayHaveBeenSent)
}

func (h *Handler) request(runtimeContext message.Context) (httpoutbound.Request, bool) {
	kind := runtimeContext.MessageType()
	body := runtimeContext.Message().Data()
	if len(body) > httpoutbound.MaximumBodyBytes || kind != message.TypeText && kind != message.TypeBinary ||
		kind == message.TypeText && !utf8.Valid(body) || h.method == "GET" && (kind != message.TypeText || len(body) != 0) {
		return httpoutbound.Request{}, false
	}
	return httpoutbound.Request{Body: body, Binary: kind == message.TypeBinary}, true
}

func (h *Handler) run(ctx context.Context, request httpoutbound.Request, authorize func() error) (httpoutbound.Result, error, bool) {
	var writeErr error
	calls := 0
	result := h.exchange.Exchange(ctx, request, func() bool {
		calls++
		if calls != 1 {
			return false
		}
		writeErr = authorize()
		return writeErr == nil
	})
	denied := calls != 0 && writeErr != nil
	granted := calls != 0 && writeErr == nil
	consistent := calls <= 1 && result.PermitDenied == denied && result.RequestMayHaveBeenSent == granted
	// If the Session is canceled, an inconsistent report cannot override
	// the fact that its write authorization had already been granted.
	result.RequestMayHaveBeenSent = result.RequestMayHaveBeenSent || granted
	if result.PermitDenied {
		consistent = consistent && result.Code == httpoutbound.CodeTransportError && result.Status == 0 && len(result.Body) == 0
	}
	return result, writeErr, consistent
}

func canceled(cause error, mayHaveBeenSent bool) error {
	switch {
	case errors.Is(cause, ErrAdmissionClosed):
		cause = ErrAdmissionClosed
	case errors.Is(cause, context.DeadlineExceeded):
		cause = context.DeadlineExceeded
	default:
		cause = context.Canceled
	}
	return &CanceledError{RequestMayHaveBeenSent: mayHaveBeenSent, cause: cause}
}
