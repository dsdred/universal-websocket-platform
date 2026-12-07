"use strict";
(() => {
  const { message, show } = ControlLanguage;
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
  function draftLink(version) {
    if (version.state !== "Draft" || typeof version.createdAt !== "string" ||
        !/^\d{4}-\d{2}-\d{2}T(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d{1,9})?(?:Z|[+-]\d{2}:\d{2})$/.test(version.createdAt) ||
        !Number.isFinite(Date.parse(version.createdAt))) return null;
    const date = version.createdAt.slice(0, 10);
    if (new Date(date).toISOString().slice(0, 10) !== date) return null;
    const query = new URLSearchParams({
      workspaceId: workspace.value, configurationId: configuration.value,
      versionId: version.id, createdAt: version.createdAt,
    });
    const link = document.createElement("a");
    link.href = `/?${query}`;
    show(link, "Open in Studio");
    return link;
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
    clearSelect(configuration, "Select a workspace");
    show($("configuration-meta"), "Not loaded");
  }
  async function get(path, signal) {
    let response;
    try {
      response = await fetch(path, { method: "GET", mode: "same-origin", credentials: "same-origin", cache: "no-store", redirect: "error", signal });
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
    fill(configuration, items, previous, "Select configuration", "No configurations");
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
      const link = draftLink(v);
      if (link) versionCell.append(document.createElement("br"), link);
      row.append(versionCell);
      for (const text of [v.state, v.listener && v.listener.host && v.listener.port ? message("{0} / {1}", v.listener.host, v.listener.port) : "Unavailable", message("{0}", timestamp(v.updatedAt))]) {
        const cell = document.createElement("td"); show(cell, text); row.append(cell);
      }
      row.append(timeoutsCell(v.listener?.timeouts));
      row.children[1].className = "badge";
      $("versions").append(row);
    }
    const count = state === "all" || !versions.length
      ? message("{0} versions in selected configuration", versions.length)
      : message("Showing {0} of {1} versions", visible.length, versions.length);
    show($("version-count"), count);
  }
  async function run(level) {
    if (controller) controller.abort();
    controller = new AbortController();
    const signal = controller.signal, current = ++generation;
    const oldWorkspace = workspace.value, oldConfiguration = configuration.value;
    if (level !== "all") versionFilter.value = "all";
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
  run("all");
})();
