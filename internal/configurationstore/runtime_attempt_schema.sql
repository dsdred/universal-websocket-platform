
CREATE TABLE runtime_attempts (
    instance_id TEXT NOT NULL REFERENCES runtime_instances(id) ON DELETE RESTRICT,
    id TEXT NOT NULL CHECK (length(id) BETWEEN 1 AND 64),
    ordinal INTEGER NOT NULL CHECK (ordinal > 0),
    version_id BLOB NOT NULL REFERENCES versions(id) ON DELETE RESTRICT,
    execution_generation TEXT CHECK (length(execution_generation) BETWEEN 1 AND 64),
    phase TEXT NOT NULL CHECK (phase IN ('claimed', 'launching', 'running', 'stopping', 'stopped', 'failed')),
    ready INTEGER NOT NULL DEFAULT 0 CHECK (ready IN (0, 1)),
    stop_claimed_from TEXT CHECK (stop_claimed_from IN ('claimed', 'launching', 'running')),
    terminal_basis TEXT CHECK (terminal_basis IN ('OwnerShutdownCompleted', 'NoHostProduced')),
    CHECK ((phase IN ('stopped', 'failed')) = (terminal_basis IS NOT NULL)),
    CHECK (terminal_basis IS NOT 'OwnerShutdownCompleted' OR execution_generation IS NOT NULL),
    CHECK (phase <> 'running' OR ready = 1),
    CHECK (ready = 0 OR execution_generation IS NOT NULL),
    PRIMARY KEY (instance_id, id),
    UNIQUE (instance_id, ordinal)
) STRICT;

CREATE UNIQUE INDEX one_active_runtime_attempt ON runtime_attempts(instance_id)
    WHERE terminal_basis IS NULL;

