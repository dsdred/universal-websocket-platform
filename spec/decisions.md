# Перечень решений

[ADR-0007](../docs/ru/adr/0007-operator-security.md) утверждает локальную учётную запись оператора, серверную сессию и единую границу доступа Control Service.

[ADR-0006](../docs/ru/adr/0006-persistent-configuration-storage.md) утверждает
SQLite для долговечных Workspace, Configuration и ConfigurationVersion.
Транзакции охватывают связанные доменные операции. Runtime containment
сохраняет отдельный ledger.


В этом файле перечислены архитектурные решения и открытые вопросы. Подробное описание решений размещается в `adr/`.

## Принятые решения

- [ADR-0008](../docs/ru/adr/0008-http-request-reply-handler.md) фиксирует утверждённые Owner границы HTTP Request–Reply Handler TASK-164. Реализация запланирована и требует отдельного разрешения.

- TASK-064 реализует, независимо верифицирует и публикует через PR #68
  отдельный bounded DP-015 durable
  primitive Satisfied-outcome prerequisite: `OutcomeSatisfied` сохраняется
  после exact post-claim revalidation и replay-ится с тем же Launch Attempt ID
  в текущей и reconstructed storage boundary без новых lifecycle callbacks.
  После terminal publication отдельный intake реактивировал TASK-026; isolated
  orchestrator and 19/19 proofs are implemented, independently verified, and
  Coordinator Accepted. DP-016 остаётся Approved / Implemented in isolation;
  task commit `77c9ee1abe5e34ec20e49fd3c1bc760f9d9d605a` опубликован через PR #69 и
  merged как `84c7dac0d6c323de2e46b931d918f076932e74df`.

- TASK-063 завершена и опубликована через PR #66 с independent Architect
  verdict `READY — UNBLOCK TASK-026`, matrix 7/10/2/0/0/0. Separate normal
  intake 2026-09-09 реактивировал TASK-026 в неизменной bounded boundary, но
  independent Reviewer A-001 и Architecture Reconciliation доказали missing
  DP-015 durable Satisfied-outcome prerequisite. TASK-026 Blocked, prerequisite
  Not Activated, current production/test implementation отсутствует, DP-016
  остаётся Approved / Planned, Coordinator Acceptance не пройдена.

- TASK-049 — завершённая и Coordinator-Accepted (2026-08-28) design-only
  refinement в Draft DP-020 и Approved DP-015 для replay-first orchestration
  admission и late generation allocation. TASK-057 реализует этот отдельный
  prerequisite изолированно; TASK-060 prospectively accepts четыре exact claims
  через event `9199e91e-82cf-4b94-8e9d-c81ba91015b6`, а Historical Equivalence
  остаётся `Not Proven`. TASK-061 immutable historical verdict остаётся `READY
  — UNBLOCK` с matrix 7/10/2/0/0/0. Fresh TASK-026 end-to-end evidence proves
  row 15 insufficient for then-current live readiness. TASK-062 реализовала,
  независимо приняла и опубликовала отдельный bounded DP-015 parent-
  terminalization prerequisite через PR #65. TASK-063 restored row 15 as
  Compositional and returned `READY — UNBLOCK TASK-026`, matrix 7/10/2/0/0/0.
  At TASK-063 closure TASK-026 was Ready to Reactivate; later reactivation
  proved that rows 2 and 14 require the distinct DP-015 durable Satisfied-
  outcome prerequisite and returned TASK-026 to Blocked. TASK-064 subsequently
  implemented, independently accepted, and published that bounded prerequisite
  through PR #68; current TASK-026 supplies the independently verified and
  Coordinator-Accepted isolated orchestrator.

- [`ADR 0001: Базовая реализация Control Service`](../docs/ru/adr/0001-bootstrap-control-service.md)
- [`ADR 0002: Configuration DSL`](../docs/ru/adr/0002-configuration-dsl.md)
- [`ADR 0003: Runtime Architecture`](../docs/ru/adr/0003-runtime-architecture.md)
- [`ADR 0004: Handshake Runtime Dependency Boundary`](../docs/ru/adr/0004-handshake-runtime-dependencies.md)

## Установленные ограничения проекта

Следующие исходные условия не заменяют ADR, Active/Frozen ARCH или Approved DP:

- Миссия проекта определена в `00-product/vision.md`.
- Архитектурные принципы определены в `01-principles/architecture-principles.md`.
- Первый Control Service реализуется на Go 1.25 с Chi Router и `slog`.

## Определённые архитектурные границы

- TASK-068 утверждает зеркальный DP-023 (`Approved / Planned`) как initial
  implementation boundary DP-022: host-kernel-enforced process-lifetime
  exclusive capability, durable same-domain append-only expected-tail ledger и
  одна fresh opaque generation являются одним safety-atomic bootstrap. Первый
  последующий code slice ограничен package `internal/runtimecontainment`, одним
  real local adapter, fatal fencing и subprocess/crash/restart/concurrency/
  durability proofs. Evidence reader, composition, DP-017 recovery, DP-018,
  production integration и activation остаются отдельными неактивированными
  slices; product capability не изменена.
- ADR-0003 определяет component boundaries Runtime и Provider-based composition.
- DP-020 и DP-021 сохраняют Design Status Draft. DP-022 имеет Design Status
  Approved по отдельному решению TASK-067; DP-023 имеет Design Status Approved
  по явному решению Architect TASK-068. TASK-069 реализовала, независимо
  проверила, приняла и опубликовала isolated Windows-only first bootstrap
  DP-023 в `main@8eebcbc065f0aeb1c88a3be1c76ba586dfd34d19`. По explicit Coordinator
  decision DP-023 имеет Implementation Status
  `Implemented in isolation`; DP-022 имеет `Partial` для завершённого и
  опубликованного isolated reader TASK-070. Опубликованная TASK-071 добавляет
  prerequisite Owner provenance/exact-attempt snapshot. TASK-073 завершена,
  Coordinator Accepted и опубликована через PR #78: isolated private full-tuple
  evidence composer/use-once handle существует в
  `internal/runtimeexecutionevidence`. Это сохраняет статус DP-022 Partial и не
  создаёт production composition или activation. TASK-074 завершила private
  containment composition/admission/provider gate, получила Coordinator
  Acceptance и опубликована через PR #79 как merge
  `bfab084c1a9664181027650b092bf240e04af435`. TASK-075 активирует только
  следующий read-only assessment slice DP-017. Independent Architecture
  Confirmation TASK-075 — `APPROVED` с одним required minimal mutation-free
  DP-015 per-Instance command snapshot seam, blocking findings 0. Seam и private
  assessment package реализованы изолированно и независимо проверены; durable
  recovery authority и production wiring не созданы. Статусы design не
  повышаются task implementation или commit.
- ARCH-004 определяет Runtime Instance, Launch Attempt и deployment identity
  model; минимальный in-process Runtime Lifecycle Owner и process-local
  isolated operational identity/command stores реализованы, а external durable
  persistence и production routing operational сущностей отсутствуют.
- ARCH-005 определяет Configuration Loader, Snapshot provenance и loading boundary.
- DP-007–DP-013 сохраняют Design Status Draft; DP-014–DP-019 имеют Design
  Status Approved. Статус не повышается реализацией или commit. DP-012 и
  DP-013 реализованы изолированно; DP-014, primitive boundary DP-015 и partial
  DP-019 parent/phase sequential core и command-boundary Continue/pending-Stop
  rendezvous, TASK-057 replay-first/late-generation admission, принятый/
  опубликованный TASK-062 bounded parent-terminalization repair и опубликованный
  TASK-064 durable primitive Satisfied outcome реализованы изолированно.
  TASK-026 реализует и независимо верифицирует isolated orchestrator DP-016.
  DP-015 Implementation Status остаётся Partial; DP-016 — Implemented in
  isolation; DP-017 сохраняет Planned overall, хотя read-only assessment
  TASK-075 реализован изолированно. Полный DP-015/DP-019 extension, durable
  recovery/reconciliation DP-017 и DP-018–DP-019 сохраняют Planned overall.

## Ожидающие отдельного решения

[TASK-132](../docs/tasks/TASK-132-PRODUCTION-RUNTIME-OBSERVATION-DESIGN.md)
предлагает [ADR-0005 Draft / Not Implemented](../docs/ru/adr/0005-production-runtime-observation.md):
Owner lifecycle authority, retained Host-owned execution facts и read-only
validity adapter. Это pending proposal, не Approved решение или implementation
permission. Production composition/target/security admission остаются отдельными
prerequisites; TASK-131 и protected stages не активируются, Gate 11 OPEN.
Actual task gates и admission verdict определяются newest matching task envelope.

TASK-078 Completed — Coordinator Accepted; accepted readiness subject
`4c73bc9fd72ca61d28c2e67f454e936178d46b2a` опубликован source `8687758` через
PR #83 как merge `4dad1af14102f516784cb1ae0ef39a59fec6b0ec` (local Git facts).
Его четыре item7 gaps остаются implementation prerequisites.

TASK-080 explicit independent Architect decision утверждает
[DP-024 Approved / Partial](../docs/ru/design/DP-024-runtime-recovery-claim-admission-boundary.md).
Exact-scope outer serialization token отделён от owner-local locks; external
CAS/readback/evidence/authorization/waits не проходят под ними. DP-015 §13.1
parent/preclaimed StopOld/occupant/rendezvous/private phase permit остаются одним
internal atomic transition; persistent DP-015 adapter compatibility отдельно.
Local sticky fence/reservation не committed claim, success или permit.
Successful durable complete claim CAS — commit/publication point; exact readback
и повторная validation epoch/revisions/current unfenced authority предшествуют
single local issuance. Unknown outcomes inspect-first, same-candidate retry
только после proven absence; generation invalidation запрещает выдачу даже при
committed CAS. Восемь crash cuts не возрождают old permit. Все relevant origins
должны authentically proven terminated; client expiry этого не доказывает.
Approved DP/ARCH/ADR semantics не изменены. TASK-081 реализует только private
`internal/runtimerecoverycoordination`: explicit exact-scope participant, closed
aggregate/command test-owner models, detached complete membership/revisions,
startup/sticky admission fence и local reservation/epoch/fatal invalidation.
Owner locks не сохраняются при simulated external I/O; local revalidation не
claim/permit/authority. На TASK-081 publication checkpoint Implementation Partial
относился только к этой isolated foundation по explicit TASK-081 role decision. Четырнадцать integrated proof obligations
Planned; P5 authentic origin и P8/P9 durability Deferred, full executable PASS нет.
TASK-081 accepted source manifest `acefebe25d8a1053d6af0af00bbc1625014876c4`
опубликован commit `f5818c6e0500ede49fc1f3c4b314db63e16affc1` через PR #86
как merge `4a2a575577f180527fa7a9b5499da037b294bb06` по local immutable Git
metadata; cached refs/local metadata не являются fresh network evidence.
[TASK-082 readiness](../docs/tasks/TASK-082-REAL-OWNER-PARTICIPATION-READINESS.md)
Completed — Coordinator Accepted; immutable source `6cfb17bff4246d17e41107755ace0fa3b6d96850`
reconstructs accepted manifest `aa97244d3f46cb7f535af69d6a86babe12780f26`, PR #87
merge `cf17b1728349bca9ac3916c88a00445f021cc4a9` by local Git metadata only.
Assessment READY; full real-owner/generation integration SPLIT REQUIRED / NOT READY
AS ONE BOUNDED TASK. Its immediate implementation intake was NOT READY pending
concrete seam contract and Size Guard decomposition.
[TASK-083 design](../docs/tasks/TASK-083-REAL-OWNER-PARTICIPATION-DESIGN.md) —
historical Completed — Coordinator Accepted, source manifest
`7a982b3b997cbe4d5c499829a355ce8824d8ce34`, commit
`bafe45972bf0da17b10aaa8096cac9d8d59cdbe3`, PR #88 merge
`fb906b335523b933d7cdf3c634ca9946bcb410f0` by local immutable Git metadata.
This published design records DP-024 §15 typed non-rebinding attachment, complete
coverage, membership/absence revisions and planned root client/fatal ordering;
publication added no executable capability and does not resume original work.
Cached metadata is not fresh remote/P0–P10 proof.

[TASK-091 implementation](../docs/tasks/TASK-091-CURRENT-AUTHORITY-HANDOFF.md) —
TASK-091 — Source-Minted Current-Authority Handoff, bounded A1 Implementation,
verification-stable `In Progress`, branch
`feature/task-091-current-authority-handoff`, baseline
`587b55bdda0aa4ee92f2ce1827481e8dab51da86`. Actual gates/closure resolve only
from its newest valid matching Recovery Evidence Envelope. Additive DP-024 §21
records the isolated source/issuer, one-time generation binding, detached observation
and actual keeper inspection boundary implemented in this worktree. Local binding
is not continuing external authority; later use requires fresh local revalidation.
Architecture Confirmation PASS; Verification, Review and Acceptance remain separate
gates. Sole next recommendation: A2 joint real-owner session/reservation fresh
readiness and Size Guard after independent A1 Acceptance, Not Activated; no successor
ID or branch assigned. A2 implementation is not Ready yet. B persistent-owner/claim/
provenance conformance remains unresolved; successful durable qualification/full
item7 remain Not Ready and integrated P1–P14 Planned. DP-024 stays Approved / Partial;
DP-017 stays Approved / Planned overall. No startup opening, claim, permit,
lifecycle/reconciliation/release, production wiring or status promotion.

[TASK-090 published readiness](../docs/tasks/TASK-090-CLOSED-LOCAL-SESSION-READINESS.md) —
TASK-090 — historical Completed — Coordinator Accepted, accepted source manifest
`dacc667c07fa126151fe49ea5b356a4edc7d9d06`, source commit
`9a2aa9f33e9e9c7b4244024ab12437a27891a74b`, PR #95 merge
`587b55bdda0aa4ee92f2ce1827481e8dab51da86` by local immutable Git metadata.
Its additive DP-024 §20 establishes exact A1 implementation readiness/decomposition
and dependent A2 limitations; publication added no runtime capability. Historical
acceptance is not a fresh gate; cached facts are not fresh remote or Publisher
P0–P10 evidence. Original readiness work is not resumed.

[TASK-089 published design](../docs/tasks/TASK-089-CURRENT-AUTHORITY-JOINT-SESSION-DESIGN.md) —
TASK-089 — historical Completed — Coordinator Accepted, accepted source manifest
`4bdbdeb29093339c9adcb6d42f19391c5c3868e2`, source commit
`b010b00fc517e58177a1cbe46355168c558f471f`, PR #94 merge
`0a9b5d4e9d33cbf30216999c5e6e8abc6dff4ccb` by local immutable Git metadata.
Its additive DP-024 §19 supplies the private current-authority handoff/joint
observation design prerequisite; publication added no runtime capability.
Historical acceptance is not a fresh gate; cached facts are not fresh remote or
Publisher P0–P10 evidence. Original design work is not resumed.

[TASK-088 published readiness](../docs/tasks/TASK-088-RECOVERY-QUALIFICATION-READINESS.md) —
TASK-088 — historical Completed — Coordinator Accepted, accepted source manifest
`5d66cadf5a65144df49356532f40806f787558b3`, source commit
`2870188eb59c843886369cefa8ab589535bc77e4`, PR #93 merge
`5aa367713c5e93abb752dcf25ff1d7b41ae7b5f0` by local immutable Git metadata.
Its additive DP-024 §18 readiness/decomposition supplies this design prerequisite;
publication added no runtime capability. Assessment Ready; full item7/P1–P14
integration Split Required / Not Ready as one bounded task. Historical acceptance
is not a fresh gate; cached facts are not fresh remote or Publisher P0–P10 evidence.

[TASK-087 published implementation](../docs/tasks/TASK-087-FATAL-SOURCE-CLOSED-ASSEMBLY.md) —
TASK-087 — historical Completed — Coordinator Accepted, accepted source manifest
`11119b8e440809756783360455c8cc75472d6182`, source commit
`e1e03cb9fa898d4a784de06886070ba6c6a49cae`, PR #92 merge
`ca01f7cc5b94c59d6402aeac0eba33e2070f003a` by local immutable Git metadata.
Keeper-associated source roots, complete registration and typed fatal publication/
completion joins cover all seven actual sites; opaque closed assembly supplies the
same roots/participant to real DP-014/015 owners. Capture remains sequential,
not joint/current-authority or qualified no-claim proof. Coordinated writers stay
closed; authorized replay has zero lifecycle/provider callbacks. Authentic durable
origins/stores, claim/resume/issuance and production wiring remain absent.
Historical acceptance does not transfer to current gates; cached local facts are
not fresh remote or Publisher P0–P10 evidence.

[TASK-086 readiness](../docs/tasks/TASK-086-FATAL-SOURCE-COMPOSITION-READINESS.md) —
TASK-086 — historical Completed — Coordinator Accepted, accepted source manifest
`539567e4dd250b32094a708f919cbcf0649b50c8`, source commit
`f159fb9bbd6ba07a49465ac20c56b54aafd47954`, PR #91 merge
`fac149e1fdcfcd402e5872ae60336b083f1e3b22` by local immutable Git metadata.
Its Approved DP-024 §16 plan is the implementation prerequisite for TASK-087;
publication added no runtime capability. Historical acceptance does not transfer
to current gates. Cached local facts are not fresh remote or Publisher P0–P10 evidence.

[TASK-085 implementation](../docs/tasks/TASK-085-DP015-COORDINATION-PARTICIPATION.md) —
TASK-085 — Completed — Coordinator Accepted, accepted source manifest
`2b399f887e312eef51e38845f53799115ee40e44`, source commit
`0d9c433086a96641eaff63dfa6d506f311bd69bb`, PR #90 merge
`7daefc0b96c8127a7f884b521686998a2181d43a` by local immutable Git metadata.
Its closed complete DP-015 slice is the prerequisite for TASK-086; historical
acceptance does not transfer to current gates. Cached local facts are not fresh
remote or Publisher P0–P10 evidence.
TASK-085 adds complete closed command participation, membership/link snapshots,
checked local epochs and storage-wide replacement under the existing Approved
§15 contract. Twenty-eight added tests (25 proof, three regression) distinguish
package-local successful fixtures, historical successful legacy execution and
closed real-owner rejection; none proves startup, fatal authority or recovery.
Serial focused stress/full regression/vet pass; race is unavailable with CGO
disabled. An earlier concurrent legacy bounded-yield test failure and subsequent
serial passes remain verification limitations, not a proven contention diagnosis.

Published prerequisite TASK-084 — Completed — Coordinator Accepted, accepted source manifest
`6d7375e6267d7d48abb9bebdf4737d5521607c4d`, source commit
`4ddaf8272b537b27b825d854d8cd0b325f49bd2e`, PR #89 merge
`20f5ba532ba9a1dbaa16c00796662fc6191d0ff5` by local immutable Git metadata.
Its closed leaf/DP-014 slice is the prerequisite for TASK-085; historical
acceptance does not transfer to current gates. Cached local facts are not fresh
remote or Publisher P0–P10 evidence.
DP-024 remains Approved / Partial for TASK-081 local models and TASK-084/TASK-085
closed real-owner slices. Durable provenance, persistent aggregate/complete
commands/claim, original storage authority, reconciliation/release/reporting and
production wiring remain separate prerequisites. Historical source evidence does
not substitute for current TASK-087 Verification/Review/Acceptance.

TASK-080 accepted subject `70302b93b3908b0216ce79298ade7ae0e10d123b` опубликован
source `eac6f6eac0a19fbea4d4c47e978124e7fc6cd6eb` через PR #85 как merge
`ac82aa29b9aaf7d25a0822b7ef3b3785b9149b18` по local immutable Git metadata.
TASK-079 accepted subject `15047580e43ee0a177bc35619f9f0dfaee2b2ae5` опубликован
source `4ead8a82ac04a227121cd53b35b190a9a4a0182c` через PR #84 как merge
`0d018c42ff2244e80b05f7ea9e0e58b0966f6413`; его Draft уточняется этой задачей.

Historical TASK-069 blocker `ARCH-B-001` доказал необходимость independently
delivered immutable trusted provisioning descriptor, который связывает
expected canonical root, physical root identity и storage-authority identity и
не позволяет candidate storage self-attest expected values. Bounded mirrored
DP-022/DP-023 amendment закрепляет existing-only anchor/ledger и fail-closed
missing/mismatch/alternate/copied-store semantics. Fresh Architect review
фактических amended EN/RU bytes — `APPROVED`, blocking findings 0, иных
известных design/readiness prerequisites для first slice не было. TASK-069
завершила exact Windows-only bootstrap, получила Coordinator Acceptance по
newest valid matching envelope и опубликована task commit
`046ddcfaa0a5f73e8821de71b578a0db4d2a3ecd` в
`main@8eebcbc065f0aeb1c88a3be1c76ba586dfd34d19`. DP-023 — `Approved /
Implemented in isolation`; DP-022 теперь `Approved / Partial` только для
завершённого isolated reader TASK-070, prerequisite provenance/read TASK-071 и
published full-tuple composer TASK-073 и published private composition gate
TASK-074. TASK-075 реализует следующий read-only assessment изолированно,
потребляя эти существующие read/evidence boundaries. Ни один slice не wired в
Control Service; recovery claim/permit/barrier/release, reconciliation,
reporting и Production Activation отсутствуют.

Historical TASK-070 Architecture Confirmation обнаружил отдельный blocker
`TASK-070/ARCH-B-001` для exact evidence-reader slice. Разрешённое
пользователем focused зеркальное уточнение Approved DP-022 прошёл независимый
Architecture Confirmation фактических EN/RU bytes 2026-09-28: `APPROVED`, 0
blocking. First-slice private `(domain, generation)` reader отделён от later
composition-owned full-tuple DP-014 binding validation; explicit question
задаёт projection `GenerationTerminated`/`CoveredResourcesAbsent`, later
full-tuple evidence получает одноразовую freshness identity, а обнаруженный
fatal fault вызывает обязательное DP-023 fencing без durable/product write.
Все четыре пункта blocker закрыты; иных architecture prerequisites для package
reader не было. TASK-070 завершена, Coordinator Accepted и опубликована через
PR #75. TASK-071 также завершена и опубликована через PR #77, добавив isolated
DP-014 provenance/read prerequisite. TASK-073 завершила следующий ordered
full-tuple composer slice, получила Coordinator Acceptance и опубликована через
PR #78. TASK-074 завершила и опубликовала subsequent private containment
composition/admission/provider gate через PR #79 без Control Service wiring.
TASK-075 реализует только read-only assessment DP-017 и required minimal
mutation-free DP-015 snapshot seam; focused proofs, independent Tester и fresh
pre-documentation Review проходят с 0 blockers. Durable recovery
claim/permit/barrier/release, reconciliation mutation и production wiring не
реализованы.

Delivery, Message Persistence, Plugin ABI, production deployment adapters, operational
diagnostics и supervision требуют сфокусированных решений в соответствующих
вехах. Их отсутствие не отменяет уже определённые component, configuration и
deployment boundaries.

Draft DP-011 определяет in-process integration
`PrepareStart -> Load -> Build -> Start`. Draft DP-012 определяет
repository-backed Source composition и реализован изолированно. Draft DP-013
определяет process-local management routing и authorization-before-mutation;
package `internal/runtimemanagement` реализует этот contract изолированно.
Approved DP-014 определяет focused contract ARCH-004 §19(2): durable aggregate Runtime Instance,
append-only membership Launch Attempt с immutable parent/ID/version pin и
monotonic child lifecycle facts, opaque identity namespaces, conditional
revision, atomic phase-sensitive lifecycle publication и
inspect-after-indeterminate boundary. Он не создаёт persistence
implementation сам по себе; package `internal/runtimeidentity` реализует этот
contract изолированно на process-local in-memory storage. External durable
schema, API, recovery и production wiring отсутствуют. Design gate §19(2)
закрыт.

Изолированная реализация DP-013 не разрешает integration. Approved
DP-014–DP-018 закрывают focused design gates ARCH-004 §19(2)–(6). DP-014 и
primitive boundary DP-015, partial DP-019 parent/phase sequential core и
command-boundary Continue/pending-Stop rendezvous, policy-neutral orchestration
authorization surface, managed Flow/Start-claim continuation, OwnerClaimView,
  execution-generation binding/load sequence, concrete composition-private
  invoker TASK-043 и replay-first/late-generation admission TASK-057
  реализованы изолированно. Authorization policy и external persistence,
  management integration/API и Production Activation отсутствуют.

Approved DP-015 определяет focused contract ARCH-004
§19(3): opaque command identity в exact authorized scope, immutable intent,
durable claim до lifecycle delegation, same-intent replay без mutation,
per-Instance barrier для unresolved command, mandatory tracked-Start Stop и
  truthful indeterminate outcome. Package `internal/runtimecommandidempotency`
  реализует claim/replay store и TASK-057 replay-first inspection,
  claim/revalidation, late-generation provider custody и managed-rendezvous
  ordering изолированно на process-local in-memory storage. TASK-064 добавляет
  distinct durable primitive `Satisfied` outcome и replay-equivalence proofs;
  TASK-064 принята Coordinator изолированно. External schema, API,
  recovery и production wiring отсутствуют. Design gate §19(3) закрыт; DP-015
  Implementation Status остаётся Partial.

Approved DP-016 определяет focused contract ARCH-004
§19(4): exact-version activation, ordered replacement через
Stop-to-proven-release, fresh-attempt explicit rollback, zero Host overlap и
phase-specific concurrency/cancellation. Для обязательного Stop-during-Starting
он требует private Start-claim continuation DP-011/DP-013 после sole Owner
claim и до Load; managed Flow/continuation, binding sequence и concrete
composition-private invoker TASK-043 реализованы изолированно. DP-016 не
создаёт lifecycle implementation, API, recovery или production wiring.
Approved DP-016 закрывает design gate §19(4); само это design decision не
создавало implementation. Historical TASK-044 `UNBLOCK TASK-026` superseded recheck:
DP-015 tracked-Start managed-parent плюс preclaimed `StopOld` admission
prerequisite с historical matrix 7 Direct / 9 Compositional / 2 Missing core /
1 Missing prerequisite / 0 Deferred. TASK-046 фиксирует additive contract, а
TASK-047 реализует его изолированно. Fresh reassessment принимает `READY —
UNBLOCK TASK-026` с matrix 7/10/2/0/0/0 как historical readiness evidence.
DP-016 остаётся Approved; на этом historical recheck implementation была
Planned, а cycle TASK-026 стала Blocked после repeat Architecture `NEEDS
DECISION` / `SPLIT REQUIRED`, которая
  выявила отсутствие replay-first inspection и late generation allocation.
  TASK-049 — завершённая и Coordinator-Accepted design-only refinement;
  TASK-057 реализует isolated prerequisite, TASK-060 prospectively accepts
  четыре exact claims, а TASK-061 historical accepted result остаётся `READY —
  UNBLOCK` с matrix 7/10/2/0/0/0. Fresh TASK-026 evidence requires a separate
  bounded DP-015 parent-terminalization repair before live implementation can
  resume. TASK-062 implemented, independently accepted, and published it in
  isolation. TASK-063 returned `READY — UNBLOCK` with matrix 7/10/2/0/0/0; at
  its closure TASK-026 was Ready to Reactivate. Later reactivation proved the
  distinct DP-015 durable Satisfied-outcome prerequisite. TASK-064 implements,
  independently accepts, and publishes that prerequisite through PR #68;
  TASK-026 now implements the isolated orchestrator and is Completed —
  Coordinator Accepted after independent Tester, PROCESS-002, Scope Audit, and
  final Reviewer gates. Task commit
  `77c9ee1abe5e34ec20e49fd3c1bc760f9d9d605a` is published through PR #69 and
  merged as `84c7dac0d6c323de2e46b931d918f076932e74df`.

Approved DP-019 определяет focused internal integration contract, необходимый
для реализации DP-016 без ослабления proofs: exact authorization tuple
OperationalDomain/Workspace/Configuration/Runtime Instance/action/target
version; callback-scoped DP-015 parent/phase claims для replacement/rollback;
private DP-011/DP-013 Start-claim continuation; publication exact Owner-issued
attempt и execution-generation binding до Load. Implementation Status DP-019 —
Planned overall; durable parent/derived-phase storage, callback capability и
strict sequential core реализованы изолированно в TASK-028, command-boundary
Continue/pending-Stop rendezvous — в TASK-029, а managed gates, continuation и
binding sequence — в TASK-037. Он не меняет Owner
lifecycle semantics, не создаёт orchestrator/API и
не реализует TASK-026 автоматически; DP-019 остаётся Planned overall, а
reactivation требует отдельного Coordinator selection.

Approved DP-017 определяет focused contract ARCH-004
§19(5): exact fail-closed restart assessment, durable recovery claim,
DP-014-owned execution binding после attempt claim и до Load, разделение
last-confirmed durable facts и attempt/generation-bound execution evidence,
phase-sensitive reconciliation primitive/linked commands без lifecycle replay
и reopening admission только после coherent fully terminal verification.
Resource absence даёт Failed/interrupted; Stopped требует exact proof
Host-owned shutdown completion. Persisted Running, PID, address, time или probe
отдельно не восстанавливают ownership. DP-017 не создаёт recovery store/schema, adapter,
executor, API, automatic restart или production wiring. Design gate §19(5)
закрыт.

Approved DP-018 определяет focused contract ARCH-004
§19(6): exact failure ownership сохраняется у component boundary; только
authoritative fact проецируется в scoped allowlist operator report; valid
negative outcomes не relabel как errors; exact owner/phase precedence задаёт
stable category; unknown content fails closed; replay scoped projection version;
delivery failure не меняет lifecycle/command truth и не повторяет work. DP-018
не создаёт report model/projector/adapter, API или production wiring. Approved
DP-018 закрывает design gate §19(6), а Approved predecessor set DP-014–DP-017
уже закрывает design gates §19(2)–(5); implementation остаётся отсутствующей.

TASK-021 закрыла design gates ARCH-004 §19(2)–(6), TASK-022 исправила root
README drift, TASK-023 реализовала bounded isolated DP-013 package, а TASK-024
реализовала bounded isolated DP-014 package. TASK-025 реализовала DP-015
package изолированно и завершена как `Completed — Coordinator Accepted`.
Concrete policy, external
persistence, management integration/API и Production Activation не
активированы и остаются отсутствующими.

Package `internal/runtimelaunchflow` реализует base DP-011 и additive managed
Start-claim continuation изолированно; TASK-043 добавляет concrete
composition-private invoker в `internal/runtimemanagement` без изменения
ожидающих решения production boundaries.

At the historical initial architecture-discovery checkpoint TASK-026 была
зафиксирована как `Blocked by Architecture`; упрощённый adapter Variant B был
отклонён, а Coordinator Acceptance/commit/publication были запрещены.
Design-only TASK-027 устраняет только design ambiguity через DP-019; следующая
implementation prerequisites не активируется автоматически.
TASK-027 завершена как `Completed — Coordinator Accepted` после независимого
review `Approved` с blocking findings 0. DP-019 остаётся Approved/Planned;
Acceptance design task не снимает TASK-026 blocker и не авторизует
implementation. На момент Coordinator closure commit и publication ещё не
выполнялись; впоследствии task commit
`7ac0a6b372d9e54c73d024703e6d3ee4b06e15cd` опубликован через PR #27 и merged
как `2c017aace7e56a4747d3cecbe8ff3f6cf53e009f`.

TASK-028 реализует только independently testable partial DP-019 core в
`internal/runtimecommandidempotency`: exact Replace/Rollback intent, durable
parent/derived-phase records, callback-scoped generation-bound capabilities,
strict optional StopOld затем StartTarget order, replay, unresolved barriers и
reconstruction invalidation. На closure-time StartTarget foundation оставался
package-private; Continue/pending-Stop, private managed-Flow continuation,
attempt binding и production composition оставались Planned. TASK-029
впоследствии реализует только command-boundary Continue/pending-Stop;
остальные prerequisites остаются Planned. TASK-026 остаётся Blocked.
Repeat Independent Review TASK-028 — `Approved`, blocking/non-blocking 0;
Coordinator Closure Audit — PASS, Coordinator Acceptance — `Accepted`. На
момент closure commit и publication ещё не выполнялись; впоследствии task
commit `d28efa4e88e02ef528c78c3ca88b3f91945069ce` опубликован через PR #28 и
merged как `ba75e54e00c3cf1d0d87ca2a985acc9699698efd`.

TASK-029 завершена как `Completed — Coordinator Accepted`. Она реализует и
верифицирует только bounded isolated Continue/pending-Stop prerequisite внутри
DP-015 command boundary. Architecture PASS/0, Size Guard ACCEPT (`DO NOT
SPLIT`, net production `+680`), Independent Tester PASS WITH ENVIRONMENT
LIMITATION 0/0 и Independent Review `APPROVED` 0/0; PROCESS-002/status/parity,
links 886/0 и Scope Audit 25/0/0 — PASS. Coordinator Closure Audit — PASS,
Acceptance — `Accepted`; branch baseline
`ba75e54e00c3cf1d0d87ca2a985acc9699698efd`; commit, push и publication
TASK-029 не выполнялись. DP-019 остаётся Planned overall, а TASK-026 —
`Blocked by Architecture` до реализации и независимой приёмки exact
authorization/private managed invocation, OwnerClaim-to-DP-014 binding,
orchestrator и остальных remaining prerequisites.

Следующая рекомендация — отдельный bounded readiness/intake для lowest
remaining DP-019 prerequisite: exact orchestration authorization, private
managed invocation и OwnerClaim-to-DP-014 binding sequence. Она активирована
как design-only TASK-030, создавшая зеркальный Draft/Planned
[DP-020: Готовность последовательности связывания оркестрации Runtime](../docs/ru/design/DP-020-runtime-orchestration-binding-sequence-readiness.md).
DP-020 фиксирует упорядоченное implementable разложение и закрывает отложенные
design-решения. Deferred slice 1 (orchestration authorizer surface) и deferred
slice 2 (private managed invoker plus managed Flow/OwnerClaimView continuation)
получили исторически принятые partial isolated реализации TASK-031/TASK-032.
TASK-034 не меняет их acceptance или Approved DP-019, но исправляет live
conformance interpretation. TASK-035 реализует Slice 2R изолированно: exact
six-field authorization, dependency-leaf binding values, all-or-none linked
identity и unique callback-scoped command-owned rendezvous identity; sole
primitive `Boundary.ExecuteManagedStart` adapter не допускает синтез binding
после legacy claim. TASK-035 независимо принята. TASK-036 затем фиксирует
managed protocol Среза 3, а TASK-037 реализует и независимо принимает Slice 3
OwnerClaim-to-DP-014 изолированно. TASK-043 реализует concrete private
composition invoker изолированно; production wiring остаётся отсутствующим.
TASK-044 впоследствии исторически фиксирует `UNBLOCK TASK-026`; superseding
recheck TASK-026 определяет DP-015 tracked-Start managed-parent плюс preclaimed
`StopOld` admission prerequisite. TASK-046 определяет atomic parent плюс
preclaimed `StopOld` admission, а TASK-047 реализует его изолированно. TASK-026
остаётся заблокированной до отдельной readiness reassessment.

TASK-036 завершена и принята как bounded design-update перед Slice 3 после
read-only readiness inspection. Draft DP-020 теперь фиксирует единый primitive/linked
managed protocol: managed parent/StartTarget adapter, command-owned opaque
early/final gates, stateless `runtimeorchestrationcontinuation`, четыре закрытых
исхода Flow и DP-014 revision-sandwich после неоднозначного результата. Approved
DP-014/DP-015/DP-019 semantics и statuses не меняются; production code, Slice 3
implementation и TASK-026 activation не выполняются.
Independent Review — Approved 0/0; PROCESS-002, Verification Matrix, Size Guard
и Scope Audit 13/0/0 — PASS. Slice 3 остаётся следующим Planned,
неактивированным implementation-срезом.

TASK-037 активирует и реализует DP-020 Slice 3 изолированно: managed
primitive/linked parent/StartTarget paths используют общий command-owned
early/final/no-claim rendezvous protocol; новый stateless
`runtimeorchestrationcontinuation` выполняет pre-mutation aggregate
scope/revision proof, DP-014 conditional attempt claim, exact returned-revision
threading в generation bind и fresh revision-sandwich convergence; managed Flow
отображает четыре закрытых исхода и после Owner claim использует
`context.WithoutCancel`. Independent code proof — PASS 0/0; Independent
Reviewer — `APPROVED` 0/0; Coordinator Acceptance — `Accepted`, поэтому
TASK-037 завершена как `Completed — Coordinator Accepted`. Approved
DP-014/DP-015/DP-019 semantics не меняются. TASK-043 реализует concrete private
composition invoker изолированно; на момент её завершения callback, terminal
publication, DP-015 terminalization и orchestration ещё отсутствовали. TASK-026
теперь реализует их изолированно; production wiring отсутствует.

TASK-038 активирует только design/readiness reassessment Среза 4. Матрица всех
19 proofs §25 DP-016 после Reviewer B-001/B-002 rework классифицирована как
7 Direct, 10 Compositional, 2 Missing, 0 Deferred; exact verdict —
`TASK-026 REMAINS BLOCKED`. Первый bounded prerequisite candidate — отдельный
design-only atomic expected-attempt Owner Stop contract; TASK-038 не
финализировала его API. TASK-039 завершена как `Completed — Coordinator
Accepted` и фиксирует принятый Draft DP-010 design:
`StopExpectedAttempt`, `StopAttemptMismatch` и
`ErrInvalidExpectedAttempt`, active-before-last selection, mismatch без
mutation и exact ordinary-Stop convergence. TASK-040 завершена как `Completed —
Coordinator Accepted`: extension реализован и верифицирован изолированно,
repeat final Reviewer `APPROVED` 0/0. Documentation-only TASK-041 завершена как
`Completed — Coordinator Accepted (2026-08-20)` после синхронизации critical
live status drift; final Reviewer `APPROVED` 0/0, commit и publication не
авторизованы и не выполнялись. Private exact-scope composition invoker design
завершён как `Completed — Coordinator Accepted (2026-08-20)` TASK-042: Tester
`PASS` 0/0, repeat Reviewer `APPROVED` 0/0, Scope Audit 17/0/0 и PROCESS-002
Synchronized. Draft DP-021 фиксирует exact contract; на closure implementation
отсутствовала. Впоследствии task commit `ebf4421` опубликован через PR #42 и
merged как `ded3aa0`. TASK-043 реализует exact invoker изолированно и завершена
как `Completed — Coordinator Accepted (2026-08-21)` после final Reviewer
`APPROVED` 0/0, Scope Audit 21/0/0 и PROCESS-002 Synchronized; DP-021 имеет
Implementation Status Partial. TASK-044 завершает отдельную repository-first
readiness reassessment remaining TASK-026 terminal/orchestrator work и
исторически фиксирует `UNBLOCK TASK-026` с matrix 7 Direct / 10 Compositional /
2 Missing core / 0 Missing external / 0 Deferred. Superseding recheck TASK-026
подтверждает missing DP-015 tracked-Start managed-parent плюс preclaimed
`StopOld` admission prerequisite и corrected matrix 7 Direct / 9 Compositional
/ 2 Missing core / 1 Missing prerequisite / 0 Deferred. DP-016 сохраняет Design
Status Approved и Implementation Status Planned;
DP-019/DP-020/DP-021 сохраняют свои статусы. TASK-044 — `Completed —
Coordinator Accepted (2026-08-24)`, repeat Reviewer `APPROVED` 0/0, Scope Audit
16/0/0 и PROCESS-002 Synchronized. Design refinement
завершён как TASK-046 `Completed — Coordinator Accepted (2026-08-25)`; он
сохраняет DP-015 Approved и фиксирует atomic tracked-Start managed-parent плюс
preclaimed `StopOld` admission. TASK-047 реализует contract изолированно.
Fresh TASK-026 Design-only reassessment принимает `READY — UNBLOCK TASK-026` с
matrix 7/10/2/0/0/0 как historical readiness evidence. Последующий
implementation cycle была Blocked repeat Architecture `NEEDS DECISION` /
`SPLIT REQUIRED` на DP-015/DP-020 refinement replay-first admission и late
  generation. Design refinement завершена как TASK-049 и принята Coordinator
  2026-08-28; TASK-057 реализует isolated prerequisite, TASK-060 prospectively
  accepts четыре exact claims, а TASK-061 сохраняет immutable historical
  `READY — UNBLOCK` с matrix 7/10/2/0/0/0. Fresh TASK-026 end-to-end proof
  identifies one DP-015 parent-terminalization prerequisite. TASK-062
  implemented, independently accepted, and published it in isolation. TASK-063
  restored `READY — UNBLOCK` with matrix 7/10/2/0/0/0; at its closure TASK-026
  was Ready to Reactivate. Later reactivation proved the distinct DP-015
  durable Satisfied-outcome prerequisite. TASK-064 subsequently implemented,
  independently accepted, and published it through PR #68; TASK-026 now
  implements and independently verifies the isolated orchestrator.

TASK-066 — завершённая Design-only задача (`Completed — Coordinator Accepted
(2026-09-20)`). Создан зеркальный DP-022
[DP-022: Граница containment исполнения Runtime и evidence](../docs/ru/design/DP-022-runtime-execution-containment-and-evidence.md)
(на момент задачи — Draft/Planned), который определяет containment/evidence
prerequisite, требуемый DP-017 §11:
эксклюзивная containment capability для одного containment domain, ровно одна
execution generation на успешное acquisition, durable containment ledger с
явным supersession-фактом, termination proof конкретной предыдущей generation и
отдельный shutdown-completion evidence, закрытый набор исходов с `Unknown` при
любой неопределённости. На момент TASK-066 решение оставалось Draft: Approval
требует отдельного явного решения по дизайн-статусу. Containment capability,
containment ledger и evidence adapter не реализованы; ни один текущий
компонент не может доказать завершение предыдущей generation. Задача прошла
независимые Verification, PROCESS-002, Scope Audit и final Review; Coordinator
Acceptance подтверждает только принятие design-only deliverable и не повышает
ни Design Status DP-022, ни Implementation Status, ни не активирует commit,
publication или следующую task.

TASK-067 — завершённая `Design-update` задача (`Completed — Coordinator
Accepted (2026-09-21)`), формальное Design Status решение по DP-022; порядок
stages по прецеденту TASK-021. Architect проверил DP-022 против Active
ARCH-004, Approved ADR и требования DP-017 §11 и принял на stage
Architecture Confirmation явное решение:
Design Status `Approved`, Implementation Status `Planned`. Решение прошло
независимые Verification, PROCESS-002, Scope Audit 13/0/0 и final Review
(round-1 blocking C1 adjudicated `Disproven`; round-2 APPROVED, 0 blocking);
Coordinator Acceptance 2026-09-21 приняла exact design subject
`ab95d3d1c460e88df3222c3dfaf4dfb0048cf87c`. Acceptance не повышает
Implementation Status, не активирует DP-017/DP-018, production integration
или Production Activation. На момент closure commit/publication не были
авторизованы и не выполнялись — это historical closure state; task commit
`a7218683c34c1097f20065c1e1e03e24e07e122d` позднее опубликован через PR #72 и
merged как `82a03be49635690cec06d90679eb4d8b4801bade`. Ownership не
изменяется: composition уже владеет generation и containment/termination proof
по Approved DP-017 §6 и DP-014 §10, поэтому Approval не требует semantic
amendment ни ARCH-004, ни ADR, ни иного Approved DP; ARCH-004 §19 по-прежнему
содержит шесть focused-design gates, а process isolation, automatic restart,
scheduling и clustering остаются не prerequisite для initial in-process
single-node реализации. Termination proof предыдущей generation остаётся
неполучаемым в коде: repository default adapter level есть `None`, и
разделы DP-022 §17/§20 разрешают в этом случае только
`Unknown(GuaranteeNotDeclared)`, а не ложный proof.
Решение ничего не активирует: DP-017 recovery, DP-018 reporting, production
integration и Production Activation остаются Not Activated, product capability
не изменена. Следующая task не выбрана и не активирована.
