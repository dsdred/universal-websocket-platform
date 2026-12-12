# Документы проектирования Runtime

[English version](../../en/design/README.md)

Каталог содержит сфокусированные документы проектирования Runtime. Design document исследует подсистему и предлагаемую архитектуру до реализации. Он не заменяет принятые ADR, активные архитектурные руководства или основанные на фактах reviews.

| Документ | Статус |
| --- | --- |
| [DP-001: Runtime Handshake Pipeline](DP-001-runtime-handshake-pipeline.md) | Draft; реализован частично |
| [DP-002: Runtime Host Composition Root](DP-002-runtime-host-composition-root.md) | Draft; реализован частично |
| [DP-003: Runtime Session Manager](DP-003-runtime-session-manager.md) | Approved |
| [DP-004: Per-Session Execution Boundary](DP-004-per-session-execution-boundary.md) | Approved |
| [DP-005: Маршрутизатор Runtime-сообщений](DP-005-runtime-message-router.md) | Approved |
| [DP-006: Production-интеграция Runtime](DP-006-runtime-production-integration.md) | Draft; реализован частично |
| [DP-007: Configuration Loader Contract](DP-007-configuration-loader-contract.md) | Draft; реализован изолированно |
| [DP-008: Snapshot Builder Contract](DP-008-snapshot-builder-contract.md) | Draft; реализован изолированно |
| [DP-009: Runtime Bootstrap Contract](DP-009-runtime-bootstrap-contract.md) | Draft; реализован изолированно; diagnostics value binding реализован (TASK-113); TASK-114 consumer внешний / Planned |
| [DP-010: Контракт Runtime Lifecycle Owner](DP-010-runtime-lifecycle-owner-contract.md) | Draft; base и extension expected-attempt Stop реализованы изолированно |
| [DP-011: Интеграция Runtime Launch Pipeline](DP-011-runtime-launch-pipeline-integration.md) | Draft; base, managed continuation и exact invoker реализованы изолированно; callback/production composition запланированы |
| [DP-012: Композиция Runtime Source](DP-012-runtime-source-composition.md) | Draft; реализован изолированно |
| [DP-013: Маршрутизация управления Runtime](DP-013-runtime-management-routing.md) | Draft; Start/Stop/Observe реализованы изолированно; C2-Exposure раздел 32 Planned; integration blocked |
| [DP-014: Персистентность operational identity Runtime](DP-014-runtime-operational-identity-persistence.md) | Approved; реализован изолированно |
| [DP-015: Идемпотентность management commands Runtime](DP-015-runtime-management-command-idempotency.md) | Approved; Partial implementation: repairs TASK-062/TASK-064 опубликованы; read-only per-Instance assessment snapshot TASK-075 реализован и проверен изолированно |
| [DP-016: Activation, replacement и rollback Runtime](DP-016-runtime-activation-replacement-rollback.md) | Approved; реализован изолированно Coordinator-Accepted TASK-026; Tester, PROCESS-002, Scope Audit 31/0/0 и final Reviewer проходят |
| [DP-017: Восстановление и сверка Runtime](DP-017-runtime-recovery-reconciliation.md) | Approved; planned overall; read-only assessment TASK-075 реализован изолированно; durable recovery/reconciliation отсутствует |
| [DP-018: Operational error reporting и redaction Runtime](DP-018-runtime-operational-error-reporting-redaction.md) | Approved; запланирован |
| [DP-019: Предпосылки оркестрации активации Runtime](DP-019-runtime-activation-orchestration-prerequisites.md) | Approved; planned overall; accepted/published prerequisites TASK-062 и TASK-064 поддерживают Coordinator-Accepted isolated orchestrator TASK-026 |
| [DP-020: Готовность последовательности связывания оркестрации Runtime](DP-020-runtime-orchestration-binding-sequence-readiness.md) | Draft; planned overall; historical readiness TASK-061 сохраняется; accepted/published TASK-062/TASK-064 и readiness TASK-063 поддерживают Coordinator-Accepted isolated orchestrator TASK-026 |
| [DP-021: Private Exact-Scope Managed Start Invoker](DP-021-private-exact-scope-managed-start-invoker.md) | Draft; partial, реализован изолированно TASK-043; invoker boundary неизменна; Coordinator-Accepted TASK-026 использует её только внутри isolated orchestrator |
| [DP-022: Граница containment исполнения Runtime и evidence](DP-022-runtime-execution-containment-and-evidence.md) | Approved; partial: prerequisites TASK-070/TASK-071/TASK-073 и private composition gate TASK-074 опубликованы; production wiring отсутствует |
| [DP-023: Bootstrap process-containment Runtime](DP-023-runtime-process-containment-bootstrap.md) | Approved; реализован изолированно; ordered items 1–5 опубликованы, а TASK-075 реализует item 6 read-only assessment изолированно; production wiring отсутствует |
| [DP-024: Граница recovery claim и admission Runtime](DP-024-runtime-recovery-claim-admission-boundary.md) | Approved / Partial; TASK-081 isolated local ordering/fence test-owner models; real-owner/provenance/durable claim/permit absent; integrated proofs Planned |
| [DP-027: Runtime Diagnostics v1](DP-027-runtime-diagnostics-v1.md) | Draft / Partial; mailbox, component hooks, Host/value-binding wiring и isolated C1/C2-Pull/C2-Binding реализованы; TASK-121 design и TASK-122 isolated binding опубликованы (PR #123, P10R-122-001 PASS); TASK-123 Design M123-002 published (PR #124, P10R-123-001 PASS); TASK-124 isolated admission/resource core опубликован (PR #125, P10R-124-001 PASS); TASK-125 isolated Stage A strict DTO/HTTP projection опубликована (source 13311d957cccd479c456bab9635c382f3cbdd28b, PR #126, merge f537d5eceafede6eec1e168c1db4acfdc57ccc2c, P10R-125-001 PASS; terminal Consumed(P10) / NoneTerminal / Unissued); [TASK-126](../../tasks/TASK-126-STAGE-B-TRANSPORT-REFINEMENT.md) Design-only Stage B transport refinement projected In Progress (gates/subject в newest matching task envelope); Stage B implementation Not Activated; transport runtime/provisioning/production composition proofs deferred; production C2/C3 Not Activated; Gate11 открыт |
| [DP-028: Пилот управляемого Runtime](DP-028-managed-runtime-pilot.md) | Утверждён Owner для TASK-162 / реализован в кандидате |

## Publisher governance proposals

Отдельное governance research; предложения не расширяют Runtime implementation и не разрешают publication recovery.

| Document | Status |
| --- | --- |
| [DP-025: Controlled Publisher Recovery](DP-025-controlled-publisher-recovery.md) | Draft / Planned; не реализовано и не активировано |
| [DP-026: Fenced Mutation Gateway](DP-026-fenced-mutation-gateway.md) | Draft / Planned; не реализовано и не активировано |

## Focused execution notes

[TLS execution v1](runtime-tls-enforcement.md) определяет startup-loaded material,
bounded TLS handshake и HTTP1 WSS; TASK-107 опубликована через PR #107,
merge `af61085843fd1666aec68d635daef944f2993972`. Gate 9 технически закрыт
решением Owner; см. [closure evidence и ограничения](../reviews/gate-9-closure.md).
Прежние timeout notes: [read](runtime-read-timeout.md),
[write](runtime-write-timeout.md), [idle](runtime-idle-timeout.md).
