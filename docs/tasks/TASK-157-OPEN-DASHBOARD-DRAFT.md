# TASK-157 — Открытие существующего Draft из Dashboard

## Status

In Progress.

## Task Contract

- **Task Mode:** Implementation. Owner утвердил вариант A после исследования.
- **Why Now:** Dashboard показывает Draft, но пользователю приходится вручную повторять выбор в Studio.
- **Definition of Done:** ссылка из строки Draft открывает ту же версию после свежих scoped GET. ID родителей, ID версии и исходный `createdAt` проверяются. При недоступности другой Draft открывается только по явному выбору. Прямой вход, reload, EN/RU, ручная смена цели и поздние ответы проверены. Открытие и повтор выполняют только чтения.
- **Out of Scope:** новый editor, API, маршрутизатор, Runtime, изменения Create/Publish/Archive/Recovery, TASK-131 и TASK-152 Slice B.
- **Verification Plan:** Node UI и Go регрессии, адресные тесты URL, lifecycle, request count, ошибок и гонок, браузерный smoke с временным loopback Control Service, independent review и проверка байтов шести посторонних правок.

## Baseline and Decision

`2c08e5358ef6d64e8c80f65f6d2e01ed42c37ac7` (TASK-156, PR #169) подтверждён локальными main/origin/main и GitHub. Изолированная локальная ветка `codex/task-157-open-dashboard-draft` создаётся с этого чистого baseline. Исходная ветка TASK-141 и её шесть правок вне task scope.

Используется действующий Studio на `/` и существующий режим Edit existing Draft. Выбор только родителей потребовал бы повторно искать версию. Scoped API GET возвращает необходимые поля. Точная identity в ссылке включает `createdAt`, поскольку ID процесса могут использоваться повторно после перезапуска local Control Service. Подтверждённая ручная смена цели убирает параметры перехода. Открытие из Dashboard не участвует в reconciliation TASK-152.

Источники: [ADR-0002](../en/adr/0002-configuration-dsl.md), [Quick Start EN](../en/quick-start.md), [Quick Start RU](../ru/quick-start.md), [TASK-150](TASK-150-STUDIO-STALE-DRAFT-PROTECTION.md), [TASK-152](TASK-152-STUDIO-DRAFT-RECOVERY.md), Go Control API и существующие UI-тесты. Git-история подтверждает merge TASK-154–156 при отстающей сводке в current-state.

## Existing Coverage Report

Baseline: 244 UI-теста, Go-тесты Studio, Version, Configuration и Workspace, два воспроизводящих baseline probe. Уже покрыты выбор и поздний ответ Dashboard, редактор существующего Draft, stale Draft, Save, Publish, Recovery, смена языка и подтверждение ухода. Пробел: межстраничное открытие, история URL и поведение устаревшей ссылки.

## Roles and Gates

Coordinator назначает Developer, Tester и Documentation для реализации и проверки, а независимому Reviewer передаёт финальный diff. Architecture Analysis подтверждает существующий lifecycle и scoped API. Один продуктовый срез. Стоп на Commit Gate после проверки и приёмки. Commit и публикация требуют отдельных команд.

## Documentation Synchronization and Scope

- Task record, task index, current-state и project context фиксируют локальную реализацию и её baseline. Quick Start EN/RU и CHANGELOG описывают пользовательский переход.
- ADR, ARCH, DP и spec/decisions.md неприменимы: lifecycle, Control API, модель данных и архитектурные границы сохранены. MASTER_PLAN EN/RU неприменимы: milestone, зависимости и порядок работ сохранены.
- Scope Audit: 3 production JS-файла предоставляют действие, проверку контекста и EN/RU. Два JS-теста проверяют новое поведение и регрессии. Семь документационных файлов обеспечивают операционный контракт и синхронизацию. Генерируемых файлов в subject нет.
- Verification Matrix: exact identity/state и повторное использование ID, parent scope, GET-only, timeout/late response, ручная смена с подтверждением, URL/reload и EN/RU. Browser smoke использует временный Control Service с данными в памяти.
- Следующая задача не выбрана. TASK-131 и TASK-152 Slice B остаются отложенными. Commit Gate требует отдельной команды Owner.
- Действующий gate и identity определяются последней записью Recovery Evidence Envelope, совпадающей с независимо пересчитанным manifest.

## Recovery Evidence Envelope


### TASK-157 — Recovery, Verification, Independent Review, Coordinator Acceptance

Repository `dsdred/universal-websocket-platform`, branch `codex/task-157-open-dashboard-draft`, baseline/HEAD `2c08e5358ef6d64e8c80f65f6d2e01ed42c37ac7`.
Object format SHA-1, canonical subject `9dc3518f12739a6a9214a9090f83c758ebba30b7`.
Rows in UTF-8 byte order (path, projection, state, mode, Git blob OID):

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | d26553b06f9b3fd3d6e148042fc476f9e6380233
CHANGELOG.md | full | present | 100644 | 15ba58698dca077b49cc33a3f9c6b472bd8693c3
docs/en/quick-start.md | full | present | 100644 | cacd98af954d7c02e0b9e16033b597d5c439f91c
docs/ru/quick-start.md | full | present | 100644 | c3edb3ede7746bd867bdd7002d761892dacafc6c
docs/tasks/README.md | full | present | 100644 | 75711ab3d3130c2d5d936c4e764e018504be82d7
docs/tasks/TASK-157-OPEN-DASHBOARD-DRAFT.md | task-record-v1 | present | 100644 | ed563bd2cb2bc943f77b94cf6afb34e63bff9090
internal/configurationstudio/assets/control-language.js | full | present | 100644 | 9e591ca20b95022cd4843193dc63973ce4883f99
internal/configurationstudio/assets/dashboard.js | full | present | 100644 | 8eebfd28978c2e61d4d02ab4863342f30177c09d
internal/configurationstudio/assets/studio.js | full | present | 100644 | 18599decd1ff3fb1e11325b4c2ca99740603706b
internal/configurationstudio/dashboard_test.js | full | present | 100644 | a016560b32446e3d9bac0b9427a2d67df715bc64
internal/configurationstudio/studio_test.js | full | present | 100644 | d7f4d77669a7fd40ff17e4a58d12e16984f7931a
spec/current-state.md | full | present | 100644 | 57fdf35c448618001c4f83baeb8d25d556d4430f
```

Manifest: NUL между полями и в конце каждой строки, `git hash-object --stdin`;
проекция task record исключает тело Status и terminal envelope per PROCESS-001.

- Recovery. Index пуст, 11 tracked changes и один новый task record. Исправление
  четырёх документов было завершено до прерывания. Сохранность EOL проверена
  побайтово на неизменённых строках этих документов и сравнением обычного
  `git diff --numstat -z HEAD` с `--ignore-space-at-eol` для полного tracked
  diff. Шесть правок TASK-141 сверены по исходным SHA-256. Прежний smoke
  завершился ошибкой обнаружения Edge DevTools. Найденный временный профиль
  закрыт по его собственному DevTools endpoint до нового запуска.
- Tester. `node --test --test-reporter=spec internal/configurationstudio/*_test.js`,
  265/265, exit 0. `go test -mod=readonly -count=1 ./internal/configurationstudio
  ./internal/configurationversion ./internal/configuration ./internal/workspace
  ./internal/http`, пять пакетов, exit 0. Полный `go test -mod=readonly -count=1 ./...`
  с доступом к loopback, exit 0 после первоначального ограничения sandbox.
  `git -c core.whitespace=cr-at-eol diff --check`, exit 0.
- Tester browser. Headless Edge с отдельным профилем и Control Service на
  127.0.0.1. Клавиша Enter в строке Draft, второй Workspace/Configuration, свежие
  Listener/Timeouts, direct URL, reload, смена цели и EN/RU прошли. CDP Network
  зафиксировал ровно три API GET при открытии и reload, ноль записей и ноль
  запросов при смене языка. Состояние версий до и после открытия совпало.
  Архивированный и опубликованный Draft, а также повторно выданный ID с новым
  createdAt после рестарта отвергнуты. Явные Save и подтверждённый Publish прошли
  по прежним маршрутам. HTTP 401/403 и нештатные ответы покрыты Node fixtures.
- Independent Reviewer. Approved, subject
  `9dc3518f12739a6a9214a9090f83c758ebba30b7`, 12/0/0 по Scope Audit,
  блокирующих замечаний нет. Reviewer независимо повторил UI 265/265 и
  проверку diff и подтвердил устранение EOL rework.
- Coordinator Acceptance. Accepted для указанного subject на указанном HEAD.
  Следующий checkpoint — Commit Gate, STOP до отдельной точной команды Owner.
  Stage, commit и публикация не выполнялись.

### TASK-157 — LF Correction, Independent Review, Owner Acceptance and Amendment Gate

Repository `dsdred/universal-websocket-platform`, branch `codex/task-157-open-dashboard-draft`.
Amendment target/observed HEAD `cb4c0e00b15221646f6e3fb9c3440a7633983d38`,
retained parent and baseline `2c08e5358ef6d64e8c80f65f6d2e01ed42c37ac7`.
The original commit was absent from the 179 advertised origin refs, including
the task branch, and GitHub's exact commit and associated-pulls endpoints
returned HTTP 422 (no commit found). Live origin main matched the baseline.

Canonical subject SHA-1 `3ba76b84d18e1405fe09ffee0adf4596ffff85e5`.
Rows in UTF-8 byte order (path, projection, state, mode, Git blob OID):

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | d26553b06f9b3fd3d6e148042fc476f9e6380233
CHANGELOG.md | full | present | 100644 | 15ba58698dca077b49cc33a3f9c6b472bd8693c3
docs/en/quick-start.md | full | present | 100644 | 16293bad207c783c30a5ca014ca5fc779c6805c0
docs/ru/quick-start.md | full | present | 100644 | 658cf8490e4ab619271a8740a7a9feaccee24233
docs/tasks/README.md | full | present | 100644 | 75711ab3d3130c2d5d936c4e764e018504be82d7
docs/tasks/TASK-157-OPEN-DASHBOARD-DRAFT.md | task-record-v1 | present | 100644 | ed563bd2cb2bc943f77b94cf6afb34e63bff9090
internal/configurationstudio/assets/control-language.js | full | present | 100644 | bd4d26d440a5f381a0bb411bd4a4d5f6af44d1b2
internal/configurationstudio/assets/dashboard.js | full | present | 100644 | 66b6bd6affa950b2d2d3f31bce5b2b799c99d212
internal/configurationstudio/assets/studio.js | full | present | 100644 | 18599decd1ff3fb1e11325b4c2ca99740603706b
internal/configurationstudio/dashboard_test.js | full | present | 100644 | 8fe7f0ddc46a7eb6bf987af2c019b8ead1c3dbc8
internal/configurationstudio/studio_test.js | full | present | 100644 | d7f4d77669a7fd40ff17e4a58d12e16984f7931a
spec/current-state.md | full | present | 100644 | 57fdf35c448618001c4f83baeb8d25d556d4430f
```

- Scope Audit: только CRLF → LF в пяти путях, остальные семь файлов до этой
  append-only записи совпали с исходным коммитом побайтово. Содержательный
  12-файловый diff сохранён, EOL-only hunks относительно родителя отсутствуют.
  SHA-256 шести правок TASK-141 совпали с исходными значениями.
- Tester: `node --test --test-reporter=spec internal/configurationstudio/*_test.js`,
  265/265, exit 0. `go test -mod=readonly -count=1 ./...` с loopback, exit 0.
  `git diff --check` и проверка полного diff относительно родителя без
  autocrlf с допустимым CR на конце строк, exit 0.
- Independent Reviewer: Approved, без замечаний, независимо подтверждён exact
  manifest `3ba76b84d18e1405fe09ffee0adf4596ffff85e5` и пустой staged diff.
- Owner Acceptance: APPROVED для указанного manifest. Owner отдельно разрешил
  один локальный `git commit --amend --no-edit` для указанного исходного HEAD.
  Coordinator Acceptance: исправленный subject принят после сохранения scope,
  verification и independent review. Gate: единственный локальный amend с
  проверкой staged blobs и сохранением родителя, затем STOP на Publication Gate.
