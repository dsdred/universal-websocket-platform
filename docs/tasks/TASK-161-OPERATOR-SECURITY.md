# TASK-161 — Operator Security

## Status

In Progress. Latest evidence is in the matching Recovery Evidence Envelope.

## Task Contract

Mode: Implementation. Owner approved option A and the two internal stages.
Baseline a2849c9efbbc9b73898e7cc7a605ab9e30797d54 (TASK-160 / PR #173 / P10).
Branch codex/task-161-operator-security in a dedicated worktree.

Deliverable: one configured administrator plus native server sessions protects
all Control Service management endpoints before handler dispatch. The authorized
operator migrates the existing database, signs in, publishes a version, signs
out and signs in again after restart without losing history.

Sources: AGENT, PROCESS-001 and PROCESS-002, ADR-0001/0002/0006, ARCH-004 and
ARCH-005, TASK-159/160, Owner architecture decision. ADR-0007 records the approved
security profile. Control Plane identity remains independent of Runtime identity.

Size Guard: the predicted file and line thresholds are exceeded. This is one
deployable access boundary. Storage and bootstrap alone do not safely deliver
Operator Security. Two separately verifiable internal stages are approved:
foundation (verifier, v2 migration, CLI, session and policy) and integration
(HTTP, browser, profiles and proof). One final review covers the combined subject.

Roles: Coordinator for intake and closure, Architect for confirmation,
Developer for implementation, Tester for verification, Documentation for
synchronization, independent Reviewer for security and final checks.
No Commit Gate or publication action without the exact subsequent command.

Out of scope: API tokens, RBAC, delegated identity, WebAuthn, MFA, own HTTPS
listener, Runtime management and recovery, HTTP Handler, general UI work,
TASK-131 and TASK-152 Slice B. Next candidate: managed Runtime, Not Activated.

## Existing Coverage Report

Baseline routes are tested through Control handlers, configurationstore and
the real TASK-160 process. Existing Go tests cover SQLite locking, failure,
history and ETag. Node tests cover Studio/Dashboard actions and state. No
operator authentication, browser security policy, SQLite v2 migration, expiry,
or native HTTPS proxy proof exists at baseline. Add targeted access and
lifecycle scenarios, migration/rollback, native Windows and Linux test/race,
Go vet, Node, browser smoke and an independent review on the final manifest.

## Recovery Evidence Envelope

### Verification, Review161 and Coordinator Acceptance — 2026-12-11

- Target: TASK-161, branch codex/task-161-operator-security, baseline HEAD
  a2849c9efbbc9b73898e7cc7a605ab9e30797d54 (TASK-160, PR #173, P10).
- Accepted canonical subject: 86ee8d7bb5be3e3b3649a2f23c3797681cec2ecf
  (Git object format sha1, 38 paths, ordered rows below). The task record uses
  task-record-v1. This envelope entry does not change the projected subject.
- Windows native PASS (Go 1.26.5 windows/amd64). CGO-disabled service build,
  full Go suite, go vet, native Go race suite with LLVM-MinGW and Node 276/276.
  Chrome 158.0.8127.36 PASS. Login, EN/RU and theme, Studio Create → Publish,
  Dashboard, and literal rendering of markup in a Workspace name. Rotated
  CSRF stopped a write, and an explicit retry after refresh succeeded with
  no automatic replay. A 401 preserved unsaved Studio input across reauth.
  Cross-tab Logout cleared protected UI and history navigation returned to Login.
- Linux native PASS (Ubuntu WSL2 kernel 6.6.87.2, Go 1.26.5 linux/amd64,
  uid 65534). Source, SQLite databases and TMPDIR were on distro ext4 under
  /var/lib/uwp161.ywuZqx. Native CGO-disabled build, full Go suite, vet, native
  race and Node 276/276 passed. Source SHA-256 verified before and after.
- Real binary E2E PASS on Windows and Linux. The stock TASK-160 binary created
  SQLite v1 and published two versions. Non-terminal setup was refused and a
  mismatch in the actual terminal left the original bytes intact. Offline
  operator init migrated v1 → v2. An exact SQLite domain-table comparison
  preserved rows, counters, revisions, timestamps and all DSL payload bytes.
  Repeat init and the old binary were refused after migration. The existing
  Configuration accepted a new Draft and Publish. Logout revoked the captured
  session. Graceful restart required a new Login and preserved exact history.
  Real offline reset did not change domain rows. Old password was rejected and
  the new >64-character passphrase worked. Neither terminal echoed passwords.
  Patched or migrated databases were disposable acceptance fixtures.
- Route matrix PASS on both platforms. All 19 actual registered Control API
  method/path pairs returned JSON 401 without auth, and every unsafe route
  returned JSON 403 without CSRF. Before/after domain reads agreed. Each route
  then returned its expected domain result after authentication. A stale
  If-Match returned 412, and the fresh ETag allowed the update (TASK-159).
  Separate gate tests cover future-route default deny, exact method/path
  exceptions, escaped forms, router normalization, Host and Origin checks,
  ignored forwarded headers, pre-login challenge replay, fixation, idle and
  absolute expiry, cleanup, rate and concurrency limits, cookie attributes
  and the fixed post-login redirect. Protected pages require sign-in.
- Real same-host TLS reverse proxy PASS inside the native binary integration
  test on both platforms, including HTTPS Login, authenticated reads, Logout,
  and Secure __Host- cookies. Both configurations bind to loopback. Health
  reports only Control Service availability.
- Browser hardening. Default-deny CSP with same-origin resources, framing
  blocked, no sniffing and no-store. Login uses same-origin Referrer-Policy
  for native form POST and other responses use no-referrer. Existing name,
  description and error paths render data as text. Native Go and Node
  regressions cover TASK-153–160 flows, including Draft discovery and
  recovery, version history, metadata/ETag and persistence.
- Credentials and sessions. Argon2id v19, 19 MiB, t=2 and p=1, random
  16-byte salt, 32-byte verifier, minimum 15 Unicode code points and maximum
  1024 UTF-8 bytes. Sequential benchmarks on Intel Core Ultra 7 255H
  showed 20.44–25.01 ms/op on Windows and 22.19–23.94 ms/op on Linux,
  approximately 19.0 MiB allocated per operation. Login admits at most two
  simultaneous Argon2id checks and replenishes a five-attempt bucket once
  per three seconds. Opaque 256-bit sessions expire after 30 minutes idle
  or eight hours absolute. Up to 128 sessions and 128 pre-login challenges.
  Fixed security-event logs and native tests checked for credential, CSRF and
  session secret leakage.
- Independent Review161: Approved for the same exact 38-path subject, with no
  open findings within the pilot scope. Closed findings covered pre-login
  challenge saturation, asset allowlist, reauth state and stale CSRF, explicit
  logout across browser history, Studio create/publish recovery, raw EOL,
  the browser Login Origin and localized login recovery. Reviewer independently
  reproduced the manifest and six TASK-141 hashes.
- Scope audit: Required 38, Questionable 0, Removable 0. Repository changes
  comprise the two approved implementation stages, verification sources and
  synchronized ADR, Quick Start, README, roadmap, task and state records. The
  protected original worktree is separate. All 10,687 unchanged lines in
  tracked modified files preserve original terminators. Diff whitespace check
  with cr-at-eol and empty index check passed.
- Coordinator decision: Accepted. Verification, Independent Review, scope
  and documentation synchronization all refer to the accepted subject above.
  The supported profiles and limits are in ADR-0007. The trust boundary is the
  host and same-host TLS proxy. Chromium was the exercised browser engine.
  In-flight operations already authorized may complete during Logout.
- First incomplete checkpoint: Commit Gate. No stage, commit, push, PR,
  merge or publication. Managed Runtime remains Not Activated.

Evidence logs under C:/Users/dsdred/AppData/Local/Temp (SHA-256):

~~~text
uwp161-windows-native.log      0b2bd07bad18368890a0b0da5f644469dfe22c0e16f4f86cce197cae17ff4aa4
uwp161-windows-extended.log    0a5bd2d5dfd2c4f3c5814d9df8666d109697969f349ac3ea21610b2e0823d2c3
uwp161-native-ext4.log         a5c46cb28ff3f6381ef37211eb818e99ddffe2bba485a8043063d442c43eef52
uwp161-exact-win-go.log        05d6f6f8b5b721fe4db82c5c6922e7d113a2c4732ebfc0a32575ccede8328383
uwp161-exact-win-race.log      6f77488cda4446f4888c5f1101011fbe0da6d4635e8960ad7addbb91ee0e0c0b
uwp161-exact-win-node.log      26d172f35671587949bd942642927cf0b4ae980f66352a20bfdfabd03c25029b
uwp161-serial-win-bench.log    5be05a004d32cc113d0e9ff7e2fd4d40567bf01df3be4aa8b7e9f492faaa31d6
uwp161-serial-linux-bench.log  4c903c505e9e11865b84bdc3622b3681eadbb8ec4a9e7971e1c60e803ee52115
~~~

TASK-141 original worktree SHA-256 (before and after identical):

~~~text
.ai/PROJECT_CONTEXT.md                      e697f58d98c0c6f7504385f55ce5a0db61c38a4c1f66813cd83935e8d8a60a72
docs/en/roadmap/MASTER_PLAN.md               2146ac5a1bd74242c6d5200edafdae2382a349145e1c1d2425fd6434b2912840
docs/ru/roadmap/MASTER_PLAN.md               88adfac4200e6787c4d93ae912b56d44d64ab1de46697eb9920551068b9ea9d0
docs/tasks/README.md                        db22b2e5e0c9a40ef6b634f37c3c50f4aaaef992e73e83ed6699e397cab178f4
docs/tasks/TASK-141-CONTROL-THEMES.md         cb861d264f529dcc631a1eb06610ae4e42df488302d82c09022145318735f720
spec/current-state.md                       41d6e55d048c6fe863f9839ff8b77f0a17acf9b0df72961b01c18aaaea0312cb
~~~

Ordered manifest rows (path | projection | state | mode | Git blob OID):

~~~text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | b467960b637c89ea2c639a14a6dd7842eebb96ad
README.md | full | present | 100644 | 13123556a1fea9a3815ba09c945282f5e9d76e0b
README.ru.md | full | present | 100644 | d756ef3e506ae15652f9e348e259aa314499354f
cmd/control-service/integration_test.go | full | present | 100644 | 27ae9b4f822000fce7d0f2dd1705665c3c5c3962
cmd/control-service/main.go | full | present | 100644 | a13c9c13ed3166594939f765d358c54f01dd1130
cmd/control-service/operator.go | full | present | 100644 | 69c7239077228c2a07c486a61b40aef51c7f5fc7
docs/en/adr/0007-operator-security.md | full | present | 100644 | dff71e73538dcd02410252e33a1dd0126e4ac8eb
docs/en/adr/README.md | full | present | 100644 | 93777f22d65498a85f111f317977781701479fd8
docs/en/quick-start.md | full | present | 100644 | b99ab176b709db424b1a9c0083be0f8f6ffb35af
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | de0496683974bb8eb0fa1fd10f81600e2d90129d
docs/ru/adr/0007-operator-security.md | full | present | 100644 | 8093a5b6724190ac2c207a935ebe4503ba1f6e11
docs/ru/adr/README.md | full | present | 100644 | fd6d105c6f514991eb440d87729e14f271c5d6e8
docs/ru/quick-start.md | full | present | 100644 | 7e16e1b1bf8d55a2bc334426ac77a9e1551bc0a4
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | cd5ebf532b2f4ec26e9f7e063561b923357f06d2
docs/tasks/README.md | full | present | 100644 | 0e50fbbd09b0f56dfd2e8bb93509e3c5d70bcd3a
docs/tasks/TASK-161-OPERATOR-SECURITY.md | task-record-v1 | present | 100644 | 7fa3db91ad3623f659c73b949ea3182fe67ec4e9
go.mod | full | present | 100644 | 503a3fe08c68f3b001610b8d72549a2821dbc9cd
go.sum | full | present | 100644 | 6441c7a3e932758f06d4827dff1818c6bc8fe3ec
internal/configurationstore/operator.go | full | present | 100644 | 1997f0ff48195d2fcf6b0a0f986303da6b874d74
internal/configurationstore/operator_test.go | full | present | 100644 | d3d2e1de65852bdeed9d2fd29c1d7da360008419
internal/configurationstore/schema_check.go | full | present | 100644 | 5ff710effdc9a514bcacced33eae0a8ce7c635ba
internal/configurationstore/store.go | full | present | 100644 | 9a90924f21e94bafe1579d2e21d9bc898a4c1fc8
internal/configurationstudio/assets/control-language.js | full | present | 100644 | bd3915e72c283585564cb09603f787d1cbb82718
internal/configurationstudio/assets/dashboard.html | full | present | 100644 | f408c5c0844e71c08197c3be92c45ba1e1f0730a
internal/configurationstudio/assets/dashboard.js | full | present | 100644 | f7a12f476cf099335761b6174b9fa436ed7db337
internal/configurationstudio/assets/index.html | full | present | 100644 | c6eca6f61efd85189719847ab94b3ba3d882af3b
internal/configurationstudio/assets/operator.js | full | present | 100644 | b230cd4dd752c6547390be1f2b235a16eae2927a
internal/configurationstudio/assets/studio.js | full | present | 100644 | 5350e7adafef606c80f9203448cd1e8771ecbbbf
internal/configurationstudio/handler.go | full | present | 100644 | 394cef0ee6439e8cf7fe55bfd5410bf22399c336
internal/configurationstudio/handler_test.go | full | present | 100644 | d5c5c99907b544c7a29c03c4fde7a470e85620b8
internal/operatorsecurity/gate.go | full | present | 100644 | 1a45dc84ee801f1202fd358e004a82837d9e1137
internal/operatorsecurity/gate_test.go | full | present | 100644 | 5e0bf02a69c04132a220cb2396e3345a5c4358e7
internal/operatorsecurity/login.html | full | present | 100644 | 9c01b45aebaaa03ef981367566e3778f0d6e7f31
internal/operatorsecurity/password.go | full | present | 100644 | 7b1b2f5a8141eac12aaf2b3423c4718bcfbe46c8
internal/operatorsecurity/profile.go | full | present | 100644 | cee347dd292068a5fb8fdcb6410877da2a7790ac
internal/operatorsecurity/sessions.go | full | present | 100644 | e69ec7d2aecd8f4f4437ec0df6f525e5ec71d582
spec/current-state.md | full | present | 100644 | b3ef73d6a9cab55e5c25c560dabde572d0a8b944
spec/decisions.md | full | present | 100644 | d604dbcdcfccfaad1b40c54c1059b7cc4da80411
~~~
