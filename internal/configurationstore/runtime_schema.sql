CREATE TABLE runtime_instances (
    id TEXT PRIMARY KEY CHECK (length(id) BETWEEN 1 AND 64),
    configuration_id BLOB NOT NULL UNIQUE REFERENCES configurations(id) ON DELETE RESTRICT,
    revision BLOB NOT NULL CHECK (length(revision) = 8 AND revision <> zeroblob(8)),
    desired TEXT NOT NULL CHECK (desired IN ('stopped', 'started')),
    actual TEXT NOT NULL CHECK (actual IN ('stopped', 'claimed', 'running', 'stopping', 'failed'))
) STRICT;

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

CREATE TABLE runtime_commands (
    instance_id TEXT NOT NULL REFERENCES runtime_instances(id) ON DELETE RESTRICT,
    operation TEXT NOT NULL CHECK (operation IN ('start', 'stop')),
    command_key TEXT NOT NULL CHECK (length(command_key) BETWEEN 1 AND 128),
    claim_generation TEXT NOT NULL CHECK (length(claim_generation) BETWEEN 1 AND 64),
    start_version BLOB REFERENCES versions(id) ON DELETE RESTRICT,
    start_attempt TEXT CHECK (start_attempt IS NULL OR operation = 'start'),
    expected_attempt TEXT CHECK (length(expected_attempt) BETWEEN 1 AND 64),
    outcome TEXT CHECK (outcome IN ('succeeded', 'failed', 'conflict', 'stopped_before_running', 'satisfied')),
    outcome_reason TEXT CHECK (length(outcome_reason) BETWEEN 1 AND 64),
    outcome_attempt TEXT CHECK (length(outcome_attempt) BETWEEN 1 AND 64),
    CHECK ((operation = 'start' AND start_version IS NOT NULL AND expected_attempt IS NULL)
        OR (operation = 'stop' AND start_version IS NULL AND expected_attempt IS NOT NULL)),
    CHECK (outcome IS NOT NULL OR (outcome_reason IS NULL AND outcome_attempt IS NULL)),
    FOREIGN KEY (instance_id, start_attempt) REFERENCES runtime_attempts(instance_id, id) ON DELETE RESTRICT,
    PRIMARY KEY (instance_id, operation, command_key)
) STRICT;

CREATE UNIQUE INDEX one_unresolved_runtime_command_per_operation ON runtime_commands(instance_id, operation)
    WHERE outcome IS NULL;
