# TASK-154 — Повторная загрузка Configurations в выбранном Workspace

## Status

**In Progress.** Актуальный gate определяется по Recovery Evidence Envelope. 6 декабря 2026 года Owner выбрал задачу и
разрешил её подготовку. Затем Owner отдельно утвердил scope и разрешил реализацию.

## Task Contract

- **Task Mode** — Implementation. Scope утверждён Owner 6 декабря 2026 года.
- **Baseline** — `main` и `origin/main` на `0a2e9ec1a307ad4befbf00d181a9a720e7721fdc`, merge TASK-153 через PR #166. Чистый локальный checkout `bin/task147-owner-closure` используется для чтения и тестов. Исходная ветка `docs/task-141-owner-acceptance-closure` содержит шесть посторонних правок.
- **Why Now** — после временного сбоя чтения дочернего списка Studio предлагает общий Reload lists. Он сбрасывает Workspace и начинает с родительского запроса. TASK-151 уже установила аналогичный пользовательский сценарий точечного повтора для списка Drafts. Owner выбрал конфигурации как отдельный небольшой срез. Общая переработка загрузчиков для него не требуется.
- **Definition of Done** — AC1–AC9 подтверждены. После временного сбоя пользователь может восстановить список в текущем Workspace одним явным scoped GET. Подтверждённое отсутствие Workspace получает отдельное сообщение. UI сохраняет scope при повторе и отбрасывает запоздалые ответы.
- **Out of Scope** — изменения API, Go-обработчиков, Runtime, архитектуры, Dashboard, общего Reload lists, Retry Draft list, способов сохранения и публикации, автоматические повторы и polling. TASK-131 и TASK-152 Slice B отложены.
- **Branch decision** — отдельное чистое рабочее дерево на ветке `feature/task-154-retry-configurations` от зафиксированного baseline. Этот TASK — первое содержательное изменение. Исходный checkout и его шесть правок исключены из реализации.
- **Size Guard и роли** — одна пользовательская возможность, без новых packages и контрактов. После Owner gate Coordinator оформляет intake и подтверждает границы с Architect, затем Developer, Tester, PROCESS-002, Scope Audit и независимый Reviewer. Приёмка останавливается на Commit Gate.

## Подтверждённое поведение на main

В `existing-configuration` (New Draft in existing Configuration) и
`existing-draft` (Edit existing Draft) обработчик выбора Workspace вызывает
`loadLists(workspaceID)` с GET
`/api/v1/workspaces/{workspaceID}/configurations`. При ошибке scoped GET
`loadLists` показывает общее сообщение для недоступного или неправильного
списка. В родительской панели единственная кнопка восстановления — Reload
lists. Она сбрасывает Workspace и Configuration и вызывает
`loadLists()`, которое запрашивает GET `/api/v1/workspaces`.

Изолированный Node probe использует опубликованные Studio JS и HTML и
тестовую обвязку репозитория без изменения файлов в Git. Проверены 503,
сетевой сбой и `404 workspace_not_found` в обоих режимах. Во всех шести
случаях отображается общее сообщение, а Reload lists очищает выбор и посылает
GET Workspaces. Записей нет. В режиме `new-configuration` выбор Workspace
не запускает GET Configurations, что также проверено probe.

В `loadDrafts` TASK-151 уже использует scoped повтор, `loading`,
`listGeneration` и AbortController. Кнопка блокирует повторный вызов во время
загрузки и при успехе переносит фокус, если пользователь остался на ней.
Этот путь служит прецедентом для Configurations. Общий Reload lists остаётся
ручным способом перечитать верхний уровень.

Go service проверяет существование Workspace перед выдачей списка.
Handler возвращает HTTP 404 с кодом `workspace_not_found` для отсутствующего
Workspace. `requestJSON` уже сохраняет HTTP status и error code ответа 404.
Непустой или пустой валидный список возвращается с 200. Ответы списка
проходят проверку идентификаторов и `workspaceId` через `resourceList`.

## Минимальные изменения Studio

- Добавить кнопку **Retry Configurations** рядом с `list-status` и привязать к статусу доступное описание. Показать её для текущей ошибки scoped Configurations GET. Начальный сбой чтения Workspaces продолжает использовать Reload lists.
- Хранить состояние сбоя и активного повтора вместе с Workspace ID. Перед повтором подтвердить существующий выбор в текущем режиме через `selectedID`. Вызвать существующий `loadLists(workspaceID)`. Пока запрос активен, сохранить фокусируемую кнопку с `aria-disabled` и явным guard обработчика, чтобы серия активаций послала ровно один GET. Сообщение и кнопка EN/RU используют текущий механизм локализации.
- Успешный 200 заменяет только список Configurations, сохраняя режим и Workspace. Пустой валидный список показывает текущую подсказку. Сетевой сбой, таймаут, 503 и неверный ответ оставляют список недоступным и кнопку пригодной для следующего явного повтора. Пока список недоступен, зависимые действия не используют старую Configuration или Draft.
- Во время scoped retry оставить Workspace доступным для выбора другого. При смене Workspace или режима либо явном Reload lists сбросить scoped retry, отменить прежний запрос и продолжить существующую загрузку. Снятие выбора возвращает нейтральное сообщение. Guard поколения действует для успеха, ошибки и завершения запроса, даже если транспорт доставил ответ после отмены. Прежний запрос не меняет список, сообщение, кнопку или фокус в новом scope.
- При точном сочетании HTTP 404 и `workspace_not_found` показать EN/RU сообщение, что выбранный Workspace больше недоступен. Сохранить его видимый выбор до действий пользователя, убрать кнопку scoped retry и оставить зависимые поля недоступными. Предложить выбрать другой Workspace или нажать Reload lists. Автоматический GET Workspaces не нужен. Остальные 404 проходят общий путь ошибки.
- При повторном сбое фокус остаётся на кнопке, если пользователь её не покинул. После скрытия кнопки при успехе фокус с неё переходит к Configuration, а при пустом списке или подтверждённом отсутствии Workspace — к доступному статусу. Запоздалый результат не перехватывает фокус.

**Источники на baseline.** `internal/configurationstudio/assets/studio.js`
(`loadLists`, `requestJSON`, `syncControls`, `loadDrafts`),
`internal/configurationstudio/assets/index.html`, `control-language.js`,
`internal/configuration/service.go`, `internal/configuration/handler.go`,
`internal/configuration/handler_test.go`, TASK-151 и Quick Start EN/RU.
ADR-0002 (Accepted) и ARCH-005 (Active) сохраняют жизненный цикл
ConfigurationVersion и границу Runtime. TASK-153 присутствует в опубликованном
`main` по Git ancestry. Его запись `In Progress` в навигации — статус
снимка, сохранённый в публикации, а не новый активный срез.

## Acceptance Criteria и Verification Plan

| ID | Проверка после реализации | Evidence |
| --- | --- | --- |
| AC1 | После 503, сетевой ошибки или таймаута scoped GET рядом со списком есть понятная ошибка и Retry. Ошибка первой загрузки Workspaces использует существующий Reload lists. | Node и браузер в обоих режимах чтения Configurations. |
| AC2 | Retry отправляет ровно один GET выбранного Workspace, сохраняет его ID и режим, не запрашивает Workspaces или Drafts. 200 восстанавливает только список Configurations. 200 с пустым массивом показывает сообщение об отсутствии Configurations. | Точный trace методов, путей и запросов. |
| AC3 | Быстрые клики, Enter и повтор программной активации во время pending не создают второй GET. После повторного сбоя кнопка снова пригодна к явному повтору. | Управляемый pending ответ в Node и клавиатура в браузере. |
| AC4 | Во время Retry можно сменить Workspace. Запоздалый успех, 503 или 404 старого Workspace после выбора другого не меняет новый список, статус, кнопку или фокус. Аналогично при смене режима и Reload lists. | Отложенные ответы, доступность селектора в реальном браузере, проверка guard поколения и отмены. |
| AC5 | Только точный 404 `workspace_not_found` сообщает, что Workspace недоступен. Выбор сохраняется до действия пользователя, scoped Retry скрыт, действия с дочерними ресурсами недоступны. Иной 404 и повреждённый или чужой payload завершаются обычной ошибкой. | Тесты первого сбоя и перехода 503 → Retry → 404. Проверить восстановление после выбора другого Workspace или Reload lists. |
| AC6 | При ошибке, повторе, пустом списке, подтверждённом отсутствии родителя и позднем ответе отправлено 0 POST, PUT, PATCH и DELETE. | Запись сетевых методов в Node и браузере. |
| AC7 | Кнопка, состояния и сообщения локализованы EN/RU. Клавиатурный фокус предсказуем после повтора. Смена языка переводит показанную ошибку, сохраняя режим, выбор и число запросов. | Реальный браузер с EN/RU, mouse, Enter и `document.activeElement`. |
| AC8 | Оба режима чтения Configurations, общий Reload lists, Retry Draft list, создание Draft, редактирование и TASK-153 проходят регрессию. `new-configuration` не начинает читать список Configurations. | Четыре Node suites, целевые Go-тесты и проверка embedded Studio. |
| AC9 | Все шесть исходных правок побайтово сохранены. | Совпадение raw SHA-256 по путям, branch, HEAD и index до и после. |

**Existing Coverage Report.** Есть тесты общего Reload lists, неверного
`workspaceId`, позднего ответа при первоначальном выборе Workspace и
повтора списка Drafts. Go handler и service проверяют отсутствующий Workspace.
Отсутствующее покрытие — Retry Configurations, двойная активация,
поздний ответ именно от retry, 404 UI и EN/RU фокус.

```text
node --test internal/configurationstudio/studio_test.js internal/configurationstudio/dashboard_test.js internal/configurationstudio/control_theme_test.js internal/configurationstudio/control_navigation_test.js
go test -mod=readonly -count=1 -timeout=3m ./internal/workspace ./internal/configuration ./internal/configurationversion ./internal/configurationstudio ./cmd/control-service
```

## Риски, документация и стоп

- Общий `loading` блокирует Workspace. Послабление требуется только во время
  scoped Retry Configurations. Браузерная проверка должна отличать реальную
  доступность селектора от программной смены значения в Node harness.
- AbortController ограничивает незавершённое чтение. От подмены UI защищает
  guard поколения, включая запоздалый 404 и `finally` старого запроса.
- Пустой 200, подтверждённый 404 и временная ошибка требуют разных состояний.
  Для определения пропавшего Workspace использовать машинный код API.
- PROCESS-002 на этапе подготовки применим к этому черновику. После реализации
  оценить индекс задач, `spec/current-state.md`, `.ai/PROJECT_CONTEXT.md`,
  зеркальные Quick Start и CHANGELOG. MASTER_PLAN, ADR, ARCH, DP,
  `spec/decisions.md` и корневой README неприменимы при сохранении границ.
- Перед реализацией проверены свежая база и решение Owner.
  Технических препятствий в существующем scoped GET и его 404-контракте не выявлено.

**Проверка подготовки.** GitHub `main`, `origin/main` и локальный `main` совпали на указанном baseline. `task154-baseline-probe.cjs` подтвердил шесть случаев сбоя и отсутствие scoped GET в `new-configuration`. На baseline прошли 218 тестов четырёх Node suites и целевые `TestHandlerNotFound` / `TestServiceWorkspaceNotFound` в `./internal/configuration`. SHA-256 всех шести посторонних правок совпали, рабочее дерево `main` чистое.

**STOP — Commit Gate.** Коммит и публикация требуют отдельных разрешений.

## Реализация и проверка границ

- **Architecture Confirmation** — scoped GET, обработчик Go и lifecycle сохраняют действующий контракт. Studio переиспользует `requestJSON`, разбор родительского списка, guard поколения и отмену. Состояние отдельного Retry хранится только до завершения или смены scope. Новые API, зависимости и автоматические повторы не требуются.
- **Added Proof Tests** — 14 новых Node-сценариев. Основной путь проверен для обоих режимов, включая повторную активацию, блокировки зависимых действий, точный trace, сохранение выбора и фокус. Покрыты первый и повторный typed 404, сетевой отказ, таймаут, generic 404, невалидные ответы и пустой 200.
- **Added Regression Tests** — Repo Node harness доставляет отменённый ответ старого Workspace после нового. Проверены поздние успех, 503 и 404, смена режима, снятие выбора Workspace и обычный Reload lists. Choice в `new-configuration` сохраняет прежний набор GET. Остальные Studio и Dashboard suites остаются частью Verification Matrix.
- **Remaining Limitations** — браузерная проверка в headless Microsoft Edge на Windows с точными Studio assets и временной локальной HTTP-фикстурой. Для позднего ответа фикстура намеренно игнорирует AbortSignal, чтобы проверить защиту UI после доставки.
- **PROCESS-002 Applicability** — task record, индекс, current state, project context, CHANGELOG и зеркальные Quick Start синхронизированы. Записана публикация предыдущей задачи по PR #166. MASTER_PLAN, ADR, ARCH, DP, `spec/decisions.md` и корневой README неприменимы, границы и навигация проекта сохраняются.
- **Scope Audit** — 3 ресурса Studio обеспечивают кнопку, состояние и EN/RU. 1 JS test suite содержит дополнительные сценарии. 7 документов фиксируют контракт, доступность функции и состояние проекта. Все 11 файлов Required. Generated-файлы, Go implementation, TASK-131 и TASK-152 Slice B вне diff.

## Recovery Evidence Envelope

### TASK-154 — Verification, Independent Review и Coordinator Acceptance

Дата 2026-12-06. Ветка `feature/task-154-retry-configurations`, HEAD
`0a2e9ec1a307ad4befbf00d181a9a720e7721fdc`, object format `sha1`.
Canonical subject manifest `b0c33cd00b235726fb9bf4e89f66621e0b2ed936`.

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | c25e9a244c8d4e0752d9a31218cd773ba458336c
CHANGELOG.md | full | present | 100644 | ce0db41e0b459f35d16e86ae9f3421e7a9a6158f
docs/en/quick-start.md | full | present | 100644 | d77fcefc2c1a544fab47026944edbb64313852aa
docs/ru/quick-start.md | full | present | 100644 | e2510ba67b8b21894dc24b9076b508059174706f
docs/tasks/README.md | full | present | 100644 | b4c0a0d4b2cc5c42f4d6d3c14ff910d84645a507
docs/tasks/TASK-154-RETRY-CONFIGURATIONS.md | task-record-v1 | present | 100644 | b5645a8266b1cb106acaccad7d9d440864056223
internal/configurationstudio/assets/control-language.js | full | present | 100644 | 111346d87bc327ab4ca578c5dc48e47227ed9a9f
internal/configurationstudio/assets/index.html | full | present | 100644 | 31688d593e7d0a249ca9ed21d74e72f89513cbbc
internal/configurationstudio/assets/studio.js | full | present | 100644 | c407d3741ef4b8a9ee5ebab31e32104e98a64fff
internal/configurationstudio/studio_test.js | full | present | 100644 | 8d3314a16eac6902dd84e02581d218bb69b49ba2
spec/current-state.md | full | present | 100644 | 1d485f4c25696d879fa412b0b2d3c8a10645e2c1
```

- **Verification · PASS.** Четыре Node suites, 232/232. Целевой `go test` по команде из плана, exit 0. `go vet -mod=readonly` для того же набора пакетов, exit 0.
- **AC1–AC6.** Оба scoped режима прошли повтор после 503 или сетевой ошибки, защиту от повторной активации, восстановление непустого/пустого списка, typed 404 и отклонение неверного payload. Переключение Workspace, снятие выбора, смена режима и Reload lists инвалидируют прежний запрос. Отмечены поздние 200, 503 и 404. При восстановлении 0 POST, PUT, PATCH и DELETE.
- **AC4–AC7.** `node task154-browser-smoke.cjs` вне repo. Все 12 сценариев прошли в headless Microsoft Edge 158.0.4370.33 на Windows с локальной HTTP-фикстурой. EN/RU, Enter, двойная активация, реальный клавиатурный выбор другого Workspace и пустого значения, локализованный 404 и предсказуемый фокус. Старые ответы доставлены намеренно после отмены. Новый список, статус и фокус сохранились. Сетевой отказ моделируется отклонением fetch.
- **AC8–AC9.** Пройдена регрессия общего Reload lists, Retry Draft list, сценариев Studio и embedded UI. Сверены шесть raw SHA-256 исходных правок и исходные Git branch, HEAD и index. Совпадение 6/6.
- **PROCESS-002 · Synchronized.** Сверены пути, индекс, статус предыдущей публикации и смысловая эквивалентность Quick Start EN/RU. Scope Audit 11 Required / 0 Questionable / 0 Removable. Size Guard пройден.
- **Independent Reviewer · Rework.** Первый проверенный manifest `147de66e329a721f8952f4e11ee92a9918ede375` получил один blocking finding. При снятии выбора Workspace оставался статус загрузки или отсутствующего родителя. Отдельная ветка обработки сбрасывает статус. Два Node-сценария проверяют снятие выбора после первого 404 и во время Retry. Браузерный сценарий подтверждает снятие выбора с клавиатуры и поздний 404.
- **Repeat Independent Reviewer · Approved.** Blocking 0, nonblocking 0. Независимо recomputed manifest и SHA-256 review patch `29d201fb81b67f25f078be0e97237c8187649e623bec00d3ea78c32d721d785e`. Независимый повтор UI suites 232/232.
- **Coordinator Acceptance · Accepted** для этого manifest. STOP на Commit Gate. Индекс пуст. Для следующей задачи требуется отдельный выбор Owner. TASK-131 и TASK-152 Slice B не активированы.
