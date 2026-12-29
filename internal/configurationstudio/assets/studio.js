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
const messageHandlersFields = $("message-handlers-fields");
const messageHandlersStatus = $("message-handlers-status");
const messageHandlersDetails = $("message-handlers-details");
const handlerAddSlot = $("message-handler-add-slot");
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
let messageHandlersRead = null;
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
  if (editorSection === "message-handlers") return handlersDirty();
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
  syncControls();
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
window.addEventListener("pagehide", () => {
  finishConfirmation(false);
  if (sourcePreviewMode) closeRetainedSourcePreview();
});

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
    syncControls();
    try { confirmation.showModal(); }
    catch (error) { pendingConfirmation = null; syncControls(); reject(error); }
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
  clearMessageHandlers();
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
  clearMessageHandlers();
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
  const handlersDraft = messageHandlersDraft();
  if (messageHandlersRead && messageHandlersRead.target !== handlersDraft) clearMessageHandlers();
  messageHandlersFields.hidden = loading || !handlersDraft;
  handlerAddSlot.hidden = messageHandlersFields.hidden || !handlerAddSlot.firstChild;
  for (const input of messageHandlersRead?.inputs || []) input.disabled = busy || locked || loading || !!publicationRecovery || !!input.forceDisabled || (!!input.bindingSelect && !!pendingConfirmation) || (!!input.handlerAction && (!!pendingConfirmation || saveUnknown));
  for (const { input } of timeoutFields) input.disabled ||= !editing() || !openedDraft || loading;
  if (editing()) {
    show(submitButton, { timeouts: "Save timeouts", tls: "Save TLS", "api-key": "Save API-key provider",
      "message-handlers": "Save HTTP message handlers" }[editorSection] || "Save listener");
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
  const handlersRead = messageHandlersRead;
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
      if (response.status === 401 && !options.signal.aborted) failMessageHandlersRead(handlersRead);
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
function messageHandlersDraft() {
  return editorSection === "message-handlers" && !staleDraft && openedDraft?.state === "Draft" &&
    publicationRecovery?.target !== openedDraft && sameDraftSelection(openedDraft) ? openedDraft : null;
}

function clearMessageHandlers() {
  if (!messageHandlersRead) return;
  const { controller, timer } = messageHandlersRead;
  messageHandlersRead = null;
  messageHandlersDetails.replaceChildren();
  handlerAddSlot.replaceChildren();
  handlerAddSlot.hidden = true;
  show(messageHandlersStatus, "");
  clearTimeout(timer);
  controller.abort();
}

function failMessageHandlersRead(read) {
  if (!read || read !== messageHandlersRead || read.target !== messageHandlersDraft()) return;
  if (busy || read.rendered) return;
  messageHandlersDetails.replaceChildren();
  handlerAddSlot.replaceChildren();
  handlerAddSlot.hidden = true;
  show(messageHandlersStatus, "Could not load HTTP message handlers. Reload Draft to retry.");
  clearTimeout(read.timer);
  read.controller.abort();
}

function appendMessageHandlerDetail(list, label, value) {
  if (value === undefined) return;
  const term = document.createElement("dt");
  const detail = document.createElement("dd");
  show(term, label);
  detail.textContent = String(value);
  list.append(term);
  list.append(detail);
}

const handlerMediaTypes = ["", "application/json", "text/plain; charset=utf-8", "application/octet-stream"];

function messageHandlersEditable() {
  const target = messageHandlersDraft();
  const read = messageHandlersRead;
  return target && read?.rendered && read.target === target && read.working ? read : null;
}

function handlerSnapshot(pair) {
  return (pair?.handlers || []).map((handler) => {
    const http = handler.httpRequestReply || {};
    const mode = http.auth?.mode ?? "none";
    return {
      url: http.url ?? "",
      method: http.method === "POST" ? "POST" : http.method === "GET" ? "GET" : "",
      timeoutMs: String(http.timeoutMs ?? ""),
      accept: http.accept ?? "",
      contentType: http.method === "POST" ? (http.contentType ?? "") : "",
      mode,
      secretRef: mode === "basic" ? (http.auth?.secretRef ?? "") : "",
      query: http.method === "GET" ? (http.query || []).map((item) => [item.name, item.value]) : [],
    };
  });
}

function handlersDirty() {
  const read = messageHandlersEditable();
  if (!read) return false;
  const ids = (pair) => (pair?.handlers || []).map((handler) => handler.id);
  if (JSON.stringify(ids(read.working)) !== JSON.stringify(ids(read.baseline))) return true;
  if (JSON.stringify(handlerSnapshot(read.working)) !== JSON.stringify(handlerSnapshot(read.baseline))) return true;
  return JSON.stringify(read.working.routing ?? null) !== JSON.stringify(read.baseline.routing ?? null);
}

function validHandlerURL(value) {
  try {
    const endpoint = new URL(value);
    return endpoint.protocol === "https:" && !endpoint.username && !endpoint.password && !endpoint.search && !endpoint.hash;
  } catch (_) { return false; }
}

function validHandlerMedia(value) { return handlerMediaTypes.includes(value); }

function validHandlerRef(value) {
  return typeof value === "string" && value.length <= 255 && /^[a-zA-Z0-9_.-]+(?:\/[a-zA-Z0-9_.-]+)*$/.test(value) && !value.includes("-----BEGIN");
}

function utf8ByteLength(value) {
  let encoded;
  try { encoded = encodeURIComponent(value); }
  catch (_) { return -1; }
  let bytes = 0;
  for (let index = 0; index < encoded.length; index++) {
    if (encoded[index] === "%") { bytes += 1; index += 2; }
    else bytes += 1;
  }
  return bytes;
}

function handlerQueryNameOK(name) {
  return typeof name === "string" && /^[A-Za-z][A-Za-z0-9._-]{0,63}$/.test(name);
}

function handlerQueryValueOK(value) {
  if (typeof value !== "string") return false;
  for (let index = 0; index < value.length; index++) {
    const code = value.charCodeAt(index);
    if (code <= 0x1f || (code >= 0x7f && code <= 0x9f)) return false;
  }
  const bytes = utf8ByteLength(value);
  return bytes >= 0 && bytes <= 256;
}

function markHandlerQuery(query, fields, mark) {
  if (!Array.isArray(query) || query.length > 8) mark(fields.query?.[0]?.name);
  const seen = new Set();
  (Array.isArray(query) ? query : []).forEach((item, queryIndex) => {
    const name = item?.name;
    if (!handlerQueryNameOK(name) || seen.has(name)) mark(fields.query?.[queryIndex]?.name);
    else seen.add(name);
    if (!handlerQueryValueOK(item?.value)) mark(fields.query?.[queryIndex]?.value);
  });
}

function bindHandlerField(read, input, apply) {
  const generation = read.generation;
  const update = () => {
    if (messageHandlersRead !== read || read.generation !== generation || busy || input.disabled) return;
    apply(input.value);
    updateDirty();
  };
  input.addEventListener("input", update);
  input.addEventListener("change", update);
  read.inputs.push(input);
}

function handlerLabeled(label, control) {
  const wrap = document.createElement("div");
  const lab = document.createElement("label");
  show(lab, label);
  wrap.append(lab, control);
  return wrap;
}

function handlerTextInput(read, label, value, apply) {
  const input = document.createElement("input");
  input.type = "text";
  input.value = value ?? "";
  input.autocomplete = "off";
  input.spellcheck = false;
  bindHandlerField(read, input, apply);
  return { input, wrap: handlerLabeled(label, input) };
}

function handlerSelect(read, label, value, options, apply) {
  const select = document.createElement("select");
  for (const option of options) {
    const node = document.createElement("option");
    node.value = option.value;
    show(node, option.label);
    select.append(node);
  }
  select.value = value;
  bindHandlerField(read, select, apply);
  return { input: select, wrap: handlerLabeled(label, select) };
}

function normalizedNewHandler(workingHandler, fields, mark) {
  const source = workingHandler.httpRequestReply || {};
  const method = source.method === "POST" ? "POST" : source.method === "GET" ? "GET" : "";
  const http = {};
  if (!validHandlerURL(source.url)) mark(fields.url);
  http.url = source.url;
  if (!method) mark(fields.url);
  else http.method = method;
  const timeoutText = String(source.timeoutMs ?? "").trim();
  const timeout = Number(timeoutText);
  if (!/^(?:0|[1-9]\d*)$/.test(timeoutText) || timeout < 100 || timeout > 10000) mark(fields.timeout);
  else http.timeoutMs = timeout;
  if (!validHandlerMedia(source.accept ?? "")) mark(fields.accept);
  else if (source.accept) http.accept = source.accept;
  if (method === "POST") {
    if (!validHandlerMedia(source.contentType ?? "")) mark(fields.contentType);
    else if (source.contentType) http.contentType = source.contentType;
  }
  const mode = source.auth?.mode ?? "none";
  if (mode === "basic") {
    const secretRef = source.auth?.secretRef ?? "";
    if (!validHandlerRef(secretRef)) mark(fields.secret);
    http.auth = { mode: "basic", secretRef };
  } else if (mode !== "none") mark(fields.auth);
  if (method === "GET" && Array.isArray(source.query) && source.query.length) {
    http.query = JSON.parse(JSON.stringify(source.query));
    markHandlerQuery(http.query, fields, mark);
  }
  return { id: workingHandler.id, type: "http-request-reply", httpRequestReply: http };
}

function handlerPayload(read, requireBindings = true) {
  const copy = JSON.parse(JSON.stringify(read.baseline));
  const working = read.working;
  let invalid = null;
  let rejected = false;
  const mark = (input) => { rejected = true; if (!invalid && input) invalid = input; };
  read.unbound = false;
  const baselineByID = new Map();
  handlerSnapshot(read.baseline).forEach((snap, index) => {
    const handler = read.baseline.handlers[index];
    baselineByID.set(handler.id, { handler, snap });
  });
  copy.handlers = (working.handlers || []).map((workingHandler, index) => {
    const found = baselineByID.get(workingHandler.id);
    const fields = read.fields[index] || {};
    if (!found || read.addedIDs?.has(workingHandler.id)) return normalizedNewHandler(workingHandler, fields, mark);
    const handler = JSON.parse(JSON.stringify(found.handler));
    const before = found.snap;
    const after = handlerSnapshot({ handlers: [workingHandler] })[0];
    if (!before || !after || JSON.stringify(before) === JSON.stringify(after)) return handler;
    const source = workingHandler.httpRequestReply || {};
    const http = handler.httpRequestReply;
    if (before.url !== after.url) {
      if (!validHandlerURL(source.url)) mark(fields.url);
      http.url = source.url;
    }
    if (before.timeoutMs !== after.timeoutMs) {
      const timeoutText = String(source.timeoutMs ?? "").trim();
      const timeout = Number(timeoutText);
      if (!/^(?:0|[1-9]\d*)$/.test(timeoutText) || timeout < 100 || timeout > 10000) mark(fields.timeout);
      else http.timeoutMs = timeout;
    }
    if (before.accept !== after.accept) {
      if (!validHandlerMedia(source.accept ?? "")) mark(fields.accept);
      if (!source.accept) delete http.accept;
      else http.accept = source.accept;
    }
    if (before.method !== after.method) {
      const method = source.method === "POST" ? "POST" : source.method === "GET" ? "GET" : "";
      if (!method) mark(fields.method || fields.url);
      else http.method = method;
      if (method === "POST") {
        if (Array.isArray(source.query) && source.query.length) mark(fields.query?.[0]?.name || fields.method || fields.url);
        else delete http.query;
      } else if (method === "GET") {
        if (source.contentType) mark(fields.contentType || fields.method || fields.url);
        else delete http.contentType;
      }
    }
    if (before.contentType !== after.contentType) {
      if (http.method === "POST") {
        if (!validHandlerMedia(source.contentType ?? "")) mark(fields.contentType);
        if (!source.contentType) delete http.contentType;
        else http.contentType = source.contentType;
      } else if (source.contentType) mark(fields.contentType || fields.method || fields.url);
      else delete http.contentType;
    }
    if (before.mode !== after.mode || before.secretRef !== after.secretRef) {
      const mode = source.auth?.mode ?? "none";
      if (mode === "basic") {
        const secretRef = source.auth?.secretRef ?? "";
        if (!validHandlerRef(secretRef)) mark(fields.secret);
        http.auth = { mode, secretRef };
      } else if (mode === "none") delete http.auth;
      else mark(fields.auth);
    }
    if (JSON.stringify(before.query) !== JSON.stringify(after.query) && http.method === "GET") {
      const query = JSON.parse(JSON.stringify(source.query || []));
      if (query.length) {
        http.query = query;
        markHandlerQuery(query, fields, mark);
      } else delete http.query;
    }
    return handler;
  });
  copy.routing = working.routing == null ? null : JSON.parse(JSON.stringify(working.routing));
  read.invalid = invalid;
  if (rejected || copy.handlers.some((handler) => !handler)) return null;
  const pair = UWPMessageHandlers.clonePair(copy);
  if (requireBindings && !UWPMessageHandlers.bindingsComplete(pair)) {
    read.unbound = true;
    return null;
  }
  return pair;
}

function handlerBindingOptions(handlers) {
  return [
    ...(handlers || []).filter((handler) => typeof handler.id === "string").map((handler) => ({ value: handler.id })),
    { value: "legacy", translate: true, label: "Built-in legacy handler" },
  ];
}

function bindingControl(read, generation, label, routeID, value, options, includeBlank, mutate) {
  const select = document.createElement("select");
  select.bindingSelect = true;
  select.setAttribute("data-binding-select", routeID ? "route" : "default");
  if (routeID) select.setAttribute("data-route-id", routeID);
  if (includeBlank) {
    const blank = document.createElement("option");
    blank.value = "";
    blank.disabled = true;
    show(blank, "Select default message handler");
    select.append(blank);
  }
  for (const option of options) {
    const node = document.createElement("option");
    node.value = option.value;
    if (option.translate) show(node, option.label);
    else node.textContent = option.value;
    select.append(node);
  }
  if (value !== "" && ![...select.children].some((node) => node.value === value)) {
    const extra = document.createElement("option");
    extra.value = value;
    extra.textContent = value;
    select.append(extra);
  }
  select.value = value;
  const previous = value;
  select.addEventListener("change", () => {
    if (messageHandlersRead !== read || read.generation !== generation || busy || locked || loading || publicationRecovery || pendingConfirmation || select.disabled) {
      select.value = previous;
      return;
    }
    const chosen = select.value;
    if (chosen === "" || chosen === previous) {
      select.value = previous;
      return;
    }
    let normalized = null;
    try { normalized = handlerPayload(read, false); }
    catch (_) { normalized = null; }
    if (messageHandlersRead !== read || read.generation !== generation) return;
    if (!normalized) {
      select.value = previous;
      setStatus("Check the HTTP message handler fields.", "error");
      if (read.invalid && typeof read.invalid.focus === "function") read.invalid.focus();
      return;
    }
    let next;
    try { next = mutate(normalized, chosen); }
    catch (_) {
      select.value = previous;
      setStatus("Could not update HTTP message handler bindings.", "error");
      return;
    }
    if (messageHandlersRead !== read || read.generation !== generation) return;
    read.working = JSON.parse(JSON.stringify(next));
    renderMessageHandlers(read);
    updateDirty();
  });
  read.inputs.push(select);
  const wrap = document.createElement("div");
  const lab = document.createElement("label");
  const caption = document.createElement("span");
  show(caption, label);
  lab.append(caption);
  if (routeID) {
    const idNode = document.createElement("span");
    idNode.textContent = routeID;
    idNode.setAttribute("data-route-id", routeID);
    lab.append(idNode);
  }
  wrap.append(lab, select);
  return wrap;
}

function appendHandlerBindings(read, blocks, handlers, routing) {
  const generation = read.generation;
  const options = handlerBindingOptions(handlers);
  const routes = routing && Array.isArray(routing.routes) ? routing.routes : [];
  for (const route of routes) {
    if (!route || route.enabled !== true || typeof route.id !== "string") continue;
    blocks.push(bindingControl(read, generation, "Enabled route handler", route.id, String(route.handlerRef ?? ""), options, false,
      (pair, chosen) => UWPMessageHandlers.rebindEnabledRoute(pair, route.id, chosen)));
  }
  const hasDefault = !!routing && Object.prototype.hasOwnProperty.call(routing, "defaultHandlerRef");
  const currentDefault = hasDefault ? String(routing.defaultHandlerRef ?? "") : "";
  blocks.push(bindingControl(read, generation, "Default message handler", "", currentDefault, options, !hasDefault || currentDefault === "",
    (pair, chosen) => UWPMessageHandlers.bindDefaultHandler(pair, chosen)));
}

function structuralHandlersReady(read) {
  return messageHandlersRead === read && !!messageHandlersEditable() && !busy && !locked && !loading &&
    !publicationRecovery && !pendingConfirmation && !saveUnknown && !staleDraft;
}

function rememberHandlerPair(read, generation, next) {
  if (messageHandlersRead !== read || read.generation !== generation) return;
  read.working = JSON.parse(JSON.stringify(next));
  renderMessageHandlers(read);
  updateDirty();
  setStatus("Ready.");
}

function rejectHandlerStructure(read) {
  setStatus("Check the HTTP message handler fields.", "error");
  if (read.invalid && typeof read.invalid.focus === "function") read.invalid.focus();
}

function appendHandlerDelete(read, block, handlerID) {
  const generation = read.generation;
  const button = document.createElement("button");
  button.type = "button";
  button.handlerAction = true;
  button.setAttribute("type", "button");
  button.setAttribute("data-handler-delete", handlerID);
  show(button, "Delete HTTP message handler");
  button.addEventListener("click", () => {
    if (messageHandlersRead !== read || read.generation !== generation || !structuralHandlersReady(read)) return;
    let normalized = null;
    try { normalized = handlerPayload(read, false); }
    catch (_) { normalized = null; }
    if (messageHandlersRead !== read || read.generation !== generation) return;
    if (!normalized) return rejectHandlerStructure(read);
    let next;
    try { next = UWPMessageHandlers.removeHandler(normalized, handlerID); }
    catch (_) {
      setStatus("Choose another HTTP message handler or the built-in legacy handler before deleting this handler.", "error");
      return;
    }
    read.addedIDs?.delete(handlerID);
    rememberHandlerPair(read, generation, next);
  });
  read.inputs.push(button);
  block.append(button);
}

function appendHandlerComposer(read, blocks) {
  const generation = read.generation;
  const idInput = document.createElement("input");
  idInput.type = "text";
  idInput.autocomplete = "off";
  idInput.spellcheck = false;
  idInput.handlerAction = true;
  idInput.setAttribute("data-handler-add", "id");
  const urlInput = document.createElement("input");
  urlInput.type = "text";
  urlInput.autocomplete = "off";
  urlInput.spellcheck = false;
  urlInput.handlerAction = true;
  urlInput.setAttribute("data-handler-add", "url");
  const method = document.createElement("select");
  method.handlerAction = true;
  method.setAttribute("data-handler-add", "method");
  for (const value of ["GET", "POST"]) {
    const option = document.createElement("option");
    option.value = value;
    option.textContent = value;
    method.append(option);
  }
  method.value = "GET";
  const button = document.createElement("button");
  button.type = "button";
  button.handlerAction = true;
  button.setAttribute("type", "button");
  button.setAttribute("data-handler-add", "add");
  show(button, "Add HTTP message handler");
  button.addEventListener("click", () => {
    if (messageHandlersRead !== read || read.generation !== generation || !structuralHandlersReady(read)) return;
    let normalized = null;
    try { normalized = handlerPayload(read, false); }
    catch (_) { normalized = null; }
    if (messageHandlersRead !== read || read.generation !== generation) return;
    if (!normalized) return rejectHandlerStructure(read);
    const id = idInput.value;
    const endpoint = urlInput.value;
    const httpMethod = method.value;
    const identityOK = id !== "legacy" && /^[A-Za-z][A-Za-z0-9._-]{0,127}$/.test(id);
    if (!identityOK || normalized.handlers.some((handler) => handler.id === id) ||
        (httpMethod !== "GET" && httpMethod !== "POST") || !validHandlerURL(endpoint)) {
      setStatus("Check the HTTP message handler fields.", "error");
      (identityOK && (httpMethod === "GET" || httpMethod === "POST") ? urlInput : idInput).focus();
      return;
    }
    let next;
    try {
      next = UWPMessageHandlers.appendHandler(normalized, {
        id, type: "http-request-reply", httpRequestReply: { url: endpoint, method: httpMethod, timeoutMs: 3000 },
      });
    } catch (_) {
      setStatus("Could not add the HTTP message handler.", "error");
      return;
    }
    (read.addedIDs ||= new Set()).add(id);
    rememberHandlerPair(read, generation, next);
  });
  read.inputs.push(idInput, urlInput, method, button);
  blocks.push(
    handlerLabeled("HTTP handler ID", idInput),
    handlerLabeled("HTTPS endpoint", urlInput),
    handlerLabeled("HTTP method", method),
  );
  handlerAddSlot.replaceChildren(button);
  handlerAddSlot.hidden = messageHandlersFields.hidden;
}

function appendHandlerQueryRemove(read, block, handlerID, queryIndex) {
  const generation = read.generation;
  const button = document.createElement("button");
  button.type = "button";
  button.handlerAction = true;
  button.setAttribute("type", "button");
  button.setAttribute("data-query-remove", handlerID);
  button.setAttribute("data-query-index", String(queryIndex));
  show(button, "Remove query parameter");
  button.addEventListener("click", () => {
    if (messageHandlersRead !== read || read.generation !== generation || !structuralHandlersReady(read)) return;
    let normalized = null;
    try { normalized = handlerPayload(read, false); }
    catch (_) { normalized = null; }
    if (messageHandlersRead !== read || read.generation !== generation) return;
    if (!normalized) return rejectHandlerStructure(read);
    const next = JSON.parse(JSON.stringify(normalized));
    const handler = (next.handlers || []).find((item) => item.id === handlerID);
    const query = handler?.httpRequestReply?.query;
    if (!handler || handler.httpRequestReply.method !== "GET" || !Array.isArray(query) || queryIndex >= query.length) return;
    query.splice(queryIndex, 1);
    if (!query.length) delete handler.httpRequestReply.query;
    rememberHandlerPair(read, generation, next);
  });
  read.inputs.push(button);
  block.append(button);
}

function appendHandlerQueryComposer(read, block, handlerID, actions) {
  const generation = read.generation;
  const nameInput = document.createElement("input");
  nameInput.type = "text";
  nameInput.autocomplete = "off";
  nameInput.spellcheck = false;
  nameInput.handlerAction = true;
  nameInput.setAttribute("data-query-add", "name");
  nameInput.setAttribute("data-query-handler", handlerID);
  const valueInput = document.createElement("input");
  valueInput.type = "text";
  valueInput.autocomplete = "off";
  valueInput.spellcheck = false;
  valueInput.handlerAction = true;
  valueInput.setAttribute("data-query-add", "value");
  valueInput.setAttribute("data-query-handler", handlerID);
  const button = document.createElement("button");
  button.type = "button";
  button.handlerAction = true;
  button.setAttribute("type", "button");
  button.setAttribute("data-query-add", "add");
  button.setAttribute("data-query-handler", handlerID);
  show(button, "Add query parameter");
  button.addEventListener("click", () => {
    if (messageHandlersRead !== read || read.generation !== generation || !structuralHandlersReady(read)) return;
    let normalized = null;
    try { normalized = handlerPayload(read, false); }
    catch (_) { normalized = null; }
    if (messageHandlersRead !== read || read.generation !== generation) return;
    if (!normalized) return rejectHandlerStructure(read);
    const name = nameInput.value;
    const queryValue = valueInput.value;
    if (!handlerQueryNameOK(name) || !handlerQueryValueOK(queryValue)) {
      setStatus("Check the HTTP message handler fields.", "error");
      (handlerQueryNameOK(name) ? valueInput : nameInput).focus();
      return;
    }
    const next = JSON.parse(JSON.stringify(normalized));
    const handler = (next.handlers || []).find((item) => item.id === handlerID);
    if (!handler || handler.httpRequestReply?.method !== "GET") return;
    const query = Array.isArray(handler.httpRequestReply.query) ? handler.httpRequestReply.query : [];
    if (query.length >= 8 || query.some((item) => item.name === name)) {
      setStatus("Check the HTTP message handler fields.", "error");
      nameInput.focus();
      return;
    }
    handler.httpRequestReply.query = query.concat([{ name, value: queryValue }]);
    rememberHandlerPair(read, generation, next);
  });
  read.inputs.push(nameInput, valueInput, button);
  block.append(handlerLabeled("Fixed query name", nameInput), handlerLabeled("Fixed query value", valueInput));
  actions.append(button);
}

function appendHandlerMethod(read, block, handler, fields) {
  const generation = read.generation;
  const select = document.createElement("select");
  select.handlerAction = true;
  select.setAttribute("data-handler-method", handler.id);
  for (const value of ["GET", "POST"]) {
    const option = document.createElement("option");
    option.value = value;
    option.textContent = value;
    select.append(option);
  }
  const current = handler.httpRequestReply.method;
  select.value = current;
  select.addEventListener("change", () => {
    if (messageHandlersRead !== read || read.generation !== generation || messageHandlersDraft() !== read.target || !structuralHandlersReady(read)) {
      select.value = current;
      return;
    }
    const chosen = select.value;
    if (chosen === current) return;
    if (chosen !== "GET" && chosen !== "POST") {
      select.value = current;
      setStatus("Check the HTTP message handler fields.", "error");
      return;
    }
    let normalized = null;
    try { normalized = handlerPayload(read, false); }
    catch (_) { normalized = null; }
    if (messageHandlersRead !== read || read.generation !== generation) return;
    if (!normalized) {
      select.value = current;
      return rejectHandlerStructure(read);
    }
    const next = JSON.parse(JSON.stringify(normalized));
    const target = (next.handlers || []).find((item) => item.id === handler.id);
    const replySettings = target?.httpRequestReply;
    if (!target || target.type !== "http-request-reply" || !replySettings || (replySettings.method !== "GET" && replySettings.method !== "POST")) {
      select.value = current;
      return rejectHandlerStructure(read);
    }
    if (replySettings.method === chosen) {
      select.value = chosen;
      return;
    }
    if (chosen === "POST" && Array.isArray(replySettings.query) && replySettings.query.length) {
      select.value = current;
      setStatus("Remove all query parameters before switching this handler to POST.", "error");
      return;
    }
    if (chosen === "GET" && replySettings.contentType) {
      select.value = current;
      setStatus("Clear HTTP Content-Type before switching this handler to GET.", "error");
      return;
    }
    replySettings.method = chosen;
    if (chosen === "POST") delete replySettings.query;
    else delete replySettings.contentType;
    rememberHandlerPair(read, generation, next);
  });
  read.inputs.push(select);
  fields.method = select;
  block.append(handlerLabeled("HTTP method", select));
}

function renderMessageHandlers(read) {
  read.generation = (read.generation || 0) + 1;
  read.inputs = [];
  read.fields = [];
  const { handlers, routing } = read.working;
  const blocks = handlers.map((handler, index) => {
    const http = handler.httpRequestReply;
    if (!http || !validHandlerURL(http.url) || !["GET", "POST"].includes(http.method) || http.auth && !["none", "basic"].includes(http.auth.mode)) throw new Error("Invalid HTTP handler.");
    const block = document.createElement("div");
    block.className = "http-handler-card";
    const list = document.createElement("dl");
    list.className = "http-handler-meta";
    appendMessageHandlerDetail(list, "HTTP handler ID", handler.id);
    appendMessageHandlerDetail(list, "HTTP handler type", handler.type);
    block.append(list);
    const fields = { query: [] };
    appendHandlerMethod(read, block, handler, fields);
    const url = handlerTextInput(read, "HTTPS endpoint", http.url, (value) => { http.url = value; });
    const timeout = handlerTextInput(read, "HTTP timeout (ms)", String(http.timeoutMs ?? ""), (value) => { http.timeoutMs = value; });
    const accept = handlerSelect(read, "HTTP Accept", http.accept ?? "", handlerMediaTypes.map((value) => ({ value, label: value || "HTTP Accept" })), (value) => { http.accept = value; });
    fields.url = url.input; fields.timeout = timeout.input; fields.accept = accept.input;
    block.append(url.wrap, timeout.wrap, accept.wrap);
    if (http.method === "POST") {
      const contentType = handlerSelect(read, "HTTP Content-Type", http.contentType ?? "", handlerMediaTypes.map((value) => ({ value, label: value || "HTTP Content-Type" })), (value) => { http.contentType = value; });
      fields.contentType = contentType.input;
      block.append(contentType.wrap);
    }
    const mode = http.auth?.mode ?? "none";
    const secret = handlerTextInput(read, "HTTP authorization reference", mode === "basic" ? http.auth.secretRef ?? "" : "", (value) => {
      http.auth = { mode: "basic", secretRef: value };
    });
    secret.input.forceDisabled = mode !== "basic";
    const auth = handlerSelect(read, "HTTP authorization mode", mode, [
      { value: "none", label: "No HTTP authorization" },
      { value: "basic", label: "HTTP Basic authorization" },
    ], (value) => {
      secret.input.forceDisabled = value !== "basic";
      if (value === "basic") http.auth = { mode: "basic", secretRef: secret.input.value };
      else { secret.input.value = ""; http.auth = { mode: "none" }; }
    });
    fields.auth = auth.input; fields.secret = secret.input;
    block.append(auth.wrap, secret.wrap);
    const actions = document.createElement("div");
    actions.className = "studio-action-row";
    if (http.method === "GET") {
      (http.query ?? []).forEach((item, queryIndex) => {
        const name = handlerTextInput(read, "Fixed query name", item.name, (value) => { item.name = value; });
        const queryValue = handlerTextInput(read, "Fixed query value", item.value, (value) => { item.value = value; });
        fields.query.push({ name: name.input, value: queryValue.input });
        block.append(name.wrap, queryValue.wrap);
        appendHandlerQueryRemove(read, block, handler.id, queryIndex);
      });
      appendHandlerQueryComposer(read, block, handler.id, actions);
    }
    read.fields[index] = fields;
    appendHandlerDelete(read, actions, handler.id);
    block.append(actions);
    return block;
  });
  if (handlers.length && routing) {
    const list = document.createElement("dl");
    list.className = "http-handler-meta";
    appendMessageHandlerDetail(list, "Configured message routes", routing.routes?.length ?? 0);
    blocks.push(list);
  }
  appendHandlerBindings(read, blocks, handlers, routing);
  appendHandlerComposer(read, blocks);
  messageHandlersDetails.replaceChildren(...blocks);
  read.rendered = true;
  show(messageHandlersStatus, handlers.length ? "HTTP message handlers loaded." : "No HTTP message handlers are configured.");
}

async function loadMessageHandlers() {
  const target = messageHandlersDraft();
  if (!target || messageHandlersRead?.target === target) return;
  clearMessageHandlers();
  const controller = new AbortController();
  const read = { target, controller };
  messageHandlersRead = read;
  read.timer = setTimeout(() => failMessageHandlersRead(read), 5000);
  show(messageHandlersStatus, "Loading HTTP message handlers…");
  try {
    const pair = await UWPMessageHandlers.read({ workspaceID: target.workspaceID, configurationID: target.configurationID,
      versionID: target.id, state: target.state }, requestJSON, controller.signal);
    if (controller.signal.aborted || messageHandlersRead !== read || messageHandlersDraft() !== target) return;
    read.baseline = pair;
    read.working = JSON.parse(JSON.stringify(pair));
    read.inputs = [];
    read.fields = [];
    renderMessageHandlers(read);
  } catch (_) {
    if (!controller.signal.aborted) failMessageHandlersRead(read);
  } finally {
    clearTimeout(read.timer);
  }
}

guardChoice(sectionChoice, () => {
  if (loading || !["listener", "timeouts", "tls", "api-key", "message-handlers"].includes(sectionChoice.value)) { restoreChoices(); return; }
  const changed = editorSection !== sectionChoice.value;
  editorSection = sectionChoice.value;
  restoreEditorInputs();
  if (!staleDraft && !saveUnknown) draftStatus("Editing section changed. No unsaved changes.");
  syncControls();
  if (changed && editorSection === "message-handlers") void loadMessageHandlers();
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
  clearMessageHandlers();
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
  if (editorSection === "message-handlers") void loadMessageHandlers();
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
  clearMessageHandlers();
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

function handlerOutcomeUnknown(error) {
  if (!error || error.name === "AbortError") return true;
  const status = error.status;
  return typeof status !== "number" || status >= 500 || status === 409;
}

async function saveMessageHandlers() {
  if (!openedDraft || staleDraft || saveUnknown || !dirty()) return;
  const read = messageHandlersEditable();
  const target = openedDraft;
  if (!read || read.target !== target) return;
  let payload;
  try {
    const scope = editorScope();
    if (selectedID(draftChoice, drafts) !== target.id || scope.workspaceID !== target.workspaceID || scope.configurationID !== target.configurationID) throw new LocalError("Draft selection changed. Reload before saving.");
    read.unbound = false;
    payload = handlerPayload(read, true);
    if (!payload) {
      setStatus(read.unbound ? "Bind every declared HTTP message handler before saving." : "Check the HTTP message handler fields.", "error");
      if (!read.unbound) read.invalid?.focus();
      return;
    }
  } catch (error) {
    setStatus(error instanceof LocalError ? error.copy : "Check the HTTP message handler fields.", "error");
    return;
  }
  invalidateLists();
  busy = true;
  syncControls();
  setStatus("Saving HTTP message handlers…");
  let focusStatus = false;
  try {
    const saved = await UWPMessageHandlers.save({
      workspaceID: target.workspaceID, configurationID: target.configurationID, versionID: target.id, state: target.state,
    }, payload, requestJSON);
    if (messageHandlersRead !== read || messageHandlersDraft() !== target) {
      saveUnknown = true;
      draftStatus("Save outcome unknown. Edits retained; use Reload Draft to reconcile before saving again.");
      setStatus("The save outcome is unknown.", "error");
      focusStatus = true;
      return;
    }
    read.baseline = saved;
    read.working = JSON.parse(JSON.stringify(saved));
    read.addedIDs = new Set();
    read.inputs = [];
    read.fields = [];
    read.rendered = false;
    renderMessageHandlers(read);
    publishNeedsReload = true;
    draftStatus("The stored Draft changed. Reload Draft before publishing.");
    setStatus("HTTP message handlers saved to the existing Draft. It has not been published.", "success");
    focusStatus = true;
  } catch (error) {
    if (messageHandlersRead !== read || messageHandlersDraft() !== target) return;
    saveUnknown = handlerOutcomeUnknown(error);
    draftStatus(saveUnknown
      ? "Save outcome unknown. Edits retained; use Reload Draft to reconcile before saving again."
      : "Save failed. Unsaved Draft changes are retained.");
    setStatus(saveUnknown ? "The save outcome is unknown." : "HTTP message handler settings were rejected. Unsaved changes are retained.", "error");
    focusStatus = true;
  } finally {
    busy = false;
    restoreChoices();
    syncControls();
    if (focusStatus) statusOutput.focus();
  }
}

async function saveDraft() {
  if (editorSection === "message-handlers") return saveMessageHandlers();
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
  clearMessageHandlers();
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
      clearMessageHandlers();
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
  if (sourcePreviewMode) return closeRetainedSourcePreview();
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
let sourcePreviewMode = false;
let sourcePreviewController = null;

function closeRetainedSourcePreview() {
  const current = sourcePreviewController;
  sourcePreviewController = null;
  if (current) current.dispose();
  const status = $("source-preview-status");
  const details = $("source-preview-details");
  const copy = $("source-preview-copy");
  if (details) {
    details.textContent = "";
    if (typeof details.replaceChildren === "function") details.replaceChildren();
  }
  if (copy) copy.disabled = true;
  if (status) show(status, "Source preview closed. Return to Dashboard and open it again.");
}

function copiedDraftIsExact(source, draft) {
  if (!draft || typeof draft !== "object" || Array.isArray(draft)) return false;
  const workspaceID = draft.workspaceID;
  const configurationID = draft.configurationID;
  const versionID = draft.versionID;
  if (![workspaceID, configurationID, versionID].every((id) =>
    typeof id === "number" && Number.isSafeInteger(id) && id >= 1)) return false;
  if (workspaceID !== source.workspaceID || configurationID !== source.configurationID) return false;
  if (draft.state !== "Draft" || versionID === source.versionID) return false;
  return validCreationTime(draft.createdAt);
}

function freshDraftURL(draft) {
  const url = new URL(window.location.href);
  url.hash = "";
  url.pathname = "/";
  for (const key of [...url.searchParams.keys()]) url.searchParams.delete(key);
  url.searchParams.set("workspaceId", String(draft.workspaceID));
  url.searchParams.set("configurationId", String(draft.configurationID));
  url.searchParams.set("versionId", String(draft.versionID));
  url.searchParams.set("createdAt", draft.createdAt);
  return url.href;
}

function startSourcePreview(params) {
  sourcePreviewMode = true;
  const editor = $("studio-editor-panel");
  const panel = $("source-preview-panel");
  const status = $("source-preview-status");
  const details = $("source-preview-details");
  const copy = $("source-preview-copy");
  if (editor) {
    editor.hidden = true;
    editor.inert = true;
  }
  result.hidden = true;
  locked = true;
  syncControls();
  if (panel) panel.hidden = false;
  if (copy) copy.disabled = true;
  const target = typeof UWPMessageHandlers !== "undefined" && typeof UWPMessageHandlers.parseSourcePreviewTarget === "function"
    ? UWPMessageHandlers.parseSourcePreviewTarget(params) : null;
  if (!target || typeof UWPSourcePreview === "undefined" || typeof UWPSourcePreview.mount !== "function" || !status || !details || !copy) {
    if (status) show(status, "Source preview is unavailable. Return to Dashboard.");
    return;
  }
  sourcePreviewController = UWPSourcePreview.mount({
    status,
    details,
    copyButton: copy,
    target,
    requestJSON,
    onCreated(draft) {
      if (!sourcePreviewController || !copiedDraftIsExact(target, draft)) return;
      try {
        window.location.assign(freshDraftURL(draft));
      } catch (_) {
        show(status, "Draft was created but could not open. Return to Dashboard.");
      }
    },
  });
}

const startupParams = new URL(window.location.href).searchParams;
if (startupParams.has("sourcePreview")) {
  startSourcePreview(startupParams);
} else if (dashboardContextKeys.some((key) => startupParams.has(key))) {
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
