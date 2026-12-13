# Текущее состояние

Опубликованная [TASK-162](../docs/tasks/TASK-162-RUNTIME-MANAGEMENT.md) подключает
один узел Control Service к управляемому in-process Runtime. Защищённые
Start, Stop, Runtime status и результат точной команды используют SQLite v3,
эксклюзивную execution generation Windows/Linux и локальный crash barrier.
Studio сохраняет ссылки TLS и API-ключа, Dashboard показывает запущенную
версию, Instance ID, Attempt ID и подтверждённый bind. Внешний клиент
использует WSS с проверкой сертификата и X-API-Key. Контракт развёртывания
описан в [DP-028](../docs/ru/design/DP-028-managed-runtime-pilot.md).

[TASK-161](../docs/tasks/TASK-161-OPERATOR-SECURITY.md) добавляет вход единственного оператора, CLI настройки, SQLite v2 и защиту Dashboard, Studio и Control API. Публичный GET /health показывает доступность Control Service. Сессии отзываются при перезапуске.

[TASK-160](../docs/tasks/TASK-160-PERSISTENT-CONFIGURATION-STORAGE.md) в отдельном worktree подключает SQLite для Workspace, Configuration и ConfigurationVersion. Штатный запуск требует `UWP_STORAGE_PATH` и ранее инициализированный локальный файл. Точная Published-версия доступна через Persistent Source. Статус проверок указан в записи задачи.

Опубликованная через [PR #172](https://github.com/dsdred/universal-websocket-platform/pull/172) [TASK-159](../docs/tasks/TASK-159-EDIT-CONFIGURATION-METADATA.md) позволяет
изменить имя и описание выбранной Configuration в Dashboard. GET ресурса выдаёт
ETag. Dashboard использует условный PUT с If-Match, чтобы не затереть параллельную
правку. Устаревший токен возвращает HTTP 412, безусловный PUT совместим с прежним
контрактом. Обновление сохраняет историю, текущий фильтр и ссылки на Draft.

[TASK-158](../docs/tasks/TASK-158-DASHBOARD-VERSION-HISTORY.md) опубликована через PR #171.
В Dashboard история выбранной Configuration отсортирована по номеру версии
по убыванию. Фильтр All / Draft / Published / Archived работает по загруженным
данным. Смена Workspace или Configuration возвращает All, а Refresh той же
Configuration сохраняет фильтр. Поддерживаются EN/RU и Open in Studio из Draft.

[TASK-157](../docs/tasks/TASK-157-OPEN-DASHBOARD-DRAFT.md) опубликована через PR #170.
Из строки Draft в Dashboard можно открыть точную версию в Studio. Studio свежими
GET проверяет родителей, ID и время создания версии, состояние Draft и загружает
сохранённые адрес, порт и таймауты Listener. Ссылка поддерживает прямой вход и reload.

В TASK-156 исправлена подстановка wildcard-адреса в Preview URL Studio, merge PR #169.
В TASK-155 добавлено отображение сохранённых таймаутов в Dashboard, merge PR #168.

[TASK-154](../docs/tasks/TASK-154-RETRY-CONFIGURATIONS.md) опубликована через PR #167. Studio повторяет загрузку Configurations в выбранном Workspace по отдельной кнопке и сообщает об отсутствующем Workspace.

[TASK-153](../docs/tasks/TASK-153-STUDIO-NAME-VALIDATION.md) опубликована через PR #166. В обоих режимах создания Studio проверяет видимые имена Workspace и Configuration до первой записи. Имена содержат 1–100 кодовых точек после обработки пробелов по правилам Go. При ошибке Studio показывает сообщение EN/RU у поля и сохраняет ввод.

[TASK-152](../docs/tasks/TASK-152-STUDIO-DRAFT-RECOVERY.md) — срез A опубликован через [PR #164](https://github.com/dsdred/universal-websocket-platform/pull/164),
merge `26330795338deb2dd59fc1e821c282f4c299545e`.
[Owner Acceptance — Accepted](../docs/tasks/TASK-152-STUDIO-DRAFT-RECOVERY.md#owner-acceptance-closure).
После ошибки финального Publish Studio читает состояние точной версии и
открывает её по явному действию, если версия всё ещё Draft. Восстановление
выполняет только чтения. Срез B отложен.
Документационное закрытие — `In Progress`. Актуальный gate определяется по Recovery Evidence Envelope.

[TASK-151](../docs/tasks/TASK-151-RETRY-DRAFT-DISCOVERY.md) опубликована через
[PR #162](https://github.com/dsdred/universal-websocket-platform/pull/162).
Studio повторяет чтение списка черновиков после ошибки, сохраняя выбранные
Workspace и Configuration. Повтор выполняется по запросу пользователя и
не отправляет мутаций.
[Owner Acceptance — Accepted](../docs/tasks/TASK-151-RETRY-DRAFT-DISCOVERY.md#owner-acceptance-closure).
Ручная проверка подтвердила восстановление после HTTP 503 и сохранение
несохранённого порта при Reload архивированного черновика. Браузер отменил
предыдущий запрос при смене Configuration, поэтому ручная проверка не
охватывала фактическую доставку его позднего ответа.

[TASK-150](../docs/tasks/TASK-150-STUDIO-STALE-DRAFT-PROTECTION.md) опубликована через
[PR #160](https://github.com/dsdred/universal-websocket-platform/pull/160).
Studio блокирует Save и Publish после подтверждённой недоступности открытого
Draft, сохраняя локальные значения и выбранную версию. Неопределённый исход
операции сверяется отдельно.
[Owner Acceptance — Accepted](../docs/tasks/TASK-150-STUDIO-STALE-DRAFT-PROTECTION.md#owner-acceptance-closure)
подтверждает два ручных сценария на `main`. После публикации Draft в другой
вкладке порт `19150` остался в форме после отказа Save listener, а Reload Draft
сохранил выбранную версию.

[TASK-149](../docs/tasks/TASK-149-OPEN-CREATED-DRAFT.md) опубликована через
[PR #158](https://github.com/dsdred/universal-websocket-platform/pull/158).
Studio открывает созданный Draft прямо из результата. Свежий scoped GET
подтверждает точный ID и состояние Draft. При ошибке открытия результат
создания остаётся доступным для повторного чтения.
[Owner Acceptance — Accepted](../docs/tasks/TASK-149-OPEN-CREATED-DRAFT.md#owner-acceptance-closure)
подтверждает открытие именно Draft v2 (#2), изменение Listener port на `19149`,
Save и Reload Draft на опубликованном `main`.

[TASK-148](../docs/tasks/TASK-148-PUBLISH-EXISTING-DRAFT.md) опубликована через
[PR #156](https://github.com/dsdred/universal-websocket-platform/pull/156).
Studio публикует выбранный сохранённый Draft через существующий scoped API.
Перед POST выполняется свежая проверка без атомарной гарантии против
конкурентного изменения. Предыдущая Published Version архивируется
сервером. Studio обновляет список, а при неизвестном исходе предлагает
явное чтение состояния. Публикация не запускает Runtime.
[Owner Acceptance PASS](../docs/tasks/TASK-148-PUBLISH-EXISTING-DRAFT.md#owner-acceptance-closure)
подтверждает переходы `Draft → Published` и `Published → Archived` в Dashboard.

[TASK-147](../docs/tasks/TASK-147-STUDIO-PER-FIELD-TIMEOUT-VALIDATION.md) добавляет
поэлементную валидацию таймаутов Studio в существующем Draft. При Save ошибки
видны рядом со всеми неверными полями, фокус переходит к первому. Исправление
очищает ошибку этого поля. Диапазоны, timeout PUT и защита от повтора после
неизвестного результата сохранены.
Реализация опубликована через PR #154. Owner подтвердил ручные проверки
отображения и очистки ошибок и сохранения таймаутов.
[Owner Acceptance PASS](../docs/tasks/TASK-147-STUDIO-PER-FIELD-TIMEOUT-VALIDATION.md#owner-acceptance-closure).

[TASK-140](../docs/tasks/TASK-140-CONTROL-LOCALIZATION.md) добавила EN/RU в локальные Studio (`/`) и Dashboard (`/dashboard`), PR #139.
[PR #140](../docs/tasks/TASK-140-OWNER-UX-CORRECTION.md) заменил выпадающий список кнопкой.
[Упрощение шапки](../docs/tasks/TASK-140-OWNER-HEADER-CLEANUP.md) оставляет на кнопке
только код текущего языка. Переходы между страницами доступны в основной навигации.
Выбор хранится в браузере, по умолчанию используется EN. Смена языка сохраняет
поля, выборы и обратную связь без API-запросов. Упрощение опубликовано в PR #141.
[TASK-142](../docs/tasks/TASK-142-RESPONSIVE-NAVIGATION.md) добавляет компактную
мобильную шапку с языком и меню. Desktop сохраняет боковую навигацию.
TASK-142 опубликована в PR #142, Owner PASS подтверждён.
[TASK-143](../docs/tasks/TASK-143-STYLED-CONFIRMATION-DIALOGS.md) добавляет
диалог EN/RU для внутренних переходов и сброса правок в Studio. При выходе
через браузер действует native beforeunload. TASK-143 опубликована в PR #143,
Owner Acceptance завершена, PASS 6/6 на 18144.
[TASK-141](../docs/tasks/TASK-141-CONTROL-THEMES.md) добавляет общую кнопку
Light/Dark в Studio и Dashboard. Тема следует настройке ОС, пока светлая
или тёмная тема не сохранена.
Переключение сохраняет правки Draft и не выполняет API-запросов. Статус
`In Progress` и точные gates фиксируются в task record.
Решение Owner по опубликованной версии см. в [Owner Acceptance Closure](../docs/tasks/TASK-141-CONTROL-THEMES.md#owner-acceptance-closure).

[TASK-138 — Studio UI Owner Acceptance](../docs/tasks/TASK-138-STUDIO-OWNER-ACCEPTANCE.md) —
Owner functional PASS: 12/12 ручных сценариев на Control Service 18139,
собранном из опубликованного TASK-139. Документационный gate и точное evidence —
в task record. Статусы последующих UX-задач указаны выше.

[TASK-139](../docs/tasks/TASK-139-LISTENER-VALIDATION-UX.md) опубликована через PR #137,
merge `aa5326353f0042956cbb313bff1dc60b093fef12`, P10/P10R PASS.
Studio показывает ошибки listener host/port рядом с полями; Studio и Control API
отклоняют числовые имена с точками, если это не корректный IPv4.
TASK-134 локально вне main, TASK-131 DEFERRED, TASK-102 untouched. ADR0005 Draft;
Gate 11 OPEN; Stage B/B1/B2, Production C2/C3 и C2-Exposure Not Activated.

[TASK-137](../docs/tasks/TASK-137-EXTENDED-DRAFT-EDITING.md) опубликована через PR #136,
merge `a41e1569710b0245de584919cea2ed1d610d87ad`, terminal P10/P10R PASS.
TASK-134 локально вне main, TASK-131 DEFERRED, TASK-102 untouched. ADR0005 Draft;
Gate 11 OPEN; Stage B/B1/B2, Production C2/C3 и C2-Exposure Not Activated.

[TASK-136](../docs/tasks/TASK-136-EXISTING-DRAFT-MANAGEMENT.md) присутствует в main через
PR #135, merge `0dfd13bf49db2a3bd63d03111f46cedcb07261d7`, source
`10cdb543ffc4f10749cfe6f8699a1a8a68f9a191` (local Git ancestry). Owner сообщает terminal PASS; fresh remote/CI/
Publisher certification этой задачей не заявляется. Historical record неизменён.
Listener host/port можно сохранять в существующий Draft; revision/ETag/CAS нет.

[TASK-135](../docs/tasks/TASK-135-STUDIO-EXISTING-CONFIGURATION.md) опубликована через
PR #134: source `371d33d9fcc1ff0f74f8c8fd341c78c73a43a34f`, merge
`3683b7734a692a97ea8b423cc6bba9376a9976ef`, source/merge tree
`5a94ad88a7dc6a9b505b1a55dac3c6d5ff9bac81`. Native P10/P10R135001 PASS;
PR CI44103952132 и post-merge CI44104448561 SUCCESS, включая race.
Historical task record неизменён; три режима создания остаются доступны.

[TASK-132](../docs/tasks/TASK-132-PRODUCTION-RUNTIME-OBSERVATION-DESIGN.md) design-only
изменения присутствуют в main через PR #132, merge
`f408dc2735589e53c009662c4fc2110f6c083bd7`. ADR-0005 Draft; это не production
observation admission. Historical task record сохранён.

[TASK-130](../docs/tasks/TASK-130-README-NAVIGATION-CLEANUP.md) README navigation changes are present in main:
source `3bd2e6a1c162bd76c632153aa9c62e7c11f68176`, PR #131 merge
`88fb333453ab9563285d65cd44a8b0a4019f447a` by local immutable Git metadata.
Owner reports terminal P10/P10R PASS; this intake does not reconstruct fresh
remote/CI/Publisher ownership evidence. Historical TASK-130 record unchanged.

[TASK-129](../docs/tasks/TASK-129-README-DOCUMENTATION-REFRESH.md) завершила documentation
publication: source `9bfa286011185f0658438a72c19298fac7d51498`, PR #130 MERGED
как `ed0592c87c872427fcaa783a72c43140ebd0e873`; P10/P10R-129-001 PASS,
CI `43755384997` и `43755613965` SUCCESS. Terminal
`Consumed(P10) / NoneTerminal / Unissued`. Historical record сохранён.

[TASK-128](../docs/tasks/TASK-128-VIKING-BRANDING.md) завершила branding publication:
source `923e64c710460479ab64b8428f81bd5d0d51fb1e`, PR #129 MERGED как
`f0a05eb29cf1b34b4c48dc3d7b675e3e517bfe9a`, source/merge tree
`727e7b19784a451107db14f6ae32fb6fe5a4c85c`; P10 и P10R-128-001 PASS.
Terminal `Consumed(P10) / NoneTerminal / Unissued`. Historical task record сохранён.
Обе страницы `/` и `/dashboard`
используют отдельный Viking portrait PNG 128x128 RGBA в sidebar размером 40px и helmet
favicon ICO с exact 16/32/48 frames (`/favicon.ico?v=128`). Дополнительно embedded
GET предоставляет Windows ICO с genuine 256x256 full-face frame для будущего shortcut
(не устанавливается) и full branding PNG 1254x1254. Portrait прозрачен; favicon/full logo
сохраняют исходный непрозрачный navy background. Начальный missing-face blocker
архива снят отдельным Owner portrait; T128-ASSET-002 READY. Четыре exact GET
branding resources используют MIME/CSP/nosniff и `Cache-Control: no-cache`.
В CSP добавлен только `img-src 'self'`; остальные ограничения сохранены.
Это presentation-only scope: API, JavaScript flows и Runtime не меняются.

[TASK-127](../docs/tasks/TASK-127-UWP-CONTROL-UI.md) завершила publication: source
`d19d7a112abc51725d0154e918c94f4793e9e265`, PR #128 MERGED как
`f37e523eab143ad9cec5c1281aae716d89438f5e`, source/merge tree
`828917196a0134914d19982b1275a02e144dee4b`; P10 и P10R-127-001 PASS.
Terminal `Consumed(P10) / NoneTerminal / Unissued`. Historical task record сохранён.
В исходном срезе TASK-127 встроенный GET-only `/dashboard` показывает фактическую доступность Control Service,
Workspace -> Configuration -> Versions, state, listener host/port и available updatedAt.
Общая responsive Slate Blue оболочка сохраняет Studio `/` и create/publish flow.
На момент этого этапа поддерживался trusted localhost/same-origin. Текущая граница доступа определена в ADR-0007. Manual Refresh
без polling/probes; loading/empty/offline/error/unsupported states. Unsafe uint64 IDs
отклоняются до вывода и дальнейших запросов; raw JSON и secret references скрыты.
Время получения данных в браузере отделено от resource updatedAt. `/health` подтверждает
только Control Service; Published != Running. Runtime, Connections и Diagnostics
unavailable: HTTP GET API отсутствуют. Branding не расширяет эти возможности.

[TASK-126](../docs/tasks/TASK-126-STAGE-B-TRANSPORT-REFINEMENT.md) завершила Design-only
publication: source `16f91f1f0ba42d2a4309be1bb856a859445436cf`, PR #127 MERGED как
`e5975d5a36cd4c1e431ad76d0629275f17ceab81`, source/merge tree
`f622b8ef07af7c94f4a7c4115532db6e68061196`; P10R-126-001 PASS.
Terminal `Consumed(P10) / NoneTerminal / Unissued`. Historical task record
сохранён. Design refinement не является transport/TLS/runtime или production-trust
proof и не активирует Stage B, trusted provisioning или production composition.

[TASK-125](../docs/tasks/TASK-125-C2-BOUNDED-TRANSPORT.md) опубликована: Stage A strict
DTO codec/HTTP projection с fake admission capabilities; source
`13311d957cccd479c456bab9635c382f3cbdd28b`, PR #126 MERGED как
`f537d5eceafede6eec1e168c1db4acfdc57ccc2c`, source/merge tree
`70c09e554c2942a86e3dd0c47be2b26fde318e38`; P10R-125-001 PASS.
Terminal `Consumed(P10) / NoneTerminal / Unissued`. Historical TASK-125 record,
A+B Size Guard STOP и recovery limitations сохранены; isolated Stage A evidence
не является E09 ingress/E10 TLS или production trust proof. TASK-102 не затронута;
Issue #121, Stage B implementation, production C2/C3 и C2-Exposure Not Activated;
Gate 11 OPEN.

[TASK-124](../docs/tasks/TASK-124-C2-EXPOSURE-ADMISSION-CORE.md) опубликована: source
`f3431910376dd83e3afa864612630e929c3d5bb7`, PR #125 MERGED как
`cc1fd9cdc0b915b3681352242712734be1dc10d3`, source/merge tree
`2dc648bff7959907b285723843ef35af1a02193d`; P10R-124-001 PASS.
PR CI `43240535796` и post-merge CI `43241061741` SUCCESS, включая hosted Linux
race/tidy/module guards; terminal `Consumed(P10) / NoneTerminal / Unissued`.
Isolated admission/resource core не является transport/production proof.
Historical TASK-124 record сохранён. TASK-102 не затронута; Issue #121,
production C2/C3 и C2-Exposure Not Activated; Gate 11 OPEN.

[TASK-123](../docs/tasks/TASK-123-RUNTIME-DIAGNOSTICS-C2-EXPOSURE-READINESS.md) завершила
Design-only publication M123-002: source `19743ee1630c906c6f1388a95d80b43e188cadf1`,
PR #124 MERGED как `448f1e13a23db64bcb73b70b6ff6056ffd8e8ccb`, source/merge tree
`c1f5d4f478d7efc889c925abf0da6d3e779f946d`; P10R-123-001 PASS.
PR CI `43048492597` и post-merge CI `43048831584` SUCCESS; terminal
`Consumed(P10) / NoneTerminal / Unissued`. Accepted design не повышает DP Draft
и не является runtime E01–E16/P01–P08 proof. Historical TASK-123 record сохранён.
Transport, trusted provisioning и production composition остаются отдельными prerequisites.

[TASK-122](../docs/tasks/TASK-122-RUNTIME-DIAGNOSTICS-C2-BINDING.md) завершила isolated
C2-Binding publication: accepted source
`7881d66cfe7e4bcd1c5eba7e8e8a5ae50385ae54`, PR #123 MERGED как
`6fb5b02bbff3186db86e26cb946be4b24095edfd`, source/merge tree
`4a39c852b2467ac4e2071387eeaab821fc213c63`. Publication Gate и independent
P10R-122-001 PASS; PR CI `42996024425` и post-merge CI `42996472196` SUCCESS,
все семь verification steps, включая hosted Linux race и tidy/module guards.
Publication terminal `Consumed(P10) / NoneTerminal / Unissued`. Isolated B01–B08
не доказывают production exposure или P03–P05/P07/P08; original task record и
historical platform limitations сохранены. Production C2/C3 и C2-Exposure не активированы.

[TASK-121](../docs/tasks/TASK-121-RUNTIME-DIAGNOSTICS-C2-BINDING-DESIGN.md)
завершила design publication: accepted source
`dc36e85d4de5b0c22f97ad4e3f2599905a5cc94c`, PR #122 MERGED как
`0bf83bd394071f4ca9a6c102201a2f117acec819`, merge tree
`76ad378ef6b8c6b31b4dba98e7ca538666ececcb`. Publication Gate PASS и independent
P10R PASS. TASK-121 выбрала Lifecycle Owner, private per-attempt mailbox binding,
immutable launch dependency copy и exact-attempt revocation boundary; она не
активировала production C2/C3 или C2-Exposure.

[TASK-120](../docs/tasks/TASK-120-RUNTIME-DIAGNOSTICS-PULL.md) завершила publication:
accepted source `40e90d82599fd42ef9bf7fa967a83575829db603`, PR #120 MERGED как
`da0ea8c8f8c0c5f412171bbc59c2cb35cbb3c63b`, source/merge tree
`fb7c36f7909787f7b47fc5a144048f78aaf1b16f`. Required `go-ci` SUCCESS и
P10R-120-001 PASS; publication terminal `Consumed(P10) / NoneTerminal / Unissued`.
Isolated C2-Pull реализован и опубликован с зафиксированными Windows race NOT RUN,
sandbox regression и CRLF-only tidy limitations; они не являются production C2 proof.

[TASK-119](../docs/tasks/TASK-119-RUNTIME-DIAGNOSTICS-PULL-INTAKE.md) завершила publication:
source `4623505b62ab126ebf2fe029de754f42faee1bb4`, PR119 MERGED как baseline
`ac021e9402f37d60ab826f100534c88415c08a21`, source/merge tree
`3e2cbd14e653e617af538af79d24b770fddd3dad`. Original native terminal P10/P10R PASS
read back при intake TASK120; original backing payload SHA256 совпал с receipt.
Publication terminal `Consumed(P10) / NoneTerminal / Unissued`; task refs отсутствуют,
clean synchronized main доказан до подготовки TASK120. Immutable TASK119 record и
его historical projected In Progress сохранены; это не active work/новая authority.

[TASK-118](../docs/tasks/TASK-118-PROJECT-STATE-ROADMAP-RECONCILIATION.md) завершила publication:
source `b3817e6492d2b633fbbb09ae6760939ea3e493ba`, PR #118 MERGED как
`24f829e60a83976bb89f9e9166a6e752eecbc01d`, reviewed/merge tree
`b44fa1bf281d4d9241f9b160f6edbd103051d8ae`. Original source P10 и отдельный
P10R-118-001 PASS read back при TASK-119 intake; transaction terminal
`Consumed(P10) / NoneTerminal / Unissued`. PR CI40927444923 и post-merge CI40927836360
SUCCESS attempt1 по original terminal evidence. Fresh remote/API подтверждают exact
merge и отсутствие TASK-118 refs; clean synchronized main проверен до intake.
Immutable TASK-118 record сохраняется; его projected In Progress не active barrier.

[TASK-116](../docs/tasks/TASK-116-RUNTIME-DIAGNOSTICS-OPERATIONAL-INTEGRATION-DESIGN.md) —
исторически CA-116-001 Accepted; source `6eb81e2738b9c7d394f31f0f1c417d13b217b989`,
[PR #116](https://github.com/dsdred/universal-websocket-platform/pull/116) MERGED как
`d4042fd44852930f066921b5557b63ce682bb7be`, reviewed/merge tree
`368832b6463d900e9de59ab079065d2af4f805ba`. Original native source P10 и независимый
durable P10R-116-001 PASS подтверждены TASK-118 audit; publication завершена:
`Consumed(P10) / NoneTerminal / Unissued`. PR CI40469349689 SUCCESS;
post-merge CI40469617734 attempt1 FAILURE сохранён, отдельно разрешённый attempt2
SUCCESS на исходном exact merge, все семь verification steps (включая hosted Linux
race/tidy/module guards). Поздний PASS не устраняет historical failure evidence.

[TASK-117](../docs/tasks/TASK-117-MANAGED-STOP-ADMISSION-TEST-CORRECTION.md) —
исторически CA-117-001 Accepted, отдельная test-only correction actual managed Stop
admission acknowledgment вместо scheduler-yield budget, без production changes.
Source `e692cb4ab75d1751fa8118eb24cf78960bf576ce`,
[PR #117](https://github.com/dsdred/universal-websocket-platform/pull/117) MERGED как
`411afde4004970481356170834880b88cfd560d0`, reviewed/merge tree
`cfa76741d5c9895fd26739fd6c47a6b24a129eaa`. PR CI40543158222 и post-merge CI40707937041
SUCCESS, attempt1. Отдельный native P10/P10R-117-001 PASS подтверждён независимо;
publication завершена. TASK-116/117 task refs удалены, clean synchronized main
подтверждён перед intake TASK-118. Их immutable records и historical evidence сохранены.

Опубликованный TASK120 предоставляет isolated C2-Pull New(Reader)/View.Poll,
fixed64 detached batch, shared outer TryLock, one C1 Drain и guarded clearing.
Опубликованный TASK121 определяет C2-Binding design. TASK122 реализовала только
изолированные allocation/private binding/exact-attempt Poll/retirement semantics;
production composition, consume authorization, scheduling/deployment/retention,
C2-Exposure и C3 остаются Not Activated. DP027 Draft/Partial, DP009 Draft; Gate11
OPEN; Windows/native TASK102 qualification отсутствует, Architecture B/PoC inactive.

Нижеследующие записи предыдущих задач сохраняют historical context. Их closure-time
запреты и projected `In Progress` не являются текущей task или новым разрешением;
актуальные outcomes определяются exact evidence, а не такими историческими labels.

[TASK-115](../docs/tasks/TASK-115-RUNTIME-DIAGNOSTICS-CONSUMER-CORE.md) accepted/published isolated C1:
source `64ba98cc29ede69701bf4c9b74a4b687cbe0138c`, PR #115 merged as baseline
`008a170e1c87aaa0195140c42ad740f2c968a340`, reviewed/merge tree
`36c5f5dfbd6d2bd0a0977454ba11e28c86b1597c`. Fresh TASK116 Git/GitHub readback confirms
publication. PR CI40368793585 and merge CI40369135821 passed all seven required steps,
including Linux race/tidy/module guards; independent durable P10R115001 final readback
PASS completed original transaction, Consumed(P10)/NoneTerminal/Unissued, no replay.
C01–C16 scope/limitations preserved, including C06/C14 composition, unknown producer
drops, NoItem != proven empty, no retry/durable/lossless/hard sink termination.
Historical local race/CRLF/parallel limitations remain; no Windows/native qualification.
C1 publication did not activate C2/C3 or close Gate11; this task permits design only.

[TASK-114](../docs/tasks/TASK-114-RUNTIME-DIAGNOSTICS-CONSUMER-DESIGN.md) accepted/published design:
source `7854e6cb036da9a33af6ef6113b3fd85075ffa31`, PR #114 merged as baseline
`192cb117a10568b309a1d6d454f47424a68dbb64`, reviewed/merge tree
`58cb01f37e87b17dbe5a7c37a711365934e0db41`. Fresh TASK115 Git/GitHub readback confirms
publication; PR CI40268968095 and merge CI40269104229 passed all seven required steps,
including hosted Linux race/tidy/module guards. Independent durable P10R114001 PASS.
Historical readiness alone did not activate C1; current separate Owner gate does.
No consumer production exposure, Windows/native qualification or stronger guarantee.

[TASK-113](../docs/tasks/TASK-113-RUNTIME-DIAGNOSTICS-WIRING.md) accepted/published Host/Bootstrap wiring:
source `de31f470c1cbda1120fbd3bf936adc7be7ae7735`, PR #113 merged as baseline
`fd739a87a602229293c41f50c23a7854b2b5e90f`, reviewed/merge tree
`5ccf33277d989c92334f810950c51098060761a4`. Fresh TASK114 Git/GitHub readback
corroborates publication. PR CI40231156241 and exact-merge CI40231433375 passed
Linux race/tidy/module guards; independent durable P10R113001 readback PASS.
Historical evidence preserved; this is no new consumer/Windows/native qualification
or implementation authority. Existing legacy blocking/cleanup/proof limits remain.

[TASK-112](../docs/tasks/TASK-112-COMPONENT-LOCAL-DIAGNOSTICS.md) published component hooks: PR #112 merged, source
`8ae8028a508bfb8ce44393f1712864a1875318cb`, merge/historical baseline
`324a97776dc7f522c13bee5e19607505c9c40548` (fresh Git/GitHub readback TASK113).
Historical Acceptance/integrity preserved; publication creates no new authority.

[TASK-111](../docs/tasks/TASK-111-RUNTIME-DIAGNOSTICS-INTEGRATION-DESIGN.md) accepted/published design,
source `e4ab6fececbeb6de00fdfb9134c5cd42256f8620`, PR #111 merged as historical baseline
`358248de65860a65746b8338c164dedde2b29283`, reviewed/merge tree
`87ddbe224aaaab920e3a5d42d68d7abd22cd96d1`. PR run40182631784 and exact-merge
run40182784761 succeeded, including Linux race/tidy/module guards; independent
durable native P10 readback PASS. Historical evidence remains unchanged; historical
TASK112 component authorization does not activate later wiring or qualify Windows/native.

[TASK-110](../docs/tasks/TASK-110-RUNTIME-DIAGNOSTICS-MAILBOX.md) accepted/published isolated mailbox,
source `bb6fa71b3500bb4bb1a3f40fada9b9e8323d7177`, PR #110 merged as baseline
`060cf22cf040a2e84d49c52095af9ed4ab9390a7`; reviewed/merge tree
`35822cc1afef59933799a9f583e9966754c00ffe`. Fresh GitHub preflight confirms merged
source/base/merge. PR run40126598216 and exact-merge run40126876098 succeeded,
including Linux race/tidy/module guards; independent native P10 readback completed.
Those are historical substrate/publication facts, not new integration or
Windows/native TASK102 qualification; old task evidence is preserved.

[TASK-109](../docs/tasks/TASK-109-RUNTIME-DIAGNOSTICS-V1-DESIGN.md) — published design/readiness,
source `c42eeb93f7dc32a3c4eba7f6af6d2852a4ca131f`, PR #109 merged at
`0955bf469848166491c36dd7d965dadf434f81e9` (fresh read-only GitHub evidence).
Historical task record and design Acceptance preserved; TASK-110 had separate
bounded substrate authorization, not authority for the current design or implementation.

Предыдущая [TASK-108](../docs/tasks/TASK-108-GATE-9-TECHNICAL-CLOSURE.md) принята как документационный Gate 9 closure cycle;
source `edc2cbfce8f02ed2c4a1cfd281ccbea0b912ee0d` merged через PR #108 в
`67ca1b200d42fda5be8b6dc8741d8f0bc24bd2a6` (fresh GitHub readback TASK-109).
Исторический evidence record сохранён; его closure-time запреты не являются
текущим состоянием publication и не дают новых permissions.
Owner approved Gate 9 technical closure on 2026-10-22 for existing single-node
TLS v1 and handshake/read/write/idle limits with existing Authentication and
lifecycle contracts. See the [Closure Evidence Matrix](../docs/en/reviews/gate-9-closure.md).
TASK-107 source `8f97a9c8ca9ad6831911c6b7fe133c16aa588ee9` published through
PR #107, merge `af61085843fd1666aec68d635daef944f2993972`; both trees equal
`512840af96c547e312fd146aa0cf4069e5f322e0`. Required PR go-ci run39773286256
and post-merge run39773713007 succeeded on their exact source/merge SHAs,
including Linux race/tidy/module guards. Gate 9 closure is not production
readiness, completion of all Beta gates or Windows/native TASK-102 qualification.
Local race NOT RUN, checkout tidy CRLF limitation (source-fixture tidy PASS),
cooperative cancellation, documented shutdown limits, TLS v1 exclusions and
R-103-N1 nonblocking remain; no Frozen contract or guarantee is expanded.
TASK-106 source `909abc7f67a36f6709ba343d0cf5b63bc3509c85` published through
PR #106, merge `9151db9e32e0b351d403087e4f1361b31b134fac`; merge and source
have identical tree `dd11a05d473683ea53faf67d197eb65362f8d8c4`.
Required PR go-ci run39728769463 on source and push run39729079012 on merge
succeeded, including Linux race/tidy/module guards. This does not qualify
Windows/native TASK-102 or authorize TASK-108 commit/publication.
TASK-105 source `8de5b7da4ce5ba802ca9fc2d803c48bc1a5f6924` published through
PR #105, merge `48a6c359ab5604add3c309248ba39dfaff7a0656`. Baseline hosted
Go CI succeeded, including race/tidy/module guards; main ruleset requires go-ci.
These historical facts do not authorize TASK-108 commit/publication.
TASK-104 ReadSeconds source `63d99906924195115cb9dc260762ca050cb675b8`
published through PR #104, merge `fb916df77e697fb7a45dc7bb6e8d0150411f2d82`.
TASK-103 WriteSeconds source `a2742ab927f7a23fd10a92db986ce36ff6a987e8`
published through PR #103, merge `aed7cc8f1693cf8bb48d71532fe543f09d2d1191`.
Historical race NOT RUN and R-103-N1 nonblocking remain limitations; these
facts provide no fresh TASK-108 commit/publication authority.
TASK-102 remains source-only Accepted, committed/unpublished on its separate
branch at `8bfa2e22a4b6310a71f6d36c8724b1adedd727ad`; native build/link NOT RUN,
toolchain NOT QUALIFIED (Owner checkpoint). C active fail-closed; B/PoC inactive.

Historical [TASK-098](../docs/tasks/TASK-098-FENCED-MUTATION-GATEWAY-DESIGN.md) —
Fenced Mutation Gateway, Documentation-only / Design,
verification-stable `In Progress`, branch
`docs/task-098-fenced-mutation-gateway-design`, baseline
`3e41932b4cd7d30acc1f61ec3d80d9700e3d8b84`. Actual gates/closure resolve only
from newest valid matching Recovery Evidence Envelope in its task record.
Scope — новое design requirement владельца; confirmed governance gap не установлен.
DP-026 Draft / Planned проектирует prospective single-active gateway:
exclusive credentials/workspace, durable journal, fencing и uncertain outcomes.
Все неквалифицированные provider capabilities остаются UNKNOWN.
Native CAS не доказывает fencing внешних mutations. DP-025 остаётся Draft / Planned;
C остаётся действующим fail-closed baseline. Normative contracts, implementation,
deployment, PoC, activation и live recovery не входят в scope.
Следующие normative/evidence/implementation/activation gates — Not Activated,
без автоматически назначенных Task IDs.

TASK-097 — historical Coordinator Accepted, replacement R-097-007, manifest
`5a583be8e6e935c1f556f4bc4bdb58b8c6c975b6`; isolated source
`a3aa6a4a71422fdc38ee6a77feeb5af2719f1240`, PR #101 terminally published,
merge `3e41932b4cd7d30acc1f61ec3d80d9700e3d8b84`.
Это durable historical outcome, не fresh publication gate/owner или authority TASK-098.
Published DP-025 Draft / Planned не активировал controlled recovery.
Original commit/branch сохранены; TASK-096 source не включён в publication range.

TASK-096 — historical Completed — Coordinator Accepted по E-096-007/E-096-008;
accepted source `82cf49627e54881599bb60a55f28c8e9c6b0c4db`, accepted manifest
`1e065935ded73cd69c89b7f60a8359488509697d`. Authoring Completion не доказывает
terminal publication. TASK-095/096 — bounded forensic fixtures design; их permission,
ownership, immutable sources и operational transactions не меняются этой задачей.

TASK-095 — historical Completed — Coordinator Accepted по E-095-006/E-095-007;
accepted source `6a35b76f7678a06f65c24eb06de9bc8e0f6149bd`, accepted manifest
`82fac22f0766fbad81cdd4568230cfd5240cb537`. Immutable accepted assessment source
сохраняется. Authoring Completion не доказывает terminal publication; current
assessment не переносит authority и не изменяет TASK-095 record/transaction.

TASK-094 — historical Completed — Coordinator Accepted по E-094-006/E-094-007;
accepted source `0354eaaa9375328f8bf8d89d115a9f6ebfc16abc`, PR #98 local merge
`8cc432c3b6c751daa3e2daf4d791e54d99a74c75`. Assessment установил correct original
dispatch и исключил TargetMismatch; conditional ordinary recovery не активирован.
Immutable local metadata не fresh remote/P0–P10 evidence.

TASK-093 — published governance, historical Completed — Coordinator Accepted
по E-093-009/E-093-010, accepted manifest
`76d2f016f30b0ebba5d149f02d4f5ccfff36c599`, source
`8df57a598460ad677b0f128d5609d1913bc3e5ed`, PR #97 merge
`bfb29d3bc6da58e05e921700e8e311b399f5fc97` по immutable Git/read-only GitHub
evidence. Generic append-only mismatch design не доказывает incident eligibility,
current ownership/gate или authority применить его к TASK-092.

TASK-092 — immutable historical Completed — Coordinator Accepted по
E-092-007/E-092-008, source commit
`b25119ac94f21c115ca5dce7759447fbbd07fe3e`, accepted manifest
`51e60028f19d7bd2e87f86908aab8c839b713abf`. Source читается через
`git show b25119ac94f21c115ca5dce7759447fbbd07fe3e:docs/tasks/TASK-092-JOINT-SESSION-READINESS.md`;
его файл/DP-024 §22 не включены в этот main-based governance checkout. Это
unpublished accepted source; task Completion не доказывает publication и не
переносит authority. Его publication/recovery не активируются этой задачей.

TASK-091 — последняя опубликованная A1 implementation, historical Completed —
Coordinator Accepted, accepted manifest `27ebcd9465b1e4f078e6b64cd80fcc492a81efd2`,
source `108a461409421af36011ea5ca7a6b2e6a2ddca14`, PR #96 merge
`7f993c810ecd105f9f6d1b8c93fb2f173f832879` по local immutable Git metadata.
DP-024 §21 сохраняет isolated source/issuer, one-time generation binding,
detached observation и actual keeper inspection. A2 implementation/readiness
не активируется. B persistent-owner/claim/provenance остаётся unresolved;
successful durable qualification/full item7 Not Ready, integrated P1–P14 Planned.
DP-024 Approved / Partial, DP-017 Approved / Planned overall. No startup opening,
claim, permit, lifecycle/reconciliation/release, production wiring или promotion.
Historical Acceptance/cached facts не являются fresh gates/P0–P10 evidence.

**Последняя опубликованная readiness task:** TASK-090 — historical Completed — Coordinator Accepted, accepted source manifest
`dacc667c07fa126151fe49ea5b356a4edc7d9d06`, source commit
`9a2aa9f33e9e9c7b4244024ab12437a27891a74b`, PR #95 merge
`587b55bdda0aa4ee92f2ce1827481e8dab51da86` by local immutable Git metadata.
Its additive DP-024 §20 establishes exact A1 implementation readiness/decomposition
and dependent A2 limitations; publication added no runtime capability. Historical
acceptance is not a fresh gate; cached facts are not fresh remote or Publisher
P0–P10 evidence. Original readiness work is not resumed.

**Последняя опубликованная design task:** TASK-089 — historical Completed — Coordinator Accepted, accepted source manifest
`4bdbdeb29093339c9adcb6d42f19391c5c3868e2`, source commit
`b010b00fc517e58177a1cbe46355168c558f471f`, PR #94 merge
`0a9b5d4e9d33cbf30216999c5e6e8abc6dff4ccb` by local immutable Git metadata.
Its additive DP-024 §19 supplies the private current-authority handoff/joint
observation design prerequisite; publication added no runtime capability.
Historical acceptance is not a fresh gate; cached facts are not fresh remote or
Publisher P0–P10 evidence. Original design work is not resumed.

**Предыдущая опубликованная readiness:** TASK-088 — historical Completed — Coordinator Accepted, accepted source manifest
`5d66cadf5a65144df49356532f40806f787558b3`, source commit
`2870188eb59c843886369cefa8ab589535bc77e4`, PR #93 merge
`5aa367713c5e93abb752dcf25ff1d7b41ae7b5f0` by local immutable Git metadata.
Its additive DP-024 §18 readiness/decomposition supplies this design prerequisite;
publication added no runtime capability. Assessment Ready; full item7/P1–P14
integration Split Required / Not Ready as one bounded task. Historical acceptance
is not a fresh gate; cached facts are not fresh remote or Publisher P0–P10 evidence.

**Последняя опубликованная implementation:** TASK-087 — historical Completed — Coordinator Accepted, accepted source manifest
`11119b8e440809756783360455c8cc75472d6182`, source commit
`e1e03cb9fa898d4a784de06886070ba6c6a49cae`, PR #92 merge
`ca01f7cc5b94c59d6402aeac0eba33e2070f003a` by local immutable Git metadata.
Keeper-associated source roots, complete registration and typed fatal publication/
completion joins cover all seven actual sites; opaque closed assembly supplies the
same roots/participant to real DP-014/015 owners. Capture remains sequential,
not joint/current-authority or qualified no-claim proof. Coordinated writers stay
closed; authorized replay has zero lifecycle/provider callbacks. Authentic durable
origins/stores, claim/resume/issuance and production wiring remain absent.
Historical acceptance does not transfer to current gates; cached local facts are
not fresh remote or Publisher P0–P10 evidence.

**Предыдущая опубликованная readiness:** TASK-086 — historical Completed — Coordinator Accepted, accepted source manifest
`539567e4dd250b32094a708f919cbcf0649b50c8`, source commit
`f159fb9bbd6ba07a49465ac20c56b54aafd47954`, PR #91 merge
`fac149e1fdcfcd402e5872ae60336b083f1e3b22` by local immutable Git metadata.
Its Approved DP-024 §16 plan is the implementation prerequisite for TASK-087;
publication added no runtime capability. Historical acceptance does not transfer
to current gates. Cached local facts are not fresh remote or Publisher P0–P10 evidence.

**Последняя опубликованная implementation prerequisite:**
TASK-085 — Completed — Coordinator Accepted, accepted source manifest
`2b399f887e312eef51e38845f53799115ee40e44`, source commit
`0d9c433086a96641eaff63dfa6d506f311bd69bb`, PR #90 merge
`7daefc0b96c8127a7f884b521686998a2181d43a` by local immutable Git metadata.
Its closed complete DP-015 slice is the prerequisite for TASK-086; historical
acceptance does not transfer to current gates. Cached local facts are not fresh
remote or Publisher P0–P10 evidence.

**Предыдущая опубликованная design task:**
TASK-083 — Completed — Coordinator Accepted; accepted source manifest
`7a982b3b997cbe4d5c499829a355ce8824d8ce34`, source commit
`bafe45972bf0da17b10aaa8096cac9d8d59cdbe3`, PR #88 merge
`fb906b335523b933d7cdf3c634ca9946bcb410f0` по local immutable Git metadata.
Design-only publication добавила concrete DP-024 §15 plan, без runtime capability.
Это historical published source; исходная работа не возобновляется. Cached local
metadata не является fresh remote или Publisher P0–P10 evidence.

**Предыдущая опубликованная readiness task:** TASK-082, Completed — Coordinator
Accepted, source manifest `aa97244d3f46cb7f535af69d6a86babe12780f26`, commit
`6cfb17bff4246d17e41107755ace0fa3b6d96850`, PR #87 merge
`cf17b1728349bca9ac3916c88a00445f021cc4a9` по local immutable Git metadata.
Assessment READY; full real-owner/generation integration SPLIT REQUIRED / NOT READY
AS ONE BOUNDED TASK. Its immediate implementation intake was NOT READY pending
the concrete seam and decomposition now recorded by TASK-083. Cached refs/local
merge metadata are not fresh network or Publisher P0–P10 evidence.

**Последняя опубликованная local foundation:** TASK-081, accepted source manifest
`acefebe25d8a1053d6af0af00bbc1625014876c4`, commit
`f5818c6e0500ede49fc1f3c4b314db63e16affc1`, PR #86 merge
`4a2a575577f180527fa7a9b5499da037b294bb06` по local immutable Git metadata.
Foundation в `internal/runtimerecoverycoordination` использует closed test-owner
models; на том publication checkpoint real-owner integration, durable
provenance/storage/claim, recovery permit и production recovery отсутствовали.
Текущий closed DP-014 slice отдельно описан выше. Cached refs/local merge metadata не являются
fresh network evidence.

**Предыдущая опубликованная design boundary:** TASK-080 accepted subject `70302b93b3908b0216ce79298ade7ae0e10d123b`, source
`eac6f6eac0a19fbea4d4c47e978124e7fc6cd6eb` through PR #85 merge
`ac82aa29b9aaf7d25a0822b7ef3b3785b9149b18` by local immutable Git metadata.
Approved DP-024 design delivers no runtime or storage capability.

**Предыдущая опубликованная design boundary:** TASK-079, accepted subject
`15047580e43ee0a177bc35619f9f0dfaee2b2ae5`, source
`4ead8a82ac04a227121cd53b35b190a9a4a0182c`, PR #84 merge
`0d018c42ff2244e80b05f7ea9e0e58b0966f6413`. Draft уточнён TASK-080;
publication не добавила runtime implementation capability.

**Предыдущая опубликованная readiness task:** TASK-078 — Completed — Coordinator
Accepted, subject `4c73bc9fd72ca61d28c2e67f454e936178d46b2a`, source `8687758`,
PR #83 merged как `4dad1af14102f516784cb1ae0ef39a59fec6b0ec` по local immutable
Git metadata. Item7 implementation Not Ready; четыре missing mechanics
уточняются только на design level DP-024.

**Последний опубликованный process repair:** TASK-077 — Coordinator Accepted
subject `bb2bd18df470021a8dc5bd6751a292c0d00c2e1c`, commit
`c70c398b2a7b5c85765f53d663088d117ca1e21e`, PR #82 merged как
`5e40742c74860c7446941cffbd8747309b3b1053`. Trusted initial Publisher route и
read-only capability preflight опубликованы; отдельные gates/P0–P10/recovery
сохранены, runtime/product capability не меняется.

**Последняя опубликованная implementation task:** TASK-076 — Local
Configuration Studio. Accepted source manifest
`c1dd8f72c67588ca151b5dc32374ccd7ec0bfadf`, task commit
`b8c2b8672343aefccfe03000144ebdd4df93f8ea`, PR #81 merged как
`e9a87b5a35c880ac71444be9960876d3fbd02fbc`. Встроенный local/dev Studio
использует существующие Configuration HTTP API. Published не означает Running;
данные in-memory, URL предварительный. Runtime/DP-017 не изменены.

**Предыдущая опубликованная implementation task (2026-10-03):** TASK-075 —
Runtime Read-Only Recovery Assessment, `Completed — Coordinator Accepted`.
Task commit `f7b80ac976a144aa4918bd4ed74140e48fd31310` опубликован через PR #80 и
merged как `5eb54efea3f3df5c7967b2c1e2d0894c6289e50a`. Complete detached
per-Instance snapshot primitive/parent/phase records в
`runtimecommandidempotency` и private mutation-free assessment
`internal/runtimerecoveryassessment` реализованы изолированно. Durable recovery
claim/permit/barrier/release, reconciliation, Control Service Runtime wiring/
reporting и Production Activation остаются `Not Activated`.

**Предыдущая опубликованная implementation task (2026-10-03):** TASK-074 —
Runtime Containment Composition, Admission, and Generation Provider Gate,
`Completed — Coordinator Accepted`. Task commit
`2d78d417784012e4e945e60f8d721246ea5bdcbf` опубликован через PR #79 и merged
как `bfab084c1a9664181027650b092bf240e04af435`. Isolated private package
`internal/runtimecontainmentcomposition` связывает exact active containment
authority с admission/provider/evidence paths, но не wired в Control Service и
не реализует workflow DP-017.

**Предыдущая опубликованная implementation task (2026-10-01):** TASK-073 —
Runtime Shutdown-Completion Evidence Composer, `Completed — Coordinator
Accepted`. Task commit `37ca6d6b5065aeb1a4831bc30aa54503ae06ff64`
опубликован через PR #78 и merged как
`a84098284b0202f2fea9a61e089a74f564a05405`.
`internal/runtimeexecutionevidence` содержит isolated private full-tuple
composer и invocation-scoped use-once handle с minimal DP-014
read-classification seam. DP-022 остаётся Approved / Partial; TASK-073 не
добавила admission/provider composition, Control Service wiring, DP-017
recovery или Production Activation.

**Опубликованный process repair (2026-09-30):** TASK-072 — Publisher Handoff
Store Bootstrap and Recovery, accepted docs-only PROCESS-001 repair. Task
commit `60ee9bec4dde3df08620f1a9d54b28da3f5b4c62` опубликован через PR #76
в `main@fb6341e48f6abdea0f2c2b23ea4c949a16ed3a70`. Repair определяет canonical
native persistent transcript qualification, bootstrap/recovery и fail-closed
handoff ownership. Actual store qualification остаётся отдельным per-attempt
gate; product capability/readiness/DP status не меняются, publication другого
Target не разрешается.

**Предыдущая опубликованная implementation prerequisite (2026-09-30):** TASK-071 —
Runtime Owner Shutdown Provenance and Exact Attempt Snapshot, `Completed —
Coordinator Accepted`. Integration commit
`e1234a8447d75d1ffddf07dd953d444956b15ff1` опубликован через PR #77 и merged
как `0cec13d8e2b310545d5e2af40286158fda9820e9`. Подтверждённый existing design
defect исправлен bounded mirrored update DP-014/016/017/022/023; независимый
Architecture Confirmation фактических EN/RU bytes дал `APPROVED — NO NEW
PREREQUISITE`, 0 blocking. Accepted source commit
`b653337dc93eb9419648246e447813dc168a16ea` добавляет isolated implementation:
immutable `OwnerShutdownCompleted|NoHostProduced|RecoveryReconciled`,
authority-specific terminal publications, private coherent exact-attempt
snapshot/revalidation и minimal runtimeactivation mapping. Full tests,
25-кратный affected-package stress, full vet, formatting и diff check проходят;
final independent Reviewer `APPROVED`, blocking findings 0, Scope Audit
`21/0/0`. Race detector недоступен в этой среде без C compiler. На этом
publication checkpoint full `HostShutdownCompleted` composer оставался `Not
Activated`; TASK-073 впоследствии реализовала и опубликовала его изолированно
через PR #78. Production durable adapter, provider/admission wiring, DP-017
recovery и Production Activation остаются `Not Activated`.

**Предыдущая завершённая implementation task (2026-09-29):** TASK-070 — Runtime
Containment Exact Generation Evidence Reader, `Completed — Coordinator
Accepted`. Task commit `82b7cce29ea9bca350b7945ac51a2531135d1a21`
опубликован через PR #75 и merged в synchronized
`main@c058da69f2296e52a8e32cc25e195190389dbca7`. DP-023 остаётся `Approved /
Implemented in isolation`; DP-022 — `Approved / Partial` для isolated bootstrap
и exact-generation reader. Full-tuple evidence composition, Control Service
wiring, DP-017 recovery, reporting, production integration и Production
Activation отсутствуют.

**Предыдущая завершённая implementation task (2026-09-25):** TASK-069 — Runtime
Process-Containment Bootstrap Implementation, `Completed — Coordinator
Accepted` по newest valid matching Recovery Evidence Envelope. Windows-only
`internal/runtimecontainment` bootstrap опубликован task commit
`046ddcfaa0a5f73e8821de71b578a0db4d2a3ecd` и merged в
`main@8eebcbc065f0aeb1c88a3be1c76ba586dfd34d19`. Зеркальный
[DP-023: Bootstrap process-containment Runtime](../docs/ru/design/DP-023-runtime-process-containment-bootstrap.md)
имеет `Approved / Implemented in isolation`; DP-022 — `Approved / Partial`
для изолированного reader TASK-070. Full-tuple evidence, Control Service wiring,
DP-017 recovery, reporting, production integration и Activation отсутствуют.

**Последняя завершённая design task (2026-09-21):** TASK-068 — Initial Runtime
Containment Implementation Boundary and Slice Decomposition, `Completed —
Coordinator Accepted (2026-09-21)`, Design-only / Readiness, на task-ветке
`docs/task-068-runtime-containment-implementation-readiness` с baseline
`82a03be49635690cec06d90679eb4d8b4801bade`. Independent Architect утвердил
DP-023 (`Approved / Planned`) и неделимый первый bootstrap slice без изменения
product capability. Последующая публикация подтверждается локальным Git: task
commit `924f71c6a7ee3a89d4f15bd74dda6ee4ba4c4df7` опубликован через PR #73 и
merged как `d3666ffea13a1866d86d7e8df9d4125aaade20c1`; прежние local/remote task refs
отсутствуют. TASK-069 активирована отдельным intake, а не Acceptance TASK-068.

**Предыдущая завершённая design task (2026-09-21):** TASK-067 — `Completed —
Coordinator Accepted (2026-09-21)`, `Design-update`, на task-ветке
`docs/task-067-dp-022-design-status-decision` с baseline
`2c899a2069167c0d83b7c2d3cb8ffb13e862bfb9`. Architect выполнил
dependency-ordered trace DP-022 против Active ARCH-004, Approved ADR и
требования DP-017 §11 и принял явное Design Status решение: DP-022 повышен
Draft → **Approved**, Implementation Status остаётся **Planned**. Решение
прошло независимые Verification (`VERIFICATION PASS`), PROCESS-002
(`Synchronized`, включая reconciliation publication facts TASK-066),
Scope Audit `13/0/0` и final Review в двух rounds (blocking finding C1
первого review adjudicated как `Disproven` с тройным воспроизведением
manifest). На момент closure Acceptance повысила только Design Status DP-022:
containment capability, containment ledger и evidence adapter не были реализованы,
`GenerationTerminated` при repository default adapter level `None`
доказуем только как `Unknown(GuaranteeNotDeclared)`; DP-017 §11 имеет
approved boundary на уровне дизайна, и весь DP-017 prerequisite-набор
(termination proof, ledger, shutdown-completion evidence) остаётся
implementation-time obligation. Coordinator Acceptance не активирует DP-017
recovery, DP-018 reporting, production integration или Production
Activation; на момент closure commit и publication не были авторизованы и не
выполнялись — это historical closure state. Последующая публикация
подтверждается локальным Git: task commit
`a7218683c34c1097f20065c1e1e03e24e07e122d` опубликован через PR #72 и merged
как `82a03be49635690cec06d90679eb4d8b4801bade`; product capability не изменена.

**Предыдущая завершённая design task (2026-09-20):** TASK-066 — `Completed —
Coordinator Accepted (2026-09-20)`, Design-only, на task-ветке
`docs/task-066-runtime-execution-containment-evidence-design` с baseline
`05b1775179802bbd0ba3f60bfaf82001edb7b6ad`. Подтверждённое архитектурное решение
зафиксировано зеркальным
[DP-022: Граница containment исполнения Runtime и evidence](../docs/ru/design/DP-022-runtime-execution-containment-and-evidence.md) —
containment/evidence prerequisite, требуемый DP-017 §11; задача прошла
независимые Verification, PROCESS-002, Scope Audit, final Review и Coordinator
Acceptance. На момент closure реализация отсутствовала: containment capability,
containment ledger и evidence adapter не были созданы, наблюдение завершения
execution generation ничем не обеспечивалось. Design Status DP-022 повышен Draft → Approved отдельным
решением TASK-067; Implementation Status остаётся Planned, а DP-017 §11 имеет
теперь approved boundary только на уровне дизайна. DP-017 и DP-018
implementation, production integration и Production Activation остаются
Not Activated. Commit и publication на момент closure TASK-066 не выполнялись —
это historical fact closure state; последующая разрешённая публикация
reconstruct-ится из Git/GitHub. Продуктовая capability не изменена.

**Текущая boundary (2026-09-13):** TASK-026 — `Completed — Coordinator
Accepted` в изоляции после опубликованной через PR #68 TASK-064. Task commit
`77c9ee1abe5e34ec20e49fd3c1bc760f9d9d605a` опубликован через PR #69 и merged
как synchronized `main@84c7dac0d6c323de2e46b931d918f076932e74df`.
Изолированный DP-015 prerequisite сохраняет primitive same-target `Satisfied`
как distinct durable terminal outcome; TASK-026 композирует его в isolated
orchestrator и проходит 19/19 proofs, independent Tester, PROCESS-002, Scope
Audit 31/0/0 и final Reviewer. DP-016 остаётся Approved с Implementation
Status Implemented in isolation; следующая task не активирована.

**Published readiness baseline before reactivation:** TASK-061 завершена как `Completed —
Coordinator Accepted`, committed as
`eb4717dd295988c6633668c04141082991c7636f` и опубликована через PR #63 в
`main@67e81f8b5b86cfbd9da1e616af9d27fda9c093f8`; TASK-026 blocked-evidence
checkpoint затем опубликован через PR #64 в current synchronized
`main@a0fba042a97de0f63ddd2fc2336308114b976bbf`. Её immutable
historical verdict остаётся `READY — UNBLOCK`, matrix 7 Direct / 10
Compositional / 2 Missing core / 0 Missing prerequisite / 0 Missing external /
0 Deferred. Fresh TASK-026 end-to-end evidence доказывает, что historical row
15 недостаточна для current live readiness: existing DP-015 parent terminal
gate rejects definitive cancellation after terminal `StopOld`, когда
required-by-contract `StartTarget` отсутствует. TASK-062 реализовала,
независимо приняла и опубликовала отдельный bounded DP-015 repair через PR #65.
Fresh TASK-063 reassessment возвращает `READY — UNBLOCK TASK-026` с matrix
7/10/2/0/0/0: row 15 снова Compositional, Missing prerequisite — 0, а rows 2 и
14 остаются TASK-026 implementation obligations. TASK-026 — `Ready to
Reactivate — Not Activated`. TASK-058 остаётся
`Sealed Negative Disposition`.

**Веха:** Beta — Complete the Single-Node Runtime
**Статус реализации:** DP-005 Router и Runtime Foundation Tasks 1–10
реализованы; TASK-M10-002 добавил полный Manager-aware production shutdown
pipeline. Configuration Loader contract DP-007, Snapshot Builder contract
DP-008, Runtime Bootstrap contract DP-009, stateless Runtime Launcher и
Runtime Lifecycle Owner DP-010 реализованы изолированно. Production pipeline
Loader-to-Builder-to-Launcher и production persistent operational entities не
реализованы. Draft DP-011 и package `internal/runtimelaunchflow`
реализуют base integration contract этого pipeline изолированно; TASK-037
добавляет изолированные managed gates, stateless Start-claim continuation,
DP-014 attempt/generation binding sequence и managed Flow outcomes, а
execution-binding/load orchestration DP-017 остаётся Planned. Draft DP-012 и
package `internal/configurationloadsource` реализуют concrete Source adapter
изолированно. Draft DP-013 и package `internal/runtimemanagement` реализуют
management routing изолированно. Together Approved DP-014–DP-018 закрывают
focused design gates ARCH-004 §19(2)–(6): DP-014 — §19(2), DP-015 — §19(3),
DP-016 — §19(4), DP-017 — §19(5), DP-018 — §19(6). DP-014 и primitive
Start/Stop boundary DP-015 реализованы изолированно packages `internal/runtimeidentity` и
`internal/runtimecommandidempotency`; partial parent/phase sequential core и
command-boundary Continue/pending-Stop rendezvous DP-019 также реализованы там
изолированно, а полный extension остаётся Planned. DP-016 имеет Implementation
Status Implemented in isolation; DP-017 остаётся Planned overall, хотя isolated
read-only assessment TASK-075 реализован, а durable recovery/reconciliation и
DP-018–DP-019 остаются Planned.
Зеркальный DP-022 с Design Status Approved (повышен TASK-067) определяет
containment/evidence boundary, требуемый DP-017 §11; он ничего не реализует,
поэтому containment ledger, capability и evidence adapter отсутствуют, а
реализация DP-017 остаётся неактивированной.
Dedicated DP-016 orchestration реализована TASK-026 изолированно; DP-017
recovery, DP-018 reporting, callback closure, external
schema/HTTP API/persistence, concrete authorization policy, management wiring
и Control Service activation отсутствуют. Historical
TASK-044 `UNBLOCK TASK-026` superseded recheck реактивации определил DP-015
tracked-Start managed-parent плюс preclaimed `StopOld` admission prerequisite;
TASK-046 зафиксировала contract, а TASK-047 реализует его изолированно. Fresh
repository-first reassessment принимает `READY — UNBLOCK TASK-026` с 7 Direct /
10 Compositional / 2 Missing core / 0 Missing prerequisite / 0 Missing external
/ 0 Deferred как historical readiness evidence. DP-016 остаётся Approved; на
этом historical reassessment её implementation была Planned, а implementation
cycle TASK-026 стала Blocked после
repeat Architecture `NEEDS DECISION` / `SPLIT REQUIRED`: historical admission
DP-015/DP-020 did not provide replay-first inspection and late generation
allocation. TASK-049 completed and Coordinator Accepted the design-only
refinement; TASK-051 reconciled it onto current `main` and was terminally
published through PR #53. TASK-057 implements the separate prerequisite in
isolation, and TASK-060 prospectively accepts its four exact claims. TASK-061
historically returns `READY — UNBLOCK` with matrix 7/10/2/0/0/0. Fresh
TASK-026 evidence identified a separate DP-015 parent-terminalization repair.
TASK-062 implemented, independently accepted, and published it in isolation;
TASK-063 restored readiness to `READY — UNBLOCK`, matrix 7/10/2/0/0/0. Later
TASK-026 evidence proved the missing DP-015 durable Satisfied-outcome
prerequisite. TASK-064 implemented, was independently accepted, and was
published through PR #68. A separate published-intake continuation reactivated
TASK-026, which now implements and independently verifies the isolated
orchestrator.
**Release:** v0.1.0-alpha
**Architecture Review:** Findings TASK-ARCH-REVIEW-010 реализованы в TASK-M10-002; DP-001, DP-002 и DP-006 сохраняют Draft до отдельного status review

**Historical completed development prerequisite:** TASK-047 — Tracked-Start
Managed-Parent Admission Implementation; `Completed — Coordinator Accepted
(2026-08-25)`; independent Tester `PASS WITH ENVIRONMENT LIMITATION` 0/0;
final Reviewer `APPROVED` 0/0; Scope Audit 18/0/0; PROCESS-002 Synchronized.

**Последняя завершённая operational task:** TASK-048 — Execution Interruption
Recovery Governance; `Completed — Coordinator Accepted (2026-08-26)`; общий
PROCESS-001 recovery gate, inspect-first reconciliation, exact unsigned UTF-8
path-byte manifest ordering и 28 general scenarios; Tester `PASS 0/0/1`,
Reviewer `Approved 0/0`, Scope Audit `19/0/0`; на closure TASK-026 не была
активирована.

**Последняя завершённая operational task:** TASK-050 — Publisher Execution
Environment Capability and Trusted-Context Handoff; `Completed — Coordinator
Accepted (2026-08-30)`; task commit
`794ce5f350649115900ab8c88f34a91cf181e1c8` published through PR #52 and
merged as `ae76c8385ac3241946267272e4468d74fcee9cb4`. Its exact-context
capability, trusted-context handoff, authorization/ownership/transfer and
stable-live-state governance remain current.

**Последняя завершённая architecture task:** TASK-049 — Replay-First
Orchestration Admission and Late Generation Design; `Completed — Coordinator
Accepted (2026-08-28)`; historical immutable target
`4a040b4e86ec2f4361ec765657e46cd0f36bf349`. Предыдущая TASK-046 —
Tracked-Start Managed-Parent Admission Design — завершена и принята
(2026-08-25). Publication of the old target ended
`InvalidatedByTargetChange`; its authorization is terminal, non-transferable
and non-reusable. TASK-026 remained Blocked at those design-task closures.
TASK-057 subsequently implemented the isolated prerequisite, and TASK-060
prospectively accepted its four exact claims.

**Последняя завершённая architecture task:** TASK-063 — Completed — Coordinator
Accepted. Independent Architect returned `READY — UNBLOCK TASK-026`, matrix
7/10/2/0/0/0; later TASK-026 evidence proved a distinct DP-015 durable
Satisfied-outcome blocker. TASK-064 subsequently implemented and published the
prerequisite; TASK-026 then completed and was published through PR #69.
Draft DP-021 остаётся Partial; TASK-043 реализует concrete invoker изолированно
и завершена/принята. TASK-042 task commit `ebf4421` опубликован через PR #42 и
merged как `ded3aa0`.

TASK-027 закрыла design ambiguity DP-016 через Approved/Planned DP-019.
Independent Review — `Approved`, blocking и non-blocking findings 0;
Verification Matrix, PROCESS-002, status consistency и Scope Audit 24/0/0 —
PASS. Acceptance не реализует prerequisites и не снимает TASK-026 blocker. На
момент Coordinator closure commit и publication ещё не выполнялись;
впоследствии task commit `7ac0a6b372d9e54c73d024703e6d3ee4b06e15cd`
опубликован через PR #27 и merged как
`2c017aace7e56a4747d3cecbe8ff3f6cf53e009f`.

**Последняя development task:** TASK-026 — Completed — Coordinator Accepted
(2026-09-13) after published TASK-064 prerequisite. Isolated orchestrator and
19/19 proof coverage are implemented; independent Tester PASS WITH ENVIRONMENT
LIMITATION, PROCESS-002 Synchronized, Scope Audit 31/0/0, and final Reviewer
APPROVED 0/0. Task commit
`77c9ee1abe5e34ec20e49fd3c1bc760f9d9d605a` was published through PR #69 and
merged as `84c7dac0d6c323de2e46b931d918f076932e74df`.
TASK-062 — ранее завершённая
development task: `Completed — Coordinator Accepted (2026-09-08)`, task commit
`07f70f0a4bb076a3b47324c41de28a80e14ed73f` published through PR #65 and
merged as `2f1de022f7821cf9a4b65fe408c42349060f523e`. At that historical closure the
orchestrator and production wiring were absent.

**TASK-031:** `Completed — Coordinator Accepted`. Bounded isolated DP-020
deferred slice 1 реализован в `internal/runtimecommandidempotency` на branch
`feature/task-031-runtime-orchestration-authorization-surface` от clean
synchronized `main@0bfbca33c4b511399ffbad2909bcaaa4a37efb4b` (merge PR #30).
Добавлены immutable validated `OrchestrationAuthorizationRequest`, exact
`OrchestrationAction` set {ActivateExactTarget, ReplaceWithExactTarget,
RollbackToExactTarget} и policy-neutral `AuthorizeOrchestration` function type с
per-call evaluation без кэша; зафиксирована Start→`ActivateExactTarget`
adaptation. Independent Tester PASS WITH ENVIRONMENT LIMITATION (race без
CGO/gcc, substitute stress `-count=100` PASS); Independent Review Approved with
Findings 0/2 (resolved); Verification Matrix, PROCESS-002, Scope Audit 7/0/0
PASS. Commit, push, PR, merge и publication не выполнялись.

**Последняя завершённая documentation task:** TASK-065 — TASK-026 Publication
State Reconciliation; `Completed — Coordinator Accepted (2026-09-14)`.
Documentation-only synchronization records TASK-026 task commit
`77c9ee1abe5e34ec20e49fd3c1bc760f9d9d605a`, PR #69, and merge
`84c7dac0d6c323de2e46b931d918f076932e74df`; product capability is unchanged
and no next task is activated.

Историческая TASK-045 — TASK-026 Reactivation
Status Reconciliation; `Completed — Coordinator Accepted (2026-08-24)`;
repeat Tester `PASS` 0/0/0; Independent Reviewer `APPROVED` 0/0; Scope Audit
7/0/0; PROCESS-002 Synchronized. Ready-to-reactivate verdict был правдив на
closure baseline TASK-045 и позднее superseded recheck TASK-026. Commit и
publication на closure не выполнялись.

**Текущее documentation state:** TASK-065 completed the documentation-only
reconciliation of TASK-026 publication through PR #69. TASK-026 remains
Completed — Coordinator Accepted with the isolated orchestrator and
synchronized independently verified boundary; task commit
`77c9ee1abe5e34ec20e49fd3c1bc760f9d9d605a` is merged as
`84c7dac0d6c323de2e46b931d918f076932e74df`. Product capability is unchanged
and no next task is activated.

**Последняя architecture task:** TASK-063 — Completed — Coordinator Accepted.
Fresh independent reassessment returned `READY — UNBLOCK TASK-026`, matrix
7/10/2/0/0/0. Later TASK-026 review proved that rows 2/14 require the distinct
DP-015 durable Satisfied-outcome prerequisite, now published by TASK-064;
TASK-026 now implements the isolated orchestrator, has passed all independent
gates, and is published through PR #69.
The prior `SPLIT REQUIRED — NEW IMPLEMENTATION PREREQUISITE` is historical
TASK-026 evidence resolved by accepted/published TASK-062. TASK-061 historical
verdict/matrix remain unchanged. Draft DP-021 retains Partial Implementation
Status after isolated TASK-043 implementation.

**Trusted baseline TASK-009:** clean synchronized
`main@63b961eeb59af9205c3c3d0b68d3f4bd7b8ac25c`; локальная ветка
`feature/task-009-runtime-lifecycle-owner`; task record создан первым content
change.

**Trusted baseline TASK-008:** task commit TASK-007 `2e6d221` опубликован
через PR #8 и merged в clean `main` commit `802760a`. TASK-008 начата от этого
baseline; task record создан первым content change.

**Verification TASK-001:** targeted tests PASS 3/3; full
`go test ./... -count=1` PASS 2/2; `go vet ./...`, `gofmt -d` и
`git diff --check` PASS. Race detector недоступен в текущей среде без CGO/gcc.

**Результат TASK-003:** implementation prerequisites Draft DP-009 завершены:
concrete Bootstrap request, fixed dependency bindings и structured failure
representation зеркально уточнены. На момент closure TASK-003 Design Status
оставался Draft, а Implementation Status — Planned. Последующая TASK-004
реализовала Bootstrap изолированно; последующая TASK-006 реализовала Launcher
изолированно. Runtime Lifecycle Owner и production
Loader-to-Builder-to-Launcher pipeline по-прежнему не реализованы.

**Verification TASK-004:** targeted Bootstrap, затрагиваемые Runtime boundaries,
Host lifecycle/rollback/admission и полный `go test ./... -count=1` — PASS;
`go vet ./...`, `gofmt -d` и `git diff --check` — PASS. Blocking Tester findings
отсутствуют. Race detector недоступен: `CGO_ENABLED=0`, а при включении CGO
отсутствует `gcc`.

**Результат TASK-005:** planned in-process
`func Launch(request *BootstrapRequest) BootstrapOutcome` contract зеркально
уточнён в Draft DP-009. Launcher заимствует тот же pointer request, ровно один
раз делегирует в реализованный Bootstrap и возвращает unchanged
outcome/Host/failure identities и cause chain. Success передаёт Host reference
будущему Runtime Lifecycle Owner; Launcher не добавляет policy, cleanup или
state. AP-003/AP-011 разделены на local и future integration proof. Production
code отсутствует. TASK-005 завершена со статусом
`Completed — Coordinator Accepted`.

**Verification TASK-005:** Tester verdict — PASS. PROCESS-002 — Synchronized.
Final Reviewer verdict — Approved, 0 blocking и 0 nonblocking findings.
Coordinator Scope Audit accepted: 6 Required, 0 Questionable, 0 Removable.
Coordinator Acceptance получена.

**Результат TASK-006:** `internal/runtime.Launch` реализован как exact stateless
`return Bootstrap(request)`. Launcher не добавляет adapter, state, validation,
wrapping, cleanup, retry или lifecycle policy и не сохраняет Host.

**Verification TASK-006:** targeted `go test ./internal/runtime -count=1`,
полный `go test ./... -count=1`, `go vet ./...`, `gofmt -d`, EN/RU
structure/status parity и diff checks — PASS. Race detector недоступен:
`CGO_ENABLED=0`, `gcc` отсутствует. Final Reviewer verdict — Approved,
0 blocking и 0 nonblocking findings. Coordinator Scope Audit accepted:
8 Required, 0 Questionable, 0 Removable.

**Результат TASK-007:** зеркальный Draft DP-010 с
Implementation Status `Planned` определяет минимальный
`internal/runtimelifecycle` contract. Owner immutable bound к Workspace,
Configuration и Runtime Instance, создаёт Launch Attempt и pin exact
ConfigurationVersion в `PrepareStart` до Loader/Builder, принимает closed
`PreparationResult` с first-valid-result-wins, сохраняет origin-sensitive
truthful Start/Stop outcomes и отделяет local proofs от production integration.
Runtime Lifecycle Owner и production wiring не реализованы.

**Review TASK-007:** initial findings B-001/B-002 и repeat findings R-001/R-002
устранены зеркально. Independent Reviewer verdict — `Approved`, 0 blocking и
0 nonblocking findings. Final PROCESS-002 — `Synchronized`; Final Tester —
`PASS`; Coordinator Scope Audit accepted: 8 Required, 0 Questionable,
0 Removable. Final Reviewer finding F-001 относился только к stale
project-state instructions и исправлен. Repeat Final Reviewer verdict —
`Approved`, 0 blocking и 0 nonblocking findings; Coordinator Acceptance
получена. TASK-007 завершена.

**Operational governance TASK-008:** документировано единое разрешение команды
`Разрешаю публиковать.` на полный P0–P10 pipeline одного immutable task
target. Initial P0 отделён от phase-aware Resume Reconstruction Guard;
push/merge являются checkpoints, external blocker сохраняет authority,
post-P6 resume остаётся на `main`, No CI допускается только при
`MERGEABLE / CLEAN`, cleanup и terminal payload обязательны. R-001/R-002
устранены; Repeat Reviewer verdict — `Approved`, 0 blocking и 0 nonblocking
findings; Tester verdict — `PASS`; PROCESS-002 — `Synchronized`. Commit
остаётся отдельно разрешаемым действием. Final Reviewer verdict — `Approved`,
0 blocking и 0 nonblocking findings; Coordinator Scope Audit accepted:
14 Required, 0 Questionable, 0 Removable; Coordinator Acceptance получена.
TASK-008 завершена.

**Product impact TASK-008:** отсутствует. Production code/tests, `.github`,
ADR/ARCH/DP, product capability и Runtime implementation не изменены.

**Результат TASK-009:** добавлен изолированный package
`internal/runtimelifecycle`. Один Owner permanently bound к Workspace,
Configuration и Runtime Instance, создаёт и pin Launch Attempt/version через
`PrepareStart`, accepts один closed `PreparationResult`, вызывает только
stateless `runtime.Launch`, владеет active Host reference и сериализует
truthful Start/Stop/Observe semantics без production wiring, persistence,
retry или supervision.

**Verification TASK-009:** targeted `go test
./internal/runtimelifecycle -count=1`, полный `go test ./... -count=1`,
stress `-count=100`, `go vet ./...`, `go fmt ./...`, `git diff --check`,
EN/RU parity и link validation — PASS. Race detector недоступен при
`CGO_ENABLED=0` и отсутствующем `gcc`. Independent Tester verdict — `PASS`.
Coordinator Scope Audit accepted: 14 Required, 0 Questionable, 0 Removable.
Final Reviewer verdict — `Approved`, 0 blocking и 0 nonblocking findings;
Coordinator Acceptance получена.

**Closure publication state TASK-008:** на момент closure stage, commit и
publication не выполнялись. Это historical fact, а не live operational gate.
Любая последующая разрешённая публикация reconstruct-ит фактическое состояние
из Git/GitHub; transient dirty-branch, push, PR, checks или cleanup state здесь
не хранится.

**Следующая work после TASK-009:** активирована как documentation-first
TASK-010. Production implementation Loader-to-Builder-to-Launcher,
persistence, management API, retry/reconciliation и supervision остаются
отдельной work и требуют собственного readiness/contract решения.

**Результат TASK-010:** создан и независимо reviewed зеркальный Draft DP-011.
Он определяет immutable `internal/runtimelaunchflow` boundary, synchronous
Start Operation, Caller Cancellation Gate и exact
`PrepareStart -> Load -> Build -> Start` contract. Implementation, Source
composition, management routing/authorization, persistence и Production
Activation не начаты.

**Verification TASK-010:** EN/RU имеют 33/33 headings, 14/14 fences и
эквивалентный нормативный смысл; links broken 0; `git diff --check` PASS;
Scope Audit accepted — 11 Required, 0 Questionable, 0 Removable; repeat
Independent Reviewer verdict `Approved`, 0 blocking и 0 nonblocking findings.

**Следующий candidate после TASK-010:** не активирован. Минимальная
implementation `internal/runtimelaunchflow` и local proof tests по DP-011
допустимы только через новый task intake; Source adapter, Control Service
routing, persistence и Production Activation остаются вне этого slice.

**TASK-011:** реализован isolated package `internal/runtimelaunchflow`:
immutable Owner/Loader binding, Caller Cancellation Gate, synchronous
`PrepareStart -> Load -> Build -> Start`, exact Loader failure preservation,
immutable Build Failure и Stop convergence. TASK-011 завершена со статусом
`Completed — Coordinator Accepted`; Source composition и Production Activation
отсутствуют.

**Verification TASK-011:** independent Tester verdict — `PASS`; Final Reviewer
verdict — `Approved`, 0 blocking и 0 nonblocking findings. Targeted stress
`-count=100`, affected packages, полный `go test ./... -count=1`, `go vet
./...`, exported-surface, formatting, diff, EN/RU parity и link checks — PASS.
PROCESS-002 — `Synchronized`; Scope Audit accepted: 13 Required,
0 Questionable, 0 Removable. Race detector недоступен при `CGO_ENABLED=0` и
отсутствующем `gcc`.

**Operational governance TASK-012:** в существующий Coordinator/Publisher
workflow встроены обязательный pre-work Task Contract, Existing Coverage
Report, risk-oriented Verification Matrix, Size Guard, усиленный Scope Audit,
mandatory Documentation Sync, exact Commit Gate, Publisher rechecks/cleanup
evidence и lightweight Process Health Review. Три permission/gate-команды
сохранили смысл; product architecture, production code, Runtime Launch Flow и
Production Activation не изменены. Independent Tester — `PASS`; Final
Reviewer — `Approved`; Scope Audit — 16 Required, 0 Questionable,
0 Removable. TASK-012 завершена со статусом
`Completed — Coordinator Accepted`.

**Следующий candidate после TASK-011:** не активирован. Рекомендуется отдельная
documentation-first readiness/design task, которая выберет один минимальный
prerequisite Production Activation между concrete Source composition,
management routing и persistence boundary до следующей implementation.

**TASK-013:** design-only task завершена и принята Coordinator. Зеркальный
Draft DP-012 с Implementation Status `Planned` определяет планируемый
`internal/configurationloadsource.MemorySource`: exact Version-first lookup,
mandatory composition confinement, static `uwp.configuration` v1 facts,
deep detachment, closed Loader error mapping и будущий construction
`Source -> Loader -> Flow`. Production code, repositories, management routing,
persistence и Production Activation не изменены. Final Tester — `PASS`, Final
Reviewer — `Approved` 0/0, Scope Audit accepted 10/0/0, PROCESS-002 —
`Synchronized`.

**Candidate после TASK-013:** последовательно активирован как TASK-014 и
завершён. Management routing, persistence и Production Activation остаются
более поздней work.

**TASK-014:** `internal/configurationloadsource.MemorySource` реализован
изолированно: exact Version-first repository lookup, short-circuit validation,
closed Loader error mapping, static `uwp.configuration` v1 facts, deep
detachment, repeated/concurrent loads, Loader integration и construction proof
`Source -> Loader -> Flow` без Start/Host. Initial Tester выявил B-001 по
nil-vs-non-nil empty slices; bounded rework завершён. Repeat Tester —
`PASS WITH LIMITATION`, 0 blocking и 0 nonblocking findings. Race detector
недоступен при `CGO_ENABLED=0` и отсутствии `gcc`; substitute stress
`-count=100` — PASS. После R-001 test-only rework Repeat Final Reviewer —
`Approved`, 0 blocking и 0 nonblocking findings. Scope Audit accepted 12/0/0,
PROCESS-002 — `Synchronized`; TASK-014 — `Completed — Coordinator Accepted`.
Management routing, persistence, application wiring и Production Activation
отсутствуют.

**Candidate после TASK-014:** активирован и завершён как Design-only TASK-015
— Runtime Management Routing Design.

**TASK-015:** `Completed — Coordinator Accepted`. Architecture Confirmation —
Design `READY / valid`, design blockers 0. Зеркальный Draft DP-013 с
Implementation Status `Planned` определяет один immutable process-local
`internal/runtimemanagement.Directory`, exact routing Target, policy-neutral
named function `Authorize`, authorization-before-mutation, static construction
одного Flow из exact Owner/Loader binding и сохранение существующих Owner/Flow
outcomes. Implementation Readiness `Blocked` обязательными focused designs
ARCH-004 §19(2)–(6): operational identity persistence, durable management
idempotency, activation/replacement/rollback, recovery/reconciliation и
reporting/redaction. Initial Tester `FAIL` B-001/B-002, bounded rework, Repeat
Tester `PASS` 0/0; Initial Final Reviewer `Needs Revision` R-001/R-002,
bounded Architect/Documentation rework, Repeat Final Reviewer `Approved` 0/0.
Scope Audit — 11 Required / 0 Questionable / 0 Removable; PROCESS-002 —
`Synchronized`. Package, Go tests, HTTP API/DTO, concrete authorization
policy, persistence, recovery, application wiring и Production Activation
отсутствуют. Commit и publication не выполнялись.

**Candidate после TASK-015:** активирован как Design-only TASK-016 — Runtime
Operational Identity Persistence Design.

**TASK-016:** `Completed — Coordinator Accepted`. Architecture Analysis — `Ready`,
blockers 0. Зеркальный non-normative Draft DP-014 с Implementation Status
`Planned` предлагает candidate contract ARCH-004 §19(2): один durable
aggregate Runtime Instance с immutable Workspace/Configuration/Instance
binding, monotonic conditional revision, последними подтверждёнными Owner
desired/actual facts, не более чем одним active Launch Attempt и append-only
membership history. Attempt является owned child с key
`(RuntimeInstanceID, LaunchAttemptID)`; его parent/ID/exact Published
ConfigurationVersion pin immutable, а lifecycle phase/outcome facts
conditionally и монотонно обновляются внутри того же child. Atomic
phase-sensitive publications разрешают retained active `AttemptStopping` при
stop failure или cleanup-unproven; association очищается только после proof
отсутствия Host resources. Stale operations выполняют zero mutation, а
indeterminate outcome требует inspection exact identity/revision без blind
retry с новым ID. Persisted actual является последним подтверждённым fact, а
не liveness proof после потери Owner. Lifecycle Owner остаётся единственным
lifecycle decision maker и owner live Host. Initial Tester — `PASS`. Initial
Reviewer — `Needs Revision`, findings R-001/R-002/R-003/N-001; bounded
Architect/Documentation rework завершён. Repeat Tester — `PASS`; Repeat
Reviewer и Final Reviewer — `Approved`, 0 blocking и 0 nonblocking findings.
Scope Audit accepted — 13 Required / 0 Questionable / 0 Removable.
PROCESS-002 — `Synchronized`. Exact scope — 13 files; DP-014 27/27 headings и
4/4 fences, DP-013 35/35, MASTER_PLAN 36/36; changed links 152/0, repository
links 753/0; diff check PASS; preceding full `go test ./...` и
`go vet ./...` PASS reused после documentation-only rework. §19(2) остаётся
formal implementation blocker до отдельного approval/status decision вместе
с §19(3)–(6). Persistence package, schema, API, recovery и production wiring
отсутствуют. Commit и publication не авторизованы и не выполнялись.

**Candidate после TASK-016:** активирован как Design-only TASK-017 — Runtime
Management Command Idempotency Design.

**TASK-017:** `Completed — Coordinator Accepted`. Зеркальный non-normative
Draft DP-015 с
Implementation Status `Planned` предлагает candidate contract ARCH-004
§19(3): opaque command key внутри exact authorized command scope, immutable
intent, durable claim до lifecycle delegation, same-intent non-mutating replay,
durable per-Instance barrier при unresolved outcome, mandatory tracked-Start
Stop и truthful indeterminate outcome. Initial Reviewer — `Needs Revision`
B-001/B-002; first bounded rework; Repeat Reviewer — `Needs Revision` B-003;
second bounded rework; Final Architecture Reviewer — `Approved with Findings`,
blocking 0; closure bookkeeping; Terminal Reviewer — `Approved`, 0 blocking и
0 nonblocking findings. Full `go test ./... -count=1`, `go vet ./...`, EN/RU
29/29 headings, repository links 770/0 и diff checks — PASS. Scope Audit —
15 Required / 0 Questionable / 0 Removable; PROCESS-002 — `Synchronized`.
Formal gates §19(2) и §19(3),
downstream designs §19(4)–(6), command store, schema, API, recovery, management
wiring и Production Activation остаются открытыми.

**Candidate после TASK-017:** активирован как Design-only TASK-018 — Runtime
Activation, Replacement, and Rollback Design.

**TASK-018:** `Completed — Coordinator Accepted`. Зеркальный
non-normative Draft DP-016 с Implementation Status `Planned` предлагает
candidate contract ARCH-004 §19(4): exact Published ConfigurationVersion,
fresh Launch Attempt для activation/replacement/rollback,
Stop-to-proven-release до нового Start, zero Host overlap, explicit rollback
без automatic fallback и phase-specific concurrency/cancellation. Обязательный
Stop-during-Starting использует planned private Start-claim continuation
DP-011/DP-013 после Owner claim и до Load; current Flow seam не реализует.
Review rework B-001–B-005 завершён; terminal Reviewer — `Approved`, 0 blocking
и 0 nonblocking; full Go regression, vet, parity, links и diff checks — PASS;
Scope Audit 19/0/0; PROCESS-002 `Synchronized`; Process Health Review complete.
Formal gates §19(2)–(4), downstream §19(5)–(6), implementation и Production
Activation остаются открытыми.

**Следующая рекомендация после TASK-018:** предварительно focused recovery и
reconciliation после termination Control Service ARCH-004 §19(5); активирована
как Design-only TASK-019.

**Publication TASK-018:** task commit `64e1fe7` опубликован через PR #19 и
merged в clean `main` commit `d083957`; task branch удалена после exact OID
verification.

**TASK-019:** `Completed — Coordinator Accepted`. Зеркальный non-normative Draft DP-017 с
Implementation Status `Planned` предлагает candidate contract ARCH-004 §19(5):
exact fail-closed restart assessment, один durable recovery claim,
DP-014-owned attempt/generation binding до Load, attempt/generation-bound
execution evidence, phase-sensitive reconciliation primitive/linked commands
без lifecycle replay и reopening admission только после coherent fully terminal
verification. Resource absence даёт Failed/interrupted; Stopped требует exact
Host shutdown-completion proof. Review rework B-001–B-005 и residual wording
завершён; Final Confirmation Reviewer — `Approved`, 0 blocking и 0
nonblocking; full Go regression, vet, EN/RU parity, 247/0 links и diff checks —
PASS; Scope Audit accepted 21/0/0; PROCESS-002 `Synchronized`. Formal gates
§19(2)–(5) и последующий §19(6) остаются открытыми. Recovery store/schema,
execution-evidence adapter, executor, API и production wiring отсутствуют.

**Следующая рекомендация после TASK-019:** operational error reporting и
redaction ARCH-004 §19(6); активирована и завершена как Design-only TASK-020.

**TASK-020:** `Completed — Coordinator Accepted`. Зеркальный non-normative
Draft DP-018 с Implementation Status `Planned` предлагает candidate contract
ARCH-004 §19(6): exact owner сохраняет raw error/cause, а report projected
только после authoritative fact; valid negative outcomes не становятся errors;
exact owner/phase precedence выбирает одну stable category; correlation opaque
и authorized; redaction строится fail-closed allowlist; replay детерминирован в
projection version; delivery failure не меняет domain truth и не повторяет
lifecycle work. Review B-001–B-005 и matrix clarity rework завершён; Terminal
Design Reviewer — `Approved`, 0 blocking и 0 nonblocking; final Go regression,
vet, EN/RU parity, repository links и diff checks — PASS; Scope Audit accepted
21/0/0; Repeat terminal Closure Review — `Approved`, 0/0; PROCESS-002
`Synchronized`. Formal gates §19(2)–(6) остаются до
отдельных status decisions. Report model/projector/adapter, public API,
management implementation и Production Activation отсутствуют.

**TASK-021:** `Completed — Coordinator Accepted`. DP-014–DP-018 имеют Design
Status `Approved` и Implementation Status `Planned`; focused design gates
ARCH-004 §19(2)–(6) закрыты. Draft/Planned DP-013 имеет Implementation
Readiness `Ready for a bounded isolated implementation slice`; full integration
и Production Activation остаются blocked. Tester PASS; independent Reviewer
Approved 0/0; PROCESS-002 `Synchronized`; Scope Audit 21/0/0. Commit и
publication не выполнялись.

**TASK-022:** `Completed — Coordinator Accepted`. Root `README.md` и
`README.ru.md` теперь правдиво отражают связь Configuration Loader со Snapshot
Builder через isolated in-process Runtime Launch Flow и доказанную isolated
конструкцию `Source -> Loader -> Flow` поверх concrete in-memory Source
adapter. Application/Control Service wiring и Production Activation остаются
отсутствующими. Tester PASS, 0 findings; independent Reviewer Approved 0/0;
PROCESS-002 `Synchronized`; Scope Audit 6/0/0. На момент closure commit и
publication не выполнялись. Bounded isolated DP-013 implementation
Ready/recommended, но не активирована.

**TASK-023:** `Completed — Coordinator Accepted`. Bounded isolated package
`internal/runtimemanagement` реализует exact Target/Binding/Directory surface
Draft DP-013, authorization-before-mutation и immutable routing Start к Flow,
а Stop/Observe к exact Owner. Focused и full repository tests и vet проходят;
race detector технически недоступен из-за отсутствующего C compiler, focused
stress PASS. Independent Reviewer Approved 0/0; PROCESS-002 Synchronized;
Scope Audit 23/0/0. DP-013 остаётся Draft, production Control Service routing,
concrete policy, persistence, recovery, management wiring и Production
Activation отсутствуют. Следующий candidate — отдельный bounded readiness
intake implementation prerequisites Approved/Planned DP-014; не активирован.

**TASK-024:** `Completed — Coordinator Accepted`. Bounded isolated package
`internal/runtimeidentity` реализует все девять conceptual operations
Approved DP-014 §21 — `AllocateCandidateIdentity`, `CreateRuntimeInstance`,
`ReadRuntimeInstance`, `ReadLaunchAttemptHistory`,
`ConditionalClaimLaunchAttempt`, `ConditionalBindExecutionGeneration`,
`ConditionalPublishRunning`, `ConditionalClaimStop`,
`ConditionalPublishTerminal` — и удовлетворяет всем семнадцати acceptance
proofs §22 как isolated in-process in-memory store. 35 proof/regression tests
и focused stress `-count=100` PASS; race detector недоступен без C compiler.
Full regression, vet, gofmt и diff checks PASS; Independent Reviewer Approved
0/0; PROCESS-002 Synchronized; Scope Audit 12/0/0. Design Status DP-014
остаётся Approved. External storage, HTTP API, production wiring и Production
Activation отсутствуют. Следующий candidate — bounded isolated DP-015
implementation; активирован как TASK-025.

**TASK-025:** `Completed — Coordinator Accepted`. Isolated package
`internal/runtimecommandidempotency` реализует exact Scope/CommandKey identity,
immutable Start/Stop intent, authorization-before-claim, atomic per-Instance
admission, claim-before-delegation, one-shot process-local execution permit,
tracked-Start Stop exception, unresolved barrier и terminal semantic replay.
`MemoryStorage` сохраняет claim/replay facts при reconstruction `Boundary`, но
не обещает persistence через restart процесса и не восстанавливает live
permits. Focused stress, full regression, vet, gofmt и diff checks PASS; race
detector недоступен без `gcc`. Independent review и Coordinator Acceptance ещё
не выполнены. Independent Reviewer вернул 4 blocking findings: abandoned
permit ошибочно остаётся tracked; stale Boundary может commit Claim после
client reconstruction; pre-existing DP-014 §25 EN/RU противоречит factual
Implementation Status; post-claim cancellation/lost-permit/stale-client proofs
неполны. Rework устранил returned-permit gap через synchronous private permit,
атомарно сериализовал stale-client admission, исправил DP-014 §25 EN/RU и
добавил post-claim cancellation/abandoned-permit/stale-client proofs. Repeat
Verification PASS WITH LIMITATION (`gcc`/race unavailable); repeat independent
review ожидается. Integration, API, recovery и Production Activation
отсутствуют. Repeat Reviewer подтвердил исходные B-001–B-004 resolved, но
вернул новые blocking RR-B-001–RR-B-003: stale DP-013 EN/RU, exported godoc о
returned permit и отсутствующий README applicability record. Acceptance и
closure запрещены до second rework и нового Approved independent review.
Second rework синхронизировал DP-013 EN/RU, исправил exported private-permit
godoc и добавил root README applicability record. Verification/PROCESS-002 и
16/0/0 provisional Scope Audit завершены. Third Independent Reviewer подтвердил
code/proofs, но вернул Critical IR3-B-001: earlier normative sections
DP-013/DP-014/DP-015 EN/RU и `spec/decisions.md` содержат residual stale status
contradictions; Low IR3-N-001 отмечает grammar MASTER_PLAN EN. Acceptance и
closure запрещены до documentation rework и нового Approved review. Final
documentation cleanup устранил live contradictions во всех DP-013/014/015
EN/RU sections, MASTER_PLAN и project-state sources, исправил grammar и
дополнил актуальную сводку DP-015. Links 852/0, parity, status validation,
full/stress tests, vet, gofmt, module/diff checks и Scope Audit 16/0/0 PASS;
race остаётся недоступен без `gcc`. Задача передана новому независимому
Reviewer; Acceptance остаётся запрещённым до verdict Approved.
Fourth Independent Reviewer вынес `Needs Revision`: FIR-B-001 обнаружил
`runtime.Goexit` path, сохраняющий lost permit falsely tracked; FIR-B-002
обнаружил stale design indexes и live DP-016/DP-017 status wording вне
16-file sync; FIR-B-003 подтвердил residual contradiction в
`spec/decisions.md`. Defensible rework scope — 22 Required files. Coordinator
Acceptance, Closure, commit и publication запрещены до bounded rework и нового
Approved independent review.
Fifth rework устранил FIR-B-001 defer-based cleanup для `runtime.Goexit` и
добавил regression proof. Полный status sweep классифицировал 32 документа как
22 live и 10 historical, синхронизировал design indexes, DP-013/016/017/018
EN/RU, `spec/decisions.md` и project bookkeeping. Verification Matrix,
PROCESS-002 и 19 status assertions PASS; два interrupted read-only reviews
дополнительно нашли generic drift в sections `Что существует`/`Чего не
существует` и DP-011 EN/RU. Same-slice corrections устранили его, exact Scope
Audit расширен до 26/0/0; race ограничен отсутствием `gcc`. Задача передаётся
новому independent Reviewer; Acceptance остаётся запрещённым до Approved
verdict.
Post-terminal Independent Reviewer вынес `Approved`, blocking findings 0:
FIR-B-001, DP-015 §24 isolated proofs, 32/37-document status sweep,
PROCESS-002, 25/25 status assertions, Verification Matrix и Scope Audit 26/0/0
PASS. Задача передана Coordinator для отдельного Closure Audit / Coordinator
Acceptance; Commit Gate, commit, push и publication не выполнялись.
Coordinator Closure Audit повторно подтвердил Task Contract, exact scope
26/0/0, Verification Matrix, PROCESS-002, status consistency, Approved review
0 blocking и отсутствие unexpected/staged changes. Coordinator Acceptance —
`Accepted`. Task commit `06c80265f262b654c0a4fd71db6466b4a3c5d644`
опубликован и merged через PR #26 в merge commit
`751577e839cdea3a0f35032b1339d1d9f74d28ec`; branches удалены, synchronized
`main` подтверждён.

**TASK-026:** historical Architecture Blocking Discovery на своём baseline
подтвердил отсутствие implementable DP-015 parent/phase API, private
DP-011/DP-013 Start-claim continuation, coordination exact Owner-issued attempt
с DP-014 publication/binding и authorization tuple для replacement/rollback.
Simplified Variant B отклонён; implementation scope DP-016 не уменьшен;
production/test changes, Coordinator Acceptance, commit и publication не
выполнялись. После accepted prerequisites через TASK-043 TASK-044 исторически
фиксирует `UNBLOCK TASK-026`. Superseding recheck реактивации подтверждает
DP-015 tracked-Start managed-parent плюс preclaimed `StopOld` admission
prerequisite и historical matrix 7 Direct / 9 Compositional / 2 Missing core /
1 Missing prerequisite / 0 Deferred. TASK-046 фиксирует design, а TASK-047
реализует prerequisite изолированно. Fresh reassessment принимает `READY —
UNBLOCK TASK-026` с matrix 7/10/2/0/0/0; implementation/test transition
остаётся Not Activated.

**TASK-027:** `Completed — Coordinator Accepted`. Approved/Planned DP-019 фиксирует
единый prerequisite contract: exact orchestration authorization tuple,
callback-scoped parent/phase admission, private scoped lifecycle invoker и
synchronous continuation после Owner claim и до Load. Independent Review —
Approved, blocking и non-blocking findings 0; Verification Matrix,
PROCESS-002, Status Consistency Validation и Scope Audit 24/0/0 — PASS.
TASK-026 остаётся Blocked после design acceptance — до отдельной реализации
DP-019. На момент Coordinator closure TASK-027 commit и publication ещё не
выполнялись; впоследствии task commit
`7ac0a6b372d9e54c73d024703e6d3ee4b06e15cd` опубликован через PR #27 и merged
как `2c017aace7e56a4747d3cecbe8ff3f6cf53e009f`.

**TASK-028:** `Completed — Coordinator Accepted`. После Architect handoff исходное
утверждение полного parent/phase admission boundary с Continue/Stop race
отклонено как нецелостное без pending-Stop rendezvous. Принят independently
testable partial core: durable parent/derived-phase records, callback-scoped
capabilities, strict optional `StopOld` -> `StartTarget` order, replay,
unresolved barriers и reconstruction invalidation. На closure-time Continue
gate, independent Stop coexistence, tracked-Start exception, pending-Stop
rendezvous, private managed-Flow continuation и attempt binding оставались
отдельными prerequisites.
Repeat Independent Review подтвердил `Approved`, blocking/non-blocking 0;
Verification Matrix, PROCESS-002, Status Consistency Validation и Scope Audit
24/0/0 — PASS. TASK-026 остаётся Blocked. На момент Coordinator closure
TASK-028 commit и publication ещё не выполнялись; впоследствии task commit
`d28efa4e88e02ef528c78c3ca88b3f91945069ce` опубликован через PR #28 и merged
как `ba75e54e00c3cf1d0d87ca2a985acc9699698efd`.

**TASK-029:** `Completed — Coordinator Accepted`. Bounded isolated DP-015
command-boundary Continue gate и synchronous pending-Stop rendezvous
реализованы и прошли Architecture PASS с blocking 0, Size Guard ACCEPT
(`DO NOT SPLIT`, net production `+680`) и Independent Tester PASS WITH
ENVIRONMENT LIMITATION с blocking/non-blocking 0. Focused coverage — 85.9%;
focused/package/shuffled stress `-count=100`, full tests, vet, GoDoc и diff
checks — PASS. Race build недоступен без CGO/gcc. Independent Review —
`APPROVED`, blocking/non-blocking 0/0; PROCESS-002/status/parity PASS, links
886/0, Scope Audit 25/0/0, staged/unexpected changes 0. Coordinator Closure
Audit — PASS; Coordinator Acceptance — `Accepted`; branch baseline
`ba75e54e00c3cf1d0d87ca2a985acc9699698efd`. Commit, push и publication
TASK-029 не выполнялись. Exact authorization/private
invoker, managed Flow/OwnerClaimView continuation, DP-014 attempt/generation
binding, DP-016 orchestrator и production composition остаются Planned.
TASK-026 остаётся Blocked.

Следующая рекомендация — отдельный bounded readiness/intake для lowest
remaining DP-019 prerequisite: exact orchestration authorization, private
managed invocation и OwnerClaim-to-DP-014 binding sequence. Она активирована
как design-only TASK-030, создавшая зеркальный Draft/Planned
[DP-020](../docs/ru/design/DP-020-runtime-orchestration-binding-sequence-readiness.md).
DP-020 фиксирует упорядоченное implementable разложение. TASK-031 и TASK-032
исторически приняты как partial isolated реализации Срезов 1 и 2, TASK-034
определила conformance repair, а TASK-035 реализует bounded Slice 2R
изолированно: dependency-leaf binding values, exact six-field authorization с
`OperationalDomain`, all-or-none linked identity, unique callback-scoped
command-owned rendezvous identity и sole primitive
`Boundary.ExecuteManagedStart` adapter; TASK-035 независимо принята. TASK-036
уточняет общий primitive/linked managed adapter, command-owned early/final gate,
closed continuation outcomes и revision-sandwich convergence. TASK-037
реализует этот Slice 3 protocol изолированно, включая pre-mutation aggregate
scope/revision proof, exact DP-014 revision threading и post-claim convergence;
independent code proof PASS 0/0, Independent Reviewer APPROVED 0/0 и
Coordinator Acceptance завершены.
TASK-043 реализует concrete composition-private invoker изолированно; future
callback, terminal publication, orchestration и production wiring отсутствуют.
TASK-038 активирует только Slice 4 readiness
reassessment после Reviewer rework: 7 Direct, 10 Compositional, 2 Missing,
0 Deferred; verdict `TASK-026 REMAINS BLOCKED` Coordinator Accepted после
repeat Reviewer APPROVED 0/0. Первый bounded candidate завершён и Coordinator
Accepted как design-update TASK-039: принятый Draft DP-010 contract atomic
expected-attempt Owner Stop зафиксирован. TASK-040 завершена как `Completed —
Coordinator Accepted`: contract реализован и верифицирован изолированно,
repeat final Reviewer `APPROVED` 0/0.
Documentation-only TASK-041 завершена как `Completed — Coordinator Accepted
(2026-08-20)` после синхронизации critical live status drift; final Reviewer
`APPROVED` 0/0. Private exact-scope composition invoker design завершён как
Coordinator-Accepted TASK-042 и зафиксирован в Draft DP-021. TASK-043 реализует
concrete invoker изолированно и завершена как `Completed — Coordinator
Accepted (2026-08-21)` после final Reviewer `APPROVED` 0/0 и Scope Audit
21/0/0. TASK-044 завершает отдельный bounded repository-first readiness
intake remaining TASK-026 terminal/orchestrator work и исторически фиксирует
`UNBLOCK TASK-026` с 7 Direct / 10 Compositional / 2 Missing core / 0 Missing
external / 0 Deferred. Superseding recheck TASK-026 исправляет matrix на 7
Direct / 9 Compositional / 2 Missing core / 1 Missing prerequisite / 0 Deferred
из-за missing DP-015 tracked-Start managed-parent плюс preclaimed `StopOld`
admission prerequisite. Approved/Planned DP-016 не меняется. TASK-044 `Completed — Coordinator
Accepted (2026-08-24)`, repeat Reviewer `APPROVED` 0/0, Scope Audit 16/0/0 и
PROCESS-002 Synchronized. TASK-046 завершила design refinement, а TASK-047
реализует bounded implementation prerequisite изолированно. Fresh TASK-026
readiness reassessment принимает READY boundary как historical evidence;
последующий implementation cycle remains Blocked after repeat Architecture
`NEEDS DECISION` / `SPLIT REQUIRED`. DP-015/DP-020 replay-first admission and
late-generation design completed as TASK-049 and was reconciled by published
TASK-051. TASK-057 implements the isolated prerequisite; TASK-060 subsequently
prospectively accepts its four exact claims. TASK-061 historical `READY —
UNBLOCK` and matrix remain unchanged; fresh TASK-026 evidence requires the
separate DP-015 parent-terminalization repair. TASK-062 implemented,
independently accepted, and published it in isolation; TASK-063 returns current
`READY — UNBLOCK` with matrix 7/10/2/0/0/0. At TASK-063 closure TASK-026 was
Ready to Reactivate; later reactivation proved the distinct DP-015 durable
Satisfied-outcome prerequisite and returned TASK-026 to Blocked.

**TASK-046:** `Completed — Coordinator Accepted (2026-08-25)`. Repeat Reviewer
`Approved 0/0`; Scope Audit 15/0/0; PROCESS-002 Synchronized. Approved DP-015
additive уточнён planned internal
admission contract: над exact eligible tracked primitive Start одна atomic
operation создаёт managed replacement/rollback parent и его derived
ordinal-zero `StopOld` phase, занимает sole Stop exception tracked Start этой
phase и выдаёт
только new claimant callback-scoped at-most-once authority уже preclaimed
phase. Independent Stop и parent admission имеют одного winner; replay не
получает authority; panic, `runtime.Goexit`, non-return, cancellation,
generation loss и indeterminate publication fail closed. На closure baseline
TASK-046 production/test code не менялся, implementation отсутствовала, а
implementation task была Not Activated. Впоследствии она активирована как
TASK-047; fresh TASK-026 readiness reassessment впоследствии принимает READY
boundary без активации implementation.

**TASK-047:** `Completed — Coordinator Accepted (2026-08-25)`. Bounded
implementation добавляет
`Boundary.ExecuteManagedParentFromTrackedStart`: под одной generation/ledger
linearization point создаются managed Replace/Rollback parent, derived
ordinal-zero `StopOld`, live callback capabilities, discriminated occupant sole
Stop exception и parent rendezvous. Только new claimant может callback-scoped
consume preclaimed phase; ordinary phase path и replay получают observation без
authority. Proof tests покрывают atomic visibility, оба winner order, retention
slot до завершения tracked Start, at-most-once consumption, invalid/denied/
cancelled/stale zero mutation, callback/phase panic и `runtime.Goexit`,
reconstruction, retained capability и different-Instance concurrency. Fresh
TASK-026 reassessment принимает READY boundary как historical evidence;
последующий implementation cycle remains Blocked after repeat Architecture
`NEEDS DECISION` / `SPLIT REQUIRED`. DP-015/DP-020 replay-first admission and
late-generation design completed as TASK-049 and was reconciled by published
TASK-051. TASK-057 implements the isolated prerequisite; TASK-060 subsequently
prospectively accepts its four exact claims. TASK-061 historical `READY —
UNBLOCK` and matrix remain unchanged; fresh TASK-026 evidence requires the
separate DP-015 parent-terminalization repair. TASK-062 implemented,
independently accepted, and published it in isolation; TASK-063 returns current
`READY — UNBLOCK` with matrix 7/10/2/0/0/0. At TASK-063 closure TASK-026 was
Ready to Reactivate; later reactivation proved the distinct DP-015 durable
Satisfied-outcome prerequisite and returned TASK-026 to Blocked. Independent Tester —
`PASS WITH ENVIRONMENT LIMITATION` 0/0; final Reviewer — `APPROVED` 0/0;
Scope Audit 18/0/0; PROCESS-002 Synchronized.

**Stage 2 verification completed:** для TASK-003, TASK-004, TASK-005, TASK-006
и TASK-007 соответствующий task record создан как первый content change на task
branch, а task index обновлён только после initial gate; task-before-work
ordering доказан без ослабления invariant.

**Publication history:** TASK-005 commit `99e0d3d`, TASK-006 commit
`fd0f80a` и TASK-007 commit `2e6d221` merged через PR #6, PR #7 и PR #8.
Transient pre-commit или Publisher blocker state не является durable
project-state инструкцией и реконструируется из Git/GitHub.

Builder не подключён к production launch pipeline. Design Status DP-008
остаётся Draft, Implementation Status — Implemented.

Runtime Bootstrap DP-009 реализован и проверен изолированно. Design Status
остаётся Draft, Bootstrap Implementation Status — Implemented in isolation,
Runtime Launcher Implementation Status — Implemented in isolation. Production
launch pipeline не реализован; AP-003 и AP-011 остаются integration-gated.

Runtime Lifecycle Owner DP-010 зеркально спроектирован и независимо reviewed.
Design Status остаётся Draft, Implementation Status — Implemented in
isolation. Two-phase contract `PrepareStart -> external preparation -> Start`
реализован в локальном Owner package, но не означает, что Loader/Builder
adapter, management routing или production pipeline реализованы.

Runtime Launch Flow DP-011 реализован изолированно в
`internal/runtimelaunchflow`. Design Status остаётся Draft, Implementation
Status — Implemented in isolation. Flow синхронно соединяет Owner, Loader и
Builder, но не выбирает Source, management route или Production Activation.

Runtime Source Composition DP-012 имеет Design Status Draft и Implementation
Status Implemented in isolation. In-memory Source adapter, local proofs,
Loader integration и construction proof существуют; external Source
persistence и production composition отсутствуют.

Runtime Management Routing DP-013 имеет Design Status Draft и Implementation
Status Implemented in isolation. Immutable Directory, exact Target/Binding,
policy-neutral authorization seam и local proofs существуют; concrete policy,
HTTP API, external/process-restart persistence, application wiring и Production
Activation отсутствуют.

Runtime Operational Identity Persistence DP-014 имеет Design Status Approved и
Implementation Status Implemented in isolation. Package `internal/runtimeidentity`
реализует все девять conceptual operations §21, immutable terminal completion
basis, authority-specific publication surfaces и private coherent exact-attempt
snapshot/revalidation как in-memory store изолированно. Published TASK-073
использует этот read boundary в isolated private full-tuple composer; TASK-074
реализует следующий private composition-gate slice только изолированно в
`internal/runtimecontainmentcomposition`. External storage,
HTTP API, recovery workflow, production wiring и Production Activation
отсутствуют.

Runtime Management Command Idempotency DP-015 имеет Design Status Approved;
primitive Start/Stop boundary, partial parent/phase sequential core DP-019 и
command-boundary Continue/pending-Stop rendezvous имеют Implementation Status
Implemented in isolation, полный extension DP-019 — Planned. Package
`internal/runtimecommandidempotency` реализует process-local in-memory
claim/replay boundary и применимые isolated acceptance proofs §24; external
durable storage, management integration/API, recovery, reporting и Production
Activation отсутствуют.

## Архитектурные решения

- ADR-001 закрепляет базовую реализацию Control Service.
- ADR-002 закрепляет ConfigurationVersion как декларативный Configuration DSL и единственный источник истины для будущего Runtime.
- Published ConfigurationVersion является immutable; Runtime исполняет ее без скрытой или альтернативной Configuration.
- Публичная схема Configuration DSL развивается обратно совместимо; несовместимые изменения требуют нового ADR.
- ADR-003 закрепляет компонентную архитектуру будущего Runtime, dependency injection и независимость от HTTP API и Repository.
- ADR-004 закрепляет передачу в Handshake минимальных live read-only capabilities для Host-owned Admission Gate и Runtime context без зависимости от concrete Host.
- Runtime использует только immutable Configuration Snapshot, созданный из Published ConfigurationVersion.

## Состояние релиза

- Workspace CRUD завершен.
- Configuration CRUD завершен.
- ConfigurationVersion create, publish и archive завершены.

## Что существует

- Миссия и видение продукта
- Архитектурные принципы
- Структура спецификаций
- Соглашения по оформлению ADR
- Руководства для участников и агентов
- Правила исключения файлов из репозитория
- Go module для Go 1.25
- Исполняемый Control Service
- HTTP Server на Chi Router с endpoint `GET /health`
- Встроенный local/dev Configuration Studio на `GET /` с Go-embedded plain
  HTML/CSS/JavaScript и точными asset routes; он выполняет только существующий
  create Workspace -> create Configuration -> create Draft -> update Listener
  -> publish flow
- Studio показывает только authoritative publish result: `Published`, номер
  версии и предварительный `ws://<host>:<port>/ws`; IPv6 literal заключён в
  brackets, WebSocket connection/probe не выполняется
- Studio постоянно сообщает, что `Published` не означает `Running`, данные
  сохраняются при перезапуске с тем же файлом SQLite, а URL предварительный; UI предназначен
  только для trusted local/dev и наследует unauthenticated listener Control
  Service
- Configuration адреса и уровня журнала через `UWP_HTTP_HOST`, `UWP_HTTP_PORT` и `UWP_LOG_LEVEL`
- Безопасные значения по умолчанию: `127.0.0.1:8080` и уровень журнала `info`
- Валидация Configuration до запуска сервиса
- Структурированное логирование с настраиваемым уровнем через `slog`
- HTTP timeout и graceful shutdown по `os.Interrupt` и `SIGTERM`
- Тесты загрузки Configuration и endpoint `GET /health`
- Доменная сущность Workspace с полями ID, Name, Description, CreatedAt и UpdatedAt
- Потокобезопасный in-memory Workspace repository с последовательными ID
- Service-слой с доменной валидацией Workspace и управлением временными метками
- HTTP CRUD API `/api/v1/workspaces` с единым форматом ошибок и строгой обработкой JSON
- Unit-тесты repository, service и HTTP handler Workspace
- Доменная сущность Configuration с обязательной принадлежностью существующему Workspace
- Потокобезопасный in-memory Configuration repository с последовательными ID
- Service-слой с Unicode-валидацией, UTC-временем и проверкой существования Workspace
- Вложенный HTTP CRUD API `/api/v1/workspaces/{workspaceID}/configurations`
- Запрет удаления Workspace, содержащего Configuration
- Unit-тесты repository, service и HTTP handler Configuration
- Доменная сущность ConfigurationVersion с последовательной нумерацией внутри Configuration
- Потокобезопасный in-memory ConfigurationVersion repository
- Создание Draft Version и получение списка через вложенный API `/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions`
- Проверка существования Configuration перед созданием и чтением Version
- Unit-тесты repository, service и HTTP handler ConfigurationVersion
- Публикация Draft Version через endpoint `/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions/{versionID}/publish`
- Атомарное архивирование предыдущей Published Version при публикации новой
- Инвариант единственной Published Version внутри Configuration
- Ручное архивирование Draft, Validated и Published Version через endpoint `/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions/{versionID}/archive`
- Архивирование Published Version без автоматической публикации замены
- ListenerSettings с Host и Port для ConfigurationVersion
- Значения ListenerSettings по умолчанию `127.0.0.1:8080`
- Редактирование ListenerSettings только для Draft Version
- Валидация IP-адреса или hostname без DNS lookup и диапазона Port `1..65535`
- TLSSettings с Enabled, CertificateRef, PrivateKeyRef и MinVersion для ConfigurationVersion
- Редактирование TLSSettings только для Draft Version
- Ссылки на сертификат и закрытый ключ без хранения PEM или чтения файлов
- Поддержка минимальных версий TLS `1.2` и `1.3`
- TimeoutSettings с handshake, read, write и idle timeout для ConfigurationVersion
- Значения timeout задаются в секундах и редактируются только для Draft Version
- Значение `0` отключает только read и idle timeout; handshake и write требуют положительного значения

## Authentication Domain Model

- AuthenticationSettings как отдельная metadata-секция ConfigurationVersion
- Настройки Authentication с флагом Enabled и упорядочиваемыми по Priority Provider типа `jwt`, `api-key` и `basic`
- Полная замена AuthenticationSettings только для Draft Version через endpoint `/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions/{versionID}/authentication`
- Валидация уникальности Name и Priority Provider при допустимом повторении Type
- API Key Provider metadata с Header и SecretRef внутри AuthenticationSettings
- Default Header `X-API-Key` и строгая валидация HTTP header field name
- Проверка формата SecretRef без разрешения ссылки и проверки существования Secret
- JWT Provider metadata с SigningKeys, AllowedAlgorithms, AllowedIssuers, AllowedAudiences, RequiredClaims и ClockSkewSeconds
- Signing Keys представлены SecretRef; поддерживаются algorithms HS, RS, ES и PS семейств с размерами 256, 384 и 512
- Default ClockSkewSeconds равен `60`; JWT metadata редактируется через общую секцию Authentication только для Draft Version
- Basic Authentication Provider metadata с Realm и SecretRef
- Default Realm `Universal WebSocket Platform`; SecretRef хранит только ссылку на будущие credentials
- AuthenticationValidator отделяет cross-provider и provider-specific business validation от ConfigurationVersion Service
- DefaultAuthenticationValidator не зависит от Repository, HTTP, Runtime или Persistence
- При включенной Authentication требуется минимум один enabled Provider; при выключенной Authentication настроенные Providers сохраняются и могут быть проигнорированы будущим Runtime
- Configuration domain не выполняет Authentication; Runtime API Key Provider описан ниже

## Secret References

- Принято направление Secret References: ConfigurationVersion хранит только ссылки на секреты, а не секретные значения
- Существующие CertificateRef и PrivateKeyRef соответствуют этому направлению
- Создан storage-neutral интерфейс Secret Resolver с общей валидацией и нормализацией Secret Reference
- Добавлена потокобезопасная in-memory реализация для тестирования и будущей локальной разработки
- Реальные Secret Storage backend еще не реализованы
- Resolver используется API Key и JWT Provider и подключен к production Authentication Pipeline через Runtime Host composition

## JWT Provider Design

- [Authentication proposal DP-003: JWT Provider](../docs/ru/proposals/DP-003-jwt-provider.md) предлагает Configuration-модель JWT Provider с несколькими Signing Keys, algorithms, issuers, audiences и Required Claims
- Signing Keys представлены только Secret References без хранения PEM, JWK или HMAC secret в ConfigurationVersion
- JWT Provider metadata и Runtime Provider реализованы; Runtime поддерживает только HS256, HS384 и HS512 и выполняет Provider через pre-Upgrade Authentication Pipeline

## Authentication Runtime Contracts Design

- [Authentication proposal DP-004: Authentication Runtime Contracts](../docs/ru/proposals/DP-004-authentication-runtime-contracts.md) предлагает transport-neutral контракты AuthenticationRequest, Principal, AuthenticationResult и AuthenticationProvider
- Предлагаемые контракты отделяют AuthenticationService и Provider от transport, Repository, Storage и внутреннего устройства ConfigurationVersion
- Модель ошибок различает rejected credentials, Provider error, Configuration error и Internal error
- Principal после успешной Authentication предлагается сделать immutable перед передачей в Authorization
- Созданы минимальные transport-neutral модели AuthenticationRequest, AuthenticationResult и Principal
- Созданы расширяемые интерфейсы Authentication Provider и Factory, принимающие AuthenticationProviderSnapshot и Secret Resolver
- Создан потокобезопасный Authentication Provider Registry с регистрацией Factory по Provider Type
- Registry делегирует создание Provider соответствующей Factory и не выполняет Authentication
- Реализован первый Runtime Authentication Provider для API Key с case-insensitive поиском Header
- API Key Provider разрешает Secret Reference при каждом Authenticate и сравнивает credentials через constant-time operation
- Реализован Authentication Service, последовательно вызывающий Provider в заданном порядке и завершающийся после первого успешного результата
- Реализован Authentication Bootstrap, собирающий Service из Authentication Snapshot через Provider Registry и Secret Resolver
- Реализован production API Key Factory, изолирующий преобразование AuthenticationProviderSnapshot в локальную runtime-конфигурацию API Key Provider
- Реализован Runtime JWT Provider с проверкой signature, exp, nbf, issuer, audience и Required Claims
- JWT Provider разрешает Signing Key через Secret Resolver при каждом Authenticate и поддерживает rotation без хранения Secret
- Реализован production JWT Factory, глубоко копирующий JWT metadata из AuthenticationProviderSnapshot в локальную runtime-конфигурацию Provider
- Basic Provider по-прежнему не реализован

## Runtime Architecture

- Принята последовательность компонентов от Configuration Loader и Configuration Snapshot до Monitoring
- Secret Resolver разрешает Secret References только при запуске Runtime; значения Secret остаются только в памяти процесса
- Authentication Provider Registry отделяет Runtime и Authentication Service от конкретных реализаций Provider
- Authentication использует transport-neutral контракты [Authentication proposal DP-004](../docs/ru/proposals/DP-004-authentication-runtime-contracts.md) и не зависит от WebSocket
- Реализована immutable Runtime Configuration Snapshot-модель для Listener, Authentication и optional Routing
- Реализован neutral immutable `runtimeconfigload` handoff: `LoadRequest` и `DetachedLoadResult` сохраняют declarative и operational identities, schema facts и detached ConfigurationVersion
- Реализован Configuration Loader, который загружает ровно одну pinned Published ConfigurationVersion через source boundary, проверяет completeness, identity chain, lifecycle state и schema facts и возвращает detached result
- Loader и neutral handoff покрыты unit-тестами, но не подключены к production launch pipeline Control Service или Runtime
- Реализован Snapshot Builder поверх neutral `DetachedLoadResult`: он проверяет exact schema `uwp.configuration` v1, handoff identity и все применимые Listener, TLS, Timeout, Authentication и Routing semantics
- Builder возвращает исключительно полный Snapshot без Diagnostics либо полные дедуплицированные blocking Diagnostics без Snapshot; registry содержит 93 детерминированно упорядоченных Code/Location/fixed Message rules
- Snapshot хранит полный provenance Workspace, Configuration, ConfigurationVersion ID и number, schema identity/version, Runtime Instance и Launch Attempt из ARCH-005
- Snapshot имеет private storage и detached readers для Listener, Authentication и optional Routing; вложенные collections и повторные Build не разделяют mutable logical content
- Snapshot не зависит от HTTP API, Repository или исходного ConfigurationVersion после создания
- Runtime Container хранит immutable Snapshot value и возвращает его by value через единственный метод `Snapshot()`; independent ownership сохраняется private storage и detached readers Snapshot без mutable logical aliases
- Container пока не содержит других зависимостей и самостоятельно не управляет запуском, остановкой или reload Runtime
- Реализован потокобезопасный Runtime Host, являющийся production composition root и владеющий независимой копией Snapshot и Container
- Host поддерживает lifecycle `Created -> Built -> Starting -> Running -> Stopping -> Stopped`; Restart и Reload отсутствуют
- Runtime Bootstrap принимает concrete request со Snapshot by value, startup context и fixed typed bindings, выполняет три ordered static validations, конструирует и строит не более одного Host и синхронно вызывает `Host.Start()` не более одного раза
- Runtime Bootstrap возвращает взаимоисключающий Success, structured Bootstrap Failure либо сохраняющий cause Startup Failure; Host остаётся владельцем operational composition, startup transaction и rollback
- Отдельный `PreparedRuntime` handoff был исключён принятым Architect rewrite
  DP-009 и не является target implementation
- Startup transaction публикует Listener только после успешного запуска и выполняет rollback полученного ресурса при ошибке, сохраняя исходную и rollback errors
- Host создает независимый root Runtime context после успешного запуска Listener; startup context не становится lifecycle context запущенного Runtime
- Runtime readiness становится true только после startup commit и сбрасывается в false в начале Stop
- Host владеет lifecycle-only Admission Gate, который открывается только в Running и закрывается до вызова Listener Stop
- Первый Host Stop выполняет единый production shutdown pipeline: закрывает Admission, вызывает `SessionManager.BeginShutdown`, запрашивает Stop для immutable Snapshot, отменяет root Runtime context, останавливает Listener и затем ожидает `SessionManager.Wait`
- Listener Stop и Manager Wait выполняются без удержания lifecycle mutex; их ошибки сохраняются вместе, а concurrent и repeated Stop получают один сохранённый terminal result
- Успешный Host Stop подтверждает `SessionManager.StateClosed` и пустое Reservation, Registration и Owner Lifetime Lease accounting; context-bounded Wait failure оставляет Manager правдиво в `Closing`
- Production composition до создания Listener проверяет startup-critical поля Snapshot: Runtime identity, Listener binding metadata, поддержку TLS, bounded Handshake и Write timeout (1..300 seconds), Read и Idle timeout (0..86400 seconds)
- TLS v1 использует одну startup-loaded certificate/key pair через existing Resolver; resolution/parsing/leaf-validation failures предшествуют socket acquisition. Disabled TLS не разрешает TLS references. Raw PEM очищается после parsing; safe errors сохраняют errors.Is без раскрытия raw cause через Unwrap/As/formatting.
- TLS Listener поддерживает minimum 1.2/1.3, maximum 1.3 и HTTP1-only negotiation; TLS handshake и HTTP headers имеют отдельные budgets HandshakeSeconds, затем сохраняется прежний request/pre-Upgrade budget. Это не один общий accept-to-Upgrade deadline. См. [focused TLS design](../docs/en/design/runtime-tls-enforcement.md); actual verification/acceptance определяются TASK-107 envelope.
- `HandshakeSeconds` применяется как deadline всей pre-Upgrade evaluation; истёкшее решение не может перейти к `websocket.Accept`
- `WriteSeconds` задаёт единый per-Send budget для serialized write waiting и network Write; caller deadline/cancellation сохраняются, Stop независим от write gate. Duration фиксируется до Commit; ошибки следуют existing handler/Run/Owner path без retry или новой terminal category. См. [focused design](../docs/en/design/runtime-write-timeout.md).
- `ReadSeconds` применяется к каждому полному application message: 0 отключает configured timeout, 1..86400 задаёт один бюджет ожидания и полного body/fragment reading без reset по control frames. Duration назначается до Commit; Handler получает Run scope (private idle child при включённом idle) и не расходует следующий read budget. Timeout является обычной Run failure с existing Owner cleanup/Manager accounting; normal close остаётся успешным завершением, новые termination categories не вводятся. См. [focused design](../docs/en/design/runtime-read-timeout.md).
- `IdleSeconds` применяется как Run-scoped application I/O inactivity: 0 отключает policy, 1..86400 задаёт интервал от начала Run/последнего успешного полного Read/Write. Handler time включён; fragments/control/failed I/O не обновляют deadline. Private child/watchdog не отменяет root; Run и Stop join-ят watchdog до terminal accounting. Existing default 60 seconds теперь действует. См. [focused design](../docs/en/design/runtime-idle-timeout.md).
- Реализован Listener Bootstrap, создающий потокобезопасный Listener из ListenerSnapshot
- Listener хранит локальную копию Host, Port и TLS configuration и поддерживает lifecycle `Created -> Running -> Stopping -> Stopped`
- Listener открывает TCP socket и запускает HTTP Server; `GET /ws` передаётся
  Handshake Handler, а fallback для остальных неподдерживаемых путей возвращает
  `501 Not Implemented`
- Listener корректно завершает HTTP Server, accept loop и связанные goroutine через graceful shutdown
- Listener передает `GET /ws` выделенному Handshake Handler; `websocket.Accept` выполняется только после начальной проверки Admission Gate, Authentication Allow Decision и финальной проверки Gate
- Immutable ConnectionContext содержит derived Runtime context, WebSocket connection и исходный HTTP request, используемый только синхронно при handoff
- Legacy `DefaultDispatcher` сохраняется для изолированных compatibility-тестов, но недостижим из production Runtime composition
- Production composition передает Handshake только read-only Admission capability и Runtime Context Provider; concrete Runtime Host в Handshake не передается
- Handshake преобразует HTTP metadata в transport-neutral AuthenticationRequest и выполняет Authentication до `websocket.Accept`
- Authentication Reject и operational error предотвращают Upgrade и возвращаются как HTTP rejection; Session создается только после успешного Upgrade
- Runtime composition явно передаёт Handshake и Listener минимальный callback для pre-Commit и transport terminal operational errors без diagnostics registry, event bus или глобального состояния
- Handshake сохраняет через `errors.Is` причину pre-Commit Session handoff failure в безопасной error-категории; Listener аналогично передаёт unexpected `http.Server.Serve` failure. Post-Commit outcomes проходят через synchronous Terminal Observer; DP-006 пока не определяет для него diagnostics backend
- Штатные `http.ErrServerClosed` и `net.ErrClosed` при Listener shutdown не создают ложные terminal error reports
- Первый Listener Stop выполняет shutdown, конкурентные Stop ожидают тот же terminal result с учетом cancellation context ожидающего caller, а повторный Stop возвращает сохраненный результат; независимые ошибки HTTP Shutdown и TCP Close сохраняются через `errors.Join`
- Disabled Authentication формирует explicit anonymous Principal без запуска Provider
- При включённой Authentication Bootstrap создаёт только enabled Providers и упорядочивает их по возрастанию `Priority`; активные Basic и asymmetric JWT configurations продолжают явно отклоняться до Listener Start
- Реализована минимальная WebSocket Session, которая после Authentication владеет соединением, хранит криптографически случайный ID, глубокую копию Principal, RemoteAddress и время создания
- Private transport-independent Session Core создаёт и хранит stable ID, deep-copied Principal, creation metadata и Handler до формирования transport-bound Session; Core не владеет WebSocket или lifecycle operations
- Package-private provisional preparation формирует из существующего Core один transport-bound Session в `Created` и один prospective Execution Owner в `PreCommit` как единый transaction-local unit; TransactionalDispatcher использует этот путь до Commit без запуска lifecycle, передачи ownership или publication Registration
- Provisional unit содержит private Cleanup machinery: один synchronous Cleanup выполняет Session Stop, затем panic-safe cancellation и наблюдение derived connection context, после чего возвращает один stable immutable categorized acknowledgement; repeated и concurrent calls разделяют execution/result, а committed Execution Owner вызывает Cleanup в terminal lifecycle
- Pre-Commit Session Bundle является одним structurally complete private Session-side object graph с фиксированными identities Core, Session, Owner, Cleanup и cancellation cell; TransactionalDispatcher владеет им до Commit, после которого ownership необратимо переходит Execution Owner
- Production TransactionalDispatcher подготавливает Session и dormant execution path, выполняет Reserve/Commit transaction и после успешного Commit возвращает `accepted=true` без post-Commit ownership; legacy synchronous Dispatcher остаётся только для изолированных тестов
- Создан независимый пакет `internal/sessionmanager` с потокобезопасным lifecycle skeleton `Open -> Closing -> Closed`
- Session Manager предоставляет неблокирующий идемпотентный `BeginShutdown`, context-bounded `Wait` и read-only наблюдение состояния; `Wait` не меняет accounting, а `Closed` достижим только при пустых Reservation, Registration и Owner Lifetime Lease sets
- Реализована первая полная граница Reservation transaction: `Reserve` создает уникальный за lifetime Manager `RegistrationID`, запрещает резервировать `SessionID`, уже занятый Reservation или committed Registration, и возвращает единственный Handle
- Abort атомарно удаляет Reservation, после чего ее `SessionID` можно использовать повторно; stale и concurrent Abort не имеют повторного accounting effect
- `Commit` является единственной linearization point появления Registration: он атомарно завершает Reservation, сохраняет тот же `RegistrationID` и публикует committed Registration ровно один раз; retry возвращает тот же ID только пока record существует, а после Complete сообщает `ErrRegistrationRemoved`
- `Complete(RegistrationID)` является единственной linearization point удаления Registration: первая валидная completion атомарно удаляет committed record и освобождает `SessionID`, а repeated, unknown и stale completion ничего не изменяют
- Reservation и committed Registration содержат только identity metadata, не хранят Session, WebSocket, Context или Runtime-компоненты и участвуют в shutdown accounting; Commit переносит одну accounting entry без изменения общего количества, Abort и Complete удаляют ее
- Committed registrations хранятся внутри Manager; `Lookup(SessionID)` возвращает только detached immutable `RegistrationView` с `SessionID`, `RegistrationID` и нормативным `StateRegistered`, не раскрывая Session или lifecycle capabilities
- Первый `BeginShutdown` атомарно фиксирует immutable capability-bearing `ShutdownSnapshot` только из committed registrations; Snapshot содержит `SessionID`, `RegistrationID` и Manager-bound Stop capability, не раскрывает Session или Owner, не меняется после Complete и одинаково возвращается повторными BeginShutdown
- Session не хранит исходный HTTP Request, Headers, Query, credentials, AuthenticationRequest или transport context wrappers
- Добавлена immutable transport-neutral Runtime Message модель для text и binary application messages с копированием payload и UTC-временем получения
- Session удерживает WebSocket-соединение открытым и выполняет единственный блокирующий read loop до закрытия клиента, отмены context, Stop или ошибки чтения
- Session предоставляет потокобезопасный `Send(context.Context, message.Message)` для сериализованной отправки text и binary Runtime Message без raw `[]byte` API; lifecycle mutex не удерживается во время WebSocket Write, допущенный до Stop write завершается с transport outcome, а новые writes после начала Stop отклоняются
- Добавлены immutable transport-neutral Runtime Message Context и Handler contract; Session создает отдельный Context для каждого прочитанного Message, не раскрывая HTTP или WebSocket transport, а при nil Handler сохраняет discard-поведение
- Реализован EchoHandler, возвращающий неизмененные text и binary Runtime Message исключительно через Session Send без доступа к WebSocket transport
- DP-005 Runtime Message Router завершён: optional Routing metadata проходит нормализацию и валидацию в ConfigurationVersion и `runtimeconfig.Builder`, после чего Runtime до Listener Start создаёт один immutable Router
- При наличии Routing Runtime использует strict compilation с единственным initial Handler reference `legacy`; при отсутствии Routing создаётся отдельный compatibility Router, сохраняющий прежнее Handler- или nil-discard-поведение
- Compiled Router хранит только enabled Routes, сортирует их один раз по возрастанию Priority, применяет exact case-sensitive Matchers и синхронно вызывает ровно один выбранный Handler
- Default Handler используется только после отсутствия explicit match; No Match не вызывает Handler, возвращает nil и позволяет Session продолжить read loop без legacy fallback для явно заданной Routing-секции
- Router переиспользуется всеми Session как единый immutable `message.Handler`; route compilation, sorting, normalization и Handler resolution на message hot path отсутствуют
- Middleware, Message Queue, Broadcast, публичный Session Manager Registry API и Message Persistence отсутствуют
- Архитектура Runtime принята в ADR-003; pre-Upgrade Handshake, transactional production Session handoff, Manager-aware Runtime shutdown и изолированный Configuration Loader реализованы, а production launch pipeline, operational diagnostics и supervision ещё отсутствуют
- Изолированный `internal/runtimelifecycle` реализует DP-010
  `PrepareStart`/`Start`/`Stop`/`Observe`, Owner-issued Launch Attempt,
  per-Instance serialization и truthful Host ownership без management или
  production integration
- Изолированный `internal/runtimemanagement` реализует DP-013 exact routing и
  authorization-before-mutation без Control Service integration
- Изолированный `internal/runtimeidentity` реализует DP-014 process-local
  in-memory Runtime Instance aggregate, append-only Launch Attempt history,
  immutable Owner/recovery terminal provenance и private exact-attempt
  snapshot/revalidation
- Изолированный `internal/runtimecommandidempotency` реализует DP-015
  process-local command claim/replay store и unresolved admission barriers

## Чего не существует

- Персистентного хранения Workspace
- Персистентного хранения Configuration
- Validation, Rollback и lifecycle Snapshot для Configuration Version
- PostgreSQL
- User-facing/Control Service API управления WebSocket-серверами
- Control Plane lifecycle управления экземплярами Runtime
- Production/external-durable Runtime Instance и Launch Attempt operational
  entities; process-local isolated DP-014 store существует
- Production integration Runtime Lifecycle Owner в Control Service
- Интеграция Configuration Loader в production launch pipeline
- Запуск Runtime и управление им из Control Service
- TLS rotation/reload, ACME, SNI certificate selection и mTLS (bounded TLS v1 не реализует эти возможности)
- Operational diagnostics и supervision полного Handshake Pipeline за
  пределами реализованных Authentication, configured timeout enforcement и
  Session shutdown wait set
- Проверка Basic credentials
- Асимметричные JWT algorithms, JWKS, OIDC и token revocation
- Реальные Secret Storage backend отсутствуют; Resolver передаётся explicit dependency в Host composition, Container не является service locator
- Инфраструктуры развертывания
- Инфраструктуры хранения данных
- Production/operational Admin UI; реализован только bounded local/dev
  Configuration Studio без Runtime management

Этот файл описывает реализованное состояние репозитория, а не запланированные возможности продукта. Обновляйте его только при существенном изменении этого состояния.

## Runtime Alpha Architecture Review

- 2026-07-14 выполнено двуязычное [Runtime Alpha Architecture Review](../docs/ru/reviews/runtime-alpha-review.md) ([English version](../docs/en/reviews/runtime-alpha-review.md)).
- Итоговая оценка: `Ready with findings`.
- Подтверждены immutable Snapshot, явный dependency injection, отсутствие import cycles и зависимости Runtime от Control Plane Repository, transport-neutral границы Authentication и Message, а также явная передача владения WebSocket-соединением.
- Authentication после WebSocket Upgrade, отсутствие production composition в Runtime Host, lifecycle lock во время Session Write и несогласованный результат concurrent Listener Stop устранены; неполная ограниченность lifecycle shutdown по context остается открытым finding.
- Проект остается alpha foundation и не заявляется как production-ready.

## Runtime Architectural Pattern

- Создано двуязычное активное архитектурное руководство [ARCH-001: Runtime Architectural Pattern](../docs/ru/architecture/ARCH-001-runtime-architectural-pattern.md) ([English version](../docs/en/architecture/ARCH-001-runtime-architectural-pattern.md)).
- ARCH-001 обобщает подтвержденный Alpha-вертикалью паттерн `Context -> Evaluation -> Decision -> Execution` без создания универсального Policy Engine или новых обязательных Go-контрактов.
- Зафиксированы Configuration First, проверяемые границы зависимостей, явная передача владения mutable resources, lifecycle и concurrency requirements, а также принцип Boring Core.
- Router определён и реализован по одобренному [DP-005: Runtime Message Router](../docs/ru/design/DP-005-runtime-message-router.md) ([English version](../docs/en/design/DP-005-runtime-message-router.md)); Delivery, Persistence и Plugin ABI остаются предметом будущих DP и при необходимости ADR.

## Master Engineering Plan

- Создан двуязычный живой инженерный [MASTER_PLAN](../docs/ru/roadmap/MASTER_PLAN.md) ([English version](../docs/en/roadmap/MASTER_PLAN.md)).
- План разделяет стадии зрелости Alpha, Beta, RC, 1.0 и 2.0+ без календарных сроков, performance promises или проектирования API будущих подсистем.
- Для Beta выделены эпики Handshake, Runtime Host, lifecycle hardening, Configuration validation, Router, Session Manager, Delivery, Persistence, TLS, Metrics, operational diagnostics и Plugin contracts.
- Обязательные свойства 1.0 отделены от возможностей 1.x и отложенных distributed-возможностей 2.0+.
- MASTER_PLAN не является release schedule, backlog или заменой DP, ADR, current state и архитектурных reviews.

## Runtime Handshake Pipeline Design

- Создан двуязычный Draft design [DP-001: Runtime Handshake Pipeline](../docs/ru/design/DP-001-runtime-handshake-pipeline.md) ([English version](../docs/en/design/DP-001-runtime-handshake-pipeline.md)).
- Выбрана концептуальная последовательность `Transport -> Handshake Context -> Evaluation -> Decision -> Upgrade -> Session`.
- Design переносит обязательную Authentication до WebSocket Upgrade, сохраняя transport-neutral Authentication Service и ownership Session после успешной передачи.
- Listener остается владельцем HTTP/WebSocket transport effects и не получает Provider-specific logic.
- Реализация следует основному порядку DP-001: Admission Gate, Authentication, Allow Decision, финальная проверка Gate, Upgrade и Session handoff.
- TASK-ARCH-REVIEW-010 подтвердил production-реализацию pre-Upgrade Authentication, bounded Handshake, Runtime-owned connection context и transactional ownership handoff. TASK-M10-002 добавил полный Runtime shutdown wait set; operational diagnostics/supervision остаются незавершёнными, поэтому status review DP-001 ещё требуется.
- Origin Policy, rate limiting, maintenance, IP filtering и Plugin ABI остаются future work без зафиксированных API.

## Runtime Host Composition Root Design

- Создан двуязычный Draft design [DP-002: Runtime Host Composition Root](../docs/ru/design/DP-002-runtime-host-composition-root.md) ([English version](../docs/en/design/DP-002-runtime-host-composition-root.md)).
- Runtime Host предложен как единственная production composition root одного экземпляра Runtime с явными dependency graph, startup rollback, shutdown ordering и readiness boundary.
- Определён lifecycle `Created -> Initialized -> Starting -> Running -> Stopping -> Stopped` с terminal state `Failed` и запретом Restart и in-place Reload.
- Host владеет root Runtime context, запускает Listener последним и закрывает admission до cancellation и cleanup в обратном порядке.
- Container не превращается в service locator; DI framework, reflection, generic component factories и Universal Component Registry запрещены.
- После публикации DP-002 Host стал production composition root и получил startup transaction, root Runtime context, readiness, lifecycle-only Admission Gate и полный Manager-aware shutdown wait set; `Failed` и supervision пока отсутствуют.
- TASK-M10-002 закрыл выявленный TASK-ARCH-REVIEW-010 разрыв Manager-aware shutdown. Terminal-состояние `Failed`, mandatory-component supervision и продолжение Host-owned cleanup после истечения context caller остаются невыполненными; статус DP-002 остаётся Draft до отдельной проверки.

## Runtime Session Manager Design

- Утверждён двуязычный design [DP-003: Runtime Session Manager](../docs/ru/design/DP-003-runtime-session-manager.md) ([English version](../docs/en/design/DP-003-runtime-session-manager.md)).
- DP-003 сохраняет нормативные контракты registration transaction, identity, Lookup, lifecycle Manager, shutdown accounting и реализованного capability-bearing Shutdown Snapshot; детальная модель execution из него удалена.
- Утверждён двуязычный design [DP-004: Per-Session Execution Boundary](../docs/ru/design/DP-004-per-session-execution-boundary.md) ([English version](../docs/en/design/DP-004-per-session-execution-boundary.md)).
- DP-004 определяет transport-independent Session Core и provisional preparation Session/Execution Owner до Commit без transfer ownership или visibility Registration.
- Commit является единственной irreversible publication point: Dispatcher заранее создаёт ровно один `CommitHandoff` и один dormant execution path и владеет всей pre-Commit transaction через panic-safe boundary; любой recoverable pre-Commit outcome публикует `NotCommitted` один раз, ждёт возврата path, освобождает owner-local values, выполняет Abort и возвращает `accepted=false`. Callback Runtime cancellation до Commit не существует.
- Integrated Commit под одной synchronization boundary создаёт Manager-bound immutable `CommitResult` из RegistrationID, Completion Adapter и Owner Lifetime Lease, публикует Registration, lease accounting и Stop capability Snapshot, сохраняет identity `CommitHandoff` и публикует через него `Committed` с полным result. Dormant path наблюдает тот же logical result, который возвращает Commit; post-Commit activation и capability delivery отсутствуют, rollback запрещён, а Registration удаляется только normal Complete.
- После Commit только Execution Owner устанавливает callback observation Host-owned root Runtime context до Start через race-safe registration-and-check contract; derived execution context callback не наблюдает, поэтому Session Cleanup не создаёт `RuntimeCanceled`. Все post-Commit causes используют единый order `Cleanup -> Complete -> Terminal Result -> Observer -> UnregisterAndDrain -> seal -> Terminal -> lease outcome`.
- Lifecycle Execution Owner упрощён до `PreCommit -> Committed -> Starting -> Running -> Terminalizing -> Terminal`; после Commit используется только normal terminal lifecycle.
- `ExplicitStop`, `RuntimeCanceled`, `NaturalCompletion`, `ExecutionFailure` и `RecoveredPanic` конкурируют через одну causal cell; первый source становится primary, последующие сохраняются только как bounded secondary categories.
- Terminal Result является immutable снимком execution-lifecycle outcomes, известных до Observer; поздние callback и cleanup outcomes относятся только к terminal accounting и не изменяют result. Panic-safe Session Cleanup возвращает immutable cancellation outcome. После confirmed cleanup callback `Cancellation Anomaly` допускает lifecycle до `Terminal`, но запрещает release lease; неподтверждённый lifetime callback оставляет owner в `Terminalizing`. Оба outcome оставляют `Manager.Wait` заблокированным без hidden retry.
- Release lease разрешён только после confirmed cancellation, возврата Complete и observer, confirmed `UnregisterAndDrain`, достижения `Terminal` и seal causal cell; release является последней Runtime-owned operation.
- После initiation Listener Stop drain HTTP handlers и terminalization owners выполняются параллельно; `Manager.Wait` начинается после возврата Listener Stop и не завершается до правдивой convergence Registration и owner-lifetime accounting.
- `BeginShutdown` и `Wait` разделяют неблокирующий transition shutdown и ожидание, а атомарный `Complete` реализован как единственная linearization point удаления committed Registration.
- Runtime Host остается владельцем Admission Gate и корневого Runtime context; Listener, Authentication, Router, Delivery, Persistence и diagnostics не входят в ответственность Session Manager.
- Реализованы transport-independent Session Core, lifecycle Manager, identity-safe registration transaction, read-only Lookup, immutable capability-bearing Shutdown Snapshot, Owner Lifetime Lease accounting, one-shot Execution Binding, bound Completion Adapter, Control Cell, Runtime Execution Owner и полный Owner-local terminal lifecycle до conditional Lifetime Lease release.
- Активное двуязычное руководство [ARCH-003: Runtime Foundation Migration Revision](../docs/ru/architecture/ARCH-003-runtime-migration-revision.md) ([English version](../docs/en/architecture/ARCH-003-runtime-migration-revision.md)) фиксирует завершённые Tasks 1–8 и пересмотренную последовательность Tasks 9–10; target architecture DP-003/DP-004 и production behavior не изменены.
- Текущая Go-реализация Task 9 завершает atomic Commit-to-Execution publication через domain-specific `CommitHandoff`. Successful Commit под одной Manager synchronization boundary публикует Registration, Registration-bound Completion Adapter, Owner Lifetime Lease accounting, Snapshot Stop capability и полный immutable `CommitResult`; тот же logical result получает dormant execution path. Repeated Commit проверяет identity handoff и не создаёт повторную публикацию или accounting.
- `CommitHandoffPublisher` является непрозрачной Manager-facing capability без доступных внешнему package committed-side операций. Только `ReservationHandle.Commit` может опубликовать `Committed`; Dispatcher сохраняет отдельную `NotCommittedPublisher` для pre-Commit failure path.
- Task 6 завершает Owner-local Runtime-cancellation и control-call primitives: explicit Stop и Runtime cancellation используют одну first-writer causal state; root Runtime context наблюдается только через явно устанавливаемую read-only dependency; control-call admission, outstanding accounting, panic-safe callback, idempotent unregister-and-drain result и seal после confirmed drain реализованы без production integration.
- Task 7 добавляет immutable, нативно сравнимый Terminal Result с validating construction и синхронный Terminal Observer contract.
- Task 8 завершает Owner-local terminal lifecycle: каждый claimed committed execution path проходит `Terminalizing -> Cleanup -> Completion -> Terminal Result -> Observer -> UnregisterAndDrain -> seal -> Terminal -> conditional lease release`; panic Completion и Observer изолируются, unconfirmed callback drain оставляет Owner в `Terminalizing`, а cancellation anomaly запрещает release lease после `Terminal`.
- TASK-M10-001 переключил production Runtime composition на TransactionalDispatcher: один Session Manager и synchronous composition-local Terminal Observer создаются на экземпляр Runtime, Router передаётся как `message.Handler`, а Handshake использует только transactional handoff. Live read-only input корневого Runtime context устанавливает post-Commit Runtime-cancellation observation без передачи Host-owned cancellation authority.
- Создан новый двуязычный Draft design [DP-006: Runtime Production Integration](../docs/ru/design/DP-006-runtime-production-integration.md) ([English version](../docs/en/design/DP-006-runtime-production-integration.md)), который фиксирует только production composition и shutdown cutover Task 10 без изменения DP-003, DP-004 или ARCH-003.
- TASK-M10-002 завершил production shutdown cutover: Host Stop один раз выполняет `BeginShutdown`, фиксирует capability-bearing Snapshot, вызывает каждый `RequestStop`, отменяет root Runtime context, останавливает Listener и после его возврата вызывает `Manager.Wait`.
- Реализация TASK-M10-002 закрывает acceptance criteria DP-006 8-11: Commit/BeginShutdown сохраняют одну Manager linearization boundary, успешный Stop требует закрытого Manager accounting, а Listener и context-bounded Wait errors не скрывают друг друга. Формальный статус DP-006 остаётся Draft до независимой полной проверки criteria 1-13.
- TASK-REV-013 Codex утвердил DP-003/DP-004 с одним неблокирующим clarity finding, TASK-REV-013 Kiro утвердил их без findings; TASK-DOC-016 синхронизировал Failure Matrix, composition root dependency и generic/production `accepted,error` semantics. DP-003 и DP-004 имеют статус Approved и интегрированы в production Session handoff; TASK-M10-002 завершил Runtime shutdown integration.

## Runtime Foundation Freeze

- Создан двуязычный [ARCH-002: Runtime Foundation Freeze](../docs/ru/architecture/ARCH-002-runtime-foundation-freeze.md) ([English version](../docs/en/architecture/ARCH-002-runtime-foundation-freeze.md)).
- Архитектурно стабильными признаны реализованные Runtime Host, production composition root, lifecycle, root Runtime context, startup transaction и rollback, readiness и lifecycle-only Admission Gate.
- Freeze фиксирует фактический lifecycle `Created -> Built -> Starting -> Running -> Stopping -> Stopped` и не объявляет реализованными предложенные в Draft DP-002 состояния `Initialized` или `Failed`.
- ARCH-002 оставил Router и Session ownership в полном Runtime shutdown wait
  set открытыми на момент freeze; впоследствии Router реализован по DP-005, а
  shutdown wait set — в TASK-M10-002 без изменения замороженных Runtime
  Foundation contracts. Delivery, Persistence, Operational Diagnostics и
  supervision остаются открытой архитектурой.
- Изменение замороженных архитектурных обязанностей, ownership или lifecycle-семантики требует нового сфокусированного DP или ADR.

## Handshake Runtime Dependency Boundary

- Принят двуязычный [ADR-0004: Handshake Runtime Dependency Boundary](../docs/ru/adr/0004-handshake-runtime-dependencies.md) ([English version](../docs/en/adr/0004-handshake-runtime-dependencies.md)).
- Host остается единственным владельцем Admission Gate и cancellation корневого Runtime context; Handshake получает только живые read-only capabilities через явную constructor injection.
- Draft DP-001 и DP-002 синхронизированы с ADR-0004: composition bridge передает Handshake admission permission и Runtime context access без зависимости от concrete Host.
- Handshake должен проверять admission до Authentication и повторно непосредственно перед `websocket.Accept`; Runtime context holder создается вместе с Host и активируется только при успешном startup commit.
- Финальная проверка admission непосредственно перед `websocket.Accept` является linearization point входа в admission commit; закрытие Gate до нее запрещает Upgrade.
- Session context должен создаваться как дочерний от активного Runtime context, а не от `http.Request.Context()`; root `CancelFunc` Handshake не раскрывается.
- ADR-0004 реализован минимальным capability bridge: Handshake не зависит от concrete Host, а Session context создается от активного Runtime context.
