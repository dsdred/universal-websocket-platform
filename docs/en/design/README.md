# Runtime Design Documents

[Russian version](../../ru/design/README.md)

This directory contains focused Runtime design documents. A design document explores a subsystem and proposed architecture before implementation. It does not replace accepted ADRs, active architecture guides, or evidence-based reviews.

| Document | Status |
| --- | --- |
| [DP-001: Runtime Handshake Pipeline](DP-001-runtime-handshake-pipeline.md) | Draft; partially implemented |
| [DP-002: Runtime Host Composition Root](DP-002-runtime-host-composition-root.md) | Draft; partially implemented |
| [DP-003: Runtime Session Manager](DP-003-runtime-session-manager.md) | Approved |
| [DP-004: Per-Session Execution Boundary](DP-004-per-session-execution-boundary.md) | Approved |
| [DP-005: Runtime Message Router](DP-005-runtime-message-router.md) | Approved |
| [DP-006: Runtime Production Integration](DP-006-runtime-production-integration.md) | Draft; partially implemented |
| [DP-007: Configuration Loader Contract](DP-007-configuration-loader-contract.md) | Draft; implemented in isolation |
| [DP-008: Snapshot Builder Contract](DP-008-snapshot-builder-contract.md) | Draft; implemented in isolation |
| [DP-009: Runtime Bootstrap Contract](DP-009-runtime-bootstrap-contract.md) | Draft; implemented in isolation; diagnostics value binding implemented (TASK-113); TASK-114 consumer remains external / Planned |
| [DP-010: Runtime Lifecycle Owner Contract](DP-010-runtime-lifecycle-owner-contract.md) | Draft; base and expected-attempt Stop extension implemented in isolation |
| [DP-011: Runtime Launch Pipeline Integration](DP-011-runtime-launch-pipeline-integration.md) | Draft; base, managed continuation, and exact invoker implemented in isolation; callback/production composition planned |
| [DP-012: Runtime Source Composition](DP-012-runtime-source-composition.md) | Draft; implemented in isolation |
| [DP-013: Runtime Management Routing](DP-013-runtime-management-routing.md) | Draft; Start/Stop/Observe implemented in isolation; C2-Exposure section 32 Planned; integration blocked |
| [DP-014: Runtime Operational Identity Persistence](DP-014-runtime-operational-identity-persistence.md) | Approved; implemented in isolation |
| [DP-015: Runtime Management Command Idempotency](DP-015-runtime-management-command-idempotency.md) | Approved; Partial implementation: TASK-062/TASK-064 repairs published; TASK-075 read-only per-Instance assessment snapshot implemented and verified in isolation |
| [DP-016: Runtime Activation, Replacement, and Rollback](DP-016-runtime-activation-replacement-rollback.md) | Approved; implemented in isolation by Coordinator-Accepted TASK-026; Tester, PROCESS-002, Scope Audit 31/0/0, and final Reviewer pass |
| [DP-017: Runtime Recovery and Reconciliation](DP-017-runtime-recovery-reconciliation.md) | Approved; planned overall; TASK-075 read-only assessment implemented in isolation; durable recovery/reconciliation remains absent |
| [DP-018: Runtime Operational Error Reporting and Redaction](DP-018-runtime-operational-error-reporting-redaction.md) | Approved; planned |
| [DP-019: Runtime Activation Orchestration Prerequisites](DP-019-runtime-activation-orchestration-prerequisites.md) | Approved; planned overall; accepted/published TASK-062 and TASK-064 prerequisites support the Coordinator-Accepted TASK-026 isolated orchestrator |
| [DP-020: Runtime Orchestration Binding Sequence Readiness](DP-020-runtime-orchestration-binding-sequence-readiness.md) | Draft; planned overall; TASK-061 historical readiness is preserved; accepted/published TASK-062/TASK-064 prerequisites and TASK-063 readiness support the Coordinator-Accepted TASK-026 isolated orchestrator |
| [DP-021: Private Exact-Scope Managed Start Invoker](DP-021-private-exact-scope-managed-start-invoker.md) | Draft; partial, implemented in isolation by TASK-043; invoker boundary is unchanged; Coordinator-Accepted TASK-026 consumes it only inside the isolated orchestrator |
| [DP-022: Runtime Execution Containment and Evidence](DP-022-runtime-execution-containment-and-evidence.md) | Approved; partial: TASK-070/TASK-071/TASK-073 prerequisites and TASK-074 private composition gate are published; no production wiring |
| [DP-023: Runtime Process-Containment Bootstrap](DP-023-runtime-process-containment-bootstrap.md) | Approved; implemented in isolation; ordered items 1–5 are published and TASK-075 implements item 6 read-only assessment in isolation; no production wiring |
| [DP-024: Runtime Recovery Claim and Admission Boundary](DP-024-runtime-recovery-claim-admission-boundary.md) | Approved / Partial; TASK-081 isolated local ordering/fence test-owner models; real-owner/provenance/durable claim/permit absent; integrated proofs Planned |
| [DP-027: Runtime Diagnostics v1](DP-027-runtime-diagnostics-v1.md) | Draft / Partial; mailbox, component hooks, Host/value-binding wiring and isolated C1/C2-Pull/C2-Binding implemented; TASK-121 design and TASK-122 isolated binding published (PR #123, P10R-122-001 PASS); TASK-123 Design M123-002 published (PR #124, P10R-123-001 PASS); TASK-124 isolated admission/resource core published (PR #125, P10R-124-001 PASS); TASK-125 isolated Stage A strict DTO/HTTP projection published (source 13311d957cccd479c456bab9635c382f3cbdd28b, PR #126, merge f537d5eceafede6eec1e168c1db4acfdc57ccc2c, P10R-125-001 PASS; terminal Consumed(P10) / NoneTerminal / Unissued); [TASK-126](../../tasks/TASK-126-STAGE-B-TRANSPORT-REFINEMENT.md) Design-only Stage B transport refinement projected In Progress (gates/subject in newest matching task envelope); Stage B implementation Not Activated; transport runtime/provisioning/production composition proofs deferred; production C2/C3 Not Activated; Gate11 open |
| [DP-028: Managed Runtime Pilot](DP-028-managed-runtime-pilot.md) | Approved by the Owner for TASK-162 / Implemented in the candidate |

## Publisher governance proposals

Separate governance research; these proposals do not extend Runtime implementation or authorize publication recovery.

| Document | Status |
| --- | --- |
| [DP-025: Controlled Publisher Recovery](DP-025-controlled-publisher-recovery.md) | Draft / Planned; not implemented or activated |
| [DP-026: Fenced Mutation Gateway](DP-026-fenced-mutation-gateway.md) | Draft / Planned; not implemented or activated |

## Focused execution notes

[TLS execution v1](runtime-tls-enforcement.md) defines startup-loaded material,
bounded TLS handshake and HTTP1 WSS; TASK-107 is published through PR #107,
merge `af61085843fd1666aec68d635daef944f2993972`. Gate 9 is technically closed
by Owner decision; see [closure evidence and limitations](../reviews/gate-9-closure.md).
Existing timeout notes: [read](runtime-read-timeout.md),
[write](runtime-write-timeout.md), [idle](runtime-idle-timeout.md).
