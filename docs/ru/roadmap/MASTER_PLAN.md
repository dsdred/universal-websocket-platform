# Universal WebSocket Platform Master Engineering Plan

[English version](../../en/roadmap/MASTER_PLAN.md)

**Статус:** Living engineering plan

Документ описывает предполагаемое инженерное развитие Universal WebSocket Platform. Он определяет стадии зрелости, архитектурные эпики и критерии релиза без назначения дат, целевых показателей производительности или API будущих подсистем. Это не маркетинговый roadmap, не расписание релизов и не backlog задач.

## 1. Project Vision

Universal WebSocket Platform — open-source платформа для создания, настройки, развертывания и эксплуатации независимых WebSocket-серверов без повторного написания инфраструктурного кода.

Пользователи описывают поведение серверов через понятную Configuration и управляют ими через стабильные API. Runtime предсказуемо исполняет Configuration с явными границами Provider, изолированным владением ресурсами и поведением, которое оператор может понять до развертывания.

Полный замысел продукта определен в [Vision проекта](../../../spec/00-product/vision.md). Этот план переводит замысел в стадии инженерной зрелости и не заменяет Vision.

## 2. Current State

Сейчас репозиторий содержит Alpha foundation, а не готовую к production платформу. Реализованное состояние зафиксировано в [`spec/current-state.md`](../../../spec/current-state.md) и оценено в [Runtime Alpha Architecture Review](../reviews/runtime-alpha-review.md).

### Configuration

- [TASK-162](../../tasks/TASK-162-RUNTIME-MANAGEMENT.md), опубликованная через PR #175, поставила управляемый WSS Runtime одного узла с точными Start/Stop, долговечным статусом команд и Attempts и crash fencing. См. [DP-028](../design/DP-028-managed-runtime-pilot.md).
- [TASK-163](../../tasks/TASK-163-RUNTIME-RECOVERY-ARCHITECTURE.md), опубликованная через PR #176, поставила ограниченный Recovery для квалифицированной SQLite v4 на локальном фиксированном NTFS или квалифицированном WSL2/ext4. Recovery согласует точные факты прошлого исполнения и сохраняет барьер при недостаточном доказательстве. Новый Attempt требует явного Start. См. [ADR-0006](../adr/0006-persistent-configuration-storage.md).
- [TASK-161](../../tasks/TASK-161-OPERATOR-SECURITY.md) добавляет вход оператора в Control Service и автономную миграцию SQLite v2. Для локальной разработки используется HTTP на loopback. Профиль Internal Server использует HTTPS через прокси на том же узле. См. [ADR-0007](../adr/0007-operator-security.md).

- [TASK-143](../../tasks/TASK-143-STYLED-CONFIRMATION-DIALOGS.md) опубликовала в PR #143 диалоги EN/RU для внутренних переходов и сброса правок Draft в Studio. Нативная защита при перезагрузке сохраняется. Приёмка Owner завершена, 6 из 6 ручных сценариев прошли на порту 18144.
- [TASK-141](../../tasks/TASK-141-CONTROL-THEMES.md) добавляет общую кнопку Light/Dark в Studio и Dashboard. Тема следует настройке ОС, пока светлая или тёмная тема не сохранена. Смена темы сохраняет правки Draft и не выполняет API-запросы. [Запись Owner Acceptance](../../tasks/TASK-141-CONTROL-THEMES.md#owner-acceptance-closure) относится к опубликованной версии.

- TASK-137 расширяет редактор существующего Draft четырьмя listener timeouts через existing timeout API. Listener address и Timeouts сохраняются отдельно в ту же версию; без implicit create/publish, backend или Runtime changes. Dirty/pending/unknown guards действуют при смене section. Revision/ETag/CAS protection между клиентами отсутствует.

- TASK-136 добавляет bounded listener editor существующего Draft в Studio: scoped discovery/open и явный Save host/port в ту же версию с защитой несохранённых правок и без неявной публикации. Остальные sections и три flow TASK135 сохранены. Revision/CAS-защиты от параллельного редактирования нет; exact gates — в TASK136.

- TASK-135 расширяет local/dev Studio выбором существующих Workspace/Configuration и созданием только Draft в существующей Configuration. Новая Configuration в существующем Workspace сохраняет listener/publish flow. Existing API и in-memory/trusted-local границы сохранены; Runtime не подключается. Exact verification/review — в task record.

- Control Service хранит Workspace, Configuration и ConfigurationVersion в локальной базе SQLite.
- ConfigurationVersion поддерживает lifecycle create, publish и archive.
- Metadata Listener, TLS, timeout и Authentication представлены в Configuration DSL.
- Metadata Authentication включает настройки API Key, JWT и Basic; validation выделена в отдельный компонент.
- Первоначальный Studio использовал существующие API для create/configure/publish.
  Профиль local-development с хранением in-memory и без аутентификации
  ограничивался редактированием и предварительным просмотром WebSocket URL.

- Первоначальный встроенный GET-only Dashboard использовал
  Workspace/Configuration/Version API и показывал health Control Service,
  состояние версий, параметры Listener и доступные timestamps. В нынешнем
  защищённом Control Service TASK-161–163 добавили статус Runtime, точные
  Start/Stop и ограниченный Recovery. Published Version и подтверждённый
  Running Attempt — отдельные факты.

- [TASK-127](../../tasks/TASK-127-UWP-CONTROL-UI.md) опубликовала этот UI:
  source `d19d7a112abc51725d0154e918c94f4793e9e265`, PR #128 merge
  `f37e523eab143ad9cec5c1281aae716d89438f5e`, source/merge tree
  `828917196a0134914d19982b1275a02e144dee4b`; P10 и P10R-127-001 PASS;
  terminal Consumed(P10) / NoneTerminal / Unissued. Historical record сохранён.
- Текущая [TASK-129](../../tasks/TASK-129-README-DOCUMENTATION-REFRESH.md) —
  bounded documentation-only refresh, projected In Progress; exact gates/subject
  определяются newest matching task envelope и independently recomputed manifest.
  Baseline: `f0a05eb29cf1b34b4c48dc3d7b675e3e517bfe9a`. Готовятся актуальные README
  и mirrored local Quick Start с существующим approved full Viking logo, реальными
  Dashboard/Studio screenshots и фактическими инструкциями запуска/create-publish.
  Production/API/Runtime не меняются; acceptance, commit или publication этой task
  не заявляются. Owner Commit/Publication gates остаются отдельными.
- [TASK-128](../../tasks/TASK-128-VIKING-BRANDING.md) опубликовала presentation-only
  Viking branding: source `923e64c710460479ab64b8428f81bd5d0d51fb1e`, PR #129 merge
  `f0a05eb29cf1b34b4c48dc3d7b675e3e517bfe9a`, source/merge tree
  `727e7b19784a451107db14f6ae32fb6fe5a4c85c`; P10 и P10R-128-001 PASS;
  terminal Consumed(P10) / NoneTerminal / Unissued. Historical record сохранён.
  Обе страницы используют прозрачный
  RGBA portrait PNG 128x128 при 40px и непрозрачный navy helmet favicon ICO 16/32/48 (`?v=128`).
  Ещё два embedded GET assets предоставляют genuine 256x256 full-face Windows ICO для
  будущего shortcut (не устанавливается) и непрозрачный full branding PNG 1254x1254.
  Все четыре branding assets сохраняют MIME/CSP/nosniff с no-cache; в CSP добавлен
  только img-src self. API, JavaScript flows и Runtime behavior не меняются.
  Stage B, B1/B2, production C2/C3 и C2-Exposure не активируются; TASK-102 untouched,
  Gate 11 OPEN. Commit Gate и Publication Gate TASK-129 не разрешены.

### Snapshot

- `runtimeconfig.Builder` принимает neutral `DetachedLoadResult` и
  поддерживает ровно schema `uwp.configuration` версии 1.
- Runtime Snapshot содержит полный provenance ARCH-005, Listener,
  Authentication и optional Routing за detached readers.
- Builder возвращает либо один полный Snapshot, либо исчерпывающие
  детерминированные blocking Diagnostics; вложенное mutable содержимое не
  разделяется с input, readers или независимыми Builds.

### Listener and Connection

- Listener открывает TCP socket и запускает HTTP server.
- `GET /ws` выполняет RFC 6455 Upgrade и передает соединение через Dispatcher.
- Handshake, read, write и idle timeout применяются. TLS v1 поддерживает одну
  startup-loaded certificate/key pair через Resolver, TLS1.2/1.3 и HTTP1 WSS;
  TLS preparation failures предшествуют socket acquisition. Reload/mTLS отсутствуют.

### Authentication

- Существуют transport-neutral границы request, result, Principal, Provider, Factory, Registry, Service и Bootstrap.
- Реализованы production API Key и HMAC JWT Providers и Factories.
- Значения Secret разрешаются по Secret References для каждой попытки Authentication.
- Authentication выполняется до WebSocket Upgrade; Basic и asymmetric JWT verification по-прежнему отсутствуют.

### Session, Message, and Echo

- Session владеет аутентифицированным WebSocket connection, одним read loop и сериализованными writes.
- Runtime Message не зависит от transport и копирует text или binary payload.
- Message Handler не зависит от WebSocket transport.
- EchoHandler демонстрирует поток от входящего Message через Handler к `Session.Send`.

### Architecture

- [ADR-0002](../adr/0002-configuration-dsl.md) определяет ConfigurationVersion как Configuration DSL и Published source of truth.
- [ADR-0003](../adr/0003-runtime-architecture.md) определяет компонентную модель Runtime и явный dependency injection.
- [ARCH-001](../architecture/ARCH-001-runtime-architectural-pattern.md) фиксирует подтвержденный паттерн `Context -> Evaluation -> Decision -> Execution`, ownership, lifecycle и Boring Core.
- Вердикт Runtime Alpha Review — **Ready with findings**. В scope Alpha входили Runtime Host, startup validation, pre-Upgrade Authentication, Router DP-005, transactional Session handoff и Manager-aware shutdown. Loader и Builder на тот момент были изолированы. [Пилот TASK-162](../../tasks/TASK-162-RUNTIME-MANAGEMENT.md) связывает Exact Load, Snapshot Builder и Runtime launch в своём управляемом WSS scope.

### Engineering Process

- TASK-012 усилила существующий Coordinator/Publisher workflow: добавлены
  pre-work Task Contract, Existing Coverage Report, risk-oriented Verification
  Matrix, Size Guard, усиленный Scope Audit, обязательная синхронизация
  документации, exact Commit Gate, Publisher rechecks и cleanup evidence, а
  также лёгкий Process Health Review.
- Три permission/gate-команды сохранили существующий смысл. Это operational
  изменение не реализует и не анализирует Production Activation и не меняет
  product architecture или production code. Independent Tester, Scope Audit и
  Final Reviewer gates пройдены; TASK-012 принята Coordinator.
- [TASK-048](../../tasks/TASK-048-EXECUTION-INTERRUPTION-RECOVERY-GOVERNANCE.md)
  установила общий gate Execution Interruption Recovery:
  repository-first reconstruction, inspect-before-retry reconciliation,
  session-independent evidence, exact unsigned UTF-8 ordering manifest и
  сохранение существующих permission и review gates.
- [TASK-050](../../tasks/TASK-050-PUBLISHER-EXECUTION-CONTEXT-HANDOFF.md)
  сохраняет привязку side effects Publisher к одному exact execution
  context, который проходит и decisive GitHub API/repository probe, и Git
  remote probe exact origin. Trusted-context handoff явный, append-only,
  fail-closed, никогда не передаёт credentials и опубликован через PR #52.
- Старый immutable publication target TASK-049 сохраняет состояние
  `InvalidatedByTargetChange`: он terminal, non-transferable и non-reusable.
  [TASK-051](../../tasks/TASK-051-TASK-049-PUBLICATION-RECONCILIATION.md)
  создала и опубликовала отдельную current-main reconciliation identity через
  PR #53.
- Затем documentation truth синхронизирована без изменения product behavior:
  [TASK-052](../../tasks/TASK-052-BLOCKING-DOCUMENTATION-LIVE-STATE-RECONCILIATION.md),
  [TASK-053](../../tasks/TASK-053-ROOT-README-RUNTIME-STATUS.md) и
  [TASK-054](../../tasks/TASK-054-DOCS-HOME-USER-GUIDANCE.md) опубликованы
  через PR #54–#56. [TASK-055](../../tasks/TASK-055-MASTER-PLAN-GOVERNANCE-FRESHNESS.md)
  и [TASK-056](../../tasks/TASK-056-WIKI-KNOWLEDGE-MAP-FRESHNESS.md) затем
  опубликованы через PR #57 и #58. TASK-058 опубликована через PR #60 как
  Sealed Negative Disposition. TASK-059 Completed и опубликована через
  PR #61 по immutable local merge metadata; она определяет общий IPSPA
  protocol. [TASK-060](../../tasks/TASK-060-TASK-057-PUBLISHED-SUBJECT-PROSPECTIVE-ACCEPTANCE.md)
  Completed, Coordinator Accepted и опубликована через PR #62; exact event
  `9199e91e-82cf-4b94-8e9d-c81ba91015b6` prospectively accepts четыре named
  claims TASK-057, а Historical Equivalence остаётся Not Proven.
  [TASK-061](../../tasks/TASK-061-RUNTIME-ACTIVATION-READINESS-REASSESSMENT.md)
  завершена, Coordinator Accepted и опубликована через PR #63; её immutable
  historical verdict остаётся `READY — UNBLOCK` с matrix 7/10/2/0/0/0. Fresh
  TASK-026 end-to-end evidence доказала, что historical row 15 недостаточна для
  then-current live readiness. TASK-062 реализовала отдельный bounded DP-015
  parent-terminalization prerequisite изолированно, независимо принята и
  опубликована через PR #65. TASK-063 восстановила `READY — UNBLOCK TASK-026`
  с matrix 7/10/2/0/0/0 и опубликована через PR #66. Последующий review
  TASK-026 доказал отдельный prerequisite durable Satisfied-outcome DP-015.
  TASK-064 реализует, независимо принимает и публикует его через PR #68.
  TASK-026 после этого реализует, независимо верифицирует и Coordinator Accepts
  isolated orchestrator и все 19 proof rows. Task commit
  `77c9ee1abe5e34ec20e49fd3c1bc760f9d9d605a` опубликован через PR #69 и
  merged как `84c7dac0d6c323de2e46b931d918f076932e74df`; эта публикация не
  активирует следующую product task.

## 3. Engineering Principles

Основным руководством по проектированию является [ARCH-001: Runtime Architectural Pattern](../architecture/ARCH-001-runtime-architectural-pattern.md).

### Configuration First

Configuration определяет поведение Runtime. Published ConfigurationVersion является источником истины, а Runtime исполняет независимо скопированный Snapshot. Каждая startup-critical capability должна исполняться либо явно отклоняться до перехода Runtime в Ready. Runtime capabilities, отнесённые утверждённой архитектурой к последующим roadmap gates, могут сохраняться настроенными, но неактивными; этот статус должен быть указан явно.

### Ownership

У каждого mutable resource есть один текущий владелец. Передача владения явна для success, rejection, cancellation и partial failure. Компонент может принять ресурс, созданный в другом месте, но контракт должен определять, кто его закрывает.

### Lifecycle

Компоненты с ресурсами имеют явные semantics lifecycle и concurrency. У каждой goroutine есть владелец и путь завершения. Context cancellation участвует в shutdown, длительные операции не выполняются под lifecycle locks, а ошибки shutdown остаются наблюдаемыми.

### Boring Core

Core остается компактным. Новое поведение сначала следует пытаться реализовать через подходящую существующую границу, например Handler или Provider. Новая граница Matcher, Policy, Middleware или Plugin вводится только при наличии требований конкретной подсистемы.

### No Magic

Зависимости передаются явно. Runtime не обнаруживает Control Plane repositories, не использует globals или `context.Value` как service locators, не создает скрытую Configuration и не запускает detached work без владельца.

## 4. Milestones

Milestones описывают инженерную зрелость. Они не задают календарные даты и не гарантируют время публичного релиза.

### Alpha — Prove the Foundation

**Цель:** Доказать, что Configuration можно преобразовать в изолированный Runtime Snapshot и использовать в минимальной WebSocket-вертикали с явными границами компонентов.

**Критерии завершения:**

- Существуют lifecycle ConfigurationVersion и основные metadata Listener/Authentication.
- Published Configuration преобразуется в скопированный Runtime Snapshot.
- Listener, Connection Dispatcher, Authentication, Session, Message, Handler и Send образуют протестированную вертикаль.
- Значения Secret остаются вне Configuration и Snapshot.
- Архитектурное ревью фиксирует стабильные решения, ограничения и debt.
- ARCH-001 содержит только паттерны, подтвержденные реализацией.

**Основные эпики:** Configuration DSL, Snapshot, Listener, контракты и Providers Authentication, Session, Runtime Message, Echo vertical, архитектурное ревью и архитектурное руководство.

### Beta — Complete the Single-Node Runtime

**Цель:** Собрать Alpha-компоненты в единый, конфигурируемый, наблюдаемый и безопасно эксплуатируемый single-node Runtime.

**Критерии завершения:**

- Runtime Host является production composition root и владеет упорядоченными startup, rollback и shutdown.
- Evaluation Authentication и Origin выполняется на корректной границе Handshake до Upgrade.
- Router детерминированно выбирает настроенное поведение без утечки transport.
- Владение Session и coordinated management определены и протестированы.
- Delivery и минимально необходимое поведение Persistence имеют явную семантику.
- TLS, timeout и все принятые Published settings применяются либо отклоняются при startup.
- Metrics и operational diagnostics показывают ошибки, не раскрывая credentials или Secrets.
- High findings из Alpha review закрыты, и неподдерживаемая возможность не представляется активной.

**Основные эпики:** Handshake, Runtime Host, Configuration validation, Router, Session Manager, Delivery, Persistence, TLS, Metrics, operational diagnostics и начальные Plugin contracts.

### RC — Stabilize the Product Contract

**Цель:** Стабилизировать поддерживаемые Configuration, API, Runtime lifecycle и operational contract перед 1.0.

**Критерии завершения:**

- Не остается нерешенных Blocker или High architecture findings.
- Правила compatibility поддерживаемых Configuration и API документированы и протестированы.
- Пути upgrade, migration, restart, failure recovery и shutdown проверены end to end.
- Security и operational reviews охватывают границы Handshake, Secrets, TLS, diagnostics и persistence.
- Unsupported Configuration отклоняется с понятной диагностикой без sensitive data.
- Документация описывает фактическое поведение, ограничения и процедуры recovery.

**Основные эпики:** contract hardening, compatibility, failure recovery, security review, operational review, migration verification и release qualification.

### 1.0 — Stable Single-Node Platform

**Цель:** Предоставить первую стабильную и поддерживаемую реализацию основной модели UWP для независимых WebSocket-серверов на одном Runtime node.

**Критерии завершения:**

- Выполнены все обязательные критерии 1.0 из раздела 6.
- Published Configuration порождает воспроизводимое поведение Runtime.
- Полная цепочка ownership и lifecycle тестируема и наблюдаема.
- Для публичных контрактов документирована backward-compatibility policy.
- Платформа явно завершается ошибкой, если Configuration или operational dependencies невозможно исполнить.

**Основные эпики:** закрытие findings RC, стабильная документация, compatibility guarantees и поддерживаемое operational behavior. Новые core features не являются целью этой стадии.

### 2.0+ — Evidence-Driven Expansion

**Цель:** Рассматривать возможности, меняющие deployment topology, compatibility boundaries или isolation расширений, только после появления evidence от стабильного single-node использования.

**Критерии завершения:**

- У каждой возможности есть конкретные use cases и сфокусированный DP.
- Значимые решения compatibility или topology имеют ADR.
- Для существующего поведения 1.x существует явная migration strategy.
- Distributed ownership, consistency и failure semantics определены до реализации.

**Основные эпики:** возможные clustering, federation, horizontal coordination, более сильная isolation plugins и более широкие integrations. Этот план не обещает их включение.

## 5. Beta Roadmap

Beta организована как набор архитектурных эпиков. Для каждого эпика требуется сфокусированное проектирование, если его контракты еще не стабильны.

### Foundation Gates

1. **Handshake:** перенести Authentication и будущую Origin evaluation до Upgrade с явными allow/reject и transport error semantics. Pipeline должен быть определен отдельным DP.
2. **Runtime Host:** скомпоновать существующие компоненты без превращения Host в god object; владеть порядком startup, rollback частичного запуска и порядком shutdown.
3. **Lifecycle hardening:** согласовать cancellation и semantics concurrent Stop, убрать lifecycle locks из network I/O и сохранять ошибки shutdown.
4. **Configuration validation:** гарантировать, что каждая startup-critical capability исполняется либо явно отклоняется до перехода Runtime в Ready; Runtime capabilities последующих gates могут оставаться настроенными, но явно неактивными.

Эти gates предшествуют Router, чтобы Router не унаследовал нестабильную границу security, composition или shutdown.

### Message Processing

5. **Router:** выбирать Handler или destination из Context Runtime Message без доступа к WebSocket transport. [DP-005](../design/DP-005-runtime-message-router.md) определяет routing semantics, а не этот план.
6. **Session Manager:** координировать регистрацию, удаление, limits и shutdown Session, не забирая владение transport у Session. [ARCH-003](../architecture/ARCH-003-runtime-migration-revision.md) определяет утверждённую последовательность завершения без изменения DP-003 или DP-004.
7. **Delivery:** определить semantics recipient selection, ordering, failure и backpressure до добавления Groups, Topics или broadcast.
8. **Persistence:** определить, что сохраняется, когда Storage optional или required и как его ошибки влияют на обработку Message. Технология и API Storage не выбраны.

**Следующий планируемый этап интеграций — [TASK-164, HTTP Request–Reply Handler](../../tasks/TASK-164-ARCHITECTURE-REVISION.md).** Управляемый WSS-пилот получит типизированный Handler, который выбирается существующим Routing и выполняет ограниченные HTTPS-операции к разрешённым deployment адресам. [ADR-0008](../adr/0008-http-request-reply-handler.md) фиксирует решение Owner. Реализация запланирована и требует отдельного разрешения.

### Operational Completion

9. **TLS and Listener settings:** безопасно разрешать certificate references и применять TLS, handshake, read, write и idle limits.
   TASK-103 реализует bounded WriteSeconds slice (ожидание очереди и network
   write); TASK-104 реализует bounded per-full-message ReadSeconds, исключая
   время Handler. TASK-106 добавляет Run-scoped IdleSeconds от последнего
   успешного полного application Read/Write, включая время Handler; ноль
   отключает idle. TASK-107 добавляет одну startup-loaded TLS certificate/key pair,
   HTTP1 WSS и bounded TLS handshake/header phases; exact verification и acceptance
   определяются task evidence. **Технически закрыт явным решением Owner
   2026-10-22** после полной [Closure Evidence Matrix](../reviews/gate-9-closure.md)
   на baseline `af61085843fd1666aec68d635daef944f2993972`. Закрытие охватывает
   только существующий single-node scope с сохранением всех ограничений;
   оно не означает production readiness, завершение других Beta gates или
   Windows/native qualification.
10. **Metrics:** предоставлять ограниченные и не содержащие sensitive data measurements компонентов и lifecycle с контролируемой cardinality labels.
11. **Operational diagnostics:** сообщать об ошибках server, Dispatcher, Provider, Handler и shutdown, сохраняя redaction Secrets и credentials.
12. **Plugin contracts:** определить минимальные extension contracts, подтвержденные несколькими реальными use cases. Dynamic loading и ABI не подразумеваются.

Последовательность отражает архитектурные зависимости, а не даты или очередь задач. Эпики могут быть разделены будущими DP и reviews.

## 6. Release Criteria

### Mandatory for 1.0

- Production composition root строит полную поддерживаемую Runtime-вертикаль и владеет ею.
- Published Configuration является единственным источником поведения; все поддерживаемые поля действуют, а неподдерживаемые явно приводят к ошибке.
- Handshake выполняет обязательную Authentication и admission соединения до WebSocket Upgrade.
- Поведение Router детерминировано, объяснимо и transport-neutral на границе Message.
- Lifecycle Session, coordinated shutdown, writes и ownership ресурсов проверены race tests.
- Необходимые semantics delivery и persistence выдерживают определенные сценарии restart и failure.
- TLS, Origin policy, timeout, Secret resolution и redaction credentials имеют end-to-end security tests.
- Metrics и diagnostics показывают health и failures компонентов без утечки sensitive data.
- Контракты API Control и Runtime имеют документированное поведение compatibility и validation.
- Процедуры recovery, migration, shutdown и эксплуатации документированы и протестированы.

### Eligible for 1.x

- Дополнительные Authentication Providers и algorithms сверх поддерживаемого набора 1.0.
- Дополнительные adapters Secret Storage.
- Advanced routing и delivery policies, основанные на подтвержденных use cases.
- Улучшения Import/Export и operational automation.
- Возможности Admin UI, использующие стабильные API.
- Поддерживаемая поверхность plugin development после стабилизации extension contracts.

### Reserved for 2.0 or Later Evaluation

- Cluster coordination и distributed Runtime ownership.
- Federation между независимыми domains платформы.
- Semantics horizontal scaling, требующие distributed Session или delivery state.
- Нарушающий compatibility Plugin ABI или process isolation.
- Широкие семейства enterprise и cloud integrations.

Расположение после 1.0 не является обязательством реализовать возможность. Для каждого пункта по-прежнему необходимы evidence, design и prioritization.

## 7. Deferred Features

Следующие возможности намеренно отложены, поскольку вводят distributed ownership, external compatibility или operational complexity сверх single-node core:

- Cluster operation;
- Federation;
- horizontal scaling;
- distributed Session и delivery coordination;
- enterprise plugin families;
- широкие cloud integrations;
- dynamic Plugin ABI и isolation;
- cross-node Message ordering и recovery.

Deferred features не должны формировать текущий Core через speculative abstractions. К ним можно вернуться, когда стабильное использование сформирует конкретные требования.

## 8. Technical Debt

Runtime Alpha Review фиксирует implementation debt, который необходимо учитывать отдельно от новой функциональности:

- Listener timeout enforcement и bounded TLS v1 execution реализованы;
  TLS preparation fail-closed предшествует socket acquisition. Gate 9 технически
  закрыт решением Owner после полной evidence assessment; см.
  [closure record](../reviews/gate-9-closure.md). Сохраняются cooperative
  cancellation, documented shutdown limitations, TLS v1 exclusions, local race
  NOT RUN, checkout tidy CRLF limitation и R-103-N1 nonblocking. Hosted Linux
  race/tidy PASS не квалифицирует unpublished Windows/native TASK-102.
- Manager-aware shutdown tracking Session интегрирован с Runtime Host Stop.
- Legacy synchronous Dispatcher сохраняется только для изолированных compatibility-тестов и не должен возвращаться в production composition.
- Listener/Handshake сохраняют synchronous trusted terminal-error callbacks. DP027
  остаётся Draft/Partial: TASK110 fixed64 mailbox, TASK112 component hooks и TASK113
  optional copied value binding/private Host composition реализованы. Одна external
  mailbox достигает двух существующих producers; Reader внешний. W01–W05 wiring
  proof scope не даёт production sink/delivery. Session terminal observation no-op;
  Gate11 OPEN. Ограничения legacy callback blocking/cleanup и Windows/native
  qualification остаются неизменны.
  TASK-114 задаёт consumer/delivery design; TASK-115 реализует isolated C1 по
  отдельной Owner authorization, external caller scheduling без sink. C2/C3
  Not Ready / Not Activated; Gate11 criteria неизменны: built-in logger для core prerequisite не нужен; isolated core/test sinks
  не закрывают Gate11 и не дают sanctioned operational exposure. Coverage
  Dispatcher/Handler/shutdown и exposure-owner design остаются открыты.
  TASK-116 задаёт Planned fixed64 process-local View.Poll prerequisite; Ready /
  Not Activated только isolated implementation intake. Production C2 owner/per-Host
  binding/consume access/scheduling/operator exposure и C3 source/schema work
  Not Ready / Not Activated. O01–O16/P01–P08/S01–S12 — future proofs, не выполненный
  operational evidence. Существующие Gate11 criteria не сокращаются.
  Сверка publication state [TASK-118](../../tasks/TASK-118-PROJECT-STATE-ROADMAP-RECONCILIATION.md)
  независимо подтверждает TASK-116 source `6eb81e2738b9c7d394f31f0f1c417d13b217b989`
  / PR #116 merge `d4042fd44852930f066921b5557b63ce682bb7be`, original source-authored
  P10 и durable P10R-116-001 PASS. Post-merge CI40469617734 attempt 1 FAILURE остаётся
  historical; отдельно разрешённый attempt 2 SUCCESS относится к exact original
  merge. TASK-117 source `e692cb4ab75d1751fa8118eb24cf78960bf576ce` / PR #117 merge
  `411afde4004970481356170834880b88cfd560d0` отдельно публикует correction managed Stop
  admission test, без production changes. Его PR/post-merge CI PASS и independent
  P10R-117-001 PASS — отдельное evidence, а не TASK-116 recovery. Обе публикации
  terminal; их immutable task records и failure evidence сохранены. Hosted Linux CI
  success не квалифицирует Windows/native TASK-102.
  [TASK-120](../../tasks/TASK-120-RUNTIME-DIAGNOSTICS-PULL.md) опубликовала accepted
  **isolated C2-Pull implementation**: source
  `40e90d82599fd42ef9bf7fa967a83575829db603`, merge PR #120
  `da0ea8c8f8c0c5f412171bbc59c2cb35cbb3c63b`, required `go-ci` SUCCESS и
  P10R-120-001 PASS. Её evidence O01–O16 не доказывает production Host binding или
  operator exposure. [TASK-121](../../tasks/TASK-121-RUNTIME-DIAGNOSTICS-C2-BINDING-DESIGN.md)
  опубликовала принятый Host-lifetime ownership/admission design: source
  `dc36e85d4de5b0c22f97ad4e3f2599905a5cc94c`, merge PR #122
  `0bf83bd394071f4ca9a6c102201a2f117acec819`, independent P10R PASS.
  [TASK-122](../../tasks/TASK-122-RUNTIME-DIAGNOSTICS-C2-BINDING.md) опубликовала
  accepted **isolated C2-Binding implementation**: source
  `7881d66cfe7e4bcd1c5eba7e8e8a5ae50385ae54`, merge PR #123
  `6fb5b02bbff3186db86e26cb946be4b24095edfd`, source/merge tree
  `4a39c852b2467ac4e2071387eeaab821fc213c63`, independent P10R-122-001 PASS.
  PR CI `42996024425` и post-merge CI `42996472196` SUCCESS включают все семь
  verification steps, hosted Linux race и tidy/module guards. Publication
  terminal `Consumed(P10) / NoneTerminal / Unissued`; B01–B08 остаются isolated
  evidence, не production P03–P05/P07/P08. Current binary composition отсутствует.
  [TASK-123](../../tasks/TASK-123-RUNTIME-DIAGNOSTICS-C2-EXPOSURE-READINESS.md)
  опубликовала accepted Design M123-002: source `19743ee1630c906c6f1388a95d80b43e188cadf1`,
  PR #124 merge `448f1e13a23db64bcb73b70b6ff6056ffd8e8ccb`, source/merge tree
  `c1f5d4f478d7efc889c925abf0da6d3e779f946d`, P10R-123-001 PASS.
  PR CI `43048492597` и post-merge CI `43048831584` SUCCESS;
  terminal Consumed(P10) / NoneTerminal / Unissued. Historical record сохранён.
  [TASK-124](../../tasks/TASK-124-C2-EXPOSURE-ADMISSION-CORE.md) опубликовала isolated
  admission/resource core: source `f3431910376dd83e3afa864612630e929c3d5bb7`, PR #125
  merge `cc1fd9cdc0b915b3681352242712734be1dc10d3`, source/merge tree
  `2dc648bff7959907b285723843ef35af1a02193d`, P10R-124-001 PASS. PR CI
  `43240535796` и post-merge CI `43241061741` SUCCESS, включая hosted Linux
  race/tidy/module guards; terminal Consumed(P10) / NoneTerminal / Unissued.
  Historical record и ограничения isolated evidence сохранены.
  [TASK-125](../../tasks/TASK-125-C2-BOUNDED-TRANSPORT.md) опубликовала isolated
  Stage A strict DTO/HTTP projection с fake admission capabilities: source
  `13311d957cccd479c456bab9635c382f3cbdd28b`, PR #126 merge
  `f537d5eceafede6eec1e168c1db4acfdc57ccc2c`, source/merge tree
  `70c09e554c2942a86e3dd0c47be2b26fde318e38`, P10R-125-001 PASS;
  terminal Consumed(P10) / NoneTerminal / Unissued. Historical A+B Size Guard STOP,
  task record и recovery limitations сохранены; ingress/TLS/production proof отсутствует.
  [TASK-126](../../tasks/TASK-126-STAGE-B-TRANSPORT-REFINEMENT.md) опубликовала
  Design-only Stage B transport refinement: source
  `16f91f1f0ba42d2a4309be1bb856a859445436cf`, PR #127 merge
  `e5975d5a36cd4c1e431ad76d0629275f17ceab81`, source/merge tree
  `f622b8ef07af7c94f4a7c4115532db6e68061196`; P10R-126-001 PASS;
  terminal Consumed(P10) / NoneTerminal / Unissued. Historical record сохранён;
  design refinement не даёт transport/TLS/runtime или production-trust proof.
  Stage B implementation, trusted provisioning и production composition остаются
  Not Activated. DP027 Draft/Partial, DP009 Draft; production C2/C3 и C2-Exposure
  Not Activated; Gate 11 OPEN. TASK-102 untouched; Issue #121 и B1/B2 Not Activated.
- Покрытие Runtime для Basic и asymmetric JWT неполное.
- Поведение Origin полагается на defaults библиотеки, а не на явную Configuration.

Technical debt закрывается тестами и изменениями реализации, а не переименованием текущих ограничений в поддерживаемое поведение.

## 9. Architectural Debt

Architectural debt относится к границам, которые остаются неразрешёнными или незавершёнными после production composition:

- **Pipeline запуска Runtime:** TASK-162 позднее подключила этот pipeline
  для управляемого WSS-пилота одного узла. Дальнейшие сведения об изоляции и
  wiring относятся к ранним срезам foundations. Draft
  [DP-011](../design/DP-011-runtime-launch-pipeline-integration.md) определяет
  минимальный `PrepareStart -> Load -> Build -> Start` integration contract.
  Package Flow реализован изолированно. Draft
  [DP-012](../design/DP-012-runtime-source-composition.md) с Implementation
  Status Implemented in isolation определяет confined exact in-memory Source
  adapter. Adapter, local proof tests, Loader integration и изолированный
  construction proof `Source -> Loader -> Flow` существуют. External Source
  persistence, application wiring и Production Activation отсутствуют. Design-only
  TASK-015 добавляет Draft
  [DP-013](../design/DP-013-runtime-management-routing.md) с Implementation
  Status Implemented in isolation для одного immutable process-local directory
  Start/Stop/Observe, exact routing Runtime Instance, authorization до
  lifecycle delegation и static binding Owner-to-Flow. TASK-023 реализует
  isolated package и local proofs. HTTP API, concrete policy,
  external/process-restart persistence, management wiring и activation
  отсутствуют; integration и Production
  Activation остаются blocked отсутствующими dependencies и wiring.
  Design-only TASK-016 добавляет Approved
  [DP-014](../design/DP-014-runtime-operational-identity-persistence.md) с
  Implementation Status Implemented in isolation, который определяет durable
  aggregate Runtime Instance, append-only membership Launch Attempt и
  monotonic child facts, namespaces opaque identity, conditional revision,
  atomic publication lifecycle facts и boundary inspect-after-indeterminate
  для section 19(2). TASK-024 реализует isolated in-memory package
  `internal/runtimeidentity` со всеми девятью conceptual operations §21 и
  proof tests для всех семнадцати acceptance proofs §22. External storage,
  HTTP API, recovery и production wiring отсутствуют. Design-only TASK-017 добавляет
  Approved [DP-015](../design/DP-015-runtime-management-command-idempotency.md),
  чья primitive boundary Start/Stop Implemented in isolation, как contract
  section 19(3).
  TASK-025 реализует process-local claim/replay storage с atomic per-Instance
  admission, one-shot execution permits, exception tracked-Start Stop,
  unresolved barriers и proof reconstruction storage client. Он
  определяет authorized command scope, binding immutable intent, durable claim
  до lifecycle delegation, same-intent non-mutating replay, durable
  per-Instance barrier при unresolved outcome, обязательный exception
  tracked-Start Stop и truthful indeterminate outcomes. Approved status
  закрывает section 19(3) на design level; external storage, API, recovery,
  integration и wiring отсутствуют. Design-only TASK-018 добавляет Approved
  [DP-016](../design/DP-016-runtime-activation-replacement-rollback.md), теперь
  Implemented in isolation TASK-026, как contract section 19(4). Он
  упорядочивает exact-version initial activation, replacement и explicit
  rollback через Stop-to-proven-release и fresh Launch Attempt без Host overlap
  или automatic fallback. Он требует private Start-claim continuation
  DP-011/DP-013 после claim Owner и до Load. TASK-026 реализует и независимо
  верифицирует isolated orchestrator; public API, persistence, recovery и
  production wiring остаются отсутствующими.
  Design-only TASK-019 добавляет Approved
  [DP-017](../design/DP-017-runtime-recovery-reconciliation.md) с
  Implementation Status Planned как candidate contract section 19(5). Он
  определяет exact fail-closed restart assessment, один durable recovery claim,
  DP-014-owned binding attempt/generation после claim и до Load, execution
  evidence с binding attempt/generation, phase-sensitive terminal
  reconciliation, crash-resumable publication и reopening admission только для coherent fully
  terminal command/lifecycle set. Resource absence даёт Failed/interrupted;
  Stopped требует exact Host shutdown-completion proof. Он не выполняет lifecycle
  replay, Host adoption или automatic restart. Approved status закрывает
  section 19(5) на design level и не создаёт recovery implementation.
  Design-only TASK-020 добавляет Approved
  [DP-018](../design/DP-018-runtime-operational-error-reporting-redaction.md) с
  Implementation Status Planned как candidate contract section 19(6). Он
  сохраняет error identity owners и проецирует только authoritative facts в
  scoped, allowlisted и replay-stable operator reports; delivery остаётся
  downstream и не может менять lifecycle или command truth. Approved status
  закрывает section 19(6) на design level и не создаёт reporting или management
  implementation. TASK-021 завершила status decision полного set sections
  19(2)–(6) с Coordinator Acceptance: DP-014–DP-018 имеют Design Status
  Approved. TASK-022 исправила root README mirrors, TASK-023 реализовала Draft
  DP-013 изолированно, TASK-024 реализовала DP-014 изолированно, а TASK-025
  реализовала primitive boundary DP-015 изолированно. Затем TASK-026 доказала,
  что implementation DP-016 architecture-blocked: на том baseline repository не содержал
  implementable parent/phase claim API, exact authorization
  activation/replacement/rollback и private continuation между Owner claim и
  Load. Design-only TASK-027 добавляет Approved
  [DP-019](../design/DP-019-runtime-activation-orchestration-prerequisites.md)
  с Implementation Status Planned в целом. DP-019 выбирает bounded DP-015
  parent/phase API, exact authorization tuple и synchronous DP-011/DP-013
  continuation без изменения DP-016 ordering или Owner semantics. TASK-028
  реализует изолированно durable parent/derived-phase storage, callback
  capability и strict sequential core; этот partial slice независимо принят.
  Replay, barriers и reconstruction invalidation реализованы.
  TASK-029 реализует изолированно command-boundary Continue gate и synchronous
  pending-Stop rendezvous. TASK-031 и TASK-032 дали исторически принятые
  partial isolated authorization и managed Flow/OwnerClaimView seams. TASK-034
  определила repair соответствия Среза 2R, а TASK-035 реализует его
  изолированно и независимо принимает: exact six-field authorization,
  dependency-leaf binding values, all-or-none linked identity и unique
  command-owned rendezvous identity через sole primitive adapter
  `Boundary.ExecuteManagedStart`. TASK-036 определяет оставшийся общий
  primitive/linked early/final gate, managed parent/StartTarget adapter, closed
  continuation outcomes и contract revision-sandwich DP-014. TASK-037 реализует
  этот protocol Среза 3 изолированно, включая no-claim gate, stateless
  continuation, exact DP-014 attempt/generation revision threading и managed
  Flow outcome adaptation; Independent Reviewer APPROVED 0/0 и Coordinator
  Acceptance завершена. TASK-038 активирует только reassessment readiness
  Среза 4 и после Reviewer rework фиксирует 7 Direct, 10 Compositional,
  2 Missing и 0 Deferred proofs §25 DP-016; verdict
  `TASK-026 REMAINS BLOCKED` Coordinator Accepted после repeat Reviewer
  APPROVED 0/0. Первый bounded candidate завершён как design-update TASK-039 с
  Coordinator Acceptance и repeat Reviewer APPROVED 0/0: его принятые
  semantics Draft DP-010 atomic expected-attempt Owner Stop зафиксированы.
  Завершённая и Coordinator-Accepted TASK-040 реализует их изолированно и
  прошла verification и repeat final Reviewer `APPROVED` 0/0. Design-only
  TASK-042 завершена и Coordinator Accepted (2026-08-20): Tester PASS 0/0,
  repeat Reviewer APPROVED 0/0, Scope Audit 17/0/0, PROCESS-002 synchronized.
  Она фиксирует contract private exact-scope invoker в Draft DP-021. TASK-043
  реализует этот concrete invoker изолированно и завершена как `Completed —
  Coordinator Accepted (2026-08-21)` после final Reviewer APPROVED 0/0, Scope
  Audit 21/0/0 и PROCESS-002 synchronized; Implementation Status DP-021 —
  Partial. TASK-044 завершает отдельный bounded repository-first readiness
  intake remaining terminal/orchestrator work TASK-026 и исторически фиксирует
  `UNBLOCK TASK-026` с 7 Direct / 10 Compositional / 2 Missing core / 0
  Missing external / 0 Deferred proofs section 25 DP-016. Superseding recheck
  TASK-026 определяет missing DP-015 tracked-Start managed-parent плюс
  preclaimed `StopOld` admission prerequisite; TASK-046 фиксирует его, а
  TASK-047 реализует изолированно. Fresh reassessment принимает `READY —
  UNBLOCK TASK-026` с 7 Direct / 10 Compositional / 2 Missing core / 0 Missing
  prerequisite / 0 Missing external / 0 Deferred.
  Terminal publication остаётся core work TASK-026. Orchestration и
  production composition остаются Planned; TASK-044 `Completed — Coordinator
  Accepted (2026-08-24)`, repeat Reviewer APPROVED 0/0, Scope Audit 16/0/0 и
  PROCESS-002 Synchronized. Design-update TASK-046
  завершена как `Completed — Coordinator Accepted (2026-08-25)`, repeat
  Reviewer Approved 0/0, и фиксирует additive contract. TASK-047 реализует эту
  bounded prerequisite admission tracked-Start managed-parent изолированно.
  implementation cycle TASK-026 была Blocked после того, как repeat Architecture
  superseded readiness для live execution. TASK-049 — завершённая и
  Coordinator-Accepted design-only DP-015/DP-020 refinement replay-first
  admission и late generation. TASK-057 реализует isolated prerequisite, а
  TASK-060 prospectively accepts четыре exact claims. TASK-061 сохраняет
  immutable historical `READY — UNBLOCK` с matrix 7/10/2/0/0/0. Fresh TASK-026
  evidence определяет один отдельный DP-015 parent-terminalization repair до
  возобновления live implementation. TASK-062 реализовала, независимо приняла и
  опубликовала repair изолированно. TASK-063 восстанавливает row 15 как
  Compositional и возвращает current `READY — UNBLOCK` с matrix 7/10/2/0/0/0.
  Последующий review TASK-026 доказал missing prerequisite durable Satisfied-
  outcome DP-015. TASK-064 независимо принята и опубликована через PR #68 для
  этого bounded prerequisite. TASK-026 после этого реализует и Coordinator
  Accepts isolated orchestrator, а DP-016 — Approved/Implemented in isolation.
  Integration и Production Activation остаются неактивными. Design-only
  TASK-066 вводит зеркальный DP-022 — границу execution containment и
  evidence, которую DP-017 §11 требует как prerequisite, а TASK-067 её
  утверждает: DP-022 имеет статус Approved и Implementation Status Planned.
  TASK-069 реализует isolated Windows-only bootstrap substrate,
  но evidence adapter и composition отсутствуют, поэтому termination evidence
  не может потребляться, а DP-017, DP-018 и production integration остаются
  Not Activated. TASK-068 утверждает
  зеркальный DP-023 как initial implementation boundary: одна process-lifetime
  exclusive capability, один same-domain durable expected-tail append ledger и
  одна opaque generation образуют единый safety-atomic bootstrap slice. Его
  Implementation Status теперь Implemented in isolation по explicit Coordinator
  decision через TASK-069; exact evidence, composition,
  recovery, reporting и activation упорядочены как последующие slices и
  остаются неактивными. TASK-069 исторически остановилась на `ARCH-B-001`;
  bounded amendments DP-022/DP-023 теперь требуют immutable trusted
  provisioning descriptor, доставленный независимо от candidate storage,
  existing-only anchor/ledger и fail-closed storage identity validation. Fresh
  Architect review — `APPROVED`, blocking findings 0, иных известных
  design/readiness prerequisites для first slice нет. TASK-069 завершила exact
  Windows-only bootstrap, Coordinator Accepted по newest valid matching
  envelope и опубликована в synchronized
  `main@8eebcbc065f0aeb1c88a3be1c76ba586dfd34d19`. DP-023 —
  Approved/Implemented in isolation. TASK-070 затем активировала следующий
  exact generation-evidence-reader slice; historical Architecture Confirmation
  выявил `TASK-070/ARCH-B-001`. Разрешённое пользователем focused зеркальное
  уточнение DP-022 прошло независимый Architecture Confirmation фактических
  EN/RU bytes (`APPROVED`, 0 blocking) 2026-09-28. Оно фиксирует one-result
  projection, later DP-014 binding ownership, single-use freshness и
  обязательное fatal fencing. Иных известных architecture prerequisites для
  изолированного reader нет. Implementation Status DP-022 — Partial по явному
  Coordinator decision для isolated reader. TASK-070 завершена, Coordinator
  Accepted и опубликована через PR #75. TASK-071 завершена и опубликована через
  PR #77 с isolated prerequisite Owner provenance/exact-attempt snapshot.
  TASK-073 завершила и опубликовала private full-tuple
  composer/use-once-handle slice через PR #78. TASK-074 завершила и
  опубликовала private containment composition/admission/provider gate через PR
  #79. TASK-075 реализовала следующий read-only assessment slice DP-017 и
  required minimal mutation-free DP-015 per-Instance command snapshot seam
  изолированно и опубликована через PR #80. Результат не wired в Control
  Service. Recovery claim/permit/barrier/release, reconciliation, reporting и
  Production Activation отсутствуют. TASK-076 реализует отдельно
  приоритизированный bounded local/dev Configuration Studio только поверх
  существующих configuration API. Он не меняет очередь DP-017 и не повышает
  более поздний roadmap item production Admin UI; Coordinator-Accepted source
  `b8c2b8672343aefccfe03000144ebdd4df93f8ea` опубликован через PR #81
  и merged как `e9a87b5a35c880ac71444be9960876d3fbd02fbc`.
  Последующий [пилот TASK-163](../../tasks/TASK-163-RUNTIME-RECOVERY-ARCHITECTURE.md) поставил ограниченное согласование и release для квалифицированных развёртываний. Факты о TASK-075 описывают её изолированный scope на момент поставки.
- **Effective Listener Configuration:** применяются timeouts и одна startup-loaded
  TLS certificate/key pair. TASK-107 задаёт TLS handshake/header/request budgets
  и limitations; actual gates определяются task evidence. Certificate reload,
  external Secret backend остаются вне пилота. Переход от изолированного TLS к управляемому WSS в Control Service описан в [TASK-162](../../tasks/TASK-162-RUNTIME-MANAGEMENT.md).
- **Operational diagnostics:** ownership ошибок и redaction должны пересекать границы компонентов без привязки компонентов к одной реализации logging.
- **Extension boundaries:** Router, transactional handoff Session и integration shutdown Runtime реализованы; contracts Message Persistence, Delivery и Plugin всё ещё требуют focused design.

TASK-001 реализует и независимо проверяет изолированный уточнённый контракт
Draft DP-008: exact support `uwp.configuration` v1, полную private detached
модель Snapshot и readers, полный provenance ARCH-005, section-specific
normalization и exhaustive blocking Diagnostics. Builder поставлен изолированно.
Последующий управляемый пилот подключает launch pipeline в scope TASK-162.
Design Status DP-008 остаётся Draft, Implementation Status — Implemented.

Architectural debt устраняется через DP, при значимых последствиях ADR, реализацию и последующее review. MASTER_PLAN не определяет эти контракты самостоятельно.

## 10. Things We Will Not Do

UWP не будет:

- превращаться в enterprise service bus или общую integration platform;
- вводить второй программируемый язык или executable general-purpose DSL вокруг декларативной модели ConfigurationVersion;
- превращать Runtime в cluster orchestrator;
- создавать единый universal Policy Engine для несвязанных подсистем;
- создавать единый global Decision type ради внешнего единообразия;
- вводить generic framework до появления нескольких реальных use cases для одной абстракции;
- позволять Runtime читать Control Plane repositories или изменять Published Configuration;
- скрывать зависимости в globals, service locators или `context.Value`;
- предоставлять extensions неограниченный доступ к внутреннему Runtime state;
- молча игнорировать unsupported Configuration;
- изменять Core только ради одной конкретной integration;
- добавлять distributed complexity в single-node core без evidence.

Эти границы защищают Configuration-first модель продукта и принцип Boring Core. Они не запрещают сфокусированные компоненты или extensions при наличии реальных требований.

## 11. Success Definition

UWP 1.0 считается успешным, если обладает следующими инженерными свойствами:

- **Predictable:** одинаковые Published Configuration и явные зависимости приводят к объяснимому поведению Runtime.
- **Configuration-driven:** operational behavior прослеживается до validated Configuration, а не скрытых defaults.
- **Isolated:** независимо настроенные серверы имеют явные границы ресурсов, lifecycle и failure.
- **Safe:** credentials и Secrets остаются вне публичной Configuration, а admission соединения выполняется на определенной security boundary.
- **Owned:** у каждого mutable resource и goroutine есть владелец и путь завершения.
- **Observable:** оператор может различать rejection, configuration failure, dependency failure и internal failure без раскрытия sensitive data.
- **Extensible:** поддерживаемые Providers и Handlers добавляются через узкие контракты без изменения несвязанных компонентов Core.
- **Recoverable:** restart, shutdown, partial startup и поддерживаемые failure scenarios имеют детерминированное поведение.
- **Compatible:** развитие публичных Configuration и API следует документированным правилам compatibility и migration.
- **Boring:** composition явна, зависимости видимы, а abstraction следует подтвержденным use cases.

Success не определяется количеством функций, громким benchmark, deployment topology или каталогом integrations.

## 12. Living Document

MASTER_PLAN обновляется при существенном изменении реализованного состояния, архитектурных reviews, milestone exit criteria или инженерных приоритетов. Изменения должны различать завершенную работу, текущий debt и будущие намерения.

Документ не заменяет сфокусированные DP, ADR, `spec/current-state.md` или планирование задач. API будущих подсистем проектируются в отдельных DP. Значимые решения фиксируются в ADR. Фактические возможности остаются описанными в current state и проверяются reviews.

Разные документы меняются с разной частотой:

- MASTER_PLAN регулярно пересматривается по мере изменения engineering evidence.
- ARCH меняется редко и только при архитектурном обосновании.
- Vision меняется только при изменении фундаментального назначения продукта.

Само по себе изменение MASTER_PLAN не делает proposed capability реализованной или обязательной для релиза.
