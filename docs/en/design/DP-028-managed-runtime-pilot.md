# DP-028 — Managed Runtime Pilot

[Russian version](../../ru/design/DP-028-managed-runtime-pilot.md)

- **Design Status:** Approved by the Owner for TASK-162.
- **Implementation Status:** Implemented and published in TASK-162. See the [task record](../../tasks/TASK-162-RUNTIME-MANAGEMENT.md) for verified scope and acceptance.
- **Scope:** initial single-node in-process Start, Stop, Runtime observation and exact command result.

## 1. Production admission

ARCH-004 §19 applies. This approval permits only the pilot defined here after
its durable identity, durable commands, exact authorization, safe result
projection, cleanup and crash barrier have passed verification. The existing
DP-014/DP-019 execution-generation precondition also applies. See §6 for the
cross-platform composition prerequisite. Recovery,
reconciliation, replacement, rollback, automatic restart, process supervision
and expanded diagnostics remain deferred. Runtime Lifecycle Owner holds the
Host, Runtime Launcher constructs it, and the Host owns the listener, sessions
and detached immutable Snapshot. Configuration services own declarative state.

One durable opaque Runtime Instance ID belongs to one Workspace and
Configuration for its lifetime. Different Configurations can run concurrently.
The first accepted Start creates the Instance atomically with the command.
Every newly admitted launch gets a fresh Launch Attempt ID. A Runtime Instance
can have at most one active attempt. Observation never provisions identity.
PID, address and ConfigurationVersion are not operational identity.

## 2. Durable command and version cuts

Use the configuration database connection, transaction boundary and exclusive
process ownership. The v2-to-v3 migration adds operational instances, attempts,
command claims and safe results. Preserve authoring history, codec, ETags,
operator verifier and separate containment storage. Verify migration from a
database initialized by the stock TASK-161 binary and transaction rollback.

After operator authorization and exact parent lookup, replay first by exact
Workspace, Configuration, Instance, operation and opaque command key. For a first
Start, the unique Configuration association resolves the Instance or establishes
it inside the same transaction. The canonical intent records the exact version
for Start and the exact expected attempt for Stop. A matching claim replays
its pending or terminal facts without delegating Host work. A conflicting
intent fails. Replay precedes re-checking current Published eligibility. A new
Start checks exact version scope and current Published eligibility without
loading or compiling the payload, then claims the durable command. Only the
claim winner may invoke the existing managed Start path. An indeterminate
claim remains fenced. The attempt identity comes from Owner.PrepareStart.
After the early pending-Stop gate, that exact attempt and version are published
at the expected aggregate revision. The returned revision is passed into
conditional binding to the composition-owned execution generation. Confirm the
binding and pass the final Stop-versus-Continue gate before LoadExact. A stale,
conflicting or indeterminate cut cannot start preparation. IDs are never
reassigned.

The version selection cut is the later successful transactional LoadExact of
the requested Published version. If Publish or Archive changes its state before
LoadExact, the load refuses it. A successful load yields detached input to the existing
Builder and pins the resulting Snapshot for the attempt. Publish V2 may
archive V1 while V1 is still running. Neither Publish nor Archive owns any
Runtime mutation. Configuration Delete conflicts once an Instance is associated,
even without an active Host. Resolve Delete and first Start via the same
transactional boundary. Future work will define Runtime Instance deletion,
Configuration deletion after retirement and operational history retention.

## 3. Lifecycle, outcomes and restart

Extend the Owner-linked flow and pending-Stop rendezvous. Confirm Running only
after Ready. Stop targets the exact attempt and shares its existing shutdown
operation. The exact-attempt pilot exposes no pre-Owner Stop with a fabricated
attempt. The admitted Stop claimant alone uses the existing pending-Stop
rendezvous if applicable. A Stop that wins the Owner cut before Ready prevents
Running publication. Apply revision-conditional Owner publication to Running,
Stop claim and terminal outcomes. Atomically record terminal phase, the next
aggregate revision and one immutable basis: OwnerShutdownCompleted after exact
Host shutdown or NoHostProduced after exact Owner proof. StopFailed or
unproven cleanup retains ownership and fences another Start. Timeout or disconnect ends the HTTP wait
without canceling an accepted command.

The Owner receives a narrow terminal listener signal tied to its exact attempt
and closes admission and performs Host cleanup. Ignore stale signals and keep
per-connection handshake failures outside this signal. The state view separates
the last observed lifecycle, result, confirmed bind ownership, and current
Control Service availability. Runtime reachability is not actively probed.

Shutdown closes new command admission, drains and stops accepted attempts within
the existing ten-second Control Service shutdown budget, then closes SQLite and
releases ownership. Record Stopped only when the exact terminal basis proves
shutdown or that no Host was produced. On a subsequent process open, unfinished
attempts or commands fence Runtime mutations for that exact Instance and block
Configuration Delete. Configuration authoring and unrelated Runtime execution
remain available. This covers a crash after a claim but before delegation and
one after lifecycle work but before the terminal command commit. A restart
never recreates a command permit or resumes the unfinished command. Apply a global
Runtime barrier only when the shared operational storage or admission boundary
cannot be validated. Historical Running is shown as history. Restart does not
restore WSS or operator sessions. Unfencing belongs to future reconciliation.

## 4. Protected HTTP and UI

Use the existing TASK-161 policy and Operator Principal before scope lookup,
claim, replay or observation. The protected resources under
`/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/runtime` are:

| Method | Suffix | Contract |
| --- | --- | --- |
| GET | none | Detached configuration-scoped Runtime view, including absence |
| POST | /start | JSON commandKey, versionId, and instanceId when applicable |
| POST | /stop | JSON commandKey, instanceId and expectedAttemptId |
| GET | /commands/{operation}/{commandKey} | Exact result scoped to this Configuration's unique Instance |

IDs whose range exceeds a safe JavaScript integer use opaque strings. Command keys
are bounded opaque, non-secret path-safe tokens. Use no-store and the existing
exact Origin and CSRF controls for browser mutations. Return 200 for observations
and terminal results, 202 for a confirmed pending claim, 400 for malformed
requests, 401/403 for authentication/policy/CSRF, 404 for absent or mismatched
scope, 409 for conflicting key, lifecycle or attempt, 422 for a known
inapplicable version/profile, and 503 for proved admission unavailability.
After claim, projection allowlists the operation result and reason under
DP-018. Unknown is distinct from failure and absence does not prove no claim.
A browser retains the key and refreshes the exact result; neither timeout nor
login recovery automatically submits a mutation.

Studio uses the existing version endpoints to edit listener, TLS and authentication
references. Dashboard displays Published and Running Version, Instance and Attempt
IDs, lifecycle, confirmed bind, protocol, last safe outcome and any admission
barrier. It offers Start, Stop and Refresh with bounded observation. Stop during
Start requires a confirmed exact attempt.

## 5. WSS profile and material

Admit a WSS listener bound to an explicit interface address. The pilot refuses
wildcard bind without changing the DSL or Runtime foundation. Show the confirmed
bind. Show a client WSS URL only from explicitly provided deployment data that
matches the certificate. Bind does not prove reachable service.

Use TLS certificate chain, private key and one required API-key provider,
using the X-API-Key handshake header. Authentication occurs before Upgrade.
Use the existing Router and legacy EchoHandler for the no-routing compatibility
path or explicit legacy reference. Unresolved handlers fail before bind. WS
and JWT foundation behavior remains available to its existing callers.

An OS-admin-managed local manifest maps exact Secret References to bounded regular
files confined to one approved directory. Use secure rooted file access with
Windows/Linux tests for reparse points, aliasing and escape, plus deployment
access controls. Before binding, resolve all required material into attempt-local
consumer memory with defensive copies. The API-key preflight and handshake
use the same pinned bytes. File changes apply only to a new explicit Start.
Raw paths and secrets do not enter DSL, Snapshot, database, command records,
responses, UI, URLs or logs.

### Deployment and client

1. Provision the exclusive containment deployment as specified in
   [DP-023](DP-023-runtime-process-containment-bootstrap.md). Set
   `UWP_RUNTIME_CONTAINMENT_DESCRIPTOR` to the absolute path of its descriptor.
2. As the deployment administrator, set `UWP_RUNTIME_SECRETS_ROOT` to the absolute
   private directory and `UWP_RUNTIME_SECRETS_MANIFEST` to the absolute path of
   a UTF-8 JSON object such as
   `{"tls/cert":"cert.pem","tls/key":"key.pem","auth/client":"client.key"}`.
   The object keys are exact Secret References. Values are relative file names
   under the root. Use forward slashes for nested files and a separate regular
   file for each material. The manifest is limited to 64 KiB, each secret file to
   1 MiB, and the API key to 4096 visible ASCII bytes. Store the key without a
   final newline.
3. On Linux, restrict directory traversal and file reads to the deployment
   administrator and service identity. Use owner-only permissions (0700
   directories and 0600 files) for a dedicated same-owner deployment, or grant
   the service read and traversal through a dedicated group. The approved root
   must be on the local filesystem. Descendant mount points, symbolic links and
   hard-linked files are refused. On Windows, use a local NTFS directory with a
   restricted ACL. Give Administrators or the deployment identity write access
   and the service identity read and traverse access. Remove inherited access
   for general users. Use ordinary directories and files without junctions,
   reparse points or hard links. Prevent untrusted writes to the approved root,
   its ancestry and the manifest on both platforms.
4. Sign in to Studio. Set the Draft listener to its explicit interface IP,
   enter the certificate chain and private-key references under TLS, and the
   required key reference under API key. Save each changed section and Publish.
   In Dashboard select the Configuration, Start the Published version and
   confirm the exact Attempt and bind.
5. Connect an external WSS client to the deployment DNS name or IP and the
   `/ws` path. Trust the issuer, verify the certificate's name and send the
   `X-API-Key` handshake header from the client's secret store. The Dashboard
   exposes confirmed bind and protocol. Client addressing and firewall access
   are deployment responsibilities. Stop the exact Attempt from Dashboard.

## 6. Cross-platform execution-generation admission

DP-014 §10, DP-016 §18 and DP-019 §16 require a composition-owned execution
generation before Load. DP-022 §§8–10 require an exclusive process containment
capability for that generation. TASK-162 Slice 0 provides the bounded Windows
and Linux prerequisite. The stock Control Service acquires the capability and
validates live authority through [DP-023](DP-023-runtime-process-containment-bootstrap.md).
A process-local token or a SQLite lock released by application code cannot
substitute for the approved capability or prove termination. All DP-022
guarantees still apply.

## TASK-163 recovery deployment (approved, in progress)

Recovery requires the storage provenance described in [ADR-0006](../adr/0006-persistent-configuration-storage.md).
For a new deployment, create the database with `--init-storage` in the
protected operational directory. For an existing TASK-162 database, shut
down the service and establish independent continuity from trusted deployment
history before accepting the original file for upgrade. Record the observed
native identity with `control-service runtime-storage observe` using the
deployment's `UWP_STORAGE_PATH` and `UWP_RUNTIME_CONTAINMENT_DESCRIPTOR`.
This command acquires the store lock without opening SQLite. It reports facts
about the file it inspected. The administrator must confirm the known history
before recording the expectation in protected deployment configuration.

Use a separate restricted service identity with write access to the database
and its rollback journal and with no rights to replace the database or any
ancestor. For example, on WSL2/ext4 the administrator can own the database in an
administrator-owned sticky directory while providing the service group write
access. On NTFS, the service needs file write and journal creation and cleanup
rights, with no database delete or parent delete-child permission. Keep the
containment descriptor outside the mutable data directory and protect it from
service changes. Verify those permissions and preserve the original database
and valid journal through upgrade. Invalidate qualification on known mount
changes, including remounts. On WSL2, a recycled legacy kernel mount ID can
hide a change if protected deployment maintenance was bypassed.

The Recovery startup wiring and the v3-to-v4 migration have their own acceptance
gates. The existing pilot remains at the TASK-162 Runtime behavior until those
gates have passed.

### Recovery observation

The existing operator-only Runtime GET may return a `recovery` object for
qualified v4 storage. `verified_release` records a confirmed Recovery
release. `deferred` means the current admission check is closed. An optional
`historicalAttemptId` and `historicalBasis` describe the prior Attempt and
remain separate from the current Attempt, Running Version and confirmed
listener. Dashboard renders the distinction in English and Russian.

Refresh, command observation and restoration of the operator session use
read-only requests. Start requires an explicit operator action, a Published
version and open admission. Stop targets the exact current eligible Attempt.
The admission cut still rechecks the relevant facts independently of the GET.
