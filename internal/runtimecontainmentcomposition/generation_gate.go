package runtimecontainmentcomposition

import (
	"context"

	"github.com/dsdred/universal-websocket-platform/internal/configurationloader"
	"github.com/dsdred/universal-websocket-platform/internal/runtimelaunchflow"
	"github.com/dsdred/universal-websocket-platform/internal/runtimelifecycle"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeorchestrationbinding"
)

// GenerationGate lets pilot composition ask for the currently proved generation
// and reject an execution binding from a different domain or generation.
type GenerationGate struct {
	domain    runtimecontainment.Domain
	authority *runtimecontainment.ActiveAuthority
}

// NewGenerationGate accepts only a committed current containment authority.
func NewGenerationGate(ctx context.Context, domain runtimecontainment.Domain, result runtimecontainment.Result) (*GenerationGate, error) {
	authority, ok := result.Authority()
	if !ok || !authorityCurrent(ctx, domain, authority) {
		return nil, errContainmentUnavailable
	}
	return &GenerationGate{domain: domain, authority: authority}, nil
}

// Domain returns the configured canonical operational domain.
func (g *GenerationGate) Domain() string { return g.domain.String() }

// Current returns the current generation only after live authority validation.
func (g *GenerationGate) Current(ctx context.Context) (runtimeorchestrationbinding.ExecutionGeneration, error) {
	if g == nil || !authorityCurrent(ctx, g.domain, g.authority) {
		return "", errContainmentUnavailable
	}
	return runtimeorchestrationbinding.ExecutionGeneration(g.authority.CurrentGeneration()), nil
}

// ValidateBinding checks the exact domain and live generation before managed
// delegation or Load. The managed Flow still owns attempt and Continue proof.
func (g *GenerationGate) ValidateBinding(ctx context.Context, binding runtimeorchestrationbinding.StartExecutionBinding) error {
	current, err := g.Current(ctx)
	if err != nil {
		return err
	}
	domain, err := runtimecontainment.ParseDomain(binding.Authorization().OperationalDomain())
	if !binding.Valid() || err != nil || domain != g.domain || binding.ExecutionGeneration() != current {
		return errContainmentUnavailable
	}
	return nil
}

// NewManagedFlow is the production composition entry for a managed launch flow
// checked by this authority before Owner or source work.
func (g *GenerationGate) NewManagedFlow(owner *runtimelifecycle.Owner, loader *configurationloader.Loader,
	continuation runtimelaunchflow.StartClaimContinuation) (*runtimelaunchflow.ManagedFlow, error) {
	if g == nil {
		return nil, errContainmentUnavailable
	}
	return runtimelaunchflow.NewGatedManaged(owner, loader, continuation, g.ValidateBinding)
}
