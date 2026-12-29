"use strict";
// Run with node --test internal/configurationstudio/dashboard_test.js. No npm.
const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const script = fs.readFileSync(path.join(__dirname, "assets/dashboard.js"), "utf8");
const languageScript = fs.readFileSync(path.join(__dirname, "assets/control-language.js"), "utf8");
const base = "/api/v1/workspaces";

class Element {
  constructor(tag = "div") {
    this.tag = tag; this.children = []; this.attributes = {}; this.listeners = {};
    this.disabled = false; this._text = ""; this._value = ""; this.hidden = false;
  }
  get textContent() { return this._text + this.children.map((c) => c.textContent).join(""); }
  set textContent(value) { this._text = String(value); this.children = []; }
  get options() { return this.children; }
  removeAttribute(key) { delete this.attributes[key]; }
  click() { return this.fire("click"); }
  get value() { return this._value; }
  set value(value) {
    this._value = this.tag !== "select" || this.children.some((c) => c.value === String(value)) ? String(value) : "";
  }
  append(...children) { this.children.push(...children); }
  replaceChildren(...children) { this.children = children; this._text = ""; this._value = ""; }
  getAttribute(key) { return this.attributes[key] ?? null; }
  setAttribute(key, value) { this.attributes[key] = value; }
  addEventListener(event, callback, { signal } = {}) {
    this.listeners[event] = callback;
    signal?.addEventListener("abort", () => {
      if (this.listeners[event] === callback) delete this.listeners[event];
    }, { once: true });
  }
  async fire(event, details) { await this.listeners[event]?.(details); }
}
const response = (data, status = 200, type = "application/json", tag = null) => ({
  ok: status >= 200 && status < 300, status,
  headers: { get: (name) => name.toLowerCase() === "etag" ? tag : type }, json: async () => data,
});
const deferred = () => {
  let resolve, reject;
  const promise = new Promise((yes, no) => { resolve = yes; reject = no; });
  return { promise, resolve, reject };
};
async function settle() { for (let i = 0; i < 8; i++) await new Promise(setImmediate); }
function start(routes = {}, storage = new Map()) {
  const metadataNodes = [
    "edit-configuration", "configuration-description", "metadata-dialog", "metadata-name", "metadata-description",
    "metadata-name-error", "metadata-description-error", "metadata-save", "metadata-cancel", "metadata-check",
    "metadata-rebase", "metadata-status", "metadata-fields", "metadata-latest", "metadata-latest-name",
    "metadata-latest-description", "metadata-target", "metadata-form", "metadata-language",
  ];
  const nodes = Object.fromEntries([...metadataNodes, "control-language", "control-language-code", "workspace", "configuration", "version-filter", "versions", "version-count", "workspace-meta", "configuration-meta", "health-status", "health-time", "browser", "refresh", "data-status"].map((id) => [id, new Element(["workspace", "configuration", "version-filter"].includes(id) ? "select" : "div")]));
  for (const value of ["all", "Draft", "Published", "Archived"]) {
    const option = new Element("option");
    option.value = value;
    nodes["version-filter"].append(option);
  }
  nodes["version-filter"].value = "all";
  nodes.refresh.setAttribute("aria-label", "Refresh");
  nodes.refresh.setAttribute("data-i18n-label", "");
  nodes.refresh.setAttribute("data-tooltip", "Refresh");
  const body = new Element("body"), document = new EventTarget(), window = new EventTarget();
  const documentEvent = (type, target) => {
    const event = new Event(type);
    Object.defineProperty(event, "target", { value: target });
    document.dispatchEvent(event);
  };
  Object.assign(document, {
    body, activeElement: body, documentElement: {},
    hasFocus: () => true,
    getElementById: (id) => nodes[id],
    createElement: (tag) => new Element(tag),
    querySelectorAll(selector) {
      const visit = (node) => [node, ...node.children.flatMap(visit)];
      return Object.values(nodes).flatMap(visit).filter((node) => Object.hasOwn(node.attributes, selector.slice(1, -1)));
    },
  });
  for (const node of Object.values(nodes)) {
    node.focus = () => {
      if (node.disabled) return;
      document.activeElement = node;
      documentEvent("focusin", node);
    };
  }
  nodes["metadata-name"].id = "metadata-name";
  nodes["metadata-description"].id = "metadata-description";
  nodes["metadata-dialog"].showModal = () => {
    nodes["metadata-dialog"].open = true;
    nodes["metadata-cancel"].focus();
  };
  nodes["metadata-dialog"].close = () => { nodes["metadata-dialog"].open = false; };
  nodes.refresh.contains = (node) => node === nodes.refresh;
  let disabled = false;
  Object.defineProperty(nodes.refresh, "disabled", {
    get: () => disabled,
    set: (value) => {
      disabled = value;
      if (value && document.activeElement === nodes.refresh && !document.delayDisabledBlur) document.activeElement = body;
    },
  });
  const requests = [], timers = new Map(), windowEvents = {}; let timerID = 0;
  const addWindowListener = window.addEventListener.bind(window);
  window.addEventListener = (event, callback, options) => {
    if (event === "pageshow") windowEvents[event] = callback;
    addWindowListener(event, callback, options);
  };
  const environment = vm.createContext({
    window, document,
    localStorage: { getItem: (key) => storage.get(key), setItem: (key, value) => storage.set(key, value) },
    AbortController, URLSearchParams,
    setTimeout(callback) { const key = ++timerID; timers.set(key, callback); return key; },
    clearTimeout(key) { timers.delete(key); },
    fetch: async (url, options) => {
      requests.push({ url, options });
      const route = Object.hasOwn(routes, url) ? routes[url] : url === "/health" ? { status: "ok" } : [];
      if (route instanceof Error) throw route;
      const result = typeof route === "function" ? await route(options) : route;
      return result && typeof result.json === "function" ? result : response(result);
    },
  });
  vm.runInContext(languageScript, environment, { filename: "control-language.js" });
  vm.runInContext(fs.readFileSync(path.join(__dirname, "assets/configuration-name.js"), "utf8"), environment);
  vm.runInContext(script, environment, { filename: "dashboard.js" });
  return {
    nodes, requests, routes, timers, windowEvents, document, documentEvent,
    text: () => Object.values(nodes).map((n) => n.textContent).join("\n"),
    select: async (id, value) => { nodes[id].value = value; await nodes[id].fire("change"); },
    refresh: () => nodes.refresh.disabled ? Promise.resolve() : nodes.refresh.fire("click"),
  };
}
function populated(extra = {}) {
  return start({
    [base]: [{ id: 1, name: "workspace" }, { id: 2, name: "other" }],
    [`${base}/1/configurations`]: [{ id: 3, workspaceId: 1, name: "listener" }],
    [`${base}/1/configurations/3/versions`]: [{ id: 4, configurationId: 3, number: 2, state: "Published", listener: { host: "::1", port: 8080 }, updatedAt: "2026-11-15T08:00:00Z" }],
    ...extra,
  });
}

const editPath = base + "/1/configurations/3";
const savedConfiguration = { id: 3, workspaceId: 1, name: "listener", description: "  existing\r\nvalue  " };
const validator = '"old"';
const submitEvent = { preventDefault() {} };

async function openMetadata(app) {
  await settle();
  await app.select("workspace", "1");
  await app.select("configuration", "3");
  await app.nodes["edit-configuration"].click();
  assert.equal(app.nodes["metadata-dialog"].open, true);
}

function writes(app) {
  return app.requests.filter(({ options }) => options.method === "PUT");
}

test("metadata reads current values, validates Unicode, and saves once without losing version context", async () => {
  const put = deferred();
  const app = populated({ [editPath]: ({ method }) => method === "GET"
    ? response(savedConfiguration, 200, "application/json", validator) : put.promise });
  await openMetadata(app);
  const { nodes } = app;
  assert.equal(app.document.activeElement, nodes["metadata-name"]);
  assert.equal(nodes["metadata-name"].value, "listener");
  assert.equal(nodes["metadata-description"].value, savedConfiguration.description);
  await app.select("version-filter", "Published");
  await nodes["metadata-language"].click();
  nodes["metadata-name"].value = "\u0085";
  await nodes["metadata-form"].fire("submit", submitEvent);
  assert.equal(writes(app).length, 0);
  assert.equal(nodes["metadata-name"].getAttribute("aria-invalid"), "true");
  assert.equal(app.document.activeElement, nodes["metadata-name"]);
  nodes["metadata-name"].value = "\u0085" + "😀".repeat(100) + "\u0085";
  nodes["metadata-description"].value = "😀".repeat(1001);
  await nodes["metadata-form"].fire("submit", submitEvent);
  assert.equal(writes(app).length, 0);
  assert.equal(app.document.activeElement, nodes["metadata-description"]);
  nodes["metadata-description"].value = savedConfiguration.description;
  const previousHistory = nodes.versions.children[0];
  const pending = nodes["metadata-form"].fire("submit", submitEvent);
  await nodes["metadata-form"].fire("submit", submitEvent);
  assert.equal(writes(app).length, 1);
  assert.equal(writes(app)[0].options.headers["If-Match"], validator);
  assert.deepEqual(JSON.parse(writes(app)[0].options.body), {
    name: "😀".repeat(100), description: savedConfiguration.description,
  });
  put.resolve(response({ ...savedConfiguration, name: "😀".repeat(100) }));
  await pending;
  assert.equal(nodes["metadata-dialog"].open, false);
  assert.equal(nodes.configuration.value, "3");
  assert.equal(nodes["version-filter"].value, "Published");
  assert.equal(nodes.versions.children[0], previousHistory);
  assert.equal(app.document.activeElement, nodes["edit-configuration"]);
  assert.match(nodes["data-status"].textContent, /актуальны/);
});

test("cancel and no-op metadata edits perform no writes", async () => {
  const app = populated({ [editPath]: response(savedConfiguration, 200, "application/json", validator) });
  await openMetadata(app);
  const { nodes } = app;
  nodes["metadata-name"].value = "Different";
  await nodes["metadata-dialog"].fire("cancel", submitEvent);
  assert.equal(nodes["metadata-dialog"].open, false);
  await nodes["edit-configuration"].click();
  nodes["metadata-name"].value = "  listener  ";
  await nodes["metadata-form"].fire("submit", submitEvent);
  assert.equal(nodes["metadata-dialog"].open, false);
  assert.equal(writes(app).length, 0);
});

test("conflict preserves input and rebases only after explicit comparison", async () => {
  let latest = savedConfiguration;
  let tag = validator;
  const app = populated({ [editPath]: ({ method }) => method === "GET"
    ? response(latest, 200, "application/json", tag) : response({}, 412) });
  await openMetadata(app);
  const { nodes } = app;
  nodes["metadata-name"].value = "Different";
  latest = { ...latest, description: "Changed in another tab" };
  tag = '"fresh"';
  await nodes["metadata-form"].fire("submit", submitEvent);
  assert.equal(nodes["metadata-name"].value, "Different");
  assert.equal(nodes["metadata-save"].disabled, true);
  await nodes["metadata-check"].click();
  assert.equal(nodes["metadata-latest-description"].textContent, latest.description);
  assert.equal(nodes["metadata-save"].disabled, true);
  await nodes["metadata-rebase"].click();
  assert.equal(nodes["metadata-name"].value, "Different");
  assert.equal(nodes["metadata-description"].value, latest.description);
  assert.equal(writes(app).length, 1);
  await nodes["metadata-form"].fire("submit", submitEvent);
  assert.equal(writes(app)[1].options.headers["If-Match"], tag);
});

test("rebasing ignores whitespace-only name edits and preserves an external rename", async () => {
  let latest = savedConfiguration;
  const app = populated({ [editPath]: ({ method }) => method === "GET"
    ? response(latest, 200, "application/json", validator) : response({}, 412) });
  await openMetadata(app);
  const { nodes } = app;
  nodes["metadata-name"].value = "  listener  ";
  nodes["metadata-description"].value = "My edits";
  latest = { ...latest, name: "Externally renamed" };
  await nodes["metadata-form"].fire("submit", submitEvent);
  await nodes["metadata-check"].click();
  await nodes["metadata-rebase"].click();
  assert.equal(nodes["metadata-name"].value, "Externally renamed");
  assert.equal(nodes["metadata-description"].value, "My edits");
});

test("unknown Save checks the current resource before any retry and removed resource keeps input", async () => {
  let removed = false;
  let latest = savedConfiguration;
  const app = populated({ [editPath]: ({ method }) => {
    if (method === "GET") return removed ? response({}, 404) : response(latest, 200, "application/json", validator);
    latest = { ...latest, description: "" };
    return response({}, 502);
  } });
  await openMetadata(app);
  const { nodes } = app;
  nodes["metadata-description"].value = "";
  await nodes["metadata-form"].fire("submit", submitEvent);
  assert.equal(nodes["metadata-save"].disabled, true);
  assert.equal(nodes["metadata-description"].readOnly, true);
  await nodes["metadata-check"].click();
  assert.equal(nodes["metadata-dialog"].open, false);
  assert.equal(writes(app).length, 1);
  await nodes["edit-configuration"].click();
  nodes["metadata-description"].value = "unsaved";
  await nodes["metadata-form"].fire("submit", submitEvent);
  removed = true;
  await nodes["metadata-check"].click();
  assert.equal(nodes["metadata-description"].value, "unsaved");
  assert.equal(nodes["metadata-description"].readOnly, true);
  assert.equal(nodes["metadata-save"].disabled, true);
  assert.equal(writes(app).length, 2);
});

test("a late metadata GET cannot populate or reopen the editor for a previous selection", async () => {
  const waiting = deferred();
  const app = populated({ [editPath]: () => waiting.promise });
  await settle();
  await app.select("workspace", "1");
  await app.select("configuration", "3");
  const pending = app.nodes["edit-configuration"].click();
  await app.select("workspace", "2");
  waiting.resolve(response(savedConfiguration, 200, "application/json", validator));
  await pending;
  assert.equal(app.nodes["metadata-dialog"].open, false);
  assert.equal(app.nodes["metadata-name"].value, "");
  assert.equal(app.nodes.workspace.value, "2");
  assert.equal(writes(app).length, 0);
});

function versionWithTimeouts(id, number, state, timeouts, configurationId = 3) {
  return { id, number, state, configurationId, listener: { host: "::1", port: 8080, timeouts } };
}

function timeoutLines(row) {
  assert.equal(row.children.length, 5);
  return row.children[4].children.map((line) => line.textContent);
}

test("version history sorts numerically, filters all states and keeps exact Draft links in EN/RU", async () => {
  const versions = `${base}/1/configurations/3/versions`;
  const createdAt = "2026-01-02T03:04:05.123456789+05:00";
  const data = [
    { ...versionWithTimeouts(91, 2, "Published"), updatedAt: "2026-03-04T00:00:00Z" },
    { ...versionWithTimeouts(22, 10, "Draft"), createdAt, updatedAt: "2026-01-03T00:00:00Z" },
    { ...versionWithTimeouts(81, 1, "Archived"), updatedAt: "2026-04-04T00:00:00Z" },
    { ...versionWithTimeouts(40, 4, "Draft"), createdAt, updatedAt: "2026-02-04T00:00:00Z" },
  ];
  const app = populated({ [versions]: data });
  const table = app.nodes.versions;
  const numbers = () => table.children.map((row) => row.children[0].children[0].textContent.split(" ")[0]);
  const links = () => table.children.flatMap((row) => row.children[0].children.filter((child) => child.tag === "a"));
  assert.equal(app.nodes["version-filter"].disabled, true);
  await settle();
  await app.select("workspace", "1");
  await app.select("configuration", "3");
  assert.equal(app.nodes["version-filter"].value, "all");
  assert.deepEqual(numbers(), ["v10", "v4", "v2", "v1"]);
  assert.deepEqual(data.map(({ number }) => number), [2, 10, 1, 4]);
  const requests = app.requests.length;
  for (const [state, expected] of [["Published", "v2"], ["Archived", "v1"]]) {
    await app.select("version-filter", state);
    assert.deepEqual(numbers(), [expected]);
    assert.equal(links().length, 0);
  }
  await app.select("version-filter", "Draft");
  assert.deepEqual(numbers(), ["v10", "v4"]);
  assert.match(app.nodes["version-count"].textContent, /2 of 4/);
  const urls = links().map((link) => new URL(link.href, "http://localhost"));
  assert.deepEqual(urls.map((url) => Object.fromEntries(url.searchParams)), [
    { workspaceId: "1", configurationId: "3", versionId: "22", createdAt },
    { workspaceId: "1", configurationId: "3", versionId: "40", createdAt },
  ]);
  await app.nodes["control-language"].fire("click");
  assert.equal(app.nodes["version-filter"].value, "Draft");
  assert.deepEqual(links().map((link) => link.textContent), ["Открыть в Studio", "Открыть в Studio"]);
  assert.deepEqual(links().map((link) => new URL(link.href, "http://localhost").href), urls.map((url) => url.href));
  assert.match(app.nodes["version-count"].textContent, /2 из 4/);
  await app.select("version-filter", "all");
  assert.equal(table.children.length, 4);
  assert.equal(app.requests.length, requests);
});

test("zero matches is distinct from an empty Configuration and Refresh keeps the selected filter", async () => {
  const versions = `${base}/1/configurations/3/versions`;
  const app = populated();
  await settle();
  await app.select("workspace", "1");
  await app.select("configuration", "3");
  const requests = app.requests.length;
  await app.select("version-filter", "Archived");
  assert.match(app.nodes.versions.textContent, /No versions match the selected state/);
  assert.match(app.nodes["version-count"].textContent, /0 of 1/);
  assert.equal(app.nodes["version-filter"].disabled, false);
  await app.nodes["control-language"].fire("click");
  assert.match(app.nodes.versions.textContent, /Нет версий с выбранным состоянием/);
  assert.match(app.nodes["version-count"].textContent, /0 из 1/);
  await app.nodes["control-language"].fire("click");
  assert.equal(app.requests.length, requests);

  app.routes[versions] = [];
  await app.refresh();
  assert.equal(app.nodes["version-filter"].value, "Archived");
  assert.equal(app.nodes["version-filter"].disabled, true);
  assert.match(app.nodes.versions.textContent, /No versions in this configuration/);
  assert.match(app.nodes["version-count"].textContent, /^0 versions/);
  app.routes[versions] = [versionWithTimeouts(5, 3, "Archived"), versionWithTimeouts(6, 4, "Draft")];
  await app.refresh();
  assert.equal(app.nodes["version-filter"].value, "Archived");
  assert.match(app.nodes.versions.textContent, /v3 .*Archived/);
  assert.doesNotMatch(app.nodes.versions.textContent, /Draft/);
  app.routes[`${base}/1/configurations`] = [];
  await app.refresh();
  assert.equal(app.nodes["version-filter"].value, "all");
  assert.equal(app.nodes["version-filter"].disabled, true);
});

test("Refresh rejects unsupported rows even when the selected filter would hide them", async () => {
  const versions = `${base}/1/configurations/3/versions`;
  const app = populated();
  await settle();
  await app.select("workspace", "1");
  await app.select("configuration", "3");
  await app.select("version-filter", "Published");
  app.routes[versions] = [versionWithTimeouts(4, 2, "Published"), versionWithTimeouts(5, 3, "Validated")];
  await app.refresh();
  assert.match(app.nodes["data-status"].textContent, /Unsupported response/);
  assert.match(app.nodes.versions.textContent, /Data unavailable/);
  assert.equal(app.nodes["version-filter"].disabled, true);
  await app.select("version-filter", "all");
  assert.match(app.nodes.versions.textContent, /Data unavailable/);
});

test("changing Workspace immediately clears Draft links and resets the version filter", async () => {
  const pendingConfigurations = deferred();
  const draft = { ...versionWithTimeouts(4, 1, "Draft"), createdAt: "2026-01-02T03:04:05Z" };
  const app = populated({
    [`${base}/1/configurations/3/versions`]: [draft],
    [`${base}/2/configurations`]: () => pendingConfigurations.promise,
    [`${base}/2/configurations/8/versions`]: [versionWithTimeouts(6, 2, "Published", null, 8)],
  });
  await settle();
  await app.select("workspace", "1");
  await app.select("configuration", "3");
  await app.select("version-filter", "Draft");
  assert.match(app.nodes.versions.textContent, /Open in Studio/);

  const pending = app.select("workspace", "2");
  assert.equal(app.nodes["version-filter"].value, "all");
  assert.equal(app.nodes["version-filter"].disabled, true);
  assert.equal(app.nodes.versions.children[0].children[0].colSpan, 5);
  assert.doesNotMatch(app.nodes.versions.textContent, /Open in Studio/);
  pendingConfigurations.resolve([{ id: 8, workspaceId: 2, name: "other" }]);
  await pending;
  await app.select("configuration", "8");
  assert.equal(app.nodes["version-filter"].value, "all");
  assert.match(app.nodes.versions.textContent, /Published/);
});

test("an aborted Workspace load cannot clear a newer Configuration history or request it again", async () => {
  const late = deferred();
  const app = populated({
    [`${base}/1/configurations`]: () => late.promise,
    [`${base}/2/configurations`]: [{ id: 8, workspaceId: 2, name: "new" }],
    [`${base}/2/configurations/8/versions`]: [versionWithTimeouts(10, 4, "Draft", null, 8)],
  });
  await settle();
  const old = app.select("workspace", "1");
  await app.select("workspace", "2");
  await app.select("configuration", "8");
  await app.select("version-filter", "Draft");
  const requests = app.requests.length;
  late.resolve([{ id: 3, workspaceId: 1, name: "old" }]);
  await old;

  assert.equal(app.nodes.configuration.value, "8");
  assert.match(app.nodes.versions.textContent, /v4/);
  assert.equal(app.nodes["version-filter"].value, "Draft");
  assert.equal(app.nodes["version-filter"].disabled, false);
  assert.equal(app.requests.length, requests);
});

test("initial load is GET-only, empty is explicit, no polling, Refresh performs new reads", async () => {
  const app = start();
  assert.match(app.nodes["data-status"].textContent, /Loading/);
  assert.equal(app.nodes.browser.attributes["aria-busy"], "true");
  await settle();
  assert.equal(app.nodes["health-status"].textContent, "Available");
  assert.match(app.nodes["data-status"].textContent, /No workspaces/);
  assert.equal(app.nodes.workspace.disabled, true);
  assert.equal(app.nodes.refresh.disabled, false);
  assert.equal(app.timers.size, 0);
  assert.equal(app.requests.length, 2);
  await settle(); assert.equal(app.requests.length, 2);
  await app.refresh(); assert.equal(app.requests.length, 4);
  for (const request of app.requests) {
    assert.equal(request.options.method, "GET");
    assert.equal(request.options.mode, "same-origin");
    assert.equal(request.options.cache, "no-store");
    assert.equal(request.options.redirect, "error");
    assert.equal(request.options.body, undefined);
  }
});

test("nested selection and Refresh preserve IDs, show actual versions, never display secrets or raw JSON", async () => {
  const app = populated({
    [`${base}/1/configurations/3/versions`]: [{ id: 4, configurationId: 3, number: 2, state: "Published", listener: { host: "<svg onload=alert(1)>", port: 8080, tls: { certificateRef: "private-certificate", privateKeyRef: "private-key" } }, authentication: { secretRef: "private-auth" }, routing: { handlerRef: "private-route" }, updatedAt: "2026-11-15T08:00:00Z" }],
  });
  await settle();
  await app.select("workspace", "1"); await app.select("configuration", "3");
  assert.equal(app.nodes.configuration.value, "3");
  assert.match(app.nodes.versions.textContent, /v2 · ID 4Published<svg onload=alert\(1\)> \/ 8080/);
  assert.match(app.nodes["version-count"].textContent, /^1 versions/);
  assert.doesNotMatch(app.text(), /private-(certificate|key|auth|route)/);
  assert.equal(app.nodes.versions.children[0].children[2].children.length, 0, "host is only text, never parsed markup");
  await app.refresh();
  assert.equal(app.nodes.workspace.value, "1"); assert.equal(app.nodes.configuration.value, "3");
  assert.equal(app.requests.at(-1).url, `${base}/1/configurations/3/versions`);
  assert.ok(app.requests.every((r) => r.options.method === "GET"));
  app.routes[`${base}/1/configurations`] = [];
  await app.refresh();
  assert.equal(app.nodes.configuration.disabled, true);
  assert.equal(app.nodes.configuration.value, "");
  assert.doesNotMatch(app.nodes.versions.textContent, /Published/);
});

function dictionaryCopy(copy) {
  const key = JSON.stringify(copy);
  const at = languageScript.indexOf(key);
  assert.notEqual(at, -1, copy);
  const match = languageScript.slice(at + key.length).match(/^\s*[:,]\s*"((?:\\.|[^"\\])*)"/);
  assert.ok(match, copy);
  return JSON.parse(`"${match[1]}"`);
}

test("only identifiable Draft rows link to their exact Studio context, in either language", async () => {
  const versions = `${base}/1/configurations/3/versions`;
  const createdAt = "2026-01-02T03:04:05.123456789+05:00";
  const item = (id, state, time) => ({ ...versionWithTimeouts(id, id, state, {}), createdAt: time });
  const app = populated({ [versions]: [
    item(1, "Archived", createdAt), item(2, "Published", createdAt), item(3, "Draft", undefined),
    item(4, "Draft", "2026-02-31T00:00:00Z"), item(5, "Draft", createdAt),
    item(6, "Published", "2026-02-31T00:00:00Z"), item(7, "Archived", "2026-02-31T00:00:00Z"),
  ] });
  await settle();
  await app.select("workspace", "1"); await app.select("configuration", "3");
  const rowLinks = (id) => app.nodes.versions.children
    .find((row) => row.children[0].children[0].textContent.endsWith("ID " + id))
    .children[0].children.filter((child) => child.tag === "a");
  for (const id of [7, 6, 4, 3]) assert.equal(rowLinks(id).length, 0);
  const actions = app.nodes.versions.children.flatMap((row) => row.children[0].children.filter((child) => child.tag === "a"));
  assert.equal(actions.length, 3);
  const [action, published, archived] = actions;
  assert.equal(action.textContent, "Open in Studio");
  assert.equal(published.textContent, "Source preview");
  assert.equal(archived.textContent, "Source preview");
  const url = new URL(action.href, "http://localhost");
  const publishedUrl = new URL(published.href, "http://localhost");
  const archivedUrl = new URL(archived.href, "http://localhost");
  assert.equal(url.pathname, "/");
  assert.equal(publishedUrl.pathname, "/");
  assert.equal(archivedUrl.pathname, "/");
  assert.deepEqual([...url.searchParams.entries()], [
    ["workspaceId", "1"], ["configurationId", "3"], ["versionId", "5"], ["createdAt", createdAt],
  ]);
  assert.deepEqual([...publishedUrl.searchParams.entries()], [
    ["sourcePreview", "1"], ["workspaceId", "1"], ["configurationId", "3"], ["versionId", "2"], ["createdAt", createdAt],
  ]);
  assert.deepEqual([...archivedUrl.searchParams.entries()], [
    ["sourcePreview", "1"], ["workspaceId", "1"], ["configurationId", "3"], ["versionId", "1"], ["createdAt", createdAt],
  ]);
  const count = app.requests.length;
  const sourcePreviewRu = dictionaryCopy("Source preview");
  await app.nodes["control-language"].fire("click");
  assert.equal(action.textContent, "Открыть в Studio");
  assert.equal(published.textContent, sourcePreviewRu);
  assert.equal(archived.textContent, sourcePreviewRu);
  assert.equal(new URL(action.href, "http://localhost").href, url.href);
  assert.equal(new URL(published.href, "http://localhost").href, publishedUrl.href);
  assert.equal(new URL(archived.href, "http://localhost").href, archivedUrl.href);
  assert.equal(app.requests.length, count);
  assert.ok(app.requests.every(({ options }) => options.method === "GET"));
});

test("source preview stays on the same immutable row and does nothing until the link is clicked", async () => {
  const versions = `${base}/1/configurations/3/versions`;
  const createdAt = "2026-01-02T03:04:05.123456789+05:00";
  const canary = "https://canary.example/raw?q=CANARY-QUERY CANARY-AUTH CANARY-CERTREF CANARY-HANDLER CANARY-METADATA";
  const item = (id, state) => ({
    id, configurationId: 3, number: id, state, createdAt, updatedAt: "2026-04-04T00:00:00Z",
    listener: { host: "::1", port: 8080 },
    sourceUrl: canary, authorization: "CANARY-AUTH", certificateRef: "CANARY-CERTREF",
    handlerRef: "CANARY-HANDLER", metadata: "CANARY-METADATA",
  });
  const app = populated({ [versions]: [item(5, "Draft"), item(2, "Published"), item(1, "Archived")] });
  await settle();
  await app.select("workspace", "1"); await app.select("configuration", "3");
  const table = app.nodes.versions;
  const row = (id) => table.children.find((entry) => entry.children[0].children[0].textContent.endsWith("ID " + id));
  const linkOf = (id) => row(id).children[0].children.find((child) => child.tag === "a");
  const entries = (id) => [...new URL(linkOf(id).href, "http://localhost").searchParams.entries()];
  assert.equal(table.children.length, 3);
  for (const entry of table.children) assert.equal(entry.children.length, 5);
  assert.deepEqual(entries(5), [
    ["workspaceId", "1"], ["configurationId", "3"], ["versionId", "5"], ["createdAt", createdAt],
  ]);
  assert.equal(linkOf(5).textContent, "Open in Studio");
  const publishedHref = new URL(linkOf(2).href, "http://localhost").href;
  const archivedHref = new URL(linkOf(1).href, "http://localhost").href;
  assert.deepEqual(entries(2), [
    ["sourcePreview", "1"], ["workspaceId", "1"], ["configurationId", "3"], ["versionId", "2"], ["createdAt", createdAt],
  ]);
  assert.deepEqual(entries(1), [
    ["sourcePreview", "1"], ["workspaceId", "1"], ["configurationId", "3"], ["versionId", "1"], ["createdAt", createdAt],
  ]);
  assert.doesNotMatch(app.text(), /CANARY|canary\.example|authorization|certificateRef|handlerRef|metadata|source-preview/);
  assert.doesNotMatch(publishedHref + archivedHref, /CANARY|canary|authorization|certificateRef|handlerRef|metadata/);
  const count = app.requests.length;
  for (const id of [5, 2, 1]) {
    const link = linkOf(id);
    const href = link.href;
    assert.equal(link.listeners.click, undefined);
    await link.click();
    assert.equal(link.href, href);
  }
  assert.equal(app.requests.length, count);
  assert.ok(app.requests.every((request) => request.options.method === "GET" && request.options.body === undefined &&
    (request.url === "/health" || request.url.startsWith("/api/"))));
  await app.select("version-filter", "Published");
  assert.equal(table.children.length, 1);
  assert.equal(row(2).children.length, 5);
  assert.equal(linkOf(2).textContent, "Source preview");
  assert.equal(new URL(linkOf(2).href, "http://localhost").href, publishedHref);
  await app.nodes["control-language"].fire("click");
  assert.equal(linkOf(2).textContent, dictionaryCopy("Source preview"));
  assert.equal(new URL(linkOf(2).href, "http://localhost").href, publishedHref);
  await app.select("version-filter", "Archived");
  assert.equal(table.children.length, 1);
  assert.equal(linkOf(1).textContent, dictionaryCopy("Source preview"));
  assert.equal(new URL(linkOf(1).href, "http://localhost").href, archivedHref);
  await app.select("version-filter", "Draft");
  assert.equal(table.children.length, 1);
  assert.equal(linkOf(5).textContent, "Открыть в Studio");
  assert.deepEqual(entries(5), [
    ["workspaceId", "1"], ["configurationId", "3"], ["versionId", "5"], ["createdAt", createdAt],
  ]);
  assert.equal(app.requests.length, count);
  assert.ok(app.requests.every((request) => request.options.method === "GET" && request.options.body === undefined));
});

test("empty nested lists and missing listener/timestamp are honest unavailable states", async () => {
  const app = populated({ [`${base}/1/configurations/3/versions`]: [] });
  await settle(); await app.select("workspace", "2");
  assert.match(app.nodes.configuration.textContent, /No configurations/);
  await app.select("workspace", "1"); await app.select("configuration", "3");
  assert.match(app.nodes.versions.textContent, /No versions/);
  assert.equal(app.nodes.versions.children[0].children[0].colSpan, 5);
  app.routes[`${base}/1/configurations/3/versions`] = [{ id: 4, configurationId: 3, number: 1, state: "Draft" }];
  await app.refresh();
  assert.match(app.nodes.versions.textContent, /DraftUnavailableUnavailable/);
});

test("saved timeouts use each version's values and include all valid range boundaries", async () => {
  const versions = `${base}/1/configurations/3/versions`;
  const app = populated({ [versions]: [
    versionWithTimeouts(4, 1, "Archived", { handshakeSeconds: 1, readSeconds: 0, writeSeconds: 1, idleSeconds: 0 }),
    versionWithTimeouts(5, 2, "Published", { handshakeSeconds: 300, readSeconds: 86400, writeSeconds: 300, idleSeconds: 86400 }),
    versionWithTimeouts(6, 3, "Draft", { handshakeSeconds: 37, readSeconds: 41, writeSeconds: 53, idleSeconds: 97 }),
  ] });
  await settle();
  await app.select("workspace", "1");
  const before = app.requests.length;
  await app.select("configuration", "3");
  assert.deepEqual(app.requests.slice(before).map(({ url, options }) => [url, options.method]), [[versions, "GET"]]);
  const rows = app.nodes.versions.children;
  assert.deepEqual(rows.map((row) => row.children[1].textContent), ["Draft", "Published", "Archived"]);
  assert.deepEqual([...rows].reverse().map(timeoutLines), [
    ["Handshake: 1 s", "Read: 0 s (off)", "Write: 1 s", "Idle: 0 s (off)"],
    ["Handshake: 300 s", "Read: 86400 s", "Write: 300 s", "Idle: 86400 s"],
    ["Handshake: 37 s", "Read: 41 s", "Write: 53 s", "Idle: 97 s"],
  ]);
});

test("saved timeouts handle absent blocks and validate each field independently", async () => {
  const versions = `${base}/1/configurations/3/versions`;
  const app = populated({ [versions]: [
    { id: 4, number: 1, state: "Draft", configurationId: 3, listener: null },
    versionWithTimeouts(5, 2, "Draft", undefined),
    versionWithTimeouts(6, 3, "Draft", null),
    versionWithTimeouts(7, 4, "Draft", []),
    versionWithTimeouts(8, 5, "Draft", { handshakeSeconds: 0, readSeconds: -1, writeSeconds: 0, idleSeconds: -1 }),
    versionWithTimeouts(9, 6, "Draft", { handshakeSeconds: 301, readSeconds: 86401, writeSeconds: 301, idleSeconds: 86401 }),
    versionWithTimeouts(10, 7, "Draft", { handshakeSeconds: 1.5, readSeconds: 0, writeSeconds: "53", idleSeconds: null }),
    versionWithTimeouts(11, 8, "Draft", { handshakeSeconds: 37, readSeconds: false, idleSeconds: 97 }),
  ] });
  await settle();
  await app.select("workspace", "1");
  await app.select("configuration", "3");
  const rows = [...app.nodes.versions.children].reverse();
  const unavailable = ["Handshake: Unavailable", "Read: Unavailable", "Write: Unavailable", "Idle: Unavailable"];
  assert.equal(rows.length, 8);
  assert.deepEqual(rows.slice(0, 6).map(timeoutLines), Array(6).fill(unavailable));
  assert.deepEqual(timeoutLines(rows[6]), ["Handshake: Unavailable", "Read: 0 s (off)", "Write: Unavailable", "Idle: Unavailable"]);
  assert.deepEqual(timeoutLines(rows[7]), ["Handshake: 37 s", "Read: Unavailable", "Write: Unavailable", "Idle: 97 s"]);
  assert.equal(rows[7].children[2].textContent, "::1 / 8080");
});

test("Refresh replaces saved values and a late versions response cannot overwrite a new Configuration", async () => {
  const first = `${base}/1/configurations/3/versions`;
  const second = `${base}/1/configurations/8/versions`;
  const app = populated({
    [`${base}/1/configurations`]: [{ id: 3, workspaceId: 1, name: "first" }, { id: 8, workspaceId: 1, name: "second" }],
    [first]: [versionWithTimeouts(4, 1, "Draft", { handshakeSeconds: 37 })],
    [second]: [versionWithTimeouts(9, 1, "Draft", { handshakeSeconds: 47 }, 8)],
  });
  await settle();
  await app.select("workspace", "1");
  await app.select("configuration", "3");
  assert.equal(timeoutLines(app.nodes.versions.children[0])[0], "Handshake: 37 s");

  await app.select("version-filter", "Draft");
  app.routes[first] = [versionWithTimeouts(4, 1, "Draft", { handshakeSeconds: 53 })];
  await app.refresh();
  assert.equal(app.nodes.configuration.value, "3");
  assert.equal(app.nodes["version-filter"].value, "Draft");
  assert.equal(timeoutLines(app.nodes.versions.children[0])[0], "Handshake: 53 s");

  const late = deferred();
  app.routes[first] = () => late.promise;
  const pending = app.refresh();
  await settle();
  assert.match(app.nodes.versions.textContent, /Loading versions/);
  assert.equal(app.nodes.versions.children[0].children[0].colSpan, 5);
  assert.doesNotMatch(app.nodes.versions.textContent, /53 s/);
  assert.equal(app.nodes["version-filter"].disabled, true);
  await app.select("configuration", "8");
  late.resolve([versionWithTimeouts(4, 1, "Draft", { handshakeSeconds: 89 })]);
  await pending;
  assert.equal(app.nodes.configuration.value, "8");
  assert.equal(app.nodes["version-filter"].value, "all");
  assert.equal(app.nodes["version-filter"].disabled, false);
  assert.equal(timeoutLines(app.nodes.versions.children[0])[0], "Handshake: 47 s");
  assert.doesNotMatch(app.nodes.versions.textContent, /89 s/);
});

test("health failures never imply runtime availability and do not hide successful workspace reads", async () => {
  for (const bad of [new TypeError("private-health-failure"), { status: "running", secretRef: "private-health-data" }, response({}, 503)]) {
    const app = populated({ "/health": bad }); await settle();
    assert.notEqual(app.nodes["health-status"].textContent, "Available");
    assert.match(app.nodes.workspace.textContent, /workspace · ID 1/);
    assert.doesNotMatch(app.text(), /private-health|running/);
    assert.match(app.nodes["workspace-meta"].textContent, /2 workspaces/);
  }
});

test("a hanging health check cannot turn completed workspace data into a data timeout", async () => {
  const app = populated({ "/health": ({ signal }) => new Promise((_, reject) => signal.addEventListener("abort", () => reject(new Error("aborted")))) });
  await settle();
  assert.match(app.nodes["data-status"].textContent, /Data loaded/);
  assert.equal(app.timers.size, 1, "completed data cycle has cancelled its deadline; only health remains");
  for (const callback of [...app.timers.values()]) callback();
  await settle();
  assert.match(app.nodes["health-status"].textContent, /Not confirmed/);
  assert.match(app.nodes["data-status"].textContent, /Data loaded/);
  assert.match(app.nodes.workspace.textContent, /workspace · ID 1/);
  assert.equal(app.nodes.refresh.disabled, false);
});

test("duplicate IDs reject the whole entity response without partial rendering", async () => {
  const app = start({ [base]: [{ id: 1, name: "first-duplicate" }, { id: 1, name: "second-duplicate" }] });
  await settle();
  assert.match(app.nodes["data-status"].textContent, /Unsupported/);
  assert.doesNotMatch(app.text(), /first-duplicate|second-duplicate/);
  assert.equal(app.nodes.workspace.disabled, true);
});

for (const [label, bad, message] of [
  ["offline", new TypeError("do-not-display-private-network-error"), /Offline \/ unreachable/],
  ["HTTP error", response({ secretRef: "do-not-display-secret" }, 500), /HTTP 500/],
  ["unsupported shape", { secretRef: "do-not-display-secret" }, /Unsupported response/],
  ["unsupported content type", response([], 200, "text/html"), /Unsupported response/],
  ["malformed JSON", { ok: true, status: 200, headers: { get: () => "application/json" }, json: async () => { throw new Error("do-not-display-private-json"); } }, /Unsupported response/],
]) {
  test(`${label} clears previous values and does not reveal raw errors`, async () => {
    const app = populated(); await settle(); await app.select("workspace", "1"); await app.select("configuration", "3");
    app.routes[base] = bad; await app.refresh();
    assert.match(app.nodes["data-status"].textContent, message);
    assert.doesNotMatch(app.text(), /do-not-display|Published|listener · ID/);
    assert.equal(app.nodes.workspace.disabled, true);
    assert.equal(app.nodes.configuration.disabled, true);
    assert.equal(app.nodes.refresh.disabled, false);
    assert.equal(app.nodes["health-status"].textContent, "Available", "independent health is not Runtime/data status");
  });
}

test("unsafe uint64 IDs reject entire affected list before display or dependent requests", async () => {
  const unsafe = JSON.parse("18446744073709551615");
  const app = start({ [base]: [{ id: 1, name: "valid-but-no-partial-render" }, { id: unsafe, name: "unsafe-name" }] });
  await settle();
  assert.match(app.nodes["data-status"].textContent, /Unsupported/);
  assert.doesNotMatch(app.text(), /unsafe-name|valid-but-no-partial-render|184467/);
  assert.equal(app.requests.filter((r) => r.url.startsWith(base)).length, 1);
  for (const [key, value] of [["id", unsafe], ["workspaceId", unsafe], ["workspaceId", 2]]) {
    app.routes[base] = [{ id: 1, name: "workspace" }]; await app.refresh();
    app.routes[`${base}/1/configurations`] = [{ id: 3, workspaceId: 1, name: "bad-configuration", [key]: value }];
    await app.select("workspace", "1");
    assert.match(app.nodes["data-status"].textContent, /Unsupported/);
    assert.doesNotMatch(app.text(), /bad-configuration/);
    assert.ok(!app.requests.some((r) => r.url.includes("/versions")));
  }
});

test("invalid versions, parent mismatches and unsafe IDs never produce partial tables", async () => {
  const app = populated(); await settle(); await app.select("workspace", "1");
  for (const override of [{ id: Number.MAX_SAFE_INTEGER + 1 }, { configurationId: 99 }, { state: "Running" }, { number: 4294967296 }, { listener: { host: "host", port: -1 } }]) {
    app.routes[`${base}/1/configurations/3/versions`] = [
      { id: 4, configurationId: 3, number: 1, state: "Draft" },
      { id: 5, configurationId: 3, number: 2, state: "Published", ...override },
    ];
    await app.select("configuration", "3");
    assert.match(app.nodes["data-status"].textContent, /Unsupported/);
    assert.doesNotMatch(app.nodes.versions.textContent, /Draft|Published|Running/);
  }
});

test("late response for old selection cannot replace new workspace data", async () => {
  const late = deferred();
  const app = populated({ [`${base}/1/configurations`]: () => late.promise, [`${base}/2/configurations`]: [{ id: 8, workspaceId: 2, name: "current" }] });
  await settle();
  app.nodes.workspace.value = "1";
  const old = app.nodes.workspace.fire("change");
  await settle(); await app.select("workspace", "2");
  late.resolve([{ id: 3, workspaceId: 1, name: "stale" }]); await old;
  assert.match(app.nodes.configuration.textContent, /current/);
  assert.doesNotMatch(app.nodes.configuration.textContent, /stale/);
  assert.equal(app.nodes.refresh.disabled, false);
});

test("focused manual Refresh restores focus after disabling and ignores duplicate activation", async () => {
  const app = start();
  await settle();
  const { document, nodes, requests } = app;
  const response = deferred();
  app.routes[base] = () => response.promise;
  nodes.refresh.focus();
  const before = requests.length;
  const pending = app.refresh();
  assert.equal(document.activeElement, document.body);
  assert.equal(nodes.refresh.disabled, true);
  await app.refresh();
  assert.equal(requests.length - before, 2);
  response.resolve([]);
  await pending;
  assert.equal(document.activeElement, nodes.refresh);
  assert.equal(nodes.refresh.disabled, false);
});

test("Refresh restores after a browser defers the blur caused by disabling", async () => {
  const app = start();
  await settle();
  const { document, nodes } = app;
  const response = deferred();
  document.delayDisabledBlur = true;
  app.routes[base] = () => response.promise;
  nodes.refresh.focus();
  const pending = app.refresh();
  assert.equal(document.activeElement, nodes.refresh);
  document.activeElement = document.body;
  await nodes.refresh.fire("blur", { relatedTarget: null });
  response.resolve([]);
  await pending;
  assert.equal(document.activeElement, nodes.refresh);
});

test("Refresh keeps intervening focus and does not restore after a later blur or outside pointer", async () => {
  for (const exit of ["focus", "focus-and-blur", "pointer"]) {
    const app = start();
    await settle();
    const { document, nodes, documentEvent } = app;
    const response = deferred();
    app.routes[base] = () => response.promise;
    nodes.refresh.focus();
    const pending = app.refresh();
    if (exit === "pointer") {
      documentEvent("pointerdown", document.body);
    } else {
      nodes["control-language"].focus();
      if (exit === "focus-and-blur") document.activeElement = document.body;
    }
    response.resolve([]);
    await pending;
    assert.equal(document.activeElement, exit === "focus" ? nodes["control-language"] : document.body, exit);
  }
});

test("Refresh can restore after an error but a superseded request cannot reclaim focus", async () => {
  const app = populated();
  await settle();
  const { document, nodes } = app;
  app.routes[base] = new Error("offline");
  nodes.refresh.focus();
  await app.refresh();
  assert.equal(document.activeElement, nodes.refresh);
  const response = deferred();
  app.routes[base] = () => response.promise;
  const pending = app.refresh();
  await app.select("configuration", "");
  response.resolve([]);
  await pending;
  assert.equal(document.activeElement, document.body);
});

test("request deadline aborts pending fetch and offers manual retry without automatic requests", async () => {
  const app = start({ [base]: ({ signal }) => new Promise((_, reject) => signal.addEventListener("abort", () => reject(new Error("aborted")))) });
  await settle();
  assert.equal(app.nodes.refresh.disabled, true);
  for (const callback of [...app.timers.values()]) callback();
  await settle();
  assert.match(app.nodes["data-status"].textContent, /timed out/);
  assert.doesNotMatch(app.nodes.workspace.textContent, /Loading/);
  assert.equal(app.nodes.refresh.disabled, false);
  assert.equal(app.requests.length, 2);
  app.routes[base] = [];
  await app.refresh();
  assert.match(app.nodes["data-status"].textContent, /No workspaces/);
});

test("locale updates loaded Dashboard rows, selections and feedback without network requests", async () => {
  const storage = new Map([["uwp-control-language", "ru"]]);
  const app = start({
    [base]: [{ id: 1, name: "Published" }],
    [`${base}/1/configurations`]: [{ id: 3, workspaceId: 1, name: "Draft" }],
    [`${base}/1/configurations/3/versions`]: [{ id: 4, configurationId: 3, number: 2, state: "Published",
      listener: { host: "::1", port: 8080, timeouts: { handshakeSeconds: 37, readSeconds: 0, writeSeconds: null, idleSeconds: 97 } },
      updatedAt: "2026-11-15T08:00:00Z" }],
  }, storage);
  await settle();
  await app.select("workspace", "1");
  await app.select("configuration", "3");
  const { nodes, document, requests } = app;
  assert.equal(document.documentElement.lang, "ru");
  assert.equal(nodes.refresh.getAttribute("aria-label"), "Обновить");
  assert.equal(nodes.refresh.getAttribute("data-tooltip"), "Обновить");
  const row = nodes.versions.children[0];
  const option = nodes.workspace.options[1];
  const before = requests.length;
  const russianDate = row.children[3].textContent;
  assert.match(nodes["health-status"].textContent, /Доступно/);
  assert.match(nodes["version-count"].textContent, /Версий в выбранной конфигурации: 1/);
  assert.equal(row.children[1].textContent, "Опубликовано");
  const russianTimeouts = ["Рукопожатие: 37 с", "Чтение: 0 с (отключён)", "Запись: Недоступно", "Бездействие: 97 с"];
  assert.deepEqual(timeoutLines(row), russianTimeouts);
  await app.nodes["control-language"].fire("click");
  assert.equal(row.children[1].textContent, "Published");
  assert.deepEqual(timeoutLines(row), ["Handshake: 37 s", "Read: 0 s (off)", "Write: Unavailable", "Idle: 97 s"]);
  assert.notEqual(row.children[3].textContent, russianDate);
  await app.nodes["control-language"].fire("click");
  assert.equal(row.children[3].textContent, russianDate);
  assert.deepEqual(timeoutLines(row), russianTimeouts);
  assert.equal(nodes.versions.children[0], row);
  assert.equal(nodes.workspace.options[1], option);
  assert.equal(option.textContent, "Published · ID 1");
  assert.equal(nodes.configuration.options[1].textContent, "Draft · ID 3");
  assert.equal(nodes.workspace.value, "1");
  assert.equal(nodes.configuration.value, "3");
  assert.equal(row.children[2].textContent, "::1 / 8080");
  assert.equal(requests.length, before);
  assert.equal(storage.get("uwp-control-language"), "ru");
});

test("version cell shows only a redacted HTTP handler count and keeps five columns", async () => {
  const versions = `${base}/1/configurations/3/versions`;
  const createdAt = "2026-01-02T03:04:05.123456789+05:00";
  const canary = "CANARY-URL CANARY-QUERY CANARY-AUTH CANARY-SECRET";
  const item = (id, number, state, handlerSummary, extra = {}) => ({
    id, configurationId: 3, number, state, updatedAt: "2026-04-04T00:00:00Z",
    listener: { host: "::1", port: 8080 }, ...extra, ...(handlerSummary === undefined ? {} : { handlerSummary }),
  });
  const data = [
    item(22, 10, "Draft", { type: "http-request-reply", count: 1 }, { createdAt, handlers: [{ url: "https://canary.example/secret?q=CANARY-QUERY", authorization: "CANARY-AUTH" }] }),
    item(23, 16, "Draft", { type: "http-request-reply", count: 16 }, { createdAt }),
    item(4, 2, "Published", { count: 1, type: "http-request-reply" }),
    item(5, 20, "Published", { type: "http-request-reply", count: 16 }),
    item(81, 1, "Archived", { type: "http-request-reply", count: 1 }),
    item(82, 18, "Archived", { type: "http-request-reply", count: 16 }),
    item(90, 9, "Published"),
    item(30, 3, "Published", null, { note: canary }),
    item(31, 11, "Archived", { type: "http-request-reply-CANARY-URL", count: 1 }),
    item(32, 6, "Draft", { type: "http-request-reply", count: 0 }),
    item(33, 7, "Published", { type: "http-request-reply", count: 2, url: "https://canary.example/?q=CANARY-QUERY", authorization: "CANARY-AUTH", secret: "CANARY-SECRET" }),
    item(34, 8, "Published", { type: "http-request-reply", count: 17 }),
  ];
  const app = populated({ [versions]: data });
  await settle();
  await app.select("workspace", "1");
  await app.select("configuration", "3");
  const table = app.nodes.versions;
  const row = (number) => table.children.find((entry) => entry.children[0].children[0].textContent.endsWith("ID " + data.find((version) => version.number === number).id));
  const summary = (entry) => entry.children[0].children.find((child) => child.tag === "div");
  const linkOf = (entry) => entry.children[0].children.find((child) => child.tag === "a");
  assert.equal(table.children.length, data.length);
  for (const entry of table.children) {
    assert.equal(entry.children.length, 5);
    assert.equal(entry.children[1].className, "version-state");
    assert.equal(entry.children[1].children.length, 1);
    assert.equal(entry.children[1].children[0].tag, "span");
    assert.equal(entry.children[1].children[0].className, "badge");
  }
  for (const [number, count] of [[10, 1], [16, 16], [2, 1], [20, 16], [1, 1], [18, 16]]) {
    assert.equal(summary(row(number)).textContent, `HTTP message handlers: ${count}`);
  }
  assert.equal(summary(row(9)), undefined);
  assert.equal(row(9).children[0].children.length, 1);
  assert.doesNotMatch(row(9).children[0].textContent, /HTTP message|unavailable|недоступн/i);
  for (const number of [3, 11, 6, 7, 8]) {
    assert.equal(summary(row(number)).textContent, "HTTP message handler summary is unavailable.");
  }
  const draftRow = row(10);
  const kids = draftRow.children[0].children;
  assert.ok(kids.findIndex((child) => child.tag === "a") < kids.findIndex((child) => child.tag === "div"));
  const url = new URL(linkOf(draftRow).href, "http://localhost");
  assert.equal(url.pathname, "/");
  assert.deepEqual(Object.fromEntries(url.searchParams), {
    workspaceId: "1", configurationId: "3", versionId: "22", createdAt,
  });
  assert.equal(linkOf(row(16)).textContent, "Open in Studio");
  assert.doesNotMatch(app.text(), /CANARY|canary\.example|authorization|http-request-reply/);
  const requests = app.requests.length;
  await app.select("version-filter", "Draft");
  assert.deepEqual(table.children.map((entry) => entry.children[0].children[0].textContent.split(" ")[0]), ["v16", "v10", "v6"]);
  assert.equal(summary(row(16)).textContent, "HTTP message handlers: 16");
  assert.equal(summary(row(10)).textContent, "HTTP message handlers: 1");
  assert.equal(summary(row(6)).textContent, "HTTP message handler summary is unavailable.");
  assert.equal(linkOf(row(10)).textContent, "Open in Studio");
  assert.equal(table.children.every((entry) => entry.children.length === 5), true);
  await app.select("version-filter", "Published");
  assert.equal(summary(row(20)).textContent, "HTTP message handlers: 16");
  assert.equal(summary(row(9)), undefined);
  await app.select("version-filter", "Archived");
  assert.equal(summary(row(18)).textContent, "HTTP message handlers: 16");
  assert.equal(summary(row(1)).textContent, "HTTP message handlers: 1");
  assert.equal(summary(row(11)).textContent, "HTTP message handler summary is unavailable.");
  await app.nodes["control-language"].fire("click");
  await app.select("version-filter", "all");
  assert.equal(summary(row(10)).textContent, "HTTP-обработчики сообщений: 1");
  assert.equal(summary(row(20)).textContent, "HTTP-обработчики сообщений: 16");
  assert.equal(summary(row(1)).textContent, "HTTP-обработчики сообщений: 1");
  assert.equal(summary(row(3)).textContent, "Сводка HTTP-обработчиков сообщений недоступна.");
  assert.equal(summary(row(9)), undefined);
  assert.equal(linkOf(row(10)).textContent, "Открыть в Studio");
  assert.equal(new URL(linkOf(row(16)).href, "http://localhost").href, new URL(`/?workspaceId=1&configurationId=3&versionId=23&createdAt=${encodeURIComponent(createdAt)}`, "http://localhost").href);
  assert.equal(table.children[0].children.length, 5);
  assert.doesNotMatch(app.text(), /CANARY|canary\.example|authorization|http-request-reply/);
  assert.equal(app.requests.length, requests);
  assert.ok(app.requests.every((request) => request.options.method === "GET"));
});

test("restoring a Dashboard from the back-forward cache applies the newest preference in place", async () => {
  const storage = new Map();
  const app = start({}, storage);
  await settle();
  const count = app.requests.length;
  storage.set("uwp-control-language", "ru");
  app.windowEvents.pageshow({ persisted: true });
  assert.equal(app.document.documentElement.lang, "ru");
  assert.equal(app.nodes["control-language-code"].textContent, "RU");
  assert.match(app.nodes["data-status"].textContent, /абочих областей нет/);
  assert.equal(app.requests.length, count);
});
