package configurationstore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimerecoveryassessment"
)

type legacyReconciliationCut struct {
	claim     legacyClaimReceipt
	stage     string
	inventory [32]byte
}

func (s *Store) reconcileLegacyRecovery(ctx context.Context, scope RuntimeScope, permit legacyRecoveryPermit) error {
	_, err := s.reconcileLegacyRecoveryCuts(ctx, scope, permit)
	return err
}

func (s *Store) reconcileLegacyRecoveryCuts(ctx context.Context, scope RuntimeScope, permit legacyRecoveryPermit) (legacyReconciliationCut, error) {
	if permit.state == nil {
		return legacyReconciliationCut{}, ErrRuntimeBlocked
	}
	if permit.state.stage == "attempt_resolved" {
		return s.resolveLegacyClaimCommands(ctx, scope, permit,
			legacyReconciliationCut{claim: permit.state.claim, stage: permit.state.stage, inventory: permit.state.progress}, true)
	}
	attemptCut, err := s.resolveLegacyClaimAttempt(ctx, scope, permit)
	if err != nil {
		return legacyReconciliationCut{}, err
	}
	return s.resolveLegacyClaimCommands(ctx, scope, permit, attemptCut, false)
}

func (s *Store) resolveLegacyClaimAttempt(ctx context.Context, scope RuntimeScope, permit legacyRecoveryPermit) (legacyReconciliationCut, error) {
	var attemptCut legacyReconciliationCut
	err := s.useLegacyRecoveryPermit(ctx, scope, permit, func(tx *sql.Tx, claim legacyClaimReceipt) error {
		pin, progress, err := readPinnedLegacyReconciliation(repository{ctx: ctx, tx: tx}, permit.state, claim)
		if err != nil {
			return err
		}
		if len(progress) != 0 {
			return ErrRuntimeConflict
		}
		digest, err := legacyInventoryDigest(ctx, tx, scope.InstanceID)
		if err != nil {
			return err
		}
		if digest != pin.Inventory {
			return ErrRuntimeConflict
		}
		if err := revalidateLegacyReconciliationProjection(repository{ctx: ctx, tx: tx}, pin, false, false); err != nil {
			return err
		}
		rev, err := reconcilePinnedAttempt(repository{ctx: ctx, tx: tx}, pin)
		if err != nil {
			return err
		}
		attemptCut, err = advanceLegacyReconciliation(repository{ctx: ctx, tx: tx}, scope, claim, rev, "claimed", "attempt_resolved")
		return err
	})
	if err := s.confirmLegacyReconciliation(ctx, permit.state, attemptCut, err); err != nil {
		return legacyReconciliationCut{}, err
	}
	return attemptCut, nil
}

func (s *Store) resolveLegacyClaimCommands(ctx context.Context, scope RuntimeScope, permit legacyRecoveryPermit,
	attemptCut legacyReconciliationCut, resumed bool) (legacyReconciliationCut, error) {
	var commandCut legacyReconciliationCut
	work := func(tx *sql.Tx, claim legacyClaimReceipt) error {
		r := repository{ctx: ctx, tx: tx}
		pin, progress, err := readPinnedLegacyReconciliation(r, permit.state, claim)
		if err != nil {
			return err
		}
		digest, err := legacyInventoryDigest(ctx, tx, scope.InstanceID)
		if err != nil {
			return err
		}
		if digest != attemptCut.inventory || !bytes.Equal(progress, digest[:]) {
			return ErrRuntimeConflict
		}
		if err := revalidateLegacyReconciliationProjection(r, pin, true, false); err != nil {
			return err
		}
		if err := reconcilePinnedCommands(r, pin, claim.ID); err != nil {
			return err
		}
		commandCut, err = advanceLegacyReconciliation(r, scope, claim, claim.InstanceRevision, "attempt_resolved", "commands_resolved")
		return err
	}
	var err error
	if resumed {
		err = s.useLegacyRecoveryPermit(ctx, scope, permit, work)
	} else {
		err = s.runLegacyRecoveryCut(ctx, permit.state, attemptCut.claim, attemptCut.stage, work)
	}
	if err := s.confirmLegacyReconciliation(ctx, permit.state, commandCut, err); err != nil {
		return legacyReconciliationCut{}, err
	}
	return commandCut, nil
}

func readPinnedLegacyReconciliation(r repository, state *legacyRecoveryPermitState, claim legacyClaimReceipt) (legacyClaimAssessment, []byte, error) {
	var pin legacyClaimAssessment
	var encoded, progress []byte
	var creation runtimeidentity.ExecutionGeneration
	err := r.tx.QueryRowContext(r.ctx, `SELECT assessment, progress_inventory, creation_generation
		FROM runtime_recovery_claims WHERE instance_id=? AND id=?`, state.scope.InstanceID, claim.ID).Scan(&encoded, &progress, &creation)
	if err != nil {
		return pin, nil, err
	}
	if sha256.Sum256(encoded) != claim.AssessmentHash {
		return pin, nil, ErrRuntimeConflict
	}
	if err := json.Unmarshal(encoded, &pin); err != nil {
		return pin, nil, err
	}
	if (pin.Format != 1 && pin.Format != 2) || pin.Scope != state.scope || pin.Storage != state.storage ||
		pin.Aggregate.ID != state.scope.InstanceID {
		return pin, nil, ErrRuntimeConflict
	}
	if err := verifyPinnedRecoveryProvenance(r, pin, ""); err != nil {
		return pin, nil, err
	}
	history, err := readLegacyTakeovers(r, state.scope, claim.ID)
	if err != nil {
		return pin, nil, err
	}
	// The initial issuer receipt remains the reference for local use across
	// both progression revisions.
	cuts := runtimeidentity.Revision(0)
	if state.stage == "attempt_resolved" || state.stage == "commands_resolved" {
		projected, err := projectedLegacyAttempt(pin)
		if err != nil {
			return pin, nil, err
		}
		if projected.Revision != state.claim.InstanceRevision {
			return pin, nil, ErrRuntimeConflict
		}
		cuts = legacyClosureCount(state.stage)
	} else if pin.Aggregate.Revision != state.claim.InstanceRevision {
		return pin, nil, ErrRuntimeConflict
	}
	if !validLegacyTakeoverChainAtStage(creation, state.claim, history, cuts) {
		return pin, nil, ErrRuntimeConflict
	}
	return pin, progress, nil
}

func reconcilePinnedAttempt(r repository, pin legacyClaimAssessment) (runtimeidentity.Revision, error) {
	before := pin.Aggregate
	after, err := projectedLegacyAttempt(pin)
	if err != nil {
		return 0, err
	}
	if after.Revision == before.Revision {
		return after.Revision, nil
	}
	if err := r.saveRuntimeAttempts(before, after); err != nil {
		return 0, err
	}
	result, err := r.tx.ExecContext(r.ctx, `UPDATE runtime_instances SET desired=?, actual=?, revision=? WHERE id=? AND revision=?`,
		after.Desired, after.Actual, key(uint64(after.Revision)), before.ID, key(uint64(before.Revision)))
	return after.Revision, requireRow(result, err, ErrRuntimeConflict)
}

func projectedLegacyAttempt(pin legacyClaimAssessment) (runtimeidentity.StoredAggregate, error) {
	before := pin.Aggregate
	switch pin.Classification {
	case runtimerecoveryassessment.CommandOnly, runtimerecoveryassessment.ShutdownCompleted:
		return before, nil
	case runtimerecoveryassessment.UnboundAttempt, runtimerecoveryassessment.ExecutionTerminated, runtimerecoveryassessment.ResourceAbsence:
	default:
		return runtimeidentity.StoredAggregate{}, ErrRuntimeBlocked
	}
	if len(before.Attempts) == 0 || before.Revision == ^runtimeidentity.Revision(0) ||
		before.Attempts[len(before.Attempts)-1].TerminalBasis != "" {
		return runtimeidentity.StoredAggregate{}, ErrRuntimeConflict
	}
	after := before
	after.Attempts = append([]runtimeidentity.StoredAttempt(nil), before.Attempts...)
	latest := &after.Attempts[len(after.Attempts)-1]
	latest.Phase = runtimeidentity.AttemptPhaseFailed
	latest.TerminalBasis = runtimeidentity.TerminalCompletionRecoveryReconciled
	after.Desired, after.Actual = runtimeidentity.DesiredStateStopped, runtimeidentity.ActualStateFailed
	after.Revision++
	return after, nil
}

func reconcilePinnedCommands(r repository, pin legacyClaimAssessment, claimID string) error {
	for _, command := range pin.Commands {
		if command.Outcome != "" {
			continue
		}
		live, err := r.readRuntimeCommand(pin.Scope.InstanceID, command.Operation, command.Key)
		if err != nil {
			return err
		}
		if live != command {
			return ErrRuntimeConflict
		}
		resultCommand, err := projectedLegacyCommand(pin, command)
		if err != nil {
			return err
		}
		result, err := r.tx.ExecContext(r.ctx, `UPDATE runtime_commands
			SET outcome=?, outcome_reason=?, outcome_attempt=NULLIF(?, '')
			WHERE instance_id=? AND operation=? AND command_key=? AND outcome IS NULL`,
			resultCommand.Outcome, resultCommand.Reason, resultCommand.Attempt, pin.Scope.InstanceID, command.Operation, command.Key)
		if err := requireRow(result, err, ErrRuntimeConflict); err != nil {
			return err
		}
		if pin.Format == 2 {
			_, err := r.tx.ExecContext(r.ctx, `INSERT INTO runtime_v4_recovered_results
				VALUES (?, ?, ?, ?)`, pin.Scope.InstanceID, command.Operation, command.Key, claimID)
			if err != nil {
				return err
			}
		}
	}
	var pending bool
	err := r.tx.QueryRowContext(r.ctx, `SELECT EXISTS (SELECT 1 FROM runtime_commands
		WHERE instance_id=? AND outcome IS NULL)`, pin.Scope.InstanceID).Scan(&pending)
	if err == nil && pending {
		return ErrRuntimeConflict
	}
	return err
}

func (r repository) checkNativeRecoveredCommands(pin legacyClaimAssessment, claimID string) error {
	if pin.Format != 2 {
		return nil
	}
	expected := 0
	for _, command := range pin.Commands {
		if command.Outcome != "" {
			continue
		}
		expected++
		var exact bool
		err := r.tx.QueryRowContext(r.ctx, `SELECT EXISTS (SELECT 1 FROM runtime_v4_recovered_results
			WHERE instance_id=? AND operation=? AND command_key=? AND claim_id=?)`,
			pin.Scope.InstanceID, command.Operation, command.Key, claimID).Scan(&exact)
		if err != nil {
			return err
		}
		if !exact {
			return ErrRuntimeConflict
		}
	}
	var count int
	err := r.tx.QueryRowContext(r.ctx, "SELECT count(*) FROM runtime_v4_recovered_results WHERE instance_id=? AND claim_id=?",
		pin.Scope.InstanceID, claimID).Scan(&count)
	if err == nil && count != expected {
		return ErrRuntimeConflict
	}
	return err
}

func projectedLegacyCommand(pin legacyClaimAssessment, command RuntimeCommand) (RuntimeCommand, error) {
	if command.Outcome != "" {
		return command, nil
	}
	command.Outcome, command.Reason = "failed", "interrupted_recovered"
	command.Attempt = command.StartAttempt
	if command.Operation == "stop" {
		command.Attempt = command.ExpectedAttempt
	}
	switch pin.Classification {
	case runtimerecoveryassessment.CommandOnly:
		command.Reason = "recovered_no_mutation"
	case runtimerecoveryassessment.UnboundAttempt:
		command.Reason = "recovered_before_preparation"
	case runtimerecoveryassessment.ShutdownCompleted:
		command.Outcome, command.Reason = "satisfied", "recovered_already_stopped"
	case runtimerecoveryassessment.ExecutionTerminated, runtimerecoveryassessment.ResourceAbsence:
	default:
		return RuntimeCommand{}, ErrRuntimeBlocked
	}
	return command, nil
}

func legacyClosureCount(stage string) runtimeidentity.Revision {
	switch stage {
	case "attempt_resolved":
		return 1
	case "commands_resolved":
		return 2
	case "released":
		return 3
	default:
		return 0
	}
}

func advanceLegacyReconciliation(r repository, scope RuntimeScope, prior legacyClaimReceipt, instanceRevision runtimeidentity.Revision,
	from, to string) (legacyReconciliationCut, error) {
	var zero legacyReconciliationCut
	if prior.Revision == ^runtimeidentity.Revision(0) {
		return zero, ErrRuntimeConflict
	}
	inventory, err := legacyInventoryDigest(r.ctx, r.tx, scope.InstanceID)
	if err != nil {
		return zero, err
	}
	next := prior
	next.Revision++
	next.InstanceRevision = instanceRevision
	result, err := r.tx.ExecContext(r.ctx, `UPDATE runtime_recovery_claims
		SET stage=?, revision=?, instance_revision=?, progress_inventory=?
		WHERE instance_id=? AND id=? AND stage=? AND revision=? AND issuer_generation=? AND issuer_incarnation=?`,
		to, key(uint64(next.Revision)), key(uint64(instanceRevision)), inventory[:], scope.InstanceID,
		prior.ID, from, key(uint64(prior.Revision)), prior.IssuerGeneration, prior.Incarnation)
	if err := requireRow(result, err, ErrRuntimeConflict); err != nil {
		return zero, err
	}
	return legacyReconciliationCut{claim: next, stage: to, inventory: inventory}, nil
}

func (s *Store) confirmLegacyReconciliation(ctx context.Context, state *legacyRecoveryPermitState, cut legacyReconciliationCut, publicationErr error) error {
	if cut.claim.ID == "" {
		if publicationErr != nil {
			return publicationErr
		}
		return ErrRuntimeConflict
	}
	readCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	err := inTransaction(readCtx, s, func(tx *sql.Tx) error {
		if err := checkOperationalStorageIdentity(s.file, state.path, state.config, state.storage); err != nil {
			return err
		}
		var assessment []byte
		err := tx.QueryRowContext(readCtx, `SELECT assessment FROM runtime_recovery_claims
			WHERE instance_id=? AND id=? AND stage=? AND revision=? AND instance_revision=? AND issuer_generation=?
			AND issuer_incarnation=? AND progress_inventory=?`,
			state.scope.InstanceID, cut.claim.ID, cut.stage, key(uint64(cut.claim.Revision)), key(uint64(cut.claim.InstanceRevision)),
			cut.claim.IssuerGeneration, cut.claim.Incarnation, cut.inventory[:]).Scan(&assessment)
		if err != nil {
			return err
		}
		digest, err := legacyInventoryDigest(readCtx, tx, state.scope.InstanceID)
		if err == nil && (sha256.Sum256(assessment) != cut.claim.AssessmentHash || digest != cut.inventory) {
			return ErrRuntimeConflict
		}
		return err
	})
	if err != nil {
		return errors.Join(publicationErr, err)
	}
	if state.lifetime.Err() != nil || ctx.Err() != nil || !state.authority.MatchesOperationalDeployment(ctx, state.config) {
		return ErrRuntimeBlocked
	}
	return state.root.RevalidateCurrentObservation(state.current)
}

func revalidateLegacyReconciliationProjection(r repository, pin legacyClaimAssessment, attemptResolved, commandsResolved bool) error {
	original := LegacyRecoverySnapshot{Aggregate: pin.Aggregate, Attempts: pin.Attempts, Commands: pin.Commands,
		nativeInventory: pin.NativeInventory}
	if !legacyOwnerFactsCoherent(original) {
		return ErrRuntimeConflict
	}
	classification := classifyLegacyRecovery(original)
	if classification == runtimerecoveryassessment.Unknown {
		_, classification, _, _ = legacyExecutionAssessment(original)
	}
	if classification != pin.Classification {
		return ErrRuntimeConflict
	}
	expected := pin.Aggregate
	if attemptResolved {
		var err error
		expected, err = projectedLegacyAttempt(pin)
		if err != nil {
			return err
		}
	}
	observed, err := r.readRuntimeAggregate(pin.Scope.InstanceID)
	if err != nil {
		return err
	}
	attempts, err := listRows(r, "SELECT id, ordinal, ready FROM runtime_attempts WHERE instance_id=? ORDER BY ordinal",
		func(row scanner) (RecoveryAttemptDetail, error) {
			var attempt RecoveryAttemptDetail
			err := row.Scan(&attempt.ID, &attempt.Ordinal, &attempt.Ready)
			return attempt, err
		}, pin.Scope.InstanceID)
	if err != nil {
		return err
	}
	commands, err := listRows(r, runtimeCommandFacts+" WHERE instance_id=? ORDER BY operation, command_key",
		func(row scanner) (RuntimeCommand, error) { return scanRuntimeCommand(row, pin.Scope.InstanceID) }, pin.Scope.InstanceID)
	if err != nil {
		return err
	}
	expectedCommands := pin.Commands
	if commandsResolved {
		expectedCommands = append([]RuntimeCommand(nil), pin.Commands...)
		for i, command := range expectedCommands {
			expectedCommands[i], err = projectedLegacyCommand(pin, command)
			if err != nil {
				return err
			}
		}
	}
	if !reflect.DeepEqual(expected, observed) || !reflect.DeepEqual(pin.Attempts, attempts) || !reflect.DeepEqual(expectedCommands, commands) {
		return ErrRuntimeConflict
	}
	producers, err := coherentLegacyGenerations(r.ctx, r.tx, pin.Scope)
	if err != nil {
		return err
	}
	if !slices.Equal(producers, pin.Producers) {
		return ErrRuntimeConflict
	}
	return nil
}
