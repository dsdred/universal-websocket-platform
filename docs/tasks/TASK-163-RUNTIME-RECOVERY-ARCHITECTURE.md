# TASK-163 — Runtime Recovery / Architecture Preparation

## Status

In Progress. See the checkpoints and the terminal Recovery Evidence Envelope.

## Task Contract

Implementation follows the recorded Owner approval and preserves its trust model.
TASK-163 delivers bounded SQLite v4 and Runtime Recovery in the existing
single-node WSS pilot. The work stops at the Commit Gate. The design-only
intake is retained below as historical context.

### Original design intake

Статус — Architecture Decision Gate, решение Owner ожидается. Режим — Design-only.
Почему сейчас — TASK-162 доставила управляемый Runtime и crash barrier. Для безопасного следующего Start после прерванного исполнения нужен отдельный дизайн восстановления.

Baseline — `c0cf45651baded3ede7d87116dbd710293119613`. Отдельный detached worktree `task-163-runtime-recovery/universal-websocket-platform`. Номер свободен по baseline, локальной истории и refs, remote refs и поиску GitHub. Роли в рамках отчёта — Coordinator intake и Architect analysis. Следующий кандидат зависит от решения Owner.

Предварительное направление Owner — автоматическое согласование долговечных фактов при достаточных доказательствах, включая существующие SQLite v3, с сохранением Crash Barrier при неопределённости. После согласования Start выполняет оператор. Runtime и WebSocket-сессии автоматически не восстанавливаются. Предпочтительна существующая модель доверия deployment без дополнительной инфраструктуры, если она даёт нужные доказательства. Это направление для рассмотрения. Архитектурное решение ожидается.

Критерий готовности отчёта — сверить baseline, предшествующую публикацию и сохранность TASK-141, описать фактическое состояние и варианты Recovery, предложить модели, границы и проверяемые срезы. Verification Plan — read-only сверка Git и GitHub, сопоставление действующих документов с кодом и тестами, проверка финального локального diff и исходных SHA-256 TASK-141. Переход к implementation, Coordinator Acceptance и публикации требует своих последующих gates.

За рамками — реализация, commit, push, публикация, автоматический Runtime restart, восстановление WebSocket-сессий, Version Replacement, Rollback, продуктовый HTTP Handler, кластеризация, HA, failover, TASK-131 Runtime liveness, TASK-152 Slice B и Force Unlock без доказательства.


## Подготовка и источники

- Local main, origin/main, Git transport и GitHub API вернули `c0cf45651baded3ede7d87116dbd710293119613`. [PR #175](https://github.com/dsdred/universal-websocket-platform/pull/175) имеет состояние MERGED, base main и head `a7e4687bc90f2fc30b23d2231c08b76c6df89e74`. Локальный checkout main чист, task refs TASK-162 отсутствуют, [go-ci](https://github.com/dsdred/universal-websocket-platform/actions/runs/48989050434/job/150679100221) прошёл. Внешние факты и acceptance в task record подтверждают завершение поставки и terminal outcome P10. Текст зафиксированного task record всё ещё говорит In Progress, а project-state использует слово «кандидат». Это статусный drift относительно проверенного merge, без противоречия в продуктовых контрактах.
- Все шесть исходных файлов TASK-141 совпали по SHA-256 с [манифестом TASK-162](TASK-162-RUNTIME-MANAGEMENT.md). Повторная проверка в конце анализа дала 6/6. Отдельно 85 полных строк манифеста TASK-162 совпали по mode и blob OID с exact baseline. Строка task-record-v1 использует проекцию и в это сравнение не входила. Исходный checkout находится на ветке TASK-141 с этими шестью изменениями.
- Источники решения — [ADR-0003](../en/adr/0003-runtime-architecture.md), [ADR-0006](../en/adr/0006-persistent-configuration-storage.md), [ADR-0007](../en/adr/0007-operator-security.md), [ARCH-002](../en/architecture/ARCH-002-runtime-foundation-freeze.md), [ARCH-004 §19](../en/architecture/ARCH-004-runtime-deployment-and-identity-model.md#19-follow-up-architecture), [ARCH-005](../en/architecture/ARCH-005-runtime-configuration-snapshot-and-loading-model.md), DP-010/011/012/013 для границ, Approved DP-014/015/017/018/019/022/023/024 для durable truth и Recovery, [DP-028](../en/design/DP-028-managed-runtime-pilot.md) для пилота. Сопоставлены с PROCESS-001/002, project context, current-state, decisions и MASTER_PLAN. DP-017 и DP-024 определяют требования, DP-028 ограничивает действующий production scope. Изменение production admission требует отдельного Owner Decision.

## 1. Текущее состояние Recovery

TASK-162 реализовала удержание локального Crash Barrier и точное чтение принятой команды после потери HTTP-ответа. При перезапуске с чистым набором фактов доступен явный Start. При старом активном Attempt или старой незавершённой команде новые мутации для Instance закрыты. Поддерживаемая новая generation восстанавливает возможность работать с другими чистыми Instances. Исполняемого перехода от локального барьера к безопасному разрешению нового Start пока нет.

## 2. Существующие механизмы

| Граница | Факт на baseline |
| --- | --- |
| Execution Generation Foundation и Containment Ledger | Offline provisioning создаёт независимый descriptor и отдельный bbolt ledger. Keeper удерживает нативную эксклюзивность до exit, валидирует authority и фиксирует append/readback generation. ReadGeneration проверяет точное членство в валидированной цепочке и выдаёт факт только о запрошенной generation. Пилотный GenerationGate использует текущую authority на входе в claim и Managed Flow. [Containment](../../internal/runtimecontainment) · [Gate](../../internal/runtimecontainmentcomposition/generation_gate.go) |
| Execution Boundary | Durable claim → Owner.PrepareStart → атомарная публикация Attempt и связи со Start → условная привязка generation к ожидаемой revision → финальный Stop/Continue → LoadExact → Build → Launcher. При NULL binding подготовка за этим cut закрыта. Отдельная per-session execution boundary управляет отменой/cleanup в живом процессе. [Managed Flow](../../internal/runtimelaunchflow/managed_flow.go) · [Continuation](../../internal/runtimeorchestrationcontinuation) · [Execution owner](../../internal/executionowner) |
| Durable Runtime Instance и Launch Attempt | Instance один на Configuration, создание атомарно с первым Start; новый Attempt привязывает точную Published version, имеет ordinal, phase, ready, stop-claim origin и generation. Частичный уникальный индекс ограничивает число активных Attempts. Условные записи используют aggregate revision. [SQLite v3](../../internal/configurationstore/runtime_schema.sql) · [Связь Attempt](../../internal/configurationstore/runtime_identity.go) |
| Command Claim и Result | Точный replay идёт перед повторной проверкой Published. Отличающийся intent конфликтует. После commit только локальный permit допускает работу. Внутренний Boundary с MemoryStorage координирует живой Flow, внешний факт принятия и результат живут в SQLite. При потере permit незавершённая команда наблюдается как unknown. Терминальный результат записывается целиком одной транзакцией, отдельно от lifecycle публикации. [Claims](../../internal/configurationstore/runtime_commands.go) · [Delegation](../../internal/runtimepilot/lifecycle.go) |
| Lifecycle Owner и Runtime Host | Owner хранит живой Host, сериализует Start/Stop, отсекает stale callbacks, обрабатывает узкий terminal listener signal. Host владеет Listener/WSS, sessions и Snapshot. Ready публикует Running; точный Stop конвергирует через Owner. SQLite принимает OwnerShutdownCompleted или NoHostProduced; StopFailed сохраняет активную связь. [Owner](../../internal/runtimelifecycle/owner.go) · [Host](../../internal/runtime/host.go) |
| Crash Barrier и graceful shutdown | SQL проверяет старые unresolved claim/Attempts и unbound Attempt без действующей связанной заявки. Нормальный shutdown закрывает приём, ограниченно дренирует worker и останавливает точных Owners в общем 10-секундном бюджете, затем закрывает SQLite. Успешный cleanup может предшествовать commit command result. Потеря containment приводит к остановке сервиса; локальная stale проверка сохраняет ограничения после возврата. [Barrier](../../internal/configurationstore/runtime_commands.go) · [Shutdown](../../cmd/control-service/main.go) |
| Dashboard Runtime Management | Защищённые GET Runtime и GET exact command, явные Start/Stop. Подтверждённый bind связан с живым локальным Owner. Stale Attempt идёт в unknown/barrier. UI хранит ключи в sessionStorage, обновляет наблюдение, повторный POST сам не отправляет. [HTTP](../../internal/runtimepilot/http.go) · [Dashboard](../../internal/configurationstudio/assets/runtime-dashboard.js) |
| Внутренние заготовки | Есть exact-attempt snapshot и одноразовый full-tuple evidence composer, отдельный read-only assessment и модели DP-024, source-affine handoff и closed owner observation. Их тесты дают изолированные доказательства. Closed Capture читает owners раздельно, а assessment не квалифицирует отсутствие durable recovery claim. SQLite-пилот через Controller.New эти seams в Recovery не соединяет. [Composer](../../internal/runtimeexecutionevidence/evidence.go) · [Assessment](../../internal/runtimerecoveryassessment) · [Closed assembly](../../internal/runtimecontainmentcomposition/closed.go) · [DP-024 §§18–21](../en/design/DP-024-runtime-recovery-claim-admission-boundary.md#18-remaining-qualification-and-durable-prerequisite-readiness) |

## 3. Недостающие механизмы

1. Независимо ожидаемая identity исходного operational storage и привязка SQLite/containment/producer provenance. SQLite v3 уже хранит связанный Start claim и generation Attempt, но в нём нет полного provenance по DP-024, квалификации исходного хранилища и доверенной защиты от незаметного совместного rollback/clone. Разные OS file locks защищают свои текущие файлы. Согласованная копия сама себя не квалифицирует.
2. Полное согласованное чтение Instance/Attempts/Commands/recovery claims и доказательство исчезновения каждого релевантного producer/permit. Нужна проверка отрицательного факта об отсутствии связи/claim при точной revision. Набор отдельных GET и LastRuntimeCommand этого не даёт.
3. Durable recovery claim, условный takeover/resume, single-issuance permit, release, сопряжённые с обычным admission и fatal fence. DurableStore пилота публикует Owner terminal basis; существующий isolated recovery publisher и тип RecoveryReconciled ещё не представлены в SQLite v3.
4. Production executor, закрывающий Attempt и primitive commands без повторного вызова старого Flow, и безопасная read-only проекция причины, прогресса и результата. Нужна отдельная проверка шва между loss of commit acknowledgement и устойчивой записью.

## 4. Архитектурные варианты

| Решение | Вариант и источник доказательств | Гарантия, ограничение и риск |
| --- | --- | --- |
| Определить предыдущий Attempt | Согласованный exact snapshot SQL с замыканием всех links и revisions. Только read-only диагностика — минимальный отдельный срез. Last command и historical Running годятся как данные истории. | SQL устанавливает фазу и связность; он одинаков для Windows/Linux. Без квалифицированных источников диагностика оставляет barrier. Сборка из несогласованных reads рискует смешать revisions. |
| Доказать отсутствие исполнения | Exact DP-022 evidence для связанной generation и DP-024 proof потери prior issuer/producer. Для unbound — coherent NULL binding, доказанная потеря producer и обязательный pre-Load cut; для command-only — полный set и отсутствие линка, записываемого атомарно с Attempt. | Для bound Attempt доказываются только покрытые in-process ресурсы при валидном Windows или Linux containment. Новый токен, PID, bind, health, таймаут, события логов или факт закрытия SQLite сами по себе недостаточны. Внешнее выполнение и платформы вне профиля остаются Unknown. |
| Восстановить команды | Точный replay уже записанного результата. Для unresolved — durable recovery claim и условное завершение по существующей доказанной связи. Альтернатива — оставить unknown локально до квалификации. | Windows/Linux используют одну SQL семантику. Ключ и intent сохраняются, старый permit не возвращается. Повторный запуск операции способен создать другой Host или Stop другого Attempt. Одна лишь запись ready доказывает историческую фазу, но не восстанавливает полный первоначальный result. |
| Завершить Attempt | Сохранить подлинный терминал Owner. При доказанном process loss/non-preparation — условный Failed с RecoveryReconciled. При спорных фактах — оставить владение и barrier. | Повторное наблюдение сохраняет immutable ID, версию и basis. Termination и отсутствие покрытых ресурсов не доказывают выполнение Host shutdown. Вызов Stop через новый Owner потерял бы исходный Host и его authority. |
| Снять Crash Barrier | Durable claim и последовательные conditional cuts с проверкой перед release. Оптимизация — один атомарный SQL cut для Attempt и связанных команд после claim при доказанной эквивалентности DP-017/024. Альтернатива — оператор инициирует тот же доказательный протокол, например bounded maintenance action. | Автовосстановление записей применимо только при квалифицированном профиле и доказательствах. Ручной триггер добавляет защищённую операцию и аудит, при этом требования к authority сохраняются. Удаление строк или снятие барьера по смене generation теряет доказательства и открывает гонку. |
| Повторный Start | Обычный явный Start с новым ключом, свежей проверкой точной Published версии, текущей generation и новым Attempt. | Один стабильный Instance, новый Attempt/Host/Snapshot. Архивированная версия остаётся в истории. Повтор старого ключа возвращает старый receipt; наблюдение и логин не создают новую команду. Занятый порт по-прежнему может привести к обычной ошибке Start. |
| Dashboard | Добавить read-only состояние в существующий Runtime GET и проекцию exact command. Альтернатива — отдельный endpoint для истории, если понадобится больше одного исторического Attempt. | Первый вариант сохраняет область, authority и совместимость API. При отдельном GET потребуется корреляция revisions для согласованного снимка. Оба варианта работают через прежнюю operator boundary и EN/RU projection. |

Более широкий вариант — сначала довести общую DP-024 real-owner qualification для всех потенциальных primitive/parent/phase consumers. Он сохраняет единый общий протокол, но увеличивает число владельцев, файлов и предпосылок. Для пилота предпочтителен узкий SQLite-адаптер с теми же семантическими гарантиями и явным доказательством отсутствия parent/phase записей в поддерживаемом составе. Если общему DP-024 потребуется поправка для такого адаптера, её следует согласовать отдельно до реализации.

## 5. Рекомендуемый сценарий

После запуска с подтверждённой authority сервис ограниченно оценивает и согласует накопленные факты по одному Instance. Можно отложить конкретный Instance с Unknown, сохранив authoring и независимые чистые Instances, пока общий storage/authority квалифицирован. Начальная оценка закрывает новое admission там, где полный статус ещё не определён. Триггер — внутренний restart pass с ограниченным параллелизмом и повтором только от подтверждённого durable checkpoint. Чтение HTTP остаётся read-only.

Оператор видит результат, заново входит при необходимости и явно запускает текущую подходящую Published version. Обычный Start создаёт свежий Attempt, после Ready внешний клиент устанавливает новое WSS-соединение с проверкой сертификата и X-API-Key. При чистом graceful shutdown recovery claim не требуется. При исчерпанном shutdown бюджете применяются те же правила, что при аварии.

## 6. Модель состояний

Модель разделяет lifecycle Attempt, состояние команды и состояние admission. Pending относится к живому permit, Unknown — к отсутствию определённого результата или доказательства, Terminal — к неизменяемому результату.

| Класс Assessment | Доказанный переход |
| --- | --- |
| Clean | Полный согласованный набор, нет активного Attempt, unresolved commands и recovery claim. Admission открыт при текущей authority. |
| Command only | Потерян prior issuer, линк и lifecycle mutation достоверно отсутствуют. Закрыть только точную команду с безопасным recovered-no-mutation outcome. |
| Unbound Attempt | Exact Attempt связан со Start, binding отсутствует при совпадающей revision, prior producer утрачен, Load был закрыт. Failed/RecoveryReconciled, затем failed-before-preparation для команды. |
| Bound execution terminated | Для Launching/Running и Stop in progress доказаны prior-generation loss и отсутствие покрытых ресурсов. Failed/RecoveryReconciled и точные interrupted results. Исторический ready сохраняется. |
| Shutdown completed | Уже существует точный OwnerShutdownCompleted для той же пары Attempt/generation. Сохранить терминал и допустимое stopped/satisfied для точной незакрытой Stop. NoHostProduced остаётся своей отдельной Owner basis и поддерживает только выводы, которые она доказывает. |
| Release-only | Attempt/команды закрыты, claim остался. Повторная qualification и условный release без повторной публикации. |
| Live orphan / Unknown / противоречие | Барьер остаётся. Неоднозначный источник или indeterminate commit требует exact readback. При дефекте общей trust boundary закрывается общий admission. |

Для command-only, unbound и terminated предлагается последовательность
`Fenced → Assessed → Claimed → Attempt resolved → Commands resolved → Verified release → Ready for explicit Start`.
Нет активного Attempt — шаг Attempt resolved подтверждается чтением. Release-only продолжает существующий claim после новой проверки фактов и утраты предыдущего permit. При потерянном recovery permit следующий процесс доказывает завершение его issuer, читает точный claim и лишь затем выдаёт новый одноразовый permit. При остановке между шагами сохраняется последний durable cut. При потере только HTTP-ответа текущий worker может завершить команду штатно; exact GET возвращает уже совершённый commit. При потере ответа SQL commit переход определяется чтением строки и revisions, включая проверку неизменности всего ранее зафиксированного результата.

Если Start-result отсутствует, а исторический Ready успел сохраниться, после подтверждённого process loss закрыть команду явным interrupted/recovered outcome по DP-017. Уже записанный успешный Start сохраняется как исторический результат. Если после Stop ресурсы доказанно исчезли, а Owner basis не сохранилась, записывается Interrupted/Failed. Если точная связь или исход команды неоднозначны, остаётся unresolved.

## 7. Гарантии безопасности

- Recovery оперирует exact domain и исходным storage, Workspace/Configuration/Instance, immutable intent и command key, Attempt, version, provenance, generation и revisions. При изменении любого значимого факта старое решение теряет силу. Прикладная блокировка и SQL CAS упорядочивают создание claim, обычный admission и release.
- Evidence собирается вне короткой mutating области. Внутри повторно проверяются affinity, revisions, полный set, текущее право и fatal fence. Реализация должна показать линеаризацию при одновременной потере authority. Lock/SQLite alone не доказывает OS termination, а внешний callback под owner lock нарушит DP-024.
- Перед выдачей recovery permit подтвердить commit точного durable claim. Перед открытием admission согласованно доказать отсутствие active Attempt и всех unresolved commands, отсутствие конкурирующего claim и подтвердить release. Stale SQL result и partial closure сохраняют fence. После restart допускается свежая квалификация уже закоммиченного release.
- Runtime Host и operator authorization остаются в штатных границах. Recovery не владеет Listener, Snapshot, Secrets или активными клиентами. Новые WSS-сокеты возникают только через явный Start, исторический Running хранится отдельно от фактов новой сессии Control Service. Конфигурационное Delete не становится способом расчистить Instance.

## 8. SQLite и API

### 8.1. Происхождение SQLite и обнаружение устаревших копий

У Recovery три независимых вопроса. Исходная ли это SQLite для данного deployment, достаточно ли свежи её операционные факты и завершилось ли конкретное прежнее исполнение. Проверка одного вопроса не даёт ответа на остальные. Текущий `UWP_STORAGE_PATH`, file lock, проверка SQLite schema/integrity и сравнение открытого файла с путём дают полезные факты о текущем open. В v3 при этом отсутствует сохранённое независимое ожидание, какой исходный физический файл и deployment приняты для Recovery.

| Вариант | Что можно доказать | Ограничение и решение |
| --- | --- | --- |
| Защищённый путь и существующие проверки SQLite | Один текущий владелец открытого локального файла, поддерживаемая и согласованная схема. Административная защита пути уменьшает возможность подмены. | Валидная копия по тому же пути проходит многие из этих проверок. Использовать как предусловие, одного пути для legacy admission недостаточно. |
| Привязка исходного файла в существующей защищённой конфигурации deployment | Независимо установленное ожидание связывает operational store с containment domain, локальным root и проверяемой идентичностью файла. Identity сравнивается на уже взятом под lock handle. Это позволяет обнаружить типичную замену файла, перенос и копию с другой физической identity. | На Windows кандидат опирается на identity тома и файла, на ext4 — на identity файлового объекта с защитой от повторного использования и проверкой mount/root. Нужны tests обеих платформ. Per-file identity не отличает перезапись прежнего файла на месте или rollback тома с сохранением identity. Для старого v3 исходный файл должен быть независимо установлен по доверенной истории deployment. Первое открытие неизвестного файла не создаёт такое доказательство. |
| Независимо закреплённый checkpoint для миграции или восстановления из backup | Защищённая запись доверенного cut связывает deployment, исходный файл и согласованный снимок операционных фактов, например проверяемый digest или revision и полный состав подтверждённого cut. Сравнение обнаруживает возврат ниже известного cut, расхождение подтверждённого содержимого и некоторые неполные restore. | Checkpoint после аварии, созданный только по предъявленной копии, давность не подтверждает. Периодические checkpoints оставляют окно после последнего закреплённого cut. Для строгого обнаружения допустимых откатов внутри окна нужен внешний witness каждого релевантного перехода или равноценный протокол. Понадобятся правила порядка, readback и crash cuts между двумя источниками. |
| Граница доверия существующего deployment | Независимая привязка файла и защищённая эксплуатация исключают несанкционированную замену или откат в заявленной модели. Подозрительный restore становится отдельным событием и закрывает автоматическое согласование до квалификации. | Допущение об отсутствии незаметной перезаписи или совместного rollback должно быть явно подтверждено и проверяемо в выбранном профиле. Две согласованные копии с одинаковыми наблюдаемыми фактами невозможно отличить по этим же данным. Если текущая модель допускает такой откат, требуется независимый источник свежести либо сохранение барьера. |

Рекомендация для рассмотрения — повторно использовать существующую защищённую конфигурацию deployment и нативные проверки исходного SQLite файла. Применять независимый checkpoint там, где он уже доступен и необходим для доказательства выбранного cut. Новая внешняя служба или отдельный постоянно работающий журнал имеют смысл только если Owner требует более сильную гарантию и существующая модель её не даёт. UUID, digest или счётчик, сохранённый только внутри предъявленной SQLite, откат этой SQLite не обнаруживает.

### 8.2. Допуск существующих записей SQLite v3

Цель первого выпуска — автоматически согласовывать **доказуемые** случаи v3. До миграции требуется квалифицировать происхождение и достаточную свежесть исходного store. После этого проверить полный связанный набор в одном согласованном срезе. Claim generation и привязка Attempt уже есть в v3, но полное DP-024 provenance отсутствует. Нужен отдельный согласованный контракт, который по каждому разрешённому случаю связывает наблюдаемые записи и гарантии stock binary с полным набором прежних полномочий. Семантика миграции сохраняет различие между проверенными legacy facts, native provenance новой схемы и неизвестным происхождением.

| Существующий случай v3 | Возможный вывод после квалификации |
| --- | --- |
| Завершённый результат уже durable | Сохранить результат и точный replay. Его наличие не даёт права запускать новый Attempt при других незавершённых фактах. |
| Start claim без Attempt | При доказанном завершении issuer generation, согласованном отсутствии связи и проверенном атомарном cut появления Attempt и его связи со Start допустим recovered-no-mutation. Отсутствие строки в неподтверждённой копии ничего не доказывает. |
| Связанный Attempt без binding | Проверить claim, Attempt, exact version, непротиворечивость phase/ready, завершение issuer и гарантию stock pre-Load gate. Допустим как failed-before-preparation, если каждый релевантный producer объяснён. |
| Связанный Attempt с binding | Проверить совпадение исходного Start и Attempt, lineage точной generation и границу покрытых ресурсов. Для unresolved Stop независимо проверить его exact expected Attempt, claim generation и допустимый lifecycle cut. При доказанном process loss допустим Failed/RecoveryReconciled. |
| Durable Owner terminal и отсутствующий command result | Сохранить Owner basis. Точную Stop разрешается закрыть как доказанно выполненную только по OwnerShutdownCompleted и точной связи команды с Attempt. Для других исходов требуется отдельное обоснование. |
| Неполная связь, неизвестный writer, неоднозначная freshness или конфликт источников | Instance остаётся закрытым. При сомнении в исходной SQLite или общем ledger закрывается общий Runtime admission. |

Миграция переносит исходные идентичности, связи и историю. Отсутствующие origins нельзя получить из новой generation. Legacy claim или Attempt без достаточных доказательств сохраняется для последующей оценки. В первом релизе нужен проверенный положительный путь с реальным v3 от stock TASK-162, иначе требование совместимости останется незакрытым.

### 8.3. SQLite и Containment Ledger

SQLite владеет lifecycle, command, recovery claim и release. Containment Ledger владеет доменом, цепочкой generation и доказательством о власти текущего keeper. Сверка начинается с независимо ожидаемой связи этого store с этим containment deployment. Из согласованного снимка SQLite берутся полные ссылки и revisions. Затем ledger проверяется для каждой релевантной старой generation. После получения evidence публикатор повторно проверяет revision, полный набор связей, текущую authority и fatal fence перед SQL CAS.

Допустимые промежуточные разрывы следует явно моделировать. Ledger может законно продвинуться, если процесс получил generation и завершился до SQLite claim. SQLite из старого снимка также может ссылаться только на подлинные старые записанные generations. Поэтому ни наличие generation в цепочке, ни расстояние до её tail не доказывают свежесть SQLite. Отсутствующая или чужая generation, противоречивый tail и неизвестная принадлежность к deployment сохраняют барьер. Ledger не доказывает, что Host отработал shutdown contract, и не заменяет точную Owner basis.

Предпочтительно оставить формат Containment Ledger в исходных границах. Recovery release фиксируется только в SQLite после подтверждённого claim и перепроверки evidence. Общей транзакции SQLite/bbolt не предполагается. Если для выбранной модели всё же понадобится межхранилищный witness свежести, его порядок commit, readback, indeterminate cuts и защита от совместного rollback требуют отдельного Owner решения.

### 8.4. Схема и management API


Предлагается versioned migration v3 → v4, если Owner выбирает production Recovery. Минимальный кандидат — добавить durable recovery records и authentic provenance, immutable release history и уникальность unresolved claim по Instance, расширить допустимый terminal basis на RecoveryReconciled и allowlist command reason/outcome. Command/aggregate/recovery сравниваются по revisions или эквивалентному полному CAS с проверкой membership. Сохранить SQLite single-owner, constraints и транзакционные проверки; старый binary должен отказаться от неподдерживаемой новой схемы.

Сохранить защищённые Start/Stop и exact GET. Расширить Runtime GET additive полями о состоянии recovery, безопасном reason и exact previous Attempt, отдельно от текущего bind, и проекцию command result стабильными recovery reasons. Сохранить no-store, scope, operator/CSRF, opaque IDs, 202 для подтверждённого живого pending, стабильное чтение terminal/unknown. Не публиковать raw ledger, producer metadata, внутренние исключения, TLS пути или секреты. Новая mutation route для рекомендуемого варианта не нужна. Расширение management API обсуждается отдельно от исключённой продуктовой возможности HTTP Handler.

## 9. Dashboard

Отдельно показать «Проверяем предыдущее исполнение», «Восстановление», «Заблокировано» с безопасной причиной или «Готов к запуску». Отображать предыдущие Attempt/Version и outcome как историю, current Running Version и bind только при точном живом Owner. Защищённый Refresh читает состояние и сохранённый ключ и обновляет bounded UI. Потерянный HTTP-ответ и 404 оставляют exact key для наблюдения; отсутствие записи может разрешить очистку записи UI лишь по отдельному согласованному proof отсутствия незавершённой отправки и durable claim. Для принятой команды путь разблокировки UI — exact terminal GET; он снимает локальное ожидание и открывает явный Start только при свежем разрешении сервера. Проверить reload, выбор другой Configuration и re-login с сохранением scope ключа. Управление доступно средствами клавиатуры, EN/RU статус озвучивается через существующий компонент состояния.

## 10. Windows и Linux

- Windows native — проверка нового эксклюзивного non-inheritable global named event для доверенного deployment, закрытие handles при фактическом завершении процесса и подтверждённая predecessor chain. Фиксированный локальный storage, защищённый descriptor, отказ при alias/reparse/copy/подмене. Для штатного сценария доставить console interrupt, для аварийного — завершить настоящий процесс и дождаться его выхода. При занятом capability или неопределённой проверке barrier сохраняется.
- Ubuntu WSL2/ext4 — one-boot/one-network-namespace профиль, abstract AF_UNIX SOCK_CLOEXEC, локальный ext4 с проверяемой root/mount/file identity. Для штатного сценария SIGTERM, для аварийного SIGKILL. Смена boot, netns, mount или недоступный scope отклоняются. WSL shutdown/reboot может изменить scope и требует отдельной trusted requalification; автоматическая поддержка полного reboot в этом срезе отсутствует. DrvFS и сетевое хранилище вне профиля.
- Обе платформы — два независимых процесса, реальные PID/exit используются тестовым harness для оркестрации, реальные WSS подключения подтверждают продуктовую приёмку. В runtime proof источником служит точная квалифицированная authority и durable correlation. Контроль порта применяется как проверка результата, без предоставления права на release.

## 11. План реализации после Owner Decision

| Срез | Один проверяемый результат |
| --- | --- |
| A. Provenance и storage | Определить и проверить independent expected operational authority. Миграция, проверяемая квалификация исходного v3, доказательные случаи восстановления v3, квалификация новых producer facts и fence при неподтверждённых legacy rows. Закрыть ключевой readiness риск до mutation. При срабатывании Size Guard provisioning и migration/producer writing — отдельные подэтапы. |
| B. Read-only classification | Coherent SQLite snapshot, привязка DP-022 evidence и DP-024 qualification в закрытом внутреннем composition, матрица proven/unknown. Read-only API можно отложить до E. |
| C. Durable claim/admission | Claim CAS, exact commit confirmation, single issuance и conditional resume. Обычный Start/Stop и fatal invalidation проходят один ordering gate. Без публичного recovery wiring. |
| D. Reconciliation/release | D1 — conditionally close exact attempt + primitive commands с durable checkpoint, без release. D2 — verify/release и bounded startup wiring. Срезы сохраняют безопасность при любой остановке и дают отдельные тестовые результаты. |
| E. API/Dashboard и продуктовая приёмка | Safe read-only projection, EN/RU, retained command key и ручной Start. Тесты stock binary, браузера и внешнего WSS. До полной приёмки продуктовая активация остаётся закрыта. |

После решения обновить нужные зеркальные DP-028 и DP-017/024, если меняется или уточняется их реализационная граница, DP-018 для нового allowlist при необходимости. При новой долговечной trust model — зеркальный ADR или обновление ADR-0006 по решению Owner. Task record, spec/current-state, PROJECT_CONTEXT и MASTER_PLAN синхронизировать при соответствующем принятом изменении, CHANGELOG при поставке пользовательской возможности. В текущем Design-only обновляется только этот внутренний отчёт; нормативные зеркала, фактическое состояние продукта и release notes до решения неприменимы.

## 12. План тестирования и доказательства

Существующее покрытие для переиспользования — subprocess tests containment и supersession, тесты SQLite durable claim/replay/barrier и migration, Managed Stop during Start, [TestManagedRuntimeExternalWSS](../../cmd/control-service/runtime_wss_test.go), browser harness и DP-017/024 isolated tests. Для будущей матрицы нужны дополнительные stock-binary cuts и recovery wiring, поэтому эти тесты служат базой и не доказывают готовность Recovery.

- Штатное завершение и restart после Running с реальным клиентом. Проверить shutdown basis, закрытие старых сессий, сохранность exact results, отсутствие лишнего claim. Повторный явный Start выдаёт новый Attempt при том же Instance. Внешний клиент проверяет сертификат, API key и text/binary echo; неверный ключ или cert отклоняется.
- Hard kill на каждой границе Start: после claim, между публикацией Attempt и binding, после binding/до Load, после bind/до Ready, после Ready/до result. Для Stop: после claim, после Stopping, после Host cleanup/до durable terminal, после durable Owner terminal/до result. Отдельно потерять только HTTP-ответ посредством разрыва клиента после фактического commit. Использовать детерминированные сигналы готовности harness и проверку durable facts; различать аварии в instrumented cut и end-to-end stock binary.
- Повторить kill после durable recovery claim, после lifecycle closure, после command closure и после release commit до подтверждения. Проверять readback, монотонный resume, отсутствие дублей permit, одинаковый terminal replay, отсутствие нового Attempt до click. Параллельные Start/Stop/recovery claim, shutdown during assessment, competing process, lost authority при reserve/commit и stale UI response должны быть отдельными проверками.
- Негативная матрица на Windows и WSL — missing/corrupt ledger, чужая и отсутствующая generation, legacy orphan, копия/restore/подмена operational DB, cross-scope, смена netns/mount/boot и отказ проверки. Lock и WSS network results проверить на обеих платформах. Затронутый Instance остаётся закрытым; отдельный чистый Instance продолжает работать при сохранённой общей authority. Проверить migration rollback, idempotent reopen, SQLite integrity/FK, operator-origin/CSRF, отсутствие утечки данных.
- Для provenance и freshness отдельно проверить новую физическую копию, подмену по штатному пути, перезапись исходного файла старым содержимым, rollback SQLite отдельно от ledger, совместный restore и достоверный неподменённый v3 с loss cuts. Для каждого случая зафиксировать, какое наблюдение обнаруживает проблему, где действует допущение о доверенной эксплуатации и где остаётся Unknown.
- Перед Coordinator Acceptance сравнить реальные blob bytes/OIDs/modes с exact baseline и reviewer manifest. Создать будущий tree через временный индекс, проверить имена, modes, BOM/EOL, целевые patch hunks и unchanged bytes, сверить результат `git ls-tree` и `git cat-file`. Воспроизводить исходные байты из Git objects в изолированной копии на ext4; Windows checkout может преобразовывать EOL. Повторить сравнение на будущем Commit Gate. Общий Git config и реальный index для prospective proof не менять.
- До Coordinator Acceptance на prospective tree воспроизвести все локально доступные обязательные команды [go-ci.yml](../../.github/workflows/go-ci.yml) с Go 1.26.5, GOTOOLCHAIN=local. Запустить точную NUL-delimited проверку `git ls-files -z -- '*.go'` и `gofmt -l` для каждого отслеживаемого Go-файла, затем `go build -mod=readonly ./...`, `go test -mod=readonly -count=1 ./...`, `go vet -mod=readonly ./...`, `CGO_ENABLED=1 go test -mod=readonly -race -count=1 ./...`, `go mod tidy -diff`, `git diff --exit-code -- go.mod go.sum`. Зафиксировать Windows native и Ubuntu WSL2/ext4 версии, реальные subprocess и browser/WSS результаты, CGO-free build и platform-specific limitations. Hosted ubuntu-24.04, action wrappers и protected remote result остаются отдельным будущим hosted gate.

## 13. Size Guard

Общий инкремент затрагивает больше одного архитектурного контракта и независимо проверяемого поведения, следовательно нужен split. Перед каждым срезом заново инвентаризировать пути и строки с включением тестов и зеркал. Триггеры PROCESS-001 — свыше 15 файлов, 500 строк production, одного нового package, одного нового контракта или одного поставляемого поведения. План целится в один контракт на срез и reuse существующих packages. Измерить точный prospective file set в каждом scope audit. При пересечении порога — оценить целостность safety proof или разделить; оценка плана не предоставляет waiver. Здесь один локальный Design-only файл, production/test изменений нет.

## 14. Решения, требующие Owner Approval

1. Разрешить bounded production Recovery в существующем in-process pilot на Windows native и в поддерживаемом same-boot WSL2/ext4 профиле, с внутренним автоматическим reconciliation данных и только явным Start.
2. Выбрать narrow SQLite adaptation DP-024 либо общую real-owner qualification до wiring. Утвердить независимый источник ожидаемой authority, provisioning/restore и границу anti-rollback. Утвердить доказательные legacy v3 cases первого выпуска, допустимые источники подтверждения исходного файла и политику для неразличимых rollback/copy. Подтвердить границу использования Containment Ledger и необходимость дополнительного witness только при недостаточности существующей модели.
3. Подтвердить отдельные durable claim/attempt/commands/release cuts, правила Started/Stopped history и безопасные recovered outcome categories. Утвердить migration и API/Dashboard projection, включая UX при indeterminate/unknown.
4. Утвердить порядок срезов и суммарный end-to-end критерий. Первый кандидат после решения — A, с точным intake и независимой проверкой. Активация конкретной реализации требует новой команды.

**STOP — Architecture Decision Gate.** Отчёт является предложением. Производственные тесты Recovery относятся к последующим срезам.



## Owner Decision и начало реализации

Статус реализации — In Progress, intake Slice A. Owner утвердил bounded Runtime Recovery и разрешил реализацию специальным решением TASK-163. Разделы 1–14 сохраняют исходный архитектурный анализ. Архитектурный gate из конца отчёта пройден отдельным решением Owner.

- Task Mode — Implementation. Why Now — опубликованная TASK-162 сохраняет Crash Barrier после потери старого процесса. Поддерживаемые deployment нуждаются в проверяемом пути от барьера к новому явному Start.
- Exact baseline — c0cf45651baded3ede7d87116dbd710293119613, tree dc21df923c598e85c5326347d4abbbe1ddf55bad. Рабочая ветка — codex/task-163-runtime-recovery в отдельном worktree. Перед этим дополнением единственным изменением worktree был данный исходный architecture report, raw SHA-256 b7d66b6d81add8e629e898ed52ee29ce0780bb64582b10e92f1836151f005990. Изменения TASK-141 находятся в другом checkout.
- Definition of Done — qualified storage provenance и legacy v3 со штатным бинарником TASK-162, атомарная v4 migration, production reconciliation с durable Claim/Attempt/command/release cuts, read-only API/Dashboard EN/RU, штатный новый явный Start и внешний WSS text/binary. Обязательны exact Git blob integrity, local go-ci, native Windows, WSL2/ext4, independent Review и Coordinator Acceptance. Финальный gate — STOP перед stage/commit.
- Scope и порядок — A storage/provenance, B read-only classification, C claim/admission, D1 reconciliation, D2 release/startup, E API/Dashboard/приёмка. Перед каждым срезом — Size Guard. Роли по порядку — Coordinator, Architect, Documentation Agent, Developer, Tester, независимый Reviewer, Coordinator. Slice A выполняет qualification до Recovery mutations.
- Out of Scope — автоматический Start и восстановление сессий, replacement/rollback версии, продуктовый Backup/Restore, HTTP Handler, clustering/HA/failover, child-process execution, внешний freshness witness, TASK-131, TASK-152 Slice B и Force Unlock. Containment ledger продолжает владеть execution authority. Совместный откат доверенных локальных источников и незаметная административная перезапись на месте находятся за пределами гарантии.
- Verification Plan — матрица §12 с реальным v3 от stock TASK-162 и проверкой atomic rollback. Текущий первый незавершённый checkpoint — storage provenance readiness. Следующий кандидат — классификация B после приёмки A. Новая задача не активируется.

### Size Guard и Existing Coverage Report для A

Разделить A на A1 (provisioning и независимая identity), A2 (atomic v4 migration), A3 (legacy/native provenance и полный состав durable facts). У этих частей различное доказуемое поведение. Переоценивать набор файлов и контрактов на каждом переходе.

- Existing Coverage — TestControlServiceBinaryRestart запускает штатный бинарник, а TestManagedRuntimeExternalWSS включает SQLite v3 и проверяет управляемый Runtime через внешний WSS. TestRuntimeOperationalMigrationPreservesOperatorAndRollsBack проверяет предшествующую migration, TestDurableRuntimeClaimAttemptAndCommandReplay и TestRuntimeCrashBarrierAndDeleteRace покрывают durable linkage/replay и crash barrier. Existing containment tests покрывают локальную identity и отдельный execution scope.
- Coverage Gap — требуется внешнее ожидание identity конкретного operational SQLite, проверка удерживаемого физического файла, отрицательные alias/replacement/mount/restore сценарии, подтверждённая история реального v3 в защищённом deployment, v4 upgrade/rollback и отказ старого binary. Внутренние v3 fixtures и положительный WSS baseline сами по себе этот gap не закрывают.



### Slice A1 — interim handoff

Состояние — In Progress. Реализован промежуточный набор Native Storage
Provenance. `runtime-storage observe` читает physical identity открытого
файла под эксклюзивным lock без запуска SQLite. Квалифицированное открытие
сверяет независимое ожидание до SQL open и после получения SQL-соединения,
до подготовки схемы. Сравнение включает deployment, domain, execution scope,
локальный корень, имя и нативную identity файла. На NTFS используются
FILE_ID_INFO и creation time. На ext4 используются файловый handle с inode
generation и проверка mount. Устойчивость пути требует защищённого
пространства имён и установленного порядка обслуживания по ADR-0006.
Известная подмена или restore требуют отдельной доверенной квалификации.
Согласованный откат локальных источников и незаметная административная
перезапись на месте остаются вне гарантии.

- Size Guard — 14 путей A1 (9 Go, зеркала ADR/DP-028 и task record) и шесть
  путей отдельной статусной синхронизации TASK-162 по P10. Один существующий
  storage contract уточнён, новых Go packages нет. Bounded A1 оставлен
  отдельно от A2 v4 migration и A3 qualification durable facts.
- Tested prospective tree — `666ee5036516c5d76b23b0abf4e2682c4cf73b07`.
  Двадцать строк raw path-манифеста
  `path NUL mode NUL blob OID NUL file SHA-256 NUL`, отсортированных по
  unsigned UTF-8 path bytes, дают SHA-256
  `0c79eeaddbd272afeb82fa964fc39a3905d47de96706d6e153587d9d79d07ba3`.
  Временный индекс и отдельная ODB использовали exact baseline. Проверены
  scope, mode, raw blob OID, отсутствие BOM на изменённых путях, LF на Go
  путях и совпадение исходных blob за пределами diff. Тестовое дерево извлечено
  напрямую из raw Git blobs. Это evidence snapshot до данного handoff,
  без Coordinator Acceptance. Windows `git archive` в данном окружении
  менял EOL, поэтому служил только диагностикой. Реальный индекс пуст.
- Independent Review — Approved with Findings для промежуточного набора.
  Независимый Reviewer повторно проверил девять Go путей и зеркала DP-028
  exact tree выше с SHA-256 своего path/full/present/mode/OID манифеста
  `71ced735c302fc104920db359287b1970961dae303f412c94b7d7e13e75ea296`.
  Исправлены выравнивание FILE_ID_INFO, раздельная проверка обнулённых volume
  и file ID, проверка reparse на исходном leaf и успешное точное переоткрытие
  после отказа. A1 readiness ещё не принята.
- Native Windows, Go 1.26.5 — focused identity, stock restart и WSS PASS.
  Штатный TASK-162 создал и обновил реальную базу до v3. После hard kill
  обнаружены исторические Owner terminal results и старый Running Attempt.
  Кандидат прочитал identity из фактической v3 без изменения SHA-256 базы.
  Junction alias отклонён. В Windows этот fixture запущен под обычным
  доступным контекстом, поэтому он доказывает native identity и совместимость
  наблюдения с v3.
- Ubuntu 26.04.1 WSL2/ext4, kernel 6.6.87.2, Go 1.26.5 — штатный TASK-162
  `--init-storage` создал исходный файл. История fixture установлена до
  запуска stock service. Администратор владел исходной базой, а service UID
  65534 получил запись через группу в защищённом sticky-каталоге. Попытки
  переименовать базу и каталог от UID 65534 отклонены. Stock WSS, graceful
  shutdown, hard kill, crash barrier и независимый Instance PASS. Сохранилась
  исходная физическая база v3 с восемью Attempts и девятью командами.
  Candidate observer под UID 65534 оставил SHA-256 базы неизменным, отказал
  при symlink, смене network namespace и private bind mount. Это proof
  происхождения контролируемого stock fixture для дальнейшей квалификации
  legacy rows, без миграции или согласования.
- Локальная go-ci матрица проходила exact tree на WSL2/ext4 с
  `GOTOOLCHAIN=local`. Проверки all-tracked gofmt, build, unit, vet, race
  после повторного запуска, tidy -diff и чистые go.mod/go.sum прошли.
  Первая конкурентная race-попытка остановила дочерний тест
  `TestManagedStopDuringStartUsesExactAttempt` по его deadline. Диагностики
  data race не было. Ubuntu GitHub-hosted и action wrappers этим прогоном
  не воспроизводятся.
- TASK-141 — все шесть исходных файлов по SHA-256 совпали с манифестом
  TASK-162. Изменения одноимённых файлов проектного состояния принадлежат
  только изолированной ветке TASK-163.
- PROCESS-002 — синхронизированы task record, task index, current-state,
  PROJECT_CONTEXT, зеркальные MASTER_PLAN, ADR-0006 и DP-028. DP-017/024,
  DP-018 и CHANGELOG ожидают соответствующих implementation slices. В
  текущем handoff семантика Recovery, публичные outcomes и поставка
  пользовательской возможности ещё отсутствуют.

Первый незавершённый checkpoint — Windows protected-deployment stock-v3
qualification. В обычном и расширенном exec-контекстах был один Windows
principal, без роли администратора. Пробные restricted и write-restricted
tokens создались, но Windows завершила процесс при инициализации с
`0xC0000142`, включая запуск фактического observer в скрытой консоли.
Для доказательства остаётся запустить штатный TASK-162 и candidate observer
с уже допущенной ограниченной учётной записью сервиса в защищённом NTFS
deployment. Проверить запись и journal recovery, невозможность подмены базы
и компонентов пути и независимую историю исходного файла. Затем завершить
readiness A1 и перейти к атомарной v4 migration. Recovery mutations не
выполнялись. Coordinator Acceptance и Commit Gate не достигнуты.



### Slice A1 — Windows environment diagnosis

Baseline, attached branch and prior partial candidate reconstructed before
work. No Linux check was repeated. This follow-up adds diagnostics and the
[Owner NTFS fixture instructions](TASK-163-A1-WINDOWS-VERIFICATION.md).
The product paths and the approved architecture have no change in this
follow-up.

| Windows control | Result |
| --- | --- |
| Ordinary current primary token, chosen executable and inherited context | System cmd exit 37 as requested. Candidate observer exit 0. |
| Same token with privileges disabled and no restricting SID | Same two expected exits. |
| Add Restricted Code SID, including the write-restricted variant | System cmd and candidate observer both exit 0xC0000142. |
| Change working directory to System32 or use an isolated directory with a test-only grant to Restricted Code | Same failure. Automatic versus inherited desktop choice also did not recover startup. |
| Process-local loader snaps on the two failing write-restricted children | Initial current-directory setup reports STATUS_ACCESS_DENIED. The loader maps KERNEL32 and KERNELBASE. KERNELBASE's initialization routine fails during DLL_PROCESS_ATTACH and LdrpInitializeKernel32Functions returns 0xC0000142, before the application entry point. |

The demonstrated cause is the interaction of the artificial restricting
SID with native process initialization. The trace distinguishes a loaded
system DLL whose initialization failed from a missing executable or DLL.
The same native failure of cmd and Control Service precedes argument
handling, SQLite, Runtime containment acquisition and WSS. The initial
current-directory denial is observed separately. A different working
directory did not resolve the failure. No individual Windows access check
inside the KERNELBASE routine was identified. A private window station
control could not be created by the current principal (Win32 error 5).
There was no registry or system ACL change. The loader flags were limited
to the disposable debug children.

The retained stock exe SHA-256 is
2696cbc749340ba8167906e28d5a0e33005b3cc83096c93112f4b749c84dc134.
The A1 observer exe SHA-256 is
f37da8bab0a96d7a700985355f49861c1b42924b8469255489106c4377cd75b5.
Both executables are pinned in the runbook. The Owner action is to prepare
the standard local user and disposable protected fixture, then run the
effective-ACL and identity preflight. Creating that local user and
assigning administrator-owned ACLs require Owner administration. These
commands are documented and were not performed in this session. The
protected Windows stock-v3 process verification, independent A1 review
and A2 are still pending. No commit or publication action was taken.



### Slice A1 — launch under the real fixture account

The standard account and protected NTFS fixture now exist. Elevated inspection
confirmed the account SID, the deployment marker and the pinned fixture
artifacts. Secondary Logon authenticated the test account and started Windows
PowerShell. The child reported UnauthorizedAccess because its execution policy
blocked Verify.ps1 before the script ran. No attempt lock or verification
report was created by that launch. This failure is distinct from the earlier
artificial token loader failure.

The retry starts the pinned local Verify.ps1 using RemoteSigned for the child
process only. It also checks the untouched stock database hash before starting.
Group Policy, UAC, the LocalMachine and CurrentUser execution policies, and
the deployment's NTFS trust boundary are outside this change. The retry needs
an administrator token to use the protected fixture and the test account.
The protected-process proof and its independent review remain open until the
retry produces verifiable evidence. All nine previously tested A1 Go blobs
and the six original TASK-141 files were verified byte-for-byte.



### Slice A1 — accepted and A2 intake

Coordinator accepts bounded A1 native storage identity and provisioning
readiness after independent Reviewer approval. This is a slice checkpoint.
Whole-task acceptance and the Commit Gate remain open. No Recovery path has
been enabled.

- The restricted Windows account ran stock TASK-162 through WSS text/binary
  echo, graceful shutdown, hard kill, and SQLite v3 reopen. Effective attempts
  to remove, rename or replace protected objects were denied. The run logged
  82 rollback-journal creations and 82 deletions. The evidence supports journal
  operation and crash/reopen. The hard-kill cut does not establish a hot journal.
- The initial report remains immutable with overall FAIL at PowerShell
  LinkType after five PASS checks. Exact report SHA-256
  CC9FAE94EB4D80FF4330BA99FB7670903F87A8B43DE455CD906BBABF3BDE0CD9.
  Native FSCTL_GET_REPARSE_POINT supplement SHA-256
  4E72D472D4C898F8E079400AF4F95C9ECDFFCFE885C11A48E3E9AD2AC39CA06E
  proves types, exact targets, and same-identity observer rejection after
  proving readable links under the real nonadministrator. Before grants,
  native nofollow opens were denied and the provider omitted LinkType.
  Read grants were on the two verified alias objects only. Protected ACLs
  and SQLite SHA-256 FAB081FF275C7A298FACCB6DB3734A26505A387EFB6C9CEFF38CAEE7D83C29BC
  were unchanged.
- Windows supplemental child SHA-256
  EBB348EA93BA4F1CC11625FCD818CB27B6B5165CEB151D2FE00D72C738BC6061,
  native verifier SHA-256
  E6E9A4DBADB182E79B54C3F6CB9CA305695ACB2BBEAE877116D042A831DFB354.
  Original acceptance was confirmed after both negatives. Windows fixture
  and reports are retained.
- Reviewer independently reproduced prospective tree
  666ee5036516c5d76b23b0abf4e2682c4cf73b07 and all 20 exact manifest rows
  (SHA-256 0c79eeaddbd272afeb82fa964fc39a3905d47de96706d6e153587d9d79d07ba3).
  All nine current Go files matched byte-for-byte. The six foreign TASK-141
  files matched their recorded SHA-256.

A2 implementation handoff. Make qualified offline SQLite v3 to v4 migration
atomic and idempotent. Verify that rollback preserves v3, the stock binary
rejects v4, and ordinary v3 behavior remains unchanged. Keep provenance
classification in A3 and production acquisition or reconciliation and
admission in later slices. Preserve the A1 NTFS fixture. Size Guard applies
to a single persisted version transition in the existing configurationstore
package. No new runtime lifecycle behavior or public route is part of A2.



### Slice A2 — accepted and A3 intake

Coordinator accepts bounded offline v3 to v4 migration. The exact raw
prospective tree b1858fef025adfb24268820354d3a753ef164e2d and 30-path
manifest SHA-256 36381e0f598df81e347184679a88c3195a0a01af17016704d91800249940819f
were independently reproduced. The eleven reviewed storage paths have subset
SHA-256 cdd5926a269de49f7451ce8030882fb5a7c38fd5a23793a5e26a20db81f8df3d.
The split v3 SQL declarations recombine byte-for-byte to stock.

- Migration takes its own qualified native file lock, rechecks identity
  before the write, and validates schema and foreign keys before commit.
  A competing Store blocks migration. The supported v3 Runtime path remains
  fenced on v4. No Recovery claim, release, or Runtime admission occurs.
- Native Windows tests passed on the revised exact tree, including rollback
  after executed v4 DDL, a real killed child leaving a hot rollback journal,
  repeat migration, and competing-owner refusal. A read-only scratch proof
  starts from a byte-verified copy of a real TASK-162 v3 with eight attempts
  and nine commands, proves exact rows survive the migration, and verifies
  that the pinned stock binary exits 1 with unsupported configuration
  database schema 4. The source and migrated scratch bytes were unchanged
  by the stock refusal. The scratch copy is a migration test subject, not a
  deployment provenance attestation. The accepted protected NTFS fixture
  and its original v3 remain untouched.
- The full local go-ci sequence passed on the revised exact WSL2/ext4 tree
  with Go 1.26.5: all tracked gofmt, build, unit, vet, race, module tidy,
  and unchanged module files. Hosted actions remain separate.
- Independent Reviewer approved bounded A2 after the exclusive offline
  migration API addressed the Store-sharing blocker. Journal rollback on
  a killed v4 cut uses the qualified candidate open; the stock binary
  conservatively rejects a v4-looking header until that rollback.

A3 starts with a durable distinction between facts copied by the v3
migration and facts with absent or later provenance. Persist a versioned
fingerprint of the exact legacy inventory per Instance in the migration
transaction. An inventory match is evidence of membership and unchanged
values only. Actual authenticated producer histories and terminated
generations must be proved separately. No legacy row becomes verified on
migration. Keep the A3 first checkpoint within the configurationstore
migration reader/writer, preserving the original protected fixture.



### Slice A3 — accepted bounded legacy producer checkpoint and B intake

Coordinator accepts the bounded legacy inventory and producer proof after
independent Reviewer approval and exact verification. This checkpoint does
not publish native v4 origins or authorize recovery. Native producer
publication must be atomic with its owner mutation in a later cut, before
any v4 Runtime admission.

- Tested tree fb2217753555e5a33be83b546d5396003682fce9 and 34 raw manifest
  rows SHA-256 e38ea70713ba135cd82db9f854b4c63eb960220bac897b548b25207f7f8c55d7
  were independently reproduced. Reviewer eight-path subset SHA-256
  c011407007363b374ea6bcbabd32309ed7832d9d16430061c17a0f921e027ded.
- Migration stamps the per-Instance complete v3 inventory before schema
  change. Byte-preserving framing distinguishes original membership from
  missing metadata and changed facts. A match is not a freshness witness.
  The qualified observer checks exact scope, Start/Attempt version and
  binding relationships, Stop linkage, and true prior generation termination
  through the matching live keeper. It rechecks immutable inventory and
  physical identity after detached ledger inspection.
- Native Windows two-real-process prior-origin and migration proofs passed.
  The full WSL2/ext4 local Go CI matrix passed. A separate restricted-service
  ext4 deployment recorded native identity before stock TASK-162 started.
  Stock created real v3 facts; the revised A3 proved terminated producer
  generations for all three exact scopes through that same protected ledger.
  The final read-only observation preserved SQLite bytes. The base stock WSS
  and migration were not repeated for the final identity-recheck revision.
- The accepted original NTFS fixture is retained. Recovery admission, native
  mutation paths, complete DP-024 claim affinity and terminal outcome
  classification remain outside this checkpoint.

B intake. Produce complete coherent read-only SQLite assessment input under
the qualified storage boundary. The first bounded checkpoint captures exact
Instance, retained attempts/ready facts, primitive commands, durable claims
and release records in one transaction. Closing admission and publication
remain later slices. Size Guard applies to one detached read contract in the
existing package, with no public runtime API change.



### Slice B — accepted bounded read-only legacy assessment and C intake

The accepted read-only assessment retains the detached scope, aggregate,
ordered Attempt and Ready history, primitive command set, prior producer
proof, and claim/release history. Bound classification uses a fresh DP-022
handle on the exact Attempt and generation, followed by equivalent qualified
SQLite/authority observation. Covered-resource absence and historical Owner
shutdown completion are distinct. Malformed lifecycle/aggregate combinations
and claims requiring resume remain Unknown.

- Exact checked tree ad81654f39a87f3af6c8620613c949330bec0e2f, 38 raw rows SHA-256
  2d02cbbfa4b392142a10930fd11958098f2ca8bfc7f29c2f925be5cf4112c5dc.
  Independent Reviewer approved and reproduced six B files with subset
  SHA-256 0d52ae1c3a8df500c4e8bfdceb43367b73d84c687e5529fe2af21d0a5749827c.
- Exact archive Windows tests passed for bound loss, Stop in progress, durable
  Stop failure with a still-active Attempt, and persisted Owner shutdown
  with an unresolved Stop result. Regression tests cover an unlinked Start
  following terminal history and an exact Stop accepted before a lifecycle
  transition. Go 1.26.5 on WSL2/ext4 passed formatting, build, unit, vet, race,
  tidy and module-file integrity on the same recorded tree.
- The prototype has no recovery permit or admission entry point. Attempt-level
  Owner shutdown truth alone cannot prove that a particular command did
  the work. Recovery of a command requires its own independently supported
  exact relationship and outcome.

C intake and Size Guard. Split durable initial claim publication and readback
from live issuer acceptance, resume and normal command/Owner provenance.
Existing coverage includes SQLite durable Start/Stop claim/replay, exact
v4 migration and A3/B detached evidence, plus DP-024 reservation and fatal
invalidation tests. The first C checkpoint adds one atomic SQLite cut for a
qualified legacy claim while v4 normal admission is fenced. Commit includes
immutable source facts, producer and original issuance identities, separate
from the future process-local permit. Verify competing or stale publication,
atomic rollback, and retained exact readback on Windows and WSL2/ext4.


### Slice C1 — accepted initial legacy Claim and exact readback

Independent Reviewer approved tree f19606339775f0289f1d9743c291dc7e09d19953
and reproduced the 39-row SHA-256
5fca4fda2d2eee4044f1bdb3412397f6575177bdc5961348fa2e0fa313e40097.
Exact archive Windows native targeted tests and all required local Go CI
steps in Ubuntu WSL2/ext4 passed. C1 atomically records the original exact
legacy assessment, issuer incarnation and Instance revision. Publication
and acknowledgment are separated by exact candidate readback. Tests verified
stale and competing rejection, SQLite rollback, injected lost acknowledgment
with a present or absent candidate, and local fatal invalidation after commit.
The native hard kill is a separate observation: a third process retained
the committed record and proved the killed generation terminated.

C2 scope is conditional takeover while the Claim remains at its original
lifecycle cut, exact issuer history readback and acceptance of a live
one-use local permit. Normal v4 admission stays fenced before verified release.
Subsequent reconciliation and release cuts require their own restorable
state verifier. Size Guard applies to one existing storage package.
Existing native Claim fixtures cover pre-claim states and hard-kill recovery.
Extend them for prior-generation proof, same-generation rejection, copy-safe
use and fatal invalidation of an issued permit.


### Slice C — accepted bounded Claim, takeover and admission ordering

Coordinator accepts tree 399060b2c94e67562ae18ec1af26eb222fae9e35, 42 raw
rows SHA-256 0e4e506594a339e8f6c5fc6dd78270b5510b645d050dd9985a27b7e92b906974.
Independent Reviewer approved with findings for subsequent integration and
reproduced the seven-path subset
82b8a6108eb6819f2f212a47b74c1e4d7e287a8c669936b2d6d9b0abdd77469a.
The exact archive passed Windows native targeted tests and all authorized
local Go CI commands on Ubuntu WSL2/ext4 (Go 1.26.5).

- The actual post-hard-kill successor proves prior termination and takes
  over the same initial Claim while preserving its original assessment.
  The conditional write captures immutable issuer history, rejects gaps,
  and requires exact readback. Same-generation reissue, copied permit
  reuse, cancellation and fatal authority fail closed.
- The ordinary Start/Stop claim cut for a proven clean legacy Instance and
  the Recovery claim share SQLite/authority ordering. Ordinary claim and
  its native command origin commit together. Native tests exercise both
  serial orders, stale inventory and fatal invalidation.
- D1 must revalidate complete scoped Attempt, command and issuer-chain
  membership inside each actual closure cut. D2 must verify ordinary
  lost-ack exact readback, live Owner provenance and actual concurrent
  admission ordering before wiring or product acceptance. Production v4
  Startup/admission remains fenced.

D1 intake and Size Guard. Separate Attempt closure and command closure,
including durable progress and restart proof at each cut. Reuse the
existing aggregate/command validators and C permit/source gates. Preserve
authentic Owner terminal basis, successful command outcomes and Ready
history. Existing coverage includes the native protected legacy recorder,
C hard-kill recovery and B exact Owner versus resource evidence. Add tests
for uncoupled command mutation at unchanged Instance revision, exact
Attempt history, the process kill after each closure cut and idempotent
resume. Scope remains the two SQLite reconciliation cuts, without release
or a Startup route.


### Slice D1 — accepted reconciliation and D2 intake

Coordinator accepts tree 8c61bec02da5d7cd63bfa92d1be5fd53c547b187 and 44 raw
rows SHA-256 68e022505c48caf3a7d823c2f6acd87635fb662a3a49cc2e4d52b9e3a53c3a5e.
Independent Reviewer approved the corrected candidate and reproduced the
five-path correction subset SHA-256
b3cb8341fa2245399f610a897069b3d86eb61ca97c41db1231b080ba7ed82067.
Exact Windows native targeted tests and all local Go CI commands on Ubuntu
WSL2/ext4 passed.

The two closure cuts are checked together because a committed Attempt cut
must remain independently resumable with the original immutable command
set. The permit binds the exact persisted assessment bytes. Each cut
revalidates the full projection, Ready and original producer membership.
Native subprocess tests cover command-only and unbound closure, bound failure,
preservation of Owner shutdown and successful Start, changed command at
unchanged Instance revision, altered assessment after permit issuance,
and a hard kill after each cut. The successor to the Attempt cut completed
commands without advancing the Instance revision again. The successor to
the command cut confirmed retained results for the future release-only path.

D2 intake and Size Guard. First verify the complete closed projection and
publish immutable release, with independent native restart proof. Keep
startup composition and ordinary admission/Owner provenance in a separate
checkpoint within D2. Existing coverage is the two D1 native hard-kill
scenarios, shared C claim ordering, same-generation fence and exact readback.
Extend it for release-only authorized takeover, lost acknowledgment, no
opportunistic opening on disagreement, and startup with no implicit Start.


### Slice D2a — accepted verified release and legacy startup

Coordinator accepts tree d4f2d3269b2d368881e228d53aa3fb325b22d20b, with
50 raw rows SHA-256 cd57e8b3be05934b4051013dffe00f91917b9de34b73e21dee37c740dc6f366a.
Independent Reviewer approved the corrected candidate and reproduced the
seven-path correction subset SHA-256
6f9c8e6d6c8984269f1535b1598f2178aca688faa2380d0bee50c26680a4fd28.
The exact Windows native archive and all local WSL2/ext4 Go CI passed.
The native Release tests separately observed hard termination after the
actual SQLite commit before Release readback and deterministic lost
acknowledgment through the production readback helper.

Startup uses the literal independent identity from the Owner-protected
launch environment. An observed global storage identity or authority failure
aborts startup recovery. An unproved Instance remains deferred. The real
Control Service process test migrated v3, recovered one killed WSS Runtime
and observed its previously used port free after startup, with operator
credentials preserved. The temp process test verifies program behavior.
Protected standard-account deployment and the original published TASK-162
upgrade history remain part of integrated acceptance.

D2b intake and Size Guard. Add native Owner publication and exact ordinary
permit delivery as a separate checkpoint. A verified Release never itself
starts a Host. Use the existing Controller/Owner flow and preserve the
source, immutable intent, exact post-commit readback and local fatal gate
for each native command. Existing coverage includes the qualified Release,
native ordinary SQL command origin, external WSS and fatal/lost-ack tests.
The remaining gap is integrated v4 Controller admission and lifecycle,
including an explicit new Start, Stop, and recovery of native prior facts.


### Slice D2 — accepted native recovery and E intake

Coordinator accepts tree c8281afe7edf5ff2e49d45c15e3c4fd7dc4de8f6 and
56 raw rows SHA-256 1a3e0948f33f051b2146e7d38823d3740ae918d3313832dea58d1757ffb32d5c.
Independent Reviewer approved and reproduced seven corrected paths,
subset SHA-256 a6d11b8bdf921cf30224aa25b76d13663ac9d4f5a41ad76ba68589d9f3d5e135.
Exact native Windows and local Ubuntu WSL2/ext4 Go CI passed.

The real Control Service test performs two native v4 hard kills, observes
the old successful results unchanged, verifies that no listener starts
during recovery, and uses explicit Start with a new Attempt on the same
Instance. Separate subprocess cases exercise native pending Start, lost
result for a historical Stop, release-only takeover and kill before
Release readback. The ordered native digest includes prior releases,
issuer history and exact command and Owner provenance. A checked held-file
identity mismatch is fatal for the actual keeper and local digest mismatch
remains scoped. The mismatch regression uses a changed expected identity
against a held file. The protected NTFS replacement evidence is separate.

E intake and Size Guard. Add one observation to the existing protected
Runtime GET and show the historical Attempt separately from current
lifecycle and listener data in the EN/RU Dashboard. Existing coverage
includes Runtime HTTP authorization, CLI native recovery, manual WSS
and the Chrome runner for normal Start/Stop. Extend the runner to open a
recovered Instance, use read-only Refresh, verify both languages and button
states, and prove that only explicit Start/Stop issue mutations. Any final
acceptance remains subject to exact Git-blob integrity, the complete
local CI and qualified protected-deployment evidence.


## Recovery Evidence Envelope

E verification is in progress. Acceptance requires the exact reviewed subject and separate protected-deployment evidence.


### Exact E review and verification checkpoint

The independent Reviewer approved the corrected E code and scope on
prospective tree 5a6c1a7494e616b2f3c6a30f8683e4d8508f011f. The original
61-path raw rows SHA-256 is
5528ed1e04f4dff505d163565cecc4a27472d2bcc827f9d8149b476caef2288a.
Canonical subject manifest 64da1c738a37a2faed718d4d703ad707525e1347
has SHA-256 dbfb309280a7527b33b0cab2fece0901a78e172a07a9ea79cac6fb76a700ff8d.
All six original TASK-141 SHA-256 values matched and the actual Git index was empty.

The exact Ubuntu WSL2/ext4 run reproduced all local Go CI checks with Go
1.26.5, including formatting, build, unit, vet, race, tidy and module-file
diff. An additional exact WSS test used the retained published stock
TASK-162 Linux binary. Exact Windows targeted storage, migration, process
loss and release tests passed. The first parallel Windows stock Chrome/WSS
run hit a client timeout during the stock Stop path. Only that failed test
was repeated in isolation on the same extracted tree, and passed. The
Chrome proof contains both EN/RU and negative automatic mutation checks
after sign-in, explicit Start and Stop and external text/binary WSS.

Whole-task Coordinator Acceptance remains pending. The separate final
binary confirmation in the retained protected NTFS deployment could not
start because Windows cancelled the elevation request. No elevated helper
report or migration was produced. The exact standalone binary and the
PowerShell 5.1 scripts are retained outside the repository. The Owner helper
revalidates the fixture account and original SQLite hash, preserves the
original v3 bytes as owner-only evidence, and uses the standard account for
in-place qualified migration and restart. Original A1 native evidence has
its accepted SHA-256 values. No stage, commit, push or publication occurred.


### Coordinator Acceptance and Commit Gate

Coordinator Acceptance passed for TASK-163. The acceptance anchor is
c0cf45651baded3ede7d87116dbd710293119613. The exact independently reviewed and tested prospective tree is
5a6c1a7494e616b2f3c6a30f8683e4d8508f011f. Its 61-path raw rows SHA-256 is
5528ed1e04f4dff505d163565cecc4a27472d2bcc827f9d8149b476caef2288a.
The accepted task-record-v1 manifest is Git blob 64da1c738a37a2faed718d4d703ad707525e1347,
SHA-256 dbfb309280a7527b33b0cab2fece0901a78e172a07a9ea79cac6fb76a700ff8d. The evidence envelope is excluded from that subject.

The protected final Windows report passed, with SHA-256 fb25ed28ea21722d3573781932dc90fffd84c83df26c86ba674d18c6762ecd7b.
The first administrator attempt backed up the original stock v3 database
and migrated it to v4 under the standard fixture SID. Its verification
stopped when it read stdout before Control Service released the log file.
The follow-up read stdout after process exit and ran twice against the
already migrated file. Both native starts returned HTTP 200 with one
verified Release, two clean Instances and zero deferred Instances. The
protected launcher and expectation rejected writes, the physical database
identity was preserved, and restart retained the exact SQLite bytes.
Both reports and the owner-only v3 backup remain available as evidence.

The accepted subject is the same one that passed the independent Review,
exact native Windows verification, Chrome EN/RU stock upgrade and WSS,
and the complete local Ubuntu WSL2/ext4 CI matrix. All six TASK-141 SHA-256
values match. The real index remains empty. STOP at Commit Gate. No stage,
commit, push or publication is authorized.
