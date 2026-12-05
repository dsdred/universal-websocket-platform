# TASK-151 — Повторная загрузка списка черновиков Studio

## Status

Реализация опубликована через PR #162. Owner Acceptance — **Accepted**.
Документационное закрытие — `In Progress`. Актуальный gate определяется по
последней записи Recovery Evidence Envelope с совпадающим manifest.

## Task Contract

- **Task Mode:** Implementation. Owner одобрил TASK-151 3 декабря 2026 года.
- **Baseline:** `2352a56467db41decff513d2e0b398b1a47f08f1`, совпадает с
  локальными `main` и `origin/main`. Изолированная локальная ветка
  `feature/task-151-retry-draft-discovery`, worktree `bin/task151-worktree`.
  Шесть правок исходного worktree остаются вне задачи. Контрольный fingerprint
  `d247a12d68547c07e5cd15ea0dfed8ff2f42bc40`.
- **Why Now:** после 503 или сетевой ошибки первого GET списка Drafts Studio
  предлагает повторить загрузку, но её кнопка недоступна. Reload lists сбрасывает
  Workspace и Configuration. Выбран наименьший срез из product backlog review.
- **Definition of Done:** после 503 или сетевой ошибки доступна явная команда
  Retry Draft list. Один вызов повторяет scoped GET, сохраняет идентификаторы
  родителей, восстанавливает список при 200 и не посылает мутаций. Смена
  Configuration во время повтора исключает позднюю подмену списка. EN/RU,
  клавиатура и фокус проверены. Выбор открытого Draft, локальный ввод и
  гарантии TASK-149/TASK-150 сохраняются.
- **Out of Scope:** новый API, Runtime, TASK-131, polling, CAS, дизайн других
  областей интерфейса и другие задачи. STOP на Commit Gate.
- **Verification Plan:** focused regression, четыре Node suite, Go test/build/vet,
  применимые проверки отмены и запоздалых результатов, EN/RU Edge smoke на
  локальных фикстурах, PROCESS-002, exact manifest, независимый Reviewer.
- **Этапы:** Intake → Documentation Baseline → Architecture Confirmation →
  Developer → Tester → PROCESS-002 → Scope Audit → Independent Review →
  Coordinator Acceptance → Commit Gate STOP. Отдельная стадия
  pre-implementation documentation не требуется, публичный контракт сохраняется.

### Documentation Baseline and Architecture Confirmation

[ADR-0002](../en/adr/0002-configuration-dsl.md) закрепляет существующий
lifecycle. [ARCH-005](../en/architecture/ARCH-005-runtime-configuration-snapshot-and-loading-model.md)
сохраняет границу Configuration и Runtime. [TASK-149](TASK-149-OPEN-CREATED-DRAFT.md)
и [TASK-150](TASK-150-STUDIO-STALE-DRAFT-PROTECTION.md) определяют защиту
открытой версии. [EN Quick Start](../en/quick-start.md) и
[RU Quick Start](../ru/quick-start.md) описывают работу с существующими Draft.
Studio повторяет существующий scoped Versions GET под тем же generation guard.
API, роли компонентов, ownership и архитектурный контракт сохраняются.
Size Guard: одна пользовательская возможность, без новых packages.

### Existing Coverage Report

- **Existing Coverage:** Studio Node покрывает загрузку родительских списков,
  открытие и Reload существующего Draft, stale/late ответы, отмену навигации,
  сохранение ввода и TASK-149/TASK-150. Go покрывает scoped API и embedded UI.
- **Coverage Gap:** после первоначальной ошибки discovery нет теста доступного
  повтора в том же scope, сетевого сбоя повтора или смены Configuration во
  время pending retry. Проверить явный GET, отсутствие записей и EN/RU фокус.

## Owner Acceptance Closure

4 декабря 2026 года Owner принял опубликованную реализацию TASK-151.
**Owner Acceptance — Accepted.** Наблюдения зафиксированы в сообщении
`01a23d4a-a8a2-7231-89d7-f778482606b7`, turn `01a23d4a-a7b5-71d0-988a-6507c97b1c20`,
чат `01a2198e-d2ad-7541-93d2-95c8fb88d0f3`.

[PR #162](https://github.com/dsdred/universal-websocket-platform/pull/162)
смёржен в `main`. Проверенная Owner опубликованная база
`5af61b2981017291e80b57487a903c757b0b6f9d` содержит коммит реализации
`1477af18cdf860b236f6256e39250fe1b38678cb` как второй родитель.
Дерево реализации и merge совпадает, `5528f4f0a23736c616ee903d5de7ca074063ca6d`.

### Контракт документационного закрытия

- **Task Mode** — Documentation-only. **Why Now** — Owner принял опубликованный
  срез. Ветка `docs/task-151-owner-acceptance`, worktree
  `bin/task151-owner-closure`, база
  `5af61b2981017291e80b57487a903c757b0b6f9d`.
- **Definition of Done** — записать решение, результаты и пределы ручной
  проверки A–C, отдельно указать автоматизированную проверку и CI,
  синхронизировать навигацию и передать точный документационный diff на
  независимую проверку.
- **Scope** — этот record, `docs/tasks/README.md`, `spec/current-state.md`
  и `.ai/PROJECT_CONTEXT.md`. Код, тесты, API, Runtime и TASK-131 вне
  среза. TASK-152 не активируется. Шесть правок исходного worktree сохраняются.
- **Verification Plan** — сверить решение Owner, Git-идентичность публикации,
  сохранность исторического envelope, локальные ссылки, состав diff и
  канонический manifest. Повторить Node suite на опубликованном коде и
  записать результат отдельно от ручных наблюдений.
- **PROCESS-002 Applicability** — task record, индекс, current state и
  project context применимы для статуса принятой опубликованной работы.
  MASTER_PLAN EN/RU неприменим, границы milestone, зависимости и roadmap
  status сохраняются. ADR, ARCH, Design Proposals и `spec/decisions.md`
  неприменимы, решения и архитектурный контракт сохраняются. Quick Start,
  корневой README и CHANGELOG неприменимы, этот срез фиксирует приёмку
  опубликованной функции и не меняет пользовательское поведение.
- **Size Guard и роли** — четыре документационных файла, один срез.
  Documentation Agent сверяет статус и навигацию, Reviewer независимо
  проверяет subject, Coordinator ведёт gate. STOP у Commit Gate.

### Ручная проверка Owner

| Сценарий | Наблюдение | Результат |
| --- | --- | --- |
| A — восстановление списка после HTTP 503 | Выбраны Workspace и Configuration A. Первый GET списка версий получил инъецированный HTTP 503. Появилась команда Retry Draft list. Один повтор вернул HTTP 200 и восстановил список. Workspace и Configuration остались прежними. Studio API writes: 0. | PASS |
| B — переключение Configuration во время отложенного запроса | Прокси удерживал повторный запрос A. GET списка версий для Configuration B вернул HTTP 200. Выбранной осталась Configuration B, в списке отображался её Draft v1 (#2). Список A не заменил список B. Studio API writes: 0. | PASS WITH LIMITATION |
| C — несохранённый ввод и защита недоступного Draft | В Configuration B открыт Draft v1 (#2). Listener port `19153` был сохранён ранее намеренным setup PUT. Затем порт изменён на `19154`, Studio показала `Unsaved Draft changes`. Порт `19154` не сохранялся. Стенд архивировал Draft B вне Studio. Reload Draft обнаружил недоступную версию, сохранил выбор Draft и значение `19154`, отключил Save listener и Publish Draft. Studio API writes: 1, намеренный setup PUT. Записи архивации стенда учтены отдельно. | PASS |

В сценарии C Studio показала сообщение:

> This version is no longer a Draft. Your edits are still in the form.

**Границы ручной проверки.** В сценарии B браузер отменил запрос A до того,
как прокси отпустил ответ. Фактическая доставка и обработка позднего ответа A
не проверены вручную. В сценарии C сохранение несохранённого ввода во время
фактической доставки позднего ответа Configuration A также не проверено вручную.
PASS сценария C относится к сохранению ввода и блокировке действий при
Reload уже архивированного Draft.

### Автоматизированная проверка реализации

- 202/202 Control UI Node tests PASS. Три focused regressions прошли
  десять прогонов (30/30). В тесте смены Configuration транспорт отдаёт
  поздний ответ A после отмены и проверяет, что список B, выбор Draft и
  локальная правка сохраняются.
- Полные Go tests, `go vet` и `go build` PASS. Локальный запуск Go race
  на Windows был недоступен из-за отсутствия `gcc` в PATH.
- Клавиатурный Edge smoke в EN/RU PASS. Детали локальных прогонов в
  [Recovery Evidence Envelope](#recovery-evidence-envelope).

### CI опубликованной реализации

Обязательная проверка [go-ci для PR #162](https://github.com/dsdred/universal-websocket-platform/actions/runs/47172919489/job/144490874235)
успешна для коммита реализации. Это отдельное CI evidence.

## Recovery Evidence Envelope

### Admission

Baseline и чистота изолированного worktree подтверждены перед созданием записи.
Реализация и проверки на этом этапе ещё не выполнялись.

### Verification, Independent Review and Coordinator Acceptance — 2026-12-03

Target branch `feature/task-151-retry-draft-discovery`, exact HEAD
`2352a56467db41decff513d2e0b398b1a47f08f1`. Object format `sha1`.
Manifest `33a06f9b6b8bafc023c5cd869e2e86d07cf2296e`. Ordered rows:

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | fea9082819c85bddbf711af5515231f18df49d6c
CHANGELOG.md | full | present | 100644 | c7b35b98ca0d738c88bc476d6571fba3df8b5374
docs/en/quick-start.md | full | present | 100644 | 9688b15cf38675550791a3dc88ad34a9df5cd3ee
docs/ru/quick-start.md | full | present | 100644 | 627d3de7549a645d7f5cfc868f3826b095595acd
docs/tasks/README.md | full | present | 100644 | 738654d98d4a98149a6979519c15bf6b6df647ba
docs/tasks/TASK-151-RETRY-DRAFT-DISCOVERY.md | task-record-v1 | present | 100644 | b01a398c5caceb819b9b1ab9589e6d990ec2b5f6
internal/configurationstudio/assets/control-language.js | full | present | 100644 | 6ceb49a45f77ec083473e6d260f6204898068a9e
internal/configurationstudio/assets/index.html | full | present | 100644 | 452ce7238c0ed9d998e6486ea108663264e37b4f
internal/configurationstudio/assets/studio.js | full | present | 100644 | f30a251b4edf070a5ea8bf33f800899c44e5124e
internal/configurationstudio/studio_test.js | full | present | 100644 | dab37474e2af3b74bfe0d6e8fd9977e11c8899bc
spec/current-state.md | full | present | 100644 | 1b4a7ad97bc19e21db319a2315c1bdf9c09660cc
```

- **Added Proof and Regression Tests:** три Studio Node scenarios. 503 → 200
  восстанавливает список одним повторным GET, без мутаций, с теми же ID
  родителей и переводом фокуса. Две сетевые ошибки сохраняют повтор в RU,
  пустой успех корректно отображается. При смене Configuration предыдущий
  запрос отменяется, поздний ответ не заменяет новый список, открытый Draft
  или несохранённый ввод. Двойная активация в ожидании не добавляет запрос.
- **Verification Matrix:** focused 3/3 и все четыре UI Node suite 202/202 PASS.
  Повтор focused suite 10 раз, 30/30 PASS. Полные проверки
  `go test -buildvcs=false -mod=readonly -count=1 ./...`,
  `go vet -mod=readonly ./...` и `go build -buildvcs=false -mod=readonly ./...`
  PASS. Для test использован loopback access. Windows Go race check с
  `CGO_ENABLED=1` недоступен: `gcc` отсутствует в PATH. Go production code
  не менялся. Verification PASS WITH LIMITATION.
- **Browser smoke:** EN/RU PASS в headless Edge с точными Studio assets и
  изолированным loopback fixture server. В каждом языке 503, локализованная
  кнопка и status, Enter для повтора, второй Enter при ожидании без дубля,
  200, восстановленный список, прежние родительские ID, фокус на Draft
  picker, всего 4 API GET и 0 writes. Скрипт локального evidence
  `../task151-proof/retry-smoke.cjs` относительно task worktree.
- **PROCESS-002 — Synchronized.** EN/RU Quick Start зеркально описывает
  ручной retry. Task record и index фиксируют срез, `spec/current-state.md`
  описывает поведение, `.ai/PROJECT_CONTEXT.md` отражает текущую задачу,
  CHANGELOG фиксирует пользовательское исправление. MASTER_PLAN EN/RU
  неприменим, границы milestone и зависимости те же. Design Proposals и
  `spec/decisions.md` неприменимы, решения не изменились. Root README
  неприменим, запуск и обзор возможностей сохранены. Ссылки проверены.
- **Scope Audit:** Required 11, Questionable 0, Removable 0. Три production
  файла обеспечивают retry, локализацию и доступное описание кнопки, один
  файл покрывает регрессии, семь файлов содержат применимую документацию
  и evidence. Generated, API, Runtime и TASK-131 paths отсутствуют.
  CRLF-aware exact-path diff check PASS.
- **Independent Reviewer — Approved**, 0 blocking, 0 non-blocking findings.
  Reviewer независимо пересчитал manifest, проверил все 11 путей, EN/RU
  parity, scope, recovery invariants и повторил Node 202/202. Исходные
  шесть правок сверены по fingerprint
  `d247a12d68547c07e5cd15ea0dfed8ff2f42bc40`.
- **Coordinator Acceptance — Accepted** для exact subject. Первый
  незавершённый checkpoint — Commit Gate после отдельной команды Owner
  `Разрешаю коммит.`. У системного `core.autocrlf=true` dry-run выявил
  семь расхождений reviewed raw и Git-filtered bytes. Для всех 11 exact
  paths с invocation-local `-c core.autocrlf=false` dry-run hashes совпали
  с raw. После разрешения требуется actual staged-tree check для exact
  path set. Git configuration не менялась. Stage, commit, push и merge не
  выполнялись. Следующие задачи не активированы. STOP.

### TASK-151 — Documentation-only Owner Acceptance evidence

Target branch `docs/task-151-owner-acceptance`, exact baseline/HEAD
`5af61b2981017291e80b57487a903c757b0b6f9d`. Object format `sha1`.
Manifest `28711512a154fc37d594d481bf9c98adaa08b5d5`. Ordered rows:

```text
.ai/PROJECT_CONTEXT.md | full | present | 100644 | 02045e7fc2c8c2dad550d37017af2e0a515a12e4
docs/tasks/README.md | full | present | 100644 | dab63231fc7f28a71a7929c26cdf013e0cbfa587
docs/tasks/TASK-151-RETRY-DRAFT-DISCOVERY.md | task-record-v1 | present | 100644 | 92372822a54dc822e1802a48efb6a5a3d8a114b1
spec/current-state.md | full | present | 100644 | 1656eba3b5f2b09285c18b1f5faa21e349be43f0
```

- **Verification — PASS.** Решение Owner и наблюдения A–C сверены с
  исходным сообщением, включая отмену A до release, различие между
  сохранённым `19153` и несохранённым `19154`, один setup PUT и отдельную
  архивацию стенда. Git подтвердил второй parent и равенство деревьев
  merge и реализации. Исторический envelope сохранён побайтово, SHA-256
  `acfe8585521981a9a9bb423d2db180f0ee115ad6299b67bd1fbe68ac1b71f00b`.
- **Автоматизированная проверка закрытия:** повтор четырёх Node suite
  из опубликованного checkout, 202/202 PASS. Повтор ручных сценариев,
  Go race и CI в этом документационном срезе не заявлен.
- **PROCESS-002 — Synchronized.** Шесть добавленных локальных ссылок и
  их anchors проверены, CRLF-aware exact-path `diff --check` PASS.
  Обязательная применимость указана в контракте. Scope Audit:
  Required 4, Questionable 0, Removable 0. Все четыре пути документационные.
  Шесть прежних правок сверены по raw blob hashes, контрольный fingerprint
  `d247a12d68547c07e5cd15ea0dfed8ff2f42bc40`.
- **Independent Reviewer — Approved**, 0 blocking, 0 non-blocking findings,
  для указанного exact manifest.
- **Coordinator Acceptance — Accepted** 4 декабря 2026 года для exact
  документационного subject. Первый незавершённый checkpoint — Commit Gate
  после отдельной команды Owner `Разрешаю коммит.`. Системный
  `core.autocrlf=true` изменяет три raw blobs при dry-run. Для всех
  четырёх путей invocation-local `-c core.autocrlf=false` сверка
  raw/filtered bytes прошла. После разрешения требуется actual staged-tree
  check для exact set. Stage, commit, push и merge не выполнялись.
  TASK-152 не активирована, TASK-131 остаётся Deferred. STOP.
