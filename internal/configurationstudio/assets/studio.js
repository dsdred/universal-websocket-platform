"use strict";
const { message, text, show, currentMessage } = ControlLanguage;
class LocalError extends Error {
  constructor(copy) { super(text(copy)); this.copy = copy; }
}
const $ = (id) => document.getElementById(id);
const form = $("configuration-form");
const mode = $("creation-mode");
const workspaceChoice = $("existing-workspace");
const configurationChoice = $("existing-configuration");
const retryConfigurationsButton = $("retry-configurations");
const listStatus = $("list-status");
const draftChoice = $("existing-draft");
const sectionChoice = $("draft-section");
const timeoutFields = [
  ["handshakeSeconds", "timeout-handshake", 1, 300, "Handshake"],
  ["readSeconds", "timeout-read", 0, 86400, "Read"],
  ["writeSeconds", "timeout-write", 1, 300, "Write"],
  ["idleSeconds", "timeout-idle", 0, 86400, "Idle"],
].map(([key, id, min, max, label]) => ({ key, input: $(id), min, max, label, output: $(`${id}-error`) }));
const submitButton = $("submit-button");
const publishButton = $("publish-draft"), reloadDraftButton = $("reload-draft");
const statusOutput = $("flow-status");
const result = $("result");
const openCreatedDraftButton = $("open-created-draft"), startAnotherButton = $("start-another");
const checkVersionButton = $("check-saved-version");
const resultState = $("result-state");
const resultVersion = $("result-version");
const resultURL = $("result-url");
const nameFields = [
  ["workspaceName", "workspace-name", "Enter a Workspace name.", "Workspace name must not exceed 100 characters."],
  ["configurationName", "configuration-name", "Enter a Configuration name.", "Configuration name must not exceed 100 characters."],
].map(([key, id, required, tooLong]) => ({ key, input: $(id), output: $(`${id}-error`), required, tooLong }));
const draftOnlyButton = $("create-draft-only");
const secretSections = {
  tls: { path: "/listener/tls", inputs: { certificateRef: $("certificate-ref"), privateKeyRef: $("private-key-ref") } },
  "api-key": { path: "/authentication", inputs: { secretRef: $("api-key-ref") } },
};
const controls = [mode, workspaceChoice, configurationChoice, $("reload-lists"),
  ...nameFields.map(({ input }) => input), $("listener-host"), $("listener-port"), sectionChoice,
  ...timeoutFields.map(({ input }) => input), draftOnlyButton, submitButton];
let busy = false, locked = false, loading = false, listGeneration = 0, listController;
let workspaces = new Map(), configurations = new Map(), drafts = new Map();
let draftDiscoveryFailed = false;
let configurationListFailure = null;
let configurationRetryPending = false;
let createdDraft = null;
let createPublishRecovery = null, createPublishRead = null;
let openedDraft = null, saveUnknown = false;
let staleDraft = null;
let publishNeedsReload = false, publicationRecovery = null;
let editorSection = "listener";
let choices = { mode: mode.value, workspace: "", configuration: "", draft: "" };
const editing = () => mode.value === "existing-draft";
const dashboardContextKeys = ["workspaceId", "configurationId", "versionId", "createdAt"];
let retryDashboardDraft = null;
const hostInput = $("listener-host"), portInput = $("listener-port");
const listenerErrors = { host: $("listener-host-error"), port: $("listener-port-error") };
const listenerFields = { host: hostInput, port: portInput };
const rejectedListenerValues = new Map();
const listenerErrorSummary = "Check the highlighted Listener fields.";
const timeoutErrorSummary = "Check the highlighted Timeout fields.";

function validIPv4(host) {
  const octets = host.split(".");
  return octets.length === 4 && octets.every((part) =>
    part.length > 0 && part.length <= 3 && !/[^0-9]/.test(part) &&
    (part.length === 1 || part[0] !== "0") && Number(part) <= 255);
}

function validIPv6(host) {
  if (host.includes(".")) {
    const suffix = host.lastIndexOf(":") + 1;
    if (!validIPv4(host.slice(suffix))) return false;
    // An embedded IPv4 address occupies two 16-bit groups.
    host = host.slice(0, suffix) + "0:0";
  }
  const sides = host.split("::");
  if (sides.length > 2) return false;
  const groups = sides.flatMap((side) => side ? side.split(":") : []);
  if (groups.some((group) => !group || group.length > 4 || /[^0-9a-f]/i.test(group))) return false;
  return sides.length === 1 ? groups.length === 8 : groups.length < 8;
}

const { trimGoSpace } = ConfigurationName;

function listenerHost(value) {
  const host = trimGoSpace(value);
  if (!host) return { error: "Enter a Listener host." };
  if ([...host].length > 255) return { error: "Listener host must not exceed 255 characters." };

  if (host.includes(".") && !/[^0-9.]/.test(host)) {
    if (validIPv4(host)) return { value: host };
    return { error: "Enter a valid IPv4 address for a dotted numeric host." };
  }
  if (host.includes(":")) return validIPv6(host) ? { value: host } : { error: "Enter a valid IPv6 address." };
  const labels = (host.endsWith(".") ? host.slice(0, -1) : host).split(".");
  if (labels.every((label) => label.length > 0 && label.length <= 63 &&
    !/[^a-z0-9-]/i.test(label) && !label.startsWith("-") && !label.endsWith("-"))) return { value: host };
  return { error: "Enter a valid IP address or hostname." };
}

function listenerPort(raw) {
  const error = "Enter a whole port number between 1 and 65535.";
  if (!raw || /[^0-9]/.test(raw)) return { error };
  const digits = raw.replace(/^0+/, "");
  if (!digits || digits.length > 5 || (digits.length === 5 && digits > "65535")) return { error };
  return { value: Number(digits) };
}

function setFieldError(input, output, copy = "") {
  show(output, copy);
  if (copy) input.setAttribute("aria-invalid", "true");
  else input.removeAttribute("aria-invalid");
}

function validateName({ input, output, required, tooLong }) {
  const { name, error } = ConfigurationName.validate(input.value, required, tooLong);
  setFieldError(input, output, error);
  return name;
}

function validateNames() {
  const names = {};
  let firstInvalid;
  const visibleFields = mode.value === "new-workspace" ? nameFields : nameFields.slice(1);
  for (const field of visibleFields) {
    const name = validateName(field);
    if (name === undefined) firstInvalid ??= field.input;
    else names[field.key] = name;
  }
  return { names, firstInvalid };
}

for (const field of nameFields) {
  field.input.addEventListener("input", () => {
    if (currentMessage(field.output)) validateName(field);
  });
}

function setListenerError(field, copy) {
  setFieldError(listenerFields[field], listenerErrors[field], copy);
}

function clearListenerSummary() {
  if (currentMessage(statusOutput) === listenerErrorSummary) setStatus("Ready.");
}

function clearListenerErrors() {
  rejectedListenerValues.clear();
  setListenerError("host");
  setListenerError("port");
  clearListenerSummary();
}

function showListenerRejection(error) {
  if (!(error instanceof RequestError) || !error.listenerRejection) return null;
  const { field, message } = error.listenerRejection;
  const input = listenerFields[field];
  rejectedListenerValues.set(field, input.value);
  setListenerError(field, message);
  return input;
}

function validateListenerInput(field, validate) {
  const value = listenerFields[field].value;
  if (rejectedListenerValues.get(field) === value) return { error: currentMessage(listenerErrors[field]) };
  rejectedListenerValues.delete(field);
  const result = validate(value);
  setListenerError(field, result.error);
  return result;
}

function validateListenerFields(focusInvalid = true) {
  const host = validateListenerInput("host", listenerHost);
  const port = validateListenerInput("port", listenerPort);
  if (host.error || port.error) {
    setStatus(listenerErrorSummary, "error");
    if (focusInvalid) (host.error ? hostInput : portInput).focus();
    return null;
  }
  clearListenerSummary();
  return { host: host.value, port: port.value };
}

for (const [field, validate] of [["host", listenerHost], ["port", listenerPort]]) {
  const input = listenerFields[field];
  function updateListenerError() {
    validateListenerInput(field, validate);
    if (!currentMessage(listenerErrors.host) && !currentMessage(listenerErrors.port)) clearListenerSummary();
  }
  input.addEventListener("input", updateListenerError);
  input.addEventListener("blur", updateListenerError);
}

function validateTimeoutField({ input, min, max, label, output }) {
  const value = Number(input.value);
  if (!input.value || /[^0-9]/.test(input.value) || !Number.isInteger(value) || value < min || value > max) {
    setFieldError(input, output, message("{0} timeout must be a whole number between {1} and {2} seconds.", message(label), min, max));
    return undefined;
  }
  setFieldError(input, output);
  return value;
}

function validateTimeoutFields() {
  const body = {};
  let firstInvalid;
  for (const field of timeoutFields) {
    const value = validateTimeoutField(field);
    if (value === undefined) firstInvalid ??= field.input;
    else body[field.key] = value;
  }
  if (firstInvalid) {
    setStatus(timeoutErrorSummary, "error");
    firstInvalid.focus();
    return null;
  }
  return body;
}

function clearTimeoutErrors() {
  for (const { input, output } of timeoutFields) setFieldError(input, output);
  if (currentMessage(statusOutput) === timeoutErrorSummary) setStatus("Ready.");
}

for (const field of timeoutFields) {
  field.input.addEventListener("input", () => {
    if (!currentMessage(field.output)) return;
    validateTimeoutField(field);
    if (currentMessage(statusOutput) === timeoutErrorSummary &&
        timeoutFields.every(({ output }) => !currentMessage(output))) setStatus("Ready.");
  });
}

function dirty() {
  const secretSection = secretSections[editorSection];
  if (openedDraft && secretSection) {
    return Object.entries(secretSection.inputs).some(([key, input]) => input.value !== openedDraft[editorSection][key]);
  }
  if (openedDraft && editorSection === "timeouts") return timeoutFields.some(({ key, input }) => input.value !== String(openedDraft.timeouts[key]));
  return !!openedDraft && (hostInput.value !== openedDraft.host || portInput.value !== String(openedDraft.port));
}
function rememberChoices() {
  choices = { mode: mode.value, workspace: workspaceChoice.value, configuration: configurationChoice.value, draft: draftChoice.value };
}
function restoreChoices() {
  mode.value = choices.mode; workspaceChoice.value = choices.workspace;
  configurationChoice.value = choices.configuration; draftChoice.value = choices.draft;
  sectionChoice.value = editorSection;
}
const confirmation = $("studio-confirmation");
let pendingConfirmation = null;

function restoreConfirmationFocus(trigger) {
  if (trigger.getClientRects().length && !trigger.disabled) trigger.focus();
  else if (!$("navigation-toggle").hidden) $("navigation-toggle").focus();
}

function finishConfirmation(confirmed) {
  const pending = pendingConfirmation;
  if (!pending) return;
  pendingConfirmation = null;
  confirmation.close();
  restoreConfirmationFocus(pending.trigger);
  if (!confirmed || busy || (locked && !pending.allowLocked)) {
    pending.resolve();
    return;
  }
  try { pending.resolve(pending.action()); }
  catch (error) { pending.reject(error); }
}

$("confirmation-cancel").addEventListener("click", () => finishConfirmation(false));
$("confirmation-accept").addEventListener("click", () => finishConfirmation(true));
confirmation.addEventListener("keydown", (event) => {
  if (event.key === "Escape") event.stopPropagation();
});
confirmation.addEventListener("cancel", (event) => {
  event.preventDefault();
  finishConfirmation(false);
});
window.addEventListener("pagehide", () => finishConfirmation(false));

function requestAction(trigger, action, copy = "Discard local Draft edits and leave this Draft?", allowLocked = false) {
  if (pendingConfirmation || busy || publicationRecovery || (locked && !allowLocked)) return;
  if (!dirty() && !saveUnknown) return action();
  return confirmAction(trigger, action, copy, "Discard Draft edits?", "Discard edits", saveUnknown, allowLocked);
}

function confirmAction(trigger, action, copy, title, accept, warning = false, allowLocked = false) {
  show($("confirmation-title"), title);
  show($("confirmation-accept"), accept);
  show($("confirmation-message"), copy);
  $("confirmation-warning").hidden = !warning;
  confirmation.setAttribute("aria-describedby", warning
    ? "confirmation-message confirmation-warning" : "confirmation-message");
  return new Promise((resolve, reject) => {
    pendingConfirmation = { trigger, action, allowLocked, resolve, reject };
    try { confirmation.showModal(); }
    catch (error) { pendingConfirmation = null; reject(error); }
  });
}

function guardChoice(select, action, copy) {
  select.addEventListener("change", () => {
    const proposed = select.value;
    restoreChoices();
    return requestAction(select, () => {
      select.value = proposed;
      return action();
    }, copy);
  });
}

function discardAndLeave(url) {
  // Confirmation authorizes discarding local edits before attempting navigation.
  // Keep beforeunload armed for any subsequent edit, even if this navigation fails.
  restoreEditorInputs();
  if (saveUnknown && !staleDraft) {
    // Reopening from the existing list performs a fresh read before enabling Save.
    openedDraft = null;
    draftChoice.value = "";
    saveUnknown = false;
    rememberChoices();
    draftStatus("Select a Draft to open it.");
  } else updateDirty();
  syncControls();
  setStatus("Ready.");
  try { window.location.assign(url); }
  catch (_) { setStatus("Could not open the requested page.", "error"); }
}

document.addEventListener("click", (event) => {
  if (event.defaultPrevented || event.button !== 0 ||
      event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
  const link = event.target.closest("a[href]");
  if (!link || link.hasAttribute("download") || (link.target && link.target !== "_self")) return;
  const destination = new URL(link.href);
  const current = window.location;
  if (destination.origin !== current.origin || !["/", "/dashboard"].includes(destination.pathname)) return;
  const sameDocument = destination.pathname === current.pathname && destination.search === current.search;
  if (sameDocument && (destination.hash || (!$("navigation-toggle").hidden &&
      destination.href === current.href && $("control-navigation").contains(link)))) return;
  if (!busy && !dirty() && !saveUnknown) return;
  event.preventDefault();
  return requestAction(link, () => discardAndLeave(destination.href),
    "Discard local Draft edits and leave this page?", true);
}, true);

function draftStatus(copy) { show($("draft-status"), copy); }
function clearDrafts() {
  drafts = new Map(); openedDraft = null; saveUnknown = false;
  draftDiscoveryFailed = false;
  staleDraft = null;
  publishNeedsReload = false;
  editorSection = "listener"; sectionChoice.value = editorSection;
  clearListenerErrors();
  clearTimeoutErrors();
  placeholder(draftChoice, "Select a Draft");
  draftStatus("Select a Configuration to discover Drafts.");
}
function updateDirty() {
  if (editing() && openedDraft && !staleDraft && !saveUnknown && !publishNeedsReload && !publicationRecovery) draftStatus(dirty() ? "Unsaved Draft changes." : "Draft section is unchanged.");
  syncControls();
}
for (const input of [hostInput, portInput, ...timeoutFields.map(({ input }) => input),
  ...Object.values(secretSections).flatMap(({ inputs }) => Object.values(inputs))]) input.addEventListener("input", updateDirty);
window.addEventListener("beforeunload", (event) => {
  if (busy || dirty() || saveUnknown) { event.preventDefault(); event.returnValue = ""; }
});
class RequestError extends LocalError {}
function setStatus(message, kind = "") {
  show(statusOutput, message);
  statusOutput.className = `status ${kind}`.trim();
}
function requiredID(value) {
  if (!Number.isSafeInteger(value) || value < 1) throw new LocalError("Invalid resource ID in Control Service response.");
  return value;
}
function selectedID(select, items) {
  if (!/^[1-9][0-9]*$/.test(select.value)) throw new LocalError("Select an available resource first.");
  const id = requiredID(Number(select.value));
  if (!items.has(id)) throw new LocalError("Select an available resource first.");
  return id;
}
function clearResult() {
  createdDraft = null;
  createPublishRecovery = null;
  createPublishRead?.abort();
  createPublishRead = null;
  checkVersionButton.hidden = true;
  openCreatedDraftButton.hidden = true;
  show(openCreatedDraftButton, "Open created Draft");
  result.hidden = true;
  show(resultState, "");
  resultVersion.textContent = "";
  show(resultURL, "");
}
function placeholder(select, label) {
  const option = document.createElement("option");
  option.value = ""; show(option, label);
  select.replaceChildren(option);
}
function clearConfigurations() {
  configurationListFailure = null;
  configurations = new Map();
  placeholder(configurationChoice, "Select a Configuration");
  clearDrafts();
  clearResult();
}
function canRetryConfigurations() {
  return configurationListFailure && !configurationListFailure.unavailable &&
    String(configurationListFailure.workspaceID) === workspaceChoice.value;
}
function syncControls() {
  for (const control of controls) control.disabled = busy || locked || !!publicationRecovery;
  for (const button of [checkVersionButton, openCreatedDraftButton]) {
    button.disabled = busy;
    if (createPublishRead) button.setAttribute("aria-disabled", "true");
    else button.removeAttribute("aria-disabled");
  }
  startAnotherButton.disabled = busy;
  workspaceChoice.disabled ||= (loading && !configurationRetryPending) || workspaces.size === 0;
  retryConfigurationsButton.hidden = !canRetryConfigurations();
  retryConfigurationsButton.disabled = busy || locked || !!publicationRecovery || (loading && !configurationRetryPending);
  if (configurationRetryPending) retryConfigurationsButton.setAttribute("aria-disabled", "true");
  else retryConfigurationsButton.removeAttribute("aria-disabled");
  configurationChoice.disabled ||= (loading && !draftDiscoveryFailed) || configurations.size === 0;
  submitButton.disabled ||= loading;
  draftChoice.disabled = busy || locked || loading || !!publicationRecovery || drafts.size === 0;
  reloadDraftButton.disabled = busy || locked || (loading && !draftDiscoveryFailed) ||
    (!openedDraft && !publicationRecovery && !draftDiscoveryFailed && !retryDashboardDraft);
  if (loading && draftDiscoveryFailed) reloadDraftButton.setAttribute("aria-disabled", "true");
  else reloadDraftButton.removeAttribute("aria-disabled");
  show(reloadDraftButton, retryDashboardDraft ? "Retry opening Draft" :
    publicationRecovery ? "Refresh versions" : draftDiscoveryFailed ? "Retry Draft list" : "Reload Draft");
  publishButton.disabled = !!pendingConfirmation || !canPublish(openedDraft);
  sectionChoice.disabled ||= loading || !openedDraft;
  draftOnlyButton.hidden = !["new-workspace", "new-configuration"].includes(mode.value);
  draftOnlyButton.disabled ||= loading;
  for (const [section, { inputs }] of Object.entries(secretSections)) {
    const visible = editing() && editorSection === section;
    $(section + "-fields").hidden = !visible;
    for (const input of Object.values(inputs)) input.disabled = !visible || !openedDraft || loading || busy || locked || !!publicationRecovery;
  }
  $("timeout-fields").hidden = !editing() || editorSection !== "timeouts";
  $("listener-fields").hidden = editing() ? editorSection !== "listener" : mode.value === "existing-configuration";
  for (const { input } of timeoutFields) input.disabled ||= !editing() || !openedDraft || loading;
  if (editing()) {
    show(submitButton, { timeouts: "Save timeouts", tls: "Save TLS", "api-key": "Save API-key provider" }[editorSection] || "Save listener");
    hostInput.disabled ||= !openedDraft || loading;
    portInput.disabled ||= !openedDraft || loading;
    submitButton.disabled ||= !openedDraft || !!staleDraft || saveUnknown || !dirty();
  }
}
function invalidateLists() {
  listGeneration++;
  if (listController) listController.abort();
  loading = false;
  configurationRetryPending = false;
}
async function requestJSON(path, method, expectedStatus, body, signal) {
  const controller = signal ? null : new AbortController();
  const timer = controller ? setTimeout(() => controller.abort(), 10000) : null;
  const options = { method, mode: "same-origin", credentials: "same-origin", cache: "no-store",
    redirect: "error", signal: signal || controller.signal };
  if (body !== undefined) {
    options.headers = { "Content-Type": "application/json" };
    options.body = JSON.stringify(body);
  }
  try {
    const response = await (typeof UWPOperator === "undefined" ? fetch : UWPOperator.send)(path, options);
    if (response.status !== expectedStatus) {
      const failure = Object.assign(new RequestError(message("Control Service returned HTTP {0}.", response.status)), { status: response.status });
      const listenerValidation = response.status === 400 && method === "PUT" && path.endsWith("/listener");
      if (listenerValidation || response.status === 404 || response.status === 409) {
        const payload = await response.json().catch(() => null);
        const details = payload?.error;
        failure.code = details?.code;
        const match = listenerValidation && details?.code === "validation_failed" && typeof details.message === "string" &&
          /^(host|port): (.+)$/.exec(details.message);
        if (match) {
          const [, field, reason] = match;
          const known = field === "host"
            ? ["must not be empty", "must not exceed 255 characters", "must be a valid IP address or hostname"]
            : ["must be between 1 and 65535"];
          failure.listenerRejection = { field, message: known.includes(reason) ? reason
            : field === "host" ? "Control Service rejected the listener host." : "Control Service rejected the listener port." };
        }
      }
      throw failure;
    }
    const payload = await response.json();
    if (payload === null || typeof payload !== "object") throw new LocalError("Unexpected Control Service response.");
    return payload;
  } finally {
    if (timer !== null) clearTimeout(timer);
  }
}
function resourceList(payload, workspaceID) {
  if (!Array.isArray(payload)) throw new LocalError("Invalid resource list.");
  const items = new Map();
  for (const item of payload) {
    if (!item || typeof item !== "object" || typeof item.name !== "string" || !trimGoSpace(item.name)) throw new LocalError("Invalid resource list.");
    const id = requiredID(item.id);
    if (items.has(id) || (workspaceID !== undefined && requiredID(item.workspaceId) !== workspaceID)) throw new LocalError("Invalid resource scope.");
    items.set(id, item);
  }
  return items;
}
function fill(select, items, label) {
  placeholder(select, label);
  for (const [id, item] of items) {
    const option = document.createElement("option");
    option.value = String(id); option.textContent = `${item.name} (#${id})`;
    select.append(option);
  }
}
async function loadLists(workspaceID, retry = false) {
  invalidateLists();
  const generation = listGeneration;
  listController = new AbortController();
  const timer = setTimeout(() => listController && generation === listGeneration && listController.abort(), 10000);
  loading = true;
  configurationRetryPending = retry;
  show(listStatus, retry ? "Retrying Configurations…" : "Loading resources…");
  syncControls();
  try {
    const path = workspaceID === undefined ? "/api/v1/workspaces" : `/api/v1/workspaces/${workspaceID}/configurations`;
    const payload = await requestJSON(path, "GET", 200, undefined, listController.signal);
    if (generation !== listGeneration) return;
    const items = resourceList(payload, workspaceID);
    if (workspaceID === undefined) {
      workspaces = items;
      fill(workspaceChoice, items, "Select a Workspace");
    } else {
      configurations = items;
      fill(configurationChoice, items, "Select a Configuration");
      configurationListFailure = null;
    }
    show(listStatus, items.size ? "Select a resource to continue." : workspaceID === undefined
      ? "No Workspaces. Choose New Workspace and Configuration to create one."
      : "No Configurations. Choose New Configuration in existing Workspace to create one.");
  } catch (error) {
    if (generation !== listGeneration) return;
    if (workspaceID === undefined) {
      show(listStatus, "Resources unavailable or invalid. Reload lists to try again.");
    } else {
      const unavailable = error instanceof RequestError && error.status === 404 && error.code === "workspace_not_found";
      configurationListFailure = { workspaceID, unavailable };
      show(listStatus, unavailable ? "The selected Workspace is no longer available. Choose another Workspace or reload lists."
        : "Could not load Configurations. Use Retry Configurations to try again.");
    }
  } finally {
    clearTimeout(timer);
    if (generation === listGeneration) {
      const restoreFocus = retry && !canRetryConfigurations() && document.activeElement === retryConfigurationsButton;
      loading = false;
      configurationRetryPending = false;
      syncControls();
      if (restoreFocus) (configurationChoice.disabled ? listStatus : configurationChoice).focus();
    }
  }
}
function showModeFields() {
  const existing = mode.value === "existing-configuration" || editing();
  $("existing-resources").hidden = mode.value === "new-workspace";
  $("configuration-choice").hidden = !existing;
  $("workspace-fields").hidden = mode.value !== "new-workspace";
  $("configuration-fields").hidden = existing;
  $("listener-fields").hidden = existing && !editing();
  $("draft-fields").hidden = !editing();
  show(submitButton, editing() ? "Save listener" : existing ? "Create Draft" : "Create and publish");
}
function updateMode() {
  for (const { input, output } of nameFields) setFieldError(input, output);
  invalidateLists();
  workspaces = new Map();
  placeholder(workspaceChoice, "Select a Workspace");
  clearConfigurations();
  showModeFields();
  rememberChoices();
  setStatus("Ready.");
  syncControls();
  if (mode.value !== "new-workspace") return loadLists();
}
guardChoice(mode, () => {
  if (mode.value !== choices.mode) clearDashboardContext();
  return updateMode();
});
guardChoice(workspaceChoice, () => {
  if (workspaceChoice.value !== choices.workspace) clearDashboardContext();
  invalidateLists(); clearConfigurations();
  rememberChoices();
  setStatus("Ready."); syncControls();
  if (mode.value === "existing-configuration" || editing()) {
    if (!workspaceChoice.value) { show(listStatus, "Select a resource to continue."); return; }
    try { return loadLists(selectedID(workspaceChoice, workspaces)); }
    catch (error) { setStatus(error.copy, "error"); }
  }
});
guardChoice(configurationChoice, () => {
  if (configurationChoice.value !== choices.configuration) clearDashboardContext();
  invalidateLists(); clearDrafts(); clearResult(); rememberChoices(); setStatus("Ready."); syncControls();
  if (editing() && configurationChoice.value) return loadDrafts();
});
$("reload-lists").addEventListener("click", (event) => requestAction(event.currentTarget, () => {
  clearDashboardContext();
  clearConfigurations();
  workspaces = new Map(); placeholder(workspaceChoice, "Select a Workspace");
  rememberChoices();
  return loadLists();
}));
retryConfigurationsButton.addEventListener("click", (event) => {
  if (loading || !canRetryConfigurations()) return;
  return requestAction(event.currentTarget, () => {
    if (loading || !canRetryConfigurations()) return;
    let workspaceID;
    try { workspaceID = selectedID(workspaceChoice, workspaces); }
    catch (error) { setStatus(error.copy, "error"); return; }
    return loadLists(workspaceID, true);
  });
});
function inputValues(names, listener) {
  if (!["new-workspace", "new-configuration", "existing-configuration"].includes(mode.value)) throw new LocalError("Select an action.");
  const values = { mode: mode.value };
  if (mode.value !== "new-workspace") values.workspaceID = selectedID(workspaceChoice, workspaces);
  if (mode.value === "existing-configuration") {
    values.configurationID = selectedID(configurationChoice, configurations);
    return values;
  }
  return { ...values, ...names, listenerHost: listener.host, listenerPort: listener.port };
}
function versionResponse(version, configurationID, state, versionID) {
  if (Array.isArray(version) || requiredID(version.configurationId) !== configurationID || version.state !== state ||
      !Number.isSafeInteger(version.number) || version.number < 1 || (versionID !== undefined && requiredID(version.id) !== versionID)) throw new LocalError("Unexpected version response or scope.");
  requiredID(version.id);
}
function isWildcardListenerHost(host) {
  if (host === "0.0.0.0") return true;
  if (!host.includes(":") || !validIPv6(host)) return false;
  const { hostname } = new URL(`ws://[${host}]`);
  return hostname === "[::]" || hostname === "[::ffff:0:0]";
}
function preliminaryURL(host, port) {
  const renderedHost = host.includes(":") ? `[${host}]` : host;
  return `ws://${renderedHost}:${port}/ws`;
}
function showVersion(version, published) {
  show($("result-heading"), "Created version");
  show(resultState, version.state);
  resultVersion.textContent = String(version.number);
  $("result-url-row").hidden = !published;
  $("result-url-warning").hidden = false;
  if (published) {
    const listener = version.listener;
    if (!listener || typeof listener.host !== "string" || !listener.host || !Number.isInteger(listener.port) || listener.port < 1 || listener.port > 65535 || !listener.tls || listener.tls.enabled !== false) throw new LocalError("Unexpected listener response.");
    show(resultURL, isWildcardListenerHost(listener.host)
      ? "This listener binds to all interfaces. Use an address the WebSocket client can reach."
      : message("{0}", preliminaryURL(listener.host, listener.port)));
  }
  result.hidden = false;
  setStatus(published ? "Configuration version published. Published does not mean Running." : "Draft created. It has not been configured or published by Studio.", "success");
}
async function runFlow(values) {
  let workspaceID = values.workspaceID;
  if (values.mode === "new-workspace") {
    setStatus("Creating workspace…");
    const workspace = await requestJSON("/api/v1/workspaces", "POST", 201, { name: values.workspaceName, description: "" });
    workspaceID = requiredID(workspace.id);
  }
  let configurationID = values.configurationID;
  if (values.mode !== "existing-configuration") {
    setStatus("Creating configuration…");
    const configuration = await requestJSON(`/api/v1/workspaces/${workspaceID}/configurations`, "POST", 201,
      { name: values.configurationName, description: "" });
    configurationID = requiredID(configuration.id);
    if (requiredID(configuration.workspaceId) !== workspaceID) throw new LocalError("Unexpected configuration scope.");
  }
  setStatus("Creating draft version…");
  const draft = await requestJSON(`/api/v1/workspaces/${workspaceID}/configurations/${configurationID}/versions`, "POST", 201, {});
  versionResponse(draft, configurationID, "Draft");
  if (values.mode === "existing-configuration" || values.draftOnly) {
    if (typeof draft.createdAt !== "string" || !Number.isFinite(Date.parse(draft.createdAt))) {
      throw new LocalError("Unexpected version response or scope.");
    }
    createdDraft = { workspaceID, configurationID: draft.configurationId, versionID: draft.id, createdAt: draft.createdAt };
    showVersion(draft, false);
    openCreatedDraftButton.hidden = false;
    return;
  }
  const versionID = draft.id;
  setStatus("Updating listener…");
  let updated;
  try {
    updated = await requestJSON(`/api/v1/workspaces/${workspaceID}/configurations/${configurationID}/versions/${versionID}/listener`, "PUT", 200,
      { host: values.listenerHost, port: values.listenerPort });
  } catch (error) {
    if (error instanceof RequestError && error.listenerRejection) {
      error.partialCreation = values.mode === "new-workspace"
        ? message("Created Workspace #{0}, Configuration #{1} and Draft #{2}.", workspaceID, configurationID, versionID)
        : message("Created Configuration #{0} in Workspace #{1} and Draft #{2}.", configurationID, workspaceID, versionID);
    }
    throw error;
  }
  versionResponse(updated, configurationID, "Draft", versionID);
  if (!updated.listener || updated.listener.host !== values.listenerHost || updated.listener.port !== values.listenerPort || !updated.listener.tls || updated.listener.tls.enabled !== false) throw new LocalError("Unexpected listener response.");
  setStatus("Publishing draft…");
  const createdAt = validCreationTime(draft.createdAt) ? draft.createdAt : null;
  try {
    const published = await requestJSON(`/api/v1/workspaces/${workspaceID}/configurations/${configurationID}/versions/${versionID}/publish`, "POST", 200, {});
    versionResponse(published, configurationID, "Published", versionID);
    if (published.number !== draft.number || (createdAt && published.createdAt !== createdAt)) {
      throw new LocalError("Unexpected version response or scope.");
    }
    showVersion(published, true);
  } catch (error) {
    if (createdAt) {
      const unavailable = rejectedDraft(error, "version_not_publishable");
      createPublishRecovery = {
        workspaceID, configurationID, versionID, number: draft.number, createdAt,
        unavailable: !!unavailable, rejected: !!unavailable || (error instanceof RequestError && error.status === 400),
        canOpen: false,
      };
    }
    throw error;
  }
}
function validCreationTime(value) {
  if (typeof value !== "string" ||
      !/^\d{4}-\d{2}-\d{2}T(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d{1,9})?(?:Z|[+-]\d{2}:\d{2})$/.test(value) ||
      !Number.isFinite(Date.parse(value))) return false;
  const date = value.slice(0, 10);
  return new Date(date).toISOString().slice(0, 10) === date;
}

function draftProjection(version, configurationID) {
  versionResponse(version, configurationID, version.state);
  if (!["Draft", "Validated", "Published", "Archived"].includes(version.state)) throw new LocalError("Invalid version state.");
  const listener = version.listener;
  if (!listener || typeof listener.host !== "string" || !listener.host.trim() || listener.host.length > 255 ||
      !Number.isInteger(listener.port) || listener.port < 1 || listener.port > 65535) throw new LocalError("Invalid listener response.");
  const timeouts = {};
  for (const { key, min, max } of timeoutFields) {
    const value = listener.timeouts && listener.timeouts[key];
    if (!Number.isInteger(value) || value < min || value > max) throw new LocalError("Invalid timeout response.");
    timeouts[key] = value;
  }
  const updatedAt = typeof version.updatedAt === "string" && Number.isFinite(Date.parse(version.updatedAt)) ? version.updatedAt : null;
  const createdAt = version.createdAt ?? null;
  if (createdAt !== null && !validCreationTime(createdAt)) {
    throw new LocalError("Unexpected Control Service response.");
  }
  const tls = listener.tls?.enabled ? listener.tls : {};
  const providers = version.authentication?.providers;
  const provider = version.authentication?.enabled && providers?.length === 1 && providers[0]?.enabled &&
    providers[0].type === "api-key" && providers[0].apiKey?.header === "X-API-Key" ? providers[0] : null;
  return { id: version.id, configurationID, number: version.number, state: version.state, host: listener.host, port: listener.port,
    tls: { certificateRef: tls.certificateRef || "", privateKeyRef: tls.privateKeyRef || "" }, tlsMinVersion: tls.minVersion || "1.2",
    "api-key": { secretRef: provider?.apiKey.secretRef || "" }, timeouts, updatedAt, createdAt };
}
function restoreEditorInputs() {
  if (!openedDraft) return;
  clearListenerErrors();
  clearTimeoutErrors();
  hostInput.value = openedDraft.host; portInput.value = String(openedDraft.port);
  for (const { key, input } of timeoutFields) input.value = String(openedDraft.timeouts[key]);
  for (const [section, { inputs }] of Object.entries(secretSections)) {
    for (const [key, input] of Object.entries(inputs)) input.value = openedDraft[section][key];
  }
}
guardChoice(sectionChoice, () => {
  if (loading || !["listener", "timeouts", "tls", "api-key"].includes(sectionChoice.value)) { restoreChoices(); return; }
  editorSection = sectionChoice.value;
  restoreEditorInputs();
  if (!staleDraft && !saveUnknown) draftStatus("Editing section changed. No unsaved changes.");
  syncControls();
}, "Discard local Draft edits and change the editing section?");
function editorScope() {
  return { workspaceID: selectedID(workspaceChoice, workspaces), configurationID: selectedID(configurationChoice, configurations) };
}
function versionsPath(scope) { return `/api/v1/workspaces/${scope.workspaceID}/configurations/${scope.configurationID}/versions`; }
async function readVersions(scope, signal) {
  const payload = await requestJSON(versionsPath(scope), "GET", 200, undefined, signal);
  if (!Array.isArray(payload)) throw new LocalError("Invalid version list.");
  const versions = new Map();
  for (const version of payload) {
    const item = draftProjection(version, scope.configurationID);
    if (versions.has(item.id)) throw new LocalError("Duplicate version ID.");
    versions.set(item.id, item);
  }
  return versions;
}

function showDraftChoices(versions, retained = null) {
  drafts = new Map([...versions].filter(([, item]) => item.state === "Draft"));
  if (retained) drafts.set(retained.id, retained);
  placeholder(draftChoice, "Select a Draft");
  for (const item of drafts.values()) {
    const option = document.createElement("option");
    option.value = String(item.id);
    show(option, message(item === retained ? "Unavailable Draft v{0} (#{1})" : "Draft v{0} (#{1})", item.number, item.id));
    draftChoice.append(option);
  }
  if (retained) draftChoice.value = String(retained.id);
}

function applyDraftList(versions, scope, selected = null) {
  showDraftChoices(versions);
  openedDraft = selected ? { ...selected, workspaceID: scope.workspaceID } : null;
  staleDraft = null;
  if (openedDraft) {
    draftChoice.value = String(openedDraft.id);
    restoreEditorInputs();
  }
  saveUnknown = false;
  publishNeedsReload = false;
  draftStatus(openedDraft ? "Draft opened. Choose an editing section."
    : drafts.size ? "Select a Draft to open it." : "No Drafts in this Configuration.");
  rememberChoices();
}

function openDraftEditor(versions, target, selected) {
  mode.value = "existing-draft";
  workspaceChoice.value = String(target.workspaceID);
  configurationChoice.value = String(target.configurationID);
  showModeFields();
  applyDraftList(versions, target, selected);
  clearResult();
  locked = false;
  startAnotherButton.hidden = true;
  setStatus("Draft opened without creating or publishing a version.");
}

class DashboardDraftUnavailable extends LocalError {}

function clearDashboardContext() {
  retryDashboardDraft = null;
  const url = new URL(window.location.href);
  if (!dashboardContextKeys.some((key) => url.searchParams.has(key))) return;
  for (const key of dashboardContextKeys) url.searchParams.delete(key);
  window.history.replaceState(window.history.state, "", url);
}

function dashboardDraftTarget(params) {
  if (dashboardContextKeys.some((key) => params.getAll(key).length !== 1)) return null;
  const [workspace, configuration, version, createdAt] = dashboardContextKeys.map((key) => params.get(key));
  const ids = [workspace, configuration, version];
  if (!ids.every((id) => /^[1-9][0-9]*$/.test(id) && Number.isSafeInteger(Number(id))) ||
      !validCreationTime(createdAt)) return null;
  return { workspaceID: Number(workspace), configurationID: Number(configuration), versionID: Number(version), createdAt };
}

async function loadDashboardDraft(target) {
  invalidateLists();
  const generation = listGeneration;
  const controller = new AbortController();
  listController = controller;
  const { signal } = controller;
  const timer = setTimeout(() => controller.abort(), 10000);
  const current = () => generation === listGeneration;
  retryDashboardDraft = null;
  workspaces = new Map();
  placeholder(workspaceChoice, "Select a Workspace");
  clearConfigurations();
  rememberChoices();
  loading = true;
  show(listStatus, "");
  draftStatus("Opening Draft from Dashboard…");
  syncControls();
  try {
    const workspaceList = await requestJSON("/api/v1/workspaces", "GET", 200, undefined, signal);
    if (!current()) return;
    signal.throwIfAborted();
    workspaces = resourceList(workspaceList);
    fill(workspaceChoice, workspaces, "Select a Workspace");
    if (!workspaces.has(target.workspaceID)) {
      throw new DashboardDraftUnavailable("The linked Workspace is unavailable. Choose a Workspace or return to Dashboard.");
    }
    workspaceChoice.value = String(target.workspaceID);
    rememberChoices();

    const configurationList = await requestJSON(`/api/v1/workspaces/${target.workspaceID}/configurations`, "GET", 200, undefined, signal);
    if (!current()) return;
    signal.throwIfAborted();
    configurations = resourceList(configurationList, target.workspaceID);
    fill(configurationChoice, configurations, "Select a Configuration");
    if (!configurations.has(target.configurationID)) {
      throw new DashboardDraftUnavailable("The linked Configuration is unavailable. Choose a Configuration or return to Dashboard.");
    }
    configurationChoice.value = String(target.configurationID);
    rememberChoices();

    const versions = await readVersions(target, signal);
    if (!current()) return;
    signal.throwIfAborted();
    const selected = versions.get(target.versionID);
    if (selected?.state !== "Draft" || selected.createdAt !== target.createdAt) {
      applyDraftList(versions, target);
      throw new DashboardDraftUnavailable("The linked Draft is no longer available. Choose a Draft or return to Dashboard.");
    }
    openDraftEditor(versions, target, selected);
  } catch (error) {
    if (!current()) return;
    let copy;
    if (hasRequestCode(error, 404, "workspace_not_found")) {
      copy = "The linked Workspace is unavailable. Choose a Workspace or return to Dashboard.";
    } else if (missingConfiguration(error)) {
      copy = "The linked Configuration is unavailable. Choose a Configuration or return to Dashboard.";
    } else if (error instanceof RequestError && (error.status === 401 || error.status === 403)) {
      copy = message("Access to the linked Draft was denied (HTTP {0}). Check access and retry.", error.status);
      retryDashboardDraft = target;
    } else if (error instanceof DashboardDraftUnavailable) {
      copy = error.copy;
    } else {
      copy = error instanceof LocalError && !(error instanceof RequestError)
        ? "Could not verify the linked Draft. Retry opening it or return to Dashboard."
        : "Could not load the linked Draft. Retry opening it or return to Dashboard.";
      retryDashboardDraft = target;
    }
    draftStatus(copy);
  } finally {
    clearTimeout(timer);
    if (current()) {
      loading = false;
      syncControls();
    }
  }
}

function showCreatePublishRecovery(state) {
  const recovery = createPublishRecovery;
  show($("result-heading"), "Version after publication attempt");
  show(resultState, state);
  show(resultVersion, message("v{0} (#{1}) · Workspace #{2} · Configuration #{3}",
    recovery.number, recovery.versionID, recovery.workspaceID, recovery.configurationID));
  $("result-url-row").hidden = true;
  $("result-url-warning").hidden = true;
  checkVersionButton.hidden = false;
  show(openCreatedDraftButton, "Open recovered Draft");
  openCreatedDraftButton.hidden = !recovery.canOpen;
  result.hidden = false;
}

async function readRecoveryParents(target, signal) {
  const [workspaceList, configurationList] = await Promise.all([
    requestJSON("/api/v1/workspaces", "GET", 200, undefined, signal),
    requestJSON(`/api/v1/workspaces/${target.workspaceID}/configurations`, "GET", 200, undefined, signal),
  ]);
  const workspaceItems = resourceList(workspaceList);
  const configurationItems = resourceList(configurationList, target.workspaceID);
  if (!workspaceItems.has(target.workspaceID) || !configurationItems.has(target.configurationID)) {
    throw new LocalError("Unexpected version response or scope.");
  }
  return { workspaceItems, configurationItems };
}

async function checkSavedVersion(open = false) {
  const recovery = createPublishRecovery;
  if (!recovery || !locked || busy || loading || pendingConfirmation || createPublishRead ||
      (open && !recovery.canOpen)) return;

  const controller = new AbortController();
  const current = () => createPublishRecovery === recovery && createPublishRead === controller;
  createPublishRead = controller;
  const timer = setTimeout(() => controller.abort(), 10000);
  syncControls();
  setStatus("Checking saved version…");
  try {
    const parents = open ? await readRecoveryParents(recovery, controller.signal) : null;
    if (!current()) return;
    controller.signal.throwIfAborted();
    const versions = await readVersions(recovery, controller.signal);
    if (!current()) return;
    controller.signal.throwIfAborted();
    const candidate = versions.get(recovery.versionID);
    const exact = candidate?.number === recovery.number && candidate.createdAt === recovery.createdAt ? candidate : null;
    const state = exact?.state || "Unavailable";
    recovery.unavailable ||= state !== "Draft";
    recovery.canOpen = !recovery.unavailable;
    showCreatePublishRecovery(state);
    if (open && recovery.canOpen && !pendingConfirmation) {
      workspaces = parents.workspaceItems;
      configurations = parents.configurationItems;
      fill(workspaceChoice, workspaces, "Select a Workspace");
      fill(configurationChoice, configurations, "Select a Configuration");
      show($("list-status"), "");
      openDraftEditor(versions, recovery, exact);
      syncControls();
      draftChoice.focus();
      return;
    }
    setStatus(message(recovery.rejected
      ? "Publish was rejected. Current version state: {0}."
      : "Earlier publish outcome unknown. Current version state: {0}.", message(state)));
    if (open && !pendingConfirmation) statusOutput.focus();
  } catch (error) {
    if (!current()) return;
    recovery.canOpen = false;
    const unavailable = missingConfiguration(error);
    recovery.unavailable ||= unavailable;
    showCreatePublishRecovery(unavailable ? "Unavailable" : "Unknown");
    setStatus(unavailable ? "The saved version is unavailable."
      : "Could not check the saved version. Use Check saved version to try again.", "error");
    if (open && !pendingConfirmation) statusOutput.focus();
  } finally {
    clearTimeout(timer);
    controller.abort();
    if (current()) {
      createPublishRead = null;
      syncControls();
    }
  }
}

checkVersionButton.addEventListener("click", () => checkSavedVersion());

openCreatedDraftButton.addEventListener("click", async () => {
  if (createPublishRecovery) return checkSavedVersion(true);
  if (!createdDraft || !locked || busy || loading || pendingConfirmation) return;
  const target = createdDraft;
  busy = true;
  syncControls();
  setStatus("Opening created Draft…");
  try {
    const versions = await readVersions(target);
    const selected = versions.get(target.versionID);
    if (selected?.state !== "Draft" || selected.createdAt !== target.createdAt) {
      setStatus("The created version is no longer available as a Draft.", "error");
      return;
    }

    if (!workspaces.has(target.workspaceID) || !configurations.has(target.configurationID)) {
      const currentWorkspaces = resourceList(await requestJSON("/api/v1/workspaces", "GET", 200));
      const currentConfigurations = resourceList(await requestJSON(`/api/v1/workspaces/${target.workspaceID}/configurations`, "GET", 200), target.workspaceID);
      if (!currentWorkspaces.has(target.workspaceID) || !currentConfigurations.has(target.configurationID)) throw new LocalError("Unexpected configuration scope.");
      workspaces = currentWorkspaces;
      configurations = currentConfigurations;
      fill(workspaceChoice, workspaces, "Select a Workspace");
      fill(configurationChoice, configurations, "Select a Configuration");
    }
    openDraftEditor(versions, target, selected);
  } catch (_) {
    setStatus("Could not open the created Draft. Try opening it again.", "error");
  } finally {
    busy = false;
    syncControls();
    (locked ? statusOutput : draftChoice).focus();
  }
});

async function loadDrafts(versionID) {
  const discovering = versionID === undefined;
  const retrying = discovering && draftDiscoveryFailed;
  const target = openedDraft?.id === versionID ? openedDraft : null;
  invalidateLists();
  const generation = listGeneration;
  listController = new AbortController();
  const timer = setTimeout(() => generation === listGeneration && listController.abort(), 10000);
  loading = true; syncControls();
  if (!staleDraft) draftStatus("Loading Drafts…");
  try {
    const scope = editorScope();
    const versions = await readVersions(scope, listController.signal);
    if (generation !== listGeneration) return;
    const selected = versions.get(versionID);
    if (target) {
      if (!sameDraftSelection(target)) return;
      const unavailable = draftUnavailableReason(observedVersion(versions, target));
      if (unavailable) markDraftStale(target, unavailable);
      if (staleDraft) {
        showDraftChoices(versions, target);
        setStatus(staleDraft, "error");
        statusOutput.focus();
        return;
      }
    }
    if (versionID !== undefined && selected?.state !== "Draft") {
      throw new LocalError("Selected Draft is no longer available. Local edits are retained.");
    }
    applyDraftList(versions, scope, selected);
    if (retrying) {
      draftDiscoveryFailed = false;
      setStatus("Draft list loaded.");
    }
    if (selected) {
      clearResult();
      setStatus("Draft opened without creating or publishing a version.");
    }
  } catch (error) {
    if (generation !== listGeneration) return;
    restoreChoices();
    if (target && missingConfiguration(error) && markDraftStale(target, "unavailable")) {
      statusOutput.focus();
      return;
    }
    if (discovering) {
      draftDiscoveryFailed = true;
      draftStatus("Could not load the Draft list. Use Retry Draft list to try again.");
      setStatus(error instanceof RequestError ? error.copy : "Could not load the Draft list.", "error");
      return;
    }
    if (!staleDraft) draftStatus("Drafts unavailable or invalid. Local edits are retained. Reload to try again.");
    setStatus(error instanceof RequestError ? error.copy : "Could not open Drafts. Check the selection and reload.", "error");
  } finally {
    clearTimeout(timer);
    if (generation === listGeneration) {
      const restoreFocus = retrying && !draftDiscoveryFailed && document.activeElement === reloadDraftButton;
      loading = false;
      syncControls();
      if (restoreFocus) (draftChoice.disabled ? statusOutput : draftChoice).focus();
    }
  }
}
guardChoice(draftChoice, () => {
  try {
    const id = selectedID(draftChoice, drafts);
    if (draftChoice.value !== choices.draft) clearDashboardContext();
    return loadDrafts(id);
  } catch (error) { restoreChoices(); setStatus(error.copy, "error"); }
});
reloadDraftButton.addEventListener("click", async (event) => {
  if (busy || locked || loading || pendingConfirmation) return;
  if (publicationRecovery) {
    busy = true; syncControls();
    try { await refreshPublication(); }
    finally { busy = false; syncControls(); statusOutput.focus(); }
    return;
  }
  if (retryDashboardDraft) return loadDashboardDraft(retryDashboardDraft);
  if (draftDiscoveryFailed) return loadDrafts();
  if (!openedDraft) return;
  if (staleDraft) return loadDrafts(openedDraft.id);
  return requestAction(event.currentTarget, () => loadDrafts(openedDraft.id),
    "Discard local Draft edits and load the current stored values from Control Service?");
});
function readSecretReferences(inputs) {
  const values = {};
  for (const [key, input] of Object.entries(inputs)) {
    const value = input.value.trim();
    if (!/^[a-zA-Z0-9_.-]+(?:\/[a-zA-Z0-9_.-]+)*$/.test(value) || value.length > 255 || value.includes("-----BEGIN")) {
      setStatus("Enter a valid deployment reference in each field.", "error");
      input.focus();
      return null;
    }
    values[key] = value;
  }
  return values;
}

async function saveDraft() {
  if (!openedDraft || staleDraft || saveUnknown || !dirty()) return;
  const target = openedDraft;
  const section = editorSection;
  const secretSection = secretSections[section];
  let scope, body;
  try {
    scope = editorScope();
    if (selectedID(draftChoice, drafts) !== openedDraft.id || scope.workspaceID !== openedDraft.workspaceID || scope.configurationID !== openedDraft.configurationID) throw new LocalError("Draft selection changed. Reload before saving.");
    body = secretSection ? readSecretReferences(secretSection.inputs) :
      section === "timeouts" ? validateTimeoutFields() : validateListenerFields();
    if (!body) return;
  } catch (error) { setStatus(error.copy, "error"); return; }
  invalidateLists(); busy = true; syncControls(); setStatus(secretSection ? "Saving Draft references…" :
    section === "timeouts" ? "Saving Draft timeouts…" : "Saving Draft listener…");
  let rejectedInput, focusStatus = false;
  try {
    const suffix = secretSection?.path || (section === "timeouts" ? "/listener/timeouts" : "/listener");
    const payload = section === "tls" ? { enabled: true, minVersion: target.tlsMinVersion, ...body } :
      section === "api-key" ? { enabled: true, providers: [{ name: "key", type: "api-key", enabled: true, priority: 1,
        apiKey: { header: "X-API-Key", ...body } }] } : body;
    const response = await requestJSON(`${versionsPath(scope)}/${target.id}${suffix}`, "PUT", 200, payload);
    const saved = draftProjection(response, scope.configurationID);
    const savedSection = section === "listener" ? saved : saved[section];
    if (saved.id !== openedDraft.id || saved.number !== openedDraft.number || saved.state !== "Draft" ||
        Object.keys(body).some((key) => savedSection[key] !== body[key])) throw new LocalError("Unexpected saved section response.");
    // A section Save acknowledges only that section; unrelated baselines require an explicit fresh read.
    publishNeedsReload ||= (section !== "listener" && (saved.host !== target.host || saved.port !== target.port)) ||
      (section !== "timeouts" && timeoutFields.some(({ key }) => saved.timeouts[key] !== target.timeouts[key])) ||
      Object.keys(secretSections).some((key) => key !== section &&
        Object.keys(target[key]).some((field) => target[key][field] !== saved[key][field])) ||
      (section !== "tls" && saved.tlsMinVersion !== target.tlsMinVersion);
    openedDraft = { ...openedDraft, updatedAt: saved.updatedAt,
      ...(section === "listener" ? { host: saved.host, port: saved.port } : { [section]: saved[section] }) };
    drafts.set(saved.id, openedDraft); restoreEditorInputs();
    draftStatus(publishNeedsReload ? "The stored Draft changed. Reload Draft before publishing." : "Draft section saved. No unsaved changes.");
    setStatus(secretSection ? "References saved to the Draft." :
      section === "timeouts" ? "Timeouts saved to the existing Draft. It has not been published." : "Listener saved to the existing Draft. It has not been published.", "success");
  } catch (error) {
    const unavailable = rejectedDraft(error, "version_not_editable");
    if (unavailable && markDraftStale(target, unavailable)) {
      focusStatus = true;
      return;
    }
    saveUnknown = !(error instanceof RequestError) || error.status >= 500;
    draftStatus(saveUnknown ? "Save outcome unknown. Edits retained; use Reload Draft to reconcile before saving again." : "Save failed. Unsaved Draft changes are retained.");
    rejectedInput = showListenerRejection(error);
    setStatus(rejectedInput ? listenerErrorSummary :
      (error instanceof RequestError ? error.copy : "The save outcome is unknown."), "error");
  } finally {
    busy = false; restoreChoices(); syncControls();
    (focusStatus ? statusOutput : rejectedInput)?.focus();
  }
}
function sameDraftSelection(target) {
  return editing() && target === openedDraft && workspaceChoice.value === String(target.workspaceID) &&
    configurationChoice.value === String(target.configurationID) && draftChoice.value === String(target.id) &&
    workspaces.has(target.workspaceID) && configurations.has(target.configurationID) && drafts.has(target.id);
}

function hasRequestCode(error, status, code) {
  return error instanceof RequestError && error.status === status && error.code === code;
}

function missingConfiguration(error) {
  return hasRequestCode(error, 404, "configuration_not_found");
}

function rejectedDraft(error, lifecycleCode) {
  if (missingConfiguration(error) || hasRequestCode(error, 404, "version_not_found")) return "unavailable";
  return hasRequestCode(error, 409, lifecycleCode) ? "non-Draft" : null;
}

function observedVersion(versions, target) {
  const current = versions.get(target.id);
  return current?.number === target.number &&
    (!current.createdAt || !target.createdAt || current.createdAt === target.createdAt) ? current : null;
}

function draftUnavailableReason(current) {
  return !current ? "unavailable" : current.state === "Draft" ? null : "non-Draft";
}

function markDraftStale(target, reason) {
  if (!sameDraftSelection(target)) return false;
  staleDraft = reason === "non-Draft" ? "This version is no longer a Draft. Your edits are still in the form."
    : "This Draft is unavailable. Your edits are still in the form.";
  draftStatus(staleDraft);
  setStatus(staleDraft, "error");
  return true;
}

function canPublish(target) {
  return !!target?.updatedAt && target.state === "Draft" && !busy && !locked && !loading &&
    !staleDraft && !publicationRecovery && !publishNeedsReload && !saveUnknown && !dirty() && sameDraftSelection(target);
}

publishButton.addEventListener("click", (event) => {
  const target = openedDraft;
  if (pendingConfirmation || !canPublish(target)) return;
  const name = configurations.get(target.configurationID).name;
  return confirmAction(event.currentTarget, () => publishDraft(target), message(
    "Publish Draft v{0} (#{1}) in Configuration {2} (#{3})? Any current Published version will be archived.",
    target.number, target.id, name, target.configurationID), "Publish Draft?", "Publish Draft");
});

async function refreshPublication() {
  const { target, outcome } = publicationRecovery;
  let versions;
  try { versions = await readVersions(target); }
  catch (error) {
    if (!missingConfiguration(error)) {
      setStatus(outcome === "published" ? "Draft published. Version refresh failed. Use Refresh versions."
        : outcome === "unknown" ? "Publish outcome unknown. Use Refresh versions to check current server state."
          : "Draft unavailable. Version refresh failed. Use Refresh versions.", "error");
      return;
    }
    versions = new Map();
  }
  if (outcome !== "published" && !sameDraftSelection(target)) return;
  const observed = observedVersion(versions, target);
  if (outcome === "published") {
    applyDraftList(versions, target);
  } else if (observed?.state === "Draft") {
    if (!staleDraft) applyDraftList(versions, target, observed);
  } else {
    markDraftStale(target, draftUnavailableReason(observed));
  }
  if (outcome !== "published" && staleDraft) showDraftChoices(versions, target);
  publicationRecovery = null;
  if (outcome === "unknown") {
    setStatus(message("Earlier publish outcome unknown. Current version state: {0}.", message(observed?.state || "Unavailable")));
  } else if (outcome === "published") {
    show(resultState, observed?.state || "Unavailable");
    setStatus(observed?.state === "Published" ? "Configuration version published. Published does not mean Running."
      : message("Draft published. Current version state: {0}. Published does not mean Running.", message(observed?.state || "Unavailable")), "success");
  } else {
    setStatus(staleDraft, "error");
  }
}

async function publishDraft(target) {
  if (!canPublish(target)) return;
  busy = true; syncControls(); setStatus("Checking stored Draft…");
  try {
    let versions;
    try { versions = await readVersions(target); }
    catch (error) {
      if (!missingConfiguration(error) || !markDraftStale(target, "unavailable")) {
        setStatus("Could not check the stored Draft. Try Publish Draft again.", "error");
      }
      return;
    }
    if (!sameDraftSelection(target) || dirty() || saveUnknown) {
      setStatus("Draft selection or edits changed. Check the Draft before publishing.", "error");
      return;
    }
    const current = observedVersion(versions, target);
    if (current?.state !== "Draft") {
      markDraftStale(target, draftUnavailableReason(current));
      showDraftChoices(versions, target);
      return;
    }
    if (current.updatedAt !== target.updatedAt || current.host !== target.host || current.port !== target.port ||
        timeoutFields.some(({ key }) => current.timeouts[key] !== target.timeouts[key])) {
      publishNeedsReload = true;
      draftStatus("The stored Draft changed. Reload Draft before publishing.");
      setStatus("The stored Draft changed. Reload Draft before publishing.", "error");
      return;
    }
    clearResult();
    setStatus("Publishing draft…");
    try {
      const published = await requestJSON(`${versionsPath(target)}/${target.id}/publish`, "POST", 200, {});
      versionResponse(published, target.configurationID, "Published", target.id);
      if (published.number !== target.number) throw new LocalError("Unexpected version response or scope.");
      show($("result-heading"), "Version after publication");
      show(resultState, "Published");
      resultVersion.textContent = String(target.number);
      $("result-url-row").hidden = true;
      $("result-url-warning").hidden = true;
      result.hidden = false;
      openedDraft = null;
      publicationRecovery = { target, outcome: "published" };
    } catch (error) {
      if (error instanceof RequestError && error.status === 400) {
        setStatus("Control Service rejected publication. Check the stored Draft.", "error");
        return;
      }
      const unavailable = rejectedDraft(error, "version_not_publishable");
      if (unavailable && markDraftStale(target, unavailable)) {
        publicationRecovery = { target, outcome: "unavailable" };
      } else {
        publicationRecovery = { target, outcome: "unknown" };
        setStatus("Publish outcome unknown. Use Refresh versions to check current server state.", "error");
        return;
      }
    }
    await refreshPublication();
  } finally {
    busy = false; restoreChoices(); syncControls(); statusOutput.focus();
  }
}

form.addEventListener("reset", (event) => {
  event.preventDefault();
  return requestAction(document.activeElement || mode, updateMode);
});
form.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (pendingConfirmation || busy || locked || loading || publicationRecovery) return;
  if (editing()) return saveDraft();
  clearResult();
  let names, listener;
  if (mode.value === "new-workspace" || mode.value === "new-configuration") {
    const validation = validateNames();
    if (event.submitter !== draftOnlyButton) listener = validateListenerFields(!validation.firstInvalid);
    if (validation.firstInvalid) { validation.firstInvalid.focus(); return; }
    if (!listener && event.submitter !== draftOnlyButton) return;
    names = validation.names;
  }
  let values;
  try {
    const draftOnly = event.submitter === draftOnlyButton;
    values = { ...inputValues(names, draftOnly ? {} : listener), draftOnly };
  }
  catch (error) { setStatus(error.copy, "error"); return; }
  invalidateLists(); busy = true; syncControls();
  let success = false;
  try { await runFlow(values); success = true; }
  catch (error) {
    if (createPublishRecovery) {
      showCreatePublishRecovery("Unknown");
      setStatus(createPublishRecovery.rejected ? "Publish was rejected. Use Check saved version."
        : "Publish outcome unknown. Use Check saved version.", "error");
      return;
    }
    clearResult();
    showListenerRejection(error);
    const reason = error instanceof RequestError ? error.copy : "The request outcome is unknown.";
    setStatus(error instanceof RequestError && error.partialCreation
      ? message("{0} The Listener update was rejected. Studio did not publish the Draft. Inspect Dashboard before another attempt.", error.partialCreation)
      : message("{0} Inspect Dashboard before another attempt; resources from earlier steps may already be saved.", message(reason)), "error");
  } finally {
    busy = false; locked = true; syncControls();
    show(startAnotherButton, createPublishRecovery ? "Leave recovery"
      : success ? "Start another action" : "I checked Dashboard — start another action");
    startAnotherButton.hidden = false;
    if (!success) statusOutput.focus();
    else if (createdDraft) openCreatedDraftButton.focus();
  }
});
startAnotherButton.addEventListener("click", (event) => {
  if (!locked || pendingConfirmation || busy) return;
  if (createPublishRecovery) {
    return confirmAction(event.currentTarget, () => {
      locked = false;
      startAnotherButton.hidden = true;
      const updated = updateMode();
      mode.focus();
      return updated;
    }, "Leave recovery for this version? Starting a new create action can create another Draft.",
    "Leave recovery?", "Leave recovery", false, true);
  }
  return requestAction(event.currentTarget, () => {
    locked = false; startAnotherButton.hidden = true;
    return updateMode();
  }, "Discard local Draft edits?", true);
});
if (typeof UWPOperator !== "undefined") UWPOperator.onResume(async () => {
  if (publicationRecovery) return refreshPublication();
  if (createPublishRecovery) return checkSavedVersion();
  if (!openedDraft) return;
  const target = openedDraft;
  const versions = await readVersions(target);
  if (!sameDraftSelection(target)) return;
  const current = observedVersion(versions, target);
  const reason = draftUnavailableReason(current);
  if (reason) markDraftStale(target, reason);
  else if (target.updatedAt !== current.updatedAt) {
    staleDraft = "The stored Draft changed after sign-in. Reload Draft before editing or publishing.";
    draftStatus(staleDraft);
  }
  syncControls();
});
const startupParams = new URL(window.location.href).searchParams;
if (dashboardContextKeys.some((key) => startupParams.has(key))) {
  mode.value = "existing-draft";
  showModeFields();
  rememberChoices();
  syncControls();
  const target = dashboardDraftTarget(startupParams);
  if (target) loadDashboardDraft(target);
  else draftStatus("Invalid Draft link. Reload lists to choose a Draft or return to Dashboard.");
} else {
  updateMode();
}
