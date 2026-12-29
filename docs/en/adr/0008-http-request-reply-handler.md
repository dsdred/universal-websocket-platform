# ADR 0008: HTTP Request–Reply Handler

[Russian version](../../ru/adr/0008-http-request-reply-handler.md)

## Status

Architecture approved by the Owner for TASK-164. Implementation planned. Repeat Architecture Review and implementation authorization are separate gates.

## Context

The managed single-node WSS pilot needs a first typed integration Handler. Existing Router selection, Session ownership, immutable Published versions and Runtime Recovery provide its boundaries. This decision extends the original legacy-only scope in [DP-005](../design/DP-005-runtime-message-router.md) and [DP-028](../design/DP-028-managed-runtime-pilot.md) only for the Handler specified here.

## Decision

- ConfigurationVersion owns a typed Handler declaration. Routing continues to select by existing references and receives only resolved `message.Handler` bindings. Save and Publish validate new declarations and active references atomically. Exact Load and Builder produce a detached immutable Snapshot. Runtime composition verifies executability before bind. Legacy behavior and the canonical representation of old payloads are preserved. An old binary rejects new payloads without writing or dropping fields.
- Deployment grants constrain the logical destination, actual peer and credential purpose. Only an authorized authoring contract exposes exact endpoint metadata and opaque references. Resolved credentials are pinned for use by one Attempt and never persist or appear in an API, Dashboard or log. The external service defines account rights. The operator is responsible for allowing the returned data to reach clients of the selected route. Copying a version to a Draft within the same Configuration copies a detached declarative value with its references. The new Draft acquires no operational authority.
- Outbound admission is owned by Runtime Host and uses the same synchronization point as closing Running admission at Stop. A Session-owned exchange retains responsibility for its bounded work until cleanup. Cancellation stops local work after the signal is observed. It does not establish an upstream rollback. Recovery does not resume a Session or repeat an HTTP operation.
- On a writable Session, a selected HTTP Handler can return one structured response. The protocol distinguishes Handler outcome, observed HTTP status and whether transmission was ruled out or the operation outcome remains unknown. Observed status survives a subsequent body read error. A missing reply or a 2xx status does not establish the business result. The platform does not automatically retry or replay requests and does not guarantee exactly-once execution.
- The MVP supports GET with fixed query, POST of original text/binary bytes, bounded Content-Type/Accept choices, Basic via Secret Reference or no authentication, and verified HTTPS including corporate CA trust. Processing is sequential within one Session. Limits cover time, body sizes and concurrency. The MVP uses a fresh HTTP/1.1 connection for each request and ignores redirects and proxy environment variables. Bearer, API Key, cleartext HTTP and connection reuse are deferred. Later additions must preserve the egress and execution guarantees and need no redesign of Router or the base Handler contract.

## Consequences

The [Architecture Revision](../../tasks/TASK-164-ARCHITECTURE-REVISION.md) defines the binding, protocol and verification requirements for the six planned slices. Studio supplies the authoring flow in English and Russian. Dashboard displays a safe summary of configuration and lifecycle. The managed pilot and its existing Recovery qualification remain the deployment boundary.
