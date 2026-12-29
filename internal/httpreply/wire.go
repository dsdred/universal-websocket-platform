package httpreply

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"

	"github.com/dsdred/universal-websocket-platform/internal/httpoutbound"
	"github.com/dsdred/universal-websocket-platform/internal/message"
)

const (
	replyType = "http-reply.v1"
	notSent   = "not_sent"
	unknown   = "unknown"
)

// ReplyError is the safe terminal outcome when the WebSocket reply could
// not be written. It preserves whether the external request may have been sent.
type ReplyError struct {
	RequestMayHaveBeenSent bool
	deadlineExceeded       bool
}

func (e *ReplyError) Error() string { return "HTTP Request–Reply WebSocket send failed" }

// Unwrap reports a recognized reply timeout without exposing raw socket errors.
func (e *ReplyError) Unwrap() error {
	if e.deadlineExceeded {
		return context.DeadlineExceeded
	}
	return nil
}

type wireReply struct {
	Type      string      `json:"type"`
	Handler   wireHandler `json:"handler"`
	HTTP      *wireHTTP   `json:"http,omitempty"`
	Operation string      `json:"operation"`
}

type wireHandler struct {
	State string `json:"state"`
	Code  string `json:"code,omitempty"`
}

type wireHTTP struct {
	Status     int     `json:"status"`
	BodyBase64 *string `json:"bodyBase64,omitempty"`
}

func failure(code string) wireReply {
	return wireReply{Type: replyType, Handler: wireHandler{State: "failed", Code: code}, Operation: notSent}
}

func project(result httpoutbound.Result) (wireReply, bool) {
	status := result.Status
	hasFinalStatus := status >= 200 && status <= 599
	successfulHTTP := status >= 200 && status < 300
	if status != 0 && (!hasFinalStatus || !result.RequestMayHaveBeenSent) ||
		len(result.Body) > httpoutbound.MaximumBodyBytes ||
		len(result.Body) != 0 && (result.Code != "" || !successfulHTTP || status == 204) {
		return wireReply{}, false
	}

	reply := failure(string(result.Code))
	if result.RequestMayHaveBeenSent {
		reply.Operation = unknown
	}
	if hasFinalStatus {
		reply.HTTP = &wireHTTP{Status: status}
	}
	switch result.Code {
	case "":
		if !hasFinalStatus {
			return wireReply{}, false
		}
		reply.Handler.State = "completed"
		if successfulHTTP {
			body := base64.StdEncoding.EncodeToString(result.Body)
			reply.HTTP.BodyBase64 = &body
		}
	case httpoutbound.CodeInvalidMessage, httpoutbound.CodeDestinationDenied, httpoutbound.CodeConnectionRefused,
		httpoutbound.CodeTLSVerificationFailed:
		if result.RequestMayHaveBeenSent {
			return wireReply{}, false
		}
	case httpoutbound.CodeInvalidResponse:
		if !result.RequestMayHaveBeenSent {
			return wireReply{}, false
		}
	case httpoutbound.CodeResponseTooLarge:
		if !successfulHTTP || status == 204 {
			return wireReply{}, false
		}
	case httpoutbound.CodeTimeout, httpoutbound.CodeTransportError:
	default:
		return wireReply{}, false
	}
	return reply, true
}

func send(parent context.Context, sender message.Sender, reply wireReply, mayHaveBeenSent bool) error {
	if err := parent.Err(); err != nil {
		return canceled(err, mayHaveBeenSent)
	}
	payload, err := json.Marshal(reply)
	if err != nil {
		return errInvariant
	}
	frame, err := message.New(message.TypeText, payload)
	if err != nil {
		return errInvariant
	}

	// HTTP timeout has no bearing on the separate write budget. Session.Send
	// also applies any tighter configured timeout to its gate and write.
	ctx, cancel := context.WithTimeout(parent, maximumReplyTime)
	defer cancel()
	if err := parent.Err(); err != nil {
		return canceled(err, mayHaveBeenSent)
	}
	if err := sender.Send(ctx, frame); err != nil {
		if cause := parent.Err(); cause != nil {
			return canceled(cause, mayHaveBeenSent)
		}
		if errors.Is(err, context.Canceled) {
			return canceled(context.Canceled, mayHaveBeenSent)
		}
		return &ReplyError{
			RequestMayHaveBeenSent: mayHaveBeenSent,
			deadlineExceeded:       errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded),
		}
	}
	return nil
}
