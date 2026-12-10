# TASK-159 — Редактирование метаданных Configuration

## Status

In Progress. Owner утвердил вариант B и разрешил реализацию и проверки до Commit Gate.

## Task Contract

- Task Mode — Implementation.
- Why Now — после опубликованного TASK-158 Owner выбрал редактирование имени и описания существующей Configuration из Dashboard.
- Definition of Done — условный PUT защищает правки, Dashboard поддерживает EN/RU и сохраняет контекст, версии и Runtime сохраняют содержимое и состояние, прежний PUT совместим, проверки и независимое ревью завершены.
- Out of Scope — Workspace, удаление из Dashboard, управление версиями или Runtime, TASK-131, TASK-152 Slice B, рефакторинг, TASK-141, staging, commit и публикация.
- Verification Plan — Go и race, все Node suites, браузерный smoke с временным Control Service, проверка сырых Git blobs и SHA-256 TASK-141, независимый Reviewer.
- Size Guard — более 15 файлов из-за серверной защиты, UI, проверок и зеркальной документации. Эти части поставляются одним вертикальным срезом: форма зависит от атомарной серверной проверки. Новых пакетов и независимых возможностей нет.

## Recovery anchor

Repository dsdred/universal-websocket-platform. Branch codex/task-159-configuration-metadata. Baseline 5ec818e49a1889d564c6f02f23147164d09514f0, PR #171. Отдельный worktree, этот record является первым content change. Исходная копия TASK-141 исключена из scope. Этапы: Coordinator intake, Architecture Analysis, Developer, Tester, PROCESS-002, независимый Reviewer, Scope Audit, Coordinator, STOP на Commit Gate.

## Контракт

Scoped GET возвращает сильный ETag. Scoped PUT с If-Match сравнивает ревизию и обновляет метаданные атомарно. Устаревший токен возвращает 412. Безусловный PUT совместим и инвалидирует прежний токен. Условное сохранение тех же значений сохраняет updatedAt. Ошибки 400 и 404 сохраняют существующий смысл. Scope ограничен Configuration.Name и Configuration.Description. ADR-0001, ADR-0002, ARCH-004 и ARCH-005 применяются без изменений.

## Existing Coverage Report

Go покрывает CRUD, проверку имени и неизменяемые поля, in-memory locking. Dashboard покрывает read-only просмотр, EN/RU, устаревшие ответы, точные Draft links и локальный фильтр. Studio покрывает Go-совместимые имена и нативный диалог. Новые проверки требуются для conditional PUT, атомарности, двух вкладок, сохранения ввода, неизменности версий и сохранения контекста.

## Architecture Analysis и PROCESS-002

ADR-0001 сохраняет существующий Go/Chi Control Service. ADR-0002 и ARCH-004/005 сохраняют стабильную идентичность Configuration, неизменяемость Published payload и изоляцию Runtime Snapshot. CAS ограничен метаданными одного ресурса. ETag выдаётся только scoped GET, сравнивается по сильному If-Match, при 412 пользователь явно обновляет основу редактирования. Новый ADR и правки ADR/ARCH/DP неприменимы: модель и границы не меняются.

Applicability: task record и индекс содержат TASK-159; spec/current-state.md и .ai/PROJECT_CONTEXT.md отражают новую capability и подтверждённый merge TASK-158. Зеркальные Quick Start EN/RU отражают редактирование и условный PUT. CHANGELOG фиксирует пользовательское изменение. MASTER_PLAN и spec/decisions.md неприменимы: milestone и дорожные зависимости не изменились.

## Recovery Evidence Envelope

### TASK-159 — Verification, Review и Coordinator Acceptance

- Repository dsdred/universal-websocket-platform. Branch codex/task-159-configuration-metadata. Base и HEAD 5ec818e49a1889d564c6f02f23147164d09514f0. Git object format sha1. Canonical subject manifest ddb63fda6f35b333b97c2b6e5041bce02bd13848. 26 Required paths, включая 2 новых. Exclusions: исходная рабочая копия TASK-141, временный smoke harness, Control Service executable, browser profile и portable compiler вне репозитория.
- Tester — go test -mod=readonly -count=1 ./... PASS. Windows junction fixture выполнена в доверенном execution context. go test -mod=readonly -race -count=1 ./... PASS, CGO_ENABLED=1 и временный MinGW с проверенной SHA-256.. go vet -mod=readonly ./... и gofmt изменённых Go-файлов PASS.
- UI — node --test по всем internal/configurationstudio/*_test.js, 276/276 PASS. Временный Control Service и headless Chrome через CDP, PASS. Клавиатура и возврат фокуса, EN/RU, Cancel без записи, двойной Save с одним PUT, конфликт 412 в двух вкладках и явная сверка, сохранение фильтра и точной ссылки Draft. Сырые JSON-ответы истории Archived, Published и Draft до и после побайтово совпали. Studio открыла точный Draft с сохранённым Listener и новым именем. Сетевой журнал содержал только scoped metadata PUT среди операций записи во время UI smoke.
- Независимый Reviewer — APPROVED, 0 remaining findings. Независимо вычислен тот же manifest, Node Dashboard + Studio 266/266, проверены точный scope, Git index и raw EOL. Повторно проверены исправления unknown Save, нормализованного сравнения имени при конфликте, свежего заголовка диалога, документации и boundary test.
- Scope Audit — 26 Required, 0 Questionable, 0 Removable. Проверены git -c core.whitespace=cr-at-eol diff --check, отсутствие побочной замены LF/CRLF в raw blobs и SHA-256 TASK-141 6/6. Исторический HEAD, branch, status и пустой индекс TASK-141 совпали с исходными.
- Coordinator — Accepted для этого manifest. Следующий checkpoint — Commit Gate после отдельного решения Owner. STOP. Stage, commit и publication отсутствуют. TASK-131 и TASK-152 Slice B не активированы.
- Reproduce identity: explicit ordered rows below. Present full paths use git hash-object --no-filters. This record uses the task-record-v1 projection. Feed UTF-8 path, projection, state, mode and blob OID as NUL-terminated fields to git hash-object --stdin in ascending unsigned UTF-8 path-byte order.

.ai/PROJECT_CONTEXT.md | full | present | 100644 | dc12132e1c381ec2af9f636862a813b918081747
CHANGELOG.md | full | present | 100644 | 4c3959b0650f4cd0e790398ac0f2556bec5f2508
README.md | full | present | 100644 | 5c963cf781597a492563dfcba424f2d6b4e289b4
README.ru.md | full | present | 100644 | 3b3210a0f62ad151b31bc45e8a58fdde92854ac2
docs/en/quick-start.md | full | present | 100644 | b5f2f26bed8171fb38ce00cd5fe0467f073b637d
docs/ru/quick-start.md | full | present | 100644 | 2fe977c1907f0cd8efe41d0e93987ef75a01629d
docs/tasks/README.md | full | present | 100644 | 049acad0715148ac9c6e96c67c10a48974cefebb
docs/tasks/TASK-159-EDIT-CONFIGURATION-METADATA.md | task-record-v1 | present | 100644 | 715699722dc8ce5c43546ece20ee05e61fab2248
internal/configuration/handler.go | full | present | 100644 | 5ed34ecf964a592c9daab5c298e4ac9f15129ae2
internal/configuration/handler_test.go | full | present | 100644 | 9a67843a986f3fff8e407dbff5638c21f30e54e2
internal/configuration/memory_repository.go | full | present | 100644 | 87d85226f3a16acf6b451c55304ec5c884366ff2
internal/configuration/repository.go | full | present | 100644 | a3f4077a8873ae486882f8ded8b697d1b533252b
internal/configuration/service.go | full | present | 100644 | d098d124cd2358dda035d7058a4767c7aaad4a4f
internal/configurationstudio/assets/configuration-name.js | full | present | 100644 | f9d5d184b3d04cc1204a23e83e5c7a9a49d035c8
internal/configurationstudio/assets/control-language.js | full | present | 100644 | bd9ca6f09ac725cf008227cb21e81bf8b47a6ddc
internal/configurationstudio/assets/control.css | full | present | 100644 | d1710c33dcaf37bbbee1c13fcb9c4e15831412e3
internal/configurationstudio/assets/dashboard.html | full | present | 100644 | 0a9bf6f99ee1561f8a36a8f87a2cb54cd7dbd060
internal/configurationstudio/assets/dashboard.js | full | present | 100644 | 57f042707f97b00c374965e83b2565c0c3b77983
internal/configurationstudio/assets/index.html | full | present | 100644 | 7ea39206b70287897d626363b385a75f56d55455
internal/configurationstudio/assets/studio.css | full | present | 100644 | e2811745fb95d643f9967a133d251e4cfcaf3c1b
internal/configurationstudio/assets/studio.js | full | present | 100644 | 37d9057873998547c07e93293f15c53a146ad2a4
internal/configurationstudio/dashboard_test.js | full | present | 100644 | 588a7dc0ea83e65f2f4a05a9bcf8a3a244f4ba73
internal/configurationstudio/handler.go | full | present | 100644 | 3a00745a9a2a7a01fc34544bfdc141641b0c8910
internal/configurationstudio/handler_test.go | full | present | 100644 | 1c5b5d6d3908e59294225b06ac1796f63049f86e
internal/configurationstudio/studio_test.js | full | present | 100644 | 1cf79a27d4e7f821a85fe568209517a94a3bf9bc
spec/current-state.md | full | present | 100644 | 0be2dd72087b417b6cf044484b0c1793f637a685
