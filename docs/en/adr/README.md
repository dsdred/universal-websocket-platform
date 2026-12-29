# Architecture Decision Records

This directory contains records of consequential architecture decisions.

Use sequential filenames such as `0001-short-decision-title.md`. Each ADR should include:

- Status
- Context
- Decision
- Consequences

Accepted ADRs are immutable historical records. If a decision changes, add a new ADR that supersedes the earlier record and update the internal decision index.

## Records

- [`0001-bootstrap-control-service.md`](0001-bootstrap-control-service.md) — bootstrap implementation of Control Service.
- [`0002-configuration-dsl.md`](0002-configuration-dsl.md) — ConfigurationVersion as the declarative Configuration DSL executed by Runtime.
- [`0003-runtime-architecture.md`](0003-runtime-architecture.md) — component-based Runtime architecture for executing immutable Configuration Snapshots.
- [`0004-handshake-runtime-dependencies.md`](0004-handshake-runtime-dependencies.md) — read-only Runtime capabilities for Handshake admission and lifecycle context.
- [`0005-production-runtime-observation.md`](0005-production-runtime-observation.md) — Draft proposal for sampled Runtime lifecycle observation, source evidence and validity; production admission blocked.
- [`0006-persistent-configuration-storage.md`](0006-persistent-configuration-storage.md) — SQLite configuration storage, transaction boundaries and operating profile.
- [ADR-0007](0007-operator-security.md) — operator access, credentials, sessions and deployment profiles.
- [ADR-0008](0008-http-request-reply-handler.md) — typed HTTP Request–Reply Handler, outbound admission, and execution guarantees.
