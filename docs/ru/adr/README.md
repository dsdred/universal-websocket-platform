# Записи об архитектурных решениях

Этот каталог содержит записи о значимых архитектурных решениях.

Используйте последовательную нумерацию имен файлов, например `0001-short-decision-title.md`. Каждый ADR должен содержать разделы:

- Статус
- Контекст
- Решение
- Последствия

Принятые ADR являются неизменяемыми историческими записями. Если решение меняется, добавьте новый ADR, который заменяет предыдущий, и обновите внутренний перечень решений.

## Решения

- [`0001-bootstrap-control-service.md`](0001-bootstrap-control-service.md) — базовая реализация Control Service.
- [`0002-configuration-dsl.md`](0002-configuration-dsl.md) — ConfigurationVersion как декларативный Configuration DSL, исполняемый Runtime.
- [`0003-runtime-architecture.md`](0003-runtime-architecture.md) — компонентная архитектура Runtime для исполнения immutable Configuration Snapshot.
- [`0004-handshake-runtime-dependencies.md`](0004-handshake-runtime-dependencies.md) — read-only Runtime capabilities для admission и lifecycle context Handshake.
- [`0005-production-runtime-observation.md`](0005-production-runtime-observation.md) — Draft proposal sampled Runtime lifecycle observation, source evidence и validity; production admission blocked.
- [`0006-persistent-configuration-storage.md`](0006-persistent-configuration-storage.md) — SQLite для конфигураций, транзакционные границы и профиль эксплуатации.
- [ADR-0007](0007-operator-security.md) — доступ оператора, учётная запись, сессии и профили запуска.
- [ADR-0008](0008-http-request-reply-handler.md) — типизированный HTTP Request–Reply Handler, исходящий допуск и гарантии выполнения.
