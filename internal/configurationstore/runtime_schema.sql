CREATE TABLE runtime_instances (
    id TEXT PRIMARY KEY CHECK (length(id) BETWEEN 1 AND 64),
    configuration_id BLOB NOT NULL UNIQUE REFERENCES configurations(id) ON DELETE RESTRICT,
    revision BLOB NOT NULL CHECK (length(revision) = 8 AND revision <> zeroblob(8)),
    desired TEXT NOT NULL CHECK (desired IN ('stopped', 'started')),
    actual TEXT NOT NULL CHECK (actual IN ('stopped', 'claimed', 'running', 'stopping', 'failed'))
) STRICT;
