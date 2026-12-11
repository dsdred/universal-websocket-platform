# TASK-160 — Persistent Configuration Storage

**Task Mode:** Implementation  
**Baseline:** `4dc9116067e6d2a631296d4a137a3f18ee4364e1` (TASK-159, PR #172)  
**Branch:** `codex/task-160-persistent-configuration-storage`

## Status

In Progress. Latest evidence is in the matching Recovery Evidence Envelope.

## Task Contract

Долговечное хранение Workspace, Configuration и ConfigurationVersion нужно для
первого управляемого single-node пилота. Owner утвердил SQLite и реализацию
TASK-160. GitHub main, локальные main и origin/main совпадают с baseline.
Задача изолирована в отдельном worktree для сохранения шести правок TASK-141.

- Definition of Done: штатный Control Service инициализирует и открывает
  SQLite store, сохраняет API, историю, uint64 ID, номера, TASK-159 и Source
  equivalence. Нативные проверки Windows/Linux доказывают restart и границы
  process crash.
- Out of Scope: Runtime activation/state/reconciliation, операторская
  авторизация, HTTP Handler, другие store providers, HA, Backup/Restore,
  Import/Export, общий CAS и UI refactor, TASK-131 и TASK-152 Slice B.
- Sources: AGENT, PROCESS-001/002, ADR-0001/0002, ARCH-004/005, опубликованный
  TASK-159 и Owner Architecture Approval. PostgreSQL и bbolt не выбраны.
- Roles: Coordinator, Architecture и Documentation для подготовки, Developer
  для реализации, Tester для verification, отдельный Reviewer для independent
  review после стабилизации diff. Итоговый gate требует отдельного verdict.
- Size Guard: ожидаются >15 files и >500 production LOC. Это один независимо
  поставляемый результат: создать, опубликовать, перезапустить и продолжить с
  той же историей. Storage Foundation и Product Integration — внутренние
  проверяемые этапы без отдельных TASK. Foundation сам по себе не даёт
  пользовательского результата. Scope audit должен доказать эту границу.
- Verification: Go build/test/vet/race, SQLite contracts, lifecycle races,
  rollback, restart/process crash, API and Node regressions, browser smoke,
  Native Windows/Linux, CGO-disabled build, docs parity, exact diff and EOL.
- Stop: Commit Gate only after Acceptance. Stage/commit/publication требуют
  отдельной команды. Следующий кандидат — защищённый операторский доступ,
  Not Activated.

## Existing Coverage Report

Memory repository CRUD и version batch atomicity, scoped lifecycle и
конкурентная нумерация версий, metadata If-Match, Source detachment и loader
composition, Studio/Dashboard Node suites. Пробелы: SQLite constraints и
coherent cross-repository transactions, source equivalence через SQL,
перезапуск штатного процесса, process-crash checkpoints, открытие, владение и
миграции. Новые проверки охватывают эти границы и регрессии TASK-159.

## Recovery Evidence Envelope

### Candidate recovery checkpoint — 2026-12-11

- Anchor HEAD: 4dc9116067e6d2a631296d4a137a3f18ee4364e1.
- Driver: modernc.org/sqlite v1.59.0, Go baseline 1.25, schema v1.
- Subject object format: sha1. Candidate manifest: 52ad8763329d3b2b3e755a0fdeb0b3fe8f7403f0.
- Independent Review160: Approved with Findings, zero outstanding code blockers for the supported local-file profile. Exact same 50-path subject independently recomputed.
- Windows: regular CGO-disabled binary create/publish/stop/restart PASS. Chrome Studio before restart and Dashboard after restart PASS.
- Windows storage proof: CAS and restart namespace, transaction rollback, concurrency, restart and all three process-crash checkpoints, exact Source and Snapshot equivalence PASS.
- Windows file aliases: repeated open, case, junction and hardlink cases passed in the trusted native context. File symlink fixture unavailable due to Windows privilege.
- Linux: no native runner available. WSL inventory returned no installed distributions. Native restart, crash and file-alias acceptance remain pending.
- TASK-141: all six original file SHA-256 values match the pre-implementation inventory. Index remains empty.
- Coordinator Acceptance is pending native Linux evidence. Candidate manifest is recorded for recovery. Commit Gate remains closed.

Ordered manifest rows (path | projection | state | mode | Git blob OID):

~~~text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | f469d015d8a08e026a27ee6f0c07ad9e5face38e
README.md | full | present | 100644 | db6b797c3f1cb8938ab9f6552bf8759c7c751678
README.ru.md | full | present | 100644 | d37477acce7e734c6058f43c63b5076caeab13fc
cmd/control-service/integration_test.go | full | present | 100644 | 33178312d6e110254219a757b3048403f71efd92
cmd/control-service/integration_unix_test.go | full | present | 100644 | 8e73b8a395f50a057106390ac08a403ef933e5be
cmd/control-service/integration_windows_test.go | full | present | 100644 | 662f00ff8b8bd336d19f2024496ecee0ec7234d2
cmd/control-service/main.go | full | present | 100644 | 11021f87dee933947b7867ce0e7cf7d4068ba316
docs/en/adr/0006-persistent-configuration-storage.md | full | present | 100644 | 40d8e3eb18f7dfdee32f6e11b26383a5a4296f16
docs/en/adr/README.md | full | present | 100644 | 2914efcf7a3905b81f50d9e181d2ffeed3b9f78a
docs/en/quick-start.md | full | present | 100644 | d8f2801165ba203502384b91818ba8146075eb35
docs/en/roadmap/MASTER_PLAN.md | full | present | 100644 | f3dba727bb320571c0502257be2b0df6b38f7d25
docs/ru/adr/0006-persistent-configuration-storage.md | full | present | 100644 | c9d03fd82c0f95956d6fbc3673b8bae09318942e
docs/ru/adr/README.md | full | present | 100644 | be424edf939c88bcc6b422d0c35fd2f2ac8dac6d
docs/ru/quick-start.md | full | present | 100644 | 6f1628af25d241d126fb54f4df5c016998620358
docs/ru/roadmap/MASTER_PLAN.md | full | present | 100644 | fd9090683360c3399889a4e5015a02592a7b9356
docs/tasks/README.md | full | present | 100644 | 4c19ed5f1d8c9f4edca2622254d7fd1e27577315
docs/tasks/TASK-160-PERSISTENT-CONFIGURATION-STORAGE.md | task-record-v1 | present | 100644 | 18853541e14ba1659a708511f556f3f020ed86e9
go.mod | full | present | 100644 | 3554c665eec31d4758b3b620b63cc323346b39c3
go.sum | full | present | 100644 | 35e58307bcf2361b7a8bd9413711d4ba0962709d
internal/config/config.go | full | present | 100644 | 0063d5ffadf71949148c4f59281040b8d05bbc03
internal/configuration/handler.go | full | present | 100644 | c0036dd9f7cc616ad2259c51bbb3e58a0259840b
internal/configurationstore/aliases_unix_test.go | full | present | 100644 | b40bc1624bcd0ea797cb02c33172169bcd04dfd9
internal/configurationstore/aliases_windows_test.go | full | present | 100644 | 339a5745e4f1dfe6ad5093663aa96394918c1908
internal/configurationstore/configuration.go | full | present | 100644 | afead39e473fd69318c1f4b8e4115757fe1ab940
internal/configurationstore/crash_test.go | full | present | 100644 | 33446e834be66127f3d5a0d8b539d4be45a74d11
internal/configurationstore/invariants_test.go | full | present | 100644 | 808a32d319105913f8543d0404f75b205f907489
internal/configurationstore/lock_linux.go | full | present | 100644 | 0d4c47991f338a75b53c6443acd194a7768cd592
internal/configurationstore/lock_unsupported.go | full | present | 100644 | 63bbed60d40f4ba680d1b1a33ee8c5060bf05de8
internal/configurationstore/lock_windows.go | full | present | 100644 | e20a6651232c511d82db6cd14460b7624160acff
internal/configurationstore/operations.go | full | present | 100644 | 7b970a183087f1ea2016837cddf6b04d673fdf3c
internal/configurationstore/repository.go | full | present | 100644 | 5ecce50519716a6bc0d0761975037e6b6b8c7fc8
internal/configurationstore/schema.sql | full | present | 100644 | 2fee43a66ea62ba43bcd8b262023c75ae4f48c64
internal/configurationstore/schema_check.go | full | present | 100644 | 8a0e2861f7480eb085e32e1730c68497ac8c310f
internal/configurationstore/source.go | full | present | 100644 | cfe101df74edb4339817bf3cf606b561b40890d6
internal/configurationstore/store.go | full | present | 100644 | a508598945fa808e824e737aa3e8a145337de58b
internal/configurationstore/store_test.go | full | present | 100644 | edc1d99276ab13a0b375131f6d468f4d15c55bc1
internal/configurationstore/version.go | full | present | 100644 | 78d0104ce220ece38e596cb0d18870c08d3341eb
internal/configurationstore/workspace.go | full | present | 100644 | 8c4ed923f7028ccf33bd191b3be7a012c7a680d8
internal/configurationstudio/assets/control-language.js | full | present | 100644 | e8b28de7656d73d7527099610d1974132e0006a4
internal/configurationstudio/assets/dashboard.html | full | present | 100644 | a65febbce666e6d3b2b1244753f2e056cc5e0c50
internal/configurationstudio/assets/index.html | full | present | 100644 | bdea5655a6798ac069702f614bd83964b1d8adcb
internal/configurationstudio/assets/studio.js | full | present | 100644 | 3650bba0dc73852cc75aa3247c7ed51e6baf57ea
internal/configurationstudio/handler_test.go | full | present | 100644 | 3c9d114f75fe48e33e7bf9ad7b2c2eff2c101080
internal/configurationversion/handler.go | full | present | 100644 | c859c85bceebea9c42e5f2bd275ff36319f76c30
internal/configurationversion/memory_repository.go | full | present | 100644 | fb7788e2e1a23ec73d455e3d1b522caabdc59d19
internal/configurationversion/repository.go | full | present | 100644 | 4bb498456e5794c5a5a6721a18dd202945c32adc
internal/configurationversion/service.go | full | present | 100644 | 84cfb75649dcaa66001d0fa676655797314dc35f
internal/workspace/handler.go | full | present | 100644 | 38376e62c95fa6d88975fb929b0ec7924ca94f54
spec/current-state.md | full | present | 100644 | 76e2cecf2b9e38277cac02a17b714a694e6d8fa0
spec/decisions.md | full | present | 100644 | 2aa3110a078dff132e8d8a84c8dd133d1f11e197
~~~

### Final Windows regression results — 2026-12-11

- Same candidate manifest: 52ad8763329d3b2b3e755a0fdeb0b3fe8f7403f0.
- Windows go test -mod=readonly ./... (CGO_ENABLED=0): exit 0. go vet -mod=readonly ./...: exit 0.
- Windows go test -race -mod=readonly ./... (LLVM-MinGW): exit 0.
- Node suites: 276 PASS, 0 FAIL. Native junction containment suite passed outside the restricted sandbox. Reviewer sandbox alias fixtures had permission failures.
- Raw EOL audit: 10,936 matching lines in tracked diff files matched HEAD raw bytes, including original terminators. Diff whitespace check with cr-at-eol and empty index check passed.
- First unfinished gate remains native Linux Verification. Coordinator Acceptance and Commit Gate have not been reached.

### Linux Verification and final independent Review — 2026-12-11

- Verification: PASS on Ubuntu 26.04.1 LTS, WSL2 Linux 6.6.87.2, linux/amd64, Go 1.26.5. The tested SQLite files and TMPDIR were on the distro ext4 filesystem under /var/lib. Tests ran as uid 65534.
- Native CGO-disabled build and stock binary Create → Publish → graceful Stop → Restart passed. Process-kill checkpoints before commit, after commit before response and after HTTP 2xx passed. The file-alias, concurrency, integrity, ETag and Snapshot equivalence cases passed.
- Full Linux Go suite, go vet and full Linux Go race suite passed. All copied source SHA-256 values matched before and after the checks.
- Log: C:/Users/dsdred/AppData/Local/Temp/uwp160-linux-52ad8763/native-ext4.log. SHA-256: 34b23e8126e513b7db05d85b9f8178d78290d746dd218b1a2559d0cc7c58dcaf.
- Final independent Review160: Approved with Findings for the same 50-path subject 52ad8763329d3b2b3e755a0fdeb0b3fe8f7403f0. No blocking finding remains. The Windows file-symlink fixture remains unavailable due to Windows privilege. Windows junction and hardlink ran in the native context. Linux symbolic-link proof passed.

### Coordinator Acceptance — 2026-12-11

- Decision: Accepted. The TASK-160 implementation and supporting tests/documentation satisfy the approved scope and process-crash model on the verified Windows and Ubuntu WSL2 profiles.
- Accepted canonical subject: 52ad8763329d3b2b3e755a0fdeb0b3fe8f7403f0 (sha1, 50 paths, baseline HEAD 4dc9116067e6d2a631296d4a137a3f18ee4364e1, branch codex/task-160-persistent-configuration-storage). The ordered rows above are the accepted rows and remain byte-identical. This append-only evidence entry is outside the task-record-v1 projection.
- Scope audit: Required 50, Questionable 0, Removable 0. ADR-0006 EN/RU and indexes, Quick Start/README, roadmap, factual state/decision navigation, task record, implementation and regressions are in the accepted set. Runtime activation, operator access, PostgreSQL, backup/restore and the deferred tasks remain outside the scope.
- Final checks: empty index, exact HEAD and manifest, diff whitespace and raw EOL audit, six TASK-141 SHA-256 values match. GitHub main still matches the approved baseline.
- Next gate: Commit Gate. No stage, commit, push or publication authority. Next product candidate is protected operator access, Not Activated.
