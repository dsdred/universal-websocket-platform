package configurationstore

import (
	"testing"

	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimerecoveryassessment"
)

func TestClassifyLegacyRecoveryRemainsConservative(t *testing.T) {
	unbound := LegacyRecoverySnapshot{
		Aggregate: runtimeidentity.StoredAggregate{Actual: runtimeidentity.ActualStateClaimed, Desired: runtimeidentity.DesiredStateStarted, Attempts: []runtimeidentity.StoredAttempt{{
			ID: "attempt", VersionID: 1, Phase: runtimeidentity.AttemptPhaseClaimed,
		}}},
		Attempts: []RecoveryAttemptDetail{{ID: "attempt", Ordinal: 1}},
		Commands: []RuntimeCommand{{Operation: "start", StartAttempt: "attempt", VersionID: 1}},
	}
	unboundStopClaim := unbound
	unboundStopClaim.Commands = append(append([]RuntimeCommand(nil), unbound.Commands...),
		RuntimeCommand{Operation: "stop", ExpectedAttempt: "attempt"})
	commandAfterHistory := LegacyRecoverySnapshot{
		Aggregate: runtimeidentity.StoredAggregate{Desired: runtimeidentity.DesiredStateStopped, Actual: runtimeidentity.ActualStateStopped, Attempts: []runtimeidentity.StoredAttempt{{
			ID: "previous", VersionID: 1, Phase: runtimeidentity.AttemptPhaseStopped,
			TerminalBasis: runtimeidentity.TerminalCompletionNoHostProduced,
		}}},
		Attempts: []RecoveryAttemptDetail{{ID: "previous", Ordinal: 1}},
		Commands: []RuntimeCommand{{Operation: "start", StartAttempt: "previous", VersionID: 1, Outcome: "failed"},
			{Operation: "start", VersionID: 1}},
	}
	for _, tc := range []struct {
		name  string
		facts LegacyRecoverySnapshot
		want  runtimerecoveryassessment.Classification
	}{
		{"clean", LegacyRecoverySnapshot{Aggregate: runtimeidentity.StoredAggregate{Desired: runtimeidentity.DesiredStateStopped, Actual: runtimeidentity.ActualStateStopped}}, runtimerecoveryassessment.Clean},
		{"command only", LegacyRecoverySnapshot{Aggregate: runtimeidentity.StoredAggregate{Desired: runtimeidentity.DesiredStateStopped, Actual: runtimeidentity.ActualStateStopped}, Commands: []RuntimeCommand{{Operation: "start", VersionID: 1}}}, runtimerecoveryassessment.CommandOnly},
		{"unbound", unbound, runtimerecoveryassessment.UnboundAttempt},
		{"unbound with Stop command before Stop lifecycle cut", unboundStopClaim, runtimerecoveryassessment.UnboundAttempt},
		{"command only after a prior terminal attempt", commandAfterHistory, runtimerecoveryassessment.CommandOnly},
		{"contradictory desired state", LegacyRecoverySnapshot{Aggregate: runtimeidentity.StoredAggregate{Desired: runtimeidentity.DesiredStateStarted, Actual: runtimeidentity.ActualStateStopped}}, runtimerecoveryassessment.Unknown},
		{"incoherent running without active attempt", LegacyRecoverySnapshot{Aggregate: runtimeidentity.StoredAggregate{Actual: runtimeidentity.ActualStateRunning}}, runtimerecoveryassessment.Unknown},
		{"claim blocks clean", LegacyRecoverySnapshot{Aggregate: runtimeidentity.StoredAggregate{Desired: runtimeidentity.DesiredStateStopped, Actual: runtimeidentity.ActualStateStopped}, Claims: []RecoveryClaimHistory{{Stage: "claimed"}}}, runtimerecoveryassessment.Unknown},
		{"release record absent", LegacyRecoverySnapshot{Aggregate: runtimeidentity.StoredAggregate{Desired: runtimeidentity.DesiredStateStopped, Actual: runtimeidentity.ActualStateStopped}, Claims: []RecoveryClaimHistory{{Stage: "released"}}}, runtimerecoveryassessment.Unknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := classifyLegacyRecovery(tc.facts); got != tc.want {
				t.Fatalf("classification %v, want %v", got, tc.want)
			}
		})
	}
	commandAfterHistory.Aggregate.Attempts[0].Phase = runtimeidentity.AttemptPhaseFailed
	if got := classifyLegacyRecovery(commandAfterHistory); got != runtimerecoveryassessment.Unknown {
		t.Fatalf("mismatched latest terminal and aggregate: %v", got)
	}
	commandAfterHistory.Aggregate.Actual = runtimeidentity.ActualStateFailed
	commandAfterHistory.Aggregate.Attempts[0].TerminalBasis = runtimeidentity.TerminalCompletionOwnerShutdownCompleted
	commandAfterHistory.Aggregate.Attempts[0].Generation = "prior-process"
	if got := classifyLegacyRecovery(commandAfterHistory); got != runtimerecoveryassessment.Unknown {
		t.Fatalf("incoherent Owner shutdown on failed Attempt: %v", got)
	}
	unbound.Aggregate.Attempts[0].Generation = "prior-process"
	if got := classifyLegacyRecovery(unbound); got != runtimerecoveryassessment.Unknown {
		t.Fatalf("bound attempt classified without execution evidence: %v", got)
	}
}
