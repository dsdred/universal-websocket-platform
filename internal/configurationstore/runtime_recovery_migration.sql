CREATE TABLE main.uwp_recovery_v3_attempts AS
SELECT instance_id, id, ordinal, version_id, execution_generation, phase, ready, stop_claimed_from, terminal_basis
FROM main.runtime_attempts;

CREATE TABLE main.uwp_recovery_v3_commands AS
SELECT instance_id, operation, command_key, claim_generation, start_version, start_attempt, expected_attempt,
       outcome, outcome_reason, outcome_attempt
FROM main.runtime_commands;

DROP TABLE main.runtime_commands;
DROP TABLE main.runtime_attempts;
