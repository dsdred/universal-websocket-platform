# TASK-158 — История версий в Dashboard

## Status

`In Progress`. Owner одобрил реализацию и проверки. Commit Gate требует отдельного решения.

## Task Contract

- Task Mode — `Implementation`.
- Why Now — Owner выбрал историю версий после TASK-157, опубликованной через PR #170. Номера версий назначаются последовательно внутри Configuration.
- Definition of Done — Dashboard показывает полностью проверенный список по числовому `number DESC`. Нативный фильтр All / Draft / Published / Archived работает локально. Отдельные пустые состояния, смена родителей, Refresh, EN/RU и точное открытие Draft проверены.
- Out of Scope — API, Runtime, хранилище, маршрутизация, Create, Save, Publish, Recovery, Archive, семантика TASK-157, общий рефакторинг. TASK-131 и TASK-152 Slice B отложены и не активированы.
- Verification Plan — полный JS и Go, браузерный smoke с временным Control Service, проверка сырых окончаний строк, исходных SHA-256 TASK-141, точного diff и независимое ревью.

## Baseline и полномочия

Repository `dsdred/universal-websocket-platform`, baseline/HEAD `73e55b452e4a80e663b5699604dd9f8c2f64b2cd`, branch `codex/task-158-dashboard-version-history`. Локальные `main`, `origin/main` и удалённый `refs/heads/main` совпадают. Отдельный worktree из чистого Git-снимка. Рабочая копия TASK-141 исключена из scope. Stage, commit, push, PR, merge и изменение настроек Git требуют отдельного разрешения.

Owner выбрал срез TASK-158. Серверный порядок и сортировка по `updatedAt` не подходят для сценария просмотра истории создания. Размер — один UI-срез, без новых packages и контрактов.

## Нормативные источники и этапы

[ADR-0001](../en/adr/0001-bootstrap-control-service.md), [ADR-0002](../en/adr/0002-configuration-dsl.md), [ARCH-005](../en/architecture/ARCH-005-runtime-configuration-snapshot-and-loading-model.md), [TASK-157](TASK-157-OPEN-DASHBOARD-DRAFT.md), [PROCESS-001](../engineering/PROCESS-001-AI-DEVELOPMENT-WORKFLOW.md), [PROCESS-002](../engineering/PROCESS-002-DOCUMENTATION-SYNCHRONIZATION.md).
Данные и жизненный цикл принадлежат Control Plane. Сортировка и фильтр работают над копией GET-ответа в Dashboard. Валидация целого ответа остаётся обязательной, включая отклонение `Validated`. Архитектурный контракт сохраняется. Pre-Implementation Documentation для изменения контракта неприменима.

Coordinator фиксирует intake и scope. Architecture Analysis подтверждает существующую границу. Developer реализует UI, Tester проверяет, Documentation Agent синхронизирует документы. Независимый Reviewer проверяет точный финальный subject. Затем Coordinator проверяет Scope Audit и acceptance. Publisher до отдельного разрешения не подключается. Стоп при расхождении baseline, блокирующей ошибке, независимом finding или на Commit Gate.

## Existing Coverage Report

- Existing Coverage — baseline 265 JS-тестов. Dashboard проверяет GET-only, Refresh, пустые списки, отклонение неверных ответов, запоздалые ответы, EN/RU и точную ссылку Draft. Studio проверяет идентичность, доступность и переоткрытие связанного Draft. Go покрывает репозиторий и жизненный цикл.
- Coverage Gap — сортировка независимо от ответа/дат, все фильтры, два пустых состояния, reset и сохранение при Refresh, валидация скрытых фильтром элементов, локализация отфильтрованного представления и реальное клавиатурное управление.
- Verification Matrix — UI smoke с CDP Network; гонки запросов через управляемые Promise и отмену в JS. Go race для этого UI-изменения неприменим. Зависимости и публичный API сохраняются. Проверить EN/RU parity, ссылки, Git diff и raw EOL.

## Синхронизация и Scope Audit

- Required — `dashboard.html`, `dashboard.js` и `control-language.js` предоставляют доступный фильтр, управление снимком истории и EN/RU.
- Required — `dashboard_test.js` проверяет сортировку, фильтрацию, пустые состояния, смену родителей, валидацию и ссылку TASK-157. Регрессия таймаутов проверяет соответствие данных строкам после перестановки.
- Required — task record, индекс задач, `spec/current-state.md`, `.ai/PROJECT_CONTEXT.md`, Quick Start EN/RU и `CHANGELOG.md` отражают текущую задачу и пользовательское поведение.
- Questionable / Removable — 0 / 0. Генерируемых файлов нет.
- Not applicable — MASTER_PLAN EN/RU, ADR/ARCH, Design Proposals, `spec/decisions.md` и root README. Вехи, зависимости, архитектурные контракты и навигация верхнего уровня сохраняются.
- Следующая задача не выбрана. TASK-131 и TASK-152 Slice B остаются отложенными.

## Покрытие после реализации

- Added Proof Tests — перемешанные номера и даты, All / Draft / Published / Archived, EN/RU без запросов, точные ссылки, оба пустых результата и Refresh с сохранением фильтра.
- Added Regression Tests — скрытый фильтром `Validated` отклоняет весь ответ. Смена Workspace очищает строки и ссылки. Запоздалый ответ предыдущей загрузки Configurations не запускает лишний запрос и не очищает новый список. Запоздалый ответ Versions не перезаписывает новый выбор.
- Реальное клавиатурное управление, сеть и Studio проверяются отдельным браузерным smoke. Go-сценарии жизненного цикла входят в полный существующий набор.

## Recovery Evidence Envelope



### TASK-158 — Verification, Independent Review и Coordinator Acceptance

Repository `dsdred/universal-websocket-platform`, branch `codex/task-158-dashboard-version-history`, baseline/HEAD `73e55b452e4a80e663b5699604dd9f8c2f64b2cd`. Git object format SHA-1, canonical subject `931330ad1c25aedc9270949aa50a6338289df56c`. Записи отсортированы по UTF-8 bytes. Поля и записи разделены NUL. Для task record применена `task-record-v1` projection.

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | f3159f9fbba6b1b8e3fe9a3d6ee5632d79e31588
CHANGELOG.md | full | present | 100644 | ec1c8dd401aaae116961ac11142ad8cbf0694765
docs/en/quick-start.md | full | present | 100644 | 23e0044527829c64ddf79aa901504b91f7cebf08
docs/ru/quick-start.md | full | present | 100644 | c0bca907b668289e8ba154d8cc66409771b5dba0
docs/tasks/README.md | full | present | 100644 | 067dd9d55612fbf2ca365b1c69e7d9ad721c1c5f
docs/tasks/TASK-158-DASHBOARD-VERSION-HISTORY.md | task-record-v1 | present | 100644 | 2008e48470b9c7dd89c0e9f905bdbd8effc4b180
internal/configurationstudio/assets/control-language.js | full | present | 100644 | 050a34498d1036dbdfb254cd58480ad11b69f822
internal/configurationstudio/assets/dashboard.html | full | present | 100644 | d11d49b53f41dd993b68fa5c8e5bb62951accdeb
internal/configurationstudio/assets/dashboard.js | full | present | 100644 | 01d7d5e48d241af6e92e027dc5a8742cb2c90131
internal/configurationstudio/dashboard_test.js | full | present | 100644 | 9c55cd5da777bb63a93df4028ce0fe500e3bdd17
spec/current-state.md | full | present | 100644 | 578e84e6cb2e1c25a0ce6141a1cf81bae5ad9777
```

- Tester — `node --test --test-reporter=spec internal/configurationstudio/*_test.js`, 270/270, exit 0. Новый regression test воспроизвёл переход в Loading из завершённой истории до проверки `signal.aborted`, затем прошёл. Полный `go test -mod=readonly -count=1 ./...`, exit 0.
- Raw EOL — `git diff --check`, exit 0. Сверка с `git show HEAD:<path>` подтвердила побайтовое совпадение неизменённых строк во всех десяти изменённых файлах. Новый task record — LF. Четыре добавленные строки в CHANGELOG и индексе задач записаны LF. Значение `core.autocrlf=true` сохранено.
- Browser — headless Chrome через CDP и временный Control Service, собранный через `go build -mod=readonly -o <temp>/control-service.exe ./cmd/control-service`. Seed через localhost API создал два Workspace, историю v1–v10 с Archived v1, Published v2 и Draft v10, пустую Configuration и Configuration с одним Draft. Tab/ArrowDown управляли фильтром. Проверены порядок, четыре режима, два пустых результата, EN/RU, смена Workspace/Configuration и Refresh. CDP Network подтвердил 0 запросов при смене фильтра и языка. Enter открыл точный v10 и сохранённый listener port 19158 ровно тремя GET без записей. GET снимки версий до и после совпали. Smoke завершился с exit 0.
- Independent Reviewer — Approved, без замечаний, точный subject `931330ad1c25aedc9270949aa50a6338289df56c`. Scope Audit 11 Required / 0 Questionable / 0 Removable. Независимо повторены 270 JS-тестов, 20 повторов сценария запоздалого Workspace, `git diff --check`, raw EOL и сравнение TASK-141. Первый finding по запоздалому ответу Workspace исправлен и повторно проверен.
- Coordinator Acceptance — Accepted для указанного subject на указанном HEAD. Task status остаётся `In Progress`. Индекс пуст. Следующий checkpoint — Commit Gate после отдельной команды Owner. Stage, commit, push, PR и merge не выполнялись.

SHA-256 шести путей TASK-141 до и после TASK-158 совпали:

```text
E697F58D98C0C6F7504385F55CE5A0DB61C38A4C1F66813CD83935E8D8A60A72  .ai/PROJECT_CONTEXT.md
2146AC5A1BD74242C6D5200EDAFDAE2382A349145E1C1D2425FD6434B2912840  docs/en/roadmap/MASTER_PLAN.md
88ADFAC4200E6787C4D93AE912B56D44D64AB1DE46697EB9920551068B9EA9D0  docs/ru/roadmap/MASTER_PLAN.md
DB22B2E5E0C9A40EF6B634F37C3C50F4AAAEF992E73E83ED6699E397CAB178F4  docs/tasks/README.md
CB861D264F529DCC631A1EB06610AE4E42DF488302D82C09022145318735F720  docs/tasks/TASK-141-CONTROL-THEMES.md
41D6E55D048C6FE863F9839FF8B77F0A17ACF9B0DF72961B01C18AAAEA0312CB  spec/current-state.md
```
