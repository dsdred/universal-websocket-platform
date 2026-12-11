# ADR 0007: Operator Security

[Russian version](../../ru/adr/0007-operator-security.md)

## Status

Accepted by the Owner for TASK-161.

## Context

Control Service manages durable configuration and version history. A Workspace
identifier scopes resources but confers no authority. Risk includes
unauthorized reads and destructive actions, browser cross-site requests, stolen
sessions, password guessing, unsafe proxy metadata, and disclosure of secrets
through logs or storage. The pilot trusts the host administrator and a same-host
TLS proxy. Host takeover, multi-tenancy, and production-grade security
certification are outside its claims.

## Decision

Use one global local administrator. The offline operator init and
reset-password commands use the ADR-0006 exclusive database lock and a terminal
with echo disabled. Initialization migrates schema v1 and creates the verifier
in one transaction. Schema v2 adds one operator security table. Domain payloads
and codec are preserved. Normal startup requires a valid verifier before bind.
A pre-migration binary refuses schema v2.

Use versioned Argon2id with a 16-byte random salt, a 32-byte verifier, 19 MiB,
two iterations and one lane. Enforce at least 15 Unicode code points and at most
1024 UTF-8 bytes without truncation. Bound login input, attempt rate and
concurrent hashes. Keep credentials and session secrets out of logs.

Sessions are opaque 256-bit identifiers, held on the server for 30 minutes idle
and no more than eight hours. Authenticated mutations renew idle time.
Background reads do not renew it. Sign-in rotates the identifier. Logout
revokes the specific session. Restart and offline credential rotation revoke
all sessions. The access policy consumes a Principal separate from domain and
WebSocket client identity. Requests already authorized can complete while a
concurrent logout revokes subsequent authorization.

An outer HTTP policy checks the exact Host and protects all routes by default.
Only the exact login endpoints, minimal health endpoint and login assets are
public. Login binds an expiring one-time CSRF challenge to its pre-session
cookie. Authenticated unsafe requests including logout require the exact Origin
and the session CSRF token. The API returns JSON 401 or 403 and retains domain
status codes after access succeeds. Session data and sensitive UI use no-store.

Only loopback bind is supported. Local development uses HTTP on its configured
loopback origin. Internal deployment uses a canonical HTTPS origin through a
same-host TLS proxy. The proxy preserves the selected Host and has no identity
authority. Forwarding and identity headers confer no authority. Cookies are
HttpOnly, SameSite=Strict, host-only and use Path=/; HTTPS uses a __Host- name and
Secure. CSP limits scripts and style sources, and framing is denied.

## Consequences

The browser needs a new session after restart. An inaccessible or invalid
operator record prevents HTTP startup. Local access to the database and to the
host remains sensitive. A restore of an older backup must be followed by
offline credential rotation before serving. Programmatic tokens, a remote
proxy, RBAC and a public Runtime management surface require separate decisions.
