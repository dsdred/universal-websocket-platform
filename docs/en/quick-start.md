# Local Quick Start

[Russian version](../ru/quick-start.md) · [Documentation home](README.md) · [Project README](../../README.md)

Run UWP Control on loopback. An operator must sign in to use Dashboard, Configuration Studio or the Control API.

## Requirements

- A checkout of this repository and a Go toolchain compatible with its
  `go.mod` (`go 1.25.0`). Go 1.26.5 on Windows was used for this guide's smoke test.
- A free local TCP port. The examples use `18085`.
- No npm, frontend build, CDN or additional frontend dependencies.

## Start the Control Service

Use an absolute path on a local disk. Initialize once for a new database. On
later starts, use the same path and run the final command only. The setup
keeps the database outside the source checkout. On Linux, the operator must choose a local filesystem. Network and FUSE mounts are outside the supported profile, including mounts the service cannot identify.

```powershell
$storageDirectory = Join-Path $env:LOCALAPPDATA "UWP"
New-Item -ItemType Directory -Force $storageDirectory | Out-Null
$env:UWP_STORAGE_PATH = Join-Path $storageDirectory "configuration.sqlite"
$env:UWP_HTTP_HOST = "127.0.0.1"
$env:UWP_HTTP_PORT = "18085"
go run ./cmd/control-service --init-storage
go run ./cmd/control-service operator init
go run ./cmd/control-service
```

On Linux:

```sh
mkdir -p "$HOME/.local/share/uwp"
export UWP_STORAGE_PATH="$HOME/.local/share/uwp/configuration.sqlite"
export UWP_HTTP_HOST=127.0.0.1 UWP_HTTP_PORT=18085
go run ./cmd/control-service --init-storage
go run ./cmd/control-service operator init
go run ./cmd/control-service
```

Stop the service with `Ctrl+C`. The default HTTP address is
`127.0.0.1:8080`. Choose another `UWP_HTTP_PORT` if needed and use it in
the URLs below. One process owns the database file. Normal startup requires
an initialized compatible file. Check startup diagnostics for a missing,
locked, unreadable, or incompatible database. Use the same path after
restart to continue with the same configuration history.

These addresses point to your own computer. Dashboard and Configuration Studio
are available only after you start UWP locally as described above.

| Route | Purpose |
|---|---|
| [Dashboard](http://127.0.0.1:18085/dashboard) (`/dashboard`) | Browse versions, edit Configuration metadata, and refresh manually |
| [Configuration Studio](http://127.0.0.1:18085/) (`/`) | Create/publish or Draft in an existing Configuration |
| [Health](http://127.0.0.1:18085/health) (`/health`) | Control Service availability only |

A newly initialized database has no Workspaces. An existing database retains its Workspaces after restart.

Use the language button in either page header to switch between EN and RU.
The button shows the current language. English is the default, and both pages
use the saved browser preference. Switching in Studio keeps your current
selections and unsaved Draft edits. Use the main navigation to move between
Studio and Dashboard. On narrow screens, use the menu button beside EN/RU in
the global header. Select a link or press Escape to close the menu.
In Studio, a link that would leave a Draft with unsaved
changes opens a confirmation dialog. Cancel or Escape keeps the Draft open.
Reloading, closing the tab, or leaving through an external link uses the
browser’s leave-page warning when the Draft needs protection.

Beside EN/RU, select the sun to switch to **Light** or the moon to switch to
**Dark**. When no Light or Dark preference is saved, the theme follows OS
appearance changes. The browser shares the saved palette across both pages
of the same origin. Switching takes effect immediately and keeps unsaved
Draft edits and validation feedback.

## Operator sign-in and recovery

Open Dashboard or Studio and enter the passphrase you set during operator setup.
Use **Sign out** before leaving the workstation. Restart revokes all sessions.
When Studio or Dashboard asks you to sign in again, finish sign-in in the new
tab, then select **Check session** in the original tab. Review the refreshed
state before retrying an edit.

For an existing TASK-160 database, stop Control Service, back up the offline
database, keep its existing storage path and run the new binary with
`operator init`. This migrates SQLite v1 to v2 and creates the operator in
one transaction. The old binary cannot open v2. To restore access, stop
Control Service and run `operator reset-password` against the same file.
Both commands require an interactive terminal and prompt twice without echo.
Use at least 15 characters. Long passphrases are supported up to 1024 UTF-8 bytes.

## Internal Server profile

Bind Control Service to loopback and set `UWP_OPERATOR_ORIGIN`, for example
`https://control.example.internal`. Run a TLS reverse proxy on the same host, forward to
the loopback listener and preserve the canonical request Host. The proxy
terminates TLS and Control Service verifies the operator. Local processes
are inside the backend network boundary. Read [ADR-0007](adr/0007-operator-security.md) for the profile and threat model.

## Create and publish a configuration

1. Open Configuration Studio at `/`.
2. Enter a Workspace name and Configuration name, for example `Local example`
   and `Echo listener`. In both Create and publish modes, each visible name
   must contain 1–100 Unicode code points after trimming surrounding whitespace.
   Studio shows errors next to the fields before sending any writes.
3. Keep Listener host `127.0.0.1` and port `8080`, or enter your intended
   configuration values. These are saved settings; they do not bind a listener.
4. Select **Create and publish**. Studio creates a Workspace, Configuration and
   Draft, sets the listener and publishes that version through the existing API.
5. Check the returned **Published** state, version and preliminary WebSocket URL.
   `Published` does not mean `Running`; the URL is not a reachability check.
6. Open Dashboard, choose the Workspace and Configuration, and inspect Versions,
   state, listener host/port and available timestamps. Use the circular-arrow
   **Refresh** button to reload the lists and check Control Service health.
   Dashboard refreshes only on demand.

In **Versions**, the highest version number appears first. Use **Filter by
state** to show **All**, **Draft**, **Published**, or **Archived**. The filter
uses the loaded history and shows how many versions match. Changing the
Workspace or Configuration resets the filter to **All**. **Refresh** keeps
the filter when the same Configuration remains selected.

To rename the selected Configuration or change its description, choose
**Edit Configuration**, then **Save** or **Cancel**. Clear the description to
remove it. Saving keeps your selection, version filter, and version history.
If the server reports a concurrent edit, check the latest values, compare them
with your changes, and use them as the base before saving again. Studio shows
the new name the next time it reads the Configuration list.

For direct API clients, GET of a Configuration returns an ETag. Send that token
in If-Match on PUT to reject stale writes with HTTP 412. PUT without If-Match
keeps its existing behavior.

## Use an existing Workspace or Configuration

In Studio, choose an **Action**:

- **New Workspace and Configuration** preserves the create-and-publish flow above.
- **New Configuration in existing Workspace** lets you select a Workspace,
  enter the new Configuration name and listener settings, then create and publish.
- **New Draft in existing Configuration** lets you select a Workspace and its
  Configuration, then create a fresh **Draft** only. Existing settings are not
  cloned; this action does not update the listener or publish the Draft.
  After confirmed creation, **Open created Draft** reads the current version
  and opens it in **Edit existing Draft** if it is still a Draft. If Studio
  cannot open it, the creation result stays visible and you can retry the read.

If the Configuration list fails to load, use **Retry Configurations** to try
again in the selected Workspace. If the Workspace is no longer available,
select another one or use **Reload lists**.

Changing Workspace clears the Configuration choice; changing Action or
Configuration clears the previous result. **Reload lists** refreshes available
resources. Empty lists are normal; a removed or inaccessible resource requires
reloading and selecting again. Studio does not create replacement parents.
Only one creation action runs at a time. After a partial failure or an unknown
request outcome, inspect Dashboard before explicitly starting another action;
mutations are not automatically retried and earlier created resources may remain.
Existing Draft listener editing is available through the separate action below;
archive and Runtime management remain unavailable.

### Check a version after Create and publish fails

If the final Publish step fails after Studio has created and configured a Draft,
select **Check saved version**. Studio keeps the known version identity and your
form values while it reads that Configuration. The result shows the version’s
current state separately from the outcome of the Publish request. If the exact
version is still a Draft, select **Open recovered Draft**. Studio checks its
identity and state again, then opens the saved settings. An unavailable,
unverified, or Published version cannot be reopened as a Draft.

These actions only read data. To publish an opened Draft later, use the normal
**Publish Draft** action and confirm it separately.

## Open and save an existing Draft

In Dashboard, select the Workspace and Configuration, then use **Open in
Studio** in the Draft's row. Studio rereads the selected Draft and shows its
saved listener address and timeouts. Opening the link or reloading it only
reads data. If the Draft is unavailable, choose another Draft or return to
Dashboard. For a temporary loading failure, use **Retry opening Draft**.

You can also open a Draft directly from Studio.

1. Choose **Edit existing Draft** in Studio.
2. Select the existing Workspace and Configuration. Only its Draft versions are
   offered; choosing a Draft opens it through a fresh read, without creating one.
   If the Draft list fails to load, choose **Retry Draft list**. Studio keeps the
   selected Workspace and Configuration and repeats only the list read.
3. Choose **Listener address** to edit host/port and **Save listener**, or choose
   **Timeouts** to edit all four second values and **Save timeouts**. Handshake
   and write accept whole numbers 1–300; read and idle accept 0–86400 (zero
   disables that timeout). Every field is required. **Save timeouts** shows
   errors beside all invalid fields and focuses the first one. Correct a field
   to clear its error. Each Save updates only the
   selected section of the same Draft through one request; it never publishes.
   TLS, authentication, routing and the other editor section remain unchanged.
4. Switching editor section, Action, Workspace, Configuration or Draft, or reloading dirty data,
   asks before discarding local changes. Cancel keeps your edits and selections.
   The page also requests a browser warning when leaving with unsaved work;
   browser termination or crashes cannot guarantee that warning.
5. Save errors retain your input. If the outcome is unknown, Save stays blocked
   until you explicitly use **Reload Draft** to reconcile stored data. Confirmed
   reload replaces local values only after a successful read. Read values show
   current server state, not proof that an earlier uncertain request succeeded.

When Studio confirms that the open version is no longer a Draft or is unavailable,
it disables Save and Publish and keeps your input visible. To work on another
Draft, select it explicitly and confirm any discard. Empty Draft lists are normal.
Concurrent saves from other clients can overwrite the saved section. The existing API has no revision, ETag
or CAS check. This editor does not provide TLS/authentication/routing controls,
archive or Runtime management.

### Publish a saved Draft

1. Open the Draft in **Edit existing Draft**. Save or discard any local edits.
   After an uncertain Save, use **Reload Draft** to check the stored version first.
2. Select **Publish Draft** and check the Configuration and Draft in the confirmation.
   Publishing archives any current Published version in that Configuration.
3. Confirm **Publish Draft**. Studio checks the stored Draft again, publishes it,
   and refreshes the versions. If a stored Draft's values changed, reload it
   before publishing.
   Another client can still make changes between the check and publication.

If the publish outcome is unknown, use **Refresh versions** to inspect current
server state. A Published or Archived state alone cannot establish the outcome
of the earlier request. Any new attempt requires a fresh Draft and a new
confirmation. If publication succeeds and the refresh fails, **Refresh versions**
only reads the list again. Publishing does not start Runtime.

### Listener address validation

Use a bare IPv4 or IPv6 address, or a supported hostname such as `localhost`.
A host made only of digits and dots with at least one dot must be a valid IPv4
address. Entries such as `192.168.1.999` and `127.0.0.1.` are rejected.
Port must be a decimal whole number from 1 to 65535. Studio shows errors by the
fields and checks them before sending the creation or address Save request.
Existing stored addresses remain readable. Correct an address that fails the
new rule before saving its Listener address section.

Creation uses separate requests. If the server rejects a later request after
an earlier step succeeded, inspect Dashboard for the Workspace, Configuration
or Draft already created. Saving an existing Draft address updates that Draft.

## Screenshots

Actual running local UI, captured after the example workflow above. The Viking
branding comes from the accepted asset set; these are not mockups.

![Dashboard with a published local example](../images/dashboard.jpg)

![Configuration Studio after publish](../images/configuration-studio.jpg)

## Product limitations

- **Published != Running.** Neither Studio nor Dashboard starts or manages Runtime.
- **`/health` covers Control Service only.** It does not confirm Runtime status,
  WebSocket reachability, connection counts or uptime.
- **Storage.** Keep the same database path across restarts. Restart invalidates
  previously issued metadata ETags. Refresh before resubmitting an old edit.
- **Runtime, Connections and Diagnostics have no connected HTTP GET API.**
  Dashboard displays them as unavailable, not zero or healthy.
- **Trusted local environment only.** Control Service has no authentication;
  keep the loopback/same-origin boundary and do not expose it publicly.

Resource update timestamps come from the API; browser checked/fetched times are
separate. Dashboard does not display raw JSON or secret references. See the
[current implementation state](../../spec/current-state.md) for implemented,
isolated and absent capabilities, and the [release notes](releases/v0.1.0-alpha.md)
for the earlier tagged release. Stage B and production activation remain inactive.
