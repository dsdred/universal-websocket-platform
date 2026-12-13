CREATE TABLE runtime_recovery_claims (
    instance_id TEXT NOT NULL REFERENCES runtime_instances(id) ON DELETE RESTRICT,
    id TEXT NOT NULL CHECK (length(id) BETWEEN 1 AND 64),
    ordinal INTEGER NOT NULL CHECK (ordinal > 0),
    creation_generation TEXT NOT NULL CHECK (length(creation_generation) BETWEEN 1 AND 64),
    issuer_incarnation TEXT NOT NULL CHECK (length(issuer_incarnation) = 32),
    assessment BLOB NOT NULL CHECK (length(assessment) > 0),
    progress_inventory BLOB CHECK (length(progress_inventory) = 32),
    issuer_generation TEXT NOT NULL CHECK (length(issuer_generation) BETWEEN 1 AND 64),
    revision BLOB NOT NULL CHECK (length(revision) = 8 AND revision <> zeroblob(8)),
    instance_revision BLOB NOT NULL CHECK (length(instance_revision) = 8 AND instance_revision <> zeroblob(8)),
    stage TEXT NOT NULL CHECK (stage IN ('claimed', 'attempt_resolved', 'commands_resolved', 'released')),
    UNIQUE (instance_id, ordinal),
    PRIMARY KEY (instance_id, id)
) STRICT;

CREATE UNIQUE INDEX one_unresolved_recovery_claim ON runtime_recovery_claims(instance_id)
    WHERE stage <> 'released';

CREATE TABLE runtime_recovery_takeovers (
    instance_id TEXT NOT NULL,
    claim_id TEXT NOT NULL,
    prior_revision BLOB NOT NULL CHECK (length(prior_revision) = 8 AND prior_revision <> zeroblob(8)),
    prior_generation TEXT NOT NULL CHECK (length(prior_generation) BETWEEN 1 AND 64),
    prior_incarnation TEXT NOT NULL CHECK (length(prior_incarnation) = 32),
    new_revision BLOB NOT NULL CHECK (length(new_revision) = 8 AND new_revision <> zeroblob(8)),
    new_generation TEXT NOT NULL CHECK (length(new_generation) BETWEEN 1 AND 64),
    new_incarnation TEXT NOT NULL CHECK (length(new_incarnation) = 32),
    FOREIGN KEY (instance_id, claim_id) REFERENCES runtime_recovery_claims(instance_id, id) ON DELETE RESTRICT,
    PRIMARY KEY (instance_id, claim_id, new_revision)
) STRICT;

CREATE TABLE runtime_v4_command_origins (
    instance_id TEXT NOT NULL,
    operation TEXT NOT NULL,
    command_key TEXT NOT NULL,
    issuer_generation TEXT NOT NULL CHECK (length(issuer_generation) BETWEEN 1 AND 64),
    issuer_incarnation TEXT NOT NULL CHECK (length(issuer_incarnation) = 32),
    instance_revision BLOB NOT NULL CHECK (length(instance_revision) = 8 AND instance_revision <> zeroblob(8)),
    FOREIGN KEY (instance_id, operation, command_key) REFERENCES runtime_commands(instance_id, operation, command_key) ON DELETE RESTRICT,
    PRIMARY KEY (instance_id, operation, command_key)
) STRICT;

CREATE TABLE runtime_v4_command_results (
    instance_id TEXT NOT NULL,
    operation TEXT NOT NULL,
    command_key TEXT NOT NULL,
    issuer_generation TEXT NOT NULL CHECK (length(issuer_generation) BETWEEN 1 AND 64),
    issuer_incarnation TEXT NOT NULL CHECK (length(issuer_incarnation) = 32),
    FOREIGN KEY (instance_id, operation, command_key) REFERENCES runtime_v4_command_origins(instance_id, operation, command_key) ON DELETE RESTRICT,
    PRIMARY KEY (instance_id, operation, command_key)
) STRICT;

CREATE TABLE runtime_v4_recovered_results (
    instance_id TEXT NOT NULL,
    operation TEXT NOT NULL,
    command_key TEXT NOT NULL,
    claim_id TEXT NOT NULL,
    FOREIGN KEY (instance_id, operation, command_key) REFERENCES runtime_v4_command_origins(instance_id, operation, command_key) ON DELETE RESTRICT,
    FOREIGN KEY (instance_id, claim_id) REFERENCES runtime_recovery_claims(instance_id, id) ON DELETE RESTRICT,
    PRIMARY KEY (instance_id, operation, command_key)
) STRICT;

CREATE TABLE runtime_v4_owner_state (
    instance_id TEXT PRIMARY KEY REFERENCES runtime_instances(id) ON DELETE RESTRICT,
    generation TEXT NOT NULL CHECK (length(generation) BETWEEN 1 AND 64),
    inventory BLOB NOT NULL CHECK (length(inventory) = 32)
) STRICT;

CREATE TABLE runtime_v4_owner_origins (
    instance_id TEXT NOT NULL REFERENCES runtime_instances(id) ON DELETE RESTRICT,
    attempt_id TEXT NOT NULL,
    operation TEXT NOT NULL CHECK (operation IN ('claim', 'bind', 'ready', 'stop', 'stop_failed', 'shutdown_completed', 'no_host_produced')),
    generation TEXT NOT NULL CHECK (length(generation) BETWEEN 1 AND 64),
    before_revision BLOB NOT NULL CHECK (length(before_revision) = 8 AND before_revision <> zeroblob(8)),
    after_revision BLOB NOT NULL CHECK (length(after_revision) = 8 AND after_revision <> zeroblob(8)),
    FOREIGN KEY (instance_id, attempt_id) REFERENCES runtime_attempts(instance_id, id) ON DELETE RESTRICT,
    PRIMARY KEY (instance_id, after_revision)
) STRICT;

CREATE TABLE runtime_recovery_releases (
    instance_id TEXT NOT NULL,
    claim_id TEXT NOT NULL,
    claim_revision BLOB NOT NULL CHECK (length(claim_revision) = 8 AND claim_revision <> zeroblob(8)),
    instance_revision BLOB NOT NULL CHECK (length(instance_revision) = 8 AND instance_revision <> zeroblob(8)),
    release_generation TEXT NOT NULL CHECK (length(release_generation) BETWEEN 1 AND 64),
    FOREIGN KEY (instance_id, claim_id) REFERENCES runtime_recovery_claims(instance_id, id) ON DELETE RESTRICT,
    PRIMARY KEY (instance_id, claim_id)
) STRICT;

CREATE TABLE runtime_legacy_inventory (
    instance_id TEXT PRIMARY KEY REFERENCES runtime_instances(id) ON DELETE RESTRICT,
    fingerprint BLOB NOT NULL CHECK (length(fingerprint) = 32)
) STRICT;
