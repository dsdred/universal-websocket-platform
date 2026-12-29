package runtimepilot

import (
	"context"
	"errors"
	"syscall"

	"github.com/dsdred/universal-websocket-platform/internal/configurationloader"
	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/listener"
	"github.com/dsdred/universal-websocket-platform/internal/router"
	"github.com/dsdred/universal-websocket-platform/internal/runtime"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecommandidempotency"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimelaunchflow"
	"github.com/dsdred/universal-websocket-platform/internal/runtimelifecycle"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeorchestrationbinding"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
)

func (c *Controller) run(ctx context.Context, i *instance, claim configurationstore.RuntimeCommand, listenerFault bool) {
	defer c.workers.Done()
	permit := claim.ExecutionPermit()
	defer c.store.ReleaseRuntimeCommandPermit(permit)
	scope, err := runtimecommandidempotency.NewScope(c.authority.Domain(), i.scope.WorkspaceID, i.scope.ConfigurationID,
		i.scope.InstanceID, runtimecommandidempotency.Operation(claim.Operation))
	if err != nil {
		return
	}
	generation := runtimeorchestrationbinding.ExecutionGeneration(claim.Generation)
	authorize := func(ctx context.Context) error {
		live, err := c.authority.Current(ctx)
		if err != nil || live != generation {
			return errUnavailable
		}
		return nil
	}

	var result configurationstore.RuntimeCommandResult
	var admission runtimecommandidempotency.Admission
	key := runtimecommandidempotency.CommandKey(claim.Key)
	if claim.Operation == "start" {
		view, err := c.identity.ReadRuntimeInstance(i.scope.InstanceID)
		if err != nil {
			return
		}
		intent, err := runtimecommandidempotency.NewStartIntent(claim.VersionID)
		if err != nil {
			return
		}
		admission, err = c.boundary.ExecuteManagedStart(ctx, scope, key, intent,
			runtimeorchestrationbinding.AggregateRevision(view.Revision()), generation,
			func(ctx context.Context, _ runtimeorchestrationbinding.OrchestrationAuthorizationRequest) error {
				return authorize(ctx)
			},
			func(binding runtimeorchestrationbinding.StartExecutionBinding) (runtimecommandidempotency.TerminalOutcome, error) {
				var startErr error
				result, startErr = c.start(ctx, i, claim.VersionID, binding)
				return terminal(result, startErr)
			})
		if err != nil {
			return
		}
	} else {
		admission, err = c.boundary.Execute(ctx, scope, key, runtimecommandidempotency.NewStopIntent(),
			func(ctx context.Context, _ runtimecommandidempotency.Scope, _ runtimecommandidempotency.Intent) error {
				return authorize(ctx)
			},
			func() (runtimecommandidempotency.TerminalOutcome, error) {
				var stopErr error
				result, stopErr = c.stop(ctx, i, claim.ExpectedAttempt)
				if listenerFault && result.Outcome == "succeeded" {
					result.Reason = "listener_failed"
				}
				return terminal(result, stopErr)
			})
		if err != nil {
			return
		}
	}
	_, known := admission.Record().Outcome()
	if known && admission.Kind() == runtimecommandidempotency.AdmissionClaimed {
		_, _ = c.store.CompleteRuntimeCommand(ctx, permit, result)
	}
}

func terminal(result configurationstore.RuntimeCommandResult, err error) (runtimecommandidempotency.TerminalOutcome, error) {
	if err != nil {
		return runtimecommandidempotency.TerminalOutcome{}, err
	}
	category := runtimecommandidempotency.OutcomeCategory(result.Outcome)
	switch result.Outcome {
	case "conflict":
		category = runtimecommandidempotency.OutcomeRejected
	case "stopped_before_running":
		// The existing rendezvous consumes successful Stop convergence.
		category = runtimecommandidempotency.OutcomeSucceeded
	}
	return runtimecommandidempotency.NewTerminalOutcome(category, result.Attempt)
}

func (c *Controller) start(ctx context.Context, i *instance, version uint64,
	binding runtimeorchestrationbinding.StartExecutionBinding) (configurationstore.RuntimeCommandResult, error) {
	outcome, err := i.flow.StartManaged(ctx, runtimelifecycle.NewStartRequest(i.scope.WorkspaceID, i.scope.ConfigurationID, version), binding)
	if errors.Is(err, runtimelifecycle.ErrStartConflict) {
		return configurationstore.RuntimeCommandResult{Outcome: "conflict", Reason: "attempt_conflict"}, nil
	}
	fact := outcome.Attempt()
	if err != nil {
		// The Ready hook can fail before the Owner proves cleanup. An authentic
		// terminal fact still describes the Host even when Start is indeterminate.
		if fact.TerminalKind() == runtimelifecycle.AttemptStopped || fact.TerminalKind() == runtimelifecycle.AttemptStopFailed {
			err = errors.Join(err, c.publishTerminal(i, fact))
		}
		return configurationstore.RuntimeCommandResult{}, err
	}
	result := configurationstore.RuntimeCommandResult{Attempt: fact.LaunchAttemptID()}
	switch outcome.Kind() {
	case runtimelifecycle.StartRunning:
		result.Outcome = "succeeded"
		return result, nil
	case runtimelifecycle.StartStoppedBeforeRunning:
		if fact.TerminalKind() == runtimelifecycle.AttemptStopFailed {
			return result, errUnproved
		}
		result.Outcome = "stopped_before_running"
	case runtimelifecycle.StartPreparationFailed:
		cause, _ := outcome.PreparationFailure()
		if live, err := c.authority.Current(ctx); err != nil || live != binding.ExecutionGeneration() {
			return result, errUnproved
		}
		result.Outcome, result.Reason = "failed", failureReason(cause)
	case runtimelifecycle.StartLaunchFailed:
		launch, _ := outcome.LaunchOutcome()
		startup, during := launch.StartupFailure()
		bootstrap, before := launch.BootstrapFailure()
		if during && errors.Is(startup, runtime.ErrStartupCleanupUnproved) {
			return result, errors.Join(errUnproved, c.publishTerminal(i, fact))
		}
		if !during && !before {
			return result, errUnproved
		}
		result.Outcome = "failed"
		if during {
			result.Reason = failureReason(startup)
		} else {
			result.Reason = failureReason(bootstrap)
		}
	default:
		return result, errUnproved
	}
	err = c.publishTerminal(i, fact)
	return result, err
}

func (c *Controller) stop(ctx context.Context, i *instance, expected runtimeconfigload.LaunchAttemptID) (configurationstore.RuntimeCommandResult, error) {
	outcome, err := i.owner.StopExpectedAttempt(ctx, expected)
	result := configurationstore.RuntimeCommandResult{Attempt: expected}
	if err != nil {
		return result, err
	}
	if outcome.Kind() == runtimelifecycle.StopAttemptMismatch {
		result.Outcome, result.Reason = "conflict", "attempt_conflict"
		return result, nil
	}
	fact, ok := outcome.Attempt()
	if !ok || fact.LaunchAttemptID() != expected {
		return result, errUnproved
	}
	switch outcome.Kind() {
	case runtimelifecycle.StopStopped:
		if fact.TerminalKind() == runtimelifecycle.AttemptPreparationFailed || fact.TerminalKind() == runtimelifecycle.AttemptLaunchFailed {
			// Start still owns publication of its authentic no-Host outcome.
			result.Outcome = "satisfied"
			return result, nil
		}
		result.Outcome = "succeeded"
	case runtimelifecycle.StopFailed:
		result.Outcome, result.Reason = "failed", "stop_failed"
	default:
		return result, errUnproved
	}
	return result, c.publishTerminal(i, fact)
}

func (c *Controller) publishTerminal(i *instance, fact runtimelifecycle.AttemptFact) error {
	i.facts.Lock()
	defer i.facts.Unlock()
	id, attempt := i.scope.InstanceID, fact.LaunchAttemptID()
	view, err := c.identity.ReadRuntimeInstance(id)
	if err != nil {
		return err
	}
	current, active := view.ActiveAttempt()
	if !active {
		history, err := c.identity.ReadLaunchAttemptHistory(id)
		for _, record := range history {
			if record.LaunchAttemptID() == attempt && record.TerminalCompletionBasis() != "" {
				return nil
			}
		}
		return errors.Join(errUnproved, err)
	}
	if current != attempt {
		return errUnproved
	}

	revision := view.Revision()
	terminal := fact.TerminalKind()
	if terminal == runtimelifecycle.AttemptStopped || terminal == runtimelifecycle.AttemptStopFailed {
		switch view.ActualState() {
		case runtimeidentity.ActualStateFailed:
			if terminal == runtimelifecycle.AttemptStopFailed {
				return nil
			}
			return errUnproved
		case runtimeidentity.ActualStateStopping:
			// A normal Stop already persisted its cut before calling the Host.
		default:
			// The Owner may initiate cleanup itself if Ready publication fails
			// or startup rollback is unproved. Only this authentic exact Owner
			// fact permits recording the missing cut.
			claim, claimErr := c.identity.ConditionalClaimStop(id, revision, attempt)
			if claimErr != nil || !claim.Committed() {
				return errors.Join(errUnproved, claimErr)
			}
			revision = claim.Revision()
		}
	}
	publisher := c.identity.OwnerTerminalPublisher()
	var published runtimeidentity.PublishResult
	switch fact.TerminalKind() {
	case runtimelifecycle.AttemptStopped:
		published, err = publisher.ConditionalPublishShutdownCompleted(id, revision, attempt)
	case runtimelifecycle.AttemptStoppedBeforeRunning:
		published, err = publisher.ConditionalPublishNoHostProduced(id, revision, attempt, true)
	case runtimelifecycle.AttemptPreparationFailed, runtimelifecycle.AttemptLaunchFailed:
		published, err = publisher.ConditionalPublishNoHostProduced(id, revision, attempt, false)
	case runtimelifecycle.AttemptStopFailed:
		published, err = publisher.ConditionalPublishStopFailure(id, revision, attempt)
	default:
		return errUnproved
	}
	if err != nil || !published.Committed() {
		return errors.Join(errUnproved, err)
	}
	if i.boundAttempt == attempt && fact.TerminalKind() != runtimelifecycle.AttemptStopFailed {
		i.boundAttempt, i.address = "", ""
	}
	return nil
}

func failureReason(err error) string {
	var build *runtimelaunchflow.BuildFailure
	switch {
	case errors.Is(err, errProfile):
		return "profile_unsupported"
	case errors.Is(err, secretresolver.ErrSecretNotFound), errors.Is(err, secretresolver.ErrEmptySecret), errors.Is(err, secretresolver.ErrInvalidSecretReference):
		return "secret_unavailable"
	case errors.Is(err, syscall.EADDRINUSE):
		return "port_in_use"
	case listener.IsTLSPreparationError(err):
		return "tls_unavailable"
	case errors.Is(err, router.ErrUnresolvedHandlerRef):
		return "handler_unresolved"
	case errors.Is(err, errOutboundPolicy):
		return "policy_rejected"
	case errors.Is(err, configurationloader.ErrVersionNotPublished), errors.Is(err, configurationloader.ErrSourceNotFound):
		return "version_unavailable"
	case errors.As(err, &build):
		return "compiler_rejected"
	default:
		return "startup_failed"
	}
}
