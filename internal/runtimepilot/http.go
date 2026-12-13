package runtimepilot

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	httpapi "github.com/dsdred/universal-websocket-platform/internal/http"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/go-chi/chi/v5"
)

const runtimePath = "/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/runtime"

type startInput struct {
	CommandKey string `json:"commandKey"`
	VersionID  string `json:"versionId"`
	InstanceID string `json:"instanceId,omitempty"`
}

type stopInput struct {
	CommandKey      string `json:"commandKey"`
	InstanceID      string `json:"instanceId"`
	ExpectedAttempt string `json:"expectedAttemptId"`
}

type commandOutput struct {
	CommandKey string                              `json:"commandKey"`
	Operation  string                              `json:"operation"`
	InstanceID runtimeconfigload.RuntimeInstanceID `json:"instanceId"`
	AttemptID  runtimeconfigload.LaunchAttemptID   `json:"attemptId,omitempty"`
	State      string                              `json:"state"`
	Outcome    string                              `json:"outcome,omitempty"`
	Reason     string                              `json:"reason,omitempty"`
}

type runtimeOutput struct {
	InstanceID     runtimeconfigload.RuntimeInstanceID       `json:"instanceId,omitempty"`
	AttemptID      runtimeconfigload.LaunchAttemptID         `json:"attemptId,omitempty"`
	State          string                                    `json:"state"`
	AttemptVersion string                                    `json:"attemptVersionId,omitempty"`
	RunningVersion string                                    `json:"runningVersionId,omitempty"`
	Address        string                                    `json:"address,omitempty"`
	Protocol       string                                    `json:"protocol,omitempty"`
	Blocked        bool                                      `json:"blocked"`
	Reason         string                                    `json:"reason,omitempty"`
	LastCommand    *commandOutput                            `json:"lastCommand,omitempty"`
	Recovery       *configurationstore.RuntimeRecoveryStatus `json:"recovery,omitempty"`
}

// RegisterRoutes adds the control resources. The TASK-161 Gate must wrap the
// complete HTTP router for browser session, Origin and CSRF checks.
func (c *Controller) RegisterRoutes(router chi.Router) {
	router.Get(runtimePath, c.scoped(c.read))
	router.Get(runtimePath+"/commands/{operation}/{commandKey}", c.scoped(c.readCommand))
	router.Post(runtimePath+"/start", c.scoped(c.postStart))
	router.Post(runtimePath+"/stop", c.scoped(c.postStop))
}

type runtimeHandler func(http.ResponseWriter, *http.Request, configurationstore.RuntimeScope)

func (c *Controller) scoped(handler runtimeHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		principal, ok := operatorsecurity.PrincipalFromContext(r.Context())
		if !ok {
			httpapi.WriteError(w, 401, "unauthenticated", "Operator login required")
			return
		}
		if principal.ID != "operator" {
			httpapi.WriteError(w, 403, "forbidden", "Operator access denied")
			return
		}
		workspace, wsErr := strconv.ParseUint(chi.URLParam(r, "workspaceID"), 10, 64)
		config, cfgErr := strconv.ParseUint(chi.URLParam(r, "configurationID"), 10, 64)
		if wsErr != nil || cfgErr != nil || workspace == 0 || config == 0 {
			httpapi.WriteError(w, 400, "invalid_runtime_scope", "Invalid Runtime scope")
			return
		}
		if !c.operationalStorage {
			writeRuntimeError(w, errUnavailable)
			return
		}
		handler(w, r, configurationstore.RuntimeScope{WorkspaceID: workspace, ConfigurationID: config})
	}
}

func decodeRuntime(w http.ResponseWriter, r *http.Request, target any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	return d.Decode(target) == nil && d.Decode(new(json.RawMessage)) == io.EOF
}

func (c *Controller) postStart(w http.ResponseWriter, r *http.Request, scope configurationstore.RuntimeScope) {
	var input startInput
	if !decodeRuntime(w, r, &input) || !validKey(input.CommandKey) || len(input.InstanceID) > 64 {
		httpapi.WriteError(w, 400, "invalid_runtime_command", "Invalid Start request")
		return
	}
	version, err := strconv.ParseUint(input.VersionID, 10, 64)
	if err != nil || version == 0 {
		httpapi.WriteError(w, 400, "invalid_runtime_command", "Invalid version ID")
		return
	}
	scope.InstanceID = runtimeconfigload.RuntimeInstanceID(input.InstanceID)
	c.executeHTTP(w, r, configurationstore.RuntimeCommandRequest{Scope: scope, Key: input.CommandKey, VersionID: version})
}

func (c *Controller) postStop(w http.ResponseWriter, r *http.Request, scope configurationstore.RuntimeScope) {
	var input stopInput
	if !decodeRuntime(w, r, &input) || !validKey(input.CommandKey) ||
		len(input.InstanceID) == 0 || len(input.InstanceID) > 64 ||
		len(input.ExpectedAttempt) == 0 || len(input.ExpectedAttempt) > 64 {
		httpapi.WriteError(w, 400, "invalid_runtime_command", "Invalid Stop request")
		return
	}
	scope.InstanceID = runtimeconfigload.RuntimeInstanceID(input.InstanceID)
	c.executeHTTP(w, r, configurationstore.RuntimeCommandRequest{Scope: scope, Key: input.CommandKey,
		ExpectedAttempt: runtimeconfigload.LaunchAttemptID(input.ExpectedAttempt)})
}

func validKey(key string) bool {
	if len(key) == 0 || len(key) > 128 {
		return false
	}
	for _, c := range key {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

func (c *Controller) executeHTTP(w http.ResponseWriter, r *http.Request, request configurationstore.RuntimeCommandRequest) {
	claim, err := c.submit(r.Context(), request, false)
	if err != nil {
		writeRuntimeError(w, err)
		return
	}
	c.writeCommand(w, claim)
}

func (c *Controller) readCommand(w http.ResponseWriter, r *http.Request, scope configurationstore.RuntimeScope) {
	operation, key := chi.URLParam(r, "operation"), chi.URLParam(r, "commandKey")
	if operation != "start" && operation != "stop" || !validKey(key) {
		httpapi.WriteError(w, 400, "invalid_runtime_command", "Invalid Runtime command identity")
		return
	}
	command, err := c.store.RuntimeCommand(r.Context(), scope, operation, key)
	if err != nil {
		writeRuntimeError(w, err)
		return
	}
	c.writeCommand(w, command)
}

func (c *Controller) commandProjection(command configurationstore.RuntimeCommand) commandOutput {
	out := commandOutput{CommandKey: command.Key, Operation: command.Operation, InstanceID: command.InstanceID,
		AttemptID: command.Attempt, State: "terminal", Outcome: command.Outcome, Reason: command.Reason}
	if command.Outcome == "" {
		out.AttemptID = command.StartAttempt
		if command.Operation == "stop" {
			out.AttemptID = command.ExpectedAttempt
		}
		out.State = "unknown"
		if command.Pending() {
			out.State = "pending"
		}
	}
	return out
}

func (c *Controller) writeCommand(w http.ResponseWriter, command configurationstore.RuntimeCommand) {
	out := c.commandProjection(command)
	status := http.StatusOK
	if out.State == "pending" {
		status = http.StatusAccepted
	}
	httpapi.WriteJSON(w, status, out)
}

func (c *Controller) read(w http.ResponseWriter, r *http.Request, scope configurationstore.RuntimeScope) {
	before, err := c.store.ReadRuntimeProjectionStamp(r.Context(), scope)
	if err != nil {
		writeRuntimeError(w, err)
		return
	}
	writeObservation := func(out runtimeOutput) {
		after, err := c.store.ReadRuntimeProjectionStamp(r.Context(), scope)
		if err != nil {
			writeRuntimeError(w, err)
			return
		}
		if before != after {
			out = runtimeOutput{State: "unknown", Blocked: true, Reason: "runtime_status_changed"}
		}
		httpapi.WriteJSON(w, http.StatusOK, out)
	}
	id, err := c.store.RuntimeIdentity(r.Context(), scope)
	if err != nil {
		writeRuntimeError(w, err)
		return
	}
	out := runtimeOutput{InstanceID: id, State: "stopped"}
	current, authorityErr := c.authority.Current(r.Context())
	if c.dependencies == nil {
		authorityErr = errUnavailable
	}
	if id == "" {
		if authorityErr != nil {
			out.Blocked, out.Reason = true, "admission_unavailable"
		}
		writeObservation(out)
		return
	}
	view, err := c.identity.ReadRuntimeInstance(id)
	if err != nil {
		writeRuntimeError(w, err)
		return
	}
	if authorityErr == nil {
		out.Blocked, err = c.store.RuntimeCrashBarrier(r.Context(), scope, runtimeidentity.ExecutionGeneration(current))
		if err != nil {
			writeRuntimeError(w, err)
			return
		}
	}
	scope.InstanceID = id
	recovery, recoveryAvailable, err := c.store.ObserveRuntimeRecovery(r.Context(), scope)
	if err != nil {
		writeRuntimeError(w, err)
		return
	}
	out.Recovery = recovery
	if !recoveryAvailable {
		out.Blocked = true
	}
	out.State = string(view.ActualState())
	if out.State == "claimed" {
		out.State = "starting"
	}
	if authorityErr != nil {
		out.Blocked, out.Reason, out.State = true, "admission_unavailable", "unknown"
	} else if !recoveryAvailable {
		out.Reason, out.State = "recovery_deferred", "unknown"
	} else if out.Blocked {
		out.Reason, out.State = "unresolved_prior_execution", "unknown"
	}
	viewAttempt, active := view.ActiveAttempt()
	if !active && recovery != nil && recovery.State == "verified_release" && recovery.CurrentRelease && recoveryAvailable && authorityErr == nil {
		out.State = "stopped"
	}
	if active && (recovery == nil || !out.Blocked) {
		history, err := c.identity.ReadLaunchAttemptHistory(id)
		if err != nil {
			writeRuntimeError(w, err)
			return
		}
		for _, attempt := range history {
			if attempt.LaunchAttemptID() == viewAttempt {
				out.AttemptID, out.AttemptVersion = viewAttempt, strconv.FormatUint(attempt.ConfigurationVersionID(), 10)
			}
		}
	}
	c.mu.Lock()
	i := c.instances[id]
	c.mu.Unlock()
	if i != nil && !out.Blocked {
		live := i.owner.Observe()
		if attempt, ok := live.ActiveAttempt(); ok && attempt.LaunchAttemptID() == out.AttemptID {
			out.State = string(live.ActualState())
			i.facts.Lock()
			if i.boundAttempt == out.AttemptID && live.ActualState() == "running" {
				out.RunningVersion, out.Address, out.Protocol = out.AttemptVersion, i.address, "wss"
			}
			i.facts.Unlock()
		} else if out.State == "running" {
			out.State = "unknown"
		}
	}
	if out.State == "failed" && out.AttemptID != "" {
		out.Blocked, out.Reason = true, "stop_failed"
	}
	last, exists, err := c.store.LastRuntimeCommand(r.Context(), scope)
	if err != nil {
		writeRuntimeError(w, err)
		return
	}
	if exists {
		command := c.commandProjection(last)
		out.LastCommand = &command
		if command.State == "pending" && command.Operation == "start" && !active {
			out.Blocked, out.Reason = true, "runtime_command_pending"
		}
		if command.State == "unknown" {
			out.Blocked = true
			if out.Reason == "" {
				out.Reason = "unresolved_command"
			}
		}
	}
	writeObservation(out)
}

func writeRuntimeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, configurationstore.ErrRuntimeScope):
		httpapi.WriteError(w, 404, "runtime_scope_unavailable", "Runtime scope or command unavailable")
	case errors.Is(err, configurationstore.ErrRuntimeConflict):
		httpapi.WriteError(w, 409, "runtime_conflict", "Runtime command conflicts with current state")
	case errors.Is(err, configurationstore.ErrRuntimeVersion):
		httpapi.WriteError(w, 422, "version_unavailable", "Version must be Published")
	case errors.Is(err, errProfile):
		httpapi.WriteError(w, 422, "profile_unsupported", "The version does not use the supported WSS profile")
	case errors.Is(err, configurationstore.ErrRuntimeBlocked), errors.Is(err, errUnavailable):
		httpapi.WriteError(w, 503, "runtime_admission_unavailable", "Runtime admission is unavailable")
	default:
		httpapi.WriteError(w, 503, "runtime_outcome_unknown", "Runtime outcome could not be confirmed")
	}
}
