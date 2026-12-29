# TASK-164 — HTTP Request–Reply Handler Implementation

## Status

In Progress. Reconstruct the current checkpoint using the newest matching evidence entry.

## Task Contract

- **Task Mode:** Implementation.
- **Why Now:** Owner approved Architecture Revision and Repeat Architecture Review, closed AR-01–AR-05, and authorized all six sequential slices on 2026-12-14. [Architecture Revision](TASK-164-ARCHITECTURE-REVISION.md), [ADR-0008](../en/adr/0008-http-request-reply-handler.md) and [repeat review](TASK-164-ARCHITECTURE-REPEAT-REVIEW.md) govern this implementation. The design-era STOP and planned-state statements remain historical in the design reports.
- **Definition of Done:** Accept each slice below against its full contract and independent review, then verify the complete stock UWP workflow in Chrome with an independent WSS client and HTTPS-service request counter. Run Windows native, qualified Ubuntu WSL2/ext4 and exact prospective-tree CI checks. Verify all five architectural findings against implementation and preserve the original TASK-141 files. Bind final independent review and Coordinator Acceptance to the accepted manifest. STOP at Commit Gate.
- **Out of Scope:** Bearer, API Key and cleartext HTTP outbound, chains, fan-out, queues, scripting, guaranteed delivery, retries and replay, connection reuse, Version Replacement/Rollback, TASK-131 and TASK-152 Slice B. No staging, commit, push or publication.
- **Verification Plan:** The per-slice criteria in the Architecture Revision are binding. The gates include scoped Windows and Linux test suites, race and lifecycle stress for concurrency, old-binary/new-store compatibility, Chrome Studio/Dashboard EN/RU, a separate outbound request counter, exact Git blob integrity and all mandatory local CI checks against the prospective tree. Record reproducible commands, content identity, findings and their resolution for every accepted slice.
- **Role boundaries:** Coordinator controls intake and acceptance. Developer implements approved contracts. Tester independently verifies proof and regressions. Independent Reviewer examines affected contracts and exact subject. Documentation Agent synchronizes documentation and project state within PROCESS-002.
- **Selection:** Resume only the Owner-directed TASK-164. The earlier design is complete and its approved sequence starts at Slice 1. Enabling Publish, outbound execution, or editing Studio ahead of the specified slices would violate the dependency order. Deferred tasks remain outside this intake.

## Recovery anchor

- Branch: `codex/task-164-http-handler`. Baseline/HEAD at intake: `8d40f19bda7d258d364e4c7b8f78721c7a908ca4`. Existing TASK-164 linked checkout reused and attached. The separate TASK-141 worktree and index are outside this task.
- Read-only reconstruction: five modified and six untracked files before this record, all attributed to approved architecture and historical reports. Exact hashes matched the eight-file repeat-review subject and both older reports. The design-stage index was empty. Existing README EOL checkout normalization and inherited mixed EOL in the roadmap and decisions are tracked separately from task content. The architecture diff passes whitespace checking with `core.whitespace=cr-at-eol`.
- Protected working-tree SHA-256: all six TASK-141 paths matched the [TASK-162 before-mutation manifest](TASK-162-RUNTIME-MANAGEMENT.md#scope-exclusion--task-141) by raw-byte hashing in the original checkout at intake. Repeat at final integrity.
- This record holds current implementation state. The original reports and both Review records retain their historical content. No implementation or platform proof is recorded as passed at intake.
- First incomplete checkpoint: Slice 1 implementation. No later slice is active until acceptance of its predecessors.

## Ordered slice gates

| Slice | Scope and Size Guard | Status |
| --- | --- | --- |
| 1 | Draft metadata, API and codec. Order cohesive internal steps by typed pair/validation, repository/codec and protected authoring/copy. Deliver as one independently reviewable authoring contract. New Publish remains closed. Review size before expanding past these implementation steps. | Active |
| 2 | Bounded egress, isolated until runtime composition. Evaluate resolver/endpoint and single-exchange proof independently within the slice. | Pending |
| 3 | Handler and wire. Scope is the bounded Handler and reply contract with a substituted exchange. | Pending |
| 4 | Managed composition, Stop and Recovery. Separate implementation review boundaries for immutable load/preflight and exact Host admission. Activate Publish only after the integrated gates. | Pending |
| 5 | Studio and Dashboard. Separate reviewable authoring and safe read-only projection changes. | Pending |
| 6 | External E2E and final verification. Stock deployment with independent client/service, no new product scope. | Pending |

## Slice 1 Existing Coverage Report

- **Existing Coverage:** ConfigurationVersion's routing service and HTTP tests cover route normalization, absent versus explicit Routing, state restrictions and legacy Publish validation. Memory repository tests cover atomic version updates and detached Routing. SQLite store tests cover reopen, rollback, migration boundaries and canonical codec round-trip. Config Builder routing and stock WSS tests cover the existing Route and Echo path.
- **Coverage Gap:** Typed definitions and duplicate JSON keys, exact coupled validation including clear and rebind, protected projection and copy, deep isolation of query/auth, deterministic Save versus Publish, canonical legacy bytes and real old-reader rejection in a mixed store without row writes.
- **Added Proof Tests / Added Regression Tests / Remaining Limitations:** Pending verification of the implemented slice.

## Recovery Evidence Envelope

### Implementation intake - 2026-12-14

- Checkpoint: design subject reconstructed and current Owner authorization recorded. First incomplete checkpoint: Slice 1 implementation.
- Anchor HEAD/base: `8d40f19bda7d258d364e4c7b8f78721c7a908ca4`. Branch: `codex/task-164-http-handler`.
- Read-only Git object format: `sha1`. Canonical subject manifest blob: `6b0adc1e962cdaccf44d99d35e2d221751c2e7f9`.

```text
docs/en/adr/0008-http-request-reply-handler.md | full | present | 100644 | aab9cc197b4c9cc50372ceaf5a9074f4c0fddc42
docs/en/adr/README.md | full | present | 100644 | c73fd4af640f09bcb6ad21164d7572335ea8f30a
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 1724d5baf151a89a5951df6e9769611c454e7710
docs/ru/adr/0008-http-request-reply-handler.md | full | present | 100644 | 4b2bd3f52b0ca5a813d9d9400045b9dfee288235
docs/ru/adr/README.md | full | present | 100644 | ee9f235f2bbeb9dea4f4713fc4280d2fa098a8e7
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 26cb602eb1ff7dd844dc295b2893c397b8a0d6b1
docs/tasks/TASK-164-ARCHITECTURE-REPEAT-REVIEW.md | full | present | 100644 | c1e9d75077007eaf6994d0b91351f0224093b6fd
docs/tasks/TASK-164-ARCHITECTURE-REVIEW.md | full | present | 100644 | ad52b13865ac812fdad9eeec6ac37cb8cfd4217d
docs/tasks/TASK-164-ARCHITECTURE-REVISION.md | full | present | 100644 | 7aaf4d4e5073a08382aef96b51e0b77ef6823515
docs/tasks/TASK-164-HTTP-HANDLER.md | full | present | 100644 | f7797801395756c8d413d7951a91b117f756bf1c
docs/tasks/TASK-164-IMPLEMENTATION.md | task-record-v1 | present | 100644 | d6ca2b5233fc080185fdbb6a06dcb683c38b0801
spec/decisions.md | full | present | 100644 | 0f48ca8e928b9f7740bb7adc84a11f9dd930807c
```

### Interruption recovery - 2026-12-14

- Subject unchanged from Implementation intake. HEAD, main and origin/main resolve locally to `8d40f19bda7d258d364e4c7b8f78721c7a908ca4`. No staged changes, production changes, active test changes or retained execution outcome after the intake checkpoint.
- Recomputed architectural review SHA-256 files 8/8, both historical report digests and external TASK-141 SHA-256 files 6/6. Whitespace check with `git -c core.whitespace=cr-at-eol diff --check` passed. No implementation Review verdict or Tester PASS existed at interruption.
- Reviewer baseline analysis confirmed exact old version Load/List/Update and current Published checks decode the canonical payload. Unrelated legacy version operations write only their intended legacy rows. Explicit Configuration delete intentionally cascades version deletions via its existing contract. This path does not rewrite a payload or silently drop a field from a retained row. Real two-binary proofs remain pending.
- Windows baseline `go test -mod=readonly -count=1 ./internal/configurationversion ./internal/configurationstore ./internal/runtimeconfig ./internal/runtimeconfigload`: ConfigurationVersion and RuntimeConfig passed; RuntimeConfigLoad has no tests. The sandbox denied hardlink creation in two storage fixtures. Native approved-context `go test -mod=readonly -count=1 ./internal/configurationstore` then passed (29.935s, exit 0). These results describe the baseline only.
- Ubuntu WSL2 26.04.1 is reachable in the approved native context. `findmnt -no FSTYPE -T /var/lib` returned ext4, kernel 6.6.87.2; GCC 15.2.0 is present. Go 1.26.5 is installed on Windows, while the discovered nonprivileged WSL toolchain reports 1.26.12. Exact CI WSL toolchain and proofs require a separate check.
- First incomplete checkpoint remains Slice 1 implementation. Owner renewed existing authorization. No additional gate at Architecture Review applies.

### Slice 1 partial implementation handoff - 2026-12-14

- First incomplete checkpoint: close product findings and verify Slice 1. Slices 2–6 remain pending.
- Size Guard: three dependent development cuts were applied separately: definition/validation and cloning (3 Go files, 302 additions), transactional service/codec (3 Go files, 117 additions), and protected authoring/projections (3 Go files, 236 additions). The combined work exceeds 500 production lines and counts inherited architecture files in the overall task. It remains one acceptance boundary because a usable protected pair must validate, persist and round-trip atomically. No new package, product activation or second independently deliverable behavior was introduced. Publish of new declarations stays closed.
- Validation cut: native focused ConfigurationVersion tests exit 0. Broader Windows execution and new cross-binary proofs on Windows native and Ubuntu WSL2/ext4 remain pending. Baseline fixture seed passed on both platforms using Go 1.26.5 and baseline archive SHA-256 `C17FDD6A6EDBB278D464CAEC769895E3EF9C971179121D3428A35DB2387C412E`.
- Independent review is in progress. Findings for explicit completeness of the PUT pair and ownership filtering before version decode, plus canonical percent encoding and malformed escaped Unicode, remain rework items. No independent implementation verdict.
- Reviewed architecture preserved in an external verified ZIP, SHA-256 `8b76201d3e16a68e02de382e7f5f9c205bb91448cc9c4ad459f01c076b3a2f3b`. Archive includes all eight reviewed files, the three historical architecture/review records, and original `SHA256SUMS`.
- Anchor HEAD/base: `8d40f19bda7d258d364e4c7b8f78721c7a908ca4`. Branch: `codex/task-164-http-handler`.
- Object format: `sha1`. Canonical subject manifest blob: `bb0082bb0284f2e9263a8fbef82092e30afa4823`.
- Canonical manifest SHA-256: `6353f3a5c18a55535569c9c67bae5ef79027fb3bb0e213f9c7197ea7f7784738`.

```text
docs/en/adr/0008-http-request-reply-handler.md | full | present | 100644 | aab9cc197b4c9cc50372ceaf5a9074f4c0fddc42
docs/en/adr/README.md | full | present | 100644 | c73fd4af640f09bcb6ad21164d7572335ea8f30a
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 1724d5baf151a89a5951df6e9769611c454e7710
docs/ru/adr/0008-http-request-reply-handler.md | full | present | 100644 | 4b2bd3f52b0ca5a813d9d9400045b9dfee288235
docs/ru/adr/README.md | full | present | 100644 | ee9f235f2bbeb9dea4f4713fc4280d2fa098a8e7
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 26cb602eb1ff7dd844dc295b2893c397b8a0d6b1
docs/tasks/TASK-164-ARCHITECTURE-REPEAT-REVIEW.md | full | present | 100644 | c1e9d75077007eaf6994d0b91351f0224093b6fd
docs/tasks/TASK-164-ARCHITECTURE-REVIEW.md | full | present | 100644 | ad52b13865ac812fdad9eeec6ac37cb8cfd4217d
docs/tasks/TASK-164-ARCHITECTURE-REVISION.md | full | present | 100644 | 7aaf4d4e5073a08382aef96b51e0b77ef6823515
docs/tasks/TASK-164-HTTP-HANDLER.md | full | present | 100644 | f7797801395756c8d413d7951a91b117f756bf1c
docs/tasks/TASK-164-IMPLEMENTATION.md | task-record-v1 | present | 100644 | d6ca2b5233fc080185fdbb6a06dcb683c38b0801
internal/configurationstore/message_handler_codec_compatibility_test.go | full | present | 100644 | 694031174ed73cf977dab6b448c5d0740c1e0b31
internal/configurationstore/operations.go | full | present | 100644 | 344e98bc76f6a1a3dfcc35cac581898800bf8302
internal/configurationstore/version.go | full | present | 100644 | a980773029ce0e97f4cb1d4dd0005cb0d0269786
internal/configurationversion/handler.go | full | present | 100644 | eede52dc026a7886a393f1e6bcc64bda04e5d72d
internal/configurationversion/memory_repository.go | full | present | 100644 | c7e7ceaf3e5495dce1940df9a676349d4f50f537
internal/configurationversion/message_handler_http.go | full | present | 100644 | ccf5d3ef4bff309b1cdf01e6010435e4a0f01cac
internal/configurationversion/message_handler_service.go | full | present | 100644 | 1e15af13ce590049caa112bb7900dc73d3890b97
internal/configurationversion/message_handlers.go | full | present | 100644 | 2a643d74a259c035e3404ed3fdd752fc32fc67e1
internal/configurationversion/model.go | full | present | 100644 | 908b03dfafc5ff37fc35674b3def07e446383bd8
internal/configurationversion/service.go | full | present | 100644 | 5bf023e0c48aeb7fe6ff4f34cc9d74178ca67658
spec/decisions.md | full | present | 100644 | 0f48ca8e928b9f7740bb7adc84a11f9dd930807c
```

### Slice 1 implementation Review and compatibility proof - 2026-12-14

- Reviewed implementation subject: 12 internal Go paths, raw byte SHA-256 per path in ordinal path order, lowercase digest, two spaces, path, LF. Raw manifest SHA-256 `c307d0daffdde50ea159a06c95930ba576743dbfa0b6a8a8feb12069f69306d5`. Coordinator and Tester independently matched this identity.
- Independent Reviewer: **Approved**, zero blocking and zero non-blocking findings. Verified complete protected PUT, same-parent ownership checked before payload decode, detached immutable copy, old-row canonical encoding/rejection, absence of sensitive generic projection, and Publish closure. Rework resolved incomplete PUT and cross-scope decode differences. Exact Loader/Builder/Runtime ownership is expressly a Slice 4 proof. All 12 implementation and test paths are Required. Size Guard reevaluation covered 725 production additions and 637 test additions across the model/codec, protected API/copy and proof cuts. Each persisted editor operation needs all three.
- Exact post-rework native focused reviewer test: `go test -mod=readonly -count=1 -run 'TestMessageHandler|TestOperatorMessageHandler' ./internal/configurationversion` passed (exit 0, 6.491s). Changed Go formatting and CRLF-aware whitespace checks passed. Added proof tests cover full-pair validation and strict JSON, deliberate clearing, definitions and nested value isolation, Published/Archived source copy isolation, deterministic Save/Publish barriers, and protected authoring/no-store/generic redaction.
- Independent two-binary Windows NTFS and Ubuntu WSL2/ext4 proofs for the exact subject passed. Same stock baseline storage code compiled from archive SHA-256 `c17fdd6a6edbb278d464caec769895e3ef9c971179121d3428a35db2387c412e`; candidate executable source archive SHA-256 `12c80d9969c376a4f4a9621c2f1077612e22059b62af01b5ec57b2e39efa71f8`. Old exact reader rejected new payload in mixed List, exact Load, and attempted mutations. Entire DB file before and after the rejecting old-binary phase matched on each platform (Windows `8a3221b7fb10c766f81c174151bdace973cdfb88d3e84a7caecdc898ed542c71`, Ubuntu `e9169ec5abc3bd2426ff26740478b168b9006e5db619b3b7853e572ffd4e0413`). Explicit parent delete remains existing intentional cascade, distinct from payload decode/rewrite.
- Coordinator native Windows diagnostics: the broad, pre-rework run failed legacy process termination and Control Service deadline cases. Post-rework serial focused authoring, store and Runtime tests passed their packages. Initial external WSS test timed out polling Start on a busy port immediately before terminal startup failure was observed. Isolated post-rework rerun `go test -mod=readonly -p=1 -count=1 -run '^TestManagedRuntimeExternalWSS$' ./cmd/control-service` passed (19.496s, exit 0), including the exact unresolved legacy Handler check before bind. Full platform regression remains mandatory at final acceptance.
- First incomplete checkpoint: close Slice 1 Tester focused coverage and race matrix. No Coordinator acceptance of Slice 1 in this entry.
- Anchor HEAD/base: `8d40f19bda7d258d364e4c7b8f78721c7a908ca4`. Branch: `codex/task-164-http-handler`.
- Object format: `sha1`. Canonical subject manifest blob: `e65580082db91cb91031817be2f861fc2a67e3c3`.
- Canonical manifest SHA-256: `76d3b4ea0e0221fc98f203fadf57291b2404e2d1717ffa993cb3b1792ee8151c`.

```text
docs/en/adr/0008-http-request-reply-handler.md | full | present | 100644 | aab9cc197b4c9cc50372ceaf5a9074f4c0fddc42
docs/en/adr/README.md | full | present | 100644 | c73fd4af640f09bcb6ad21164d7572335ea8f30a
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 1724d5baf151a89a5951df6e9769611c454e7710
docs/ru/adr/0008-http-request-reply-handler.md | full | present | 100644 | 4b2bd3f52b0ca5a813d9d9400045b9dfee288235
docs/ru/adr/README.md | full | present | 100644 | ee9f235f2bbeb9dea4f4713fc4280d2fa098a8e7
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 26cb602eb1ff7dd844dc295b2893c397b8a0d6b1
docs/tasks/TASK-164-ARCHITECTURE-REPEAT-REVIEW.md | full | present | 100644 | c1e9d75077007eaf6994d0b91351f0224093b6fd
docs/tasks/TASK-164-ARCHITECTURE-REVIEW.md | full | present | 100644 | ad52b13865ac812fdad9eeec6ac37cb8cfd4217d
docs/tasks/TASK-164-ARCHITECTURE-REVISION.md | full | present | 100644 | 7aaf4d4e5073a08382aef96b51e0b77ef6823515
docs/tasks/TASK-164-HTTP-HANDLER.md | full | present | 100644 | f7797801395756c8d413d7951a91b117f756bf1c
docs/tasks/TASK-164-IMPLEMENTATION.md | task-record-v1 | present | 100644 | d6ca2b5233fc080185fdbb6a06dcb683c38b0801
internal/configurationstore/message_handler_codec_compatibility_test.go | full | present | 100644 | 694031174ed73cf977dab6b448c5d0740c1e0b31
internal/configurationstore/operations.go | full | present | 100644 | 344e98bc76f6a1a3dfcc35cac581898800bf8302
internal/configurationstore/version.go | full | present | 100644 | 7931221571fdb435758180d997ade50810a32524
internal/configurationversion/handler.go | full | present | 100644 | eede52dc026a7886a393f1e6bcc64bda04e5d72d
internal/configurationversion/memory_repository.go | full | present | 100644 | ed0c6f4e7d716b33603eee5520f9002b1520788e
internal/configurationversion/message_handler_http.go | full | present | 100644 | c7f73efdb16c8ed894eacb4870ae354398a6dd2a
internal/configurationversion/message_handler_service.go | full | present | 100644 | 2c0cbd3e537f4bbe9c60f4053d88325e26856ec8
internal/configurationversion/message_handlers.go | full | present | 100644 | 75f3ad15a0fb0a830fa2cd3057ac1a5efb7bbc2c
internal/configurationversion/message_handlers_test.go | full | present | 100644 | 430dfa9697d52ef2ce8f022c5852f6deb6daba10
internal/configurationversion/model.go | full | present | 100644 | 908b03dfafc5ff37fc35674b3def07e446383bd8
internal/configurationversion/repository.go | full | present | 100644 | 24279955f72d33e79c598093e73201cd1324d78d
internal/configurationversion/service.go | full | present | 100644 | 5bf023e0c48aeb7fe6ff4f34cc9d74178ca67658
spec/decisions.md | full | present | 100644 | 0f48ca8e928b9f7740bb7adc84a11f9dd930807c
```

### Slice 1 Coordinator acceptance and Slice 2 intake - 2026-12-14

- **Slice 1 Accepted.** Independent Tester PASS and independent Reviewer Approved bind to the same 12-code/test-path SHA-256 `c307d0daffdde50ea159a06c95930ba576743dbfa0b6a8a8feb12069f69306d5`. The current canonical task subject includes all historical design paths and this record. Publish activation remains another slice gate.
- Native Windows NTFS and Ubuntu WSL2 2/ext4 both passed Go 1.26.5 normal and CGO race verification for `./internal/configurationversion ./internal/configurationstore ./internal/configurationloader ./internal/runtimeconfig`, and `go test -mod=readonly -count=100 -run '^TestMessageHandlerSaveAndLegacyPublishSerialize$' ./internal/configurationversion`. Normal used `go test -mod=readonly -count=1`; race used `CGO_ENABLED=1 GOTOOLCHAIN=local go test -mod=readonly -race -count=1` with local LLVM-MinGW clang 23.1.7 on Windows. The WSL run used a verified ext4 TMPDIR; the initial tmpfs run failed existing Recovery qualification fixtures and was superseded by the passing ext4 result. Native vet on areas of impact, changed Go formatting, diff check and stock native WSS isolation run passed.
- Compatibility reproduction: use `git -c core.autocrlf=false archive --format=tar --output=<baseline.tar> 8d40f19bda7d258d364e4c7b8f78721c7a908ca4`, unpack and add only `internal/configurationstore/message_handler_codec_compatibility_test.go` to the baseline source for the test executable. Build old and candidate separately with `GOTOOLCHAIN=local go test -mod=readonly -c -o <executable> ./internal/configurationstore`. On each platform set `UWP_TASK164_CODEC_FIXTURE` to a new qualified directory. Execute `-test.run=^TestMessageHandlerCodecAcrossBinaries$ -test.v` in old/new/old order with `UWP_TASK164_CODEC_PHASE` set to `old-seed`, `new-write` and `old-check` respectively. The new phase preserves canonical legacy rows and uses a fixture-only transition for exact Published Load while product Publish is gated. Hash `mixed.sqlite` before and after the rejecting old-check. All phases passed on both platforms.
- `go mod tidy -diff` on the byte-matched LF candidate in Ubuntu ext4 returned zero, and identity of go.mod/go.sum differs from baseline in zero paths. Windows checkout diagnostic initially emitted only CRLF-to-LF conversion in go.sum. Exact LF Git objects govern the CI check. Final all-file EOL, exact tree CI, full regression and Chrome Product Acceptance remain pending.
- **Slice 2 Active.** Authoritative threat model and acceptance in the Architecture Revision AR-03/AR-04 and ADR-0008. Scope: isolated deployment grant matching/peer validation, tracked bounded DNS observation, prewrite-permit transport seam, single TCP/TLS/HTTP/1.1 exchange and exact cancellation. No Runtime/Control activation. Size Guard applies within the one new transport package, with reviewable cuts for grant/resolver, TLS/HTTP single exchange and proofs. No architecture decision was reopened.
- **Slice 2 Existing Coverage:** Current authoring tests cover static HTTPS normalization, sorted fixed query percent encoding and declarative pairing. Existing inbound WSS TLS/Listener tests cover server-side TLS, API key and socket ownership. Secret resolver tests cover protected deployment files. The repository has no production outbound DNS or HTTP exchange seam. **Coverage Gap:** approved grants and deny precedence, bounded resolver ownership, full A/AAAA match, actual peer IP+port, corporate TLS identity, single connection and independent request count, absence of proxy/redirect/retry, response framing/header/body budgets, and pre-/post-write cancellation evidence across Windows/Linux. Added proof tests, independent verification and Review pending.
- First incomplete checkpoint: Slice 2 implementation.
- Anchor HEAD/base: `8d40f19bda7d258d364e4c7b8f78721c7a908ca4`. Branch: `codex/task-164-http-handler`.
- Object format: `sha1`. Canonical subject manifest blob: `e65580082db91cb91031817be2f861fc2a67e3c3`.
- Canonical manifest SHA-256: `76d3b4ea0e0221fc98f203fadf57291b2404e2d1717ffa993cb3b1792ee8151c`.

```text
docs/en/adr/0008-http-request-reply-handler.md | full | present | 100644 | aab9cc197b4c9cc50372ceaf5a9074f4c0fddc42
docs/en/adr/README.md | full | present | 100644 | c73fd4af640f09bcb6ad21164d7572335ea8f30a
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 1724d5baf151a89a5951df6e9769611c454e7710
docs/ru/adr/0008-http-request-reply-handler.md | full | present | 100644 | 4b2bd3f52b0ca5a813d9d9400045b9dfee288235
docs/ru/adr/README.md | full | present | 100644 | ee9f235f2bbeb9dea4f4713fc4280d2fa098a8e7
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 26cb602eb1ff7dd844dc295b2893c397b8a0d6b1
docs/tasks/TASK-164-ARCHITECTURE-REPEAT-REVIEW.md | full | present | 100644 | c1e9d75077007eaf6994d0b91351f0224093b6fd
docs/tasks/TASK-164-ARCHITECTURE-REVIEW.md | full | present | 100644 | ad52b13865ac812fdad9eeec6ac37cb8cfd4217d
docs/tasks/TASK-164-ARCHITECTURE-REVISION.md | full | present | 100644 | 7aaf4d4e5073a08382aef96b51e0b77ef6823515
docs/tasks/TASK-164-HTTP-HANDLER.md | full | present | 100644 | f7797801395756c8d413d7951a91b117f756bf1c
docs/tasks/TASK-164-IMPLEMENTATION.md | task-record-v1 | present | 100644 | d6ca2b5233fc080185fdbb6a06dcb683c38b0801
internal/configurationstore/message_handler_codec_compatibility_test.go | full | present | 100644 | 694031174ed73cf977dab6b448c5d0740c1e0b31
internal/configurationstore/operations.go | full | present | 100644 | 344e98bc76f6a1a3dfcc35cac581898800bf8302
internal/configurationstore/version.go | full | present | 100644 | 7931221571fdb435758180d997ade50810a32524
internal/configurationversion/handler.go | full | present | 100644 | eede52dc026a7886a393f1e6bcc64bda04e5d72d
internal/configurationversion/memory_repository.go | full | present | 100644 | ed0c6f4e7d716b33603eee5520f9002b1520788e
internal/configurationversion/message_handler_http.go | full | present | 100644 | c7f73efdb16c8ed894eacb4870ae354398a6dd2a
internal/configurationversion/message_handler_service.go | full | present | 100644 | 2c0cbd3e537f4bbe9c60f4053d88325e26856ec8
internal/configurationversion/message_handlers.go | full | present | 100644 | 75f3ad15a0fb0a830fa2cd3057ac1a5efb7bbc2c
internal/configurationversion/message_handlers_test.go | full | present | 100644 | 430dfa9697d52ef2ce8f022c5852f6deb6daba10
internal/configurationversion/model.go | full | present | 100644 | 908b03dfafc5ff37fc35674b3def07e446383bd8
internal/configurationversion/repository.go | full | present | 100644 | 24279955f72d33e79c598093e73201cd1324d78d
internal/configurationversion/service.go | full | present | 100644 | 5bf023e0c48aeb7fe6ff4f34cc9d74178ca67658
spec/decisions.md | full | present | 100644 | 0f48ca8e928b9f7740bb7adc84a11f9dd930807c
```

### Slice 2 interruption recovery and partial development - 2026-12-15

- HEAD, local main and local origin/main resolve to the baseline. Index empty. The three attributed transport files from the prior cycle were present in canonical LF and matched expected blob OIDs; no Slice 2 test file or completed native/WSL transport proof survived in the linked checkout. The independent Reviewer had preliminary feedback and no Slice 2 verdict. Slice 1 remains accepted on its previous 12 code/test paths.
- Preserved eight-file reviewed architecture manifest and six external TASK-141 SHA-256 files rechecked. The verified historical architecture ZIP retained SHA-256 `8b76201d3e16a68e02de382e7f5f9c205bb91448cc9c4ad459f01c076b3a2f3b`.
- Size Guard: the initial deployment grant/bounded A/AAAA DNS cut added 410 lines in two files, the single-exchange cut added 312 lines in one file. One isolated package. Together they form the one checkout-ready security boundary with no Runtime entry point or Publish activation. Subsequent CA rework pins an isolated pure-Go certificate pool from a bounded protected PEM bundle because nil/system pools may engage the Windows platform chain builder. Security review and user-path proof remain pending.
- First incomplete checkpoint: verify/rework Slice 2 transport and add exact native proof tests. No Slice 2 acceptance or repeat of Slice 1 acceptance.
- Anchor HEAD/base: `8d40f19bda7d258d364e4c7b8f78721c7a908ca4`. Branch: `codex/task-164-http-handler`.
- Object format: `sha1`. Canonical subject manifest blob: `ae0162d64cda244af0b747cd50cbd5cffe7b2460`.
- Canonical manifest SHA-256: `3d77857f1af487aa1acd93a9d64c834772b947f542ddd92cd441a61a66e932b6`.

```text
docs/en/adr/0008-http-request-reply-handler.md | full | present | 100644 | aab9cc197b4c9cc50372ceaf5a9074f4c0fddc42
docs/en/adr/README.md | full | present | 100644 | c73fd4af640f09bcb6ad21164d7572335ea8f30a
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 1724d5baf151a89a5951df6e9769611c454e7710
docs/ru/adr/0008-http-request-reply-handler.md | full | present | 100644 | 4b2bd3f52b0ca5a813d9d9400045b9dfee288235
docs/ru/adr/README.md | full | present | 100644 | ee9f235f2bbeb9dea4f4713fc4280d2fa098a8e7
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 26cb602eb1ff7dd844dc295b2893c397b8a0d6b1
docs/tasks/TASK-164-ARCHITECTURE-REPEAT-REVIEW.md | full | present | 100644 | c1e9d75077007eaf6994d0b91351f0224093b6fd
docs/tasks/TASK-164-ARCHITECTURE-REVIEW.md | full | present | 100644 | ad52b13865ac812fdad9eeec6ac37cb8cfd4217d
docs/tasks/TASK-164-ARCHITECTURE-REVISION.md | full | present | 100644 | 7aaf4d4e5073a08382aef96b51e0b77ef6823515
docs/tasks/TASK-164-HTTP-HANDLER.md | full | present | 100644 | f7797801395756c8d413d7951a91b117f756bf1c
docs/tasks/TASK-164-IMPLEMENTATION.md | task-record-v1 | present | 100644 | d6ca2b5233fc080185fdbb6a06dcb683c38b0801
internal/configurationstore/message_handler_codec_compatibility_test.go | full | present | 100644 | 694031174ed73cf977dab6b448c5d0740c1e0b31
internal/configurationstore/operations.go | full | present | 100644 | 344e98bc76f6a1a3dfcc35cac581898800bf8302
internal/configurationstore/version.go | full | present | 100644 | 7931221571fdb435758180d997ade50810a32524
internal/configurationversion/handler.go | full | present | 100644 | eede52dc026a7886a393f1e6bcc64bda04e5d72d
internal/configurationversion/memory_repository.go | full | present | 100644 | ed0c6f4e7d716b33603eee5520f9002b1520788e
internal/configurationversion/message_handler_http.go | full | present | 100644 | c7f73efdb16c8ed894eacb4870ae354398a6dd2a
internal/configurationversion/message_handler_service.go | full | present | 100644 | 2c0cbd3e537f4bbe9c60f4053d88325e26856ec8
internal/configurationversion/message_handlers.go | full | present | 100644 | 75f3ad15a0fb0a830fa2cd3057ac1a5efb7bbc2c
internal/configurationversion/message_handlers_test.go | full | present | 100644 | 430dfa9697d52ef2ce8f022c5852f6deb6daba10
internal/configurationversion/model.go | full | present | 100644 | 908b03dfafc5ff37fc35674b3def07e446383bd8
internal/configurationversion/repository.go | full | present | 100644 | 24279955f72d33e79c598093e73201cd1324d78d
internal/configurationversion/service.go | full | present | 100644 | 5bf023e0c48aeb7fe6ff4f34cc9d74178ca67658
internal/httpoutbound/dns.go | full | present | 100644 | 9c4de6611c7b842c241d388e4ba25f4ed2749219
internal/httpoutbound/exchange.go | full | present | 100644 | 6fa8440fc93e027fd504ba93b4ee33c07d35a50a
internal/httpoutbound/policy.go | full | present | 100644 | b1e85c6b2963f2c78e86f21b4dcbf47607a782af
spec/decisions.md | full | present | 100644 | 0f48ca8e928b9f7740bb7adc84a11f9dd930807c
```

### Slice 2 Coordinator acceptance and Slice 3 intake - 2026-12-15

- **Slice 2 Accepted.** Independent Tester PASS and independent Reviewer Approved (zero blocking and zero non-blocking findings) match the six-path ordinal raw SHA-256 `e5a02430c9d15ccda854fcd511b1738aaeb00e3b70b9904bdaa6b56b9bcf9796`. Coordinator independently recomputed manifest and verified gofmt and empty real index. All six paths Required. Final 768 production lines in one isolated package were checked in policy+DNS, exchange+TLS and proof cuts. Complete AR-04 enforcement requires grant selection, DNS/peer validation, and socket ownership through one exchange.
- Scoped native Windows NTFS and Ubuntu WSL2/ext4 build, test, race, 25-count stress, and vet passed with Go 1.26.5. Commands: `go build -mod=readonly ./internal/httpoutbound`, `go test -mod=readonly -count=1 -v ./internal/httpoutbound`, `CGO_ENABLED=1 go test -mod=readonly -race -count=1 ./internal/httpoutbound`, `go test -mod=readonly -count=25 -run '^TestNativeOutbound(Cancellation|ChecksActualPeer|PartialTLSWrite|FixedQuery)' ./internal/httpoutbound`, `go vet -mod=readonly ./internal/httpoutbound`, all with `GOTOOLCHAIN=local`. Windows used installed LLVM-MinGW clang 23.1.7 for race. Ubuntu independently checked all six raw hashes and `go mod tidy -diff` against exact LF modules. No module changes.
- The controlled native counter fixture proved bounded DNS and change/mixed-answer denial, corporate CA and original DNS identity, mismatch of actual IP/port, one new socket per exchange, no proxy/redirect contact, two explicit calls with two requests, one completed POST before EOF or native reset, partial TLS write with unknown outcome and no retry, first-write permit denial with zero HTTP writes, DNS/TLS/read cleanup, and header/body and content-encoding limits. The initial positive test asserted `+` instead of already accepted `%20`; only the assertion changed. Final runs passed.
- Windows host provided only loopback/link-local IPv6, so its successful wire run covered IPv4, mapped AAAA and IPv6 denial. Positive pure IPv6 with TLS IP SAN passed in disposable Ubuntu WSL2 user/network namespace. Build `CGO_ENABLED=1 go test -mod=readonly -race -c -o <bin> ./internal/httpoutbound`, run `unshare --user --map-root-user --net` with `ip link set lo up; ip link add uwp-proof type dummy; ip link set uwp-proof up; ip -6 addr add fd42:164::1/128 dev uwp-proof nodad; <bin> -test.run=^TestNativeOutboundIPv6LiteralVerifiedPeer$ -test.v`. The WSL host network was unchanged.
- Host-specific Stop and single-use gate ownership, blocked dial/request-write in integrated lifecycle, Session result write, Recovery and stock product acceptance remain later-slice gates. Isolated transport is unused by Runtime. Authorization from Owner remains valid.
- **Slice 3 Active.** Use AR-02 and the already qualified single-exchange API. Add only the HTTP Request–Reply Handler and strict WS envelope, fail-fast admission/exchange seam for tests and future Host wiring, per-message budgets and cancellation, and closed-shape proofs. No stock activation. Size Guard applies within one new Handler package plus tests, with wire projection and Handler execution verified independently.
- **Slice 3 Existing Coverage:** `internal/message` immutable text/binary messages and Sender contract, `internal/session` synchronous execution and terminal Send/read lifecycle, the stock WSS Echo test, and six accepted transport files cover the source behavior. **Coverage Gap:** approved reply cases and closed enums, input/bounds/original payload, before-write vs unknown, timeout vs Session loss and bounded reply, deterministic sequence, and terminal/no-synthetic-reply behavior. Added proof tests and independent Review pending.
- First incomplete checkpoint: Slice 3 implementation.
- Anchor HEAD/base: `8d40f19bda7d258d364e4c7b8f78721c7a908ca4`. Branch: `codex/task-164-http-handler`.
- Object format: `sha1`. Canonical subject manifest blob: `fc0dca5cad66404094aa9a375e35d94bccdb0316`.
- Canonical manifest SHA-256: `a05236e62ef351e73edfb321bd57e8dbd228f1fe055004ef898104802ce5989b`.

```text
docs/en/adr/0008-http-request-reply-handler.md | full | present | 100644 | aab9cc197b4c9cc50372ceaf5a9074f4c0fddc42
docs/en/adr/README.md | full | present | 100644 | c73fd4af640f09bcb6ad21164d7572335ea8f30a
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 1724d5baf151a89a5951df6e9769611c454e7710
docs/ru/adr/0008-http-request-reply-handler.md | full | present | 100644 | 4b2bd3f52b0ca5a813d9d9400045b9dfee288235
docs/ru/adr/README.md | full | present | 100644 | ee9f235f2bbeb9dea4f4713fc4280d2fa098a8e7
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 26cb602eb1ff7dd844dc295b2893c397b8a0d6b1
docs/tasks/TASK-164-ARCHITECTURE-REPEAT-REVIEW.md | full | present | 100644 | c1e9d75077007eaf6994d0b91351f0224093b6fd
docs/tasks/TASK-164-ARCHITECTURE-REVIEW.md | full | present | 100644 | ad52b13865ac812fdad9eeec6ac37cb8cfd4217d
docs/tasks/TASK-164-ARCHITECTURE-REVISION.md | full | present | 100644 | 7aaf4d4e5073a08382aef96b51e0b77ef6823515
docs/tasks/TASK-164-HTTP-HANDLER.md | full | present | 100644 | f7797801395756c8d413d7951a91b117f756bf1c
docs/tasks/TASK-164-IMPLEMENTATION.md | task-record-v1 | present | 100644 | d6ca2b5233fc080185fdbb6a06dcb683c38b0801
internal/configurationstore/message_handler_codec_compatibility_test.go | full | present | 100644 | 694031174ed73cf977dab6b448c5d0740c1e0b31
internal/configurationstore/operations.go | full | present | 100644 | 344e98bc76f6a1a3dfcc35cac581898800bf8302
internal/configurationstore/version.go | full | present | 100644 | 7931221571fdb435758180d997ade50810a32524
internal/configurationversion/handler.go | full | present | 100644 | eede52dc026a7886a393f1e6bcc64bda04e5d72d
internal/configurationversion/memory_repository.go | full | present | 100644 | ed0c6f4e7d716b33603eee5520f9002b1520788e
internal/configurationversion/message_handler_http.go | full | present | 100644 | c7f73efdb16c8ed894eacb4870ae354398a6dd2a
internal/configurationversion/message_handler_service.go | full | present | 100644 | 2c0cbd3e537f4bbe9c60f4053d88325e26856ec8
internal/configurationversion/message_handlers.go | full | present | 100644 | 75f3ad15a0fb0a830fa2cd3057ac1a5efb7bbc2c
internal/configurationversion/message_handlers_test.go | full | present | 100644 | 430dfa9697d52ef2ce8f022c5852f6deb6daba10
internal/configurationversion/model.go | full | present | 100644 | 908b03dfafc5ff37fc35674b3def07e446383bd8
internal/configurationversion/repository.go | full | present | 100644 | 24279955f72d33e79c598093e73201cd1324d78d
internal/configurationversion/service.go | full | present | 100644 | 5bf023e0c48aeb7fe6ff4f34cc9d74178ca67658
internal/httpoutbound/bounds_test.go | full | present | 100644 | 03ef69acbb544d1c61c3a5bf68bde4e2f46ae4ba
internal/httpoutbound/dns.go | full | present | 100644 | 9c4de6611c7b842c241d388e4ba25f4ed2749219
internal/httpoutbound/exchange.go | full | present | 100644 | 6fa8440fc93e027fd504ba93b4ee33c07d35a50a
internal/httpoutbound/native_test.go | full | present | 100644 | 1f132655a6f2fc624e6b7acfc5759bd787b97a32
internal/httpoutbound/partial_write_test.go | full | present | 100644 | ffa71f14f0558a90575da9a68bbe763de6caf22c
internal/httpoutbound/policy.go | full | present | 100644 | 056da44adfc21b0e8633b348e9bba5ecf6369fba
spec/decisions.md | full | present | 100644 | 0f48ca8e928b9f7740bb7adc84a11f9dd930807c
```

### Slice 3 interruption recovery and independent Review - 2026-12-15

- HEAD, local main and local origin/main match the baseline `8d40f19bda7d258d364e4c7b8f78721c7a908ca4`. Real index empty. Eight reviewed architecture SHA-256 files and all six protected TASK-141 SHA-256 files were rechecked. Slice 1 and Slice 2 verdicts are unchanged, including the recorded native Windows pure IPv6 limitation.
- Three reworked Handler files survived. Their raw Git blob OIDs are handler.go `5d67310ca6c5812cf1ba4ff5c3d157b798cbe913`, wire.go `bd47dce7eece6abb152a76a08a00325a564e467c`, handler_test.go `86cf809c8a3ee44337256a495281a87292caab1f`. Updated DefaultSession proof survived in scratch and was applied after verifying the previous and new SHA-256 values. Linked Session proof now has exact SHA-256 `9206cf4593c536431994f41dc069530bcbe700a83fcca3fb1677d6528e71c1b5`.
- Independent Review **Approved**, zero blocking/non-blocking findings. Reviewed four ordinal raw-file SHA-256 paths bound to manifest `9aa81b4e8596a1de472c77721422a2af5413dce587b2def29636c1bd784e5f2b`. Reviewed ten protocol results, complete success body only, status retention without body on failure, conservative operation certainty, one admitted exchange, bounded reply and terminal evidence, and FIFO through existing DefaultSession. All four paths Required. 335 production and 641 test lines, one new isolated package. Output projection and execution were reviewed independently; both are needed to implement one Handler.
- Scoped builds passed on Windows and WSL2. Independent Ubuntu WSL2/ext4 focused test/race/stress/vet and module tidy passed on the exact candidate. Independent Windows final matrix remains in progress.
- First incomplete checkpoint: close independent Windows verification, then Slice 3 acceptance. Slices 4–6 remain pending.
- Canonical subject manifest blob: `cb9791ff416424990839e9a36cba5b25fdd21bb9`. Canonical manifest SHA-256: `76842a098b457f4fc1db9fd8f4b3998854f6e8b96f49f8830eb296e357931c62`.

```text
docs/en/adr/0008-http-request-reply-handler.md | full | present | 100644 | aab9cc197b4c9cc50372ceaf5a9074f4c0fddc42
docs/en/adr/README.md | full | present | 100644 | c73fd4af640f09bcb6ad21164d7572335ea8f30a
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 1724d5baf151a89a5951df6e9769611c454e7710
docs/ru/adr/0008-http-request-reply-handler.md | full | present | 100644 | 4b2bd3f52b0ca5a813d9d9400045b9dfee288235
docs/ru/adr/README.md | full | present | 100644 | ee9f235f2bbeb9dea4f4713fc4280d2fa098a8e7
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 26cb602eb1ff7dd844dc295b2893c397b8a0d6b1
docs/tasks/TASK-164-ARCHITECTURE-REPEAT-REVIEW.md | full | present | 100644 | c1e9d75077007eaf6994d0b91351f0224093b6fd
docs/tasks/TASK-164-ARCHITECTURE-REVIEW.md | full | present | 100644 | ad52b13865ac812fdad9eeec6ac37cb8cfd4217d
docs/tasks/TASK-164-ARCHITECTURE-REVISION.md | full | present | 100644 | 7aaf4d4e5073a08382aef96b51e0b77ef6823515
docs/tasks/TASK-164-HTTP-HANDLER.md | full | present | 100644 | f7797801395756c8d413d7951a91b117f756bf1c
docs/tasks/TASK-164-IMPLEMENTATION.md | task-record-v1 | present | 100644 | d6ca2b5233fc080185fdbb6a06dcb683c38b0801
internal/configurationstore/message_handler_codec_compatibility_test.go | full | present | 100644 | 694031174ed73cf977dab6b448c5d0740c1e0b31
internal/configurationstore/operations.go | full | present | 100644 | 344e98bc76f6a1a3dfcc35cac581898800bf8302
internal/configurationstore/version.go | full | present | 100644 | 7931221571fdb435758180d997ade50810a32524
internal/configurationversion/handler.go | full | present | 100644 | eede52dc026a7886a393f1e6bcc64bda04e5d72d
internal/configurationversion/memory_repository.go | full | present | 100644 | ed0c6f4e7d716b33603eee5520f9002b1520788e
internal/configurationversion/message_handler_http.go | full | present | 100644 | c7f73efdb16c8ed894eacb4870ae354398a6dd2a
internal/configurationversion/message_handler_service.go | full | present | 100644 | 2c0cbd3e537f4bbe9c60f4053d88325e26856ec8
internal/configurationversion/message_handlers.go | full | present | 100644 | 75f3ad15a0fb0a830fa2cd3057ac1a5efb7bbc2c
internal/configurationversion/message_handlers_test.go | full | present | 100644 | 430dfa9697d52ef2ce8f022c5852f6deb6daba10
internal/configurationversion/model.go | full | present | 100644 | 908b03dfafc5ff37fc35674b3def07e446383bd8
internal/configurationversion/repository.go | full | present | 100644 | 24279955f72d33e79c598093e73201cd1324d78d
internal/configurationversion/service.go | full | present | 100644 | 5bf023e0c48aeb7fe6ff4f34cc9d74178ca67658
internal/httpoutbound/bounds_test.go | full | present | 100644 | 03ef69acbb544d1c61c3a5bf68bde4e2f46ae4ba
internal/httpoutbound/dns.go | full | present | 100644 | 9c4de6611c7b842c241d388e4ba25f4ed2749219
internal/httpoutbound/exchange.go | full | present | 100644 | 6fa8440fc93e027fd504ba93b4ee33c07d35a50a
internal/httpoutbound/native_test.go | full | present | 100644 | 1f132655a6f2fc624e6b7acfc5759bd787b97a32
internal/httpoutbound/partial_write_test.go | full | present | 100644 | ffa71f14f0558a90575da9a68bbe763de6caf22c
internal/httpoutbound/policy.go | full | present | 100644 | 056da44adfc21b0e8633b348e9bba5ecf6369fba
internal/httpreply/handler.go | full | present | 100644 | 5d67310ca6c5812cf1ba4ff5c3d157b798cbe913
internal/httpreply/handler_test.go | full | present | 100644 | 86cf809c8a3ee44337256a495281a87292caab1f
internal/httpreply/wire.go | full | present | 100644 | bd47dce7eece6abb152a76a08a00325a564e467c
internal/session/http_reply_handler_test.go | full | present | 100644 | f128542fc4bf3e09ffd725bc4fa39d89a84d0773
spec/decisions.md | full | present | 100644 | 0f48ca8e928b9f7740bb7adc84a11f9dd930807c
```

### Slice 3 Coordinator acceptance and Slice 4 intake - 2026-12-15

- **Slice 3 Accepted.** Independent Tester PASS and Reviewer Approved (zero blocking and zero non-blocking findings) match four-path ordinal raw SHA-256 `9aa81b4e8596a1de472c77721422a2af5413dce587b2def29636c1bd784e5f2b`. Native Windows NTFS and Ubuntu WSL2/ext4 exact Go 1.26.5 builds, normal tests, CGO race, 100-count DefaultSession stress and scoped vet passed. WSL `go mod tidy -diff` empty. No module changes. Windows pure native IPv6 test remains a recorded transport fixture limitation.
- Commands: `GOTOOLCHAIN=local go build -mod=readonly ./internal/httpreply ./internal/session`; `go test -p 1 -mod=readonly -count=1 ./internal/httpreply ./internal/session ./internal/httpoutbound ./internal/message`, same with `CGO_ENABLED=1` and `-race`, `go test -p 1 -mod=readonly -count=100 -run '^TestHTTPReplySession' ./internal/session`, and scoped `go vet -mod=readonly` on those four packages. Windows race used LLVM-MinGW clang23.1.7. WSL extracted six accepted transport files and four Handler/Session inputs all matched raw hashes.
- Added proof covers all ten required reply scenarios, redirect and 101, original binary and text bytes, valid GET input, independent HTTP/reply deadlines, strict enum/shape, safe post-send error observation, FIFO through real DefaultSession with a held first WebSocket write, and Stop/disconnect behavior with no synthetic frame. Content-Type/Accept, credentials and canonical query belong to the qualified pinned transport. The isolated Handler invokes it at most once.
- **Slice 4 Active.** Deliver approved immutable load/snapshot and type-factory composition, deployment policy and protected pins under the existing managed profile, exact Host admission/one-write/Stop and bounded ownership, then product Publish/Start wiring. Apply Size Guard across dependency-bound cuts: configuration path, Host ownership/composition, native deployment wiring, and lifecycle proofs. Keep each cut independently testable. Router and Session base contracts remain generic; legacy remains compatible. Recovery adds no replay. TASK-131, TASK-152 Slice B, and Version Replacement/Rollback remain out of scope.
- **Slice 4 Existing Coverage:** `configurationstore` exact SQLite Load/codec and qualified Recovery tests, `configurationloader` and `runtimeconfig` Snapshot builders and copy/routing tests, `runtime` delivery/start/stop/legacy routing tests, `runtimepilot` pin and managed lifecycle tests, stock `cmd/control-service` WSS/Recovery tests, and accepted isolated HTTP transport and Handler. **Coverage Gap:** detached Handler definitions at each exact boundary, strict combined Builder plus prebind failure, full managed outbound policy/basic/CA reuse guards, real process/Attempt/Handler/session slot accounting, deterministic Stop vs admission/first write, cancellation during DNS/dial/TLS/write/read and no replay after crash/Recovery, and running old Snapshot after Publish. Product Publish gate stays pending functioning integrated paths.
- First incomplete checkpoint: Slice 4 implementation.
- Canonical subject manifest blob: `cb9791ff416424990839e9a36cba5b25fdd21bb9`. Canonical manifest SHA-256: `76842a098b457f4fc1db9fd8f4b3998854f6e8b96f49f8830eb296e357931c62`.

```text
docs/en/adr/0008-http-request-reply-handler.md | full | present | 100644 | aab9cc197b4c9cc50372ceaf5a9074f4c0fddc42
docs/en/adr/README.md | full | present | 100644 | c73fd4af640f09bcb6ad21164d7572335ea8f30a
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 1724d5baf151a89a5951df6e9769611c454e7710
docs/ru/adr/0008-http-request-reply-handler.md | full | present | 100644 | 4b2bd3f52b0ca5a813d9d9400045b9dfee288235
docs/ru/adr/README.md | full | present | 100644 | ee9f235f2bbeb9dea4f4713fc4280d2fa098a8e7
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 26cb602eb1ff7dd844dc295b2893c397b8a0d6b1
docs/tasks/TASK-164-ARCHITECTURE-REPEAT-REVIEW.md | full | present | 100644 | c1e9d75077007eaf6994d0b91351f0224093b6fd
docs/tasks/TASK-164-ARCHITECTURE-REVIEW.md | full | present | 100644 | ad52b13865ac812fdad9eeec6ac37cb8cfd4217d
docs/tasks/TASK-164-ARCHITECTURE-REVISION.md | full | present | 100644 | 7aaf4d4e5073a08382aef96b51e0b77ef6823515
docs/tasks/TASK-164-HTTP-HANDLER.md | full | present | 100644 | f7797801395756c8d413d7951a91b117f756bf1c
docs/tasks/TASK-164-IMPLEMENTATION.md | task-record-v1 | present | 100644 | d6ca2b5233fc080185fdbb6a06dcb683c38b0801
internal/configurationstore/message_handler_codec_compatibility_test.go | full | present | 100644 | 694031174ed73cf977dab6b448c5d0740c1e0b31
internal/configurationstore/operations.go | full | present | 100644 | 344e98bc76f6a1a3dfcc35cac581898800bf8302
internal/configurationstore/version.go | full | present | 100644 | 7931221571fdb435758180d997ade50810a32524
internal/configurationversion/handler.go | full | present | 100644 | eede52dc026a7886a393f1e6bcc64bda04e5d72d
internal/configurationversion/memory_repository.go | full | present | 100644 | ed0c6f4e7d716b33603eee5520f9002b1520788e
internal/configurationversion/message_handler_http.go | full | present | 100644 | c7f73efdb16c8ed894eacb4870ae354398a6dd2a
internal/configurationversion/message_handler_service.go | full | present | 100644 | 2c0cbd3e537f4bbe9c60f4053d88325e26856ec8
internal/configurationversion/message_handlers.go | full | present | 100644 | 75f3ad15a0fb0a830fa2cd3057ac1a5efb7bbc2c
internal/configurationversion/message_handlers_test.go | full | present | 100644 | 430dfa9697d52ef2ce8f022c5852f6deb6daba10
internal/configurationversion/model.go | full | present | 100644 | 908b03dfafc5ff37fc35674b3def07e446383bd8
internal/configurationversion/repository.go | full | present | 100644 | 24279955f72d33e79c598093e73201cd1324d78d
internal/configurationversion/service.go | full | present | 100644 | 5bf023e0c48aeb7fe6ff4f34cc9d74178ca67658
internal/httpoutbound/bounds_test.go | full | present | 100644 | 03ef69acbb544d1c61c3a5bf68bde4e2f46ae4ba
internal/httpoutbound/dns.go | full | present | 100644 | 9c4de6611c7b842c241d388e4ba25f4ed2749219
internal/httpoutbound/exchange.go | full | present | 100644 | 6fa8440fc93e027fd504ba93b4ee33c07d35a50a
internal/httpoutbound/native_test.go | full | present | 100644 | 1f132655a6f2fc624e6b7acfc5759bd787b97a32
internal/httpoutbound/partial_write_test.go | full | present | 100644 | ffa71f14f0558a90575da9a68bbe763de6caf22c
internal/httpoutbound/policy.go | full | present | 100644 | 056da44adfc21b0e8633b348e9bba5ecf6369fba
internal/httpreply/handler.go | full | present | 100644 | 5d67310ca6c5812cf1ba4ff5c3d157b798cbe913
internal/httpreply/handler_test.go | full | present | 100644 | 86cf809c8a3ee44337256a495281a87292caab1f
internal/httpreply/wire.go | full | present | 100644 | bd47dce7eece6abb152a76a08a00325a564e467c
internal/session/http_reply_handler_test.go | full | present | 100644 | f128542fc4bf3e09ffd725bc4fa39d89a84d0773
spec/decisions.md | full | present | 100644 | 0f48ca8e928b9f7740bb7adc84a11f9dd930807c
```

### Slice 4 detached Snapshot cut - 2026-12-15

- Developer added the four-path Exact Load and immutable Snapshot cut. Linked raw Git blob OIDs are `71893f53bcf8715c7e79cd2155c8afc5947dd9e2` (memory configuration source), `ca00a9162ff7a71ab965bf58279f1914a0915cb5` (detached load clone), `0977ab34967f7a8156d149ac1bb16ce4b2e0fae3` (Snapshot model), and `3c2147175c945a37209607ab0f3f6166d946b749` (Builder). Independent early review found no blocking issue in the clone and pair-validation code. Final integrated Review is pending.
- Native Windows scoped command `go test -mod=readonly -p=1 -count=1 ./internal/configurationloader ./internal/configurationloadsource ./internal/runtimeconfigload ./internal/runtimeconfig ./internal/runtime`: loader, memory source and Builder packages passed; runtimeconfigload has no tests. Runtime failed its exhaustive Snapshot field support matrix because the new field needs an explicit composition support decision. Developer notified. No failed test changed, skipped or accepted. Targeted proof and full Runtime checks after composition remain pending.
- First incomplete checkpoint: implement and verify Slice 4 Host composition and deployment cuts, keeping product Publish gated until the integrated path is ready.
- Canonical subject manifest blob: `90097fa15ebaa5eec936d794e81b7fd42c29eb74`. Canonical manifest SHA-256: `a04fdcdeceed557521bf00bf873b012fde7581f951825182bc28f40928e34633`.

```text
docs/en/adr/0008-http-request-reply-handler.md | full | present | 100644 | aab9cc197b4c9cc50372ceaf5a9074f4c0fddc42
docs/en/adr/README.md | full | present | 100644 | c73fd4af640f09bcb6ad21164d7572335ea8f30a
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 1724d5baf151a89a5951df6e9769611c454e7710
docs/ru/adr/0008-http-request-reply-handler.md | full | present | 100644 | 4b2bd3f52b0ca5a813d9d9400045b9dfee288235
docs/ru/adr/README.md | full | present | 100644 | ee9f235f2bbeb9dea4f4713fc4280d2fa098a8e7
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 26cb602eb1ff7dd844dc295b2893c397b8a0d6b1
docs/tasks/TASK-164-ARCHITECTURE-REPEAT-REVIEW.md | full | present | 100644 | c1e9d75077007eaf6994d0b91351f0224093b6fd
docs/tasks/TASK-164-ARCHITECTURE-REVIEW.md | full | present | 100644 | ad52b13865ac812fdad9eeec6ac37cb8cfd4217d
docs/tasks/TASK-164-ARCHITECTURE-REVISION.md | full | present | 100644 | 7aaf4d4e5073a08382aef96b51e0b77ef6823515
docs/tasks/TASK-164-HTTP-HANDLER.md | full | present | 100644 | f7797801395756c8d413d7951a91b117f756bf1c
docs/tasks/TASK-164-IMPLEMENTATION.md | task-record-v1 | present | 100644 | d6ca2b5233fc080185fdbb6a06dcb683c38b0801
internal/configurationloadsource/source.go | full | present | 100644 | 71893f53bcf8715c7e79cd2155c8afc5947dd9e2
internal/configurationstore/message_handler_codec_compatibility_test.go | full | present | 100644 | 694031174ed73cf977dab6b448c5d0740c1e0b31
internal/configurationstore/operations.go | full | present | 100644 | 344e98bc76f6a1a3dfcc35cac581898800bf8302
internal/configurationstore/version.go | full | present | 100644 | 7931221571fdb435758180d997ade50810a32524
internal/configurationversion/handler.go | full | present | 100644 | eede52dc026a7886a393f1e6bcc64bda04e5d72d
internal/configurationversion/memory_repository.go | full | present | 100644 | ed0c6f4e7d716b33603eee5520f9002b1520788e
internal/configurationversion/message_handler_http.go | full | present | 100644 | c7f73efdb16c8ed894eacb4870ae354398a6dd2a
internal/configurationversion/message_handler_service.go | full | present | 100644 | 2c0cbd3e537f4bbe9c60f4053d88325e26856ec8
internal/configurationversion/message_handlers.go | full | present | 100644 | 75f3ad15a0fb0a830fa2cd3057ac1a5efb7bbc2c
internal/configurationversion/message_handlers_test.go | full | present | 100644 | 430dfa9697d52ef2ce8f022c5852f6deb6daba10
internal/configurationversion/model.go | full | present | 100644 | 908b03dfafc5ff37fc35674b3def07e446383bd8
internal/configurationversion/repository.go | full | present | 100644 | 24279955f72d33e79c598093e73201cd1324d78d
internal/configurationversion/service.go | full | present | 100644 | 5bf023e0c48aeb7fe6ff4f34cc9d74178ca67658
internal/httpoutbound/bounds_test.go | full | present | 100644 | 03ef69acbb544d1c61c3a5bf68bde4e2f46ae4ba
internal/httpoutbound/dns.go | full | present | 100644 | 9c4de6611c7b842c241d388e4ba25f4ed2749219
internal/httpoutbound/exchange.go | full | present | 100644 | 6fa8440fc93e027fd504ba93b4ee33c07d35a50a
internal/httpoutbound/native_test.go | full | present | 100644 | 1f132655a6f2fc624e6b7acfc5759bd787b97a32
internal/httpoutbound/partial_write_test.go | full | present | 100644 | ffa71f14f0558a90575da9a68bbe763de6caf22c
internal/httpoutbound/policy.go | full | present | 100644 | 056da44adfc21b0e8633b348e9bba5ecf6369fba
internal/httpreply/handler.go | full | present | 100644 | 5d67310ca6c5812cf1ba4ff5c3d157b798cbe913
internal/httpreply/handler_test.go | full | present | 100644 | 86cf809c8a3ee44337256a495281a87292caab1f
internal/httpreply/wire.go | full | present | 100644 | bd47dce7eece6abb152a76a08a00325a564e467c
internal/runtimeconfig/builder.go | full | present | 100644 | 3c2147175c945a37209607ab0f3f6166d946b749
internal/runtimeconfig/model.go | full | present | 100644 | 0977ab34967f7a8156d149ac1bb16ce4b2e0fae3
internal/runtimeconfigload/clone.go | full | present | 100644 | ca00a9162ff7a71ab965bf58279f1914a0915cb5
internal/session/http_reply_handler_test.go | full | present | 100644 | f128542fc4bf3e09ffd725bc4fa39d89a84d0773
spec/decisions.md | full | present | 100644 | 0f48ca8e928b9f7740bb7adc84a11f9dd930807c
```

### Slice 4 host verification and deployment wiring - 2026-12-15

- Same executor performed the implementation and these technical checks. Independent Tester and Reviewer are not available in this session. This entry records commands and results only. It is not an independent verdict, Coordinator Acceptance, or commit authorization.
- The Host cut is exercised by `internal/runtime/outbound_test.go`: closed admission, one first-write authorization, handler/attempt/process quotas, Stop winning before the write, a granted write followed by closed admission, 200 concurrent admission/Stop iterations without deadlock, detached Handler definitions, preserved preflight errors, legacy routing when no definitions exist, and Start remaining not Running when preflight fails.
- The Router resolves a registered non-legacy reference and still rejects a missing reference. Legacy Echo composition is unchanged for a Snapshot without Handler definitions.
- Each Prepare reloads document `schema=uwp.outbound-policy`, `version=1` through the existing deployment pin. The document carries the numeric DNS peer, denied prefixes, trust-profile certificate refs, and grants. CA material and Basic JSON are pinned before any exchange admission. Inbound TLS, API-key, JWT, and the policy reference cannot be reused as an outbound credential or CA reference. Duplicate JSON keys are rejected. A rejected policy classifies as `policy_rejected` without endpoint or secret text.
- `UWP_RUNTIME_OUTBOUND_POLICY` names that policy reference, and Runtime dependencies own the process limiter. With no policy reference, an HTTP Snapshot fails closed before Running while legacy Echo still starts. Publish of a validated Handler pair no longer waits for a later slice and performs no DNS or HTTP. The operator publish response checked here does not echo the URL, query, or secret reference.
- `go test -mod=readonly -count=1 -timeout 180s ./internal/runtime ./internal/runtimepilot ./internal/configurationversion ./internal/router ./internal/runtimeconfig ./cmd/control-service` passed every package except the router tests that still expected every non-legacy reference to stay unresolved. `cmd/control-service` passed in 22.796s on this Router behavior. After those expectations were aligned, `go test -mod=readonly -count=1 -timeout 90s ./internal/router ./internal/runtime ./internal/runtimepilot ./internal/configurationversion` passed. `go vet -mod=readonly` on those packages and `./cmd/control-service` passed.
- Not executed in this session: a native socket race of Stop against the first HTTP byte, crash then Recovery then explicit Start against an external HTTP counter, and qualified WSL2/ext4. The recorded Windows limitation on a positive pure-IPv6 case remains in force. Slice 5 and Slice 6 are not started.
- First incomplete checkpoint: independent Review of the Slice 4 subject. Slices 1-3 were not re-accepted. `task-record-v1` remains `d6ca2b5233fc080185fdbb6a06dcb683c38b0801`.

```text
cmd/control-service/runtime_secrets.go | full | present | 100644 | 6bf6d989b98f54cf3d20e19df0f39512df210f46
internal/configurationversion/message_handlers_test.go | full | present | 100644 | a6257ecd6695c021a8e32817f646e892e2c92b4d
internal/configurationversion/service.go | full | present | 100644 | 410ddbfde16db1c1c0bae82848a093f01380a330
internal/router/router.go | full | present | 100644 | d42a0897b757b4950e205acbb37a2dd47ce1f161
internal/router/router_test.go | full | present | 100644 | a002fedcdfdcdbf68eed8d5983ef59dbf951c48d
internal/runtime/bootstrap.go | full | present | 100644 | fb2e6fc0151003ee0e908c9784d440bbd5e7426e
internal/runtime/configuration_validation_test.go | full | present | 100644 | 8f9c84b8df10ec8836729747e79eaaaec9be36b7
internal/runtime/host.go | full | present | 100644 | d7bb40b8d38fa4b18b17ddaefec34daf8ae59515
internal/runtime/outbound.go | full | present | 100644 | 428ca2cecd9da444e24765fb650450ecb97227bb
internal/runtime/outbound_test.go | full | present | 100644 | bb603beb167a9cfd71eea8755da0709d5bd2075b
internal/runtimepilot/lifecycle.go | full | present | 100644 | fa207d10ff12744c80f1d835c3f63fc2186837a1
internal/runtimepilot/outbound.go | full | present | 100644 | c8e408aa7961393b2b51fdcdb85998205b5c17eb
internal/runtimepilot/outbound_policy.go | full | present | 100644 | 97719029f314e05abb9bb4770011071112d81e2e
internal/runtimepilot/outbound_test.go | full | present | 100644 | 7e94a8c9ceae111dd57482385b01fe31750e6568
```


### Slice 4 Coordinator acceptance and Slice 5 intake - 2026-12-29

- **Slice 4 Accepted.** Owner authorized acceptance and preparation of Slice 5 following independent review and separately reproduced tests. The complete exact 53-path canonical subject is ae13a4e7409bcfe1aa943fc70a46cde2c55b2b63 (SHA-256 f1db2950250a51b2ed680ee18136f52043bb876ba9232258c2b819c63de117f9). Prior 50-path implementation subject 8cf503c8f17e10a2e420db6fc725b5c8dd800845 is unchanged. The independent Grok Build review withdrew the disputed AR-04 private IPv4 finding after the actual Go predicate and native tests contradicted it. A fresh, stateless Grok Build reviewer independently examined the three new test-only paths on the exact final subject, without prior report context: APPROVED, zero findings, all four scenario assessments supported.
- **Independent verification:** scoped Windows and qualified WSL2/ext4 test, vet and build checks on Go 1.26.5, scoped Linux race, and separate controlled local native proof tests. internal/runtime/outbound_stop_wire_test.go proves real TLS first application byte versus Stop with both ordered outcomes: Win focus 3.036s, repeat10 7.946s, WSL focus 0.532s, race repeat5 3.720s, Windows native after transfer 3.476s/vet. internal/runtimepilot/outbound_wss_test.go proves authenticated WSS through actual HTTPS fixed GET, invalid message with not_sent, policy denied before Running, typed response and no second request: Win focus 0.790s, repeat10 4.566s, WSL focus 0.262s, race repeat5 2.339s, Windows native 0.700s/vet. cmd/control-service/runtime_outbound_recovery_test.go proves stock qualified v4 service after first POST is received and response held, only the owned child killed, old WSS closes, exact historical verified_release and no current listener; historical Start idempotent and no replay, explicit same Instance new Attempt and second unique POST, Stop, total exactly two observed requests. Win focus 7.509s, repeat3 26.529s/vet; WSL ext4 repeat3 14.889s/race harness 5.429s/vet, separately built child normal non-race; Windows native after transfer 8.512s/vet. No test was skipped in these successful reported runs. These are bounded scenario observations, not a guarantee of exactly-once delivery. Prior Windows positive pure-IPv6 limitation remains; no stock UI E2E or Slice 6 acceptance claim.
- **Integrity:** all 53 raw paths and the six protected TASK-141 files verified; HEAD, local main and local origin/main baseline 8d40f19bda7d258d364e4c7b8f78721c7a908ca4, index empty. Canonical task-record-v1 projection unchanged (d6ca2b5233fc080185fdbb6a06dcb683c38b0801), this entry is append-only. No commit, push or publication.
- **Slice 5 intake:** Studio/Dashboard AR-05 authoring/copy/remove/rebind on existing exact API, safe summaries EN/RU; first prepare bounded authoring and safe read-only projection separately. No Handler scope expansion, new design or Slice 6 execution. First incomplete checkpoint: Slice 5 implementation.

```text
cmd/control-service/runtime_outbound_recovery_test.go | full | present | 100644 | b9db0f0d4f29565d2673424f65bf8d406e93e4aa
cmd/control-service/runtime_secrets.go | full | present | 100644 | 6bf6d989b98f54cf3d20e19df0f39512df210f46
docs/en/adr/0008-http-request-reply-handler.md | full | present | 100644 | aab9cc197b4c9cc50372ceaf5a9074f4c0fddc42
docs/en/adr/README.md | full | present | 100644 | c73fd4af640f09bcb6ad21164d7572335ea8f30a
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | 1724d5baf151a89a5951df6e9769611c454e7710
docs/ru/adr/0008-http-request-reply-handler.md | full | present | 100644 | 4b2bd3f52b0ca5a813d9d9400045b9dfee288235
docs/ru/adr/README.md | full | present | 100644 | ee9f235f2bbeb9dea4f4713fc4280d2fa098a8e7
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | 26cb602eb1ff7dd844dc295b2893c397b8a0d6b1
docs/tasks/TASK-164-ARCHITECTURE-REPEAT-REVIEW.md | full | present | 100644 | c1e9d75077007eaf6994d0b91351f0224093b6fd
docs/tasks/TASK-164-ARCHITECTURE-REVIEW.md | full | present | 100644 | ad52b13865ac812fdad9eeec6ac37cb8cfd4217d
docs/tasks/TASK-164-ARCHITECTURE-REVISION.md | full | present | 100644 | 7aaf4d4e5073a08382aef96b51e0b77ef6823515
docs/tasks/TASK-164-HTTP-HANDLER.md | full | present | 100644 | f7797801395756c8d413d7951a91b117f756bf1c
docs/tasks/TASK-164-IMPLEMENTATION.md | task-record-v1 | present | 100644 | d6ca2b5233fc080185fdbb6a06dcb683c38b0801
internal/configurationloadsource/source.go | full | present | 100644 | 71893f53bcf8715c7e79cd2155c8afc5947dd9e2
internal/configurationstore/message_handler_codec_compatibility_test.go | full | present | 100644 | 694031174ed73cf977dab6b448c5d0740c1e0b31
internal/configurationstore/operations.go | full | present | 100644 | 344e98bc76f6a1a3dfcc35cac581898800bf8302
internal/configurationstore/version.go | full | present | 100644 | 7931221571fdb435758180d997ade50810a32524
internal/configurationversion/handler.go | full | present | 100644 | eede52dc026a7886a393f1e6bcc64bda04e5d72d
internal/configurationversion/memory_repository.go | full | present | 100644 | ed0c6f4e7d716b33603eee5520f9002b1520788e
internal/configurationversion/message_handler_http.go | full | present | 100644 | c7f73efdb16c8ed894eacb4870ae354398a6dd2a
internal/configurationversion/message_handler_service.go | full | present | 100644 | 2c0cbd3e537f4bbe9c60f4053d88325e26856ec8
internal/configurationversion/message_handlers.go | full | present | 100644 | 75f3ad15a0fb0a830fa2cd3057ac1a5efb7bbc2c
internal/configurationversion/message_handlers_test.go | full | present | 100644 | a6257ecd6695c021a8e32817f646e892e2c92b4d
internal/configurationversion/model.go | full | present | 100644 | 908b03dfafc5ff37fc35674b3def07e446383bd8
internal/configurationversion/repository.go | full | present | 100644 | 24279955f72d33e79c598093e73201cd1324d78d
internal/configurationversion/service.go | full | present | 100644 | 410ddbfde16db1c1c0bae82848a093f01380a330
internal/httpoutbound/bounds_test.go | full | present | 100644 | 03ef69acbb544d1c61c3a5bf68bde4e2f46ae4ba
internal/httpoutbound/dns.go | full | present | 100644 | 9c4de6611c7b842c241d388e4ba25f4ed2749219
internal/httpoutbound/exchange.go | full | present | 100644 | 6fa8440fc93e027fd504ba93b4ee33c07d35a50a
internal/httpoutbound/native_test.go | full | present | 100644 | 1f132655a6f2fc624e6b7acfc5759bd787b97a32
internal/httpoutbound/partial_write_test.go | full | present | 100644 | ffa71f14f0558a90575da9a68bbe763de6caf22c
internal/httpoutbound/policy.go | full | present | 100644 | 056da44adfc21b0e8633b348e9bba5ecf6369fba
internal/httpreply/handler.go | full | present | 100644 | 5d67310ca6c5812cf1ba4ff5c3d157b798cbe913
internal/httpreply/handler_test.go | full | present | 100644 | 86cf809c8a3ee44337256a495281a87292caab1f
internal/httpreply/wire.go | full | present | 100644 | bd47dce7eece6abb152a76a08a00325a564e467c
internal/router/router.go | full | present | 100644 | d42a0897b757b4950e205acbb37a2dd47ce1f161
internal/router/router_test.go | full | present | 100644 | a002fedcdfdcdbf68eed8d5983ef59dbf951c48d
internal/runtime/bootstrap.go | full | present | 100644 | fb2e6fc0151003ee0e908c9784d440bbd5e7426e
internal/runtime/configuration_validation_test.go | full | present | 100644 | 8f9c84b8df10ec8836729747e79eaaaec9be36b7
internal/runtime/host.go | full | present | 100644 | d7bb40b8d38fa4b18b17ddaefec34daf8ae59515
internal/runtime/outbound.go | full | present | 100644 | 428ca2cecd9da444e24765fb650450ecb97227bb
internal/runtime/outbound_stop_wire_test.go | full | present | 100644 | 730f6adef5c6f699743b0024ca11a65256cd099e
internal/runtime/outbound_test.go | full | present | 100644 | bb603beb167a9cfd71eea8755da0709d5bd2075b
internal/runtimeconfig/builder.go | full | present | 100644 | 3c2147175c945a37209607ab0f3f6166d946b749
internal/runtimeconfig/model.go | full | present | 100644 | 0977ab34967f7a8156d149ac1bb16ce4b2e0fae3
internal/runtimeconfigload/clone.go | full | present | 100644 | ca00a9162ff7a71ab965bf58279f1914a0915cb5
internal/runtimepilot/lifecycle.go | full | present | 100644 | fa207d10ff12744c80f1d835c3f63fc2186837a1
internal/runtimepilot/outbound.go | full | present | 100644 | c8e408aa7961393b2b51fdcdb85998205b5c17eb
internal/runtimepilot/outbound_policy.go | full | present | 100644 | 97719029f314e05abb9bb4770011071112d81e2e
internal/runtimepilot/outbound_test.go | full | present | 100644 | 7e94a8c9ceae111dd57482385b01fe31750e6568
internal/runtimepilot/outbound_wss_test.go | full | present | 100644 | c87692cceeb24d3097644bacb2d00be5b5bb855e
internal/session/http_reply_handler_test.go | full | present | 100644 | f128542fc4bf3e09ffd725bc4fa39d89a84d0773
spec/decisions.md | full | present | 100644 | 0f48ca8e928b9f7740bb7adc84a11f9dd930807c
```

### Slice 5 Coordinator acceptance and Slice 6 intake - 2026-12-29

- **Slice 5 Accepted.** Owner explicitly authorized acceptance and preparation of Slice 6 on 2026-12-29 at 12:01 EKB after discussing the stock end-to-end verification plan. Exact canonical 70-path subject fb9287819abc1f5938bd958c0a2a3359a81d751b, SHA-256 dd9b3aae1de9fd4dab4da2eaa5701eb56f3696827beec06f28c6f4a65419ceac. The 73 raw pins (including three unchanged context files) and six protected TASK-141 files matched before acceptance. The independent Grok UI review approved with one minor translation label, subsequently corrected. Independent test-adequacy review found three missing proofs (no-store, safe copy-201, full clone and archive/copy ordering); the final independent delta review on the exact subject APPROVED with zero findings, all three requirements closed. No product behavior changes after the prior 69-path subject 61cb20d6; one supplemental test.
- **Tester evidence:** actual stock Chrome Studio editing and immutable preview/copy with exact request/response, no extra runtime/publish writes, English/Russian, original Published/Archived source unchanged. Windows repeat2 45.223s, qualified WSL2/ext4 Chromium repeat3 60.055s, native after transfer 17.015s; 357/357 Node tests on both platforms and scoped Go Studio/ControlService/vet PASS. Supplemental copy proof: Windows repeat10 2.672s and configurationversion/operatorsecurity/vet PASS; WSL focused/race repeat5 2.077s and configurationversion/operatorsecurity/vet PASS; Windows native after transfer 1.903s/vet PASS. Synthetic cross-scope copies rejected, full declaration copy both race orders, no-store and safe response 201 asserted. These are scoped tests, not the final prospective-tree CI or whole-product release gate.
- **Integrity:** HEAD/main/origin-main 8d40f19bda7d258d364e4c7b8f78721c7a908ca4, index empty, 70 changed paths. Frozen task-record-v1 projection d6ca2b5233fc080185fdbb6a06dcb683c38b0801 unchanged by this append. No commit/push/publication.
- **Slice 6 intake:** actual stock service end-to-end with independent WSS client, synthetic local HTTPS upstream and independent received-request counter. GET and POST text/binary, Basic/none, unavailable/failed response and unknown outcomes, Stop/Recovery with no replay; verify Windows and qualified WSL2/ext4 and actual Chrome workflow, final prospective-tree CI, independent review and Owner acceptance. First bounded E1a: stock control-service API, explicit configuration/publish/start, authenticated WSS GET and independent upstream counter, explicit Stop. Browser workflow follows separately (E1b); no production changes in E1a. First incomplete checkpoint: Slice 6 E1a implementation.

### Slice 6 Coordinator and Owner acceptance - 2026-12-29

- **Slice 6 Accepted; TASK-164 implementation accepted at Commit Gate.** Owner explicitly approved accepting and preparing the commit after the verified manual GET and both POST checks. Accepted exact R5 canonical 83-path subject `597e534e6ce1bd004e4d4ab5f0f4db8c8191841f`, SHA-256 `b3bf1a95c091b90873eef61f339c752cf262d89645648e92777fc9514a79aae2`; 85 raw pins manifest `662020be23a1ac28e7df5237508a02999afbdea36b7ccbef928a4c4c091c3d0d`, full prospective 770 raw files manifest `7c75aad8e4955935832c2e01acfa266f08c02435d592382dc6726f5700868e8d` before this evidence-only append. HEAD `8d40f19bda7d258d364e4c7b8f78721c7a908ca4`, branch `codex/task-164-http-handler`, 83 changed paths, index empty. All 83 canonical objects, 85 raw pins and 770 prospective-tree hashes verified, six protected separate TASK-141 files/status unchanged. This append preserves the frozen task-record-v1 projection `d6ca2b5233fc080185fdbb6a06dcb683c38b0801` and R5 canonical subject. Accepted predecessor Slice 5 subject `fb9287819abc1f5938bd958c0a2a3359a81d751b` and prior reports are retained as historical boundaries.
- **External functional proof / AR-01–AR-05:** prior accepted Slices 1–5 prove coupled authoring/codec/copy/old-reader and protected projection, bounded deployment grant/DNS/peer/TLS/private policy/proxy/redirect/cancellation, strict Handler and typed reply, exact Host admission/Stop/recovery and EN/RU Studio/immutable source projection. Slice 6 stock service independent WSS client and independently counted owned synthetic HTTPS upstream prove GET Basic, POST none text/binary, unavailable/failed and unknown outcomes, pre-write not_sent, actual Stop/Recovery and no implicit replay. R3 additional same-live-Runtime WSS disconnect/reconnect proof independently observed first complete POST, held response, client closes WSS, normal response Write attempt after release, same exact live instance/attempt/version, explicit distinct second POST and exact second typed reply, counts1 then2 and no extra through Stop/shutdown. No assertion of external business completion or exactly-once delivery. R3 scoped closure review approved zero remaining findings after correcting medium test-signal false success; prior low environmental closed-port classification observation retained as OS variance, not a deterministic failure code. Grok Build was Owner-selected, same model family authored a majority of seven Slice 6 test files; reviewer sessions isolated and local coordinator adjudication independent of those sessions. Do not represent this as independent cross-family or a new full production code review. Earlier accepted implementation review subjects remain evidence. R3 local acceptance-prepared evidence SHA-256 `15ccad9641ce1897265642a5ab619e9bc5b05b1eeb81826858185a224da9ccd3`; R3 scoped closure verdict SHA-256 `f383b16a40a936da4bffed94de8367c6659eadd478dcad443fb22123b48c1840`.
- **Visual follow-up:** Owner raised twelve observations on actual manual stand. R4 transferred ten UI/test files after exact Windows/Linux full gates; R5 transferred five existing UI/test paths for compact empty status and Managed Runtime. No change to outbound protocol, authority, API, lifecycle, request and persistence semantics or read-only Source Preview. R5 primary state/version/address/protocol, blocked/error/last-command/recovery facts remain visible; technical attempt/history IDs in keyboard-accessible native Details, expansion persists on Refresh. Blank list status 52.48 to 14.69px; browser 767px/RU stopped Runtime 653.5 to 254.7px, running 653.5 to 342.9px. R4 full Windows build/test/vet, Linux full build/test/vet/race, Node357/357 both and Chrome layout112/112 passed. Windows test log SHA-256 `2765fd3e130d6fc99c8e8b05d273f365b11f5802745488a54a1523443875824e`, Linux full `49c6d4941aae8c2fb5b3433d64ac333940e0ef54b390bf85faa489e7a694bf17`, Linux race `7d2effc27b052b25fa99108b6fffff29355e50ad25b30568c388b9562cbdaa84`. R4 full known skips identical R3 (Windows3/Linux14 platform, native-IPv6 and cross-binary helpers). Exact R5 bounded delta gate Windows/Linux build, Go embedded UI/operator, five real ManagedRuntimeExternalWSS/Studio browser tests including independent stock GET/POST, Node357/357 both passed; gap browser32/32 and Runtime16/16 both before/after, actual keyboard/focus, no extra requests, visible real errors, critical blocked/recovery/last-command visibility separate synthetic test. Exact R5 bounded final evidence SHA-256 `9f73499492d27ec712c9f82f7c238547da895abe7e3e588dc40e090a13cdf651`. R5 is not a new whole-project race/CI run; R4 full local proof retained as baseline and exact R5 UI-only delta separately verified. Actual prospective GitHub Actions CI and publication are not executed or claimed; final release/publication gate remains pending. Earlier documented platform/old-reader limitations remain; no new model calls for R4/R5.
- **Owner manual acceptance:** on exact R4 stand, GET positive HTTP200 decoded quantity7, independent synthetic GET count0→1, POST0. Initial failed attempt was actual stopped Runtime/no WSS listener, Start resolved; no product failure attributed. Owner requested additional exact R5 POST manual proof. Fresh isolated owned stand prefilled, published and started POST version2, no external traffic; Owner clicked POST and POST-loss. Durable log confirms POST PASS completed HTTP200 decoded `accepted:manual-post-01`, operation unknown, count0→1; POST-loss PASS failed transport_error/unknown, absent public HTTP object/status, count1→2. Final counters GET0/POST2/Other0, no implicit replay. Owner reported successful checks. Manual evidence SHA-256 `3eed91dee45cac4b5345f13a13059d06bb5ba2f8aef200f6bb23872ad793904f`, durable fixture log SHA-256 `42f800fdd080100c96bf8f3dde98de0be9de5c8ed04e11defa9a61425f180108`. Both owned R5 processes stopped gracefully and five test listener ports closed, prior test stands expired, no real external access. R5 manual POST and previous R4 manual GET plus exact automated R5 GET/POST evidence satisfy the Owner-directed acceptance; no further product scope authorized.
- **STOP at Commit Gate:** prepare exact canonical 83-path commit set with only this append changing the accepted raw evidence-document hash. No stage, commit, push, publication, 1C pilot or reopening of deferred work without separate Owner approval. Prepare prospective Git object hashes including Git EOL normalization; subsequent CI/release checks remain separate. This evidence entry is append-only; do not reinterpret historical Status/Ordered slice gate text as newer than this checkpoint.
