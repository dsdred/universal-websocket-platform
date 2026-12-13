package configurationstore

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"

	"github.com/dsdred/universal-websocket-platform/internal/configuration"
	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

var (
	ErrRuntimeScope    = errors.New("Runtime scope unavailable")
	ErrRuntimeVersion  = errors.New("Runtime version is not Published")
	ErrRuntimeConflict = errors.New("Runtime command conflicts with current facts")
	ErrRuntimeBlocked  = errors.New("Runtime admission is blocked")
)

type RuntimeScope struct {
	WorkspaceID, ConfigurationID uint64
	InstanceID                   runtimeconfigload.RuntimeInstanceID
}

type RuntimeCommandRequest struct {
	Scope           RuntimeScope
	Key             string
	VersionID       uint64
	ExpectedAttempt runtimeconfigload.LaunchAttemptID
	Generation      runtimeidentity.ExecutionGeneration
}

type RuntimeCommand struct {
	InstanceID      runtimeconfigload.RuntimeInstanceID
	Operation       string
	Key             string
	Generation      runtimeidentity.ExecutionGeneration
	VersionID       uint64
	ExpectedAttempt runtimeconfigload.LaunchAttemptID
	StartAttempt    runtimeconfigload.LaunchAttemptID
	Outcome         string
	Reason          string
	Attempt         runtimeconfigload.LaunchAttemptID
	NewClaim        bool
	localPending    bool
	permit          *RuntimeCommandPermit
}

// RuntimeCommandPermit is live only in the Store that committed the claim.
// Observation and replay cannot construct it.
type RuntimeCommandPermit struct {
	store             *Store
	identity          runtimeCommandIdentity
	request           RuntimeCommandRequest
	nativeIncarnation string
}

type runtimeCommandIdentity struct {
	instance       runtimeconfigload.RuntimeInstanceID
	operation, key string
}

// ExecutionPermit returns a live capability only for a newly committed claim.
func (r RuntimeCommand) ExecutionPermit() *RuntimeCommandPermit { return r.permit }

// Pending reports an exact command observed with local execution authority.
func (r RuntimeCommand) Pending() bool { return r.NewClaim || r.localPending }

type RuntimeCommandResult struct {
	Outcome string
	Reason  string
	Attempt runtimeconfigload.LaunchAttemptID
}

func (r RuntimeCommandRequest) operation() (string, bool) {
	if r.Scope.WorkspaceID == 0 || r.Scope.ConfigurationID == 0 || !validCommandKey(r.Key) ||
		len(r.Generation) > 64 || len(r.Scope.InstanceID) > 64 {
		return "", false
	}
	if r.VersionID != 0 && r.ExpectedAttempt == "" {
		return "start", true
	}
	if r.VersionID == 0 && r.Scope.InstanceID != "" && r.ExpectedAttempt != "" && len(r.ExpectedAttempt) <= 64 {
		return "stop", true
	}
	return "", false
}

func validCommandKey(value string) bool {
	if len(value) == 0 || len(value) > 128 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// ClaimRuntimeCommand admits one authorized command using the database's
// transaction boundary. Only a confirmed commit returns NewClaim.
func (s *Store) ClaimRuntimeCommand(ctx context.Context, request RuntimeCommandRequest, inspect ...func(configurationversion.ConfigurationVersion) error) (RuntimeCommand, error) {
	s.runtimeCommandMu.Lock()
	defer s.runtimeCommandMu.Unlock()
	if owner := s.nativeRuntime.Load(); owner != nil {
		return owner.claimCommand(ctx, request, inspect...)
	}
	operation, valid := request.operation()
	if !valid {
		return RuntimeCommand{}, ErrRuntimeScope
	}
	command, err := execute(ctx, s, func(repos repositories) (RuntimeCommand, error) {
		r := repos.configurations.repository
		schemaVersion, err := readSchemaVersion(r.ctx, r.tx)
		if err != nil {
			return RuntimeCommand{}, err
		}
		if schemaVersion != runtimeSchemaVersion {
			return RuntimeCommand{}, ErrRuntimeBlocked
		}
		instance, err := r.resolveRuntimeScope(request.Scope)
		if err != nil {
			return RuntimeCommand{}, err
		}
		if instance != "" {
			command, err := r.readRuntimeCommand(instance, operation, request.Key)
			if err == nil {
				if command.VersionID != request.VersionID || command.ExpectedAttempt != request.ExpectedAttempt {
					return RuntimeCommand{}, ErrRuntimeConflict
				}
				s.observeRuntimeCommand(&command)
				return command, nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return RuntimeCommand{}, err
			}
		}

		if request.Generation == "" {
			return RuntimeCommand{}, ErrRuntimeBlocked
		}
		if operation == "start" {
			if err := r.checkRuntimeVersion(request.Scope.ConfigurationID, request.VersionID); err != nil {
				return RuntimeCommand{}, err
			}
			if len(inspect) == 1 {
				version, err := repos.versions.Get(request.VersionID)
				if err != nil {
					return RuntimeCommand{}, err
				}
				if err := inspect[0](version); err != nil {
					return RuntimeCommand{}, err
				}
			}
		}
		if instance == "" {
			instance = runtimeconfigload.RuntimeInstanceID(rand.Text())
			_, err = r.tx.ExecContext(ctx, `INSERT INTO runtime_instances VALUES (?, ?, ?, 'stopped', 'stopped')`,
				instance, key(request.Scope.ConfigurationID), key(1))
			if err != nil {
				return RuntimeCommand{}, err
			}
		} else if err := r.checkRuntimeAdmission(instance, request, operation, s.hasLiveRuntimeStart(instance)); err != nil {
			return RuntimeCommand{}, err
		}

		var version any
		var attempt any
		if operation == "start" {
			version = key(request.VersionID)
		} else {
			attempt = request.ExpectedAttempt
		}
		_, err = r.tx.ExecContext(ctx, `INSERT INTO runtime_commands
			(instance_id, operation, command_key, claim_generation, start_version, expected_attempt)
			VALUES (?, ?, ?, ?, ?, ?)`, instance, operation, request.Key, request.Generation, version, attempt)
		if err != nil {
			return RuntimeCommand{}, err
		}
		return RuntimeCommand{InstanceID: instance, Operation: operation, Key: request.Key,
			Generation: request.Generation, VersionID: request.VersionID, ExpectedAttempt: request.ExpectedAttempt,
			NewClaim: true}, nil
	})
	if err != nil || !command.NewClaim {
		return command, err
	}
	return s.publishRuntimePermit(request, command, ""), nil
}

// publishRuntimePermit is called only with runtimeCommandMu held and after
// proof of the exact newly committed command.
func (s *Store) publishRuntimePermit(request RuntimeCommandRequest, command RuntimeCommand, nativeIncarnation string) RuntimeCommand {
	if s.runtimePermits == nil {
		s.runtimePermits = make(map[runtimeCommandIdentity]*RuntimeCommandPermit)
	}
	request.Scope.InstanceID = command.InstanceID
	identity := runtimeCommandIdentity{instance: command.InstanceID, operation: command.Operation, key: command.Key}
	permit := &RuntimeCommandPermit{store: s, identity: identity, request: request, nativeIncarnation: nativeIncarnation}
	s.runtimePermits[identity], command.permit = permit, permit
	return command
}

func (s *Store) hasLiveRuntimeStart(instance runtimeconfigload.RuntimeInstanceID) bool {
	for identity := range s.runtimePermits {
		if identity.instance == instance && identity.operation == "start" {
			return true
		}
	}
	return false
}

// ReleaseRuntimeCommandPermit removes any remaining authority from a command
// stack that returned without a known terminal result. The durable claim stays.
func (s *Store) ReleaseRuntimeCommandPermit(permit *RuntimeCommandPermit) {
	s.runtimeCommandMu.Lock()
	defer s.runtimeCommandMu.Unlock()
	if permit != nil && permit.store == s && s.runtimePermits[permit.identity] == permit {
		delete(s.runtimePermits, permit.identity)
	}
}

func (r repository) resolveRuntimeScope(scope RuntimeScope) (runtimeconfigload.RuntimeInstanceID, error) {
	version, err := readSchemaVersion(r.ctx, r.tx)
	if err != nil {
		return "", err
	}
	if version != runtimeSchemaVersion && version != recoverySchemaVersion {
		return "", ErrRuntimeBlocked
	}
	var instance runtimeconfigload.RuntimeInstanceID
	err = r.tx.QueryRowContext(r.ctx, `SELECT coalesce(i.id, '')
		FROM configurations c LEFT JOIN runtime_instances i ON i.configuration_id=c.id
		WHERE c.workspace_id=? AND c.id=?`, key(scope.WorkspaceID), key(scope.ConfigurationID)).Scan(&instance)
	if errors.Is(err, sql.ErrNoRows) || err == nil && scope.InstanceID != "" && instance != scope.InstanceID {
		return "", ErrRuntimeScope
	}
	return instance, err
}

func (r repository) checkRuntimeVersion(configurationID, versionID uint64) error {
	var state string
	err := r.tx.QueryRowContext(r.ctx, `SELECT state FROM versions WHERE configuration_id=? AND id=?`,
		key(configurationID), key(versionID)).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrRuntimeScope
	}
	if err == nil && state != "Published" {
		return ErrRuntimeVersion
	}
	return err
}

const staleRuntimeFacts = `EXISTS(SELECT 1 FROM runtime_commands
	WHERE instance_id=?1 AND outcome IS NULL AND claim_generation<>?2)
	OR EXISTS(SELECT 1 FROM runtime_attempts WHERE instance_id=?1 AND terminal_basis IS NULL AND (
		execution_generation<>?2 OR (execution_generation IS NULL AND NOT EXISTS (
			SELECT 1 FROM runtime_commands WHERE instance_id=?1 AND operation='start'
			AND outcome IS NULL AND claim_generation=?2 AND start_attempt=runtime_attempts.id))))`

func (r repository) checkRuntimeAdmission(instance runtimeconfigload.RuntimeInstanceID, request RuntimeCommandRequest, operation string, liveStart bool) error {
	var stale, pendingSame, active, pendingStart, activeReady bool
	var latestAttempt string
	err := r.tx.QueryRowContext(r.ctx, `SELECT `+staleRuntimeFacts+`,
		EXISTS(SELECT 1 FROM runtime_commands WHERE instance_id=?1 AND outcome IS NULL AND (?3='start' OR operation='stop')),
		EXISTS(SELECT 1 FROM runtime_attempts WHERE instance_id=?1 AND terminal_basis IS NULL),
		EXISTS(SELECT 1 FROM runtime_commands WHERE instance_id=?1 AND operation='start' AND outcome IS NULL),
		EXISTS(SELECT 1 FROM runtime_attempts WHERE instance_id=?1 AND terminal_basis IS NULL AND ready=1 AND execution_generation=?2),
		coalesce((SELECT id FROM runtime_attempts WHERE instance_id=?1 ORDER BY ordinal DESC LIMIT 1), '')`,
		instance, request.Generation, operation).Scan(&stale, &pendingSame, &active, &pendingStart, &activeReady, &latestAttempt)
	if err != nil {
		return err
	}
	// Loss of Start's result permit cannot revoke cleanup of the exact Ready
	// attempt in this execution generation.
	if stale || operation == "stop" && pendingStart && !liveStart && !activeReady {
		return ErrRuntimeBlocked
	}
	if operation == "stop" && pendingStart && !active {
		return ErrRuntimeConflict
	}
	if pendingSame || operation == "start" && active || operation == "stop" && string(request.ExpectedAttempt) != latestAttempt {
		return ErrRuntimeConflict
	}
	return nil
}

// RuntimeCommand reads the exact command without provisioning any identity.
func (s *Store) RuntimeCommand(ctx context.Context, scope RuntimeScope, operation, key string) (RuntimeCommand, error) {
	s.runtimeCommandMu.Lock()
	defer s.runtimeCommandMu.Unlock()
	return execute(ctx, s, func(repos repositories) (RuntimeCommand, error) {
		r := repos.configurations.repository
		instance, err := r.resolveRuntimeScope(scope)
		if err != nil {
			return RuntimeCommand{}, err
		}
		if instance == "" {
			return RuntimeCommand{}, ErrRuntimeScope
		}
		result, err := r.readRuntimeCommand(instance, operation, key)
		if errors.Is(err, sql.ErrNoRows) {
			return RuntimeCommand{}, ErrRuntimeScope
		}
		s.observeRuntimeCommand(&result)
		return result, err
	})
}

const runtimeCommandFacts = `SELECT operation, command_key, claim_generation, start_version,
	coalesce(expected_attempt, ''), coalesce(start_attempt, ''),
	coalesce(outcome, ''), coalesce(outcome_reason, ''), coalesce(outcome_attempt, '') FROM runtime_commands`

func (r repository) readRuntimeCommand(instance runtimeconfigload.RuntimeInstanceID, operation, commandKey string) (RuntimeCommand, error) {
	row := r.tx.QueryRowContext(r.ctx, runtimeCommandFacts+" WHERE instance_id=? AND operation=? AND command_key=?", instance, operation, commandKey)
	return scanRuntimeCommand(row, instance)
}

func scanRuntimeCommand(row scanner, instance runtimeconfigload.RuntimeInstanceID) (RuntimeCommand, error) {
	result := RuntimeCommand{InstanceID: instance}
	var version []byte
	err := row.Scan(&result.Operation, &result.Key, &result.Generation, &version, &result.ExpectedAttempt, &result.StartAttempt, &result.Outcome, &result.Reason, &result.Attempt)
	if err == nil && version != nil {
		result.VersionID, err = decodeKey(version)
	}
	return result, err
}

func (r repository) guardRuntimeConfigurationDelete(id uint64) error {
	version, err := readSchemaVersion(r.ctx, r.tx)
	if err != nil || (version != runtimeSchemaVersion && version != recoverySchemaVersion) {
		return err
	}
	var assigned bool
	err = r.tx.QueryRowContext(r.ctx, "SELECT EXISTS(SELECT 1 FROM runtime_instances WHERE configuration_id=?)", key(id)).Scan(&assigned)
	if err == nil && assigned {
		return configuration.ErrRuntimeInstanceAssigned
	}
	return err
}

// CompleteRuntimeCommand publishes an allowlisted result for the process that
// won the durable claim. An already committed result is immutable.
func (s *Store) CompleteRuntimeCommand(ctx context.Context, permit *RuntimeCommandPermit, outcome RuntimeCommandResult) (RuntimeCommand, error) {
	s.runtimeCommandMu.Lock()
	defer s.runtimeCommandMu.Unlock()
	if permit == nil || permit.store != s || s.runtimePermits[permit.identity] != permit {
		return RuntimeCommand{}, ErrRuntimeBlocked
	}
	request := permit.request
	operation, valid := request.operation()
	if !valid || !outcome.valid() || (operation == "stop" && outcome.Attempt != "" && outcome.Attempt != request.ExpectedAttempt) {
		return RuntimeCommand{}, ErrRuntimeScope
	}
	owner := s.nativeRuntime.Load()
	if permit.nativeIncarnation != "" {
		if owner == nil || !owner.authority.MatchesOperationalDeployment(ctx, owner.config) {
			return RuntimeCommand{}, ErrRuntimeBlocked
		}
	}
	var attempted bool
	completed, err := execute(ctx, s, func(repos repositories) (RuntimeCommand, error) {
		r := repos.configurations.repository
		instance, err := r.resolveRuntimeScope(request.Scope)
		if err != nil {
			return RuntimeCommand{}, err
		}
		if instance == "" {
			return RuntimeCommand{}, ErrRuntimeScope
		}
		if permit.nativeIncarnation != "" {
			if err := owner.checkStorageIdentity(); err != nil {
				return RuntimeCommand{}, err
			}
			if err := r.checkNativeOwnerState(instance, request.Generation); err != nil {
				return RuntimeCommand{}, err
			}
			var matched bool
			err := r.tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM runtime_v4_command_origins
				WHERE instance_id=? AND operation=? AND command_key=? AND issuer_generation=? AND issuer_incarnation=?)`,
				instance, operation, request.Key, request.Generation, permit.nativeIncarnation).Scan(&matched)
			if err != nil {
				return RuntimeCommand{}, err
			}
			if !matched {
				return RuntimeCommand{}, ErrRuntimeConflict
			}
			if err := owner.root.RevalidateCurrentObservation(owner.current); err != nil {
				return RuntimeCommand{}, err
			}
		}
		command, err := r.readRuntimeCommand(instance, operation, request.Key)
		if err != nil {
			return RuntimeCommand{}, err
		}
		if command.Generation != request.Generation || command.VersionID != request.VersionID || command.ExpectedAttempt != request.ExpectedAttempt {
			return RuntimeCommand{}, ErrRuntimeConflict
		}
		if command.Outcome != "" {
			if command.Outcome != outcome.Outcome || command.Reason != outcome.Reason || command.Attempt != outcome.Attempt {
				return RuntimeCommand{}, ErrRuntimeConflict
			}
			return command, nil
		}
		if operation == "start" && outcome.Attempt != "" && outcome.Attempt != command.StartAttempt {
			return RuntimeCommand{}, ErrRuntimeConflict
		}
		if err := r.validateRuntimeCommandCompletion(command, outcome); err != nil {
			return RuntimeCommand{}, err
		}
		result, err := r.tx.ExecContext(ctx, `UPDATE runtime_commands
			SET outcome=?, outcome_reason=NULLIF(?, ''), outcome_attempt=NULLIF(?, '')
			WHERE instance_id=? AND operation=? AND command_key=? AND outcome IS NULL`,
			outcome.Outcome, outcome.Reason, outcome.Attempt, instance, operation, request.Key)
		if err := requireRow(result, err, ErrRuntimeConflict); err != nil {
			return RuntimeCommand{}, err
		}
		if permit.nativeIncarnation != "" {
			_, err := r.tx.ExecContext(ctx, `INSERT INTO runtime_v4_command_results
				VALUES (?, ?, ?, ?, ?)`, instance, operation, request.Key, request.Generation, permit.nativeIncarnation)
			if err != nil {
				return RuntimeCommand{}, err
			}
			if err := r.updateNativeOwnerState(instance, request.Generation); err != nil {
				return RuntimeCommand{}, err
			}
			if err := owner.root.RevalidateCurrentObservation(owner.current); err != nil {
				return RuntimeCommand{}, err
			}
		}
		attempted = true
		command.Outcome, command.Reason, command.Attempt = outcome.Outcome, outcome.Reason, outcome.Attempt
		return command, nil
	})
	if permit.nativeIncarnation != "" && (err == nil || attempted) {
		confirmed, readErr := owner.confirmNativeCompletion(ctx, request, operation, permit.nativeIncarnation, outcome)
		if readErr != nil {
			return RuntimeCommand{}, errors.Join(err, readErr)
		}
		completed, err = confirmed, nil
	}
	if err == nil && permit.nativeIncarnation != "" {
		if !owner.authority.MatchesOperationalDeployment(ctx, owner.config) {
			return RuntimeCommand{}, ErrRuntimeBlocked
		}
		if err := owner.root.RevalidateCurrentObservation(owner.current); err != nil {
			return RuntimeCommand{}, err
		}
	}
	if err == nil {
		delete(s.runtimePermits, permit.identity)
	}
	return completed, err
}

func (r RuntimeCommandResult) valid() bool {
	switch r.Outcome {
	case "succeeded", "failed", "conflict", "stopped_before_running", "satisfied":
	default:
		return false
	}
	switch r.Reason {
	case "", "version_unavailable", "profile_unsupported", "compiler_rejected", "handler_unresolved",
		"tls_unavailable", "secret_unavailable", "port_in_use", "startup_failed", "stop_failed",
		"attempt_conflict", "listener_failed":
		return r.Attempt == "" || len(r.Attempt) <= 64 && validCommandKey(string(r.Attempt))
	default:
		return false
	}
}

// RuntimeIdentity resolves the exact scope without allocating identity.
func (s *Store) RuntimeIdentity(ctx context.Context, scope RuntimeScope) (runtimeconfigload.RuntimeInstanceID, error) {
	return execute(ctx, s, func(repos repositories) (runtimeconfigload.RuntimeInstanceID, error) {
		return repos.configurations.repository.resolveRuntimeScope(scope)
	})
}

func (r repository) validateRuntimeCommandCompletion(command RuntimeCommand, outcome RuntimeCommandResult) error {
	if outcome.Outcome != "succeeded" {
		return nil
	}
	if outcome.Attempt == "" {
		return ErrRuntimeConflict
	}
	var proved bool
	err := r.tx.QueryRowContext(r.ctx, `SELECT EXISTS(SELECT 1 FROM runtime_attempts
		WHERE instance_id=?1 AND id=?2 AND (
			(?3='start' AND ready=1 AND execution_generation=?4)
			OR (?3='stop' AND phase='stopped' AND terminal_basis IS NOT NULL)))`,
		command.InstanceID, outcome.Attempt, command.Operation, command.Generation).Scan(&proved)
	if err == nil && !proved {
		return ErrRuntimeConflict
	}
	return err
}

// observeRuntimeCommand classifies a command while runtimeCommandMu still
// orders the durable read against completion and release of its local permit.
func (s *Store) observeRuntimeCommand(command *RuntimeCommand) {
	identity := runtimeCommandIdentity{instance: command.InstanceID, operation: command.Operation, key: command.Key}
	permit := s.runtimePermits[identity]
	command.localPending = command.Outcome == "" && permit != nil && permit.request.Generation == command.Generation
}

type lastRuntimeCommand struct {
	command RuntimeCommand
	found   bool
}

// LastRuntimeCommand reads the latest admitted command in this exact scope.
func (s *Store) LastRuntimeCommand(ctx context.Context, scope RuntimeScope) (RuntimeCommand, bool, error) {
	s.runtimeCommandMu.Lock()
	defer s.runtimeCommandMu.Unlock()
	last, err := execute(ctx, s, func(repos repositories) (lastRuntimeCommand, error) {
		r := repos.configurations.repository
		instance, err := r.resolveRuntimeScope(scope)
		if err != nil || instance == "" {
			return lastRuntimeCommand{}, err
		}
		var operation, key string
		err = r.tx.QueryRowContext(ctx, `SELECT operation, command_key FROM runtime_commands
			WHERE instance_id=? ORDER BY rowid DESC LIMIT 1`, instance).Scan(&operation, &key)
		if errors.Is(err, sql.ErrNoRows) {
			return lastRuntimeCommand{}, nil
		}
		if err != nil {
			return lastRuntimeCommand{}, err
		}
		command, err := r.readRuntimeCommand(instance, operation, key)
		s.observeRuntimeCommand(&command)
		return lastRuntimeCommand{command: command, found: err == nil}, err
	})
	return last.command, last.found, err
}

// RuntimeCrashBarrier reports unresolved attempt or command ownership from
// an earlier process generation within the selected Instance.
func (s *Store) RuntimeCrashBarrier(ctx context.Context, scope RuntimeScope, current runtimeidentity.ExecutionGeneration) (bool, error) {
	return execute(ctx, s, func(repos repositories) (bool, error) {
		r := repos.configurations.repository
		instance, err := r.resolveRuntimeScope(scope)
		if err != nil || instance == "" {
			return false, err
		}
		var blocked bool
		err = r.tx.QueryRowContext(ctx, "SELECT "+staleRuntimeFacts, instance, current).Scan(&blocked)
		return blocked, err
	})
}
