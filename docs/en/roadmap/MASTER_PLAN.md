# Universal WebSocket Platform Master Engineering Plan

[Russian version](../../ru/roadmap/MASTER_PLAN.md)

**Status:** Living engineering plan

This document describes the intended engineering evolution of Universal WebSocket Platform. It defines maturity stages, architectural epics, and release criteria without assigning dates, performance targets, or future subsystem APIs. It is neither a marketing roadmap, a release schedule, nor a task backlog.

## 1. Project Vision

Universal WebSocket Platform is an open-source platform for creating, configuring, deploying, and operating independent WebSocket servers without repeatedly writing infrastructure code.

Users describe server behavior through understandable Configuration and manage it through stable APIs. Runtime executes that Configuration predictably, with explicit Provider boundaries, isolated ownership of resources, and behavior that operators can explain before deployment.

The full product intent is defined in the [Project Vision](../../../spec/00-product/vision.md). This plan translates that intent into engineering maturity stages; it does not replace the Vision.

## 2. Current State

The repository currently contains an Alpha foundation rather than a production-ready platform. The implemented state is recorded in [`spec/current-state.md`](../../../spec/current-state.md) and assessed by the [Runtime Alpha Architecture Review](../reviews/runtime-alpha-review.md).

### Configuration

- [TASK-162](../../tasks/TASK-162-RUNTIME-MANAGEMENT.md), published through PR #175, delivers managed single-node WSS Runtime with exact Start/Stop, durable command and Attempt status, and crash fencing. See [DP-028](../design/DP-028-managed-runtime-pilot.md).
- [TASK-163](../../tasks/TASK-163-RUNTIME-RECOVERY-ARCHITECTURE.md), published through PR #176, delivers bounded Recovery on qualified SQLite v4 deployments with local fixed NTFS or qualified WSL2/ext4. Recovery reconciles exact prior execution facts and retains the barrier when proof is insufficient. A new Attempt requires explicit Start. See [ADR-0006](../adr/0006-persistent-configuration-storage.md#task-163-extension).
- [TASK-161](../../tasks/TASK-161-OPERATOR-SECURITY.md) adds operator sign-in for Control Service and an offline SQLite v2 migration. Local development uses loopback HTTP. Internal Server uses HTTPS through a same-host reverse proxy. See [ADR-0007](../adr/0007-operator-security.md).

- [TASK-143](../../tasks/TASK-143-STYLED-CONFIRMATION-DIALOGS.md) shipped EN/RU Studio confirmation dialogs for internal navigation and discarding Draft edits in PR #143. Native reload protection remains active. Owner Acceptance closed with 6/6 manual scenarios passing on port 18144.
- [TASK-141](../../tasks/TASK-141-CONTROL-THEMES.md) adds a shared Light/Dark button to Studio and Dashboard. The theme follows the OS when no Light or Dark preference is saved. Theme changes preserve Draft edits and issue no API requests. The [Owner Acceptance record](../../tasks/TASK-141-CONTROL-THEMES.md#owner-acceptance-closure) covers the published version.

- TASK-137 extends the existing-Draft editor with four listener timeout values through the existing timeout API. Listener address and Timeouts are saved separately to the same version; no implicit create/publish, backend or Runtime change. Dirty, pending and unknown-outcome guards apply to section switches. Concurrent writers have no revision/ETag/CAS protection.

- TASK-136 adds a bounded existing-Draft listener editor in Studio: scoped discovery/open and explicit host/port Save to the same Draft, with dirty-navigation guards and no implicit publication. Other configuration sections and all TASK-135 creation flows are preserved. Concurrent writers have no revision/CAS protection; exact gates are recorded in TASK-136.

- TASK-135 extends local/dev Studio with existing Workspace/Configuration selection and Draft-only creation in an existing Configuration. New Configuration in an existing Workspace preserves listener/publish flow. Existing APIs and in-memory/trusted-local boundaries remain; no Runtime integration. Exact verification/review is in its task record.

- Control Service stores Workspace, Configuration and ConfigurationVersion in a local SQLite database.
- ConfigurationVersion supports create, publish, and archive lifecycle operations.
- Listener, TLS, timeout, and Authentication metadata are represented in the Configuration DSL.
- Authentication metadata includes API Key, JWT, and Basic settings, with validation separated into a dedicated component.
- The original local-development Studio used the existing APIs for one
  create/configure/publish flow. Its initial in-memory, unauthenticated profile
  was limited to authoring and a WebSocket URL preview.

- The original embedded GET-only Dashboard browsed Workspace/Configuration/Version
  APIs and reported Control Service health, version state, listener settings and
  timestamps. The current operator-protected Control Service adds Runtime status,
  exact Start/Stop and bounded Recovery through TASK-161–163. A Published version
  and a confirmed Running Attempt are separate facts.

- [TASK-127](../../tasks/TASK-127-UWP-CONTROL-UI.md) published that UI:
  source `d19d7a112abc51725d0154e918c94f4793e9e265`, PR #128 merge
  `f37e523eab143ad9cec5c1281aae716d89438f5e`, source/merge tree
  `828917196a0134914d19982b1275a02e144dee4b`; P10 and P10R-127-001 PASS;
  terminal Consumed(P10) / NoneTerminal / Unissued. Historical record preserved.
- Current [TASK-129](../../tasks/TASK-129-README-DOCUMENTATION-REFRESH.md) is a
  bounded documentation-only refresh, projected In Progress; exact gates/subject
  resolve from its newest matching task envelope and independently recomputed
  manifest. Baseline: `f0a05eb29cf1b34b4c48dc3d7b675e3e517bfe9a`. Current README
  and mirrored local Quick Start documentation are being prepared with the existing
  approved full Viking logo, real Dashboard/Studio screenshots and actual launch/
  create-publish instructions. No production/API/Runtime change or task acceptance,
  commit or publication is claimed. Owner Commit/Publication gates remain separate.
- [TASK-128](../../tasks/TASK-128-VIKING-BRANDING.md) published presentation-only
  Viking branding: source `923e64c710460479ab64b8428f81bd5d0d51fb1e`, PR #129 merge
  `f0a05eb29cf1b34b4c48dc3d7b675e3e517bfe9a`, source/merge tree
  `727e7b19784a451107db14f6ae32fb6fe5a4c85c`; P10 and P10R-128-001 PASS;
  terminal Consumed(P10) / NoneTerminal / Unissued. Historical record preserved.
  Both pages use a transparent RGBA
  portrait PNG 128x128 at 40px and an opaque navy helmet favicon ICO 16/32/48 (`?v=128`).
  Two other embedded GET assets provide a genuine 256x256 full-face Windows ICO for
  a future shortcut (not installed) and the opaque full branding PNG 1254x1254.
  All four branding assets retain MIME/CSP/nosniff with no-cache; only img-src self
  is added to CSP. API, JavaScript flows and Runtime behavior remain unchanged.
  No Stage B, B1/B2, production C2/C3 or C2-Exposure activation; TASK-102 untouched,
  Gate 11 OPEN. Commit Gate and Publication Gate for TASK-129 remain unauthorized.

### Snapshot

- `runtimeconfig.Builder` accepts the neutral `DetachedLoadResult` and supports
  exactly `uwp.configuration` schema version 1.
- Runtime Snapshot contains complete ARCH-005 provenance, Listener,
  Authentication, and optional Routing data behind detached readers.
- Builder returns either one complete Snapshot or exhaustive deterministic
  blocking Diagnostics; nested mutable content is not shared with input,
  readers, or independent Builds.

### Listener and Connection

- Listener opens a TCP socket and runs an HTTP server.
- `GET /ws` performs an RFC 6455 Upgrade and transfers the connection through a Dispatcher.
- Handshake, read, write and idle timeouts are enforced. TLS v1 supports one
  startup-loaded certificate/key pair through Resolver, TLS1.2/1.3 and HTTP1 WSS;
  TLS preparation failures precede socket acquisition. No certificate reload/mTLS.

### Authentication

- Transport-neutral request, result, Principal, Provider, Factory, Registry, Service, and Bootstrap boundaries exist.
- Production API Key and HMAC JWT Providers and Factories exist.
- Secret values are resolved per Authentication attempt through Secret References.
- Authentication executes before WebSocket Upgrade; Basic and asymmetric JWT verification remain absent.

### Session, Message, and Echo

- Session owns an authenticated WebSocket connection, one read loop, and serialized writes.
- Runtime Message is transport-neutral and copies text or binary payload.
- Message Handler is independent of WebSocket transport.
- EchoHandler demonstrates inbound Message to Handler to `Session.Send` flow.

### Architecture

- [ADR-0002](../adr/0002-configuration-dsl.md) defines ConfigurationVersion as the Configuration DSL and Published source of truth.
- [ADR-0003](../adr/0003-runtime-architecture.md) defines the component Runtime model and explicit dependency injection.
- [ARCH-001](../architecture/ARCH-001-runtime-architectural-pattern.md) records the confirmed `Context -> Evaluation -> Decision -> Execution` pattern, ownership, lifecycle, and Boring Core.
- The Runtime Alpha Review verdict was **Ready with findings**. The Alpha scope included Runtime Host, startup validation, pre-Upgrade Authentication, the DP-005 Router, transactional Session handoff and Manager-aware shutdown. Loading and building were isolated at that point. The [TASK-162 pilot](../../tasks/TASK-162-RUNTIME-MANAGEMENT.md) now wires Exact Load, Snapshot Builder and Runtime launch within its managed WSS scope.

### Engineering Process

- TASK-012 hardened the existing Coordinator/Publisher workflow with a
  pre-work Task Contract, Existing Coverage Report, risk-oriented Verification
  Matrix, Size Guard, stronger Scope Audit, mandatory documentation
  synchronization, an exact Commit Gate, Publisher rechecks and cleanup
  evidence, and a lightweight Process Health Review.
- The three permission/gate commands keep their existing meaning. This
  operational change does not implement or analyze Production Activation and
  does not change product architecture or production code. Independent Tester,
  Scope Audit, and Final Reviewer gates passed; TASK-012 is Coordinator
  Accepted.
- [TASK-048](../../tasks/TASK-048-EXECUTION-INTERRUPTION-RECOVERY-GOVERNANCE.md)
  established the general Execution Interruption Recovery gate:
  repository-first reconstruction, inspect-before-retry reconciliation,
  session-independent evidence, exact unsigned UTF-8 manifest ordering, and
  preservation of existing permission and review gates.
- [TASK-050](../../tasks/TASK-050-PUBLISHER-EXECUTION-CONTEXT-HANDOFF.md)
  keeps Publisher side effects bound to one exact execution context
  that passes both decisive GitHub API/repository and exact-origin Git remote
  probes. Its trusted-context handoff is explicit, append-only, fail-closed,
  never transfers credentials, and was published through PR #52.
- TASK-049's old immutable publication target remains
  `InvalidatedByTargetChange`, terminal, non-transferable, and non-reusable.
  [TASK-051](../../tasks/TASK-051-TASK-049-PUBLICATION-RECONCILIATION.md)
  created and published a distinct current-main reconciliation identity
  through PR #53.
- Documentation truth was then reconciled without changing product behavior:
  [TASK-052](../../tasks/TASK-052-BLOCKING-DOCUMENTATION-LIVE-STATE-RECONCILIATION.md),
  [TASK-053](../../tasks/TASK-053-ROOT-README-RUNTIME-STATUS.md), and
  [TASK-054](../../tasks/TASK-054-DOCS-HOME-USER-GUIDANCE.md) were published
  through PRs #54–#56. [TASK-055](../../tasks/TASK-055-MASTER-PLAN-GOVERNANCE-FRESHNESS.md)
  and [TASK-056](../../tasks/TASK-056-WIKI-KNOWLEDGE-MAP-FRESHNESS.md) were
  subsequently published through PRs #57 and #58. TASK-058 was published
  through PR #60 as a Sealed Negative Disposition. TASK-059 is Completed and
  published through PR #61 by immutable local merge metadata and defines the
  general IPSPA protocol. [TASK-060](../../tasks/TASK-060-TASK-057-PUBLISHED-SUBJECT-PROSPECTIVE-ACCEPTANCE.md)
  is Completed, Coordinator Accepted, and published through PR #62; exact event
  `9199e91e-82cf-4b94-8e9d-c81ba91015b6` prospectively accepts four named
  TASK-057 claims while Historical Equivalence remains Not Proven.
  [TASK-061](../../tasks/TASK-061-RUNTIME-ACTIVATION-READINESS-REASSESSMENT.md)
  is Completed, Coordinator Accepted, and published through PR #63; its
  immutable historical verdict remains `READY — UNBLOCK` with matrix
  7/10/2/0/0/0. Fresh TASK-026 end-to-end evidence proved historical row 15
  insufficient for then-current live readiness. TASK-062 implemented the
  separate bounded DP-015 parent-terminalization prerequisite in isolation, was
  independently accepted, and was published through PR #65. TASK-063 restored
  `READY — UNBLOCK TASK-026` with matrix 7/10/2/0/0/0 and was published through
  PR #66. A later TASK-026 review proved a distinct DP-015 durable Satisfied-
  outcome prerequisite. TASK-064 implements, independently accepts, and
  publishes it through PR #68. TASK-026 subsequently implements, independently
  verifies, and Coordinator Accepts the isolated orchestrator and all 19 proof
  rows. Task commit `77c9ee1abe5e34ec20e49fd3c1bc760f9d9d605a`
  was published through PR #69 and merged as
  `84c7dac0d6c323de2e46b931d918f076932e74df`; no next product task is
  activated by that publication.

## 3. Engineering Principles

The primary design guidance is [ARCH-001: Runtime Architectural Pattern](../architecture/ARCH-001-runtime-architectural-pattern.md).

### Configuration First

Configuration defines Runtime behaviour. Published ConfigurationVersion is the source of truth, and Runtime executes an independently copied Snapshot. Every startup-critical capability must be executable or explicitly rejected before Runtime becomes Ready. Runtime capabilities assigned by the approved architecture to later roadmap gates may remain configured but inactive, and that status must be explicit.

### Ownership

Every mutable resource has one current owner. Ownership transfer is explicit, including success, rejection, cancellation, and partial failure paths. Components may accept resources created elsewhere, but the contract must say who closes them.

### Lifecycle

Components with resources have explicit lifecycle and concurrency semantics. Every goroutine has an owner and termination path. Context cancellation participates in shutdown, long operations do not execute under lifecycle locks, and shutdown errors remain observable.

### Boring Core

The core remains small. New behavior should first fit an appropriate existing seam such as Handler or Provider. A new Matcher, Policy, Middleware, or Plugin seam is introduced only when a concrete subsystem requires it.

### No Magic

Dependencies are passed explicitly. Runtime does not discover Control Plane repositories, use globals or `context.Value` as service locators, create hidden Configuration, or start detached work without an owner.

## 4. Milestones

Milestones describe engineering maturity. They do not specify calendar dates or guarantee public release timing.

### Alpha — Prove the Foundation

**Goal:** Demonstrate that Configuration can become an isolated Runtime Snapshot and drive a minimal WebSocket vertical with explicit component boundaries.

**Completion criteria:**

- ConfigurationVersion lifecycle and core Listener/Authentication metadata exist.
- Published Configuration builds a copied Runtime Snapshot.
- Listener, Connection Dispatcher, Authentication, Session, Message, Handler, and Send form a tested vertical.
- Secret values remain outside Configuration and Snapshot.
- Architecture review identifies stable decisions, limitations, and debt.
- ARCH-001 captures only patterns supported by implementation evidence.

**Main epics:** Configuration DSL, Snapshot, Listener, Authentication contracts and Providers, Session, Runtime Message, Echo vertical, architecture review, and architecture guidance.

### Beta — Complete the Single-Node Runtime

**Goal:** Turn the Alpha components into one coherent, configurable, observable, and safely operated single-node Runtime.

**Completion criteria:**

- Runtime Host is the production composition root and owns ordered startup, rollback, and shutdown.
- Authentication and Origin evaluation occur at the correct pre-Upgrade Handshake boundary.
- Router deterministically selects configured behavior without transport leakage.
- Session ownership and coordinated management are defined and tested.
- Delivery and the minimum required Persistence behavior have explicit semantics.
- TLS, timeouts, and all accepted Published settings are applied or rejected at startup.
- Metrics and operational diagnostics expose failures without exposing credentials or Secrets.
- High findings from the Alpha review are closed and no unsupported capability is represented as active.

**Main epics:** Handshake, Runtime Host, Configuration validation, Router, Session Manager, Delivery, Persistence, TLS, Metrics, operational diagnostics, and initial Plugin contracts.

### RC — Stabilize the Product Contract

**Goal:** Stabilize the supported Configuration, API, Runtime lifecycle, and operational contract before 1.0.

**Completion criteria:**

- No unresolved Blocker or High architecture findings remain.
- Supported Configuration and API compatibility rules are documented and tested.
- Upgrade, migration, restart, failure recovery, and shutdown paths are exercised end to end.
- Security and operational reviews cover Handshake, Secrets, TLS, diagnostics, and persistence boundaries.
- Unsupported Configuration is rejected with actionable, non-sensitive diagnostics.
- Documentation describes actual behavior, limitations, and recovery procedures.

**Main epics:** contract hardening, compatibility, failure recovery, security review, operational review, migration verification, and release qualification.

### 1.0 — Stable Single-Node Platform

**Goal:** Provide the first stable, supportable implementation of the core UWP model for independent WebSocket servers on a single Runtime node.

**Completion criteria:**

- All mandatory 1.0 criteria in Section 6 are satisfied.
- Published Configuration produces reproducible Runtime behavior.
- The full ownership and lifecycle chain is testable and observable.
- Public contracts have a documented backward-compatibility policy.
- The platform fails explicitly when Configuration or operational dependencies cannot be honored.

**Main epics:** closure of RC findings, stable documentation, compatibility guarantees, and supportable operational behavior. New core features are not an objective of this milestone.

### 2.0+ — Evidence-Driven Expansion

**Goal:** Consider capabilities that change deployment topology, compatibility boundaries, or extension isolation only after stable single-node use provides evidence.

**Completion criteria:**

- Each capability has concrete use cases and a focused DP.
- Consequential compatibility or topology decisions have an ADR.
- Existing 1.x behavior has an explicit migration strategy.
- Distributed ownership, consistency, and failure semantics are defined before implementation.

**Main epics:** possible clustering, federation, horizontal coordination, stronger plugin isolation, and broader integrations. Inclusion is not promised by this plan.

## 5. Beta Roadmap

Beta work is organized as architectural epics. Each epic requires focused design where contracts are not already stable.

### Foundation Gates

1. **Handshake:** move Authentication and future Origin evaluation before Upgrade, with explicit allow/reject and transport error semantics. A separate DP must define the pipeline.
2. **Runtime Host:** compose existing components without becoming a god object; own startup ordering, partial-start rollback, and shutdown ordering.
3. **Lifecycle hardening:** make cancellation and concurrent Stop semantics consistent, remove lifecycle locks from network I/O, and retain shutdown errors.
4. **Configuration validation:** ensure every startup-critical capability is executable or explicitly rejected before Runtime becomes Ready; capabilities assigned to later gates may remain configured but explicitly inactive.

These gates precede Router because Router must not inherit an unstable security, composition, or shutdown boundary.

### Message Processing

5. **Router:** select a Handler or destination from Runtime Message Context without accessing WebSocket transport. [DP-005](../design/DP-005-runtime-message-router.md) defines routing semantics, not this plan.
6. **Session Manager:** coordinate Session registration, removal, limits, and shutdown without taking over Session transport ownership. [ARCH-003](../architecture/ARCH-003-runtime-migration-revision.md) defines the approved completion sequence without changing DP-003 or DP-004.
7. **Delivery:** define recipient selection, ordering, failure, and backpressure semantics before adding Groups, Topics, or broadcast features.
8. **Persistence:** define what is persisted, when storage is optional or required, and how failures affect Message processing. Storage technology and API remain undecided.

**Next planned integration stage — [TASK-164, HTTP Request–Reply Handler](../../tasks/TASK-164-ARCHITECTURE-REVISION.md).** The managed WSS pilot gains a typed Handler selected by existing Routing and bounded HTTPS execution to deployment-approved endpoints. [ADR-0008](../adr/0008-http-request-reply-handler.md) records the Owner's direction. Implementation is Planned and requires separate authorization.

### Operational Completion

9. **TLS and Listener settings:** resolve certificate references safely and apply TLS, handshake, read, write, and idle limits.
   TASK-103 implements the bounded WriteSeconds slice (serialized waiting plus
   network write); TASK-104 implements bounded per-full-message ReadSeconds,
   excluding Handler time. TASK-106 adds Run-scoped IdleSeconds since the last
   successful complete application Read/Write, including Handler time; zero
   disables idle. TASK-107 adds one startup-loaded TLS certificate/key pair,
   HTTP1 WSS and bounded TLS handshake/header phases; its exact verification and
   acceptance resolve from the task evidence. **Technically closed by explicit
   Owner decision on 2026-10-22**, following the complete
   [Closure Evidence Matrix](../reviews/gate-9-closure.md) at baseline
   `af61085843fd1666aec68d635daef944f2993972`. Closure covers only the existing
   single-node scope and preserves all recorded limitations; it is not production
   readiness, completion of other Beta gates or Windows/native qualification.
10. **Metrics:** expose bounded, non-sensitive component and lifecycle measurements with controlled label cardinality.
11. **Operational diagnostics:** report server, Dispatcher, Provider, Handler, and shutdown failures while preserving Secret and credential redaction.
12. **Plugin contracts:** identify the smallest extension contracts supported by multiple real use cases. Dynamic loading and ABI are not implied.

This ordering expresses architectural dependencies, not dates or a task queue. Epics may be split by future DPs and reviews.

## 6. Release Criteria

### Mandatory for 1.0

- A production composition root builds and owns the complete supported Runtime vertical.
- Published Configuration is the only behavior source; all supported fields are effective and unsupported fields fail explicitly.
- Handshake performs required Authentication and connection admission before WebSocket Upgrade.
- Router behavior is deterministic, explainable, and transport-neutral at the Message boundary.
- Session lifecycle, coordinated shutdown, writes, and resource ownership are race-tested.
- Required delivery and persistence semantics survive defined restart and failure scenarios.
- TLS, Origin policy, timeouts, Secret resolution, and credential redaction have end-to-end security tests.
- Metrics and diagnostics expose component health and failures without leaking sensitive data.
- Control and Runtime API contracts have documented compatibility and validation behavior.
- Recovery, migration, shutdown, and operational procedures are documented and tested.

### Eligible for 1.x

- Additional Authentication Providers and algorithms beyond the supported 1.0 set.
- Additional Secret Storage adapters.
- Advanced routing and delivery policies based on demonstrated use cases.
- Import/export improvements and operational automation.
- Admin UI capabilities that consume stable APIs.
- A supported plugin development surface after extension contracts stabilize.

### Reserved for 2.0 or Later Evaluation

- Cluster coordination and distributed Runtime ownership.
- Federation between independent platform domains.
- Horizontal scaling semantics that require distributed Session or delivery state.
- Compatibility-breaking Plugin ABI or process isolation.
- Broad enterprise and cloud integration families.

Placement after 1.0 is not a commitment to implement a feature. Every item still requires evidence, design, and prioritization.

## 7. Deferred Features

The following features are intentionally deferred because they introduce distributed ownership, external compatibility, or operational complexity beyond the single-node core:

- Cluster operation;
- Federation;
- horizontal scaling;
- distributed Session and delivery coordination;
- enterprise plugin families;
- broad cloud integrations;
- dynamic Plugin ABI and isolation;
- cross-node Message ordering and recovery.

Deferred features must not shape the current core through speculative abstractions. They can be reconsidered when stable use produces concrete requirements.

## 8. Technical Debt

The Runtime Alpha Review identifies implementation debt that must be tracked independently from new functionality:

- Listener timeout enforcement and bounded TLS v1 execution are implemented;
  TLS preparation fails closed before socket acquisition. Gate 9 is technically
  closed by Owner decision after complete evidence assessment; see the
  [closure record](../reviews/gate-9-closure.md). Cooperative cancellation,
  documented shutdown limitations, TLS v1 exclusions, local race NOT RUN,
  checkout tidy CRLF limitation and R-103-N1 nonblocking remain. Hosted Linux
  race/tidy PASS does not qualify unpublished Windows/native TASK-102.
- Manager-aware Session shutdown tracking is integrated with Runtime Host Stop.
- The legacy synchronous Dispatcher remains only for isolated compatibility tests and must not return to production composition.
- Listener/Handshake retain synchronous trusted terminal-error callbacks. DP-027
  remains Draft/Partial: TASK-110 fixed64 mailbox, TASK-112 component hooks and
  TASK-113 optional copied value binding/private Host composition are implemented.
  One externally created mailbox reaches both existing producers; Reader stays
  external. W01–W05 wiring proof scope does not supply production sink/delivery.
  Session terminal observation stays no-op; Gate11 OPEN. Legacy callback blocking,
  cleanup and Windows/native qualification limitations remain unchanged.
  TASK-114 supplied consumer/delivery design; TASK-115 implements only isolated C1
  under separate Owner authorization, with external caller scheduling and no sink.
  C2/C3 remain Not Ready / Not Activated. The existing Gate11 criteria are unchanged:
  no built-in logger is required for the core prerequisite; isolated core/test
  sinks alone cannot close Gate11 or provide sanctioned operational exposure.
  Dispatcher/Handler/shutdown coverage and exposure-owner design remain open.
  TASK-116 specifies a Planned fixed64 process-local View.Poll prerequisite; only
  its isolated implementation intake is Ready / Not Activated. Production C2 owner/
  per-Host binding/consume access/scheduling/operator exposure and C3 source/schema
  work remain Not Ready / Not Activated. O01–O16/P01–P08/S01–S12 are future proofs,
  not executed operational evidence. No existing Gate11 criterion is reduced.
  Publication-state reconciliation [TASK-118](../../tasks/TASK-118-PROJECT-STATE-ROADMAP-RECONCILIATION.md)
  independently confirms TASK-116 source `6eb81e2738b9c7d394f31f0f1c417d13b217b989`
  / PR #116 merge `d4042fd44852930f066921b5557b63ce682bb7be`, original source-authored
  P10 and durable P10R-116-001 PASS. Post-merge CI40469617734 attempt 1 FAILURE remains
  historical; separately authorized attempt 2 SUCCESS belongs to the exact original
  merge. TASK-117 source `e692cb4ab75d1751fa8118eb24cf78960bf576ce` / PR #117 merge
  `411afde4004970481356170834880b88cfd560d0` separately publishes the managed Stop
  admission test correction, without production changes. Its PR/post-merge CI pass
  and independent P10R-117-001 PASS are separate evidence, not TASK-116 recovery.
  Both publications are terminal; their immutable task records and failure evidence
  are preserved. Hosted Linux CI success does not qualify Windows/native TASK-102.
  [TASK-120](../../tasks/TASK-120-RUNTIME-DIAGNOSTICS-PULL.md) published the accepted
  **isolated C2-Pull implementation** through source
  `40e90d82599fd42ef9bf7fa967a83575829db603`, PR #120 merge
  `da0ea8c8f8c0c5f412171bbc59c2cb35cbb3c63b`, required `go-ci` SUCCESS and
  P10R-120-001 PASS. Its O01–O16 evidence does not supply production Host binding or
  operator exposure. [TASK-121](../../tasks/TASK-121-RUNTIME-DIAGNOSTICS-C2-BINDING-DESIGN.md)
  published the accepted Host-lifetime ownership/admission design through source
  `dc36e85d4de5b0c22f97ad4e3f2599905a5cc94c`, PR #122 merge
  `0bf83bd394071f4ca9a6c102201a2f117acec819` and independent P10R PASS.
  [TASK-122](../../tasks/TASK-122-RUNTIME-DIAGNOSTICS-C2-BINDING.md) published the
  accepted **isolated C2-Binding implementation**: source
  `7881d66cfe7e4bcd1c5eba7e8e8a5ae50385ae54`, PR #123 merge
  `6fb5b02bbff3186db86e26cb946be4b24095edfd`, source/merge tree
  `4a39c852b2467ac4e2071387eeaab821fc213c63`, independent P10R-122-001 PASS.
  PR CI `42996024425` and post-merge CI `42996472196` SUCCESS include all seven
  verification steps, hosted Linux race and tidy/module guards. Publication is
  terminal `Consumed(P10) / NoneTerminal / Unissued`; B01–B08 remain isolated
  evidence, not production P03–P05/P07/P08. Current binary composition is absent.
  [TASK-123](../../tasks/TASK-123-RUNTIME-DIAGNOSTICS-C2-EXPOSURE-READINESS.md)
  published accepted Design M123-002: source `19743ee1630c906c6f1388a95d80b43e188cadf1`,
  PR #124 merge `448f1e13a23db64bcb73b70b6ff6056ffd8e8ccb`, source/merge tree
  `c1f5d4f478d7efc889c925abf0da6d3e779f946d`, P10R-123-001 PASS.
  PR CI `43048492597` and post-merge CI `43048831584` SUCCESS;
  terminal Consumed(P10) / NoneTerminal / Unissued. Historical record preserved.
  [TASK-124](../../tasks/TASK-124-C2-EXPOSURE-ADMISSION-CORE.md) published the isolated
  admission/resource core: source `f3431910376dd83e3afa864612630e929c3d5bb7`, PR #125
  merge `cc1fd9cdc0b915b3681352242712734be1dc10d3`, source/merge tree
  `2dc648bff7959907b285723843ef35af1a02193d`, P10R-124-001 PASS. PR CI
  `43240535796` and post-merge CI `43241061741` SUCCESS include hosted Linux
  race/tidy/module guards; terminal Consumed(P10) / NoneTerminal / Unissued.
  Historical record and isolated evidence limitations are preserved.
  [TASK-125](../../tasks/TASK-125-C2-BOUNDED-TRANSPORT.md) published isolated
  Stage A strict DTO/HTTP projection with fake admission capabilities: source
  `13311d957cccd479c456bab9635c382f3cbdd28b`, PR #126 merge
  `f537d5eceafede6eec1e168c1db4acfdc57ccc2c`, source/merge tree
  `70c09e554c2942a86e3dd0c47be2b26fde318e38`, P10R-125-001 PASS;
  terminal Consumed(P10) / NoneTerminal / Unissued. Historical A+B Size Guard STOP,
  task record and recovery limitations remain; no ingress/TLS/production proof.
  [TASK-126](../../tasks/TASK-126-STAGE-B-TRANSPORT-REFINEMENT.md) published
  Design-only Stage B transport refinement: source
  `16f91f1f0ba42d2a4309be1bb856a859445436cf`, PR #127 merge
  `e5975d5a36cd4c1e431ad76d0629275f17ceab81`, source/merge tree
  `f622b8ef07af7c94f4a7c4115532db6e68061196`; P10R-126-001 PASS;
  terminal Consumed(P10) / NoneTerminal / Unissued. Historical record preserved;
  design refinement supplies no transport/TLS/runtime or production-trust proof.
  Stage B implementation, trusted provisioning and production composition remain
  Not Activated. DP027 Draft/Partial, DP009 Draft; production C2/C3 and C2-Exposure
  Not Activated; Gate 11 OPEN. TASK-102 untouched; Issue #121 and B1/B2 Not Activated.
- Basic and asymmetric JWT Runtime coverage is incomplete.
- Origin behavior relies on library defaults rather than explicit Configuration.

Technical debt is closed through tests and implementation changes, not by relabeling current limitations as supported behavior.

## 9. Architectural Debt

Architectural debt concerns boundaries that remain unresolved or incomplete after production composition:

- **Runtime launch pipeline:** TASK-162 later connected this pipeline for the
  managed single-node WSS pilot. The isolation and wiring statements below
  describe the earlier foundation slices. Draft
  [DP-011](../design/DP-011-runtime-launch-pipeline-integration.md) defines the
  minimal `PrepareStart -> Load -> Build -> Start` integration contract. The
  Flow package is implemented in isolation. Draft
  [DP-012](../design/DP-012-runtime-source-composition.md), with Implementation
  Status Implemented in isolation, defines the confined exact in-memory Source
  adapter. The adapter, local proof tests, Loader integration, and isolated
  `Source -> Loader -> Flow` construction proof exist. External Source
  persistence, application wiring, and Production Activation remain absent. Design-only
  TASK-015 adds Draft
  [DP-013](../design/DP-013-runtime-management-routing.md), with Implementation
  Status Implemented in isolation, for one immutable process-local
  Start/Stop/Observe directory, exact Runtime Instance routing, authorization
  before lifecycle delegation, and static Owner-to-Flow binding. TASK-023
  implements the isolated package and local proofs. No HTTP API, concrete
  policy, external/process-restart persistence, management wiring, or
  activation exists; integration
  and Production Activation remain blocked by absent dependencies and wiring.
  Design-only TASK-016 adds Approved
  [DP-014](../design/DP-014-runtime-operational-identity-persistence.md), with
  Implementation Status Implemented in isolation, which defines the durable
  Runtime Instance aggregate, append-only Launch Attempt membership and monotonic
  child facts, opaque identity namespaces, conditional revision, atomic
  lifecycle-fact publication, and inspect-after-indeterminate boundary for
  section 19(2). TASK-024 implements the isolated in-memory package
  `internal/runtimeidentity` with all nine conceptual operations from §21 and
  proof tests for all seventeen acceptance proofs from §22. No external storage,
  HTTP API, recovery, or production wiring exists. Design-only TASK-017 adds Approved
  [DP-015](../design/DP-015-runtime-management-command-idempotency.md), whose
  primitive Start/Stop boundary is Implemented in isolation, as the section
  19(3) contract. TASK-025 implements process-local claim/replay storage with atomic
  per-Instance admission, one-shot execution permits, the tracked-Start Stop
  exception, unresolved barriers, and storage-client reconstruction proofs. It
  defines authorized command scope, immutable intent binding, durable claim
  before lifecycle delegation, same-intent non-mutating replay, a durable
  per-Instance barrier while outcome remains unresolved, the required tracked-
  Start Stop exception, and truthful indeterminate outcomes. Its Approved
  status closes section 19(3) at the design level; external storage,
  API, recovery, integration, and wiring remain absent. Design-only TASK-018 adds Approved
  [DP-016](../design/DP-016-runtime-activation-replacement-rollback.md), now
  Implemented in isolation by TASK-026, as the section 19(4) contract.
  It orders exact-version initial activation, replacement, and explicit rollback
  around Stop-to-proven-release and a fresh Launch Attempt, without Host overlap
  or automatic fallback. It requires a private DP-011/DP-013 Start-claim
  continuation after Owner claim and before Load. TASK-026 implements and
  independently verifies the isolated orchestrator; public API, persistence,
  recovery, and production wiring remain absent. Design-only TASK-019 adds Approved
  [DP-017](../design/DP-017-runtime-recovery-reconciliation.md), with
  Implementation Status Planned, as the candidate section 19(5) contract. It
  defines exact fail-closed restart assessment, one durable recovery claim,
  DP-014-owned attempt-to-generation binding after claim and before Load,
  attempt-and-generation-bound execution evidence, phase-sensitive terminal
  reconciliation, crash-resumable publication, and admission reopening only
  for a coherent fully terminal command/lifecycle set. Resource absence yields
  Failed/interrupted; Stopped requires exact Host shutdown-completion proof. It
  performs no
  lifecycle replay, Host adoption, or automatic restart. Approved status closes
  section 19(5) at the design level and creates no recovery implementation.
  Design-only TASK-020 adds Approved
  [DP-018](../design/DP-018-runtime-operational-error-reporting-redaction.md),
  with Implementation Status Planned, as the candidate section 19(6)
  contract. It preserves owner error identity while projecting only
  authoritative facts into scoped, allowlisted, replay-stable operator reports;
  delivery remains downstream and cannot mutate lifecycle or command truth.
  Approved status closes section 19(6) at the design level and creates no
  reporting or management implementation. TASK-021 completed the section
  19(2)–(6) status decision with Coordinator Acceptance: DP-014 through DP-018
  are Approved. TASK-022 corrected the root README mirrors, TASK-023
  implemented Draft DP-013 in isolation, TASK-024 implemented DP-014 in
  isolation, and TASK-025 implemented the primitive DP-015 boundary in
  isolation. TASK-026 then proved DP-016 implementation architecture-blocked:
  at that baseline the repository lacked an implementable parent/phase claim API, exact
  activation/replacement/rollback authorization, and the private Owner-claim-
  to-Load continuation. Design-only TASK-027 adds Approved
  [DP-019](../design/DP-019-runtime-activation-orchestration-prerequisites.md)
  with Implementation Status Planned overall. DP-019 chooses a bounded DP-015
  parent/phase API, exact authorization tuple, and synchronous DP-011/DP-013
  continuation without changing DP-016 ordering or Owner semantics. TASK-028
  implements the durable parent/derived-phase storage, callback capability, and
  strict sequential core in isolation; that partial slice is independently
  accepted. Replay, barriers, and reconstruction invalidation are implemented.
  TASK-029 implements the command-boundary Continue gate and synchronous
  pending-Stop rendezvous in isolation. TASK-031 and TASK-032 produced
  historically accepted partial isolated authorization and managed
  Flow/OwnerClaimView seams. TASK-034 defined the Slice 2R conformance repair,
  and TASK-035 implements and independently accepts it in isolation:
  exact six-field authorization, dependency-leaf binding values, all-or-none
  linked identity, and unique command-owned rendezvous identity through the
  sole primitive `Boundary.ExecuteManagedStart` adapter. TASK-036 defines the
  remaining shared primitive/linked early/final gate, managed parent/StartTarget
  adapter, closed continuation outcomes, and DP-014 revision-sandwich
  contract. TASK-037 implements that Slice 3 protocol in isolation, including
  the no-claim gate, stateless continuation, exact DP-014 attempt/generation
  revision threading, and managed Flow outcome adaptation; Independent Reviewer
  APPROVED 0/0 and Coordinator Acceptance is complete. TASK-038 activates only
  the Slice 4 readiness reassessment and, after Reviewer rework, records
  7 Direct, 10 Compositional, 2 Missing, and 0 Deferred DP-016 §25 proofs; its
  `TASK-026 REMAINS BLOCKED` verdict is Coordinator Accepted after repeat
  Reviewer APPROVED 0/0. The first bounded candidate completed as design-update
  TASK-039 with Coordinator Acceptance and repeat Reviewer APPROVED 0/0: its
  accepted Draft DP-010 atomic expected-attempt Owner Stop semantics are
  recorded. Completed and Coordinator-Accepted TASK-040 implements them in
  isolation and has passed verification and repeat final Reviewer `APPROVED`
  0/0. Design-only TASK-042 is completed and Coordinator Accepted
  (2026-08-20), with Tester PASS 0/0, repeat Reviewer APPROVED 0/0, Scope Audit
  17/0/0, and PROCESS-002 synchronized. It records the private exact-scope
  invoker contract in Draft DP-021. TASK-043 implements that concrete invoker
  in isolation and is Completed — Coordinator Accepted (2026-08-21), with
  final Reviewer APPROVED 0/0, Scope Audit 21/0/0, and PROCESS-002
  synchronized; DP-021 Implementation Status is Partial. TASK-044 completes
  the separate bounded repository-first readiness intake for remaining
  TASK-026 terminal/orchestrator work and historically records `UNBLOCK
  TASK-026`, with 7 Direct / 10 Compositional / 2 Missing core / 0 Missing
  external / 0 Deferred DP-016 section 25 proofs. A superseding TASK-026
  recheck identified one missing DP-015 tracked-Start managed-parent plus
  preclaimed `StopOld` admission prerequisite; TASK-046 records it and TASK-047
  implements it in isolation. Fresh reassessment accepts `READY — UNBLOCK
  TASK-026` with 7 Direct / 10 Compositional / 2 Missing core / 0 Missing
  prerequisite / 0 Missing external / 0 Deferred. Terminal publication remains
  TASK-026 core work. Orchestration and production
  composition remain Planned; TASK-044 is Completed — Coordinator Accepted
  (2026-08-24), repeat Reviewer APPROVED 0/0, Scope Audit 16/0/0, and
  PROCESS-002 Synchronized. Design-update TASK-046 is
  Completed — Coordinator Accepted (2026-08-25), with repeat Reviewer Approved
  0/0, and records the additive contract. TASK-047 implements that bounded
  tracked-Start managed-parent admission prerequisite in isolation. TASK-026
  implementation cycle was Blocked after repeat Architecture superseded that
  readiness for live execution. TASK-049 completed the design-only DP-015/
  DP-020 replay-first admission and late-generation refinement and was
  Coordinator Accepted on 2026-08-28. TASK-057 implements its separate isolated
  prerequisite and TASK-060 prospectively accepts its four exact claims.
  TASK-061 preserves immutable historical `READY — UNBLOCK` with matrix
  7/10/2/0/0/0. Fresh TASK-026 evidence identifies one separate DP-015
  parent-terminalization repair before live implementation may resume.
  TASK-062 implemented, independently accepted, and published the repair in
  isolation. TASK-063 restores row 15 to Compositional and returns current
  `READY — UNBLOCK` with matrix 7/10/2/0/0/0. A later TASK-026 review proved
  the missing DP-015 durable Satisfied-outcome prerequisite. TASK-064 is
  independently accepted and published through PR #68 for that bounded repair.
  TASK-026 subsequently implements and Coordinator Accepts the isolated
  orchestrator, and DP-016 is Approved/Implemented in isolation. Integration
  and Production Activation remain inactive. Design-only TASK-066 introduces
  the mirrored DP-022 execution-containment and evidence boundary that
  DP-017 section 11 requires as a prerequisite, and TASK-067 approves it:
  DP-022 is Approved with Implementation Status Planned. TASK-069 implements an
  isolated Windows-only bootstrap substrate, but no evidence adapter
  or composition exists, so no termination evidence can be consumed and
  DP-017, DP-018 and production integration remain Not Activated. TASK-068
  approves mirrored DP-023 as the initial implementation
  boundary: one process-lifetime exclusive capability, one same-domain durable
  expected-tail ledger append, and one opaque generation form a single
  safety-atomic bootstrap slice. Its Implementation Status is now Implemented
  in isolation by explicit Coordinator decision through TASK-069;
  exact evidence, composition, recovery, reporting, and activation are ordered
  later slices and remain inactive. TASK-069 historically stopped on
  `ARCH-B-001`; bounded DP-022/DP-023 amendments now require an immutable
  trusted provisioning descriptor delivered independently of candidate
  storage, an existing-only anchor/ledger, and fail-closed storage identity
  validation. Fresh Architect review is `APPROVED`, blocking findings 0, with
  no further known design/readiness prerequisite for that first slice. TASK-069
  completed the exact Windows-only bootstrap, was Coordinator Accepted by its
  newest valid matching envelope, and is published in synchronized
  `main@8eebcbc065f0aeb1c88a3be1c76ba586dfd34d19`. DP-023 is
  Approved/Implemented in isolation. TASK-070 then activated the next exact
  generation-evidence-reader slice; its historical Architecture Confirmation
  found `TASK-070/ARCH-B-001`. The user-authorized focused mirrored DP-022
  refinement received independent Architecture Confirmation on actual EN/RU
  bytes (`APPROVED`, 0 blocking) on 2026-09-28. It fixes one-result projection,
  later DP-014 binding ownership, single-use freshness and mandatory fatal
  fencing. No further known architecture prerequisite exists for the isolated
  reader. DP-022 Implementation Status is Partial by explicit Coordinator
  decision for the isolated reader. TASK-070 is completed, Coordinator
  Accepted, and published through PR #75. TASK-071 is completed and published
  through PR #77 with the isolated Owner-provenance/exact-attempt prerequisite.
  TASK-073 completed and published the private full-tuple
  composer/use-once-handle slice through PR #78. TASK-074 completed and
  published the private containment composition/admission/provider gate through
  PR #79. TASK-075 implemented the next DP-017 read-only assessment slice and
  its required minimal mutation-free DP-015 per-Instance command snapshot seam
  in isolation, and was published through PR #80. No result is wired into
  Control Service. Recovery claim/permit/barrier/release, reconciliation,
  reporting, and Production Activation remain absent. TASK-076 implements a
  separately prioritized bounded local/dev Configuration Studio over existing
  configuration APIs only. It does not change the DP-017 queue or promote the
  later production Admin UI roadmap item; its Coordinator-Accepted source
  `b8c2b8672343aefccfe03000144ebdd4df93f8ea` was published through PR #81
  and merged as `e9a87b5a35c880ac71444be9960876d3fbd02fbc`.
  The later [TASK-163 pilot](../../tasks/TASK-163-RUNTIME-RECOVERY-ARCHITECTURE.md) delivers bounded reconciliation and release for qualified deployments. The facts about TASK-075 describe its isolated scope at delivery.
- **Effective Listener Configuration:** timeouts and one startup-loaded TLS
  certificate/key pair are applied. TASK-107 defines TLS handshake/header/request
  budgets and limitations; its actual gates resolve from the task evidence.
  Certificate reload and an external Secret backend remain outside the pilot. The transition from isolated TLS to managed WSS in Control Service is documented in [TASK-162](../../tasks/TASK-162-RUNTIME-MANAGEMENT.md).
- **Operational diagnostics:** error ownership and redaction must cross component boundaries without coupling components to one logging implementation.
- **Extension boundaries:** Router, transactional Session handoff, and Runtime shutdown integration are implemented; Message Persistence, Delivery, and Plugin contracts still require focused design.

TASK-001 implements and independently reviews the refined Draft DP-008
contract in isolation: exact `uwp.configuration` v1 support, the complete
private detached Snapshot model and readers, complete ARCH-005 provenance,
section-specific normalization, and exhaustive blocking Diagnostics. This was an
isolated Builder delivery. The subsequent managed pilot wires the launch pipeline within
the scope of TASK-162. The DP-008 Design Status remains Draft and its Implementation Status is Implemented.

Architectural debt is resolved through DP, ADR when consequential, implementation, and follow-up review. MASTER_PLAN does not settle those contracts itself.

## 10. Things We Will Not Do

UWP will not:

- become an enterprise service bus or a general integration platform;
- introduce a second programmable language or an executable general-purpose DSL around the declarative ConfigurationVersion model;
- turn Runtime into a cluster orchestrator;
- create one universal Policy Engine for unrelated subsystems;
- create one global Decision type for cosmetic uniformity;
- introduce a generic framework before multiple real use cases require the same abstraction;
- let Runtime read Control Plane repositories or mutate Published Configuration;
- hide dependencies in globals, service locators, or `context.Value`;
- give extensions unrestricted access to internal Runtime state;
- ignore unsupported Configuration silently;
- change Core solely to accommodate one concrete integration;
- add distributed complexity to the single-node core without evidence.

These boundaries protect the Configuration-first product model and the Boring Core principle. They do not prevent focused components or extensions when real requirements justify them.

## 11. Success Definition

UWP 1.0 is successful when it has these engineering properties:

- **Predictable:** the same Published Configuration and explicit dependencies produce explainable Runtime behavior.
- **Configuration-driven:** operational behavior is traceable to validated Configuration rather than hidden defaults.
- **Isolated:** independent configured servers have clear resource, lifecycle, and failure boundaries.
- **Safe:** credentials and Secrets remain outside public Configuration, and connection admission occurs at a defined security boundary.
- **Owned:** every mutable resource and goroutine has an owner and a termination path.
- **Observable:** operators can distinguish rejection, configuration failure, dependency failure, and internal failure without sensitive data exposure.
- **Extensible:** supported Providers and Handlers can be added through narrow contracts without changing unrelated Core components.
- **Recoverable:** restart, shutdown, partial startup, and supported failure scenarios have deterministic behavior.
- **Compatible:** public Configuration and API evolution follows documented compatibility and migration rules.
- **Boring:** composition is explicit, dependencies are visible, and abstraction follows demonstrated use cases.

Success is not defined by a feature count, benchmark headline, deployment topology, or integration catalog.

## 12. Living Document

MASTER_PLAN is updated when implemented state, architecture reviews, milestone exit criteria, or engineering priorities materially change. Updates must distinguish completed work, current debt, and future intent.

The document does not replace focused DPs, ADRs, `spec/current-state.md`, or task planning. Future subsystem APIs are designed in their own DPs. Consequential decisions are recorded in ADRs. Actual capability remains documented in current state and verified by reviews.

Documentation changes at different rates:

- MASTER_PLAN is reviewed regularly as engineering evidence changes.
- ARCH documents change rarely and only with architectural justification.
- Vision changes only when the product's fundamental purpose changes.

No revision of MASTER_PLAN alone makes a proposed capability implemented or committed for release.
