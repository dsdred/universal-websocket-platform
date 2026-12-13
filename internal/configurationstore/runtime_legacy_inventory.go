package configurationstore

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfigload"
)

type legacyInventoryEntry struct {
	instance runtimeconfigload.RuntimeInstanceID
	digest   [sha256.Size]byte
}

// LegacyRuntimeInventoryMatches checks whether the exact scoped facts still
// match those copied by the v3 migration. A match does not establish trusted
// deployment history, producer authority, or prior process termination.
func (s *Store) LegacyRuntimeInventoryMatches(ctx context.Context, scope RuntimeScope) (bool, error) {
	if scope.WorkspaceID == 0 || scope.ConfigurationID == 0 || scope.InstanceID == "" {
		return false, ErrRuntimeScope
	}
	return execute(ctx, s, func(repos repositories) (bool, error) {
		return legacyInventoryMatches(ctx, repos.configurations.repository.tx, scope)
	})
}

func legacyInventoryMatches(ctx context.Context, tx *sql.Tx, scope RuntimeScope) (bool, error) {
	version, err := readSchemaVersion(ctx, tx)
	if err != nil {
		return false, err
	}
	if version != recoverySchemaVersion {
		return false, ErrRuntimeBlocked
	}
	var expected []byte
	err = tx.QueryRowContext(ctx, `SELECT l.fingerprint
		FROM runtime_instances i JOIN configurations c ON c.id=i.configuration_id
		LEFT JOIN runtime_legacy_inventory l ON l.instance_id=i.id
		WHERE c.workspace_id=? AND c.id=? AND i.id=?`,
		key(scope.WorkspaceID), key(scope.ConfigurationID), scope.InstanceID).Scan(&expected)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrRuntimeScope
	}
	if err != nil || len(expected) != sha256.Size {
		return false, err
	}
	actual, err := legacyInventoryDigest(ctx, tx, scope.InstanceID)
	return err == nil && actual == [sha256.Size]byte(expected), err
}

func captureLegacyInventory(ctx context.Context, tx *sql.Tx) ([]legacyInventoryEntry, error) {
	r := repository{ctx: ctx, tx: tx}
	ids, err := listRows(r, "SELECT id FROM runtime_instances ORDER BY id", func(row scanner) (runtimeconfigload.RuntimeInstanceID, error) {
		var id runtimeconfigload.RuntimeInstanceID
		err := row.Scan(&id)
		return id, err
	})
	if err != nil {
		return nil, err
	}
	entries := make([]legacyInventoryEntry, 0, len(ids))
	for _, id := range ids {
		digest, err := legacyInventoryDigest(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		entries = append(entries, legacyInventoryEntry{instance: id, digest: digest})
	}
	return entries, nil
}

func legacyInventoryDigest(ctx context.Context, tx *sql.Tx, id runtimeconfigload.RuntimeInstanceID) ([sha256.Size]byte, error) {
	h := sha256.New()
	encoder := json.NewEncoder(h)
	// The encoding version, named row sections, defined SQLite column types
	// and explicit order make the digest reproducible. Text is read as bytes
	// so distinct stored bytes do not collapse into the same JSON text.
	if err := encoder.Encode("uwp/v3-runtime-inventory/1"); err != nil {
		return [sha256.Size]byte{}, err
	}
	for _, section := range []struct {
		name, query string
	}{
		{"instance", `SELECT CAST(i.id AS BLOB), c.workspace_id, c.id, i.revision, CAST(i.desired AS BLOB), CAST(i.actual AS BLOB) FROM runtime_instances i
			JOIN configurations c ON c.id=i.configuration_id WHERE i.id=?`},
		{"attempts", `SELECT CAST(id AS BLOB), ordinal, version_id, CAST(execution_generation AS BLOB), CAST(phase AS BLOB), ready,
            CAST(stop_claimed_from AS BLOB), CAST(terminal_basis AS BLOB)
			FROM runtime_attempts WHERE instance_id=? ORDER BY ordinal`},
		{"commands", `SELECT CAST(operation AS BLOB), CAST(command_key AS BLOB), CAST(claim_generation AS BLOB), start_version, CAST(start_attempt AS BLOB),
			CAST(expected_attempt AS BLOB), CAST(outcome AS BLOB), CAST(outcome_reason AS BLOB), CAST(outcome_attempt AS BLOB)
			FROM runtime_commands WHERE instance_id=? ORDER BY operation, command_key`},
	} {
		if err := encoder.Encode(section.name); err != nil {
			return [sha256.Size]byte{}, err
		}
		if err := hashInventoryRows(ctx, tx, id, section.query, encoder); err != nil {
			return [sha256.Size]byte{}, err
		}
	}
	return [sha256.Size]byte(h.Sum(nil)), nil
}

func hashInventoryRows(ctx context.Context, tx *sql.Tx, id runtimeconfigload.RuntimeInstanceID, query string, encoder *json.Encoder, extra ...any) error {
	rows, err := tx.QueryContext(ctx, query, append([]any{id}, extra...)...)
	if err != nil {
		return err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	for rows.Next() {
		values, destinations := make([]any, len(columns)), make([]any, len(columns))
		for i := range values {
			destinations[i] = &values[i]
		}
		if err := rows.Scan(destinations...); err != nil {
			return err
		}
		if err := encoder.Encode(values); err != nil {
			return err
		}
	}
	return rows.Err()
}
