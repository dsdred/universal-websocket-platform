# ADR 0006: Persistent Configuration Storage

[Russian version](../../ru/adr/0006-persistent-configuration-storage.md)

## Status

Accepted by the Owner for TASK-160.

## Context

Control Service needs to retain Workspace, Configuration and complete
ConfigurationVersion history across process restarts. ADR-0002 and ARCH-005
continue to govern the authoring and Runtime source contracts. TASK-159 governs
conditional Configuration metadata writes.

## Decision

Use an embedded SQLite database and the CGO-free modernc.org/sqlite driver on
Windows and Linux. The tables store typed identities, parent keys, version
numbers and lifecycle states. A versioned codec preserves the complete nested
DSL payload, including collection order, empty and absent values, and Secret
References. Schema version, codec version and DSL version are independent.

Keep Service rules and Repository interfaces. Bind all repositories used by
one operation to the same SQL transaction. Scope and existence checks, ID and
version counters, metadata comparison and mutation, and both publication
writes share their operation's transaction. Foreign keys restrict Workspace
deletion and cascade explicit Configuration deletion to its versions.
Constraints enforce unique IDs, scoped version numbers and at most one
Published version. The persistent Loader source observes the exact Published
version and parent chain in a single read transaction.

Store positive uint64 IDs as fixed-width eight-byte big-endian keys. Allocate
them from separate durable high-water counters. Keep a durable uint32 version
counter per Configuration and a durable metadata revision per Configuration.
Allocate and write atomically, and fail on exhaustion. A fresh cryptographically
random key on each service open namespaces strong, opaque ETags derived from the
record identity and revision. Within a process a no-op preserves the token.
Restart and opening a restored copy use a new key without updating metadata.

Require an absolute local UWP_STORAGE_PATH. An explicit --init-storage command
creates a new database exclusively. Normal startup opens an existing file,
acquires ownership, checks the application identity and schema, runs supported
migrations transactionally, and verifies integrity before binding HTTP. A
failed open stops startup. Memory repositories remain available for tests and
explicit development compositions.

One process owns the physical database file through an OS lock. Resolve
supported aliases to a local path and reject multiply-linked files and
unsupported path types. Use one configured SQL connection, foreign_keys=ON,
journal_mode=DELETE, synchronous=EXTRA and bounded lock waiting. Release the
lock after the database closes. Runtime containment retains its separate ledger.

## TASK-162 extension

The Owner approved the v2-to-v3 extension of the existing database and transaction ownership for the bounded in-process Runtime pilot. Its operational identity and command records preserve the existing configuration codec and constraints and do not share the containment ledger. See [DP-028](../design/DP-028-managed-runtime-pilot.md).

## TASK-163 extension

The Owner approved a bounded SQLite v4 upgrade for Runtime Recovery. Deployment
provenance is required before automatic reconciliation. The protected deployment
configuration carries an independent expectation for the exact containment
deployment and domain, approved local storage root and physical SQLite file.
Compare that expectation with the actual file under the exclusive lock before
opening it for the upgrade. Application identity, schema, integrity and the
ledger generation chain continue to establish their existing facts.

For new storage, the deployment administrator records the native identity from
the newly and exclusively initialized file in the protected configuration. For
an existing v3 deployment, the administrator must establish continuity from a
trusted provisioning or upgrade history independently of the SQLite contents.
A supported upgrade preserves the original physical file and keeps the prior
service stopped during the handoff. The deployment keeps the database, its
journal and their path ancestry protected from unauthorized changes. The
service identity and untrusted identities must be unable to replace the database
path or its ancestors. Authorized path, file or mount changes require exclusive
maintenance, including stopping the service, invalidating the old expectation
and qualifying the new deployment state before Runtime admission. Maintain this
namespace stability for the life of the SQL connection, which opens by path.
Path equality checks alone cannot prove which object the SQL driver opened.

Windows requires local fixed NTFS, matching root and volume/file identity and
creation time, and ordinary paths with no reparse points. WSL2 requires the
qualified boot and network namespace, ext4 and a matching mount and file handle
that includes the inode generation. Reject hard links and unverifiable identity
on both platforms. A known restore, copy, replacement or breach invalidates
automatic admission until trusted qualification. A same-file administrative
overwrite, volume rollback or coordinated restore of trusted local sources
can escape these checks. The pilot makes no freshness guarantee for those cases.

The upgrade preserves configuration history, credentials, operational identity,
command history and the existing ETag contract. SQLite migrations are atomic.
The Containment Ledger continues to own execution authority and has an
independent transaction boundary.

For a migration or v4 service launch, the deployment administrator injects the
independently established identity as a JSON value in
`UWP_RUNTIME_STORAGE_EXPECTATION` through the protected launch configuration.
The service account must have no authority to alter that launch configuration
or the protected containment descriptor. The value identifies the original
operational file after trusted qualification. The service verifies the file
it actually holds. `runtime-storage observe` supplies evidence for the
administrator, and `runtime-storage migrate` requires the existing independent
expectation with the previous service stopped. An alternate invocation with
caller-selected environment is outside the trusted deployment history.

## Consequences

SQLite enforces relational invariants within an embedded deployment. bbolt
would require application-owned relational indexes and checks. PostgreSQL
would add a separate server and remains an option through the same domain
transaction boundary. One SQLite owner and one connection serialize access.

The acceptance model covers controlled restart and process termination,
including a commit whose HTTP response was lost. Subsequent reads resolve
uncertain outcomes. Media failure, OS crash, power loss and a complete
backup/restore workflow need separate operational proof.
