package configurationstore

import (
	"context"
	"database/sql"
	"sync/atomic"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecoordination"
)

// legacyRecoveryPermit is local to the Store and keeper that confirmed the
// exact claim. Copies share its one acceptance state.
type legacyRecoveryPermit struct {
	state *legacyRecoveryPermitState
}

type legacyRecoveryPermitState struct {
	lifetime  context.Context
	store     *Store
	scope     RuntimeScope
	claim     legacyClaimReceipt
	path      string
	config    runtimecontainment.LocalConfig
	storage   runtimecontainment.OperationalStorageIdentity
	authority *runtimecontainment.ActiveAuthority
	root      *runtimecoordination.AuthorityFence
	current   runtimecoordination.CurrentObservation
	used      atomic.Bool
	stage     string
	progress  [32]byte
}

// acquireLegacyRecoveryPermit couples issuance to the candidate-owning path.
// A readback of a claim from another invocation never reaches this path.
func (s *Store) acquireLegacyRecoveryPermit(ctx context.Context, scope RuntimeScope, path string, config runtimecontainment.LocalConfig,
	expected runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority, takeover bool) (legacyRecoveryPermit, error) {
	var zero legacyRecoveryPermit
	domain, err := runtimecontainment.ParseDomain(config.ExpectedDomain)
	if err != nil {
		return zero, err
	}
	current, err := authority.InspectCoordination(ctx, domain)
	if err != nil {
		return zero, err
	}
	root, err := authority.CoordinationRoot(domain)
	if err != nil {
		return zero, err
	}
	state := &legacyRecoveryPermitState{lifetime: ctx, store: s, scope: scope, path: path,
		config: config, storage: expected, authority: authority, root: root, current: current, stage: "claimed"}
	if takeover {
		stage, err := s.legacyResolvedStage(ctx, scope)
		if err != nil {
			return zero, err
		}
		if stage != "" {
			cut, err := s.resumeLegacyAfterClosure(ctx, state, domain, stage)
			if err != nil {
				return zero, err
			}
			state.claim, state.stage, state.progress = cut.claim, cut.stage, cut.inventory
		} else {
			state.claim, err = s.resumeInitialLegacyClaim(ctx, scope, path, config, expected, authority)
			if err != nil {
				return zero, err
			}
		}
	} else {
		state.claim, err = s.commitLegacyRecoveryClaim(ctx, scope, path, config, expected, authority)
		if err != nil {
			return zero, err
		}
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.closed || ctx.Err() != nil {
		return zero, ErrRuntimeBlocked
	}
	// The root read gate orders delivery with fatal publication. Takeover
	// already requires proof that each prior issuer generation terminated.
	if err := root.RevalidateCurrentObservation(current); err != nil {
		return zero, err
	}
	return legacyRecoveryPermit{state: state}, nil
}

// useLegacyRecoveryPermit couples a one-use local permit to the conditional
// SQLite cut. work is package-private and may only perform local SQL writes.
func (s *Store) useLegacyRecoveryPermit(ctx context.Context, scope RuntimeScope, permit legacyRecoveryPermit,
	work func(*sql.Tx, legacyClaimReceipt) error) error {
	state := permit.state
	if state == nil || state.store != s || state.scope != scope || ctx.Err() != nil ||
		state.lifetime.Err() != nil || !state.used.CompareAndSwap(false, true) {
		return ErrRuntimeBlocked
	}
	return s.runLegacyRecoveryCut(ctx, state, state.claim, state.stage, work)
}

func (s *Store) runLegacyRecoveryCut(ctx context.Context, state *legacyRecoveryPermitState, claim legacyClaimReceipt, stage string,
	work func(*sql.Tx, legacyClaimReceipt) error) error {
	scope := state.scope
	if !state.authority.MatchesOperationalDeployment(ctx, state.config) {
		return ErrRuntimeBlocked
	}
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(state.lifetime, cancel)
	defer func() {
		stop()
		cancel()
	}()
	err := inTransaction(ctx, s, func(tx *sql.Tx) error {
		if state.lifetime.Err() != nil || ctx.Err() != nil {
			return ErrRuntimeBlocked
		}
		if err := checkOperationalStorageIdentity(s.file, state.path, state.config, state.storage); err != nil {
			return err
		}
		var exact bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM runtime_recovery_claims c
			JOIN runtime_instances i ON i.id=c.instance_id JOIN configurations f ON f.id=i.configuration_id
			WHERE f.workspace_id=? AND f.id=? AND c.instance_id=? AND c.id=? AND c.revision=?
			AND c.issuer_generation=? AND c.issuer_incarnation=? AND c.instance_revision=i.revision
			AND c.instance_revision=? AND c.stage=?
			AND NOT EXISTS (SELECT 1 FROM runtime_recovery_releases r
				WHERE r.instance_id=c.instance_id AND r.claim_id=c.id))`,
			key(scope.WorkspaceID), key(scope.ConfigurationID), scope.InstanceID,
			claim.ID, key(uint64(claim.Revision)), claim.IssuerGeneration,
			claim.Incarnation, key(uint64(claim.InstanceRevision)), stage).Scan(&exact)
		if err != nil {
			return err
		}
		if !exact {
			return ErrRuntimeConflict
		}
		if err := state.root.RevalidateCurrentObservation(state.current); err != nil {
			return err
		}
		if err := work(tx, claim); err != nil {
			return err
		}
		if state.lifetime.Err() != nil || ctx.Err() != nil {
			return ErrRuntimeBlocked
		}
		return state.root.RevalidateCurrentObservation(state.current)
	})
	if err != nil {
		return err
	}
	if state.lifetime.Err() != nil || ctx.Err() != nil || !state.authority.MatchesOperationalDeployment(ctx, state.config) {
		return ErrRuntimeBlocked
	}
	return state.root.RevalidateCurrentObservation(state.current)
}
