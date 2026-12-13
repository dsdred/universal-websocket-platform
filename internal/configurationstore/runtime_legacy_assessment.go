package configurationstore

import (
	"context"
	"reflect"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeexecutionevidence"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimerecoveryassessment"
)

// AssessLegacyRecovery classifies qualified legacy facts at a stable read cut.
// It returns detached information and grants no Recovery authority.
func (s *Store) AssessLegacyRecovery(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (runtimerecoveryassessment.Classification, error) {
	_, classification, err := s.assessLegacyRecovery(ctx, scope, path, config, expected, authority)
	return classification, err
}

func (s *Store) assessLegacyRecovery(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) (LegacyRecoverySnapshot, runtimerecoveryassessment.Classification, error) {
	return s.assessRecoveryScope(ctx, scope, config, authority, false, func() (LegacyRecoverySnapshot, error) {
		return s.ReadLegacyRecoverySnapshot(ctx, scope, path, config, expected, authority)
	})
}

func (s *Store) assessRecoveryScope(ctx context.Context, scope RuntimeScope, config runtimecontainment.LocalConfig,
	authority *runtimecontainment.ActiveAuthority, native bool, read func() (LegacyRecoverySnapshot, error)) (LegacyRecoverySnapshot, runtimerecoveryassessment.Classification, error) {
	snapshot, err := read()
	if err != nil {
		return LegacyRecoverySnapshot{}, runtimerecoveryassessment.Unknown, err
	}
	facts := snapshot
	if native {
		for _, claim := range snapshot.Claims {
			if claim.Stage != "released" || claim.Release == nil ||
				claim.Release.ClaimRevision != claim.Revision || claim.Release.InstanceRevision != claim.InstanceRevision ||
				claim.Release.Generation != claim.IssuerGeneration {
				return snapshot, runtimerecoveryassessment.Unknown, nil
			}
		}
		facts.Claims = nil
	}
	if classification := classifyLegacyRecovery(facts); classification != runtimerecoveryassessment.Unknown {
		return snapshot, classification, nil
	}
	if !legacyOwnerFactsCoherent(facts) {
		return LegacyRecoverySnapshot{}, runtimerecoveryassessment.Unknown, nil
	}
	attempt, classification, question, expectedOutcome := legacyExecutionAssessment(facts)
	if classification == runtimerecoveryassessment.Unknown {
		return snapshot, classification, nil
	}
	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil {
		return LegacyRecoverySnapshot{}, runtimerecoveryassessment.Unknown, err
	}
	identities := runtimeidentity.NewDurableStore(s)
	composer := runtimeexecutionevidence.NewComposer(domain, authority, identities)
	evidence := composer.Query(ctx, domain, scope.InstanceID, attempt.ID, attempt.Generation, question)
	if evidence.Consume(ctx).Kind() != expectedOutcome {
		return LegacyRecoverySnapshot{}, runtimerecoveryassessment.Unknown, nil
	}
	current, err := read()
	if err != nil {
		return LegacyRecoverySnapshot{}, runtimerecoveryassessment.Unknown, err
	}
	if !reflect.DeepEqual(snapshot, current) {
		return LegacyRecoverySnapshot{}, runtimerecoveryassessment.Unknown, nil
	}
	return snapshot, classification, nil
}

func classifyLegacyRecovery(snapshot LegacyRecoverySnapshot) runtimerecoveryassessment.Classification {
	// Resuming a claim needs separately pinned Recovery provenance, even
	// when a release record is present in the detached history.
	if len(snapshot.Claims) != 0 || !legacyOwnerFactsCoherent(snapshot) {
		return runtimerecoveryassessment.Unknown
	}
	var pending []RuntimeCommand
	for _, command := range snapshot.Commands {
		if command.Outcome == "" {
			pending = append(pending, command)
		}
	}
	attempts := snapshot.Aggregate.Attempts
	last := len(attempts) - 1
	if last < 0 || attempts[last].TerminalBasis != "" {
		if len(pending) == 0 {
			return runtimerecoveryassessment.Clean
		}
		if len(pending) == 1 && pending[0].Operation == "start" && pending[0].StartAttempt == "" {
			return runtimerecoveryassessment.CommandOnly
		}
		return runtimerecoveryassessment.Unknown
	}
	active := attempts[last]
	if active.Generation != "" || snapshot.Attempts[last].Ready ||
		(active.Phase != runtimeidentity.AttemptPhaseClaimed &&
			(active.Phase != runtimeidentity.AttemptPhaseStopping || active.StopClaimedFrom != runtimeidentity.AttemptPhaseClaimed)) {
		return runtimerecoveryassessment.Unknown
	}
	var start, stop *RuntimeCommand
	for i := range pending {
		command := &pending[i]
		switch {
		case command.Operation == "start" && command.StartAttempt == active.ID && command.VersionID == active.VersionID && start == nil:
			start = command
		case command.Operation == "stop" && command.ExpectedAttempt == active.ID && stop == nil:
			stop = command
		default:
			return runtimerecoveryassessment.Unknown
		}
	}
	if start == nil || (stop != nil && stop.Generation != start.Generation) {
		return runtimerecoveryassessment.Unknown
	}
	return runtimerecoveryassessment.UnboundAttempt
}

func legacyOwnerFactsCoherent(snapshot LegacyRecoverySnapshot) bool {
	attempts := snapshot.Aggregate.Attempts
	if len(snapshot.Attempts) != len(attempts) {
		return false
	}
	actual := runtimeidentity.ActualStateStopped
	for i, attempt := range attempts {
		detail := snapshot.Attempts[i]
		if detail.ID != attempt.ID || detail.Ordinal != i+1 {
			return false
		}
		switch attempt.TerminalBasis {
		case "":
			return i == len(attempts)-1 && legacyActiveStateMatches(snapshot.Aggregate, attempt)
		case runtimeidentity.TerminalCompletionOwnerShutdownCompleted:
			if attempt.Phase != runtimeidentity.AttemptPhaseStopped || attempt.Generation == "" {
				return false
			}
			actual = runtimeidentity.ActualStateStopped
		case runtimeidentity.TerminalCompletionRecoveryReconciled:
			if snapshot.nativeInventory == ([32]byte{}) || attempt.Phase != runtimeidentity.AttemptPhaseFailed {
				return false
			}
			actual = runtimeidentity.ActualStateFailed
		case runtimeidentity.TerminalCompletionNoHostProduced:
			if detail.Ready {
				return false
			}
			switch attempt.Phase {
			case runtimeidentity.AttemptPhaseStopped:
				actual = runtimeidentity.ActualStateStopped
			case runtimeidentity.AttemptPhaseFailed:
				actual = runtimeidentity.ActualStateFailed
			default:
				return false
			}
		default:
			return false
		}
	}
	return snapshot.Aggregate.Desired == runtimeidentity.DesiredStateStopped && snapshot.Aggregate.Actual == actual
}

func legacyActiveStateMatches(aggregate runtimeidentity.StoredAggregate, attempt runtimeidentity.StoredAttempt) bool {
	switch attempt.Phase {
	case runtimeidentity.AttemptPhaseClaimed, runtimeidentity.AttemptPhaseLaunching:
		return aggregate.Actual == runtimeidentity.ActualStateClaimed && aggregate.Desired == runtimeidentity.DesiredStateStarted
	case runtimeidentity.AttemptPhaseRunning:
		return aggregate.Actual == runtimeidentity.ActualStateRunning && aggregate.Desired == runtimeidentity.DesiredStateStarted
	case runtimeidentity.AttemptPhaseStopping:
		return aggregate.Desired == runtimeidentity.DesiredStateStopped &&
			(aggregate.Actual == runtimeidentity.ActualStateStopping || aggregate.Actual == runtimeidentity.ActualStateFailed)
	}
	return false
}

func legacyExecutionAssessment(snapshot LegacyRecoverySnapshot) (runtimeidentity.StoredAttempt, runtimerecoveryassessment.Classification,
	runtimeexecutionevidence.Question, runtimeexecutionevidence.OutcomeKind) {
	if attempt, ok := boundLegacyAttempt(snapshot); ok {
		classification := runtimerecoveryassessment.ExecutionTerminated
		if attempt.Phase == runtimeidentity.AttemptPhaseStopping {
			classification = runtimerecoveryassessment.ResourceAbsence
		}
		return attempt, classification, runtimeexecutionevidence.CoveredResourceAbsence, runtimeexecutionevidence.CoveredResourcesAbsent
	}
	if attempt, ok := legacyOwnerShutdown(snapshot); ok {
		return attempt, runtimerecoveryassessment.ShutdownCompleted, runtimeexecutionevidence.ShutdownCompletion, runtimeexecutionevidence.HostShutdownCompleted
	}
	return runtimeidentity.StoredAttempt{}, runtimerecoveryassessment.Unknown, 0, 0
}

func legacyOwnerShutdown(snapshot LegacyRecoverySnapshot) (runtimeidentity.StoredAttempt, bool) {
	var zero runtimeidentity.StoredAttempt
	attempts := snapshot.Aggregate.Attempts
	if len(snapshot.Claims) != 0 || len(attempts) == 0 {
		return zero, false
	}
	last := attempts[len(attempts)-1]
	if last.Phase != runtimeidentity.AttemptPhaseStopped || last.TerminalBasis != runtimeidentity.TerminalCompletionOwnerShutdownCompleted ||
		last.Generation == "" {
		return zero, false
	}
	pendingStop := false
	for _, command := range snapshot.Commands {
		if command.Outcome != "" {
			continue
		}
		if pendingStop || command.Operation != "stop" || command.ExpectedAttempt != last.ID ||
			(command.Generation != last.Generation && snapshot.nativeInventory == ([32]byte{})) {
			return zero, false
		}
		pendingStop = true
	}
	return last, pendingStop
}

func boundLegacyAttempt(snapshot LegacyRecoverySnapshot) (runtimeidentity.StoredAttempt, bool) {
	var zero runtimeidentity.StoredAttempt
	attempts := snapshot.Aggregate.Attempts
	if len(snapshot.Claims) != 0 || len(attempts) == 0 {
		return zero, false
	}
	active := attempts[len(attempts)-1]
	if active.TerminalBasis != "" || active.Generation == "" {
		return zero, false
	}
	origin := active.Phase
	if origin == runtimeidentity.AttemptPhaseStopping {
		origin = active.StopClaimedFrom
	}
	ready := snapshot.Attempts[len(attempts)-1].Ready
	switch origin {
	case runtimeidentity.AttemptPhaseClaimed, runtimeidentity.AttemptPhaseLaunching:
		if ready {
			return zero, false
		}
	case runtimeidentity.AttemptPhaseRunning:
		if !ready {
			return zero, false
		}
	default:
		return zero, false
	}
	hasStart, pendingStop := false, false
	for _, command := range snapshot.Commands {
		if command.Operation == "start" && command.StartAttempt == active.ID {
			if hasStart || command.VersionID != active.VersionID || command.Generation != active.Generation ||
				(ready && command.Outcome != "" && (command.Outcome != "succeeded" || command.Attempt != active.ID)) ||
				(!ready && command.Outcome != "") {
				return zero, false
			}
			hasStart = true
			continue
		}
		if command.Outcome != "" {
			continue
		}
		if pendingStop || command.Operation != "stop" || command.ExpectedAttempt != active.ID || command.Generation != active.Generation {
			return zero, false
		}
		pendingStop = true
	}
	// Owner cleanup can reach Stopping without an unresolved Stop command.
	return active, hasStart
}
