"use strict";
(() => {
  const { message, show } = ControlLanguage;
  const controlRequest = typeof UWPOperator === "undefined" ? fetch : UWPOperator.send;
  const $ = (id) => document.getElementById(id);
  const workspace = $("workspace"), configuration = $("configuration"), versionFilter = $("version-filter");
  const base = "/api/v1/workspaces";
  const timeoutFields = [
    ["handshakeSeconds", 1, 300, "Handshake: {0}"],
    ["readSeconds", 0, 86400, "Read: {0}"],
    ["writeSeconds", 1, 300, "Write: {0}"],
    ["idleSeconds", 0, 86400, "Idle: {0}"],
  ];
  let generation = 0, controller, healthController;
  let versions = null;
  let configurations = [];
  let editSession;

  const editButton = $("edit-configuration"), dialog = $("metadata-dialog");
  const nameInput = $("metadata-name"), descriptionInput = $("metadata-description");
  const saveButton = $("metadata-save"), cancelButton = $("metadata-cancel");
  const checkButton = $("metadata-check"), rebaseButton = $("metadata-rebase");
  const status = $("metadata-status");

  function renderSelectedConfiguration() {
    const item = configurations.find((item) => String(item.id) === configuration.value);
    const description = $("configuration-description");
    description.textContent = item?.description || "";
    description.hidden = !description.textContent;
    editButton.disabled = !item;
  }

  function currentEdit(session) {
    return !!session && editSession === session && session.workspaceId === workspace.value &&
      session.configurationId === configuration.value;
  }

  function closeEditor(restoreFocus = true) {
    if (!editSession) return;
    editSession.controller?.abort();
    editSession = undefined;
    dialog.close();
    if (restoreFocus && !editButton.disabled) editButton.focus();
  }

  function setFieldError(input, error) {
    show($(`${input.id}-error`), error);
    if (error) input.setAttribute("aria-invalid", "true");
    else input.removeAttribute("aria-invalid");
  }

  function renderEditor(session) {
    $("metadata-fields").disabled = !session.original || session.saving;
    nameInput.readOnly = descriptionInput.readOnly = !!(session.missing || session.unknown);
    saveButton.disabled = !session.original || session.saving || session.missing || !!session.check;
    cancelButton.disabled = session.saving;
    checkButton.hidden = !session.check || session.missing || !!session.latest;
    checkButton.disabled = !!session.controller;
    rebaseButton.hidden = !session.latest;
    $("metadata-latest").hidden = !session.latest;
  }

  function readForm(session) {
    const { original, shown } = session;
    const name = nameInput.value === shown.name ? original.name : nameInput.value;
    const description = descriptionInput.value === shown.description ? original.description : descriptionInput.value;
    return { name, description };
  }

  function setBaseline(session, item, etag) {
    nameInput.value = item.name;
    descriptionInput.value = item.description;
    session.original = item;
    session.etag = etag;
    session.shown = { name: nameInput.value, description: descriptionInput.value };
  }

  function updateSelection(item) {
    configurations = configurations.map((current) => current.id === item.id ? item : current);
    const option = Array.from(configuration.options).find((option) => option.value === configuration.value);
    if (option) show(option, message("{0} · ID {1}", item.name, item.id));
    renderSelectedConfiguration();
  }

  function acceptSaved(item) {
    updateSelection(item);
    closeEditor();
    show($("data-status"), "Configuration metadata is up to date.");
  }

  function missingConfiguration(session) {
    session.missing = true;
    show(status, "Configuration is no longer available.");
  }

  function validateMetadataResponse(item, session) {
    requireShape(object(item) && id(item.id) && id(item.workspaceId) &&
      String(item.id) === session.configurationId && String(item.workspaceId) === session.workspaceId &&
      typeof item.name === "string" && item.name.length > 0 && typeof item.description === "string");
  }

  async function metadataRequest(session, options) {
    const controller = new AbortController();
    session.controller = controller;
    const timer = setTimeout(() => controller.abort(), 15000);
    try {
      const result = await controlRequest(session.path, {
        mode: "same-origin", credentials: "same-origin", cache: "no-store",
        redirect: "error", ...options, signal: controller.signal,
      });
      if (!result.ok) return { status: result.status };
      requireShape(result.status === 200 &&
        (result.headers.get("Content-Type") || "").split(";")[0].trim() === "application/json");
      const item = await result.json();
      validateMetadataResponse(item, session);
      const etag = result.headers.get("ETag");
      if (options.method === "GET") requireShape(/^"[!#-~]+"$/.test(etag || ""));
      return { item, etag };
    } finally {
      clearTimeout(timer);
      session.controller = undefined;
    }
  }

  async function readMetadata(session) {
    if (session.controller) return;
    const pending = metadataRequest(session, { method: "GET" });
    renderEditor(session);
    try {
      const { item, etag, status: code } = await pending;
      if (!currentEdit(session)) return;
      if (code === 404) return missingConfiguration(session);
      if (!item) throw new Error("Metadata GET failed");
      updateSelection(item);
      $("metadata-target").textContent = item.name;
      if (!session.original) {
        setBaseline(session, item, etag);
        renderEditor(session);
        if (document.activeElement === cancelButton) nameInput.focus();
        show(status);
      } else if (session.unknown && sameMetadata(item, session.unknown)) {
        acceptSaved(item);
      } else if (session.unknown && etag === session.etag) {
        session.check = false;
        session.unknown = undefined;
        show(status);
      } else {
        session.latest = { item, etag };
        $("metadata-latest-name").textContent = item.name;
        $("metadata-latest-description").textContent = item.description;
        show(status, "Compare the current server values with your edits.");
        renderEditor(session);
        rebaseButton.focus();
      }
    } catch (_) {
      if (!currentEdit(session)) return;
      session.check = true;
      show(status, "Could not load Configuration metadata.");
      renderEditor(session);
      if (document.activeElement === document.body || document.activeElement === dialog) checkButton.focus();
    } finally {
      if (currentEdit(session)) renderEditor(session);
    }
  }

  function sameMetadata(left, right) {
    return left.name === right.name && left.description === right.description;
  }

  function rebaseEdits() {
    const session = editSession;
    if (!currentEdit(session) || !session.latest) return;
    const edits = readForm(session);
    const { original, latest } = session;
    setBaseline(session, latest.item, latest.etag);
    if (ConfigurationName.trimGoSpace(edits.name) !== original.name) nameInput.value = edits.name;
    if (edits.description !== original.description) descriptionInput.value = edits.description;
    session.latest = undefined;
    session.unknown = undefined;
    session.check = false;
    show(status);
    renderEditor(session);
    nameInput.focus();
  }

  async function saveMetadata(event) {
    event.preventDefault();
    const session = editSession;
    if (!session || !currentEdit(session) || saveButton.disabled) return;
    const { name, description } = readForm(session);
    const checkedName = ConfigurationName.validate(name, "Enter a Configuration name.",
      "Configuration name must not exceed 100 characters.");
    const descriptionError = [...description].length > 1000 ? "Description must not exceed 1000 characters." : "";
    setFieldError(nameInput, checkedName.error);
    setFieldError(descriptionInput, descriptionError);
    if (checkedName.error || descriptionError) {
      (checkedName.error ? nameInput : descriptionInput).focus();
      return;
    }
    const input = { name: checkedName.name, description };
    if (sameMetadata(input, session.original)) return closeEditor();

    session.saving = true;
    renderEditor(session);
    show(status, "Saving Configuration metadata…");
    try {
      const { item, status: code } = await metadataRequest(session, {
        method: "PUT",
        headers: { "Content-Type": "application/json", "If-Match": session.etag },
        body: JSON.stringify(input),
      });
      if (!currentEdit(session)) return;
      if (item) {
        requireShape(sameMetadata(item, input));
        return acceptSaved(item);
      }
      if (code === 404) return missingConfiguration(session);
      if (code === 412) {
        session.check = true;
        show(status, "Configuration changed. Check the latest values before saving.");
      } else if (code >= 500) {
        throw new Error("Metadata PUT outcome is unknown");
      } else {
        show(status, message("Configuration metadata could not be saved (HTTP {0}).", code));
      }
    } catch (_) {
      if (!currentEdit(session)) return;
      session.check = true;
      session.unknown = input;
      show(status, "The result of Save is unknown. Check the latest values.");
    } finally {
      session.saving = false;
      if (currentEdit(session)) {
        renderEditor(session);
        if (document.activeElement === document.body || document.activeElement === dialog) {
          (session.missing ? cancelButton : session.check ? checkButton : saveButton).focus();
        }
      }
    }
  }

  editButton.addEventListener("click", () => {
    if (editSession || editButton.disabled) return;
    const workspaceId = workspace.value, configurationId = configuration.value;
    const session = {
      workspaceId, configurationId, path: `${base}/${workspaceId}/configurations/${configurationId}`,
    };
    editSession = session;
    nameInput.value = descriptionInput.value = "";
    setFieldError(nameInput);
    setFieldError(descriptionInput);
    $("metadata-target").textContent = configurations.find((item) => String(item.id) === configurationId).name;
    show(status, "Loading Configuration metadata…");
    renderEditor(session);
    dialog.showModal();
    return readMetadata(session);
  });
  cancelButton.addEventListener("click", () => { if (!editSession?.saving) closeEditor(); });
  dialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    if (!editSession?.saving) closeEditor();
  });
  checkButton.addEventListener("click", () => editSession && readMetadata(editSession));
  rebaseButton.addEventListener("click", rebaseEdits);
  $("metadata-form").addEventListener("submit", saveMetadata);
  $("metadata-language").addEventListener("click", () => $("control-language").click());
  function canonicalCreatedAt(version) {
    if (typeof version.createdAt !== "string" ||
        !/^\d{4}-\d{2}-\d{2}T(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d{1,9})?(?:Z|[+-]\d{2}:\d{2})$/.test(version.createdAt) ||
        !Number.isFinite(Date.parse(version.createdAt))) return null;
    const date = version.createdAt.slice(0, 10);
    if (new Date(date).toISOString().slice(0, 10) !== date) return null;
    return version.createdAt;
  }
  function studioLink(version, label, preview) {
    const createdAt = canonicalCreatedAt(version);
    if (!createdAt) return null;
    const query = new URLSearchParams();
    if (preview) query.set("sourcePreview", "1");
    query.set("workspaceId", workspace.value);
    query.set("configurationId", configuration.value);
    query.set("versionId", version.id);
    query.set("createdAt", createdAt);
    const link = document.createElement("a");
    link.href = `/?${query}`;
    show(link, label);
    return link;
  }
  function draftLink(version) {
    if (version.state !== "Draft") return null;
    return studioLink(version, "Open in Studio", false);
  }
  function sourcePreviewLink(version) {
    if ((version.state !== "Published" && version.state !== "Archived") ||
        !id(version.id) || !id(Number(workspace.value)) || !id(Number(configuration.value))) return null;
    return studioLink(version, "Source preview", true);
  }
  class ViewError extends Error {
    constructor(copy) { super(); this.copy = copy; }
  }
  function requireShape(condition) {
    if (!condition) throw new ViewError("Unsupported response. No data from this response is shown.");
  }
  const object = (v) => v !== null && typeof v === "object" && !Array.isArray(v);
  const id = (v) => Number.isSafeInteger(v) && v > 0;
  function entities(data, parentKey, parentID) {
    requireShape(Array.isArray(data));
    const seen = new Set();
    for (const item of data) {
      requireShape(object(item) && id(item.id) && typeof item.name === "string" && item.name.length > 0);
      requireShape(!seen.has(item.id) && (!parentKey || (id(item[parentKey]) && String(item[parentKey]) === parentID)));
      seen.add(item.id);
    }
    return data;
  }
  function timestamp(value) {
    return typeof value === "string" && Number.isFinite(Date.parse(value)) ? new Date(value) : message("Unavailable");
  }
  function option(select, text, value = "") {
    const node = document.createElement("option");
    show(node, text); node.value = value; select.append(node);
  }
  function clearSelect(select, message) {
    select.replaceChildren(); option(select, message); select.disabled = true;
  }
  function fill(select, items, previous, selectLabel, emptyLabel) {
    select.replaceChildren(); option(select, items.length ? selectLabel : emptyLabel);
    for (const item of items) option(select, message("{0} · ID {1}", item.name, item.id), String(item.id));
    select.disabled = items.length === 0;
    select.value = items.some((item) => String(item.id) === previous) ? previous : "";
  }
  function versionsMessage(message) {
    $("versions").replaceChildren();
    const row = document.createElement("tr"), cell = document.createElement("td");
    cell.colSpan = 5; show(cell, message); row.append(cell); $("versions").append(row);
  }
  function versionsStatus(copy) {
    versions = null;
    versionFilter.disabled = true;
    versionsMessage(copy);
    show($("version-count"), "Not loaded");
  }
  function clearConfigurations() {
    configurations = [];
    clearSelect(configuration, "Select a workspace");
    renderSelectedConfiguration();
    show($("configuration-meta"), "Not loaded");
  }
  async function get(path, signal) {
    let response;
    try {
      response = await controlRequest(path, { method: "GET", mode: "same-origin", credentials: "same-origin", cache: "no-store", redirect: "error", signal });
    } catch (error) {
      if (signal.aborted) throw error;
      throw new ViewError("Offline / unreachable. Check the local Control Service and use Refresh.");
    }
    if (!response.ok) throw new ViewError(message("Request error (HTTP {0}). Use Refresh to try again.", response.status));
    requireShape((response.headers.get("Content-Type") || "").split(";")[0].trim() === "application/json");
    try { return await response.json(); }
    catch (_) { throw new ViewError("Unsupported response. Expected valid JSON."); }
  }
  async function health() {
    if (healthController) healthController.abort();
    const cycle = new AbortController(), signal = cycle.signal;
    healthController = cycle;
    const deadline = setTimeout(() => cycle.abort(), 15000);
    show($("health-status"), "Loading…");
    show($("health-time"), "Checking now…");
    try {
      const data = await get("/health", signal);
      requireShape(object(data) && data.status === "ok");
      if (!signal.aborted) show($("health-status"), "Available");
    } catch (error) {
      if (!signal.aborted) show($("health-status"), error instanceof ViewError ? error.copy : "Unexpected response. Use Refresh to try again.");
    }
    clearTimeout(deadline);
    if (healthController === cycle) {
      if (signal.aborted) show($("health-status"), "Not confirmed — request timed out");
      show($("health-time"), message("Checked in this browser: {0}", new Date()));
    }
  }
  async function loadConfigurations(signal, previous) {
    const parent = workspace.value;
    if (!parent) return;
    clearSelect(configuration, "Loading…");
    const items = entities(await get(`${base}/${parent}/configurations`, signal), "workspaceId", parent);
    if (signal.aborted) return;
    configurations = items;
    fill(configuration, items, previous, "Select configuration", "No configurations");
    renderSelectedConfiguration();
    show($("configuration-meta"), message("{0} configurations in selected workspace", items.length));
  }
  function timeoutValue(seconds, min, max) {
    if (!Number.isInteger(seconds) || seconds < min || seconds > max) return message("Unavailable");
    return seconds === 0 ? message("0 s (off)") : message("{0} s", seconds);
  }
  function timeoutsCell(timeouts) {
    const cell = document.createElement("td");
    const values = object(timeouts) ? timeouts : {};
    for (const [field, min, max, label] of timeoutFields) {
      const line = document.createElement("div");
      show(line, message(label, timeoutValue(values[field], min, max)));
      cell.append(line);
    }
    return cell;
  }
  async function loadVersions(signal) {
    const parent = configuration.value;
    if (!parent) {
      versionFilter.value = "all";
      return;
    }
    versionsStatus("Loading versions…");
    const data = await get(`${base}/${workspace.value}/configurations/${parent}/versions`, signal);
    requireShape(Array.isArray(data));
    const seen = new Set();
    for (const v of data) {
      requireShape(object(v) && id(v.id) && id(v.configurationId) && String(v.configurationId) === parent);
      requireShape(!seen.has(v.id) && Number.isInteger(v.number) && v.number > 0 && v.number <= 4294967295);
      requireShape(["Draft", "Published", "Archived"].includes(v.state));
      requireShape(v.listener === undefined || v.listener === null || (object(v.listener) && typeof v.listener.host === "string" && Number.isInteger(v.listener.port) && v.listener.port >= 0 && v.listener.port <= 65535));
      seen.add(v.id);
    }
    if (signal.aborted) return;
    versions = [...data].sort((a, b) => b.number - a.number);
    versionFilter.disabled = versions.length === 0;
    renderVersions();
    if (typeof RuntimeDashboard !== "undefined") {
      RuntimeDashboard.select(workspace.value, parent, versions.find((version) => version.state === "Published"));
    }
  }
  function handlerSummaryNode(version) {
    if (!Object.hasOwn(version, "handlerSummary")) return null;
    const summary = version.handlerSummary;
    const keys = object(summary) ? Object.keys(summary).sort() : [];
    const count = object(summary) ? summary.count : undefined;
    const valid = keys.length === 2 && keys[0] === "count" && keys[1] === "type" &&
      summary.type === "http-request-reply" && Number.isInteger(count) && count >= 1 && count <= 16;
    const line = document.createElement("div");
    show(line, valid ? message("HTTP message handlers: {0}", count) : "HTTP message handler summary is unavailable.");
    return line;
  }
  function renderVersions() {
    if (versions === null) return;
    const state = versionFilter.value;
    const visible = state === "all" ? versions : versions.filter((version) => version.state === state);
    $("versions").replaceChildren();
    if (!versions.length) versionsMessage("No versions in this configuration.");
    else if (!visible.length) versionsMessage("No versions match the selected state.");
    for (const v of visible) {
      const row = document.createElement("tr");
      const versionCell = document.createElement("td");
      const versionLabel = document.createElement("span");
      show(versionLabel, message("v{0} · ID {1}", v.number, v.id));
      versionCell.append(versionLabel);
      const link = draftLink(v) || sourcePreviewLink(v);
      if (link) versionCell.append(document.createElement("br"), link);
      const summaryLine = handlerSummaryNode(v);
      if (summaryLine) versionCell.append(summaryLine);
      row.append(versionCell);
      const stateCell = document.createElement("td");
      stateCell.className = "version-state";
      const stateBadge = document.createElement("span");
      stateBadge.className = "badge";
      show(stateBadge, v.state);
      stateCell.append(stateBadge);
      row.append(stateCell);
      for (const text of [v.listener && v.listener.host && v.listener.port ? message("{0} / {1}", v.listener.host, v.listener.port) : "Unavailable", message("{0}", timestamp(v.updatedAt))]) {
        const cell = document.createElement("td"); show(cell, text); row.append(cell);
      }
      row.append(timeoutsCell(v.listener?.timeouts));
      $("versions").append(row);
    }
    const count = state === "all" || !versions.length
      ? message("{0} versions in selected configuration", versions.length)
      : message("Showing {0} of {1} versions", visible.length, versions.length);
    show($("version-count"), count);
  }
  async function run(level) {
    if (editSession?.saving) {
      workspace.value = editSession.workspaceId;
      configuration.value = editSession.configurationId;
      return;
    }
    closeEditor(false);
    if (typeof RuntimeDashboard !== "undefined") RuntimeDashboard.clear();
    if (controller) controller.abort();
    controller = new AbortController();
    const signal = controller.signal, current = ++generation;
    const oldWorkspace = workspace.value, oldConfiguration = configuration.value;
    if (level !== "all") versionFilter.value = "all";
    renderSelectedConfiguration();
    versionsStatus("Select a configuration to view its versions.");
    // A single request-cycle deadline, never a polling/retry timer.
    const controllerForCycle = controller;
    const deadline = setTimeout(() => controllerForCycle.abort(), 15000);
    $("browser").setAttribute("aria-busy", "true");
    $("refresh").disabled = true;
    $("data-status").className = "status";
    show($("data-status"), "Loading configuration data…");
    let healthRequest = Promise.resolve();
    try {
      if (level === "all") {
        clearSelect(workspace, "Loading…"); show($("workspace-meta"), "Not loaded");
        clearConfigurations(); healthRequest = health();
        const items = entities(await get(base, signal));
        if (signal.aborted) return;
        fill(workspace, items, oldWorkspace, "Select workspace", "No workspaces");
        show($("workspace-meta"), message("{0} workspaces · fetched in this browser: {1}", items.length, new Date()));
      }
      if (level !== "versions") {
        clearConfigurations(); await loadConfigurations(signal, level === "all" ? oldConfiguration : "");
      }
      if (signal.aborted) return;
      await loadVersions(signal);
      if (!signal.aborted) show($("data-status"), workspace.options.length === 1 ? "No workspaces. Create one in Configuration Studio." : message("Data loaded in this browser: {0}. Select a workspace and configuration to browse.", new Date()));
    } catch (error) {
      if (current === generation && !signal.aborted) {
        show($("data-status"), error instanceof ViewError ? error.copy : "Unexpected response. Use Refresh to try again.");
        $("data-status").className = "status error";
        if (configuration.disabled && workspace.value) clearSelect(configuration, "Not loaded — use Refresh");
        if (workspace.disabled) clearSelect(workspace, "Not loaded — use Refresh");
        versionsStatus("Data unavailable. Use Refresh to try again.");
      }
    } finally {
      clearTimeout(deadline);
      await healthRequest;
      if (current === generation) {
        if (signal.aborted) {
          show($("data-status"), "Request timed out. Use Refresh to try again.");
          if (workspace.disabled) clearSelect(workspace, "Not loaded — use Refresh");
          if (configuration.disabled) clearSelect(configuration, "Not loaded — use Refresh");
          versionsStatus("Data unavailable. Use Refresh to try again.");
        }
        $("browser").setAttribute("aria-busy", "false"); $("refresh").disabled = false;
      }
    }
  }
  workspace.addEventListener("change", () => run("configurations"));
  configuration.addEventListener("change", () => run("versions"));
  versionFilter.addEventListener("change", renderVersions);
  const refresh = $("refresh");
  refresh.addEventListener("click", async () => {
    if (document.activeElement !== refresh) return run("all");

    const focusTracking = new AbortController();
    const options = { signal: focusTracking.signal };
    let lostFocusOnDisable = false;
    refresh.addEventListener("blur", ({ relatedTarget }) => {
      if (refresh.disabled && (relatedTarget === null || relatedTarget === document.body)) lostFocusOnDisable = true;
    }, options);
    document.addEventListener("focusin", ({ target }) => {
      if (target !== refresh && target !== document.body) focusTracking.abort();
    }, options);
    document.addEventListener("pointerdown", ({ target }) => {
      if (!refresh.contains(target)) focusTracking.abort();
    }, { ...options, capture: true });
    window.addEventListener("blur", () => focusTracking.abort(), options);

    try {
      const pending = run("all");
      const current = generation;
      lostFocusOnDisable ||= document.activeElement === document.body;
      await pending;
      if (lostFocusOnDisable && !focusTracking.signal.aborted && current === generation &&
          document.activeElement === document.body && document.hasFocus()) {
        refresh.focus({ preventScroll: true });
      }
    } finally {
      focusTracking.abort();
    }
  });
  if (typeof UWPOperator !== "undefined") UWPOperator.onResume(async () => {
    if (!editSession) return run("all");
    editSession.check = true;
    renderEditor(editSession);
    await readMetadata(editSession);
  });
  run("all");
})();
