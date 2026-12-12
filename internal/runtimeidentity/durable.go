package runtimeidentity

import "github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"

// StoredAttempt is the resource-free representation owned by the durable adapter.
type StoredAttempt struct {
	ID                     runtimeconfigload.LaunchAttemptID
	VersionID              uint64
	Phase, StopClaimedFrom AttemptPhase
	Generation             ExecutionGeneration
	TerminalBasis          TerminalCompletionBasis
}

// StoredAggregate is a coherent, detached revision of an operational identity.
type StoredAggregate struct {
	ID                           runtimeconfigload.RuntimeInstanceID
	WorkspaceID, ConfigurationID uint64
	Revision                     Revision
	Desired                      DesiredState
	Actual                       ActualState
	Attempts                     []StoredAttempt
}

// DurableBackend supplies one transaction covering read, transition and commit.
type DurableBackend interface {
	ReadRuntimeAggregate(runtimeconfigload.RuntimeInstanceID) (StoredAggregate, error)
	UpdateRuntimeAggregate(runtimeconfigload.RuntimeInstanceID, func(*StoredAggregate) error) error
}

// DurableStore applies the existing DP-014 transition rules to transaction-local
// facts. It holds no live Host reference or in-memory replica.
type DurableStore struct {
	backend DurableBackend
}

func NewDurableStore(backend DurableBackend) *DurableStore {
	return &DurableStore{backend: backend}
}

func (d *DurableStore) ReadRuntimeInstance(id runtimeconfigload.RuntimeInstanceID) (RuntimeInstanceView, error) {
	return readDurable(d, id, func(s *Store) (RuntimeInstanceView, error) {
		return s.ReadRuntimeInstance(id)
	})
}

func (d *DurableStore) ReadLaunchAttemptHistory(id runtimeconfigload.RuntimeInstanceID) ([]LaunchAttemptRecord, error) {
	return readDurable(d, id, func(s *Store) ([]LaunchAttemptRecord, error) {
		return s.ReadLaunchAttemptHistory(id)
	})
}

func readDurable[T any](d *DurableStore, id runtimeconfigload.RuntimeInstanceID, read func(*Store) (T, error)) (T, error) {
	var zero T
	aggregate, err := d.backend.ReadRuntimeAggregate(id)
	if err != nil {
		return zero, err
	}
	s, err := aggregate.restore(id)
	if err != nil {
		return zero, err
	}
	return read(s)
}

func (d *DurableStore) ConditionalClaimLaunchAttempt(id runtimeconfigload.RuntimeInstanceID, revision Revision, attempt runtimeconfigload.LaunchAttemptID, version uint64) (ClaimResult, error) {
	return updateDurable(d, id, func(s *Store) (ClaimResult, error) {
		return s.ConditionalClaimLaunchAttempt(id, revision, attempt, version)
	})
}

func (d *DurableStore) ConditionalBindExecutionGeneration(id runtimeconfigload.RuntimeInstanceID, revision Revision, attempt runtimeconfigload.LaunchAttemptID, generation ExecutionGeneration) (PublishResult, error) {
	return updateDurable(d, id, func(s *Store) (PublishResult, error) {
		return s.ConditionalBindExecutionGeneration(id, revision, attempt, generation)
	})
}

func (d *DurableStore) ConditionalPublishRunning(id runtimeconfigload.RuntimeInstanceID, revision Revision, attempt runtimeconfigload.LaunchAttemptID) (PublishResult, error) {
	return updateDurable(d, id, func(s *Store) (PublishResult, error) {
		return s.ConditionalPublishRunning(id, revision, attempt)
	})
}

func (d *DurableStore) ConditionalClaimStop(id runtimeconfigload.RuntimeInstanceID, revision Revision, attempt runtimeconfigload.LaunchAttemptID) (PublishResult, error) {
	return updateDurable(d, id, func(s *Store) (PublishResult, error) {
		return s.ConditionalClaimStop(id, revision, attempt)
	})
}

type durableOwnerPublisher struct{ store *DurableStore }

func (d *DurableStore) OwnerTerminalPublisher() OwnerTerminalPublication {
	return durableOwnerPublisher{store: d}
}

func (p durableOwnerPublisher) ConditionalPublishShutdownCompleted(id runtimeconfigload.RuntimeInstanceID, revision Revision, attempt runtimeconfigload.LaunchAttemptID) (PublishResult, error) {
	return updateDurable(p.store, id, func(s *Store) (PublishResult, error) {
		return s.OwnerTerminalPublisher().ConditionalPublishShutdownCompleted(id, revision, attempt)
	})
}

func (p durableOwnerPublisher) ConditionalPublishNoHostProduced(id runtimeconfigload.RuntimeInstanceID, revision Revision, attempt runtimeconfigload.LaunchAttemptID, stopped bool) (PublishResult, error) {
	return updateDurable(p.store, id, func(s *Store) (PublishResult, error) {
		return s.OwnerTerminalPublisher().ConditionalPublishNoHostProduced(id, revision, attempt, stopped)
	})
}

func (p durableOwnerPublisher) ConditionalPublishStopFailure(id runtimeconfigload.RuntimeInstanceID, revision Revision, attempt runtimeconfigload.LaunchAttemptID) (PublishResult, error) {
	return updateDurable(p.store, id, func(s *Store) (PublishResult, error) {
		return s.OwnerTerminalPublisher().ConditionalPublishStopFailure(id, revision, attempt)
	})
}

func updateDurable[T any](d *DurableStore, id runtimeconfigload.RuntimeInstanceID, transition func(*Store) (T, error)) (T, error) {
	var result T
	err := d.backend.UpdateRuntimeAggregate(id, func(a *StoredAggregate) error {
		s, err := a.restore(id)
		if err != nil {
			return err
		}
		result, err = transition(s)
		if err != nil {
			return err
		}
		instance := s.instances[id]
		a.Revision, a.Desired, a.Actual = instance.revision, instance.desired, instance.actual
		attempts := make([]StoredAttempt, len(instance.attempts))
		for i, attempt := range instance.attempts {
			attempts[i] = StoredAttempt{ID: attempt.launchAttemptID, VersionID: attempt.configurationVersionID,
				Phase: attempt.phase, StopClaimedFrom: attempt.stopClaimedFrom,
				Generation: attempt.executionGeneration, TerminalBasis: attempt.terminalCompletionBasis}
		}
		a.Attempts = attempts
		return nil
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return result, nil
}

func (a StoredAggregate) restore(id runtimeconfigload.RuntimeInstanceID) (*Store, error) {
	if id == "" || a.ID != id || a.WorkspaceID == 0 || a.ConfigurationID == 0 || a.Revision == 0 {
		return nil, ErrInvalidIdentity
	}
	s := NewStore()
	if err := s.CreateRuntimeInstance(a.WorkspaceID, a.ConfigurationID, id); err != nil {
		return nil, err
	}
	instance := s.instances[id]
	instance.revision, instance.actual, instance.desired = a.Revision, a.Actual, a.Desired
	for i, stored := range a.Attempts {
		if stored.ID == "" || stored.VersionID == 0 || !stored.Phase.valid() ||
			stored.Phase.isTerminal() != stored.TerminalBasis.valid() {
			return nil, ErrIncoherentAttemptSnapshot
		}
		if _, repeated := instance.attemptIndex[stored.ID]; repeated {
			return nil, ErrAttemptIDReused
		}
		if !stored.Phase.isTerminal() {
			if instance.hasActiveAttempt || i != len(a.Attempts)-1 {
				return nil, ErrIncoherentAttemptSnapshot
			}
			instance.activeAttemptID, instance.hasActiveAttempt = stored.ID, true
		}
		instance.attemptIndex[stored.ID] = i
		instance.attempts = append(instance.attempts, LaunchAttemptRecord{
			runtimeInstanceID: id, launchAttemptID: stored.ID, configurationVersionID: stored.VersionID,
			phase: stored.Phase, stopClaimedFrom: stored.StopClaimedFrom, executionGeneration: stored.Generation,
			terminalCompletionBasis: stored.TerminalBasis,
		})
	}
	return s, nil
}
