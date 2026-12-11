package configurationstore

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/workspace"
)

type workspaces struct{ repository }

var _ workspace.WorkspaceRepository = workspaces{}

const workspaceColumns = "id, name, description, created_at, updated_at"

func scanWorkspace(row scanner) (value workspace.Workspace, err error) {
	var id []byte
	var created, updated string
	if err := row.Scan(&id, &value.Name, &value.Description, &created, &updated); err != nil {
		return value, err
	}
	value.ID, err = decodeKey(id)
	if err != nil {
		return value, err
	}
	value.CreatedAt, value.UpdatedAt, err = readTimes(created, updated)
	return value, err
}

func (r workspaces) Exists(_ context.Context, id uint64) (bool, error) {
	var exists bool
	err := r.tx.QueryRowContext(r.ctx, "SELECT EXISTS(SELECT 1 FROM workspaces WHERE id=?)", key(id)).Scan(&exists)
	return exists, err
}

func (r workspaces) Create(value workspace.Workspace) (workspace.Workspace, error) {
	id, err := r.allocateID("workspace")
	if err != nil {
		return workspace.Workspace{}, err
	}
	_, err = r.tx.ExecContext(r.ctx, "INSERT INTO workspaces ("+workspaceColumns+") VALUES (?,?,?,?,?)",
		key(id), value.Name, value.Description, value.CreatedAt.Format(time.RFC3339Nano), value.UpdatedAt.Format(time.RFC3339Nano))
	value.ID = id
	return value, err
}

func (r workspaces) Get(id uint64) (workspace.Workspace, error) {
	value, err := scanWorkspace(r.tx.QueryRowContext(r.ctx, "SELECT "+workspaceColumns+" FROM workspaces WHERE id=?", key(id)))
	if errors.Is(err, sql.ErrNoRows) {
		err = workspace.ErrWorkspaceNotFound
	}
	return value, err
}

func (r workspaces) List() ([]workspace.Workspace, error) {
	return listRows(r.repository, "SELECT "+workspaceColumns+" FROM workspaces ORDER BY id", scanWorkspace)
}

func (r workspaces) Update(value workspace.Workspace) (workspace.Workspace, error) {
	result, err := r.tx.ExecContext(r.ctx, "UPDATE workspaces SET name=?, description=?, updated_at=? WHERE id=?",
		value.Name, value.Description, value.UpdatedAt.Format(time.RFC3339Nano), key(value.ID))
	return value, requireRow(result, err, workspace.ErrWorkspaceNotFound)
}

func (r workspaces) Delete(id uint64) error {
	result, err := r.tx.ExecContext(r.ctx, "DELETE FROM workspaces WHERE id=?", key(id))
	return requireRow(result, err, workspace.ErrWorkspaceNotFound)
}
