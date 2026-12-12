package configurationstore

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configuration"
)

type configurations struct {
	repository
	epoch *[32]byte
}

var _ configuration.ConfigurationRepository = configurations{}

const configurationColumns = "id, workspace_id, name, description, created_at, updated_at, revision"

type configurationRow struct {
	configuration.Configuration
	revision uint64
}

func scanConfiguration(row scanner) (value configurationRow, err error) {
	var id, parent, revision []byte
	var created, updated string
	if err := row.Scan(&id, &parent, &value.Name, &value.Description, &created, &updated, &revision); err != nil {
		return value, err
	}
	value.ID, err = decodeKey(id)
	if err != nil {
		return value, err
	}
	value.WorkspaceID, err = decodeKey(parent)
	if err != nil {
		return value, err
	}
	value.revision, err = decodeKey(revision)
	if err != nil {
		return value, err
	}
	value.CreatedAt, value.UpdatedAt, err = readTimes(created, updated)
	return value, err
}

func (r configurations) Create(value configuration.Configuration) (configuration.Configuration, error) {
	id, err := r.allocateID("configuration")
	if err != nil {
		return configuration.Configuration{}, err
	}
	_, err = r.tx.ExecContext(r.ctx, "INSERT INTO configurations ("+configurationColumns+") VALUES (?,?,?,?,?,?,?)",
		key(id), key(value.WorkspaceID), value.Name, value.Description,
		value.CreatedAt.Format(time.RFC3339Nano), value.UpdatedAt.Format(time.RFC3339Nano), key(1))
	value.ID = id
	return value, err
}

func (r configurations) get(id uint64) (configurationRow, error) {
	value, err := scanConfiguration(r.tx.QueryRowContext(r.ctx, "SELECT "+configurationColumns+" FROM configurations WHERE id=?", key(id)))
	if errors.Is(err, sql.ErrNoRows) {
		err = configuration.ErrConfigurationNotFound
	}
	return value, err
}

func (r configurations) tag(value configurationRow) string {
	mac := hmac.New(sha256.New, r.epoch[:])
	mac.Write(key(value.ID))
	mac.Write(key(value.revision))
	return "\"" + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)) + "\""
}

func (r configurations) GetWithETag(id uint64) (configuration.Configuration, string, error) {
	value, err := r.get(id)
	if err != nil {
		return configuration.Configuration{}, "", err
	}
	return value.Configuration, r.tag(value), nil
}

func (r configurations) ListByWorkspace(id uint64) ([]configuration.Configuration, error) {
	return listRows(r.repository, "SELECT "+configurationColumns+" FROM configurations WHERE workspace_id=? ORDER BY id",
		func(row scanner) (configuration.Configuration, error) {
			value, err := scanConfiguration(row)
			return value.Configuration, err
		}, key(id))
}

func (r configurations) UpdateMetadata(workspaceID, id uint64, input configuration.UpdateConfiguration, ifMatch []string, now func() time.Time) (configuration.Configuration, error) {
	value, err := r.get(id)
	if err != nil {
		return configuration.Configuration{}, err
	}
	if value.WorkspaceID != workspaceID {
		return configuration.Configuration{}, configuration.ErrConfigurationNotFound
	}
	if ifMatch != nil {
		if !slices.Contains(ifMatch, "*") && !slices.Contains(ifMatch, r.tag(value)) {
			return configuration.Configuration{}, configuration.ErrMetadataChanged
		}
		if value.Name == input.Name && value.Description == input.Description {
			return value.Configuration, nil
		}
	}
	if value.revision == math.MaxUint64 {
		return configuration.Configuration{}, errors.New("configuration revision range exhausted")
	}
	value.Name = input.Name
	value.Description = input.Description
	value.UpdatedAt = now().UTC()
	result, err := r.tx.ExecContext(r.ctx,
		"UPDATE configurations SET name=?, description=?, updated_at=?, revision=? WHERE id=? AND workspace_id=?",
		value.Name, value.Description, value.UpdatedAt.Format(time.RFC3339Nano), key(value.revision+1), key(id), key(workspaceID))
	return value.Configuration, requireRow(result, err, configuration.ErrConfigurationNotFound)
}

func (r configurations) Delete(id uint64) error {
	if err := r.guardRuntimeConfigurationDelete(id); err != nil {
		return err
	}
	result, err := r.tx.ExecContext(r.ctx, "DELETE FROM configurations WHERE id=?", key(id))
	return requireRow(result, err, configuration.ErrConfigurationNotFound)
}

func (r configurations) ExistsByWorkspace(_ context.Context, id uint64) (bool, error) {
	var exists bool
	err := r.tx.QueryRowContext(r.ctx, "SELECT EXISTS(SELECT 1 FROM configurations WHERE workspace_id=?)", key(id)).Scan(&exists)
	return exists, err
}

func (r configurations) Exists(_ context.Context, workspaceID, id uint64) (bool, error) {
	var exists bool
	err := r.tx.QueryRowContext(r.ctx, "SELECT EXISTS(SELECT 1 FROM configurations WHERE id=? AND workspace_id=?)", key(id), key(workspaceID)).Scan(&exists)
	return exists, err
}
