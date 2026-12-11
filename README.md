# Universal WebSocket Platform

<p align="center">
  <img src="internal/configurationstudio/assets/branding/uwp-logo.png" alt="UWP Viking — Universal WebSocket Platform" width="320">
</p>

<p align="center">
  <a href="docs/en/quick-start.md">Quick Start</a> · <a href="README.ru.md">Russian version</a>
</p>

Universal WebSocket Platform is an open-source platform for creating, configuring, deploying, and operating independent WebSocket servers without writing infrastructure code.

## Status

The project is in the **Beta — Complete the Single-Node Runtime** engineering
milestone and is not production-ready. The repository contains the Control
Service, persistent configuration storage, and a production-composed single-node Runtime
vertical with pre-Upgrade Authentication, deterministic routing,
transactional Session handoff, and Manager-aware shutdown.

The current repository also contains a built-in **Local Configuration
Studio** at the Control Service root. It is a trusted local-development UI for
one existing-API-only flow: create a Workspace, Configuration and Draft, set
Listener host/port, publish, and inspect the returned state/version plus a
preliminary WebSocket URL. `Published` describes the saved version. The preview URL
is not a reachability check. The
Studio is not a production Admin UI and does not start or manage Runtime.

The embedded **UWP Control Dashboard** at `/dashboard` adds a Slate Blue shell
shared with Studio and lets you browse existing Workspaces, Configurations
and Versions. It shows Control Service availability, version state, listener
host/port, available resource update times and browser fetch times. Runtime,
Connections and Diagnostics are explicitly unavailable because no HTTP GET API
is connected. Refresh is manual; there is no polling or WebSocket probing.
Unsafe JavaScript integer IDs produce an unsupported-response state before
rendering or nested requests. Raw JSON and secret references are not displayed.
Control Service binds to loopback and requires an operator sign-in. The quick start covers local setup and the same-host HTTPS proxy profile.
Dashboard lets you edit a Configuration name and description while keeping its version history.
The `/health` endpoint confirms Control Service availability only, not Runtime status.

Follow the [Local Quick Start](docs/en/quick-start.md) to initialize and open
an SQLite file using `UWP_STORAGE_PATH`.

Open [Dashboard](http://127.0.0.1:18085/dashboard) or
[Configuration Studio](http://127.0.0.1:18085/). Without environment overrides,
the default address is `127.0.0.1:8080`. A fresh service has empty lists; use
Studio to create and publish a configuration, then return to Dashboard and
select its Workspace and Configuration. Restart using the same database to
retain the configuration and its history.

The Configuration Loader, Snapshot Builder, Runtime Bootstrap and Launcher,
Lifecycle Owner, management routing, operational identity, command
idempotency, and orchestration prerequisites also exist in isolation. They are
not wired into a Control Service Runtime-management path: Production
Activation, operational Runtime persistence, recovery and reporting implementations,
and the Control Service Runtime API remain absent. The Runtime vertical supports
one startup-loaded TLS certificate/key pair and configured Session timeouts;
certificate rotation/reload and mTLS are not implemented.

## UWP Control screenshots

Real local UI with an example configuration. Published does not mean Running.

### Dashboard

![UWP Control Dashboard showing a published configuration](docs/images/dashboard.jpg)

### Configuration Studio

![Configuration Studio after creating and publishing a configuration](docs/images/configuration-studio.jpg)

## Current release

**Version:** `v0.1.0-alpha`

**Release maturity:** alpha

This tagged release includes the Control Service and the basic lifecycle for
Workspace, Configuration, and ConfigurationVersion. The current repository
contains later, unreleased Beta engineering progress described above. See the
[release notes](docs/en/releases/v0.1.0-alpha.md) and
[`CHANGELOG.md`](CHANGELOG.md) for release details.

## Project principles

- Configuration over Code
- Runtime Isolation
- API First
- Technology Neutrality
- Provider-based architecture
- Explainability
- Predictability
- Keep MVP Simple

## Documentation

- [Documentation home](docs/en/README.md)
- [Local Quick Start](docs/en/quick-start.md)
- [Architecture guides](docs/en/architecture/README.md)
- [Runtime design documents](docs/en/design/README.md)
- [Architecture Decision Records](docs/en/adr/README.md)
- [Engineering roadmap](docs/en/roadmap/README.md)
- [Architecture reviews](docs/en/reviews/README.md)
- [Current implementation state](spec/current-state.md)
- [Engineering Wiki](wiki/README.md)
- [Release Notes](docs/en/releases/)
- [Internal specifications](spec/README.md)
- [AI agent entry point](AGENTS.md)
- [Internal engineering process](docs/engineering/AGENT.md)
- [Task records and synchronization report](docs/tasks/README.md)

## Contributing

The project is in an active Beta engineering stage. Read the English
documentation and the factual implementation state before proposing changes.
Architecture choices should be recorded before they become implementation
constraints.

## License

See [`LICENSE`](LICENSE).
