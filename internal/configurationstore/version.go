package configurationstore

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
)

var errInvalidPayload = errors.New("configuration version payload is incomplete or does not match the storage codec")

type versions struct{ repository }

var _ configurationversion.ConfigurationVersionRepository = versions{}

const versionColumns = "id, configuration_id, number, state, payload, created_at, updated_at"

type versionPayload struct {
	Listener       configurationversion.ListenerSettings
	Authentication configurationversion.AuthenticationSettings
	Routing        *configurationversion.RoutingSettings
	Handlers       []configurationversion.HandlerDefinition `json:",omitempty"`
}

func encodeVersion(value configurationversion.ConfigurationVersion) ([]byte, error) {
	if len(value.Handlers) != 0 {
		var err error
		value.Handlers, value.Routing, err = configurationversion.NormalizeMessageHandlers(value.Handlers, value.Routing)
		if err != nil {
			return nil, errInvalidPayload
		}
	}
	return json.Marshal(versionPayload{
		Listener: value.Listener, Authentication: value.Authentication, Routing: value.Routing, Handlers: value.Handlers,
	})
}

func scanVersion(row scanner) (value configurationversion.ConfigurationVersion, err error) {
	var id, parent, data []byte
	var created, updated string
	if err := row.Scan(&id, &parent, &value.Number, &value.State, &data, &created, &updated); err != nil {
		return value, err
	}
	value.ID, err = decodeKey(id)
	if err != nil {
		return value, err
	}
	value.ConfigurationID, err = decodeKey(parent)
	if err != nil {
		return value, err
	}
	value.CreatedAt, value.UpdatedAt, err = readTimes(created, updated)
	if err != nil {
		return value, err
	}
	var payload versionPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return value, errInvalidPayload
	}
	value.Listener, value.Authentication, value.Routing = payload.Listener, payload.Authentication, payload.Routing
	value.Handlers = payload.Handlers
	encoded, err := encodeVersion(value)
	if err != nil {
		return value, err
	}
	if !bytes.Equal(encoded, data) {
		return value, errInvalidPayload
	}
	return value, nil
}

func (r versions) Create(value configurationversion.ConfigurationVersion) (configurationversion.ConfigurationVersion, error) {
	var sequence uint32
	err := r.tx.QueryRowContext(r.ctx, `UPDATE configurations SET last_number=last_number+1
		WHERE id=? AND last_number < 4294967295 RETURNING last_number`, key(value.ConfigurationID)).Scan(&sequence)
	if errors.Is(err, sql.ErrNoRows) {
		return configurationversion.ConfigurationVersion{}, errors.New("configuration version counter is missing or exhausted")
	}
	if err != nil {
		return configurationversion.ConfigurationVersion{}, err
	}
	id, err := r.allocateID("version")
	if err != nil {
		return configurationversion.ConfigurationVersion{}, err
	}
	content, err := encodeVersion(value)
	if err != nil {
		return configurationversion.ConfigurationVersion{}, err
	}
	_, err = r.tx.ExecContext(r.ctx, "INSERT INTO versions ("+versionColumns+") VALUES (?,?,?,?,?,?,?)",
		key(id), key(value.ConfigurationID), sequence, value.State, content,
		value.CreatedAt.Format(time.RFC3339Nano), value.UpdatedAt.Format(time.RFC3339Nano))
	value.ID, value.Number = id, sequence
	return value, err
}

func (r versions) Get(id uint64) (configurationversion.ConfigurationVersion, error) {
	return r.get("id=?", key(id))
}

func (r versions) GetForConfiguration(configurationID, id uint64) (configurationversion.ConfigurationVersion, error) {
	return r.get("id=? AND configuration_id=?", key(id), key(configurationID))
}

func (r versions) GetPublished(id uint64) (configurationversion.ConfigurationVersion, error) {
	return r.get("configuration_id=? AND state='Published'", key(id))
}

func (r versions) get(filter string, args ...any) (configurationversion.ConfigurationVersion, error) {
	value, err := scanVersion(r.tx.QueryRowContext(r.ctx, "SELECT "+versionColumns+" FROM versions WHERE "+filter, args...))
	if errors.Is(err, sql.ErrNoRows) {
		err = configurationversion.ErrConfigurationVersionNotFound
	}
	return value, err
}

func (r versions) ListByConfiguration(id uint64) ([]configurationversion.ConfigurationVersion, error) {
	return listRows(r.repository, "SELECT "+versionColumns+" FROM versions WHERE configuration_id=? ORDER BY number", scanVersion, key(id))
}

func (r versions) Update(value configurationversion.ConfigurationVersion) (configurationversion.ConfigurationVersion, error) {
	content, err := encodeVersion(value)
	if err != nil {
		return configurationversion.ConfigurationVersion{}, err
	}
	result, err := r.tx.ExecContext(r.ctx, "UPDATE versions SET state=?, payload=?, updated_at=? WHERE id=? AND configuration_id=? AND number=?",
		value.State, content, value.UpdatedAt.Format(time.RFC3339Nano), key(value.ID), key(value.ConfigurationID), value.Number)
	return value, requireRow(result, err, configurationversion.ErrConfigurationVersionNotFound)
}

func (r versions) UpdateBatch(values []configurationversion.ConfigurationVersion) error {
	for _, value := range values {
		if _, err := r.Update(value); err != nil {
			return err
		}
	}
	return nil
}

func (r versions) Delete(id uint64) error {
	result, err := r.tx.ExecContext(r.ctx, "DELETE FROM versions WHERE id=?", key(id))
	return requireRow(result, err, configurationversion.ErrConfigurationVersionNotFound)
}
