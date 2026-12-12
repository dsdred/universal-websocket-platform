# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Configuration Studio can prepare an explicit WSS Draft using TLS and API-key
  Secret References. Dashboard can start its Published version, show the live
  Runtime attempt and confirmed bind, and stop the exact attempt.

- Dashboard can edit the selected Configuration name and description. Concurrent edits are reported before a stale save can overwrite them.

- Dashboard links to the exact Draft in Configuration Studio. Opening the
  link reads current saved settings without making any writes.

- Configuration Studio can open the exact Draft from a successful Create Draft
  result after checking its current state.
- Configuration Studio can publish a saved Draft after confirmation. Publishing
  archives any previous Published version in that Configuration and refreshes
  the versions without starting Runtime.

### Changed

- Dashboard shows the highest configuration version numbers first and lets
  users filter the loaded history by Draft, Published, or Archived in EN/RU.
- Dashboard uses a localized refresh icon button and clearer section headings
  in its navigation.

### Fixed

- Studio can retry a failed Configuration list read in the selected Workspace
  and reports when that Workspace is no longer available.

- Studio validates Workspace and Configuration names before creating resources,
  shows localized field errors, and focuses the first invalid field.

- Studio can check and reopen the exact saved Draft after the final Publish step
  in Create and publish fails. Recovery uses read-only requests.
- Configuration Studio can retry a failed Draft list read while keeping the
  selected Workspace and Configuration.
- Configuration Studio keeps local edits visible and blocks Save and Publish
  once the Control Service confirms that the open Draft is unavailable.
- Studio shows an inline error for each invalid timeout on Draft Save and
  focuses the first field that needs correction.

- Mobile menu, theme, and language buttons use the same visible size and
  spacing on Dashboard and Configuration Studio.

- Dashboard and Configuration Studio share the same navigation spacing and
  section dividers. Desktop header controls stay aligned when the native
  scrollbar appears or disappears.

- Studio shows inline listener host and port errors before creating a
  Configuration or saving a Draft address. Studio and the Listener API reject
  dotted numeric-only hosts that are not valid IPv4. Studio reports field
  validation errors and earlier successful creation steps if a later request fails.

### Added

- Studio and Dashboard share a Light/Dark theme button. The theme follows OS
  appearance changes when neither palette is saved. The browser remembers
  the selected palette.

- Studio uses a localized in-app confirmation when an internal link or
  editor action would discard Draft edits. Browser leave-page protection
  continues to cover reload, tab close, and external links.

- On mobile, Studio and Dashboard put the language toggle and a collapsible
  navigation menu in one compact header. Desktop keeps the sidebar.

- English and Russian in the Configuration Studio and Dashboard. The shared
  header button shows the current language, switches EN/RU with one click,
  remembers the preference in the browser and updates the page
  in place, including validation and save feedback, while keeping selections and
  unsaved Draft edits. The button displays EN or RU. Use the main navigation
  to switch between Studio and Dashboard.

- Configuration Studio editing of handshake, read, write and idle timeout seconds in existing Drafts. Separate address/timeout saves use the same version and existing section APIs, with validation, unsaved-change guards and explicit recovery after unknown outcomes. No automatic creation or publication.

- Configuration Studio discovery and opening of existing Draft versions, with explicit listener host/port Save, unsaved-change guards and recovery after uncertain save outcomes. Opening or saving uses the selected existing version without creating or publishing another version.

- Configuration Studio selection of existing Workspaces/Configurations: create a fresh Draft without recreating parents, or create and publish a new Configuration within an existing Workspace. Existing new-Workspace flow and trusted-local boundaries are preserved.

- Documentation refresh: README branding and real UI screenshots, with mirrored
  English/Russian local Quick Start guidance for the existing Control UI and its
  current limitations. README navigation uses repository links; local UI addresses
  require running UWP locally. No executable behavior changes.
- UWP Viking portrait branding in the shared Dashboard/Studio sidebar and helmet
  favicons, delivered as local embedded assets. A full-face Windows icon for a
  future shortcut and the full branding logo are available separately; no shortcut
  is installed and API/Studio flows are unchanged.
- UWP Control Slate Blue Dashboard at `/dashboard`, embedded without frontend
  dependencies, with responsive navigation shared with Configuration Studio.
  GET-only Workspace/Configuration/Version browsing, Control Service health,
  manual Refresh, version/listener metadata and explicit unavailable/error states.
  Runtime, Connections and Diagnostics remain unavailable; Published is not
  Running. Trusted localhost/same-origin only; the service remains unauthenticated.
- Runtime TLS v1 with one startup-loaded certificate/key pair from Secret
  References, fail-closed validation before socket acquisition, TLS1.2/1.3
  minimums, HTTP1 WSS and bounded TLS handshake/header phases. Existing
  Authentication, Session timeouts and ownership are preserved; certificate
  rotation/reload, SNI selection and mTLS remain absent.
- Runtime enforcement of Published `IdleSeconds`: zero disables inactivity
  timeout; successful complete application Read/Write resets it, including
  activity during Handler execution. Control frames and fragments do not reset
  idle. Expiry cancels the Session Run scope while preserving Runtime root
  lifetime, existing read/write budgets and Owner cleanup. The existing default
  of 60 seconds is now effective; cancellation remains cooperative.

- Runtime enforcement of Published `WriteSeconds`: one bounded Session Send
  budget covers serialized waiting and network write, preserving caller
  cancellation and independent Stop.
- Runtime enforcement of Published `ReadSeconds`: zero disables the configured
  timeout; positive values bound each complete WebSocket application-message
  read, preserving caller cancellation and excluding Handler execution time.

- Built-in local-development Configuration Studio using embedded plain
  HTML/CSS/JavaScript and the existing Control Service APIs to create a
  Workspace, Configuration and Draft, update Listener host/port, publish, and
  display the authoritative state/version plus a preliminary WebSocket URL.
  The UI explicitly remains in-memory, unauthenticated/local-only, does not
  start or manage Runtime, and does not treat `Published` as `Running` or the
  displayed URL as a reachability result.
- ListenerSettings metadata with validated Host and Port for Draft ConfigurationVersion entities.
- TLSSettings metadata with certificate references and minimum TLS version for Draft ConfigurationVersion entities.
- Listener TimeoutSettings metadata for handshake, read, write, and idle limits in seconds.
- Authentication Domain Model metadata with configurable JWT, API Key, and Basic Provider entries for Draft ConfigurationVersion entities.
- API Key Provider metadata with validated HTTP header names and Secret References.
- JWT Provider metadata with Signing Keys, allowed algorithms, issuers, audiences, required Claims, and clock skew policy.
- Basic Authentication Provider metadata with Realm and Secret Reference.
- Dedicated AuthenticationValidator component for Authentication metadata business validation.
- Immutable Runtime Configuration Snapshot model and Builder for Published ConfigurationVersion entities.
- Runtime dependency Container that owns and exposes independent Configuration Snapshot copies.
- Thread-safe Runtime Host composition root with immutable Snapshot ownership and Created, Running, and Stopped lifecycle states.
- Listener Bootstrap with immutable TLS configuration, a thread-safe lifecycle, and an HTTP layer that returns `501 Not Implemented` for every request.
- RFC 6455 WebSocket Upgrade endpoint at `GET /ws` with an immediate normal closure after a successful handshake.
- Transport-only ConnectionContext and injectable Connection Dispatcher between WebSocket Upgrade and future Runtime components.
- Authentication Dispatcher that converts handshake metadata into transport-neutral Authentication requests and forwards successful connections with an immutable Principal context.
- Minimal WebSocket Session and Session Dispatcher with cryptographically random identifiers, safe transport metadata, immutable Principal copies, and explicit connection ownership after Authentication.
- Transport-neutral immutable Runtime Message model and blocking Session read loop for text and binary WebSocket application messages.
- Thread-safe Session outbound writer that accepts only Runtime Message values and serializes text and binary WebSocket writes.
- Transport-neutral Runtime Message Handler contract and Echo Handler that returns incoming text and binary messages through Session Send.
- Storage-neutral Secret Resolver contract and thread-safe in-memory implementation for tests and local development.
- Extensible runtime Authentication Provider and Factory contracts with transport-neutral request, result, and Principal models.
- Thread-safe Authentication Provider Registry with Factory registration and delegated Provider creation.
- Runtime API Key Authentication Provider with case-insensitive header lookup and constant-time credential comparison.
- Sequential Authentication Service that evaluates Providers in order and stops after the first successful result.
- Authentication Bootstrap that assembles an ordered Service from Authentication Snapshot, Provider Registry, and Secret Resolver.
- Production API Key Factory that converts Authentication Provider Snapshot metadata into Provider-local runtime configuration.
- Runtime JWT Authentication Provider with HS256, HS384, and HS512 verification, declarative Claim policy, and per-request Secret resolution.
- Production JWT Factory that deeply converts Authentication Provider Snapshot metadata into Provider-local runtime configuration.
- Session lifecycle hardening that keeps WebSocket writes outside the lifecycle mutex while preserving serialized writes and deterministic Send-versus-Stop admission.
- Listener shutdown result sharing for concurrent and repeated Stop calls, context-bounded secondary waits, and independent HTTP Shutdown and TCP Close failures preserved through `errors.Is`.
- Runtime startup capability validation before Listener construction, with explicit TLS rejection and safe classified errors.
- Configured pre-Upgrade Handshake deadline propagated through Authentication and final admission validation.
- Authentication composition of enabled Providers in ascending configured Priority, while disabled Provider metadata remains inactive.
- Completed DP-005 Runtime Message Router, including optional Routing metadata for ConfigurationVersion with bounded declarative validation, exact normalization, and Draft-only updates.
- Immutable Routing Snapshot values and a deterministic compiled Runtime Message Router with priority-ordered exact matching, Default Handler, and No Match semantics.
- Immutable transport-neutral Runtime Message Context passed through the unified Handler contract without exposing Session or WebSocket transport values.
- Runtime Router composition before Listener startup, including strict configured compilation, absent-Routing compatibility behavior, finite `legacy` Handler resolution, and startup failure for invalid active references.
- Runtime Foundation Session Manager, atomic `CommitHandoff`, capability-bearing shutdown Snapshot, dormant execution path, Execution Owner terminal lifecycle, and truthful Registration and Owner Lifetime Lease accounting.
- Production Runtime composition with one Session Manager, a synchronous Terminal Observer, TransactionalDispatcher as the sole Handshake Session handoff, and Manager-aware Host shutdown completed by TASK-M10-002.
- Bilingual DP-006 Runtime Production Integration design documenting the production composition and shutdown cutover without changing the approved DP-003/DP-004 ownership model.
- Neutral immutable Loader-to-Builder handoff values and a Configuration Loader that loads one exact Published ConfigurationVersion with identity, lifecycle, schema, source-integrity, and detachment checks.
- Draft DP-008 Snapshot Builder and DP-009 Runtime Bootstrap implementation contracts; their production pipeline remains unimplemented.
- Focused Draft DP-008 contract and isolated Snapshot Builder implementation
  over neutral `DetachedLoadResult`, with exact `uwp.configuration` v1
  support, complete ARCH-005 provenance, private detached readers, canonical
  normalization, and exhaustive blocking Diagnostics; the production launch
  pipeline remains unimplemented.

## [0.1.0-alpha] - 2026-07-12

### Added

- Initial project structure and architecture documentation.
- Go-based Control Service.
- `GET /health` endpoint.
- Startup configuration through environment variables.
- Structured logging with `log/slog`.
- Graceful shutdown on operating-system signals.
- In-memory CRUD API for Workspace.
- In-memory CRUD API for Configuration.
- ConfigurationVersion creation.
- Automatic ConfigurationVersion numbering.
- ConfigurationVersion publishing.
- Automatic archiving of the previous Published Version.
- Manual ConfigurationVersion archiving.
- Unit and HTTP tests.

### Known limitations

- Data is stored only in memory and is lost when the process stops.
- PostgreSQL is not connected yet.
- Runtime is not implemented yet.
- WebSocket listener is not implemented yet.
- Admin UI is not implemented yet.
- Validation, Rollback, and Snapshot are not implemented yet.
- The race detector was not run in the current Windows environment without CGO.

[Unreleased]: https://github.com/dsdred/universal-websocket-platform/compare/v0.1.0-alpha...HEAD
[0.1.0-alpha]: https://github.com/dsdred/universal-websocket-platform/releases/tag/v0.1.0-alpha
