//go:build windows || linux

package configurationstore

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

func proveLegacyRelease(t *testing.T, ctx context.Context, store *Store, scope RuntimeScope, f legacyProducerFixture,
	authority *runtimecontainment.ActiveAuthority, domain runtimecontainment.Domain) {
	t.Helper()
	if !f.Restart || f.Cut == "release-only" {
		permit, err := store.acquireLegacyRecoveryPermit(ctx, scope, f.Path, f.Config, f.Expected, authority, f.Restart)
		if err != nil {
			t.Fatal(err)
		}
		if f.Cut == "release-only" && !f.Restart {
			if err := store.reconcileLegacyRecovery(ctx, scope, permit); err != nil {
				t.Fatal(err)
			}
			if _, err := store.verifyLegacyRelease(ctx, scope, f.Path, f.Config, f.Expected, authority); !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("command cut alone verified a release: %v", err)
			}
			return
		}
		switch f.Cut {
		case "release-reopen":
			cut, err := store.commitLegacyRelease(ctx, scope, permit)
			if err != nil || cut.stage != "released" {
				t.Fatalf("release commit before exact readback: %#v %v", cut, err)
			}
			return
		case "release-live":
			cut, err := store.commitLegacyRelease(ctx, scope, permit)
			if err != nil {
				t.Fatal(err)
			}
			lostAck := errors.New("fixture lost release commit acknowledgment")
			if err := store.completeLegacyRelease(ctx, permit.state, cut, lostAck); err != nil {
				t.Fatalf("exact Release did not converge after lost acknowledgment: %v", err)
			}
		default:
			if err := store.finishLegacyRecovery(ctx, scope, permit); err != nil {
				t.Fatal(err)
			}
		}
	}
	release, err := store.verifyLegacyRelease(ctx, scope, f.Path, f.Config, f.Expected, authority)
	if err != nil || release.stage != "released" || release.claim.ID == "" || release.claim.InstanceRevision != 4 {
		t.Fatalf("exact Release could not be verified: %#v %v", release, err)
	}
	if f.Cut == "release-reopen" && f.Restart &&
		authority.ReadGeneration(ctx, domain, string(release.claim.IssuerGeneration)).Kind() != runtimecontainment.EvidenceGenerationTerminated {
		t.Fatal("prior Release issuer was not proved terminated")
	}
	if _, err := store.acquireLegacyRecoveryPermit(ctx, scope, f.Path, f.Config, f.Expected, authority, true); !errors.Is(err, ErrRuntimeBlocked) {
		t.Fatalf("verified release could issue another recovery permit: %v", err)
	}
	if f.Cut == "release-reopen" && f.Restart {
		if err := store.AttachNativeRuntime(ctx, f.Path, f.Config, f.Expected, authority); err != nil {
			t.Fatal(err)
		}
		before, err := store.ReadRuntimeProjectionStamp(ctx, scope)
		if err != nil {
			t.Fatal(err)
		}
		request := RuntimeCommandRequest{Scope: scope, Key: "explicit-after-release", VersionID: 1}
		if err := store.commitLegacyOrdinaryCommand(ctx, request, f.Path, f.Config, f.Expected, authority); err != nil {
			t.Fatalf("verified Release did not authorize the explicit command cut: %v", err)
		}
		after, err := store.ReadRuntimeProjectionStamp(ctx, scope)
		if err != nil || before == after {
			t.Fatalf("command without Instance revision change did not invalidate the projection cut: %v", err)
		}
		owner, err := store.nativeOwner(ctx, f.Path, f.Config, f.Expected, authority)
		if err != nil {
			t.Fatal(err)
		}
		identities := runtimeidentity.NewDurableStore(owner)
		attempt, err := identities.ConditionalClaimLaunchAttempt(scope.InstanceID, release.claim.InstanceRevision, "native-attempt", 1)
		if err != nil || !attempt.Committed() {
			t.Fatalf("qualified native claim: %v %v", attempt, err)
		}
		generation := runtimeidentity.ExecutionGeneration(authority.CurrentGeneration())
		bound, err := identities.ConditionalBindExecutionGeneration(scope.InstanceID, attempt.Revision(), "native-attempt", generation)
		if err != nil || !bound.Committed() {
			t.Fatalf("qualified native bind: %v %v", bound, err)
		}
		err = inTransaction(ctx, store, func(tx *sql.Tx) error {
			r := repository{ctx: ctx, tx: tx}
			if err := r.checkNativeOwnerState(scope.InstanceID, generation); err != nil {
				return err
			}
			var events int
			err := tx.QueryRowContext(ctx, `SELECT count(*) FROM runtime_v4_owner_origins
				WHERE instance_id=? AND attempt_id='native-attempt' AND generation=? AND operation IN ('claim', 'bind')`,
				scope.InstanceID, generation).Scan(&events)
			if err == nil && events != 2 {
				t.Fatalf("native Owner facts were published without their exact producer events: %d", events)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, damaged := range []string{
			"DELETE FROM runtime_v4_owner_origins WHERE instance_id=?",
			"DELETE FROM runtime_v4_command_origins WHERE instance_id=?",
			"DELETE FROM runtime_recovery_releases WHERE instance_id=?",
		} {
			const save = "fixture_damage"
			err := inTransaction(ctx, store, func(tx *sql.Tx) error {
				if _, err := tx.ExecContext(ctx, "SAVEPOINT "+save); err != nil {
					return err
				}
				if _, err := tx.ExecContext(ctx, damaged, scope.InstanceID); err != nil {
					return err
				}
				r := repository{ctx: ctx, tx: tx}
				if err := r.checkNativeOwnerState(scope.InstanceID, generation); !errors.Is(err, ErrRuntimeConflict) {
					t.Fatalf("native provenance damage kept the write gate open: %v", err)
				}
				_, err := tx.ExecContext(ctx, "ROLLBACK TO "+save)
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if f.Cut == "release-live" {
		err := inTransaction(ctx, store, func(tx *sql.Tx) error {
			result, err := tx.ExecContext(ctx, `UPDATE runtime_recovery_releases SET claim_revision=? WHERE instance_id=?`,
				key(uint64(release.claim.Revision+1)), scope.InstanceID)
			return requireRow(result, err, ErrRuntimeConflict)
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.verifyLegacyRelease(ctx, scope, f.Path, f.Config, f.Expected, authority); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("mismatched durable Release was verified: %v", err)
		}
	}
}

func proveNativePendingRecovery(t *testing.T, ctx context.Context, store *Store, scope RuntimeScope,
	f legacyProducerFixture, authority *runtimecontainment.ActiveAuthority) {
	t.Helper()
	report, err := store.RecoverLegacyAtStartup(ctx, f.Path, f.Config, f.Expected, authority)
	if err != nil || report.Released != 1 || report.Deferred != 0 {
		t.Fatalf("native startup did not reconcile the prior unacknowledged Start: %#v %v", report, err)
	}
	command, err := store.RuntimeCommand(ctx, scope, "start", "explicit-after-release")
	if err != nil || command.Outcome != "failed" || command.Reason != "interrupted_recovered" ||
		command.Attempt != "native-attempt" || command.ExecutionPermit() != nil {
		t.Fatalf("invalid recovered native result: %#v %v", command, err)
	}
	err = inTransaction(ctx, store, func(tx *sql.Tx) error {
		var claimID string
		return tx.QueryRowContext(ctx, `SELECT p.claim_id FROM runtime_v4_recovered_results p
			JOIN runtime_recovery_releases r ON r.instance_id=p.instance_id AND r.claim_id=p.claim_id
			WHERE p.instance_id=? AND p.operation='start' AND p.command_key='explicit-after-release'
			AND NOT EXISTS (SELECT 1 FROM runtime_v4_command_results o
				WHERE o.instance_id=p.instance_id AND o.operation=p.operation AND o.command_key=p.command_key)`, scope.InstanceID).Scan(&claimID)
	})
	if err != nil {
		t.Fatalf("native command recovery lost independent result provenance: %v", err)
	}
}
