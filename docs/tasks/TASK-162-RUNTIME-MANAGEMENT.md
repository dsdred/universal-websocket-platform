# TASK-162 — Runtime Management

## Status

Completed at P10. [PR #175](https://github.com/dsdred/universal-websocket-platform/pull/175) merged as `c0cf45651baded3ede7d87116dbd710293119613`. The Recovery Evidence Envelope retains the historical verification and acceptance record.

## Task Contract

Mode: Implementation. Owner authorized the bounded in-process pilot.
Why now: TASK-160 and TASK-161 provide the persistent configuration and operator
security boundaries. Runtime foundation and isolated lifecycle components are
available. A worker process would introduce supervision and recovery prerequisites.

Branch: `codex/task-162-runtime-management`.
Baseline: `510365c03dd035d9a6136870f2b28f8722a4e5ff` (TASK-161 / PR #174;
TASK-160 / PR #173 is in its ancestry).
Dedicated worktree: `C:/Users/dsdred/.codex/worktrees/task-162/universal-websocket-platform`.
Admission evidence: remote main independently matched via Git transport and GitHub
API. No TASK-162 record or ref was found locally or on main. The one GitHub issue
search hit, PR #163, is a TASK-151 closure with no exact match in the inspected
description, comments or reviews. Existing unrelated changes reside in the
original TASK-141 worktree and are outside the evidence subject.

Definition of Done: through protected Studio and Dashboard, an operator prepares,
publishes and starts an exact version, exchanges text and binary messages with a
real external WSS client, and explicitly stops the Runtime. Shutdown releases
sessions and listener. Two configurations can run independently. Replay,
concurrency, crash isolation, migration and security properties are verified on
the actual candidate. Independent Reviewer and Coordinator Acceptance are required.

Authoritative sources: AGENT, PROCESS-001 and PROCESS-002, ADR-0002/0003/0006/0007,
ARCH-004 §19, ARCH-005, DP-010/011/012/013/014/015/016/017/018/019/022/023/028,
TASK-160/161 and the explicit approved Owner decisions. Slice 0 and four product
checkpoints are in scope, in order:

0. Execution Generation Foundation: native capability, trusted provisioning,
   exclusive ledger bootstrap and fail-closed composition.

1. Durable operational identity, attempts and commands, SQLite migration,
   atomic claim, Configuration Delete interlock and bounded crash barrier.
2. Operator-protected API, existing launch flow and lifecycle, safe outcome
   projection, exact Stop, terminal listener notification and shutdown.
3. Attempt-local deployment secret resolution and the WSS/API key/legacy echo
   profile with a real network client.
4. Existing Studio and Dashboard integration and combined product acceptance.

Size Guard: the full subject crosses multiple contract and behavior thresholds.
Owner approved the four separately verifiable checkpoints above. Reassess
before entering each, attach command outcomes and exact changed files
after each and continue on the same task branch. No partial release.

Roles: Coordinator for intake and closure, Architect for conformance,
Documentation for normative mirrors and synchronization, Developer for
implementation, Tester for proof, independent Reviewer for pre-implementation
and final review. Commit Gate requires separate exact Owner authorization.

Out of scope: recovery and unlocking, replay after crash, automatic restart,
replacement/rollback, supervision/IPC, HTTP Handler, diagnostics expansion,
health probes, TASK-131, TASK-152 Slice B, API tokens, RBAC, multi-tenancy,
cluster/HA, distributed sessions, secret management and general UI refactoring.
Next candidate: Recovery, not activated.

## Existing Coverage Report

Baseline covers SQLite scope/history/transactions, file ownership, exact
published source, operator sessions and CSRF, Snapshot detachment, launcher,
Owner concurrency and Stop, isolated command/identity stores, real WS/WSS
sessions and echo, and Node navigation/Studio/Dashboard. Missing integrated
proof: durable exact replay and claims, migration from the stock TASK-161
database with rollback, startup barrier scope, API-to-Host ownership, deployment
secret confinement and immutability, Studio-to-external-client workflow.
Use targeted proof tests, native Windows and Ubuntu WSL2 ext4 CGO-disabled
build/test/vet, native race jobs, Node, browser smoke and real WSS clients.
Record actual command outcomes and env limitations separately from baseline.

## Scope Exclusion — TASK-141

Original worktree remains outside the task subject. Before-mutation SHA-256:

| File | SHA-256 |
| --- | --- |
| .ai/PROJECT_CONTEXT.md | e697f58d98c0c6f7504385f55ce5a0db61c38a4c1f66813cd83935e8d8a60a72 |
| docs/en/roadmap/MASTER_PLAN.md | 2146ac5a1bd74242c6d5200edafdaE2382a349145e1c1d2425fd6434b2912840 |
| docs/ru/roadmap/MASTER_PLAN.md | 88adfac4200e6787c4d93ae912b56d44d64ab1de46697eb9920551068b9ea9d0 |
| docs/tasks/README.md | db22b2e5e0c9a40ef6b634f37c3c50f4aaaef992e73e83ed6699e397cab178f4 |
| docs/tasks/TASK-141-CONTROL-THEMES.md | cb861d264f529dcc631a1eb06610ae4e42df488302d82c09022145318735f720 |
| spec/current-state.md | 41d6e55d048c6fe863f9839ff8b77f0a17acf9b0df72961b01c18aaaea0312cb |

## Recovery Evidence Envelope


### Pre-implementation gate — 2026-12-12

- Verified remote main and TASK-162 availability by read-only Git/GitHub checks.
  The dedicated branch and worktree point to the exact approved baseline.
- First independent pre-implementation review: Needs Revision on the 13-path
  documentation subject, raw manifest SHA-256
  `b8b1826c5d12121a589181138a8f34507aea5bd25d157d12e9614be88e195a74`.
  DP-028 now specifies replay and version ordering, exact Owner-issued attempt
  binding, conditional publication, terminal evidence, and the scoped crash
  barrier. No product files have changed.
- First unfinished checkpoint: pre-implementation admission. Approved DP-014
  §10, DP-016 §18, DP-019 §16 and DP-022 §§8–10 jointly require an authoritative
  generation before Load. DP-023 lacks a Linux containment adapter and
  production bootstrap/provisioning. See DP-028 §6. No architecture exception
  is inferred. Slice 1 remains gated.
- Verification context: the targeted Windows baseline tests
  `TestLocalOwnershipAliases` and
  `TestSubprocessFailsClosedForMissingMismatchCopyReplacementAndCorruption`
  passed in native Windows outside sandbox. Ubuntu WSL2 started successfully;
  `findmnt -no FSTYPE -T /var/lib` returned `ext4`. These are environment and
  baseline evidence. No TASK-162 implementation verification is claimed.
- PROCESS-002 applicability: task record and linked architecture documents apply
  now. Project context, current state, roadmap and change log need factual
  status/capability synchronization at the relevant approval or delivery stage.
  No new user-facing capability exists at this checkpoint.

### Owner scope decision: Slice 0

Owner approved the cross-platform DP-023 prerequisite against the exact
13-path architecture subject whose raw SHA-256 manifest is
`0be4a393b36f74b9d3032ea8eba43f64d378c05a3483842fee220238cab4a31c`.
This authorizes bounded implementation and retains all generation guarantees.
No pilot exception, recovery, reconciliation, stage or publication is authorized.

Size Guard: DP-023 §20 separates another platform adapter and production wiring
for proof. Use internal independently verifiable 0a (Linux adapter, shared
ledger, Windows regression) and 0b (trusted offline provisioning, stock
Control Service startup and fail-closed generation gate) in this worktree.
They satisfy one generation prerequisite. Slice 1 remains gated on accepted
Slice 0. Existing coverage: the baseline Windows subprocess suite covers
exclusive acquisition, crash cuts, replacement roots, ledger corruption and
restart. Isolated composition covers exact generation and scope rejection.
Missing coverage: Linux native adapter parity, provisioned deployment with
distinct descriptor, stock startup with refusal/fatal exit, and binding
before source load through the production gate. Run real subprocess proof,
native Windows and unprivileged WSL2/ext4 build and Go suites, vet, race and
independent review. Unsupported profiles stay outside acceptance.

### Slice 0 Coordinator acceptance — 2026-12-12

- Target: TASK-162, `codex/task-162-runtime-management`, baseline
  `510365c03dd035d9a6136870f2b28f8722a4e5ff`; Slice 0 only.
- Canonical raw projected SHA-1 Git manifest: `2abbc7048d4ca20fd37dacf74c30c49321eea07c`.
  Independent Reviewer: Approved on the exact 35-path pre-envelope raw SHA-256
  subject `a4fd38385d57045b8f2d6b951226f467bc191b2f020b904450e5290986e01407`.
- Windows native and Ubuntu WSL2 ext4 (uid 65534): CGO-disabled `go build`,
  full `go test`, `go vet` and full native `go test -race` passed. Windows
  race used LLVM-MinGW. Linux source mirror matched the Windows task code.
  Linux focused proofs passed without skips for a foreign network namespace,
  authentic root bind-mounted onto its original path, file identity replacement
  and alias, lost handle, and prior same-domain generation at LoadExact.
  The stock binary test checks offline provisioning, hardlink refusal, a second
  process with a different SQLite database and the same domain, graceful restart
  and original authoring/operator contracts.
- Scope Audit: 35 Required, 0 Questionable, 0 Removable. This checkpoint includes
  the inherited pilot architecture set plus Slice 0 changes. No staged files,
  generated changes or collateral LF/CRLF changes. External TASK-141 hashes
  all matched the original manifest. The restarted generation does not clear
  any operational blocker. Concrete durable crash-fencing remains Slice 1.
- Process boundary: independent code review and Coordinator accept the bounded
  Slice 0 checkpoint. TASK-162 remains In Progress. Starting Slice 1 is in the
  existing Owner scope; no commit, publication, recovery or task closure applies.
  Linux profile is limited to one boot-bound network and root mount scope on
  local ext4; changing the kernel scope requires future trusted requalification.

```text
cmd/control-service/integration_test.go | full | present | 100644 | 509983b19603a760d2d275f174a6f40da281853c
cmd/control-service/main.go | full | present | 100644 | 39d9e3934413c944b437484b8d397fee38baf591
cmd/control-service/runtime_containment.go | full | present | 100644 | 961dc273b0728a9393fb512c4a078e96c4d4763d
docs/en/adr/0006-persistent-configuration-storage.md | full | present | 100644 | cc20f7b00bd2983b9568f10bd2f855a2ce68a5c9
docs/en/architecture/ARCH-004-runtime-deployment-and-identity-model.md | full | present | 100644 | 47678f6ed21823397141c2b012783414ee9cab51
docs/en/design/DP-013-runtime-management-routing.md | full | present | 100644 | 27f330010d5d15c0546e1c651c6462a47961587e
docs/en/design/DP-015-runtime-management-command-idempotency.md | full | present | 100644 | a3d1756922f4b02a60b231e67e8bcdf94c7123ab
docs/en/design/DP-023-runtime-process-containment-bootstrap.md | full | present | 100644 | 25c81f3ddc0b35dd447d2ae707dae3c4c1b27b32
docs/en/design/DP-028-managed-runtime-pilot.md | full | present | 100644 | b2eb0c7d66385e7549cb0d84028a61cf16f5397d
docs/en/design/README.md | full | present | 100644 | 20f3e599309bec4b04741d862dd9e3d3c8f8df62
docs/ru/adr/0006-persistent-configuration-storage.md | full | present | 100644 | 7364210d30fa41304e6fcedef95beeb0ecaf6074
docs/ru/architecture/ARCH-004-runtime-deployment-and-identity-model.md | full | present | 100644 | bc0c1ec77571e08b8ee8482c9ae2a1ce0501434d
docs/ru/design/DP-013-runtime-management-routing.md | full | present | 100644 | ff2aae74452f3d916707935e5d56e2e8921e1b10
docs/ru/design/DP-015-runtime-management-command-idempotency.md | full | present | 100644 | 5f5749aa5d70e738664fbdc9cec4decaf377feee
docs/ru/design/DP-023-runtime-process-containment-bootstrap.md | full | present | 100644 | 56b21b442d5448e969260babe2f69c66e398aab5
docs/ru/design/DP-028-managed-runtime-pilot.md | full | present | 100644 | aa9707eac14c28b6ca8e01c4b0969ccb66520c15
docs/ru/design/README.md | full | present | 100644 | 9eb18f7670bab28e05d07dca216b50f5e069a32d
docs/tasks/TASK-162-RUNTIME-MANAGEMENT.md | task-record-v1 | present | 100644 | a8a2f9359c449436545af47b4050f143bde9c264
internal/runtimecontainment/anchor.go | full | present | 100644 | 5c83744ef1a09643b77256f8184ca567e636b782
internal/runtimecontainment/capability_linux.go | full | present | 100644 | 7804c4ad94f0e140ae0ac9c397eb3a54037a3087
internal/runtimecontainment/capability_linux_test.go | full | present | 100644 | 0539d12c329245b338153a39667dee625a42ba09
internal/runtimecontainment/capability_unsupported.go | full | present | 100644 | 5c001d71ee1f325e1367d41451cdadc191138ef8
internal/runtimecontainment/capability_windows.go | full | present | 100644 | 6766208acdfab8824322a53d999c7681e9bfe518
internal/runtimecontainment/containment.go | full | present | 100644 | 3bdaadb3c68cd8b7684a69a75f8db7a69e027104
internal/runtimecontainment/containment_test.go | full | present | 100644 | fa5f89ed5dd832b536254c2dea40bf3d5e0be4ac
internal/runtimecontainment/evidence.go | full | present | 100644 | 3ff67afaa3e29bbb42af5b0bf74919f74927d5aa
internal/runtimecontainment/evidence_test.go | full | present | 100644 | 3adfe9e188d19c1b38191b26d86172d95aa35585
internal/runtimecontainment/ledger_bbolt.go | full | present | 100644 | 7698585f7a987d167440b293eb6d6e4c703a24be
internal/runtimecontainment/provision.go | full | present | 100644 | c02dcbe7d4977303bba2de5398a7b06cf0617020
internal/runtimecontainment/subprocess_test.go | full | present | 100644 | 486b885e3a7bf3eac7c44ad5d1a3320936a85e45
internal/runtimecontainmentcomposition/generation_gate.go | full | present | 100644 | 2b8aa5feaf09821ef91bcef4d97e61d832ea5cde
internal/runtimecontainmentcomposition/generation_gate_test.go | full | present | 100644 | 482532ccd1eba00909289c168f993eca432bb2eb
internal/runtimeexecutionevidence/evidence_test.go | full | present | 100644 | c76597482c74f1d0f3dc350117facfb95575dfee
internal/runtimelaunchflow/managed_flow.go | full | present | 100644 | 942f3fedcd78a1789b86e61fd40bc5b51e2850e4
internal/runtimelaunchflow/managed_flow_test.go | full | present | 100644 | 3bbaa56e0f37f7bacaeb60661c67d0fa7a4f201c
```

### Slice 1 Coordinator acceptance

- Target: TASK-162, `codex/task-162-runtime-management`, baseline
  `510365c03dd035d9a6136870f2b28f8722a4e5ff`. Slice 1 only.
- Canonical projected Git manifest: `4de4a40f027d33b87c4f7bbcaad5c248b42a5540`.
  Independent Reviewer: Approved on 48-path raw SHA-256
  `bdbac5091b93038f1a2325e5bc8023ad5e01658845d504c7ff92dd233f88e747`.
  The sole repair after the earlier approval restored baseline CRLF in store.go.
- Independent native verification: full CGO-disabled build/Go suite/vet and
  full race passed on Windows and unprivileged Ubuntu WSL2 ext4 before
  that EOL repair. Logs SHA-256:
  Windows `dd12ccae63fcbd1387a03239408eb5f32f6cb7ae3eec2ac0565ffb0975b5f6ef`,
  Linux `4a20180108187c6cc89da0c6453591b9d72e6e2b1b50a40622e89e574e2674fe`.
  Exact fresh build/vet and cmd/control-service, configurationstore and
  runtimeidentity native test/race passed on both after CRLF restoration.
  Exact logs SHA-256:
  Windows `90f15c8ffb67241c335c76f81c2bf03e1f48d44ed91613cdb30e5ad7d8da463b`,
  Linux `de626866efa2394595dac2e909a30b7e7f8c473234e503bef4ca846ac0439589`.
- Stock predecessor test: native TASK-161 binary initialized v2 on ext4 with
  interactive operator initialization and published/Draft version history.
  Final Slice 1 binary migrated it to v3 with the original login,
  byte-identical persisted ConfigurationVersion/operator and parent records,
  and exact version-history API response. Transaction rollback was checked by
  injecting a conflicting table mid-DDL. Claim replay, late Ready after Stop,
  historical-attempt substitution, scoped crash fence and Delete race passed.
- Size Guard: 13 paths beyond Slice 0, two proof units (migration compatibility
  and durable admission), both on the same transaction boundary; no separate
  release or product activation. Scope Audit: 48 required, no unexplained paths,
  empty index, six external TASK-141 SHA-256 values unchanged.
- Coordinator accepts Slice 1 within TASK-162. Slice 2 is next. Verify separately
  the protected endpoint, one accepted worker per durable permit, gated managed
  continuation, and exact Owner-authored lifecycle publication including Stop
  rendezvous. WSS profile/credentials and product UX remain later slices.
  No commit, publication, recovery, or full-task acceptance applies.

```text
cmd/control-service/integration_test.go | full | present | 100644 | 509983b19603a760d2d275f174a6f40da281853c
cmd/control-service/main.go | full | present | 100644 | cd35bac35b073666277d1060d3a9c60cc44e6968
cmd/control-service/runtime_containment.go | full | present | 100644 | 961dc273b0728a9393fb512c4a078e96c4d4763d
docs/en/adr/0006-persistent-configuration-storage.md | full | present | 100644 | cc20f7b00bd2983b9568f10bd2f855a2ce68a5c9
docs/en/architecture/ARCH-004-runtime-deployment-and-identity-model.md | full | present | 100644 | 47678f6ed21823397141c2b012783414ee9cab51
docs/en/design/DP-013-runtime-management-routing.md | full | present | 100644 | 27f330010d5d15c0546e1c651c6462a47961587e
docs/en/design/DP-015-runtime-management-command-idempotency.md | full | present | 100644 | a3d1756922f4b02a60b231e67e8bcdf94c7123ab
docs/en/design/DP-023-runtime-process-containment-bootstrap.md | full | present | 100644 | 25c81f3ddc0b35dd447d2ae707dae3c4c1b27b32
docs/en/design/DP-028-managed-runtime-pilot.md | full | present | 100644 | b2eb0c7d66385e7549cb0d84028a61cf16f5397d
docs/en/design/README.md | full | present | 100644 | 20f3e599309bec4b04741d862dd9e3d3c8f8df62
docs/ru/adr/0006-persistent-configuration-storage.md | full | present | 100644 | 7364210d30fa41304e6fcedef95beeb0ecaf6074
docs/ru/architecture/ARCH-004-runtime-deployment-and-identity-model.md | full | present | 100644 | bc0c1ec77571e08b8ee8482c9ae2a1ce0501434d
docs/ru/design/DP-013-runtime-management-routing.md | full | present | 100644 | ff2aae74452f3d916707935e5d56e2e8921e1b10
docs/ru/design/DP-015-runtime-management-command-idempotency.md | full | present | 100644 | 5f5749aa5d70e738664fbdc9cec4decaf377feee
docs/ru/design/DP-023-runtime-process-containment-bootstrap.md | full | present | 100644 | 56b21b442d5448e969260babe2f69c66e398aab5
docs/ru/design/DP-028-managed-runtime-pilot.md | full | present | 100644 | aa9707eac14c28b6ca8e01c4b0969ccb66520c15
docs/ru/design/README.md | full | present | 100644 | 9eb18f7670bab28e05d07dca216b50f5e069a32d
docs/tasks/TASK-162-RUNTIME-MANAGEMENT.md | task-record-v1 | present | 100644 | a8a2f9359c449436545af47b4050f143bde9c264
internal/configuration/handler.go | full | present | 100644 | 7d18f2b213809cc6794687659b6387f383ed4c19
internal/configuration/repository.go | full | present | 100644 | c9912e16266d437e2c955c2ccd7e93b568b4f06d
internal/configurationstore/configuration.go | full | present | 100644 | 025c21307a9635e73ad2177444df3f1c06dca174
internal/configurationstore/operator.go | full | present | 100644 | 38813010e49ec6ee29dcef330b96224250605638
internal/configurationstore/runtime_commands.go | full | present | 100644 | 7dd6c1c51f0ad4f78b6e3a1c4c5829fb9237a08d
internal/configurationstore/runtime_commands_test.go | full | present | 100644 | fc1a4c5966e53d178c4409d552af77792a89d412
internal/configurationstore/runtime_identity.go | full | present | 100644 | 18a42dc899ce766317dabdab12538f6bb92cb063
internal/configurationstore/runtime_schema.go | full | present | 100644 | 577417cb9f88ca00d458a94b1fb46f5f51dac036
internal/configurationstore/runtime_schema.sql | full | present | 100644 | 66eb50a055918642df3abde32ea026758acf20c2
internal/configurationstore/runtime_schema_test.go | full | present | 100644 | db956f459fa50f75ec8783cb24b3fd6248e70b7e
internal/configurationstore/schema_check.go | full | present | 100644 | e70d9be025bc4b1af4530a9044f8b22fc11039da
internal/configurationstore/store.go | full | present | 100644 | a4eb2554fb61dea55ab3dcfabb295b14bad46489
internal/runtimecontainment/anchor.go | full | present | 100644 | 5c83744ef1a09643b77256f8184ca567e636b782
internal/runtimecontainment/capability_linux.go | full | present | 100644 | 7804c4ad94f0e140ae0ac9c397eb3a54037a3087
internal/runtimecontainment/capability_linux_test.go | full | present | 100644 | 0539d12c329245b338153a39667dee625a42ba09
internal/runtimecontainment/capability_unsupported.go | full | present | 100644 | 5c001d71ee1f325e1367d41451cdadc191138ef8
internal/runtimecontainment/capability_windows.go | full | present | 100644 | 6766208acdfab8824322a53d999c7681e9bfe518
internal/runtimecontainment/containment.go | full | present | 100644 | 3bdaadb3c68cd8b7684a69a75f8db7a69e027104
internal/runtimecontainment/containment_test.go | full | present | 100644 | fa5f89ed5dd832b536254c2dea40bf3d5e0be4ac
internal/runtimecontainment/evidence.go | full | present | 100644 | 3ff67afaa3e29bbb42af5b0bf74919f74927d5aa
internal/runtimecontainment/evidence_test.go | full | present | 100644 | 3adfe9e188d19c1b38191b26d86172d95aa35585
internal/runtimecontainment/ledger_bbolt.go | full | present | 100644 | 7698585f7a987d167440b293eb6d6e4c703a24be
internal/runtimecontainment/provision.go | full | present | 100644 | c02dcbe7d4977303bba2de5398a7b06cf0617020
internal/runtimecontainment/subprocess_test.go | full | present | 100644 | 486b885e3a7bf3eac7c44ad5d1a3320936a85e45
internal/runtimecontainmentcomposition/generation_gate.go | full | present | 100644 | 2b8aa5feaf09821ef91bcef4d97e61d832ea5cde
internal/runtimecontainmentcomposition/generation_gate_test.go | full | present | 100644 | 482532ccd1eba00909289c168f993eca432bb2eb
internal/runtimeexecutionevidence/evidence_test.go | full | present | 100644 | c76597482c74f1d0f3dc350117facfb95575dfee
internal/runtimeidentity/durable.go | full | present | 100644 | 0ca82d683da1f8fbbeb0f026806ac689e1b0c559
internal/runtimelaunchflow/managed_flow.go | full | present | 100644 | 942f3fedcd78a1789b86e61fd40bc5b51e2850e4
internal/runtimelaunchflow/managed_flow_test.go | full | present | 100644 | 3bbaa56e0f37f7bacaeb60661c67d0fa7a4f201c
```

### Slice 2 — Managed Runtime verification

- Protected Control routes implement scoped Start, Stop, Runtime observation and
  exact command read using TASK-161 operator sessions, Origin and CSRF.
  The SQLite transaction binds a stable per-Configuration Instance ID and
  a command key to exact intent. The Lifecycle Owner allocates each Attempt,
  uses the existing DP-019 rendezvous and generation gate before Load,
  and publishes Ready only after successful Host startup. Confirmed terminal
  cleanup is tied to the exact Attempt and remains separate from an unknown
  Start outcome. Failed cleanup retains ownership and blocks new Start.
- Proof: `TestControlServiceBinaryRestart` (stock executable, protected
  observation, Draft refusal, missing TLS material, safe terminal command and
  replay); `TestManagedStopDuringStartUsesExactAttempt` (native subprocess,
  cancellation during bootstrap, converged Stop, separately an authentic
  cleanup after rejected Ready); `TestPendingStartStopRequiresLiveExactAttempt`
  (old and unbound attempts refused in the relevant cuts, durable Ready Stop
  remains available when the Start result authority is released).
- `TestDurableRuntimeClaimAttemptAndCommandReplay` covers simultaneous claim,
  immutable result, an exact pending snapshot, archived replay and late Ready
  result. `TestRuntimeCrashBarrierAndDeleteRace` covers Delete/Start and a
  previous generation's unresolved attempt. Existing Owner/continuation
  suites cover StopFailed, early pending-Stop dispatch, delayed results,
  and retained ownership. Listener tests cover listener-wide terminal errors
  and once-only delivery under concurrent Stop. A temporary Windows Go test
  overlay outside the worktree forced Owner construction to fail after the
  SQLite claim. The exact record and keyed Unknown remained visible, and the
  identical replay exposed no execution permit. The original implementation
  and test files kept their reviewed bytes. The native stock fixture
  rejects a stale exact Stop after a new Attempt and demonstrates process
  shutdown and crash/restart on both platforms.
- Windows runs reproduced an existing Close handshake test timeout on the
  clean baseline (1 failure in 8 repetitions). Its client fixture now reads
  and acknowledges the closing handshake. The focused changed fixture
  passed four consecutive runs; the production Stop contract is exercised
  through the native socket fixtures.

### Slice 3 — WSS Data Plane verification

- Deployment references resolve to attempt-local TLS chain, private key and
  API-key bytes before bind. Linux rooted opening refuses symlinks, mount
  traversal and FIFO. Windows native test refuses NTFS junction traversal.
  An explicit WSL2/ext4 run of `TestDeploymentRefusesMountedDescendant`
  passed without skipping. Cross-platform tests verify hard links, traversal
  and defensive copies.
  See DP-028 §5 for the environment, manifest, limited Linux file permissions,
  Windows ACL and external client deployment contract.
- `TestManagedRuntimeExternalWSS` launches the actual Control Service, uses
  TLS root and name validation and drives the real `/ws` endpoint. It checks
  missing/wrong API key, untrusted certificate, name mismatch, valid text
  and binary echoes, unavailable TLS/API key, occupied bind and unresolved
  Handler, and refuses mapped wildcard. It proves simultaneous independent
  Runtime Instances, exact Stop closing one client's transport, Archive and
  Publish while the running snapshot survives, rejected replacement,
  idempotent and conflicting keys, a stable Instance with a new Attempt,
  pinned API-key rotation, terminal replay with ownership disabled,
  and graceful shutdown with live WSS sessions.
- The same native executable fixture is killed with an active Runtime and
  restarted with a new execution generation. Re-login is required, the
  affected scope stays blocked without exposing a running version,
  and an independent Configuration starts and performs Echo.

### Slice 4 — Product integration verification

- Studio creates a Draft and edits listener, TLS and API-key references
  through existing version endpoints. Publishing remains an explicit
  authoring operation. The Dashboard exposes Published and Running
  Version, Instance and Attempt, confirmed bind/protocol, safe command
  result, and a barrier. Actions use exact scoped protected routes.
  The UI preserves pending command keys per Configuration for bounded
  observation. The runtime view shows the bind and protocol; WSS client
  naming is set by the deployment.
- Windows Chrome 158.0.8127.36, Node v26.13.1. With
  `UWP_TASK162_BROWSER` set to the Chrome executable,
  `go test -p 1 -mod=readonly -count=1 ./...` includes the browser fixture
  `cmd/control-service/testdata/runtime-browser.js`. It drove Login →
  Workspace → Configuration → Draft → Publish → Start → real external Go WSS
  text and binary Echo → Stop and checked that Stop released the socket.
- The full Node Studio/Dashboard/navigation suite passed. A Node VM probe
  executed the actual operator and Runtime dashboard scripts against
  controlled HTTP responses for four cases: lost POST response after claim
  with pending exact result, lost response after terminal result, expired
  session at observation with re-login, and a running exact Attempt with
  unknown Start result. In every case the UI read the original key, sent
  one Start, and allowed the operator's explicit exact Stop after confirmation.
  Network fault injection in that probe is simulated; the native browser,
  HTTP authorization, TCP/TLS, subprocess crash and SQLite proofs are real.

### Final Tester handoff and Scope Audit — 2026-12-12

- Anchor `codex/task-162-runtime-management` at
  `510365c03dd035d9a6136870f2b28f8722a4e5ff`. All results below refer to
  the exact projected 86-path subject.
- Windows native and Ubuntu WSL2/ext4 (uid 65534): `CGO_ENABLED=0 go build
  -mod=readonly ./...`, `go test -p 1 -mod=readonly -count=1 ./...`,
  `go vet -mod=readonly ./...`, and native `CGO_ENABLED=1 go test -p 1
  -race -mod=readonly ./...` passed. Windows race used native LLVM MinGW.
  Linux compared copied code and docs byte-for-byte before using ext4.
  The full race invocations reused Go's content-keyed results for unchanged
  inputs. Node `node --test --test-reporter=dot internal/configurationstudio/*.js`
  passed. Browser E2E ran on Windows; both native suites ran the real
  protected Control Service and external WSS network fixture.
- Slice 0 and Slice 1 retain the separately approved evidence above.
  The original migrated TASK-161 database/login and full Go/Node regressions
  cover TASK-153–161. Shared readiness/scope changes since Slice 1 were
  retested in the full matrix.
- Size Guard: cumulative 35 paths at Slice 0 and 48 at Slice 1. The final
  38 additional paths classify as 11 Managed Runtime/transport lifecycle
  paths, 11 WSS/deployment proof paths and 16 Studio, Dashboard, browser and
  publication-context documentation paths. Shared paths were reverified
  in every affected behavior. Scope Audit: 86 Required, 0 Questionable,
  0 Removable, no staged, exploratory or unowned task changes.
- PROCESS-002: task record, projected current state, EN/RU roadmap and
  DP-028, relevant ADR/ARCH/DP relationships and indexes, project context,
  task index and Unreleased changelog are synchronized. The final EN/RU
  parity check covered mirrored DP-028 sections, API and deployment
  contracts, plus relevant ADR, ARCH, DP index and roadmap entries. The original
  TASK-141 worktree remains byte-identical for all six paths listed
  in the Task Contract. The five overlapping documentation names in the
  TASK-162 candidate contain only changes made against its own baseline
  for TASK-162. A clean checkout of the exact baseline was compared using
  byte-preserving alignment of existing lines across all changed tracked
  files. Zero collateral LF/CRLF differences. `git -c core.whitespace=cr-at-eol
  diff --check` passed. No source path belongs to TASK-131 or TASK-152 Slice B.
- Supported scope is single-node, in-process Windows and Linux with the
  configured local generation authority. Runtime data uses WSS, an explicit
  interface address and X-API-Key. The deployment selects client identity
  and trust. The crash barrier preserves unresolved prior execution facts.
  Recovery, reconciliation and version replacement are outside this acceptance.

### Independent Review and Coordinator Acceptance — 2026-12-12

- Independent Reviewer: **Approved** on the exact subject. The reviewer
  recomputed 86 paths and both manifest identities below, independently
  verified the preserved TASK-141 hashes, zero collateral EOL changes,
  empty index, whitespace check and 230 Studio tests. The explicit verdict
  was returned before session interruption and has been reconciled against
  the exact on-disk subject. Findings on internal
  Owner cleanup, exact Ready Stop after a lost result, pending projection,
  rooted secret handling, protected historical reads, Dashboard and server
  drain were closed before this verdict.
- Coordinator: **Accepted**, after tester and independent reviewer evidence,
  documentation synchronization, Scope Audit and unchanged exact subject.
  Highest authorized gate reached: **Commit Gate**. Separate Owner authorization
  is required for staging, commit, push or publication.
- Baseline and anchor HEAD: `510365c03dd035d9a6136870f2b28f8722a4e5ff`.
  Git object format: SHA-1. Path order: unsigned UTF-8 bytes.
  Full observable paths use raw, no-filter Git blob OID.
  The task record uses PROCESS-001 `task-record-v1`; Status body and
  this append-only envelope do not participate in the projected manifest.
  Each full blob and the projected record and manifest OID were also
  recomputed with Git plumbing independently of the SHA-1 implementation.
  Canonical manifest is the Git blob of NUL-delimited rows in the displayed
  order. The supplemental SHA-256 concatenates each projected content's
  lowercase SHA-256, two ASCII spaces, its path and one LF.
- Accepted canonical Git manifest: `3c90664c0eb7c65c726b549e1c0f505b6f6c4775`.
- Supplemental projected SHA-256: `a6fbf2ad6c599386dfa4a7418b9c24f5443c1598becdcb02e354dbbb37b3c7eb`.

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | ab70c26a9917e3a79a49d52ab45141d36d2a12f3
CHANGELOG.md | full | present | 100644 | e2300088e3cda8d3c3695ced8da1ba6ffbdac2e4
cmd/control-service/integration_test.go | full | present | 100644 | d8e55788ba007f1b2726e4e542538ef2b18dcc3e
cmd/control-service/main.go | full | present | 100644 | b4761e03a67b740dcc9cb7a5878c4a97c43553a7
cmd/control-service/runtime_containment.go | full | present | 100644 | 961dc273b0728a9393fb512c4a078e96c4d4763d
cmd/control-service/runtime_secrets.go | full | present | 100644 | 73ba270e72de3ccec916bdc8d279174f1258866b
cmd/control-service/runtime_wss_test.go | full | present | 100644 | 8684757d4d14461b44c7c9f3b0c5a9f6505acd8e
cmd/control-service/testdata/runtime-browser.js | full | present | 100644 | ab06c9c85290bfeb46117ea31206b47ce0c8130d
docs/en/adr/0006-persistent-configuration-storage.md | full | present | 100644 | 882d450d2c3dfdc70ff7de5841d78295292e79ef
docs/en/architecture/ARCH-004-runtime-deployment-and-identity-model.md | full | present | 100644 | 47678f6ed21823397141c2b012783414ee9cab51
docs/en/design/DP-013-runtime-management-routing.md | full | present | 100644 | a9b25f6bdf863afdecf7bd96e953faf1ff200f81
docs/en/design/DP-015-runtime-management-command-idempotency.md | full | present | 100644 | a3d1756922f4b02a60b231e67e8bcdf94c7123ab
docs/en/design/DP-023-runtime-process-containment-bootstrap.md | full | present | 100644 | 25c81f3ddc0b35dd447d2ae707dae3c4c1b27b32
docs/en/design/DP-028-managed-runtime-pilot.md | full | present | 100644 | 948811df8fa37ac61d04b6e03f83a40b97516bbc
docs/en/design/README.md | full | present | 100644 | 6eef1a7d7b183f4e5ec7473652b9f12f6d73078e
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 8977ebb5f29e1f8a06de5be53ca859e7d7fb7fda
docs/ru/adr/0006-persistent-configuration-storage.md | full | present | 100644 | cbc0949032f8ef413d84d8a02269dad6dd4ae714
docs/ru/architecture/ARCH-004-runtime-deployment-and-identity-model.md | full | present | 100644 | 80db0b5a6bcfdba9ef110b0c7a32abb4f7264c17
docs/ru/design/DP-013-runtime-management-routing.md | full | present | 100644 | cc649523f60485a6a4b721892bb0af2fdf77b419
docs/ru/design/DP-015-runtime-management-command-idempotency.md | full | present | 100644 | 5f5749aa5d70e738664fbdc9cec4decaf377feee
docs/ru/design/DP-023-runtime-process-containment-bootstrap.md | full | present | 100644 | 56b21b442d5448e969260babe2f69c66e398aab5
docs/ru/design/DP-028-managed-runtime-pilot.md | full | present | 100644 | 6974e508ffb487bbf16f149562da66488b756202
docs/ru/design/README.md | full | present | 100644 | 5af4cb5cf15d3e9b036237aadd83f373bfe2f029
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 9670bf7bf76955f607f919fa075968cdb7789874
docs/tasks/README.md | full | present | 100644 | 4697998c4790110f1d17c21064469be4c6031f8d
docs/tasks/TASK-162-RUNTIME-MANAGEMENT.md | task-record-v1 | present | 100644 | 40388609390eb20c7446fda383b27bdc3ad70017
internal/configuration/handler.go | full | present | 100644 | 7d18f2b213809cc6794687659b6387f383ed4c19
internal/configuration/repository.go | full | present | 100644 | c9912e16266d437e2c955c2ccd7e93b568b4f06d
internal/configurationstore/configuration.go | full | present | 100644 | 025c21307a9635e73ad2177444df3f1c06dca174
internal/configurationstore/operator.go | full | present | 100644 | 38813010e49ec6ee29dcef330b96224250605638
internal/configurationstore/runtime_commands.go | full | present | 100644 | 724af059caba3223ef6e555e49d478efa7d7251b
internal/configurationstore/runtime_commands_test.go | full | present | 100644 | a839cbffa63d6ab2590790eb154bfd66621ea96c
internal/configurationstore/runtime_identity.go | full | present | 100644 | 18a42dc899ce766317dabdab12538f6bb92cb063
internal/configurationstore/runtime_schema.go | full | present | 100644 | 52e421c16184220a27f1c359f9d99490be7cb81b
internal/configurationstore/runtime_schema.sql | full | present | 100644 | 66eb50a055918642df3abde32ea026758acf20c2
internal/configurationstore/runtime_schema_test.go | full | present | 100644 | db956f459fa50f75ec8783cb24b3fd6248e70b7e
internal/configurationstore/schema_check.go | full | present | 100644 | e70d9be025bc4b1af4530a9044f8b22fc11039da
internal/configurationstore/store.go | full | present | 100644 | a4eb2554fb61dea55ab3dcfabb295b14bad46489
internal/configurationstudio/assets/control-language.js | full | present | 100644 | 1c3a15011d25e7be40298489a683b75958f9544b
internal/configurationstudio/assets/dashboard.html | full | present | 100644 | dcd683844912439a8765225919142a0d9ba58376
internal/configurationstudio/assets/dashboard.js | full | present | 100644 | ddcef3e8fca0beab958836d456d48b1987edbb3e
internal/configurationstudio/assets/index.html | full | present | 100644 | e5e71548299d00bc91c51a24fc482143a25c2de4
internal/configurationstudio/assets/runtime-dashboard.js | full | present | 100644 | 122922a4834b8ee642aca496b40e574e3f53b602
internal/configurationstudio/assets/studio.js | full | present | 100644 | 358b2cecccc35880fa9ab667e5897a834fd309c0
internal/configurationstudio/handler.go | full | present | 100644 | 14bfea2b615ab9d66851ca34f2fc3c8c6eb05a59
internal/configurationstudio/handler_test.go | full | present | 100644 | ce634d24a805fc25b45cb6b0871018ad43871e2f
internal/configurationstudio/studio_test.js | full | present | 100644 | 3a8128e64a5d0e7df73e364859af981142badc3c
internal/listener/listener.go | full | present | 100644 | 3f5683cbf59aac7bc259df55d1949de60ba26131
internal/listener/tls.go | full | present | 100644 | 13a655d23f76097503e7abf963cabaa3526e3c44
internal/runtime/bootstrap.go | full | present | 100644 | b6fdc6deb3b2c9bafbdd56a5561cb2384575fb8e
internal/runtime/host.go | full | present | 100644 | 91b775e65edf0c199aa97341f254c572fa8c26a3
internal/runtime/router_integration_test.go | full | present | 100644 | 71e249056cb2a501a00fa81509de123ea38063a5
internal/runtimecontainment/anchor.go | full | present | 100644 | 5c83744ef1a09643b77256f8184ca567e636b782
internal/runtimecontainment/capability_linux.go | full | present | 100644 | 7804c4ad94f0e140ae0ac9c397eb3a54037a3087
internal/runtimecontainment/capability_linux_test.go | full | present | 100644 | 0539d12c329245b338153a39667dee625a42ba09
internal/runtimecontainment/capability_unsupported.go | full | present | 100644 | 5c001d71ee1f325e1367d41451cdadc191138ef8
internal/runtimecontainment/capability_windows.go | full | present | 100644 | 6766208acdfab8824322a53d999c7681e9bfe518
internal/runtimecontainment/containment.go | full | present | 100644 | 09234b504189579fabf7935354810405d96578fd
internal/runtimecontainment/containment_test.go | full | present | 100644 | fa5f89ed5dd832b536254c2dea40bf3d5e0be4ac
internal/runtimecontainment/evidence.go | full | present | 100644 | 3ff67afaa3e29bbb42af5b0bf74919f74927d5aa
internal/runtimecontainment/evidence_test.go | full | present | 100644 | 3adfe9e188d19c1b38191b26d86172d95aa35585
internal/runtimecontainment/ledger_bbolt.go | full | present | 100644 | 7698585f7a987d167440b293eb6d6e4c703a24be
internal/runtimecontainment/provision.go | full | present | 100644 | c02dcbe7d4977303bba2de5398a7b06cf0617020
internal/runtimecontainment/subprocess_test.go | full | present | 100644 | 486b885e3a7bf3eac7c44ad5d1a3320936a85e45
internal/runtimecontainmentcomposition/generation_gate.go | full | present | 100644 | aa3007cf00acec948d99e92865a4a0c0750962b2
internal/runtimecontainmentcomposition/generation_gate_test.go | full | present | 100644 | 482532ccd1eba00909289c168f993eca432bb2eb
internal/runtimeexecutionevidence/evidence_test.go | full | present | 100644 | c76597482c74f1d0f3dc350117facfb95575dfee
internal/runtimeidentity/durable.go | full | present | 100644 | 0ca82d683da1f8fbbeb0f026806ac689e1b0c559
internal/runtimelaunchflow/flow.go | full | present | 100644 | 627f1fe83870c4221b3a2380d4d4695b4bdd2b6d
internal/runtimelaunchflow/managed_flow.go | full | present | 100644 | 09fe51b3cf07ec8193cbeb45b94ce7033d295554
internal/runtimelaunchflow/managed_flow_test.go | full | present | 100644 | 3bbaa56e0f37f7bacaeb60661c67d0fa7a4f201c
internal/runtimelifecycle/owner.go | full | present | 100644 | 787c79d09176c1f7ff8ae89625a7345f1b590979
internal/runtimepilot/controller.go | full | present | 100644 | 877d3647e71c35362cc25f65dbac31dd093f1555
internal/runtimepilot/http.go | full | present | 100644 | e83413ba0c5089f1ed84cb1b480c3a16a2ea7928
internal/runtimepilot/lifecycle.go | full | present | 100644 | 93b80066768293dd0f4b3b4a9eec295c5baf1437
internal/runtimepilot/lifecycle_test.go | full | present | 100644 | 3f927efc73e3cacb73d6648b9490d1399c1c8e33
internal/runtimepilot/profile.go | full | present | 100644 | df2095db2b0aa98f728ad2a9aa8c48fecdbe31a0
internal/runtimepilot/secrets.go | full | present | 100644 | dd5fc1a54fb4367dc1cfccd79081a03456a904bc
internal/secretresolver/deployment.go | full | present | 100644 | 751ee97386c86746c8fbcf402aebdfe176477a24
internal/secretresolver/deployment_linux.go | full | present | 100644 | b609c78b1b62fc4c23f8b7559028b1f894ff57a2
internal/secretresolver/deployment_linux_test.go | full | present | 100644 | 214c28db8ef14c207d27c3aa3c925f5b2ca5dd74
internal/secretresolver/deployment_test.go | full | present | 100644 | 35d8326ea4eeefdb133d993a374209deb340b39b
internal/secretresolver/deployment_unsupported.go | full | present | 100644 | ed549a57e919e9ebcb75a61b1b1b76527e6d174f
internal/secretresolver/deployment_windows.go | full | present | 100644 | 9c51b94678f09a0c1f0f7def14c8f66cd72a1199
internal/secretresolver/deployment_windows_test.go | full | present | 100644 | 049da0bd6eee83b35574ed04aca2f2b5c59d5fa1
spec/current-state.md | full | present | 100644 | d78d106f39864d7facbf066164088ba8562a8d27
```


### Owner-authorized EOL correction and prospective Git tree check

- Target: TASK-162, `codex/task-162-runtime-management`, baseline
  `510365c03dd035d9a6136870f2b28f8722a4e5ff`.
  Prior accepted manifest `3c90664c0eb7c65c726b549e1c0f505b6f6c4775`,
  projected SHA-256 `a6fbf2ad6c599386dfa4a7418b9c24f5443c1598becdcb02e354dbbb37b3c7eb`.
  The prior Commit Gate attempt restored its own staging. HEAD and the real
  index remained unchanged, and the previous permission does not apply here.
- The previous audit used a clean Windows checkout as its comparison source.
  System Git has `core.autocrlf=true`. The checkout presented converted CRLF
  where the baseline stored LF. Comparing two worktrees missed the difference.
  The accepted manifest hashed unfiltered raw candidate bytes, so it faithfully
  identified the reviewed bytes but did not prove their comparison to the
  actual baseline Git blobs. TASK-157 recorded the same category of correction.
- The correction takes baseline bytes from `git cat-file blob BASE:path`.
  Split into LF- or CRLF-terminated logical lines without decoding their bytes.
  Align lines by their byte content with a deterministic sequence matcher,
  with autojunk disabled. Restore the exact baseline bytes for matching lines
  only. Compare the previous and corrected line-content arrays and BOM,
  and compare the corrected matching lines to raw baseline again. This
  restores CRLF to LF for 11,561 matched lines in 38 approved paths. Authored
  lines, added files and the functional and normative content are preserved.
- Before Coordinator Acceptance, build a prospective tree in a temporary
  `GIT_INDEX_FILE` and temporary `GIT_OBJECT_DIRECTORY`, using the actual
  repository object directory read-only as an alternate. Load the exact
  baseline with `git read-tree`. Stage only the exact manifest paths in that
  isolated index with command-local `core.autocrlf=false`, then use
  `git write-tree`, `git ls-tree` and `git cat-file` to verify its actual
  bytes and modes. Compare matched unchanged lines directly to baseline
  blobs. Verify the fresh prospective tree again at any separately authorized
  Commit Gate. The real index, repository object store and Git
  configuration are not used to write the prospective tree.

### EOL correction verification and renewed Coordinator Acceptance — 2026-12-12

- Scope Audit: approved 86 paths, 38 corrected source paths, 11,561 CRLF to
  LF restorations on unchanged lines. Exact baseline source is the Git
  blob at `510365c03dd035d9a6136870f2b28f8722a4e5ff` for each tracked
  path. An archived copy of the previous accepted candidate reproduced
  both old digests. Byte comparison of EOL-free line arrays preserved all
  accepted functionality, tests, Reviewer fixes and normative content.
  No BOM or encoding changes. The other paths were byte-identical apart
  from append-only evidence in the projected task record. Original
  TASK-141 worktree SHA-256 verified for all six paths.
- Filter experiment: system Git `core.autocrlf=true`; no explicit
  `core.eol` or `core.attributesFile`. No applicable attributes assigned
  `text`, `eol`, `filter` or `working-tree-encoding` to any of the 86 paths.
  LFS filters are configured at system level and were inactive for this
  subject. Git's Windows checkout conversion was reproduced with
  `git cat-file --filters` against a baseline blob. Default staging in an
  isolated index and object directory gave 38 OID mismatches against the
  corrected raw candidate. Command-local `core.autocrlf=false` gave zero.
- Actual prospective Git tree before this verdict was appended:
  `7438c6d832a0e1cf2edcad4504e259b0cd8fe3b4`. Its complete diff contains
  only the 86 approved paths. For each prospective file, `git cat-file`
  confirmed exact raw bytes and `git ls-tree` confirmed mode and blob OID.
  Comparing the actual prospective blobs to Git baseline yielded zero
  collateral line endings. Staged whitespace check passed within the
  isolated index. Later append-only evidence changes the full task-record
  blob and the prospective tree OID while leaving the projected manifest
  unchanged. The real index remains empty. No Git configuration was
  changed. The accepted-scope check now includes the prospective Git tree
  before acceptance, and the same check applies again at Commit Gate.
  For a repository-wide rule, propose this pre-acceptance tree comparison
  as a separate PROCESS-001 change.
- Tester: Windows native and Ubuntu WSL2/ext4 (uid 65534) passed
  `CGO_ENABLED=0 go build -mod=readonly ./...`,
  `go test -p 1 -mod=readonly -count=1 ./...`,
  `go vet -mod=readonly ./...`, and native
  `CGO_ENABLED=1 go test -p 1 -race -mod=readonly ./...`.
  Native WSS tests executed on both platforms. Windows also passed the
  full Node suite and the Chrome flow with external WSS text and binary
  Echo followed by exact Stop. Unchanged Go inputs can reuse results
  through Go's content-keyed cache.
- Independent Reviewer: **Approved**, on the prior and corrected exact
  projected identities. Independently reconstructed both manifests,
  confirmed the binary EOL-only change, six TASK-141 hashes, default and
  exact prospective trees, all 86 blob OIDs and modes and the empty real
  index. Independent Node suite also passed. No blocking findings.
- Coordinator: **Accepted** on the corrected 86-path subject after the
  full Tester matrix, independent review, before-acceptance prospective
  tree proof, and PROCESS-002 scope reconciliation. No semantic change
  in EN/RU normative material. The previous commit permission does not
  apply to this subject. **STOP at Commit Gate**.
- Corrected accepted Git SHA-1 manifest
  `5ea5b8a310f476bd27c00cee3accfcf2aafb8f19`.
- Corrected projected SHA-256
  `5c8fc13c1a825ac285d771f1f46e21d5e1293488d1e80ff97e0ab9e6ecff1eef`.

Restored lines per path against raw baseline:

```text
cmd/control-service/integration_test.go | 259
cmd/control-service/main.go | 135
docs/en/adr/0006-persistent-configuration-storage.md | 64
docs/en/architecture/ARCH-004-runtime-deployment-and-identity-model.md | 387
docs/en/design/DP-013-runtime-management-routing.md | 1017
docs/ru/adr/0006-persistent-configuration-storage.md | 66
docs/ru/architecture/ARCH-004-runtime-deployment-and-identity-model.md | 387
docs/ru/design/DP-013-runtime-management-routing.md | 1016
internal/configuration/handler.go | 234
internal/configuration/repository.go | 31
internal/configurationstore/configuration.go | 139
internal/configurationstore/operator.go | 69
internal/configurationstore/schema_check.go | 72
internal/configurationstore/store.go | 256
internal/configurationstudio/assets/control-language.js | 384
internal/configurationstudio/assets/dashboard.html | 154
internal/configurationstudio/assets/dashboard.js | 541
internal/configurationstudio/handler.go | 94
internal/configurationstudio/handler_test.go | 460
internal/listener/listener.go | 250
internal/listener/tls.go | 127
internal/runtime/bootstrap.go | 287
internal/runtime/host.go | 414
internal/runtime/router_integration_test.go | 470
internal/runtimecontainment/anchor.go | 40
internal/runtimecontainment/capability_unsupported.go | 13
internal/runtimecontainment/capability_windows.go | 110
internal/runtimecontainment/containment.go | 203
internal/runtimecontainment/containment_test.go | 242
internal/runtimecontainment/evidence.go | 157
internal/runtimecontainment/evidence_test.go | 183
internal/runtimecontainment/ledger_bbolt.go | 333
internal/runtimecontainment/subprocess_test.go | 469
internal/runtimeexecutionevidence/evidence_test.go | 515
internal/runtimelaunchflow/flow.go | 166
internal/runtimelaunchflow/managed_flow.go | 325
internal/runtimelaunchflow/managed_flow_test.go | 793
internal/runtimelifecycle/owner.go | 699
```

Canonical 86-path accepted manifest rows, in unsigned UTF-8 byte order:

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | ab70c26a9917e3a79a49d52ab45141d36d2a12f3
CHANGELOG.md | full | present | 100644 | e2300088e3cda8d3c3695ced8da1ba6ffbdac2e4
cmd/control-service/integration_test.go | full | present | 100644 | ec157b4b789beca98b830c2ec5944089d62fa9e0
cmd/control-service/main.go | full | present | 100644 | 46891730a88f018b975b6a998fbc2d38ec455593
cmd/control-service/runtime_containment.go | full | present | 100644 | 961dc273b0728a9393fb512c4a078e96c4d4763d
cmd/control-service/runtime_secrets.go | full | present | 100644 | 73ba270e72de3ccec916bdc8d279174f1258866b
cmd/control-service/runtime_wss_test.go | full | present | 100644 | 8684757d4d14461b44c7c9f3b0c5a9f6505acd8e
cmd/control-service/testdata/runtime-browser.js | full | present | 100644 | ab06c9c85290bfeb46117ea31206b47ce0c8130d
docs/en/adr/0006-persistent-configuration-storage.md | full | present | 100644 | 8d2923eebefa5ddc892fa8ac242810c333977697
docs/en/architecture/ARCH-004-runtime-deployment-and-identity-model.md | full | present | 100644 | 16b497c230c22b080dd3766bf9cbe15703761b7f
docs/en/design/DP-013-runtime-management-routing.md | full | present | 100644 | a8fe1c6eb1374132e20fcd97ce6615106861f6b3
docs/en/design/DP-015-runtime-management-command-idempotency.md | full | present | 100644 | a3d1756922f4b02a60b231e67e8bcdf94c7123ab
docs/en/design/DP-023-runtime-process-containment-bootstrap.md | full | present | 100644 | 25c81f3ddc0b35dd447d2ae707dae3c4c1b27b32
docs/en/design/DP-028-managed-runtime-pilot.md | full | present | 100644 | 948811df8fa37ac61d04b6e03f83a40b97516bbc
docs/en/design/README.md | full | present | 100644 | 6eef1a7d7b183f4e5ec7473652b9f12f6d73078e
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 8977ebb5f29e1f8a06de5be53ca859e7d7fb7fda
docs/ru/adr/0006-persistent-configuration-storage.md | full | present | 100644 | e847baf2c7b38c59e0254ebd57d725c0afa2f0bd
docs/ru/architecture/ARCH-004-runtime-deployment-and-identity-model.md | full | present | 100644 | 72927ebc27ea22af01dfc344b21d7950a581d9fa
docs/ru/design/DP-013-runtime-management-routing.md | full | present | 100644 | 4ff1661859bd34a813dcee273ce6707960d9834f
docs/ru/design/DP-015-runtime-management-command-idempotency.md | full | present | 100644 | 5f5749aa5d70e738664fbdc9cec4decaf377feee
docs/ru/design/DP-023-runtime-process-containment-bootstrap.md | full | present | 100644 | 56b21b442d5448e969260babe2f69c66e398aab5
docs/ru/design/DP-028-managed-runtime-pilot.md | full | present | 100644 | 6974e508ffb487bbf16f149562da66488b756202
docs/ru/design/README.md | full | present | 100644 | 5af4cb5cf15d3e9b036237aadd83f373bfe2f029
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 9670bf7bf76955f607f919fa075968cdb7789874
docs/tasks/README.md | full | present | 100644 | 4697998c4790110f1d17c21064469be4c6031f8d
docs/tasks/TASK-162-RUNTIME-MANAGEMENT.md | task-record-v1 | present | 100644 | 40388609390eb20c7446fda383b27bdc3ad70017
internal/configuration/handler.go | full | present | 100644 | ee9cd003ef1f14b1f8ea887e222e80f3bc1e1cb3
internal/configuration/repository.go | full | present | 100644 | 382bc73babfe6d7c673d6cd55f4e1da52d1b2cc1
internal/configurationstore/configuration.go | full | present | 100644 | 0cf972b42ade352d8a4d076febdd4313763ce70b
internal/configurationstore/operator.go | full | present | 100644 | e0b711e730d7b7ccccfc9244c1e0bca5fb323637
internal/configurationstore/runtime_commands.go | full | present | 100644 | 724af059caba3223ef6e555e49d478efa7d7251b
internal/configurationstore/runtime_commands_test.go | full | present | 100644 | a839cbffa63d6ab2590790eb154bfd66621ea96c
internal/configurationstore/runtime_identity.go | full | present | 100644 | 18a42dc899ce766317dabdab12538f6bb92cb063
internal/configurationstore/runtime_schema.go | full | present | 100644 | 52e421c16184220a27f1c359f9d99490be7cb81b
internal/configurationstore/runtime_schema.sql | full | present | 100644 | 66eb50a055918642df3abde32ea026758acf20c2
internal/configurationstore/runtime_schema_test.go | full | present | 100644 | db956f459fa50f75ec8783cb24b3fd6248e70b7e
internal/configurationstore/schema_check.go | full | present | 100644 | 05552f626ba2871b0cffc89959956fbb860bbd40
internal/configurationstore/store.go | full | present | 100644 | e3bda0df55461f2954fb3e0c9eede2fd4055a1ff
internal/configurationstudio/assets/control-language.js | full | present | 100644 | 01e1f2cc5e19f2822cc69996395e2821a75b2ce1
internal/configurationstudio/assets/dashboard.html | full | present | 100644 | 35b671d87ecef47ef5c2a3f0dc9cbe3527ccf45c
internal/configurationstudio/assets/dashboard.js | full | present | 100644 | 3dfab1df31be7198c827caaf0b23d5da92507f72
internal/configurationstudio/assets/index.html | full | present | 100644 | e5e71548299d00bc91c51a24fc482143a25c2de4
internal/configurationstudio/assets/runtime-dashboard.js | full | present | 100644 | 122922a4834b8ee642aca496b40e574e3f53b602
internal/configurationstudio/assets/studio.js | full | present | 100644 | 358b2cecccc35880fa9ab667e5897a834fd309c0
internal/configurationstudio/handler.go | full | present | 100644 | e00e1353f6d709ac65ce1de5fcb803244c98b5d9
internal/configurationstudio/handler_test.go | full | present | 100644 | b2d17511971bd530fb41b9d3f76a7dfbc00aa77e
internal/configurationstudio/studio_test.js | full | present | 100644 | 3a8128e64a5d0e7df73e364859af981142badc3c
internal/listener/listener.go | full | present | 100644 | f6fbe127550e397bb21bae230e6beb85d3e33e7a
internal/listener/tls.go | full | present | 100644 | 6592e03efeae1fe6f694e6e9c52391173f30d6c6
internal/runtime/bootstrap.go | full | present | 100644 | c023958f466e1214f87cfdc513f8089cbcee54ff
internal/runtime/host.go | full | present | 100644 | 0b6702aa98aaf40927a142e45c922a0964eb0d11
internal/runtime/router_integration_test.go | full | present | 100644 | f9ce2799954b2595fe5a0fc892c4abfcd60ca259
internal/runtimecontainment/anchor.go | full | present | 100644 | 967f18eb0ee03b0ded90feed68096e5961172eb5
internal/runtimecontainment/capability_linux.go | full | present | 100644 | 7804c4ad94f0e140ae0ac9c397eb3a54037a3087
internal/runtimecontainment/capability_linux_test.go | full | present | 100644 | 0539d12c329245b338153a39667dee625a42ba09
internal/runtimecontainment/capability_unsupported.go | full | present | 100644 | 39e954b4084b43ba260ad86d395b5aad595f70fa
internal/runtimecontainment/capability_windows.go | full | present | 100644 | 9cd863494038c8ceaa4981b6be934b11f80500c1
internal/runtimecontainment/containment.go | full | present | 100644 | 4852ef4c68e61f3ebad221c35401671d96f4d5ac
internal/runtimecontainment/containment_test.go | full | present | 100644 | 8291759c9b34764d5de656a46699faaa57a5e9f6
internal/runtimecontainment/evidence.go | full | present | 100644 | 6fc111bde2ebb3b26c05c6debf74e0836babf6c4
internal/runtimecontainment/evidence_test.go | full | present | 100644 | 2ebcc72a49798d20c2799972b8fe3746472a5420
internal/runtimecontainment/ledger_bbolt.go | full | present | 100644 | ec17c7dfce5d3fd81a379cb13ce943b3abb3e31e
internal/runtimecontainment/provision.go | full | present | 100644 | c02dcbe7d4977303bba2de5398a7b06cf0617020
internal/runtimecontainment/subprocess_test.go | full | present | 100644 | 147706f8c9099456d2717a1c38a2e5488ade5a0a
internal/runtimecontainmentcomposition/generation_gate.go | full | present | 100644 | aa3007cf00acec948d99e92865a4a0c0750962b2
internal/runtimecontainmentcomposition/generation_gate_test.go | full | present | 100644 | 482532ccd1eba00909289c168f993eca432bb2eb
internal/runtimeexecutionevidence/evidence_test.go | full | present | 100644 | e71d7a635d98e124d57f9584bf6ffa9550f20c39
internal/runtimeidentity/durable.go | full | present | 100644 | 0ca82d683da1f8fbbeb0f026806ac689e1b0c559
internal/runtimelaunchflow/flow.go | full | present | 100644 | 1d8bb27debead86e1596313867c890f1c3956c49
internal/runtimelaunchflow/managed_flow.go | full | present | 100644 | a304491e69e788d38cb4c0e69662abf62031cc2b
internal/runtimelaunchflow/managed_flow_test.go | full | present | 100644 | 53ed5cdaf7a7aa39c5c71a40fd7ef8e378522a4f
internal/runtimelifecycle/owner.go | full | present | 100644 | f763ae6da04fcb4596b00c8006c1abf5d696addc
internal/runtimepilot/controller.go | full | present | 100644 | 877d3647e71c35362cc25f65dbac31dd093f1555
internal/runtimepilot/http.go | full | present | 100644 | e83413ba0c5089f1ed84cb1b480c3a16a2ea7928
internal/runtimepilot/lifecycle.go | full | present | 100644 | 93b80066768293dd0f4b3b4a9eec295c5baf1437
internal/runtimepilot/lifecycle_test.go | full | present | 100644 | 3f927efc73e3cacb73d6648b9490d1399c1c8e33
internal/runtimepilot/profile.go | full | present | 100644 | df2095db2b0aa98f728ad2a9aa8c48fecdbe31a0
internal/runtimepilot/secrets.go | full | present | 100644 | dd5fc1a54fb4367dc1cfccd79081a03456a904bc
internal/secretresolver/deployment.go | full | present | 100644 | 751ee97386c86746c8fbcf402aebdfe176477a24
internal/secretresolver/deployment_linux.go | full | present | 100644 | b609c78b1b62fc4c23f8b7559028b1f894ff57a2
internal/secretresolver/deployment_linux_test.go | full | present | 100644 | 214c28db8ef14c207d27c3aa3c925f5b2ca5dd74
internal/secretresolver/deployment_test.go | full | present | 100644 | 35d8326ea4eeefdb133d993a374209deb340b39b
internal/secretresolver/deployment_unsupported.go | full | present | 100644 | ed549a57e919e9ebcb75a61b1b1b76527e6d174f
internal/secretresolver/deployment_windows.go | full | present | 100644 | 9c51b94678f09a0c1f0f7def14c8f66cd72a1199
internal/secretresolver/deployment_windows_test.go | full | present | 100644 | 049da0bd6eee83b35574ed04aca2f2b5c59d5fa1
spec/current-state.md | full | present | 100644 | d78d106f39864d7facbf066164088ba8562a8d27
```

### Owner-authorized Go formatting correction for PR #175

Owner authorized a bounded correction after required GitHub check go-ci failed
on Check tracked Go formatting for published commit
`3493cde6ece220c873cf045406cc892dd11c68e4` (parent
`510365c03dd035d9a6136870f2b28f8722a4e5ff`).
The previous EOL gate proved unchanged baseline lines. It retained CRLF on
496 authored lines in 29 Go files and omitted the actual CI tracked-file
gofmt check. Build, test, vet and race had succeeded independently.

Only those 496 CRLF were changed to LF. For each of the 29 paths the exact
published Git blob passed the bytewise equality check
`gofmt(blob) == blob.replace(CRLF, LF)`. Every other source and documentation
blob is unchanged, with only append-only evidence added here. The original
TASK-141 worktree and Git configuration remain outside the correction.

Before Coordinator Acceptance apply two independent controls. First verify
actual prospective Git blobs against baseline, the published parent and the
candidate manifest in an isolated index and object directory. Then run all
locally reproducible required workflow commands on that exact Git tree in a
clean checkout without EOL conversion. Verify both controls again for any
changed projected subject. A repository-wide workflow policy can be proposed
separately. No changes were made to CI or repository process files for TASK-162.

### Go formatting correction verification and renewed Coordinator Acceptance — 2026-12-12

- Scope Audit. The published PR #175 head remains
  `3493cde6ece220c873cf045406cc892dd11c68e4`. Its Git tree is the source
  of the previous accepted candidate. The original implementation baseline
  remains `510365c03dd035d9a6136870f2b28f8722a4e5ff`.
  Exactly 29 Go blobs differ from the published product tree. Every changed
  blob is byte-for-byte its published predecessor with CRLF replaced by LF
  and byte-for-byte the output of Go 1.26.5 gofmt. There are exactly 496
  substitutions, unchanged BOM and encodings, and zero collateral EOL
  differences on aligned unchanged lines against the raw Git baseline.
  All other blobs are retained, apart from this append-only task evidence.
  All six SHA-256 values for the original TASK-141 worktree matched.
- Prospective Git tree before this verdict was appended
  `ec3cb2e65681c0889c16bd527157646d7d2a4f2a`.
  Actual `git cat-file` bytes and `git ls-tree` OIDs and modes matched
  all 86 candidate rows. The isolated index diff contained 30 paths
  against the published parent and 86 against the original baseline.
  `git diff --cached --check` passed using the isolated index.
  The real index remains empty. No Git configuration was changed.
- CI inventory. `.github/workflows/go-ci.yml` is the only workflow and
  `go-ci` is the required check for PRs to main. It uses pinned
  `actions/checkout` and `actions/setup-go`. The external actions expose
  bundled Node entry points and no repository script is called by the
  workflow. All seven inline run steps were extracted from the workflow
  and executed verbatim with the declared `GOTOOLCHAIN=local`, Bash and
  the race step's `CGO_ENABLED=1`. The fixture imported the actual packed
  Git objects onto ext4 and checked every checkout file against its blob.
  This covered 686 files and all 345 tracked Go files. The fixture used
  the existing published commit as HEAD bookkeeping. It did not create
  a commit. Its worktree and index represented the prospective tree exactly.
- Local CI results on Ubuntu WSL2/ext4, uid 65534, Go 1.26.5.

  | Workflow step | Local result |
  | --- | --- |
  | Check out source | Equivalent checkout of the exact prospective Git tree with no EOL conversion. Verified every blob. |
  | Set up Go | Existing native Go 1.26.5 verified. |
  | Check tracked Go formatting | PASS. Exact loop uses git ls-files and gofmt -l for all 345 tracked Go files. |
  | Build | PASS. `go build -mod=readonly ./...` |
  | Test | PASS. `go test -mod=readonly -count=1 ./...` |
  | Vet | PASS. `go vet -mod=readonly ./...` |
  | Race test | PASS. `CGO_ENABLED=1 go test -mod=readonly -race -count=1 ./...` |
  | Check module tidiness | PASS. `go mod tidy -diff` |
  | Check unchanged module files | PASS. `git diff --exit-code -- go.mod go.sum` |

- Hosted differences. GitHub's ubuntu-24.04 image, hosted action wrappers,
  credentials, synthetic PR-merge checkout, runner timing and GitHub's
  reported protected check result require the hosted run. The available
  local WSL Ubuntu is 26.04.1 LTS. The pinned checkout and setup inputs
  and the seven shell commands were verified, with local equivalents
  only for the two hosted setup actions. Hosted image or PR context
  differences can still surface on the required remote check.
- Additional acceptance passed. Ubuntu WSL2/ext4 ran the CGO-disabled
  build. Windows native passed CGO-disabled build, full Go suite, vet,
  CGO-enabled race, Node suites and the Chrome flow with external WSS
  text and binary Echo and exact Stop. Native WSS tests ran on both
  platforms. Published code did not change outside the Go EOL correction.
- Independent Reviewer **Approved** on both corrected manifests, no
  blocking findings. Independently verified previous accepted raw identity,
  29/496 CRLF-only equivalence, all 345 Go blobs formatted, all 86 actual
  Git blobs and modes, empty real index, and six TASK-141 SHA-256 values.
- Coordinator **Accepted** after both prospective-blob and full local CI
  controls, native acceptance, independent review and PROCESS-002
  reconciliation. No architecture decision, existing acceptance slice,
  CI definition or general process document was reopened. Future policy
  proposal is to require prospective Git-blob proof and all locally
  reproducible required CI steps before Coordinator Acceptance.
- PR #175 remains open with the existing published head. Proposed next
  update after separate Commit and Publication Gates is one corrective
  child commit and a fast-forward push to the same branch. The new
  ordered publication target would contain both commits. Preserve the PR
  and require its GitHub go-ci on the new exact head.
  **STOP at Commit Gate.** No new commit, push or merge was performed.
- Cumulative accepted Git SHA-1 manifest
  `310292dfe40376ef85135c441e5a43c4cc968969`, projected SHA-256
  `e5b03b8e5ec3d7223dd48023fbf8e2dfc0c32b468a3b023f42e17bb803e10df8`.
- Correction Git SHA-1 manifest
  `a41dac159ae546400274c04e2fa6f4c76b3f51f9`, projected SHA-256
  `6f5eff6fb115c01f95d3ad9eaf87fceb7ebab741b4cd2d08727a64c3d7d3024b`.
  Both use PROCESS-001 full raw or task-record-v1 projections. Verdict
  evidence affects only the task record's excluded envelope.

CRLF-to-LF restorations by path

```text
cmd/control-service/integration_test.go | 93
cmd/control-service/main.go | 53
internal/configuration/handler.go | 2
internal/configuration/repository.go | 3
internal/configurationstore/configuration.go | 3
internal/configurationstore/operator.go | 2
internal/configurationstore/schema_check.go | 2
internal/configurationstore/store.go | 9
internal/configurationstudio/handler.go | 4
internal/configurationstudio/handler_test.go | 6
internal/listener/listener.go | 13
internal/listener/tls.go | 6
internal/runtime/bootstrap.go | 10
internal/runtime/host.go | 7
internal/runtime/router_integration_test.go | 7
internal/runtimecontainment/anchor.go | 19
internal/runtimecontainment/capability_unsupported.go | 4
internal/runtimecontainment/capability_windows.go | 12
internal/runtimecontainment/containment.go | 27
internal/runtimecontainment/containment_test.go | 14
internal/runtimecontainment/evidence.go | 2
internal/runtimecontainment/evidence_test.go | 2
internal/runtimecontainment/ledger_bbolt.go | 5
internal/runtimecontainment/subprocess_test.go | 14
internal/runtimeexecutionevidence/evidence_test.go | 1
internal/runtimelaunchflow/flow.go | 6
internal/runtimelaunchflow/managed_flow.go | 42
internal/runtimelaunchflow/managed_flow_test.go | 38
internal/runtimelifecycle/owner.go | 90
```

Cumulative manifest rows

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | ab70c26a9917e3a79a49d52ab45141d36d2a12f3
CHANGELOG.md | full | present | 100644 | e2300088e3cda8d3c3695ced8da1ba6ffbdac2e4
cmd/control-service/integration_test.go | full | present | 100644 | 31d84301adb9a71ae7555634ae0d82291f935c1e
cmd/control-service/main.go | full | present | 100644 | ee6e8661ef3e3f743f768c2c25b1d8f9bcefb4c0
cmd/control-service/runtime_containment.go | full | present | 100644 | 961dc273b0728a9393fb512c4a078e96c4d4763d
cmd/control-service/runtime_secrets.go | full | present | 100644 | 73ba270e72de3ccec916bdc8d279174f1258866b
cmd/control-service/runtime_wss_test.go | full | present | 100644 | 8684757d4d14461b44c7c9f3b0c5a9f6505acd8e
cmd/control-service/testdata/runtime-browser.js | full | present | 100644 | ab06c9c85290bfeb46117ea31206b47ce0c8130d
docs/en/adr/0006-persistent-configuration-storage.md | full | present | 100644 | 8d2923eebefa5ddc892fa8ac242810c333977697
docs/en/architecture/ARCH-004-runtime-deployment-and-identity-model.md | full | present | 100644 | 16b497c230c22b080dd3766bf9cbe15703761b7f
docs/en/design/DP-013-runtime-management-routing.md | full | present | 100644 | a8fe1c6eb1374132e20fcd97ce6615106861f6b3
docs/en/design/DP-015-runtime-management-command-idempotency.md | full | present | 100644 | a3d1756922f4b02a60b231e67e8bcdf94c7123ab
docs/en/design/DP-023-runtime-process-containment-bootstrap.md | full | present | 100644 | 25c81f3ddc0b35dd447d2ae707dae3c4c1b27b32
docs/en/design/DP-028-managed-runtime-pilot.md | full | present | 100644 | 948811df8fa37ac61d04b6e03f83a40b97516bbc
docs/en/design/README.md | full | present | 100644 | 6eef1a7d7b183f4e5ec7473652b9f12f6d73078e
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 8977ebb5f29e1f8a06de5be53ca859e7d7fb7fda
docs/ru/adr/0006-persistent-configuration-storage.md | full | present | 100644 | e847baf2c7b38c59e0254ebd57d725c0afa2f0bd
docs/ru/architecture/ARCH-004-runtime-deployment-and-identity-model.md | full | present | 100644 | 72927ebc27ea22af01dfc344b21d7950a581d9fa
docs/ru/design/DP-013-runtime-management-routing.md | full | present | 100644 | 4ff1661859bd34a813dcee273ce6707960d9834f
docs/ru/design/DP-015-runtime-management-command-idempotency.md | full | present | 100644 | 5f5749aa5d70e738664fbdc9cec4decaf377feee
docs/ru/design/DP-023-runtime-process-containment-bootstrap.md | full | present | 100644 | 56b21b442d5448e969260babe2f69c66e398aab5
docs/ru/design/DP-028-managed-runtime-pilot.md | full | present | 100644 | 6974e508ffb487bbf16f149562da66488b756202
docs/ru/design/README.md | full | present | 100644 | 5af4cb5cf15d3e9b036237aadd83f373bfe2f029
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 9670bf7bf76955f607f919fa075968cdb7789874
docs/tasks/README.md | full | present | 100644 | 4697998c4790110f1d17c21064469be4c6031f8d
docs/tasks/TASK-162-RUNTIME-MANAGEMENT.md | task-record-v1 | present | 100644 | 40388609390eb20c7446fda383b27bdc3ad70017
internal/configuration/handler.go | full | present | 100644 | dd8f1748e5c6abddac68294e8e30408982c1c77b
internal/configuration/repository.go | full | present | 100644 | 7de699604c7eec85c3c54efcd0850543a5d45bc1
internal/configurationstore/configuration.go | full | present | 100644 | 6a20892a139846cd31eceb2c127d4ea59b845012
internal/configurationstore/operator.go | full | present | 100644 | 0d4c7aa87571646ef16ab509f4a5613dd344805b
internal/configurationstore/runtime_commands.go | full | present | 100644 | 724af059caba3223ef6e555e49d478efa7d7251b
internal/configurationstore/runtime_commands_test.go | full | present | 100644 | a839cbffa63d6ab2590790eb154bfd66621ea96c
internal/configurationstore/runtime_identity.go | full | present | 100644 | 18a42dc899ce766317dabdab12538f6bb92cb063
internal/configurationstore/runtime_schema.go | full | present | 100644 | 52e421c16184220a27f1c359f9d99490be7cb81b
internal/configurationstore/runtime_schema.sql | full | present | 100644 | 66eb50a055918642df3abde32ea026758acf20c2
internal/configurationstore/runtime_schema_test.go | full | present | 100644 | db956f459fa50f75ec8783cb24b3fd6248e70b7e
internal/configurationstore/schema_check.go | full | present | 100644 | 8d4b74af6dd1b96ab1df285b2549fc65a00a478f
internal/configurationstore/store.go | full | present | 100644 | 3a6ae29d8fc45d74a600d9a929eceebafdc4b9cd
internal/configurationstudio/assets/control-language.js | full | present | 100644 | 01e1f2cc5e19f2822cc69996395e2821a75b2ce1
internal/configurationstudio/assets/dashboard.html | full | present | 100644 | 35b671d87ecef47ef5c2a3f0dc9cbe3527ccf45c
internal/configurationstudio/assets/dashboard.js | full | present | 100644 | 3dfab1df31be7198c827caaf0b23d5da92507f72
internal/configurationstudio/assets/index.html | full | present | 100644 | e5e71548299d00bc91c51a24fc482143a25c2de4
internal/configurationstudio/assets/runtime-dashboard.js | full | present | 100644 | 122922a4834b8ee642aca496b40e574e3f53b602
internal/configurationstudio/assets/studio.js | full | present | 100644 | 358b2cecccc35880fa9ab667e5897a834fd309c0
internal/configurationstudio/handler.go | full | present | 100644 | 6f8a06fb0e9ef9a342e7a09c06eb5a206f8be2f5
internal/configurationstudio/handler_test.go | full | present | 100644 | 9cbea13edc42c6b3e5c94f86d2b403ee0d1dc8f6
internal/configurationstudio/studio_test.js | full | present | 100644 | 3a8128e64a5d0e7df73e364859af981142badc3c
internal/listener/listener.go | full | present | 100644 | 0354d23aa8f2b99b5c5125b3305da4947a5caead
internal/listener/tls.go | full | present | 100644 | 831234fd95ad3105fbd72becb5ffcd2785f49300
internal/runtime/bootstrap.go | full | present | 100644 | d30550a69eb44caf5c8fcbea2c782eedf53d9d3b
internal/runtime/host.go | full | present | 100644 | bf2f3cb9e49e42f59bca9e110b217827a01ff6c4
internal/runtime/router_integration_test.go | full | present | 100644 | 5bd6a5ad422b48d550668aec9ea5c54ccb40d521
internal/runtimecontainment/anchor.go | full | present | 100644 | 27b914f616233e68abedc4f509c6bfe3f9f95c03
internal/runtimecontainment/capability_linux.go | full | present | 100644 | 7804c4ad94f0e140ae0ac9c397eb3a54037a3087
internal/runtimecontainment/capability_linux_test.go | full | present | 100644 | 0539d12c329245b338153a39667dee625a42ba09
internal/runtimecontainment/capability_unsupported.go | full | present | 100644 | a8f0bdf03fe1beffa41887417bf8d89b02baa032
internal/runtimecontainment/capability_windows.go | full | present | 100644 | 2ccbb4b73904f0b60e7e9b1db0223fdd09603101
internal/runtimecontainment/containment.go | full | present | 100644 | 545606af433defc0fecbd0f57433c7ec0602469f
internal/runtimecontainment/containment_test.go | full | present | 100644 | d34353a369db43a0ed22c11a2313cd0f6651af9a
internal/runtimecontainment/evidence.go | full | present | 100644 | d3146984e5f04b2b53f12b85ae524dc0c1e7bc70
internal/runtimecontainment/evidence_test.go | full | present | 100644 | 9811a88372b0e8c02c512324fdbfcf00b54943f7
internal/runtimecontainment/ledger_bbolt.go | full | present | 100644 | a8c80d88f8e463745eed6ac97c477b329684c144
internal/runtimecontainment/provision.go | full | present | 100644 | c02dcbe7d4977303bba2de5398a7b06cf0617020
internal/runtimecontainment/subprocess_test.go | full | present | 100644 | de257fee14eef6643eb07b7ad379299da3a4a5fc
internal/runtimecontainmentcomposition/generation_gate.go | full | present | 100644 | aa3007cf00acec948d99e92865a4a0c0750962b2
internal/runtimecontainmentcomposition/generation_gate_test.go | full | present | 100644 | 482532ccd1eba00909289c168f993eca432bb2eb
internal/runtimeexecutionevidence/evidence_test.go | full | present | 100644 | f9c800a487bf8df081d5069536e82ecbc9ddbcb1
internal/runtimeidentity/durable.go | full | present | 100644 | 0ca82d683da1f8fbbeb0f026806ac689e1b0c559
internal/runtimelaunchflow/flow.go | full | present | 100644 | 61cd3c78450a064e22e4e8f776b598ed3bfa52d2
internal/runtimelaunchflow/managed_flow.go | full | present | 100644 | 2c41fea0b08a36464ce38cac6bffce2ea7b0a6d8
internal/runtimelaunchflow/managed_flow_test.go | full | present | 100644 | 2570f44ecdd42e7511ad215e2633351096c1f6e4
internal/runtimelifecycle/owner.go | full | present | 100644 | dc633e734baeb4ce4edafc0459cf273d9d06b7ad
internal/runtimepilot/controller.go | full | present | 100644 | 877d3647e71c35362cc25f65dbac31dd093f1555
internal/runtimepilot/http.go | full | present | 100644 | e83413ba0c5089f1ed84cb1b480c3a16a2ea7928
internal/runtimepilot/lifecycle.go | full | present | 100644 | 93b80066768293dd0f4b3b4a9eec295c5baf1437
internal/runtimepilot/lifecycle_test.go | full | present | 100644 | 3f927efc73e3cacb73d6648b9490d1399c1c8e33
internal/runtimepilot/profile.go | full | present | 100644 | df2095db2b0aa98f728ad2a9aa8c48fecdbe31a0
internal/runtimepilot/secrets.go | full | present | 100644 | dd5fc1a54fb4367dc1cfccd79081a03456a904bc
internal/secretresolver/deployment.go | full | present | 100644 | 751ee97386c86746c8fbcf402aebdfe176477a24
internal/secretresolver/deployment_linux.go | full | present | 100644 | b609c78b1b62fc4c23f8b7559028b1f894ff57a2
internal/secretresolver/deployment_linux_test.go | full | present | 100644 | 214c28db8ef14c207d27c3aa3c925f5b2ca5dd74
internal/secretresolver/deployment_test.go | full | present | 100644 | 35d8326ea4eeefdb133d993a374209deb340b39b
internal/secretresolver/deployment_unsupported.go | full | present | 100644 | ed549a57e919e9ebcb75a61b1b1b76527e6d174f
internal/secretresolver/deployment_windows.go | full | present | 100644 | 9c51b94678f09a0c1f0f7def14c8f66cd72a1199
internal/secretresolver/deployment_windows_test.go | full | present | 100644 | 049da0bd6eee83b35574ed04aca2f2b5c59d5fa1
spec/current-state.md | full | present | 100644 | d78d106f39864d7facbf066164088ba8562a8d27
```

Correction manifest rows

```text
cmd/control-service/integration_test.go | full | present | 100644 | 31d84301adb9a71ae7555634ae0d82291f935c1e
cmd/control-service/main.go | full | present | 100644 | ee6e8661ef3e3f743f768c2c25b1d8f9bcefb4c0
docs/tasks/TASK-162-RUNTIME-MANAGEMENT.md | task-record-v1 | present | 100644 | 40388609390eb20c7446fda383b27bdc3ad70017
internal/configuration/handler.go | full | present | 100644 | dd8f1748e5c6abddac68294e8e30408982c1c77b
internal/configuration/repository.go | full | present | 100644 | 7de699604c7eec85c3c54efcd0850543a5d45bc1
internal/configurationstore/configuration.go | full | present | 100644 | 6a20892a139846cd31eceb2c127d4ea59b845012
internal/configurationstore/operator.go | full | present | 100644 | 0d4c7aa87571646ef16ab509f4a5613dd344805b
internal/configurationstore/schema_check.go | full | present | 100644 | 8d4b74af6dd1b96ab1df285b2549fc65a00a478f
internal/configurationstore/store.go | full | present | 100644 | 3a6ae29d8fc45d74a600d9a929eceebafdc4b9cd
internal/configurationstudio/handler.go | full | present | 100644 | 6f8a06fb0e9ef9a342e7a09c06eb5a206f8be2f5
internal/configurationstudio/handler_test.go | full | present | 100644 | 9cbea13edc42c6b3e5c94f86d2b403ee0d1dc8f6
internal/listener/listener.go | full | present | 100644 | 0354d23aa8f2b99b5c5125b3305da4947a5caead
internal/listener/tls.go | full | present | 100644 | 831234fd95ad3105fbd72becb5ffcd2785f49300
internal/runtime/bootstrap.go | full | present | 100644 | d30550a69eb44caf5c8fcbea2c782eedf53d9d3b
internal/runtime/host.go | full | present | 100644 | bf2f3cb9e49e42f59bca9e110b217827a01ff6c4
internal/runtime/router_integration_test.go | full | present | 100644 | 5bd6a5ad422b48d550668aec9ea5c54ccb40d521
internal/runtimecontainment/anchor.go | full | present | 100644 | 27b914f616233e68abedc4f509c6bfe3f9f95c03
internal/runtimecontainment/capability_unsupported.go | full | present | 100644 | a8f0bdf03fe1beffa41887417bf8d89b02baa032
internal/runtimecontainment/capability_windows.go | full | present | 100644 | 2ccbb4b73904f0b60e7e9b1db0223fdd09603101
internal/runtimecontainment/containment.go | full | present | 100644 | 545606af433defc0fecbd0f57433c7ec0602469f
internal/runtimecontainment/containment_test.go | full | present | 100644 | d34353a369db43a0ed22c11a2313cd0f6651af9a
internal/runtimecontainment/evidence.go | full | present | 100644 | d3146984e5f04b2b53f12b85ae524dc0c1e7bc70
internal/runtimecontainment/evidence_test.go | full | present | 100644 | 9811a88372b0e8c02c512324fdbfcf00b54943f7
internal/runtimecontainment/ledger_bbolt.go | full | present | 100644 | a8c80d88f8e463745eed6ac97c477b329684c144
internal/runtimecontainment/subprocess_test.go | full | present | 100644 | de257fee14eef6643eb07b7ad379299da3a4a5fc
internal/runtimeexecutionevidence/evidence_test.go | full | present | 100644 | f9c800a487bf8df081d5069536e82ecbc9ddbcb1
internal/runtimelaunchflow/flow.go | full | present | 100644 | 61cd3c78450a064e22e4e8f776b598ed3bfa52d2
internal/runtimelaunchflow/managed_flow.go | full | present | 100644 | 2c41fea0b08a36464ce38cac6bffce2ea7b0a6d8
internal/runtimelaunchflow/managed_flow_test.go | full | present | 100644 | 2570f44ecdd42e7511ad215e2633351096c1f6e4
internal/runtimelifecycle/owner.go | full | present | 100644 | dc633e734baeb4ce4edafc0459cf273d9d06b7ad
```
