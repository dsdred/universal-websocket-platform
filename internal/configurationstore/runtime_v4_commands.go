package configurationstore

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"reflect"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeidentity"
)

// AttachNativeRuntime binds normal v4 operations to the same qualified
// deployment and live keeper used by startup Recovery.
func (s *Store) AttachNativeRuntime(ctx context.Context, path string, config runtimecontainment.LocalConfig,
	storage runtimecontainment.OperationalStorageIdentity, authority *runtimecontainment.ActiveAuthority) error {
	enabled, err := s.RuntimeRecoveryStorage(ctx)
	if err != nil {
		return err
	}
	if !enabled {
		return ErrRuntimeBlocked
	}
	owner, err := s.nativeOwner(ctx, path, config, storage, authority)
	if err != nil {
		return err
	}
	err = inTransaction(ctx, s, func(*sql.Tx) error {
		return checkOperationalStorageIdentity(s.file, path, config, storage)
	})
	if err != nil {
		return err
	}
	if !s.nativeRuntime.CompareAndSwap(nil, owner) {
		return ErrRuntimeConflict
	}
	return nil
}

// RuntimeOwnerBackend supplies the one lifecycle backend for this Store.
func (s *Store) RuntimeOwnerBackend() runtimeidentity.DurableBackend {
	if owner := s.nativeRuntime.Load(); owner != nil {
		return owner
	}
	return s
}

func (o *nativeRuntimeOwner) claimCommand(ctx context.Context, request RuntimeCommandRequest,
	inspect ...func(configurationversion.ConfigurationVersion) error) (RuntimeCommand, error) {
	var zero RuntimeCommand
	operation, valid := request.operation()
	if !valid {
		return zero, ErrRuntimeScope
	}
	var existing RuntimeCommand
	var nativeGeneration runtimeidentity.ExecutionGeneration
	err := inTransaction(ctx, o.Store, func(tx *sql.Tx) error {
		if err := o.checkStorageIdentity(); err != nil {
			return err
		}
		r := repository{ctx: ctx, tx: tx}
		instance, err := r.resolveRuntimeScope(request.Scope)
		if err != nil {
			return err
		}
		request.Scope.InstanceID = instance
		if instance == "" {
			return nil
		}
		existing, err = r.readRuntimeCommand(instance, operation, request.Key)
		if err == nil {
			if existing.VersionID != request.VersionID || existing.ExpectedAttempt != request.ExpectedAttempt {
				return ErrRuntimeConflict
			}
			o.observeRuntimeCommand(&existing)
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		existing = RuntimeCommand{}
		return tx.QueryRowContext(ctx, `SELECT coalesce((SELECT generation FROM runtime_v4_owner_state WHERE instance_id=?), '')`,
			instance).Scan(&nativeGeneration)
	})
	if err != nil || existing.InstanceID != "" {
		return existing, err
	}
	if request.Generation == "" || string(request.Generation) != o.authority.CurrentGeneration() ||
		!o.authority.MatchesOperationalDeployment(ctx, o.config) {
		return zero, ErrRuntimeBlocked
	}
	if operation == "start" && len(inspect) == 1 {
		err := inTransaction(ctx, o.Store, func(tx *sql.Tx) error {
			version, err := o.repositories(ctx, tx).versions.Get(request.VersionID)
			if err != nil {
				return err
			}
			return inspect[0](version)
		})
		if err != nil {
			return zero, err
		}
	}
	var origin string
	var reopened nativeCleanScope
	legacyWindow := nativeGeneration == "" && request.Scope.InstanceID != ""
	if nativeGeneration != "" && nativeGeneration != request.Generation {
		reopened, err = o.qualifyNativeCleanScope(ctx, request.Scope, o.path, o.config, o.storage, o.authority)
		if startupRecoveryFatal(err) {
			return zero, o.fenceStorageError(err)
		}
		legacyWindow = err != nil
	}
	if legacyWindow {
		intent := request
		intent.Generation = ""
		if err := o.commitLegacyOrdinaryCommand(ctx, intent, o.path, o.config, o.storage, o.authority); err != nil {
			return zero, o.fenceStorageError(err)
		}
	} else {
		var nonce [16]byte
		if _, err := rand.Read(nonce[:]); err != nil {
			return zero, err
		}
		origin = hex.EncodeToString(nonce[:])
		err = o.commitNativeCommand(ctx, &request, operation, origin, reopened)
	}
	publicationErr := err
	command, incarnation, err := o.readNativeCommand(ctx, request, operation)
	if err != nil {
		return zero, errors.Join(publicationErr, err)
	}
	if (origin != "" && incarnation != origin) || !o.authority.MatchesOperationalDeployment(ctx, o.config) {
		return zero, ErrRuntimeBlocked
	}
	if err := o.root.RevalidateCurrentObservation(o.current); err != nil {
		return zero, err
	}
	command.NewClaim = true
	return o.publishRuntimePermit(request, command, incarnation), nil
}

func (o *nativeRuntimeOwner) commitNativeCommand(ctx context.Context, request *RuntimeCommandRequest, operation, incarnation string, reopened nativeCleanScope) error {
	return inTransaction(ctx, o.Store, func(tx *sql.Tx) error {
		if err := o.checkStorageIdentity(); err != nil {
			return err
		}
		r := repository{ctx: ctx, tx: tx}
		instance, err := r.resolveRuntimeScope(request.Scope)
		if err != nil {
			return err
		}
		if operation == "start" {
			if err := r.checkRuntimeVersion(request.Scope.ConfigurationID, request.VersionID); err != nil {
				return err
			}
		}
		if err := o.root.RevalidateCurrentObservation(o.current); err != nil {
			return err
		}
		if instance == "" {
			instance = runtimeconfigload.RuntimeInstanceID(rand.Text())
			_, err := tx.ExecContext(ctx, `INSERT INTO runtime_instances VALUES(?, ?, ?, 'stopped', 'stopped')`,
				instance, key(request.Scope.ConfigurationID), key(1))
			if err != nil {
				return err
			}
			inventory, err := r.nativeInventoryDigest(instance)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO runtime_v4_owner_state VALUES(?, ?, ?)", instance, request.Generation, inventory[:]); err != nil {
				return err
			}
		}
		request.Scope.InstanceID = instance
		if reopened.generation != "" {
			current, err := r.readNativeCleanScope(request.Scope)
			if err != nil {
				return err
			}
			if !reflect.DeepEqual(current, reopened) {
				return ErrRuntimeConflict
			}
			result, err := tx.ExecContext(ctx, `UPDATE runtime_v4_owner_state SET generation=?
				WHERE instance_id=? AND generation=? AND inventory=?`, request.Generation, instance, current.generation, current.inventory[:])
			if err := requireRow(result, err, ErrRuntimeConflict); err != nil {
				return err
			}
		}
		if err := r.checkNativeOwnerState(instance, request.Generation); err != nil {
			return err
		}
		if err := r.checkRuntimeAdmission(instance, *request, operation, o.hasLiveRuntimeStart(instance)); err != nil {
			return err
		}
		var version any
		var attempt any
		if operation == "start" {
			version = key(request.VersionID)
		} else {
			attempt = request.ExpectedAttempt
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO runtime_commands
			(instance_id, operation, command_key, claim_generation, start_version, expected_attempt) VALUES (?, ?, ?, ?, ?, ?)`,
			instance, operation, request.Key, request.Generation, version, attempt)
		if err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO runtime_v4_command_origins
			SELECT id, ?, ?, ?, ?, revision FROM runtime_instances WHERE id=?`,
			operation, request.Key, request.Generation, incarnation, instance)
		if err := requireRow(result, err, ErrRuntimeConflict); err != nil {
			return err
		}
		return r.updateNativeOwnerState(instance, request.Generation)
	})
}

func (o *nativeRuntimeOwner) readNativeCommand(ctx context.Context, request RuntimeCommandRequest, operation string) (RuntimeCommand, string, error) {
	var observed RuntimeCommand
	var incarnation string
	err := inTransaction(ctx, o.Store, func(tx *sql.Tx) error {
		if err := o.checkStorageIdentity(); err != nil {
			return err
		}
		r := repository{ctx: ctx, tx: tx}
		if err := r.checkNativeOwnerState(request.Scope.InstanceID, request.Generation); err != nil {
			return err
		}
		var err error
		observed, err = r.readRuntimeCommand(request.Scope.InstanceID, operation, request.Key)
		if err != nil {
			return err
		}
		if observed.Generation != request.Generation || observed.VersionID != request.VersionID || observed.ExpectedAttempt != request.ExpectedAttempt ||
			observed.Outcome != "" || observed.StartAttempt != "" {
			return ErrRuntimeConflict
		}
		return tx.QueryRowContext(ctx, `SELECT issuer_incarnation FROM runtime_v4_command_origins
			WHERE instance_id=? AND operation=? AND command_key=? AND issuer_generation=?`,
			request.Scope.InstanceID, operation, request.Key, request.Generation).Scan(&incarnation)
	})
	return observed, incarnation, err
}

func (o *nativeRuntimeOwner) confirmNativeCompletion(ctx context.Context, request RuntimeCommandRequest,
	operation, incarnation string, desired RuntimeCommandResult) (RuntimeCommand, error) {
	readCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	var observed RuntimeCommand
	err := inTransaction(readCtx, o.Store, func(tx *sql.Tx) error {
		if err := o.checkStorageIdentity(); err != nil {
			return err
		}
		r := repository{ctx: readCtx, tx: tx}
		if err := r.checkNativeOwnerState(request.Scope.InstanceID, request.Generation); err != nil {
			return err
		}
		var err error
		observed, err = r.readRuntimeCommand(request.Scope.InstanceID, operation, request.Key)
		if err != nil {
			return err
		}
		var exact bool
		err = tx.QueryRowContext(readCtx, `SELECT EXISTS (SELECT 1 FROM runtime_v4_command_results
			WHERE instance_id=? AND operation=? AND command_key=? AND issuer_generation=? AND issuer_incarnation=?)`,
			request.Scope.InstanceID, operation, request.Key, request.Generation, incarnation).Scan(&exact)
		if err != nil {
			return err
		}
		if !exact || observed.Outcome != desired.Outcome || observed.Reason != desired.Reason || observed.Attempt != desired.Attempt ||
			observed.Generation != request.Generation || observed.VersionID != request.VersionID || observed.ExpectedAttempt != request.ExpectedAttempt {
			return ErrRuntimeConflict
		}
		return nil
	})
	if err != nil {
		return RuntimeCommand{}, err
	}
	if err := ctx.Err(); err != nil {
		return RuntimeCommand{}, err
	}
	return observed, nil
}
