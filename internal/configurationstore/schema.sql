PRAGMA application_id = 0x55575043;
PRAGMA user_version = 1;

CREATE TABLE store_metadata (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    codec_version INTEGER NOT NULL CHECK (codec_version >= 1)
) STRICT;
INSERT INTO store_metadata VALUES (1, 1);

CREATE TABLE counters (
    kind TEXT PRIMARY KEY CHECK (kind IN ('workspace', 'configuration', 'version')),
    last_id BLOB NOT NULL CHECK (length(last_id) = 8)
) STRICT;
INSERT INTO counters VALUES ('workspace', zeroblob(8)), ('configuration', zeroblob(8)), ('version', zeroblob(8));

CREATE TABLE workspaces (
    id BLOB PRIMARY KEY CHECK (length(id) = 8 AND id <> zeroblob(8)),
    name TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
) STRICT;

CREATE TABLE configurations (
    id BLOB PRIMARY KEY CHECK (length(id) = 8 AND id <> zeroblob(8)),
    workspace_id BLOB NOT NULL REFERENCES workspaces(id) ON DELETE RESTRICT,
    name TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    revision BLOB NOT NULL CHECK (length(revision) = 8 AND revision <> zeroblob(8)),
    last_number INTEGER NOT NULL DEFAULT 0 CHECK (last_number BETWEEN 0 AND 4294967295)
) STRICT;
CREATE INDEX configurations_by_workspace ON configurations(workspace_id, id);

CREATE TABLE versions (
    id BLOB PRIMARY KEY CHECK (length(id) = 8 AND id <> zeroblob(8)),
    configuration_id BLOB NOT NULL REFERENCES configurations(id) ON DELETE CASCADE,
    number INTEGER NOT NULL CHECK (number BETWEEN 1 AND 4294967295),
    state TEXT NOT NULL CHECK (state IN ('Draft', 'Validated', 'Published', 'Archived')),
    payload BLOB NOT NULL CHECK (length(payload) > 0),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE (configuration_id, number)
) STRICT;
CREATE UNIQUE INDEX one_published_version ON versions(configuration_id) WHERE state = 'Published';
