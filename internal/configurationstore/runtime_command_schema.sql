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
