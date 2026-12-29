package runtime

import (
	"context"
	"errors"

	"github.com/dsdred/universal-websocket-platform/internal/httpreply"
	"github.com/dsdred/universal-websocket-platform/internal/message"
	"github.com/dsdred/universal-websocket-platform/internal/router"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfig"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
)

const (
	outboundPerProcess = 32
	outboundPerAttempt = 16
	outboundPerHandler = 4
)

var errHandlerBindings = errors.New("Runtime message Handler bindings unavailable")

// OutboundLimiter owns the shared process quota for all managed Attempts.
type OutboundLimiter struct {
	slots chan struct{}
}

// NewOutboundLimiter creates the single quota shared by a Control Service.
func NewOutboundLimiter() *OutboundLimiter {
	return &OutboundLimiter{slots: make(chan struct{}, outboundPerProcess)}
}

// PrepareHandlers preflights attempt-owned bindings without network activity.
// Its admission factory binds one Handler ID to the exact Runtime Host.
type PrepareHandlers func(context.Context, runtimeconfig.Snapshot, secretresolver.Resolver, func(string) httpreply.AdmitFunc) (map[string]message.Handler, error)

type outboundPermit struct {
	handlerID  string
	authorized bool
}

type outboundAttempt struct {
	process  *OutboundLimiter
	sessions map[string]*outboundPermit
	handlers map[string]int
}

func (host *DefaultHost) admitOutbound(handlerID string) httpreply.AdmitFunc {
	return func(ctx context.Context, sessionID string) (httpreply.Permit, error) {
		host.mu.Lock()
		defer host.mu.Unlock()
		if host.state != hostRunning || !host.admission.canAccept() || host.outbound.process == nil {
			return httpreply.Permit{}, httpreply.ErrAdmissionClosed
		}
		if err := ctx.Err(); err != nil {
			return httpreply.Permit{}, err
		}
		state := &host.outbound
		if len(state.sessions) >= outboundPerAttempt || state.handlers[handlerID] >= outboundPerHandler || state.sessions[sessionID] != nil {
			return httpreply.Permit{}, httpreply.ErrBusy
		}
		select {
		case state.process.slots <- struct{}{}:
		default:
			return httpreply.Permit{}, httpreply.ErrBusy
		}
		if state.sessions == nil {
			state.sessions = make(map[string]*outboundPermit)
			state.handlers = make(map[string]int)
		}
		permit := &outboundPermit{handlerID: handlerID}
		state.sessions[sessionID] = permit
		state.handlers[handlerID]++
		return httpreply.Permit{
			AuthorizeFirstWrite: func() error {
				host.mu.Lock()
				defer host.mu.Unlock()
				if host.state != hostRunning || !host.admission.canAccept() {
					return httpreply.ErrAdmissionClosed
				}
				if err := ctx.Err(); err != nil {
					return err
				}
				if state.sessions[sessionID] != permit || permit.authorized {
					return errHandlerBindings
				}
				permit.authorized = true
				return nil
			},
			Release: func() {
				host.mu.Lock()
				defer host.mu.Unlock()
				if state.sessions[sessionID] != permit {
					return
				}
				delete(state.sessions, sessionID)
				state.handlers[permit.handlerID]--
				if state.handlers[permit.handlerID] == 0 {
					delete(state.handlers, permit.handlerID)
				}
				<-state.process.slots
			},
		}, nil
	}
}

func (host *DefaultHost) prepareMessageRouter(ctx context.Context, snapshot runtimeconfig.Snapshot, resolver secretresolver.Resolver) messageRouterFactory {
	return func(routing *runtimeconfig.RoutingSnapshot, legacy message.Handler) (message.Handler, error) {
		definitions := snapshot.HandlerDefinitions()
		if len(definitions) == 0 {
			return buildMessageRouter(routing, legacy)
		}
		if routing == nil || host.prepareHandlers == nil || host.outbound.process == nil || host.outbound.process.slots == nil {
			return nil, errHandlerBindings
		}
		bindings, err := host.prepareHandlers(ctx, snapshot, resolver, host.admitOutbound)
		if err != nil {
			return nil, err
		}
		if len(bindings) != len(definitions) {
			return nil, errHandlerBindings
		}
		result := make(map[string]message.Handler, len(bindings)+1)
		result[legacyHandlerReference] = legacy
		for _, definition := range definitions {
			handler, exists := bindings[definition.ID]
			if !exists || isNilBootstrapCapability(handler) {
				return nil, errHandlerBindings
			}
			result[definition.ID] = handler
		}
		return router.New(routing, result)
	}
}
