# TASK-152 — Восстановление Draft после сбоя создания или публикации

## Status

Документационное закрытие среза A — `In Progress`. Срез B отложен.
Актуальный gate определяется по последней записи Recovery Evidence Envelope
с совпадающим manifest.

## Task Contract

- **Task Mode:** Design-only для Phase 1. Owner разрешил анализ, оформление
  задачи и ограниченную реализацию после обязательных design/review gates.
  Если создание и публикация требуют разных решений, Phase 2 ожидает
  отдельного решения Owner о scope.
- **Baseline:** `c9af5e1568a2f55efa282231ce8dc418013ff69e` совпадает с
  локальными `main` и `origin/main`. Ветка
  `docs/task-152-studio-recovery-design`, worktree `bin/task152-design`.
  Шесть правок исходного worktree вне среза.
- **Why Now:** Studio может потерять прямой способ продолжить работу после
  ошибки многошагового Create and publish. Граница обнаружения созданной
  версии зависит от того, успела ли Studio получить её точную identity.
- **Definition of Done (Phase 1):** воспроизвести существующее поведение,
  сверить API и lifecycle, отделить подтверждённый отказ от неоднозначного
  исхода и зафиксировать проверяемое решение либо bounded split.
  Получить независимый design review и остановиться у применимого Owner gate.
- **Out of Scope:** Backend redesign, Runtime, TASK-131, CAS/idempotency,
  бесконтрольный повтор POST, соседние задачи, stage/commit/publication
  без отдельной команды.
- **Verification Plan:** чтение published sources и существующих тестов,
  воспроизводимый Node probe на исходном Studio, применимые Go API checks,
  exact manifest, проверка ссылок и независимый Reviewer.
- **Роли и порядок:** Coordinator Intake → Documentation Baseline →
  Architecture Analysis → Independent Design Review → split decision или
  разрешённый Phase 2 → Developer → Verification → Final Review.
- **Size Guard:** если ранний create и поздний publish требуют независимых
  пользовательских контрактов, Phase 1 возвращает два отдельных среза.

### Documentation Baseline

[ADR-0002](../en/adr/0002-configuration-dsl.md) закрепляет lifecycle версий.
[ARCH-005](../en/architecture/ARCH-005-runtime-configuration-snapshot-and-loading-model.md)
определяет границу Configuration и Runtime. Существующее поведение сверяется
по [Quick Start EN](../en/quick-start.md), [Quick Start RU](../ru/quick-start.md)
и опубликованным срезам [TASK-148](TASK-148-PUBLISH-EXISTING-DRAFT.md),
[TASK-149](TASK-149-OPEN-CREATED-DRAFT.md),
[TASK-150](TASK-150-STUDIO-STALE-DRAFT-PROTECTION.md) и
[TASK-151](TASK-151-RETRY-DRAFT-DISCOVERY.md).

### Existing Coverage Report

- Node suite покрывает успешное создание, точное открытие и повтор чтения
  TASK-149, блокировку неоднозначного Create до явного подтверждения выхода,
  отказ проверки Listener после частичного создания, сверку Publish Draft
  в TASK-148, stale/dirty guards TASK-150 и повтор discovery в TASK-151.
- Go tests покрывают выделение identity очередного Draft, scoped создание
  и чтение, lifecycle публикации и архивации. Подтверждение операции и
  наблюдаемое состояние версии имеют разные значения.
- Coverage Gap: нет регрессии на сверку известного Draft после потери
  ответа финального Publish в Create and publish. Существующие тесты ошибки
  создания не моделируют потерю подтверждения после вставки Draft и
  последующий дубликат при новом явном submit.
- Phase 1 использует временный Node probe с опубликованным Studio JS и
  существующие API tests. Тесты репозитория и production code остаются
  побайтово на baseline.

### Discovery и воспроизведение

[Studio](../../internal/configurationstudio/assets/studio.js) имеет три
разных пути. `runFlow` в режиме New Draft in existing Configuration
выполняет только scoped POST /versions. После корректного 201 TASK-149
сохраняет ID и createdAt и открывает точный Draft через GET. Два режима
Create and publish создают родителей при необходимости, получают 201 для
Draft, выполняют Listener PUT и затем scoped Publish POST. После ошибки
последнего POST общий submit catch вызывает `clearResult()`, очищает
handoff и выдаёт общую ссылку на Dashboard. Созданные IDs уже были
известны внутри `runFlow`. Студия сохраняет исходные поля до выхода из
результата, но не предлагает read-only сверку этого Draft.

В режиме Edit existing Draft другая ветка, `publishDraft` /
`refreshPublication`, уже использует известный target, проверку перед
POST и Refresh versions при неизвестном исходе. После GET она показывает
текущее состояние с отдельным статусом неопределённости. Этот путь
покрыт TASK-148, а TASK-150 добавляет защиту от Save/Publish на
подтверждённо недоступном Draft. TASK-151 сохраняет scope при
повторе начального GET и отсеивает запоздалый результат generation guard.

[Маршруты](../../internal/configurationversion/handler.go) и
[Service](../../internal/configurationversion/service.go) подтверждают
scope workspace/configuration. POST /versions создаёт следующую
Version без идемпотентного ключа или связи результата с запросом клиента.
GET /versions возвращает состояние всех версий данного Configuration.
POST /versions/{id}/publish принимает только Draft и атомарно заменяет
текущую Published Version с архивированием предшественника. Archive также
может переходить из Draft непосредственно в Archived. Чтение lifecycle
факта не устанавливает автора или исход конкретного POST. Публичный
маршрут чтения одной версии или операции отсутствует. Для проверки
родителей доступны существующие scoped GET
[Workspace](../../internal/workspace/handler.go) и
[Configuration](../../internal/configuration/handler.go), включая list.

Локальный probe `node ../task152-design-proof/reproduce.cjs` из task
worktree выполняет фактический baseline Studio JS через существующий
Node harness с disposable API fixtures. Никаких запросов к действующим
инстансам. Сценарии:

1. New Workspace and Configuration, валидные POST/PUT до финального
   Publish. Два запуска получают один и тот же HTTP 503. В одном fixture
   Draft #3 всё ещё Draft, в другом Publish уже применён и #3 Published.
   В обоих нет прямого handoff, scoped versions GET или отображения ID.
2. New Configuration in existing Workspace, валидные POST/PUT и
   потеря ответа после перехода Draft #3 в Published. При альтернативном
   запуске конкурентная архивация возвращает typed
   `409 version_not_publishable`. Оба оставляют только общий путь через
   Dashboard, без чтения точной версии.
3. New Draft in existing Configuration, серверный fixture создал Draft #3,
   но ответ потерян. Немедленная повторная активация блокируется.
   После явного `I checked Dashboard — start another action`, повторного
   выбора тех же родителей и явного submit fixture создаёт Draft #4.
   Между двумя POST Studio не выполняет scoped versions GET.
4. Existing Publish Draft защищён существующим
   [регрессионным набором](../../internal/configurationstudio/studio_test.js)
   с потерянным ответом, ошибкой Refresh, состояниями Draft/Published/Archived
   и новым явным подтверждением перед следующим Publish.

### Границы исходов

| Сигнал | Что можно считать доказанным |
| --- | --- |
| Валидный scoped 201 или 200 с подходящей identity и состоянием | Соответствующая операция подтверждена сервером. Для Publish полная identity сверяется с известной версией. |
| Подтверждённый scoped отказ, например `404 configuration_not_found` или `409 version_not_publishable` | Конкретный запрос отклонён. Typed lifecycle rejection запрещает трактовать версию как доступный Draft для действий. Состояние читается отдельно. |
| Сетевой сбой, потеря/таймаут ответа, 5xx, некорректный или чужой success payload | Результат операции неизвестен. Возможны отсутствие эффекта и успешная мутация с потерянным ответом. |
| После ошибки свежий scoped GET показывает Draft, Published, Archived или недоступность | Известно наблюдаемое состояние точной версии, если её identity подтверждена. Published/Archived не доказывают, что именно этот POST сработал, а Draft не гарантирует, что более ранняя операция ещё не завершится. |
| ID неизвестен после неполученного 201 | Наблюдается набор кандидатов в Configuration. Совпадение имени, номера, времени или единственная новая версия не доказывают принадлежность исходному POST. |

### Design recommendation — SPLIT REQUIRED

**Срез A, рекомендуемый следующий шаг TASK-152.** Только финальный Publish
в Create and publish, после подтверждённых parent/Draft create и Listener
PUT. Оба режима используют один и тот же переход. Сохранять на текущей
операции проверенные Workspace ID, Configuration ID, Version ID, number и
валидный createdAt. Оставить их и исходные поля видимыми при ошибке.
Предлагать явный read-only **Check saved version** через существующий
scoped GET. Показать точный факт Draft, Published, Archived/Validated,
unavailable либо ошибку чтения отдельно от исхода POST. Данные не должны
автоматически открывать редактор или подменять введённые поля.

При подтверждённом Draft дать явный **Open recovered Draft**. При открытии
повторно проверить ту же identity и Draft state, восстановить выбор
родителей из авторитетных GET и использовать существующий editor handoff.
Прямое присваивание select из TASK-149 недостаточно, в этих режимах
родительские maps могут быть пустыми или не содержать новые объекты.
При открытии редактор получает текущие сохранённые значения, а сверка
сама по себе оставляет локальные поля. Любой последующий Publish проходит
обычные freshness check и отдельное подтверждение. Смена данных сервера
между проверкой и новой операцией остаётся возможной без CAS.

**Критерии A**

1. 503 или потерянный ответ финального POST при подтверждённом Draft
   оставляет идентификаторы и ввод в форме. Сверка делает GET, не повторяет
   создание, Listener PUT или Publish. Пока авторитетное чтение недоступно,
   доступны повтор чтения и явный выход из текущего действия.
2. Для точного Draft успешное чтение предлагает открыть только его.
   Для Published, Archived, Validated, scoped absence, повторно
   использованного ID или смены createdAt редактирование не предлагается.
   При наблюдаемом Published/Archived после неоднозначного POST исход этого
   POST не превращается в успех. Typed отказ остаётся отказом.
3. Даже если запрос отменён и ответ всё равно получен, устаревшие scope,
   mode или поколение операции не меняют новый экран, выбор или фокус.
   Повторное нажатие во время чтения не дублирует GET. Проверить EN/RU,
   клавиатуру и статус фокуса.
4. Нормальные пути Create и Publish сохраняются. TASK-149 exact open,
   TASK-150 stale guard и TASK-151 discovery retry остаются покрыты
   существующими регрессиями. Добавляются targeted Node cases и локальный
   smoke опубликованного поведения будущего среза. Обновить зеркальный
   Quick Start и состояния только при фактической реализации.

**Срез B, отдельное решение Owner.** Потеря подтверждения POST /versions
до появления доверенной version identity. Первая возможная узкая граница —
Draft-only в уже выбранном Configuration. Предложить только scoped
чтение списка и явный самостоятельный выбор существующего Draft после
проверки. Показать состояние и неопределённость раздельно, не объявлять
найденную версию результатом этого POST. Отдельно согласовать условия
выхода из незавершённого Create до предложения новой операции. Потеря
ответов на создание Workspace или Configuration, поиск родителей и
ранние ошибки Listener PUT требуют отдельного bounded intake.

Срезы материально различаются. A восстанавливает известный immutable
target и уже имеет scoped read contract. B располагает списком с
неизвестной причинностью и требует отдельного UX решения о повторном
создании. Они могут поставляться независимо. Backend, Runtime и
архитектурные источники изменений не требуют. Phase 2 не авторизована до
отдельного выбора Owner по split.

### PROCESS-002 applicability

Task record, task index, current-state и project context фиксируют
текущий Phase 1. Capability не изменилась. ADR, ARCH, DP,
`spec/decisions.md`, MASTER_PLAN EN/RU, Quick Start EN/RU, корневой README
и CHANGELOG неприменимы к этому design gate. Нового продуктового или
архитектурного контракта не принято.

### Phase 2 — Owner scope decision and implementation contract

Owner одобрил только A, восстановление известного Draft после ошибки
последнего Publish в Create and publish. B (потерянный Create response)
отложен. task worktree `bin/task152-design` продолжен на локальной ветке
`feature/task-152-known-draft-recovery` с тем же immutable baseline
`c9af5e1568a2f55efa282231ce8dc418013ff69e`. Phase 1 manifest и verdict
сохранены в историческом envelope. Повторный architecture change не
требуется: реализация использует существующие scoped GET и lifecycle.

- **Task Mode:** Implementation. Оба режима Create and publish охватывают
  один общий финальный Publish после подтверждённых Draft create и Listener
  PUT. Успешные пути, ранние ошибки и Publish существующего Draft сохраняются.
- **Definition of Done:** критерии A выше, включая точную identity,
  отдельный outcome POST и observed state, явный scoped Check saved version
  и свежую проверку перед Open recovered Draft. Ни один recovery action
  не выполняет запись. Последующий Publish использует обычный freshness
  check и отдельное подтверждение.
- **Out of Scope:** B, промежуточный Listener PUT, API, Runtime, TASK-131,
  generalized recovery и соседние задачи.
- **Verification Plan:** focused Node regression для Draft, Published,
  unknown, mismatch, definitive lifecycle rejection и stale response;
  полные Node/Go checks и EN/RU browser smoke; PROCESS-002, exact manifest,
  Independent Review и STOP у Commit Gate.


### Phase 2 — PROCESS-002 applicability

Task record, task index, current-state и project context обновлены для
среза A. Quick Start EN/RU синхронизирован для операций Check saved version
и Open recovered Draft, CHANGELOG отражает пользовательское исправление.
MASTER_PLAN EN/RU неприменим, границы milestone и зависимости сохраняются.
ADR, ARCH, DP и `spec/decisions.md` неприменимы, архитектурный контракт
сохраняется. Корневой README неприменим, запуск и обзор продукта прежние.


## Owner Acceptance Closure

6 декабря 2026 года Owner принял опубликованный срез A.
**Owner Acceptance — Accepted.** Основание — явный вердикт Owner по
сценариям A, B и C.

[PR #164](https://github.com/dsdred/universal-websocket-platform/pull/164)
смёржен в `main` как `26330795338deb2dd59fc1e821c282f4c299545e`.
Второй родитель — реализация `f77c8aa4ce37f238a221dabff133076252516c84`.
Дерево обоих коммитов совпадает,
`e7918e782dc4689fa46e16907fc06326e9174d73`.

### Контракт документационного закрытия

- **Task Mode** — Documentation-only. **Why Now** — Owner принял
  опубликованный срез A.
- **Recovery anchor** — TASK-152, ветка `codex/docs/task-152-owner-acceptance`,
  worktree `bin/task152-owner-closure` и опубликованный baseline выше.
- **Definition of Done** — зафиксировать вердикт и границы ручной проверки
  B, отдельно привести автоматизированные результаты, синхронизировать
  навигацию и передать точный документационный diff на независимую проверку.
- **Scope** — этот record, `docs/tasks/README.md`, `spec/current-state.md`
  и `.ai/PROJECT_CONTEXT.md`. Код, тесты, API и Runtime вне среза.
  Шесть посторонних правок исходного worktree сохраняются побайтово.
- **Verification Plan** — сверить формулировки с вердиктом Owner, проверить
  Git-идентичность публикации, исторический envelope, ссылки, точный
  file set и manifest. Повторить опубликованные UI Node suites и сверить
  сохранённый автоматизированный smoke.
- **PROCESS-002 Applicability** — task record, индекс, current state и
  project context фиксируют принятый срез. MASTER_PLAN EN/RU неприменим,
  поскольку границы milestone, зависимости и план работ сохраняются.
  ADR, ARCH, Design Proposals и `spec/decisions.md` неприменимы, поскольку
  архитектурных и design-изменений нет. Quick Start EN/RU, корневой README
  и CHANGELOG неприменимы, поскольку поведение и состав релиза сохраняются.
- **Size Guard и роли** — четыре документа, одна цель. Documentation Agent
  синхронизирует состояние, Tester проверяет доказательства, Reviewer
  независимо проверяет документационный subject, Coordinator ведёт gate.
  STOP у Commit Gate. Staging, commit, push и merge не разрешены.
  Срез B и TASK-131 остаются отложенными и не активируются.

### Ручная проверка Owner

| Сценарий стенда | Что проверялось | Вердикт Owner |
| --- | --- | --- |
| A — 503, точная версия в Draft | Check saved version показывает Draft. Open recovered Draft открывает сохранённую версию. | PASS |
| B — 503, точная версия уже Published | Check saved version показывает Published при неизвестном исходе исходного Publish. Открытие Draft не предлагается. | PASS по UI |
| C — Draft становится Archived между Check и Open | Check saved version показывает Draft. После архивации из controls Open recovered Draft заново читает состояние и не открывает редактор. | PASS |

**Ограничение B.** Отдельный JSON-журнал ручного запуска Owner не предоставлен.
Ручной PASS относится к UI. Сетевые запросы и отсутствие записей или
автоповтора Publish для этого ручного запуска отдельно не подтверждены.

### Автоматизированная проверка и CI

- Подготовка стенда на том же опубликованном baseline включала 6 успешных
  сценариев headless Edge, A–C в обоих режимах Create and publish. В каждом
  сценарии был один начальный Publish с ответом 503. Восстановление
  отправило четыре GET в A и C и один GET в B. Автоматизированный снимок
  сети браузера и журнал стенда показали ноль записей и ноль автоповторов
  Publish на этапе восстановления. Архивация C записана как отдельная
  операция fixture. Эти данные относятся к автоматизированным запускам.
- Для PR #164 сообщено о результате `go-ci` PASS. Это результат CI
  опубликованной реализации.

## Recovery Evidence Envelope

### Admission

База и чистота изолированного worktree подтверждены перед созданием записи.

### TASK-152 — Phase 1 Verification and Independent Design Review

Target branch `docs/task-152-studio-recovery-design`, exact baseline/HEAD
`c9af5e1568a2f55efa282231ce8dc418013ff69e`. Read-only `ls-remote`
подтвердил тот же live `refs/heads/main`. Object format `sha1`.
Manifest `63d584ec751a67d1316856f1f06466ae5a28b448`. Ordered rows:

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | 547f97ddb1880b8be4c812d82a242398a0230d2a
docs/tasks/README.md | full | present | 100644 | dc8b05eb3964032b08b8b5364a9a639687d744b8
docs/tasks/TASK-152-STUDIO-DRAFT-RECOVERY.md | task-record-v1 | present | 100644 | dee0564fc13d91d4a66f6eacb56cb8f353ce21d0
spec/current-state.md | full | present | 100644 | 17e1a1ff24ac2168690cbebb9630f02a0ea4a519
```

- **Verification — PASS.** Пять baseline probes воспроизвели четыре исхода
  финального Publish и дубликат после потерянного Create acknowledgement
  и нового явного submit. Это симуляция transport/API через исходный Studio
  JS, с отдельной проверкой реальных Go handlers и lifecycle. Четыре Node
  suite — 202/202 PASS. `go test -buildvcs=false -mod=readonly -count=1`
  для `configurationstudio`, `configurationversion`, `configuration`
  и `workspace` — PASS. Browser smoke реализации не применим на Phase 1.
- **PROCESS-002 и Scope Audit — PASS.** 17 локальных ссылок, CRLF-aware
  diff check и exact byte manifest проверены. Required 4, Questionable 0,
  Removable 0. Production/test paths не изменены. Шесть прежних правок
  подтверждены побайтово, исходный fingerprint
  `d247a12d68547c07e5cd15ea0dfed8ff2f42bc40`.
- **Independent Design Reviewer — Approved**, 0 blocking, 0 non-blocking
  findings для exact manifest. Независимо подтверждены baseline,
  пять probes, четыре документа, применимые ADR/ARCH и разделение
  решения A/B. Для будущих регрессий Reviewer выделил отсутствующий
  createdAt, противоречивый GET после typed lifecycle rejection и
  различие между выходом из действия и повторным POST.
- **Coordinator Phase 1 decision — SPLIT REQUIRED.** Известный Draft после
  финального Publish и отсутствие надёжной identity при потерянном 201
  требуют разных пользовательских контрактов. Рекомендуется срез A.
  Первый незавершённый checkpoint — отдельное решение Owner о scope
  реализации. Production work, stage, commit, push и merge не выполнялись.
  TASK-131 остаётся Deferred. Другие задачи не активированы. STOP.

### TASK-152 — Slice A Verification, Independent Review and Coordinator Acceptance

Target branch `feature/task-152-known-draft-recovery`, exact baseline/HEAD
`c9af5e1568a2f55efa282231ce8dc418013ff69e`. Object format `sha1`.
Manifest `0724152df7e779d2e701d64bbf5363d165b05f37`. Ordered rows:

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | 00380d59b332924a1e914eb74b37610990be37f3
CHANGELOG.md | full | present | 100644 | f1ae76231bb137d075b15cdf3bbbf63275fe24b9
docs/en/quick-start.md | full | present | 100644 | 6e745958bb8c06bda1ac054d6b124c7ecec762dd
docs/ru/quick-start.md | full | present | 100644 | 53b8c0593000a57703c1b997e4c4992fa42c9c51
docs/tasks/README.md | full | present | 100644 | 8b22e59dbef6b5509b6e18361cca90587f106d75
docs/tasks/TASK-152-STUDIO-DRAFT-RECOVERY.md | task-record-v1 | present | 100644 | dfcc6b95f1ff11e5c61044e8e2a97e0667a90992
internal/configurationstudio/assets/control-language.js | full | present | 100644 | 7ba4d9220f9335bf61541a04b562bcafedf30fe8
internal/configurationstudio/assets/index.html | full | present | 100644 | 5d0392a252988e35c19be3ebb214f34e08bac553
internal/configurationstudio/assets/studio.js | full | present | 100644 | 83ff28f83e5b6af6e45fad701ca0abde91c78833
internal/configurationstudio/studio_test.js | full | present | 100644 | 67328b5e9f20e6dbceec8646b42615ce1c0d1d9c
spec/current-state.md | full | present | 100644 | 48e6a49032f3a5d49251603f2d4d18cd4d39da06
```

- **Implementation evidence:** при ошибке финального Publish после
  подтверждённого создания и Listener PUT Studio показывает известную
  identity. Check saved version выполняет scoped GET. Open recovered
  Draft проверяет родителей и точную identity свежими GET перед входом
  в Draft editor. Published/Archived, подтверждённая недоступность,
  неверная identity и ошибка чтения не разблокируют редактирование.
  Неоднозначный POST сохраняет статус неопределённости отдельно от
  наблюдаемого lifecycle. Повторный Publish возможен только через обычное
  явное подтверждение и freshness check.
- **Added Regression Tests:** 12 Node сценариев для обоих create modes,
  Draft, Published, lost response, ошибок и неподдерживаемого состояния,
  отсутствующей или изменённой identity, typed lifecycle rejection,
  свежей проверки открытия, запоздалого ответа и блокировки дубля GET.
  Full Control UI suite 214/214 PASS, focused stress 120/120 PASS.
- **Go verification:** `go test -buildvcs=false -mod=readonly -count=1 ./...`,
  `go vet -mod=readonly ./...` и `go build -buildvcs=false -mod=readonly ./...`
  PASS. Local Go race build с `CGO_ENABLED=1` недоступен: `gcc` отсутствует
  в PATH. Go production code не менялся. Verification PASS WITH LIMITATION.
- **Browser smoke:** headless Edge EN/RU PASS на точных Studio assets
  с изолированными loopback fixtures, скрипт
  `../task152-implementation-proof/browser-smoke.cjs`. EN: после 503 клавишей
  Enter проверены Draft, свежий read-only open и фокус на Draft picker.
  RU: после 503 показана наблюдаемая Published Version с неопределённым
  исходом запроса, без кнопки открытия. В обоих случаях 0 recovery writes.
- **PROCESS-002 — Synchronized.** EN/RU Quick Start и локализованные
  сообщения согласованы. Exact diff, 17 локальных ссылок и raw byte manifest
  проверены. Scope Audit Required 11, Questionable 0, Removable 0:
  три Studio assets, один Node test и семь документационных файлов.
  Шесть прежних правок сохранены побайтово, fingerprint
  `d247a12d68547c07e5cd15ea0dfed8ff2f42bc40`.
- **Independent Reviewer — Approved**, 0 blocking, 0 non-blocking findings
  для exact manifest. Независимо подтверждены 214/214 Node, scope,
  byte-level manifest, переходы и сохранность исходного checkout.
- **Coordinator Acceptance — Accepted** для exact subject. Первый
  незавершённый checkpoint — Commit Gate после отдельной команды Owner
  `Разрешаю коммит.`. Default Git newline filter при dry-run меняет семь
  файлов. Для всех 11 exact paths invocation-local `-c core.autocrlf=false`
  прошла проверка raw Git blob hash. После разрешения требуется реальная
  сверка staged tree. Stage, commit, push и merge не выполнялись.
  Срез B и TASK-131 отложены. Другие задачи не активированы. STOP.

### TASK-152 — Проверка документационного закрытия Owner Acceptance

Ветка `codex/docs/task-152-owner-acceptance`, exact baseline/HEAD
`26330795338deb2dd59fc1e821c282f4c299545e`. Object format `sha1`.
Manifest `086adeceb776f35a5728456aa054cc504df0802d`. Строки в порядке manifest:

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | ba00e75b8db765bcb22e326fc291ed10db33fd85
docs/tasks/README.md | full | present | 100644 | 5e4d581cde2e0d63008d8f390ee55c133136f93a
docs/tasks/TASK-152-STUDIO-DRAFT-RECOVERY.md | task-record-v1 | present | 100644 | 5266b00fe9a47f285a1368647618e8b656761876
spec/current-state.md | full | present | 100644 | 4b66b395cd5b82c188a8bcd6c6b037df79ace6eb
```

- **Verification — PASS.** Повтор `node --test internal/configurationstudio/*_test.js`
  из опубликованного checkout прошёл, 214/214. Сохранённые снимки шести
  автоматизированных прогонов сверены по baseline, состоянию fixture и
  счётчикам запросов. Ручной вердикт сверён с сообщением Owner, включая
  ограничение сценария B. Ручная проверка в этом срезе не повторялась.
  Подтверждены второй parent, равенство деревьев merge и реализации и
  побайтовая сохранность исторического envelope, SHA-256
  `514490967516d3be1b6913a7263185fb095faa7628bc85b09764fb44c35c584c`.
- **PROCESS-002 и Scope Audit — PASS.** Требуются четыре документа,
  Questionable 0, Removable 0. Проверены пять добавленных локальных ссылок,
  exact file set, отсутствие staged paths и `diff --check` с
  `core.whitespace=cr-at-eol` для сохранённого соглашения об окончаниях
  строк. SHA-256 всех шести посторонних правок совпали с исходными.
- **Independent Reviewer — Approved**, 0 blocking, 0 non-blocking findings
  для exact manifest. Независимо подтверждены область вердикта Owner,
  ограничение B, отделение автоматизированного smoke, навигация,
  сохранность исходных файлов и исторических записей.
- **Coordinator Acceptance — Accepted** для exact документационного
  subject. Первый незавершённый checkpoint — Commit Gate после отдельной
  команды Owner `Разрешаю коммит.`. Default Git newline filter в dry-run
  меняет три файла. При invocation-local `-c core.autocrlf=false` совпадают
  raw blob hashes всех четырёх файлов. После отдельного разрешения
  требуется сверка actual staged tree. Staging, commit, push и merge
  не выполнялись. Срез B и TASK-131 не активированы. STOP.
