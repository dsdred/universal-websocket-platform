package runtimepilot

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"strconv"
	"sync"

	"github.com/dsdred/universal-websocket-platform/internal/configurationloader"
	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/runtime"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecommandidempotency"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfig"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainmentcomposition"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
	"github.com/dsdred/universal-websocket-platform/internal/runtimelaunchflow"
	"github.com/dsdred/universal-websocket-platform/internal/runtimelifecycle"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeorchestrationcontinuation"
)

var errUnavailable = errors.New("managed Runtime unavailable")
var errUnproved = errors.New("unproved Runtime lifecycle fact")

// Controller binds one process-local Owner to each durable Runtime Instance.
type Controller struct {
	store              *configurationstore.Store
	authority          *runtimecontainmentcomposition.GenerationGate
	identity           *runtimeidentity.DurableStore
	boundary           *runtimecommandidempotency.Boundary
	dependencies       *runtime.DependencyBindings
	operationalStorage bool

	mu        sync.Mutex
	closed    bool
	workers   sync.WaitGroup
	instances map[runtimeconfigload.RuntimeInstanceID]*instance
}

type instance struct {
	scope configurationstore.RuntimeScope
	owner *runtimelifecycle.Owner
	flow  *runtimelaunchflow.ManagedFlow

	facts        sync.Mutex
	boundAttempt runtimeconfigload.LaunchAttemptID
	address      string
}

// New assembles the gated Runtime pilot. Nil authority leaves admission closed.
func New(store *configurationstore.Store, authority *runtimecontainmentcomposition.GenerationGate,
	dependencies *runtime.DependencyBindings) (*Controller, error) {
	operationalStorage, err := store.RuntimeOperationalStorage(context.Background())
	if err != nil {
		return nil, err
	}
	boundary, err := runtimecommandidempotency.NewBoundary(runtimecommandidempotency.NewMemoryStorage())
	if err != nil {
		return nil, err
	}
	return &Controller{store: store, authority: authority, identity: runtimeidentity.NewDurableStore(store.RuntimeOwnerBackend()),
		boundary: boundary, dependencies: dependencies, operationalStorage: operationalStorage,
		instances: make(map[runtimeconfigload.RuntimeInstanceID]*instance)}, nil
}

func (c *Controller) submit(ctx context.Context, request configurationstore.RuntimeCommandRequest, listenerFault bool) (configurationstore.RuntimeCommand, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed && c.authority != nil && c.dependencies != nil {
		if generation, err := c.authority.Current(ctx); err == nil {
			request.Generation = runtimeidentity.ExecutionGeneration(generation)
		}
	}
	claim, err := c.store.ClaimRuntimeCommand(ctx, request, validateProfile)
	if err != nil || claim.ExecutionPermit() == nil {
		return claim, err
	}
	request.Scope.InstanceID = claim.InstanceID
	i := c.instances[claim.InstanceID]
	if i == nil {
		if claim.Operation == "stop" {
			// A historical clean attempt may still be observed or replayed after
			// restarting the Control Service. There is no live Owner to call.
			defer c.store.ReleaseRuntimeCommandPermit(claim.ExecutionPermit())
			result, err := c.store.CompleteRuntimeCommand(ctx, claim.ExecutionPermit(),
				configurationstore.RuntimeCommandResult{Outcome: "satisfied", Attempt: request.ExpectedAttempt})
			if err != nil {
				claim.NewClaim = false
				return claim, nil
			}
			return result, nil
		}
		i, err = c.newInstance(request.Scope)
		if err != nil {
			c.store.ReleaseRuntimeCommandPermit(claim.ExecutionPermit())
			claim.NewClaim = false
			return claim, nil
		}
		c.instances[claim.InstanceID] = i
	}
	c.workers.Add(1)
	go c.run(context.WithoutCancel(ctx), i, claim, listenerFault)
	return claim, nil
}

func (c *Controller) newInstance(scope configurationstore.RuntimeScope) (*instance, error) {
	i := &instance{scope: scope}
	owner, err := runtimelifecycle.NewManagedOwner(scope.WorkspaceID, scope.ConfigurationID, scope.InstanceID,
		func() (runtimeconfigload.LaunchAttemptID, error) {
			return runtimeconfigload.LaunchAttemptID(rand.Text()), nil
		},
		c.dependencies, runtimelifecycle.ManagedHooks{
			Ready: func(fact runtimelifecycle.AttemptFact, bind runtimeconfig.ListenerSnapshot) error {
				i.facts.Lock()
				defer i.facts.Unlock()
				view, err := c.identity.ReadRuntimeInstance(scope.InstanceID)
				if err != nil {
					return err
				}
				live, err := c.authority.Current(context.Background())
				if err != nil {
					return errUnavailable
				}
				history, err := c.identity.ReadLaunchAttemptHistory(scope.InstanceID)
				if err != nil || len(history) == 0 {
					return errors.Join(errUnproved, err)
				}
				current := history[len(history)-1]
				if current.LaunchAttemptID() != fact.LaunchAttemptID() ||
					current.ExecutionGeneration() != runtimeidentity.ExecutionGeneration(live) {
					return errUnproved
				}
				published, err := c.identity.ConditionalPublishRunning(scope.InstanceID, view.Revision(), fact.LaunchAttemptID())
				if err != nil || !published.Committed() {
					return errors.Join(errUnproved, err)
				}
				i.boundAttempt = fact.LaunchAttemptID()
				i.address = net.JoinHostPort(bind.Host, strconv.Itoa(int(bind.Port)))
				return nil
			},
			BeforeStop: func(fact runtimelifecycle.AttemptFact) error {
				i.facts.Lock()
				defer i.facts.Unlock()
				view, err := c.identity.ReadRuntimeInstance(scope.InstanceID)
				if err != nil {
					return err
				}
				if id, active := view.ActiveAttempt(); !active {
					// Service shutdown can win before the managed flow publishes
					// any membership. No durable Host work has been authorized.
					if fact.Phase() == runtimelifecycle.AttemptPreparing {
						return nil
					}
					return errUnproved
				} else if id != fact.LaunchAttemptID() {
					return errUnproved
				}
				claim, err := c.identity.ConditionalClaimStop(scope.InstanceID, view.Revision(), fact.LaunchAttemptID())
				if err != nil || !claim.Committed() {
					return errors.Join(errUnproved, err)
				}
				return nil
			},
			ListenerFailed: func(fact runtimelifecycle.AttemptFact) {
				go func() {
					_, _ = c.submit(context.Background(), configurationstore.RuntimeCommandRequest{
						Scope: scope, Key: rand.Text(), ExpectedAttempt: fact.LaunchAttemptID(),
					}, true)
				}()
			},
		})
	if err != nil {
		return nil, err
	}
	continuation, err := runtimeorchestrationcontinuation.New(c.boundary, c.identity)
	if err != nil {
		return nil, err
	}
	flow, err := c.authority.NewManagedFlow(owner, configurationloader.New(pilotSource{c.store}), continuation)
	if err != nil {
		return nil, err
	}
	i.owner, i.flow = owner, flow
	return i, nil
}

// Shutdown closes admission and drains exact Owners in parallel with admitted
// work under the Control Service deadline.
func (c *Controller) Shutdown(ctx context.Context) error {
	c.mu.Lock()
	c.closed = true
	instances := make([]*instance, 0, len(c.instances))
	for _, i := range c.instances {
		instances = append(instances, i)
	}
	c.mu.Unlock()

	drained := make(chan struct{})
	go func() { c.workers.Wait(); close(drained) }()
	results := make(chan error, len(instances))
	for _, i := range instances {
		go func(i *instance) {
			active, ok := i.owner.CloseAdmission()
			if !ok {
				results <- nil
				return
			}
			result, err := c.stop(ctx, i, active.LaunchAttemptID())
			if result.Outcome == "failed" {
				err = errUnproved
			}
			results <- err
		}(i)
	}
	var err error
	remaining := len(instances)
	for remaining != 0 || drained != nil {
		select {
		case <-ctx.Done():
			return errors.Join(err, ctx.Err())
		case <-drained:
			drained = nil
		case outcome := <-results:
			remaining--
			err = errors.Join(err, outcome)
		}
	}
	return err
}
