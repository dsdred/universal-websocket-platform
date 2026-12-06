# TASK-153 — Предварительная валидация имён в Studio

## Status

**In Progress.** Актуальный gate определяется по Recovery Evidence Envelope.
6 декабря 2026 года Owner разрешил подготовку задачи
(`APPROVED FOR TASK PREPARATION`). Owner затем утвердил scope и разрешил реализацию до Commit Gate.

## Task Contract

- **Task Mode** — Implementation. Scope утверждён Owner 6 декабря 2026 года.
- **Why Now** — выбранный Owner пункт Product Backlog Review устраняет предсказуемый частичный результат. При валидном имени Workspace и слишком длинном имени Configuration Studio сейчас успевает создать Workspace до серверного отказа. На локальном `main` срез A TASK-152 принят. Срез B TASK-152 и TASK-131 отложены по решению Owner.
- **Baseline** — локальные `main` и `origin/main` указывают на `640e1e2dd585cd55e300fa3973dcf81b7707bc7f`. Объекты и чистое рабочее дерево `bin/task147-owner-closure` используются для чтения и проверок. Исходная ветка `docs/task-141-owner-acceptance-closure` на `694ac794914da4d2b9c19f9787c353348ee965f7` отстаёт на 34 коммита и содержит шесть посторонних правок.
- **Branch decision** — изолированное рабочее дерево на `feature/task-153-studio-name-validation` от указанного baseline. Этот task record — первое изменение в ветке.
- **Definition of Done** — выполнены AC1–AC8. В обоих режимах создания имена проходят одну проверку по правилам Go до любой записи. Для корректного ввода сохраняется маршрутизация и порядок запросов. Пройден полный применимый цикл проверки и приёмки.
- **Out of Scope** — изменения API, Go-валидаторов, схемы и lifecycle, автоматическая очистка и откат частично созданных ресурсов, восстановление при потере Create response (TASK-152 Slice B), TASK-131, Runtime, смежные действия Studio и Dashboard.
- **Size Guard и роли** — одна пользовательская возможность, без новых пакетов или архитектурных контрактов. Coordinator готовит контракт. Проверка источников подтверждает существующие границы API и lifecycle. Architect подтверждает применимость этих границ, Developer реализует, Tester проверяет, Documentation Agent выполняет PROCESS-002, независимый Reviewer проверяет итоговый diff перед Coordinator Acceptance.

## Правила и границы

Оба сервиса сначала применяют `strings.TrimSpace`, затем проверяют непустое имя и лимит 100 включительно через `utf8.RuneCountInString`. В repository передаётся обрезанное имя. Внутренние пробелы сохраняются и входят в длину. Каноническая нормализация Unicode и ограничения алфавита отсутствуют.

Go обрезает Unicode `White_Space` только по краям. Точный набор — U+0009–U+000D, U+0020, U+0085, U+00A0, U+1680, U+2000–U+200A, U+2028–U+2029, U+202F, U+205F и U+3000. U+FEFF сохраняется и считается кодовой точкой. В JavaScript `trim()` сохраняет U+0085 и удаляет U+FEFF, поэтому для имён требуется Go-совместимая обработка. Длину измерять по кодовым точкам после обрезки. Текущий `maxlength="120"` на обоих полях измеряет кодовые единицы UTF-16 и блокирует часть допустимого ввода. Удалить этот ограничитель.

В `new-workspace` проверяются Workspace и Configuration. В `new-configuration` проверяется Configuration, выбранный Workspace сохраняется. `existing-configuration` и `existing-draft` продолжают использовать выбранные ресурсы. Скрытые поля имён исключаются из проверки. Обе видимые ошибки могут отображаться одновременно. Предлагаемый порядок фокуса соответствует форме — Workspace, Configuration, Listener host, Listener port. Проверка выполняется до перехода в состояние мутации и вызова `runFlow`. В запрос передаётся то же нормализованное имя, которое проверялось. В полях при ошибке остаётся исходный ввод. Studio использует ту же обработку пробелов для проверки непустого имени при чтении списков. Это позволяет выбрать созданные ресурсы с именами, которые Go считает значимыми, включая одиночный U+FEFF.

Существующие запросы при успехе:

- `new-workspace` — POST Workspace → POST Configuration → POST Draft → PUT Listener → POST Publish.
- `new-configuration` — POST Configuration в выбранном Workspace → POST Draft → PUT Listener → POST Publish.

**Источники на baseline.** `internal/workspace/service.go` и `internal/configuration/service.go` задают фактические правила. `internal/configurationstudio/assets/index.html`, `studio.js` и `control-language.js` задают видимость, порядок формы, границу `inputValues` / `runFlow` и EN/RU. ADR-0002 (Accepted) и ARCH-005 (Active) сохраняют lifecycle и границу Runtime. Quick Start EN/RU и `spec/current-state.md` описывают текущие режимы. TASK-139 и TASK-147 задают прецедент ошибок у полей. TASK-152 Slice A задаёт регрессию восстановления известного Draft после финального Publish.

## Acceptance criteria и Verification Plan

| ID | Проверка после реализации | Evidence |
| --- | --- | --- |
| AC1 | Пустое имя и строка только из Go White_Space дают ошибку обязательного поля. Отдельно проверить пустую Configuration при валидном Workspace. | Тест submit и журнал сетевых запросов, 0 записей. |
| AC2 | 100 кодовых точек после обрезки принимаются в каждом применимом поле. Проверить отправленное нормализованное имя и точный порядок запросов из контракта. | Node trace с методами, маршрутами и JSON. Браузер принимает вставку 100 символов вне BMP целиком. |
| AC3 | 101 кодовая точка отклоняется в каждом применимом поле. Ключевой сценарий — валидный Workspace и длинная Configuration в `new-workspace`. | Ни одного POST, PUT, PATCH или DELETE за отклонённую попытку, включая создание Workspace. |
| AC4 | Границы 100/101 покрывают ASCII, кириллицу и символы вне BMP. В общей матрице есть пробелы по краям, внутренний пробел, U+00A0, U+0085 и U+FEFF. Среди проверок — одиночный U+0085 даёт пустое имя, одиночный U+FEFF остаётся значимым, U+FEFF плюс 100 букв превышает лимит. | Одинаковые входы и ожидаемые результаты в Node и целевой проверке через действующие Go-сервисы или API. Проверить оба края и сохранение внутренних символов. |
| AC5 | В обоих режимах проверяются только видимые имена. После ошибки сохраняются режим, выбранный Workspace, оба введённых имени и Listener. Исправление позволяет повторить submit обычным путём. Действия с существующими Draft и Configuration проходят регрессию. | Node по режимам и проверка браузерной формы до и после исправления. |
| AC6 | В EN и RU у каждого поля видны отдельные сообщения об обязательности и превышении длины. Ошибка связана с полем через `aria-describedby` и `aria-invalid`. При submit фокус получает первое некорректное видимое поле. | Реальный браузер на локальной фикстуре. Проверить `document.activeElement`, два ошибочных имени, ошибку только Configuration, совместную ошибку имени и Listener, смену языка при показанной ошибке и 0 write-запросов. |
| AC7 | Существующие UI suites и целевые Go packages проходят на итоговом diff. | Команды ниже, exit codes и сводка. |
| AC8 | Те же шесть посторонних файлов исходного worktree побайтово совпадают с состоянием до работы. | Сравнить raw SHA-256 по путям и статус Git до и после. Сохранить исходные branch, HEAD и index. |

**Existing Coverage Report.** Node suite уже проверяет успешные цепочки обоих режимов, создание Draft в существующей Configuration, фокус Listener, локализацию и срез A TASK-152. Go service tests проверяют пустое имя, ASCII-пробелы и 101 кириллическую кодовую точку для обоих сервисов. Добавить целевые регрессии на отсутствующие матричные случаи и доказательство нулевых записей. Проверка Go parity может использовать временные фикстуры через существующие API. Production Go остаётся вне diff.

```text
node --test internal/configurationstudio/studio_test.js internal/configurationstudio/dashboard_test.js internal/configurationstudio/control_theme_test.js internal/configurationstudio/control_navigation_test.js
go test -mod=readonly -count=1 -timeout=3m ./internal/workspace ./internal/configuration ./internal/configurationversion ./internal/configurationstudio ./cmd/control-service
```

## PROCESS-002 и Commit Gate

Индекс задач, `spec/current-state.md` и `.ai/PROJECT_CONTEXT.md` отражают локальный scope и стадию TASK-153. Quick Start EN/RU содержит одинаковое правило имени и описывает локальную обратную связь. В CHANGELOG добавлено пользовательское исправление. MASTER_PLAN, ADR, ARCH, DP и `spec/decisions.md` неприменимы: milestone, зависимости, API, lifecycle и архитектурные границы сохранены.

**Проверка подготовки.** На зафиксированной базе прошли 214 тестов четырёх Node suites и тесты четырёх целевых Go-пакетов. Пакет `cmd/control-service` собрался в этой проверке, собственных тестов в нём нет. Сверены режимы, цепочки запросов и правила Go. SHA-256 всех шести изменённых файлов исходного рабочего дерева совпали до и после подготовки.

**STOP — Commit Gate.** Отдельное разрешение Owner требуется для коммита и публикации.

## Границы реализации и проверки

- **Architecture Confirmation** — действующая серверная валидация остаётся authoritative, Studio выполняет клиентский preflight. Проверка непустоты имён при чтении списков использует тот же trim. Порядок API-вызовов при успехе и lifecycle сохранены. Отдельная стадия изменения архитектурного контракта неприменима.
- **Added Proof Tests** — 30 сочетаний трёх видимых полей с Unicode-матрицей. Проверяются точные методы, маршруты и JSON при успехе, фокус, исходный ввод и отсутствие записей при отказе. Сравнение с Go выполняется через реальный HTTP API локального Control Service.
- **Added Regression Tests** — смена EN/RU при показанных ошибках, приоритет фокуса имени перед Listener, исправление без сброса режима, очистка ошибок при смене режима, scoped Create Draft и выбор имён из значимого U+FEFF.
- **Remaining Limitations** — браузерная проверка ограничена headless Microsoft Edge на Windows. Клиентский preflight покрывает ошибки имени до записи. Сбои сети или других шагов потока после первой записи остаются в границах существующего поведения.
- **Scope Audit** — 4 ресурса Studio обеспечивают предвалидацию, отображение, локализацию и доступность. 1 тестовый файл содержит целевые регрессии. 7 документов фиксируют контракт, навигацию, локальное состояние и пользовательское изменение. Все 12 файлов Required. Generated-файлы, backend, TASK-152 Slice B и TASK-131 не входят в diff.

## Recovery Evidence Envelope

### TASK-153 — Verification, Independent Review и Coordinator Acceptance

Дата 2026-12-06. Ветка `feature/task-153-studio-name-validation`, HEAD
`640e1e2dd585cd55e300fa3973dcf81b7707bc7f`, object format `sha1`.
Canonical subject manifest `de25aa41247b0c25c83377b9472b46da01cb5179`.

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | cf35f2244971273cd9c1f0cd931181dcd9e19f7c
CHANGELOG.md | full | present | 100644 | d64cd2e5a2b71d2cdb956b0bbf0fbac5133f9bed
docs/en/quick-start.md | full | present | 100644 | ebbd298e25dbce531970910b766d96a7162e4818
docs/ru/quick-start.md | full | present | 100644 | a079bd82c6fa618110cc7257ee13a607219f6821
docs/tasks/README.md | full | present | 100644 | a1070488e1b1134dd45fd12b889f5bd7905a4866
docs/tasks/TASK-153-STUDIO-NAME-VALIDATION.md | task-record-v1 | present | 100644 | 83928dfd8529d69f7cc40e04a531860f74d6fc67
internal/configurationstudio/assets/control-language.js | full | present | 100644 | 40df4f0db65bbc8efefce23fb48d10d186400279
internal/configurationstudio/assets/index.html | full | present | 100644 | ebe59a657602da88fd9067a7a3cd2792067f7816
internal/configurationstudio/assets/studio.css | full | present | 100644 | 8dde59ce5a85919a13e5af7aa2e3865b611b73fa
internal/configurationstudio/assets/studio.js | full | present | 100644 | 7545c62f9712d3a53479844f9221bf9f1a9360e1
internal/configurationstudio/studio_test.js | full | present | 100644 | 8908a135bdc5cc93dae562dff36886d70ee2def3
spec/current-state.md | full | present | 100644 | 4cd02f928aa009adef3c42f081af8fbaeda3e584
```

- **Verification · PASS.** Четыре Node suites, 218/218. Целевой `go test` по команде из плана, exit 0. `go build -mod=readonly ./cmd/control-service` с выводом бинарника вне репозитория и `go vet -mod=readonly` для того же набора пакетов, exit 0.
- **AC1–AC5.** Node матрица из 30 сочетаний и 20 прямых HTTP-проверок обоих Go-валидаторов. Подтверждены 100/101, ASCII, кириллица, символы вне BMP, краевые и внутренние пробелы, NEL и BOM. Точный JSON нормализованного имени и порядок POST/PUT зафиксированы.
- **AC5–AC6.** Шесть сценариев Microsoft Edge 158.0.4370.33 headless на Windows против локального Control Service. `node task153-browser-smoke.cjs` вне repo. Два языка, оба режима, пустое/длинное имя, фокус двух имён и Listener, сохранение режима и выбора, вставка 100/101 символов вне BMP. Ноль write-запросов при отклонении и ровно пять или четыре записи по маршрутам контракта при успехе.
- **AC7–AC8.** Node и целевой Go прошли. Сверены шесть raw SHA-256 исходных правок и исходные Git branch, HEAD и index. Совпадение 6/6.
- **PROCESS-002 · Synchronized.** Проверены индекс, пути и смысловая эквивалентность Quick Start EN/RU. Корневой README неприменим, поскольку разделы и навигация проекта сохраняются. Scope Audit 12 Required / 0 Questionable / 0 Removable. Size Guard пройден.
- **Independent Reviewer · Approved.** Reviewer независимо воспроизвёл 12 строк manifest и подтвердил SHA-256 review patch `688d2b454eeca136b2117c4a844227497bf86b010e064d60c2acad4e03ab21f6`. Повторный запуск Node suites 218/218. Blocking 0, nonblocking 0.
- **Coordinator Acceptance · Accepted** для этого manifest. STOP на Commit Gate. Индекс пуст. Для следующей задачи требуется отдельный выбор Owner. TASK-152 Slice B и TASK-131 не активированы.

- **Commit Gate preflight.** Повторно прошли 218 UI-тестов и целевые Go-тесты. Принятый manifest и полный diff до этой записи совпали. Первая попытка остановилась на проверке пустой строки в конце Task record, коммит до этой записи не создан.
