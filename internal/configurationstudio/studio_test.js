"use strict";
// Run: node --test internal/configurationstudio/studio_test.js (no npm).
const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const script = fs.readFileSync(path.join(__dirname, "assets/studio.js"), "utf8");
const languageScript = fs.readFileSync(path.join(__dirname, "assets/control-language.js"), "utf8");
const base = "/api/v1/workspaces";
const timeoutIDs = ["timeout-handshake", "timeout-read", "timeout-write", "timeout-idle"];
class Element {
  constructor() {
    this.value = ""; this.textContent = ""; this.hidden = false; this.disabled = false;
    this.listeners = {}; this.children = []; this.attributes = {};
  }
  addEventListener(event, callback) { (this.listeners[event] ||= []).push(callback); }
  setAttribute(name, value) { this.attributes[name] = value; }
  removeAttribute(name) { delete this.attributes[name]; }
  focus() { this.focused = true; }
  getClientRects() { return this.hidden ? [] : [{}]; }
  append(...nodes) { this.children.push(...nodes); }
  replaceChildren(...nodes) { this.children = nodes; this.value = ""; }
  appendChild(node) { this.children.push(node); return node; }
  removeChild(node) {
    const index = this.children.indexOf(node);
    if (index < 0) throw new Error("not a child");
    this.children.splice(index, 1);
    return node;
  }
  get firstChild() { return this.children[0] || null; }
  removeEventListener(event, callback) {
    const list = this.listeners[event];
    if (!list) return;
    const index = list.indexOf(callback);
    if (index >= 0) list.splice(index, 1);
  }
  fire(event, details = {}) {
    let result;
    for (const callback of this.listeners[event] || []) result = callback({ currentTarget: this, preventDefault() { this.defaultPrevented = true; }, ...details });
    return result;
  }
}
const reply = (payload, status = 200) => ({ status, json: async () => payload });
const deferred = () => { let resolve; const promise = new Promise((yes) => { resolve = yes; }); return { resolve, promise }; };
async function settle() { for (let i = 0; i < 8; i++) await new Promise(setImmediate); }
function start(route, storage = new Map(), origin = "http://localhost") {
  const ids = ["studio-confirmation", "confirmation-cancel", "confirmation-accept", "confirmation-title", "confirmation-message", "confirmation-warning", "navigation-toggle", "control-language", "control-language-code", "configuration-form", "creation-mode", "existing-workspace", "existing-configuration", "submit-button", "flow-status", "result", "result-heading", "result-url-warning", "result-state", "result-version", "result-url", "reload-lists", "workspace-name", "configuration-name", "listener-host", "listener-host-error", "listener-port", "listener-port-error", "list-status", "existing-resources", "configuration-choice", "workspace-fields", "configuration-fields", "listener-fields", "result-url-row", "start-another", "existing-draft", "draft-fields", "draft-status", "reload-draft", "publish-draft", "draft-section", "timeout-fields", "create-draft-only", "tls-fields", "api-key-fields", "certificate-ref", "private-key-ref", "api-key-ref", "timeout-handshake", "timeout-read", "timeout-write", "timeout-idle"];
  ids.push(...timeoutIDs.map((id) => `${id}-error`));
  ids.push("open-created-draft", "check-saved-version", "workspace-name-error", "configuration-name-error", "retry-configurations");
  ids.push("draft-section-save-note", "message-handlers-fields", "message-handlers-heading",
    "message-handlers-status", "message-handlers-details", "message-handler-add-slot");
  ids.push("studio-editor-panel", "source-preview-panel", "source-preview-status", "source-preview-details", "source-preview-copy");
  const nodes = Object.fromEntries(ids.map((id) => [id, Object.assign(new Element(), { id })]));
  nodes["source-preview-panel"].hidden = true;
  nodes["source-preview-copy"].disabled = true;
  nodes["studio-editor-panel"].inert = false;
  nodes["message-handlers-heading"].textContent = "HTTP message handlers";
  nodes["message-handlers-heading"].setAttribute("data-i18n", "");
  nodes["retry-configurations"].textContent = "Retry Configurations";
  nodes["retry-configurations"].setAttribute("data-i18n", "");
  nodes["open-created-draft"].textContent = "Open created Draft";
  nodes["open-created-draft"].setAttribute("data-i18n", "");
  nodes["check-saved-version"].textContent = "Check saved version";
  nodes["check-saved-version"].setAttribute("data-i18n", "");
  Object.assign(nodes["creation-mode"], { value: "new-workspace" });
  nodes["workspace-name"].value = "Workspace"; nodes["configuration-name"].value = "Configuration";
  nodes["listener-host"].value = "127.0.0.1"; nodes["listener-port"].value = "8080";
  const requests = [], timers = new Map(), confirms = [], windowEvents = {}; let timerID = 0;
  const decisions = [], documentEvents = {}, navigationAttempts = [];
  const navigation = { fail: false };
  let resumeOperator = null;
  const confirmation = nodes["studio-confirmation"];
  confirmation.open = false;
  nodes["navigation-toggle"].hidden = true;
  confirmation.showModal = () => {
    assert.equal(confirmation.open, false);
    confirmation.open = true;
    confirms.push(nodes["confirmation-message"].textContent);
    if (navigation.autoConfirm !== false) {
      const choice = decisions.length ? decisions.shift() : true;
      queueMicrotask(() => nodes[choice ? "confirmation-accept" : "confirmation-cancel"].fire("click"));
    }
  };
  confirmation.close = () => { confirmation.open = false; };
  const location = new URL(origin);
  const replaceHistory = [];
  const environment = vm.createContext({
    URL,
    encodeURIComponent,
    ...(location.searchParams.has("sourcePreview") ? { UWPOperator: { onResume(callback) { resumeOperator = callback; }, send(url, options) { return environment.fetch(url, options); } } } : {}),
    window: {
      history: { state: null, replaceState(_state, _title, url) {
        location.href = url.href;
        replaceHistory.push(location.href);
      } },
      location: Object.assign(location, { assign(url) {
        navigationAttempts.push(url);
        if (navigation.fail) throw new Error("navigation failed");
      } }),
      addEventListener: (event, callback) => { windowEvents[event] = callback; },
    },
    document: {
      documentElement: {},
      addEventListener: (event, callback) => { documentEvents[event] = callback; },
      getElementById: (id) => nodes[id],
      createElement: (tagName) => Object.assign(new Element(), { tagName }),
      querySelectorAll(selector) {
        const visit = (node) => [node, ...node.children.flatMap(visit)];
        return Object.values(nodes).flatMap(visit).filter((node) => Object.hasOwn(node.attributes, selector.slice(1, -1)));
      },
    },
    localStorage: { getItem: (key) => storage.get(key), setItem: (key, value) => storage.set(key, value) },
    AbortController,
    setTimeout: (callback) => { const id = ++timerID; timers.set(id, callback); return id; },
    clearTimeout: (id) => timers.delete(id),
    fetch: async (url, options) => {
      requests.push({ url, options });
      const response = route(url, options);
      const versionList = typeof url === "string" && url.split("?")[0].endsWith("/versions");
      if (!versionList && !String(url).endsWith("/message-handlers")) return response;
      const parsedResponse = await response;
      return { ...parsedResponse, json: async () => parseHandlerJSON(JSON.stringify(await parsedResponse.json())) };
    },
  });
  const parseHandlerJSON = vm.runInContext("JSON.parse", environment);
  vm.runInContext(languageScript, environment, { filename: "control-language.js" });
  vm.runInContext(fs.readFileSync(path.join(__dirname, "assets/configuration-name.js"), "utf8"), environment);
  vm.runInContext(fs.readFileSync(path.join(__dirname, "assets/message-handlers-editor.js"), "utf8"), environment,
    { filename: "message-handlers-editor.js" });
  vm.runInContext(fs.readFileSync(path.join(__dirname, "assets/source-preview.js"), "utf8"), environment,
    { filename: "source-preview.js" });
  vm.runInContext(script, environment, { filename: "studio.js" });
  return {
    nodes, requests, document: environment.document, timers, confirms, decisions, windowEvents, navigation, navigationAttempts,
    location, replaceHistory, resume: () => resumeOperator && resumeOperator(),
    follow(href, options = {}) {
      const link = new Element();
      Object.assign(link, { href, target: "", closest: () => link, hasAttribute: () => false }, options.link);
      const { link: _, ...eventOptions } = options;
      const event = {
        button: 0, target: link, defaultPrevented: false, preventDefault() { this.defaultPrevented = true; }, ...eventOptions,
      };
      const result = documentEvents.click(event);
      return { link, event, result };
    },
    select: async (id, value) => { nodes[id].value = value; await nodes[id].fire("change"); },
    submit: () => nodes["configuration-form"].fire("submit"),
    again: () => nodes["start-another"].fire("click"),
    reload: () => nodes["reload-lists"].fire("click"),
  };
}
function version(state = "Draft", extra = {}) {
  return { id: 3, configurationId: 2, number: 1, state, createdAt: "2026-01-01T12:00:00Z", updatedAt: "2026-01-01T12:00:00Z",
    ...extra, listener: { host: "127.0.0.1", port: 8080, tls: { enabled: false },
      timeouts: { handshakeSeconds: 10, readSeconds: 0, writeSeconds: 10, idleSeconds: 0 }, ...extra.listener } };
}
function routes(url, options) {
  if (options.method === "GET") {
    if (url === base) return reply([{ id: 1, name: "Workspace" }, { id: 4, name: "Other" }]);
    return reply([{ id: 2, workspaceId: Number(url.split("/")[4]), name: "Configuration" }]);
  }
  if (url === base) return reply({ id: 1 }, 201);
  if (url.endsWith("/configurations")) return reply({ id: 2, workspaceId: 1 }, 201);
  if (url.endsWith("/versions")) return reply(version(), 201);
  return reply(version(url.endsWith("/publish") ? "Published" : "Draft"));
}
async function existing(app) {
  await app.select("creation-mode", "existing-configuration");
  await app.select("existing-workspace", "1");
  await app.select("existing-configuration", "2");
}

function publicationServer() {
  const versions = `${base}/1/configurations/2/versions`;
  const server = {
    items: [version("Draft", { listener: { tls: { enabled: true } } }), version("Published", { id: 4, number: 2 })],
    attempts: 0,
    refreshError: false,
    route(url, options) {
      if (options.method === "GET" && url === versions) {
        if (server.refreshError) return reply({}, 503);
        return reply(structuredClone(server.items));
      }
      if (options.method === "PUT" && url === `${versions}/3/listener`) {
        const draft = server.items.find(({ id }) => id === 3);
        Object.assign(draft.listener, JSON.parse(options.body));
        draft.updatedAt = "2026-01-01T12:00:01.123456789Z";
        return reply(structuredClone(draft));
      }
      if (options.method === "POST" && url === `${versions}/3/publish`) {
        server.attempts++;
        const draft = server.items.find(({ id }) => id === 3);
        if (server.onPublish) return server.onPublish(draft);
        if (draft.state !== "Draft") return apiError(409, "version_not_publishable");
        for (const item of server.items) if (item.state === "Published") item.state = "Archived";
        draft.state = "Published";
        return reply(structuredClone(draft));
      }
      assert.equal(options.method, "GET", `Unexpected mutation ${url}`);
      assert.ok(url === base || url === `${base}/1/configurations`, `Unexpected read ${url}`);
      return routes(url, options);
    },
  };
  return server;
}

const dashboardWorkspace = `${base}/4/configurations`;
const dashboardVersions = `${dashboardWorkspace}/5/versions`;
const dashboardCreatedAt = "2026-01-01T12:00:00.123456789Z";
const dashboardHref = `http://localhost/?workspaceId=4&configurationId=5&versionId=7&createdAt=${encodeURIComponent(dashboardCreatedAt)}`;
const linkedVersion = (state = "Draft", extra = {}) => version(state, {
  id: 7, configurationId: 5, number: 2, createdAt: dashboardCreatedAt, ...extra,
});
const linkedParents = [{ id: 2, workspaceId: 4, name: "Other config" }, { id: 5, workspaceId: 4, name: "Linked config" }];
function linkedRoutes(url, { method, body }) {
  assert.equal(method, "GET");
  assert.equal(body, undefined);
  if (url === base) return routes(url, { method });
  if (url === dashboardWorkspace) return reply(linkedParents);
  assert.equal(url, dashboardVersions);
  return reply([
    linkedVersion("Draft", { id: 6, number: 1 }),
    linkedVersion("Draft", { listener: { host: "localhost", port: 19057,
      timeouts: { handshakeSeconds: 37, readSeconds: 41, writeSeconds: 53, idleSeconds: 97 } } }),
    linkedVersion("Archived", { id: 8, number: 3 }),
  ]);
}
const checkLinkedReads = (app, expected = [base, dashboardWorkspace, dashboardVersions]) =>
  assert.deepEqual(app.requests.map(({ url, options }) => [url, options.method]), expected.map((url) => [url, "GET"]));

const draftHandlerURL = (id) => `${dashboardVersions}/${id}/message-handlers`;
const handlerEndpoint = "https://example.test:443/hooks";
const handlerQueryValue = '<img src=x onerror="alert(1)">';
function draftHandlerPayload(id) {
  return { handlers: [{ id, type: "http-request-reply", httpRequestReply: {
    url: handlerEndpoint, method: "GET", query: [{ name: "tag", value: handlerQueryValue }],
    accept: "application/json", timeoutMs: 1200,
    auth: { mode: "basic", secretRef: "deployment/http-ref" },
  } }], routing: { routes: [{ id: "route", enabled: true, priority: 1,
    matchers: [{ type: "message-type", value: "text" }], handlerRef: id }], defaultHandlerRef: id } };
}
function displayedHandlerValues(app) {
  const visit = (node) => [node, ...node.children.flatMap(visit)];
  return visit(app.nodes["message-handlers-details"]).filter((node) => node.tagName === "dd").map((node) => node.textContent);
}
function handlerInputs(app) {
  const visit = (node) => [node, ...node.children.flatMap(visit)];
  return visit(app.nodes["message-handlers-details"]).filter((node) =>
    (node.tagName === "input" || node.tagName === "select") && !Object.hasOwn(node.attributes, "data-binding-select") &&
    !Object.hasOwn(node.attributes, "data-handler-add") && !Object.hasOwn(node.attributes, "data-query-add") &&
    !Object.hasOwn(node.attributes, "data-handler-method"));
}
function handlerNodes(app, attribute) {
  const visit = (node) => [node, ...node.children.flatMap(visit)];
  return [...visit(app.nodes["message-handlers-details"]), ...visit(app.nodes["message-handler-add-slot"])].filter((node) => Object.hasOwn(node.attributes, attribute));
}
function handlerAddControls(app) {
  return Object.fromEntries(handlerNodes(app, "data-handler-add").map((node) => [node.attributes["data-handler-add"], node]));
}
function addHandler(app, id, endpoint, method = "GET") {
  const controls = handlerAddControls(app);
  controls.id.value = id;
  controls.url.value = endpoint;
  controls.method.value = method;
  controls.add.fire("click");
  return controls;
}
function bindingSelects(app) {
  const visit = (node) => [node, ...node.children.flatMap(visit)];
  return visit(app.nodes["message-handlers-details"]).filter((node) => Object.hasOwn(node.attributes, "data-binding-select"));
}
function chooseRoute(app, id, value) {
  const select = bindingSelects(app).find((node) => node.attributes["data-route-id"] === id);
  select.value = value;
  select.fire("change");
  return select;
}
function chooseDefault(app, value) {
  const select = bindingSelects(app).find((node) => node.attributes["data-binding-select"] === "default");
  select.value = value;
  select.fire("change");
  return select;
}

test("HTTP handler section reads the exact Draft once and renders localized text without saving", async () => {
  const app = start((url, options) => url === draftHandlerURL(7) ? reply(draftHandlerPayload("handler-seven")) :
    linkedRoutes(url, options), new Map(), dashboardHref);
  await settle();
  checkLinkedReads(app);
  assert.equal(app.nodes["message-handlers-fields"].hidden, true);

  await app.select("draft-section", "message-handlers");
  await settle();
  checkLinkedReads(app, [base, dashboardWorkspace, dashboardVersions, draftHandlerURL(7)]);
  assert.equal(app.requests.at(-1).options.body, undefined);
  assert.equal(app.nodes["message-handlers-fields"].hidden, false);
  assert.equal(app.nodes["message-handlers-heading"].textContent, "HTTP message handlers");
  assert.equal(app.nodes["message-handlers-status"].textContent, "HTTP message handlers loaded.");
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes["submit-button"].textContent, "Save HTTP message handlers");
  const visit = (node) => [node, ...node.children.flatMap(visit)];
  assert.ok(visit(app.nodes["message-handlers-details"]).every((node) => !("innerHTML" in node) && !("href" in node.attributes)));
  assert.deepEqual(displayedHandlerValues(app), ["handler-seven", "http-request-reply", "1"]);
  assert.equal(handlerMethodSelect(app, "handler-seven").value, "GET");
  assert.equal(bindingSelects(app).find((node) => node.attributes["data-binding-select"] === "default").value, "handler-seven");
  assert.equal(app.nodes["message-handler-add-slot"].children.length, 1);
  assert.equal(app.nodes["message-handler-add-slot"].children[0].attributes["data-handler-add"], "add");
  assert.equal(app.nodes["message-handler-add-slot"].hidden, false);
  const inputs = handlerInputs(app);
  assert.deepEqual(inputs.map((node) => node.value), [handlerEndpoint, "1200", "application/json", "basic", "deployment/http-ref", "tag", handlerQueryValue]);
  const rows = visit(app.nodes["message-handlers-details"]);
  assert.equal(rows.find((node) => node.tagName === "dt").textContent, "HTTP handler ID");
  app.nodes["control-language"].fire("click");
  assert.equal(app.nodes["message-handlers-heading"].textContent, "HTTP-обработчики сообщений");
  assert.equal(app.nodes["message-handlers-status"].textContent, "HTTP-обработчики сообщений загружены.");
  assert.equal(rows.find((node) => node.tagName === "dt").textContent, "ID HTTP-обработчика");
  assert.deepEqual(inputs.map((node) => node.value), [handlerEndpoint, "1200", "application/json", "basic", "deployment/http-ref", "tag", handlerQueryValue]);
  app.nodes["control-language"].fire("click");

  app.nodes["listener-host"].value = "other.test";
  app.nodes["listener-host"].fire("input");
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes["publish-draft"].disabled, false);
  await app.submit();
  checkLinkedReads(app, [base, dashboardWorkspace, dashboardVersions, draftHandlerURL(7)]);
  assert.equal(app.location.href, dashboardHref);
  assert.deepEqual(app.replaceHistory, []);
});

test("leaving the HTTP handler section or Draft aborts its read and ignores late replies", async () => {
  const sectionRead = deferred(), draftRead = deferred();
  let reads = 0;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7)) return reads++ === 0 ? sectionRead.promise : draftRead.promise;
    if (url === draftHandlerURL(6)) return reply(draftHandlerPayload("handler-six"));
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  const sectionSignal = app.requests.at(-1).options.signal;
  await app.select("draft-section", "timeouts");
  assert.equal(sectionSignal.aborted, true);
  assert.equal(app.nodes["message-handlers-fields"].hidden, true);
  sectionRead.resolve(reply(draftHandlerPayload("late-handler")));
  await settle();
  assert.deepEqual(displayedHandlerValues(app), []);
  assert.equal(app.nodes["message-handlers-status"].textContent, "");

  await app.select("draft-section", "message-handlers");
  const draftSignal = app.requests.at(-1).options.signal;
  const changing = app.select("existing-draft", "6");
  assert.equal(draftSignal.aborted, true);
  assert.deepEqual(displayedHandlerValues(app), []);
  await changing;
  await settle();
  assert.equal(displayedHandlerValues(app)[0], "handler-six");
  draftRead.resolve(reply({ error: { message: "private error detail" } }, 401));
  await settle();
  assert.equal(displayedHandlerValues(app)[0], "handler-six");
  assert.equal(app.nodes["message-handlers-status"].textContent, "HTTP message handlers loaded.");
  checkLinkedReads(app, [base, dashboardWorkspace, dashboardVersions, draftHandlerURL(7),
    draftHandlerURL(7), dashboardVersions, draftHandlerURL(6)]);
});

test("reloading the Draft clears HTTP handler values and localizes generic failures and empty results", async () => {
  const denied = deferred();
  let reads = 0;
  const app = start((url, options) => {
    if (url !== draftHandlerURL(7)) return linkedRoutes(url, options);
    if (++reads === 1) return reply(draftHandlerPayload("handler-seven"));
    if (reads === 2) return denied.promise;
    return reply({ handlers: [], routing: null });
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  assert.equal(displayedHandlerValues(app)[0], "handler-seven");
  const reload = app.nodes["reload-draft"].fire("click");
  assert.deepEqual(displayedHandlerValues(app), []);
  await reload;
  const status = app.nodes["message-handlers-status"];
  assert.equal(status.textContent, "Loading HTTP message handlers…");
  denied.resolve(reply({ error: { message: "private error detail" } }, 401));
  await settle();
  assert.equal(status.textContent, "Could not load HTTP message handlers. Reload Draft to retry.");
  assert.deepEqual(displayedHandlerValues(app), []);
  app.nodes["control-language"].fire("click");
  assert.equal(status.textContent, "Не удалось загрузить HTTP-обработчики сообщений. Перезагрузите черновик, чтобы повторить попытку.");
  await app.nodes["reload-draft"].fire("click");
  await settle();
  assert.equal(status.textContent, "HTTP-обработчики сообщений не настроены.");
  assert.deepEqual(displayedHandlerValues(app), []);
  checkLinkedReads(app, [base, dashboardWorkspace, dashboardVersions, draftHandlerURL(7),
    dashboardVersions, draftHandlerURL(7), dashboardVersions, draftHandlerURL(7)]);
});

function handlerPuts(app) {
  return app.requests.filter(({ url, options }) => options.method === "PUT" && url.endsWith("/message-handlers"));
}
function editHandlerURL(app, value = "https://edited.test/hook") {
  const input = handlerInputs(app)[0];
  input.value = value;
  input.fire("input");
  return input;
}

test("editing an existing HTTP handler sends one full pair and keeps query values out of URLs and storage", async () => {
  const storage = new Map();
  const other = { id: "handler-other", type: "http-request-reply", httpRequestReply: {
    url: "https://other.test/hook", method: "POST", contentType: "text/plain; charset=utf-8",
    accept: "application/octet-stream", timeoutMs: 400, auth: { mode: "none" } } };
  const payload = draftHandlerPayload("handler-seven");
  payload.handlers.push(other);
  payload.routing.routes.push({ id: "other-route", enabled: true, priority: 2,
    matchers: [{ type: "message-type", value: "image" }], handlerRef: "handler-other" });
  payload.routing.routes.push({ id: "off", enabled: false, priority: 3, matchers: [], handlerRef: "missing" });
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      const canonical = JSON.parse(options.body);
      canonical.handlers[0].httpRequestReply.url = "https://edited.test/hook";
      return reply(canonical);
    }
    return linkedRoutes(url, options);
  }, storage, dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(app.nodes["submit-button"].disabled, true);
  const input = editHandlerURL(app);
  assert.equal(app.nodes["submit-button"].disabled, false);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  assert.equal(savedBody.handlers[1].httpRequestReply.url, "https://other.test/hook");
  assert.equal(savedBody.handlers[1].httpRequestReply.method, "POST");
  assert.equal(savedBody.handlers[0].httpRequestReply.method, "GET");
  assert.equal(savedBody.handlers[0].id, "handler-seven");
  assert.equal(savedBody.handlers[0].httpRequestReply.query[0].value, handlerQueryValue);
  assert.equal(savedBody.handlers[0].httpRequestReply.auth.secretRef, "deployment/http-ref");
  assert.equal(savedBody.routing.routes[2].enabled, false);
  assert.equal(savedBody.routing.routes[2].handlerRef, "missing");
  assert.deepEqual(savedBody.handlers[1], other);
  assert.deepEqual(savedBody.routing, payload.routing);
  const untouchedEdited = JSON.parse(JSON.stringify(payload.handlers[0]));
  untouchedEdited.httpRequestReply.url = "https://edited.test/hook";
  assert.deepEqual(savedBody.handlers[0], untouchedEdited);
  assert.equal(input.value, "https://edited.test/hook");
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  assert.match(app.nodes["draft-status"].textContent, /Reload Draft/);
  assert.ok(app.requests.every(({ url }) => !url.includes(handlerQueryValue) && !url.includes("deployment/http-ref")));
  assert.ok(!JSON.stringify([...storage.entries()]).includes(handlerQueryValue));
  assert.ok(!JSON.stringify([...storage.entries()]).includes("deployment/http-ref"));
  assert.ok(!app.requests.some(({ url, options }) => options.method !== "GET" && !url.endsWith("/message-handlers")));
});

test("editing the URL of an HTTP handler keeps explicit auth none and untouched fields", async () => {
  const storage = new Map();
  const payload = draftHandlerPayload("handler-none");
  payload.handlers[0].httpRequestReply.auth = { mode: "none" };
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      return reply(JSON.parse(options.body));
    }
    return linkedRoutes(url, options);
  }, storage, dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  editHandlerURL(app, "https://edited.test/hook");
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  const expected = JSON.parse(JSON.stringify(payload.handlers[0]));
  expected.httpRequestReply.url = "https://edited.test/hook";
  assert.deepEqual(savedBody.handlers[0], expected);
  assert.deepEqual(savedBody.handlers[0].httpRequestReply.auth, { mode: "none" });
  assert.deepEqual(savedBody.routing, payload.routing);
  assert.equal(savedBody.handlers[0].httpRequestReply.method, "GET");
  assert.equal(savedBody.handlers[0].httpRequestReply.accept, "application/json");
  assert.equal(savedBody.handlers[0].httpRequestReply.timeoutMs, 1200);
  assert.deepEqual(savedBody.handlers[0].httpRequestReply.query, [{ name: "tag", value: handlerQueryValue }]);
});

test("invalid HTTP handler edits do not PUT and explicit failures keep the draft input", async () => {
  let puts = 0;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      puts += 1;
      return reply({ error: { message: "raw private validation" } }, 400);
    }
    if (url === draftHandlerURL(7)) return reply(draftHandlerPayload("handler-seven"));
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  editHandlerURL(app, "http://insecure.test/hook");
  await app.submit();
  assert.equal(puts, 0);
  assert.equal(handlerInputs(app)[0].value, "http://insecure.test/hook");
  editHandlerURL(app, "https://edited.test/hook");
  await app.submit();
  assert.equal(puts, 1);
  assert.equal(handlerInputs(app)[0].value, "https://edited.test/hook");
  assert.equal(app.nodes["flow-status"].textContent.includes("raw private"), false);
  assert.match(app.nodes["draft-status"].textContent, /retained/);
  await app.submit();
  assert.equal(puts, 2);
});

test("unknown HTTP handler save is not retried until reload and late success does not replace a new target", async () => {
  const pending = deferred();
  let puts = 0;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      puts += 1;
      return pending.promise;
    }
    if (url === draftHandlerURL(7)) return reply(draftHandlerPayload("handler-seven"));
    if (url === draftHandlerURL(6)) return reply(draftHandlerPayload("handler-six"));
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  editHandlerURL(app);
  const saving = app.submit();
  assert.equal(handlerInputs(app)[0].disabled, true);
  assert.equal(app.nodes["submit-button"].disabled, true);
  await app.submit();
  pending.resolve(reply({ error: { message: "raw upstream secret" } }, 500));
  await saving;
  assert.equal(puts, 1);
  assert.equal(handlerInputs(app)[0].value, "https://edited.test/hook");
  assert.equal(app.nodes["flow-status"].textContent.includes("raw upstream"), false);
  assert.match(app.nodes["draft-status"].textContent, /outcome unknown/);
  await app.submit();
  assert.equal(puts, 1);
  app.decisions.push(false);
  await app.nodes["reload-draft"].fire("click");
  assert.equal(handlerInputs(app)[0].value, "https://edited.test/hook");
  await app.nodes["reload-draft"].fire("click");
  await settle();
  assert.equal(handlerInputs(app)[0].value, handlerEndpoint);
  assert.equal(puts, 1);
});

test("canceled handler navigation and language switch keep the edited pair without saving", async () => {
  const app = start((url, options) => url === draftHandlerURL(7) ? reply(draftHandlerPayload("handler-seven")) :
    linkedRoutes(url, options), new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  editHandlerURL(app);
  app.decisions.push(false);
  await app.select("draft-section", "listener");
  assert.equal(app.nodes["draft-section"].value, "message-handlers");
  assert.equal(handlerInputs(app)[0].value, "https://edited.test/hook");
  app.nodes["control-language"].fire("click");
  assert.equal(handlerInputs(app)[0].value, "https://edited.test/hook");
  assert.equal(app.nodes["message-handlers-heading"].textContent, "HTTP-обработчики сообщений");
  assert.equal(handlerPuts(app).length, 0);
  const event = { preventDefault() { this.prevented = true; } };
  app.windowEvents.beforeunload(event);
  assert.equal(event.prevented, true);
});

test("malformed HTTP handler endpoint or auth never renders protected values", async () => {
  for (const corrupt of [
    pair => { pair.handlers[0].httpRequestReply.url += "?private=hidden"; },
    pair => { pair.handlers[0].httpRequestReply.auth.mode = "bearer"; },
  ]) {
    const pair = draftHandlerPayload("handler-invalid");
    corrupt(pair);
    const app = start((url, options) => url === draftHandlerURL(7) ? reply(pair) :
      linkedRoutes(url, options), new Map(), dashboardHref);
    await settle();
    await app.select("draft-section", "message-handlers");
    await settle();
    assert.deepEqual(displayedHandlerValues(app), []);
    assert.equal(app.nodes["message-handlers-status"].textContent,
      "Could not load HTTP message handlers. Reload Draft to retry.");
  }
});

test("explicit route and default rebinds send one full pair and canceled navigation stays local", async () => {
  const payload = draftHandlerPayload("handler-seven");
  const other = { id: "handler-other", type: "http-request-reply", httpRequestReply: {
    url: "https://other.test/hook", method: "POST", contentType: "text/plain; charset=utf-8", timeoutMs: 400 } };
  payload.handlers.push(other);
  payload.routing.routes.push({ id: "other-route", enabled: true, priority: 4,
    matchers: [{ type: "message-type", value: "image" }], handlerRef: "handler-other" });
  payload.routing.routes.push({ id: "off", enabled: false, priority: 9,
    matchers: [{ type: "message-type", value: "keep" }], handlerRef: "missing" });
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      return reply(JSON.parse(options.body));
    }
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  const visit = (node) => [node, ...node.children.flatMap(visit)];
  const caption = visit(app.nodes["message-handlers-details"]).find((node) => node.textContent === "Enabled route handler");
  const routeID = visit(app.nodes["message-handlers-details"]).find((node) => node.attributes["data-route-id"] === "route");
  assert.equal(routeID.textContent, "route");
  app.nodes["control-language"].fire("click");
  assert.equal(caption.textContent, "Обработчик включённого маршрута");
  assert.equal(routeID.textContent, "route");
  app.nodes["control-language"].fire("click");
  assert.equal(app.nodes["submit-button"].disabled, true);
  chooseRoute(app, "route", "handler-seven");
  chooseDefault(app, "handler-seven");
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(handlerPuts(app).length, 0);
  chooseRoute(app, "route", "handler-other");
  chooseRoute(app, "other-route", "handler-seven");
  chooseDefault(app, "handler-other");
  assert.equal(app.nodes["submit-button"].disabled, false);
  assert.equal(bindingSelects(app).some((node) => node.attributes["data-route-id"] === "off"), false);
  app.navigation.autoConfirm = false;
  const pending = app.select("draft-section", "listener");
  assert.equal(bindingSelects(app)[0].disabled, true);
  app.nodes["confirmation-cancel"].fire("click");
  await pending;
  assert.equal(app.nodes["draft-section"].value, "message-handlers");
  assert.equal(bindingSelects(app).find((node) => node.attributes["data-route-id"] === "route").value, "handler-other");
  assert.equal(bindingSelects(app).find((node) => node.attributes["data-binding-select"] === "default").value, "handler-other");
  assert.equal(bindingSelects(app)[0].disabled, false);
  assert.equal(handlerPuts(app).length, 0);
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  assert.deepEqual(savedBody.routing.routes.map((route) => route.id), ["route", "other-route", "off"]);
  assert.equal(savedBody.routing.routes[0].handlerRef, "handler-other");
  assert.equal(savedBody.routing.routes[0].priority, 1);
  assert.deepEqual(savedBody.routing.routes[0].matchers, [{ type: "message-type", value: "text" }]);
  assert.equal(savedBody.routing.routes[1].handlerRef, "handler-seven");
  assert.equal(savedBody.routing.routes[1].priority, 4);
  assert.deepEqual(savedBody.routing.routes[1].matchers, [{ type: "message-type", value: "image" }]);
  assert.equal(savedBody.routing.routes[2].enabled, false);
  assert.equal(savedBody.routing.routes[2].priority, 9);
  assert.equal(savedBody.routing.routes[2].handlerRef, "missing");
  assert.deepEqual(savedBody.routing.routes[2].matchers, [{ type: "message-type", value: "keep" }]);
  assert.equal(savedBody.routing.defaultHandlerRef, "handler-other");
  assert.equal(savedBody.handlers[0].httpRequestReply.url, handlerEndpoint);
  assert.equal(savedBody.handlers[1].httpRequestReply.url, "https://other.test/hook");
  assert.equal(savedBody.handlers[0].httpRequestReply.method, "GET");
  assert.equal(savedBody.handlers[1].httpRequestReply.method, "POST");
});

test("unbound handlers block HTTP handler PUT and keep the local rebind", async () => {
  const payload = draftHandlerPayload("handler-seven");
  payload.handlers.push({ id: "handler-other", type: "http-request-reply", httpRequestReply: {
    url: "https://other.test/hook", method: "POST", contentType: "text/plain; charset=utf-8", timeoutMs: 400 } });
  payload.routing.routes.push({ id: "other-route", enabled: true, priority: 2,
    matchers: [{ type: "message-type", value: "image" }], handlerRef: "handler-other" });
  payload.routing.routes.push({ id: "off", enabled: false, priority: 3, matchers: [], handlerRef: "missing" });
  let puts = 0;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "PUT") { puts += 1; return reply(JSON.parse(options.body)); }
    if (url === draftHandlerURL(7)) return reply(payload);
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  chooseRoute(app, "route", "legacy");
  chooseRoute(app, "other-route", "legacy");
  chooseDefault(app, "legacy");
  await app.submit();
  assert.equal(puts, 0);
  assert.equal(app.nodes["flow-status"].textContent, "Bind every declared HTTP message handler before saving.");
  assert.equal(bindingSelects(app).find((node) => node.attributes["data-route-id"] === "route").value, "legacy");
  assert.equal(bindingSelects(app).find((node) => node.attributes["data-binding-select"] === "default").value, "legacy");
  assert.equal(handlerInputs(app)[0].value, handlerEndpoint);
  assert.equal(bindingSelects(app).some((node) => node.attributes["data-route-id"] === "off"), false);
});

test("invalid handler fields block binding and a later rebind keeps the edited fields", async () => {
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      return reply(JSON.parse(options.body));
    }
    if (url === draftHandlerURL(7)) return reply(draftHandlerPayload("handler-seven"));
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  editHandlerURL(app, "http://insecure.test/hook");
  handlerInputs(app)[1].value = "1500";
  handlerInputs(app)[1].fire("input");
  chooseRoute(app, "route", "legacy");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(handlerInputs(app)[0].value, "http://insecure.test/hook");
  assert.equal(handlerInputs(app)[1].value, "1500");
  assert.equal(bindingSelects(app).find((node) => node.attributes["data-route-id"] === "route").value, "handler-seven");
  assert.equal(app.nodes["flow-status"].textContent, "Check the HTTP message handler fields.");
  editHandlerURL(app, "https://edited.test/hook");
  chooseRoute(app, "route", "legacy");
  assert.equal(handlerInputs(app)[0].value, "https://edited.test/hook");
  assert.equal(handlerInputs(app)[1].value, "1500");
  assert.equal(bindingSelects(app).find((node) => node.attributes["data-route-id"] === "route").value, "legacy");
  assert.equal(handlerPuts(app).length, 0);
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  assert.equal(savedBody.handlers[0].httpRequestReply.url, "https://edited.test/hook");
  assert.equal(savedBody.handlers[0].httpRequestReply.timeoutMs, 1500);
  assert.equal(savedBody.handlers[0].httpRequestReply.method, "GET");
  assert.equal(savedBody.routing.routes[0].handlerRef, "legacy");
  assert.equal(savedBody.routing.routes[0].priority, 1);
  assert.deepEqual(savedBody.routing.routes[0].matchers, [{ type: "message-type", value: "text" }]);
  assert.equal(savedBody.routing.defaultHandlerRef, "handler-seven");
});

test("old binding controls do not mutate a replacement Draft", async () => {
  const app = start((url, options) => {
    if (url === draftHandlerURL(7)) return reply(draftHandlerPayload("handler-seven"));
    if (url === draftHandlerURL(6)) return reply(draftHandlerPayload("handler-six"));
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  const stale = bindingSelects(app).find((node) => node.attributes["data-route-id"] === "route");
  await app.select("existing-draft", "6");
  await settle();
  stale.value = "legacy";
  stale.fire("change");
  assert.equal(displayedHandlerValues(app)[0], "handler-six");
  assert.equal(bindingSelects(app).find((node) => node.attributes["data-route-id"] === "route").value, "handler-six");
  assert.equal(bindingSelects(app).find((node) => node.attributes["data-binding-select"] === "default").value, "handler-six");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(handlerInputs(app)[0].value, handlerEndpoint);
});

test("null routing selects legacy only after an explicit default choice", async () => {
  const payload = { handlers: [], routing: null };
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      return reply(JSON.parse(options.body));
    }
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  assert.equal(bindingSelects(app).length, 1);
  assert.equal(bindingSelects(app)[0].value, "");
  assert.equal(app.nodes["submit-button"].disabled, true);
  await app.submit();
  assert.equal(handlerPuts(app).length, 0);
  chooseDefault(app, "legacy");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(app.nodes["submit-button"].disabled, false);
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  assert.deepEqual(savedBody.handlers, []);
  assert.deepEqual(savedBody.routing, { routes: [], defaultHandlerRef: "legacy" });
});

test("pairs without declarations keep legacy and unknown refs until edited", async () => {
  const payload = { handlers: [], routing: { routes: [{ id: "off", enabled: false, priority: 3,
    matchers: [{ type: "message-type", value: "text" }], handlerRef: "missing" }], defaultHandlerRef: "legacy" } };
  let puts = 0;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "PUT") { puts += 1; return reply(JSON.parse(options.body)); }
    if (url === draftHandlerURL(7)) return reply(payload);
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  assert.equal(bindingSelects(app).length, 1);
  assert.equal(bindingSelects(app)[0].attributes["data-binding-select"], "default");
  assert.equal(bindingSelects(app)[0].value, "legacy");
  assert.equal(app.nodes["submit-button"].disabled, true);
  await app.submit();
  assert.equal(puts, 0);
  assert.equal(app.nodes["message-handlers-status"].textContent, "No HTTP message handlers are configured.");
});

test("adding the first HTTP handler from an empty Draft waits for an explicit binding and one PUT", async () => {
  const payload = { handlers: [], routing: null };
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      return reply(JSON.parse(options.body));
    }
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  const controls = handlerAddControls(app);
  assert.equal(controls.add.type, "button");
  assert.equal(controls.method.value, "GET");
  assert.equal(controls.url.value, "");
  assert.equal(handlerInputs(app).length, 0);
  app.nodes["control-language"].fire("click");
  assert.equal(controls.add.textContent, "Добавить HTTP-обработчик");
  app.nodes["control-language"].fire("click");
  controls.id.value = "handler-new";
  controls.id.fire("input");
  assert.equal(app.nodes["submit-button"].disabled, true);
  addHandler(app, "handler-new", "https://added.test/hook");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(displayedHandlerValues(app)[0], "handler-new");
  assert.deepEqual(displayedHandlerValues(app).slice(0, 2), ["handler-new", "http-request-reply"]);
  assert.equal(handlerMethodSelect(app, "handler-new").value, "GET");
  assert.equal(handlerAddControls(app).url.value, "");
  assert.deepEqual(handlerInputs(app).map((node) => node.value), ["https://added.test/hook", "3000", "", "none", ""]);
  handlerInputs(app)[1].value = "20";
  handlerInputs(app)[1].fire("input");
  await app.submit();
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(app.nodes["flow-status"].textContent, "Check the HTTP message handler fields.");
  assert.equal(handlerInputs(app)[1].value, "20");
  handlerInputs(app)[1].value = "1800";
  handlerInputs(app)[1].fire("input");
  handlerInputs(app)[2].value = "application/json";
  handlerInputs(app)[2].fire("change");
  await app.submit();
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(app.nodes["flow-status"].textContent, "Bind every declared HTTP message handler before saving.");
  assert.equal(app.nodes["publish-draft"].disabled, true);
  chooseDefault(app, "handler-new");
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  assert.deepEqual(savedBody.handlers, [{ id: "handler-new", type: "http-request-reply", httpRequestReply: {
    url: "https://added.test/hook", method: "GET", timeoutMs: 1800, accept: "application/json" } }]);
  assert.equal(savedBody.handlers[0].httpRequestReply.auth, undefined);
  assert.equal(savedBody.handlers[0].httpRequestReply.contentType, undefined);
  assert.equal(savedBody.handlers[0].httpRequestReply.query, undefined);
  assert.deepEqual(savedBody.routing, { routes: [], defaultHandlerRef: "handler-new" });
  assert.ok(app.requests.every(({ url, options }) => options.method === "GET" || options.method === "PUT" && url.endsWith("/message-handlers")));
});

test("adding and editing a handler preserves existing routes and fields in one PUT", async () => {
  const payload = draftHandlerPayload("handler-seven");
  payload.routing.routes.push({ id: "off", enabled: false, priority: 8,
    matchers: [{ type: "message-type", value: "binary" }], handlerRef: "missing" });
  const originalHandler = JSON.parse(JSON.stringify(payload.handlers[0]));
  const originalRoutes = JSON.parse(JSON.stringify(payload.routing.routes));
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      return reply(JSON.parse(options.body));
    }
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  addHandler(app, "handler-added", "https://added.test/hook", "POST");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  const added = handlerInputs(app).slice(-6);
  assert.deepEqual(added.map((node) => node.value), ["https://added.test/hook", "3000", "", "", "none", ""]);
  added[1].value = "2500";
  added[1].fire("input");
  added[3].value = "text/plain; charset=utf-8";
  added[3].fire("change");
  added[4].value = "basic";
  added[4].fire("change");
  added[5].value = "ops/http-ref";
  added[5].fire("input");
  await app.submit();
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(app.nodes["flow-status"].textContent, "Bind every declared HTTP message handler before saving.");
  chooseDefault(app, "handler-added");
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  assert.deepEqual(savedBody.handlers[0], originalHandler);
  assert.deepEqual(savedBody.handlers[1], { id: "handler-added", type: "http-request-reply", httpRequestReply: {
    url: "https://added.test/hook", method: "POST", timeoutMs: 2500, contentType: "text/plain; charset=utf-8",
    auth: { mode: "basic", secretRef: "ops/http-ref" } } });
  assert.equal(savedBody.handlers[1].httpRequestReply.query, undefined);
  assert.deepEqual(savedBody.routing.routes, originalRoutes);
  assert.equal(savedBody.routing.defaultHandlerRef, "handler-added");
  assert.equal(savedBody.routing.routes[0].handlerRef, "handler-seven");
  assert.equal(savedBody.routing.routes[1].enabled, false);
  assert.equal(savedBody.routing.routes[1].handlerRef, "missing");
});

test("invalid handler identity, endpoint, and duplicates are not added", async () => {
  let puts = 0;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "PUT") { puts += 1; return reply(JSON.parse(options.body)); }
    if (url === draftHandlerURL(7)) return reply(draftHandlerPayload("handler-seven"));
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  const originalParameters = handlerInputs(app).map((node) => node.value);
  for (const [id, endpoint] of [["legacy", "https://added.test/hook"], ["9bad", "https://added.test/hook"],
    ["handler-new", "http://insecure.test/hook"], ["handler-new", ""],["handler-seven", "https://added.test/hook"]]) {
    addHandler(app, id, endpoint);
    assert.equal(handlerAddControls(app).id.value, id);
    assert.equal(handlerAddControls(app).url.value, endpoint);
  }
  assert.equal(puts, 0);
  assert.equal(handlerNodes(app, "data-handler-delete").length, 1);
  assert.deepEqual(handlerInputs(app).map((node) => node.value), originalParameters);
  assert.equal(app.nodes["flow-status"].textContent, "Check the HTTP message handler fields.");
  editHandlerURL(app, "http://insecure.test/hook");
  addHandler(app, "handler-new", "https://added.test/hook");
  assert.equal(handlerInputs(app)[0].value, "http://insecure.test/hook");
  assert.equal(handlerAddControls(app).url.value, "https://added.test/hook");
  assert.equal(displayedHandlerValues(app)[0], "handler-seven");
  assert.equal(puts, 0);
  assert.equal(handlerNodes(app, "data-handler-delete").length, 1);
});

test("deleting a bound HTTP handler waits for another binding and keeps disabled refs", async () => {
  const payload = draftHandlerPayload("handler-seven");
  payload.routing.routes.push({ id: "off", enabled: false, priority: 3,
    matchers: [{ type: "message-type", value: "binary" }], handlerRef: "handler-seven" });
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      return reply(JSON.parse(options.body));
    }
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  const remove = handlerNodes(app, "data-handler-delete")[0];
  assert.equal(remove.type, "button");
  assert.equal(remove.attributes["data-handler-delete"], "handler-seven");
  remove.fire("click");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(displayedHandlerValues(app)[0], "handler-seven");
  assert.equal(app.nodes["flow-status"].textContent,
    "Choose another HTTP message handler or the built-in legacy handler before deleting this handler.");
  assert.equal(bindingSelects(app).find((node) => node.attributes["data-route-id"] === "route").value, "handler-seven");
  chooseRoute(app, "route", "legacy");
  chooseDefault(app, "legacy");
  handlerNodes(app, "data-handler-delete")[0].fire("click");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(handlerNodes(app, "data-handler-delete").length, 0);
  assert.equal(displayedHandlerValues(app).includes("handler-seven"), false);
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  assert.deepEqual(savedBody.handlers, []);
  assert.equal(savedBody.routing.routes[0].handlerRef, "legacy");
  assert.equal(savedBody.routing.routes[0].priority, 1);
  assert.deepEqual(savedBody.routing.routes[0].matchers, [{ type: "message-type", value: "text" }]);
  assert.equal(savedBody.routing.routes[1].enabled, false);
  assert.equal(savedBody.routing.routes[1].priority, 3);
  assert.equal(savedBody.routing.routes[1].handlerRef, "handler-seven");
  assert.deepEqual(savedBody.routing.routes[1].matchers, [{ type: "message-type", value: "binary" }]);
  assert.equal(savedBody.routing.defaultHandlerRef, "legacy");
});

test("removing a new HTTP handler restores a clean Draft and ignores stale controls", async () => {
  const app = start((url, options) => {
    if (url === draftHandlerURL(7)) return reply({ handlers: [], routing: null });
    if (url === draftHandlerURL(6)) return reply(draftHandlerPayload("handler-six"));
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  addHandler(app, "handler-new", "https://added.test/hook");
  assert.equal(app.nodes["submit-button"].disabled, false);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  handlerNodes(app, "data-handler-delete")[0].fire("click");
  assert.equal(handlerPuts(app).length, 0);
  assert.deepEqual(displayedHandlerValues(app), []);
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes["draft-status"].textContent, "Draft section is unchanged.");
  assert.equal(app.nodes["message-handlers-status"].textContent, "No HTTP message handlers are configured.");
  addHandler(app, "handler-new", "https://added.test/hook");
  const staleAdd = handlerAddControls(app).add;
  const staleDelete = handlerNodes(app, "data-handler-delete")[0];
  app.navigation.autoConfirm = false;
  const pending = app.select("draft-section", "listener");
  assert.equal(staleDelete.disabled, true);
  assert.equal(staleAdd.disabled, true);
  app.nodes["confirmation-cancel"].fire("click");
  await pending;
  assert.equal(app.nodes["draft-section"].value, "message-handlers");
  assert.equal(displayedHandlerValues(app)[0], "handler-new");
  assert.equal(handlerInputs(app)[0].value, "https://added.test/hook");
  const event = { preventDefault() { this.prevented = true; } };
  app.windowEvents.beforeunload(event);
  assert.equal(event.prevented, true);
  app.navigation.autoConfirm = true;
  await app.select("existing-draft", "6");
  await settle();
  staleAdd.fire("click");
  staleDelete.fire("click");
  assert.equal(displayedHandlerValues(app)[0], "handler-six");
  assert.equal(handlerInputs(app)[0].value, handlerEndpoint);
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(app.nodes["publish-draft"].disabled, false);
  assert.ok(app.requests.every(({ options }) => options.method === "GET"));
});

test("re-adding a deleted handler id saves the new method without stale declaration fields", async () => {
  const payload = draftHandlerPayload("handler-seven");
  const expectedRoutes = JSON.parse(JSON.stringify(payload.routing.routes));
  expectedRoutes[0].handlerRef = "handler-seven";
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      return reply(JSON.parse(options.body));
    }
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  chooseRoute(app, "route", "legacy");
  chooseDefault(app, "legacy");
  handlerNodes(app, "data-handler-delete")[0].fire("click");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(handlerNodes(app, "data-handler-delete").length, 0);
  assert.equal(displayedHandlerValues(app).includes("handler-seven"), false);
  addHandler(app, "handler-seven", "https://rebound.test/hook", "POST");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(handlerNodes(app, "data-handler-delete").length, 1);
  chooseRoute(app, "route", "handler-seven");
  chooseDefault(app, "handler-seven");
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  assert.deepEqual(savedBody.handlers, [{ id: "handler-seven", type: "http-request-reply", httpRequestReply: {
    url: "https://rebound.test/hook", method: "POST", timeoutMs: 3000 } }]);
  assert.equal(savedBody.handlers[0].httpRequestReply.query, undefined);
  assert.equal(savedBody.handlers[0].httpRequestReply.auth, undefined);
  assert.equal(savedBody.handlers[0].httpRequestReply.contentType, undefined);
  assert.equal(savedBody.handlers[0].httpRequestReply.accept, undefined);
  assert.deepEqual(savedBody.routing.routes, expectedRoutes);
  assert.equal(savedBody.routing.routes[0].priority, 1);
  assert.deepEqual(savedBody.routing.routes[0].matchers, [{ type: "message-type", value: "text" }]);
  assert.equal(savedBody.routing.defaultHandlerRef, "handler-seven");
  assert.ok(app.requests.every(({ url, options }) => options.method === "GET" || options.method === "PUT" && url.endsWith("/message-handlers")));
});

function queryAddControls(app, handlerID) {
  const nodes = handlerNodes(app, "data-query-add").filter((node) => node.attributes["data-query-handler"] === handlerID);
  return Object.fromEntries(nodes.map((node) => [node.attributes["data-query-add"], node]));
}
function addQueryParameter(app, handlerID, name, value) {
  const controls = queryAddControls(app, handlerID);
  controls.name.value = name;
  controls.value.value = value;
  controls.add.fire("click");
  return controls;
}
function removeQueryParameter(app, handlerID, index) {
  const button = handlerNodes(app, "data-query-remove").find((node) =>
    node.attributes["data-query-remove"] === handlerID && node.attributes["data-query-index"] === String(index));
  button.fire("click");
  return button;
}

test("fixed GET query parameters add and remove locally and save one full pair", async () => {
  const storage = new Map();
  const payload = draftHandlerPayload("handler-seven");
  const other = { id: "handler-other", type: "http-request-reply", httpRequestReply: {
    url: "https://other.test/hook", method: "POST", contentType: "text/plain; charset=utf-8",
    accept: "application/octet-stream", timeoutMs: 400, auth: { mode: "none" } } };
  payload.handlers.push(other);
  payload.routing.routes.push({ id: "off", enabled: false, priority: 3,
    matchers: [{ type: "message-type", value: "binary" }], handlerRef: "missing" });
  payload.routing.routes.push({ id: "route-other", enabled: true, priority: 2,
    matchers: [{ type: "message-type", value: "binary" }], handlerRef: "handler-other" });
  const originalHandler = JSON.parse(JSON.stringify(payload.handlers[0]));
  const originalRoutes = JSON.parse(JSON.stringify(payload.routing.routes));
  const wide = "é".repeat(128);
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      return reply(JSON.parse(options.body));
    }
    return linkedRoutes(url, options);
  }, storage, dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  const composer = queryAddControls(app, "handler-seven");
  assert.equal(composer.add.type, "button");
  assert.equal(composer.name.value, "");
  assert.equal(composer.value.value, "");
  assert.equal(handlerNodes(app, "data-query-remove").length, 1);
  assert.equal(handlerNodes(app, "data-query-remove")[0].type, "button");
  assert.equal(handlerNodes(app, "data-query-add").filter((node) => node.attributes["data-query-handler"] === "handler-other").length, 0);
  const actionRows = (function visit(node) { return [node, ...node.children.flatMap(visit)]; })(app.nodes["message-handlers-details"]).filter((node) => node.className === "studio-action-row");
  assert.equal(actionRows.length, 2);
  assert.deepEqual(actionRows[0].children.map((node) => node.attributes["data-query-add"] || node.attributes["data-handler-delete"]), ["add", "handler-seven"]);
  assert.deepEqual(actionRows[1].children.map((node) => node.attributes["data-handler-delete"]), ["handler-other"]);
  assert.equal(handlerNodes(app, "data-query-remove").some((node) => node.attributes["data-query-remove"] === "handler-other"), false);
  app.nodes["control-language"].fire("click");
  assert.equal(queryAddControls(app, "handler-seven").add.textContent, "Добавить параметр запроса");
  assert.equal(handlerNodes(app, "data-query-remove")[0].textContent, "Удалить параметр запроса");
  app.nodes["control-language"].fire("click");
  assert.equal(handlerPuts(app).length, 0);
  addQueryParameter(app, "handler-seven", "wide", wide);
  addQueryParameter(app, "handler-seven", "Tag", "north");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(app.nodes["submit-button"].disabled, false);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  assert.deepEqual(handlerInputs(app).slice(5, 11).map((node) => node.value), ["tag", handlerQueryValue, "wide", wide, "Tag", "north"]);
  assert.equal(queryAddControls(app, "handler-seven").name.value, "");
  removeQueryParameter(app, "handler-seven", 0);
  assert.equal(handlerPuts(app).length, 0);
  assert.deepEqual(handlerInputs(app).slice(5, 9).map((node) => node.value), ["wide", wide, "Tag", "north"]);
  assert.equal(handlerInputs(app)[0].value, handlerEndpoint);
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  const expected = JSON.parse(JSON.stringify(originalHandler));
  expected.httpRequestReply.query = [{ name: "wide", value: wide }, { name: "Tag", value: "north" }];
  assert.deepEqual(savedBody.handlers[0], expected);
  assert.deepEqual(savedBody.handlers[1], other);
  assert.deepEqual(savedBody.routing.routes, originalRoutes);
  assert.equal(savedBody.routing.routes[1].enabled, false);
  assert.equal(savedBody.routing.routes[1].handlerRef, "missing");
  assert.equal(savedBody.routing.defaultHandlerRef, "handler-seven");
  assert.equal(savedBody.handlers[0].httpRequestReply.method, "GET");
  assert.equal(savedBody.handlers[1].httpRequestReply.method, "POST");
  assert.equal(savedBody.handlers[1].httpRequestReply.contentType, "text/plain; charset=utf-8");
  assert.ok(app.requests.every(({ url }) => !url.includes("north") && !url.includes("wide") && !url.includes(handlerQueryValue)));
  assert.ok(!JSON.stringify([...storage.entries()]).includes("north"));
  assert.ok(!JSON.stringify([...storage.entries()]).includes(handlerQueryValue));
  assert.equal(app.nodes["flow-status"].textContent.includes("north"), false);
  assert.equal(app.nodes["flow-status"].textContent.includes(wide), false);
});

test("invalid fixed query names values duplicates and extra parameters stay local", async () => {
  let puts = 0;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "PUT") { puts += 1; return reply(JSON.parse(options.body)); }
    if (url === draftHandlerURL(7)) return reply(draftHandlerPayload("handler-seven"));
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  const original = handlerInputs(app).map((node) => node.value);
  const wideOver = "é".repeat(128) + "a";
  for (const [name, value] of [["9bad", "ok"], ["a".repeat(65), "ok"], ["has space", "ok"], ["tag", "duplicate"],
    ["lane", "bad\nbad"], ["lane", "\u0000"], ["lane", "\u007f"], ["lane", "\u009f"], ["lane", "\uD800"],
    ["lane", "a".repeat(257)], ["lane", wideOver]]) {
    const controls = addQueryParameter(app, "handler-seven", name, value);
    assert.equal(controls.name.value, name);
    assert.equal(controls.value.value, value);
    assert.equal(handlerNodes(app, "data-query-remove").length, 1);
  }
  assert.deepEqual(handlerInputs(app).map((node) => node.value), original);
  assert.equal(app.nodes["flow-status"].textContent, "Check the HTTP message handler fields.");
  assert.equal(puts, 0);
  handlerInputs(app)[5].value = "9bad";
  handlerInputs(app)[5].fire("input");
  removeQueryParameter(app, "handler-seven", 0);
  assert.equal(handlerInputs(app)[5].value, "9bad");
  assert.equal(handlerNodes(app, "data-query-remove").length, 1);
  assert.equal(puts, 0);
  handlerInputs(app)[5].value = "tag";
  handlerInputs(app)[5].fire("input");
  assert.equal(handlerNodes(app, "data-query-remove").length, 1);
  addQueryParameter(app, "handler-seven", "Tag", "north");
  assert.equal(handlerNodes(app, "data-query-remove").length, 2);
  for (let index = 0; index < 6; index++) addQueryParameter(app, "handler-seven", `n${index}`, "v");
  assert.equal(handlerNodes(app, "data-query-remove").length, 8);
  addQueryParameter(app, "handler-seven", "n6", "v");
  assert.equal(handlerNodes(app, "data-query-remove").length, 8);
  assert.equal(queryAddControls(app, "handler-seven").name.value, "n6");
  assert.equal(puts, 0);
  assert.equal(app.nodes["flow-status"].textContent, "Check the HTTP message handler fields.");
  assert.equal(app.nodes["flow-status"].textContent.includes("north"), false);
});

test("stale query controls and canceled navigation do not save or leak query values", async () => {
  const storage = new Map();
  const app = start((url, options) => {
    if (url === draftHandlerURL(7)) return reply(draftHandlerPayload("handler-seven"));
    if (url === draftHandlerURL(6)) return reply(draftHandlerPayload("handler-six"));
    return linkedRoutes(url, options);
  }, storage, dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  addQueryParameter(app, "handler-seven", "lane", "north");
  assert.equal(app.nodes["submit-button"].disabled, false);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  assert.equal(handlerPuts(app).length, 0);
  app.navigation.autoConfirm = false;
  const pending = app.select("draft-section", "listener");
  assert.equal(queryAddControls(app, "handler-seven").add.disabled, true);
  assert.equal(handlerNodes(app, "data-query-remove")[0].disabled, true);
  app.nodes["confirmation-cancel"].fire("click");
  await pending;
  assert.equal(app.nodes["draft-section"].value, "message-handlers");
  assert.deepEqual(handlerInputs(app).slice(5, 9).map((node) => node.value), ["tag", handlerQueryValue, "lane", "north"]);
  const event = { preventDefault() { this.prevented = true; } };
  app.windowEvents.beforeunload(event);
  assert.equal(event.prevented, true);
  const staleAdd = queryAddControls(app, "handler-seven").add;
  const staleRemove = handlerNodes(app, "data-query-remove")[1];
  app.navigation.autoConfirm = true;
  await app.select("existing-draft", "6");
  await settle();
  staleAdd.fire("click");
  staleRemove.fire("click");
  assert.equal(displayedHandlerValues(app)[0], "handler-six");
  assert.deepEqual(handlerInputs(app).slice(5, 7).map((node) => node.value), ["tag", handlerQueryValue]);
  assert.equal(handlerNodes(app, "data-query-remove").length, 1);
  assert.equal(handlerPuts(app).length, 0);
  assert.ok(app.requests.every(({ url }) => !url.includes("north") && !url.includes(handlerQueryValue)));
  assert.ok(!JSON.stringify([...storage.entries()]).includes("north"));
  assert.ok(app.requests.every(({ options }) => options.method === "GET"));
});

function handlerMethodSelect(app, handlerID) {
  return handlerNodes(app, "data-handler-method").find((node) => node.attributes["data-handler-method"] === handlerID);
}
function chooseHandlerMethod(app, handlerID, method) {
  const select = handlerMethodSelect(app, handlerID);
  select.value = method;
  select.fire("change");
  return select;
}
function handlerMethodLabel(app, handlerID) {
  const select = handlerMethodSelect(app, handlerID);
  const visit = (node) => [node, ...node.children.flatMap(visit)];
  return visit(app.nodes["message-handlers-details"]).find((node) => node.children?.includes(select)).children[0];
}

test("GET query blocks method switch until every parameter is removed", async () => {
  const storage = new Map();
  const payload = draftHandlerPayload("handler-seven");
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") return reply(JSON.parse(options.body));
    return linkedRoutes(url, options);
  }, storage, dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  const select = handlerMethodSelect(app, "handler-seven");
  assert.equal(select.tagName, "select");
  assert.equal(select.value, "GET");
  assert.equal(handlerMethodLabel(app, "handler-seven").textContent, "HTTP method");
  assert.equal(displayedHandlerValues(app).includes("GET"), false);
  handlerInputs(app)[5].value = "9bad";
  handlerInputs(app)[5].fire("input");
  chooseHandlerMethod(app, "handler-seven", "POST");
  assert.equal(app.nodes["flow-status"].textContent, "Check the HTTP message handler fields.");
  assert.equal(handlerInputs(app)[5].value, "9bad");
  assert.equal(select.value, "GET");
  handlerInputs(app)[5].value = "tag";
  handlerInputs(app)[5].fire("input");
  chooseHandlerMethod(app, "handler-seven", "POST");
  assert.equal(app.nodes["flow-status"].textContent, "Remove all query parameters before switching this handler to POST.");
  assert.equal(handlerMethodSelect(app, "handler-seven").value, "GET");
  assert.equal(handlerNodes(app, "data-query-remove").length, 1);
  assert.equal(displayedHandlerValues(app).includes("GET"), false);
  assert.equal(handlerPuts(app).length, 0);
  app.nodes["control-language"].fire("click");
  assert.equal(handlerMethodLabel(app, "handler-seven").textContent, "Метод HTTP");
  chooseHandlerMethod(app, "handler-seven", "POST");
  assert.equal(app.nodes["flow-status"].textContent, "Удалите все параметры запроса, прежде чем переключать этот обработчик на POST.");
  app.nodes["control-language"].fire("click");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(app.nodes["publish-draft"].disabled, false);
  assert.ok(app.requests.every(({ options }) => options.method === "GET"));
  assert.ok(app.requests.every(({ url }) => !url.includes(handlerQueryValue)));
  assert.ok(!JSON.stringify([...storage.entries()]).includes(handlerQueryValue));
  assert.equal(app.nodes["flow-status"].textContent.includes(handlerQueryValue), false);
});

test("removed query then POST switch saves one pair without query and keeps auth", async () => {
  const payload = draftHandlerPayload("handler-seven");
  const original = JSON.parse(JSON.stringify(payload.handlers[0]));
  const originalRoutes = JSON.parse(JSON.stringify(payload.routing.routes));
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      return reply(JSON.parse(options.body));
    }
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  removeQueryParameter(app, "handler-seven", 0);
  assert.equal(handlerPuts(app).length, 0);
  chooseHandlerMethod(app, "handler-seven", "POST");
  assert.equal(handlerMethodSelect(app, "handler-seven").value, "POST");
  assert.equal(displayedHandlerValues(app).includes("POST"), false);
  assert.equal(handlerNodes(app, "data-query-add").length, 0);
  assert.equal(app.nodes["submit-button"].disabled, false);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  assert.equal(handlerPuts(app).length, 0);
  const contentType = handlerInputs(app)[3];
  contentType.value = "text/plain; charset=utf-8";
  contentType.fire("input");
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  const expected = JSON.parse(JSON.stringify(original));
  delete expected.httpRequestReply.query;
  expected.httpRequestReply.method = "POST";
  expected.httpRequestReply.contentType = "text/plain; charset=utf-8";
  assert.deepEqual(savedBody.handlers[0], expected);
  assert.equal(savedBody.handlers[0].httpRequestReply.query, undefined);
  assert.deepEqual(savedBody.handlers[0].httpRequestReply.auth, { mode: "basic", secretRef: "deployment/http-ref" });
  assert.equal(savedBody.handlers[0].httpRequestReply.url, handlerEndpoint);
  assert.equal(savedBody.handlers[0].httpRequestReply.timeoutMs, 1200);
  assert.equal(savedBody.handlers[0].httpRequestReply.accept, "application/json");
  assert.deepEqual(savedBody.routing.routes, originalRoutes);
  assert.equal(savedBody.routing.defaultHandlerRef, "handler-seven");
  assert.ok(app.requests.every(({ url }) => !url.includes(handlerQueryValue) && !url.includes("deployment/http-ref")));
});

test("POST Content-Type blocks GET switch until cleared then one query save", async () => {
  const storage = new Map();
  const payload = draftHandlerPayload("handler-seven");
  payload.handlers[0].httpRequestReply = {
    url: handlerEndpoint, method: "POST", contentType: "text/plain; charset=utf-8",
    accept: "application/json", timeoutMs: 1200,
    auth: { mode: "basic", secretRef: "deployment/http-ref" },
  };
  const originalRoutes = JSON.parse(JSON.stringify(payload.routing.routes));
  let savedBody;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7) && options.method === "GET") return reply(payload);
    if (url === draftHandlerURL(7) && options.method === "PUT") {
      savedBody = JSON.parse(options.body);
      return reply(JSON.parse(options.body));
    }
    return linkedRoutes(url, options);
  }, storage, dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  assert.equal(handlerNodes(app, "data-query-add").length, 0);
  chooseHandlerMethod(app, "handler-seven", "GET");
  assert.equal(app.nodes["flow-status"].textContent, "Clear HTTP Content-Type before switching this handler to GET.");
  assert.equal(handlerMethodSelect(app, "handler-seven").value, "POST");
  assert.equal(handlerInputs(app)[3].value, "text/plain; charset=utf-8");
  assert.equal(handlerPuts(app).length, 0);
  app.nodes["control-language"].fire("click");
  chooseHandlerMethod(app, "handler-seven", "GET");
  assert.equal(app.nodes["flow-status"].textContent, "Очистите заголовок Content-Type, прежде чем переключать этот обработчик на GET.");
  app.nodes["control-language"].fire("click");
  handlerInputs(app)[3].value = "";
  handlerInputs(app)[3].fire("input");
  chooseHandlerMethod(app, "handler-seven", "GET");
  assert.equal(handlerMethodSelect(app, "handler-seven").value, "GET");
  assert.equal(displayedHandlerValues(app).includes("GET"), false);
  assert.equal(handlerInputs(app).some((node) => node.value === "text/plain; charset=utf-8"), false);
  addQueryParameter(app, "handler-seven", "lane", "north");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  await app.submit();
  assert.equal(handlerPuts(app).length, 1);
  assert.deepEqual(savedBody.handlers[0].httpRequestReply, {
    url: handlerEndpoint, method: "GET", accept: "application/json", timeoutMs: 1200,
    auth: { mode: "basic", secretRef: "deployment/http-ref" },
    query: [{ name: "lane", value: "north" }],
  });
  assert.equal(savedBody.handlers[0].httpRequestReply.contentType, undefined);
  assert.deepEqual(savedBody.routing.routes, originalRoutes);
  assert.equal(savedBody.routing.defaultHandlerRef, "handler-seven");
  assert.ok(app.requests.every(({ url }) => !url.includes("north") && !url.includes("deployment/http-ref")));
  assert.ok(!JSON.stringify([...storage.entries()]).includes("north"));
  assert.equal(app.nodes["flow-status"].textContent.includes("north"), false);
});

test("method switch cancel stale controls and round trip do not save or publish", async () => {
  const payload = draftHandlerPayload("handler-seven");
  delete payload.handlers[0].httpRequestReply.query;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7)) return reply(payload);
    if (url === draftHandlerURL(6)) return reply(draftHandlerPayload("handler-six"));
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  const cleanStatus = app.nodes["draft-status"].textContent;
  chooseHandlerMethod(app, "handler-seven", "GET");
  assert.equal(app.nodes["draft-status"].textContent, cleanStatus);
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(handlerPuts(app).length, 0);
  chooseHandlerMethod(app, "handler-seven", "POST");
  assert.equal(app.nodes["draft-status"].textContent, "Unsaved Draft changes.");
  assert.equal(app.nodes["submit-button"].disabled, false);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  chooseHandlerMethod(app, "handler-seven", "GET");
  assert.equal(handlerMethodSelect(app, "handler-seven").value, "GET");
  assert.equal(app.nodes["draft-status"].textContent, "Draft section is unchanged.");
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(handlerPuts(app).length, 0);
  chooseHandlerMethod(app, "handler-seven", "POST");
  app.navigation.autoConfirm = false;
  const pending = app.select("draft-section", "listener");
  assert.equal(handlerMethodSelect(app, "handler-seven").disabled, true);
  app.nodes["confirmation-cancel"].fire("click");
  await pending;
  assert.equal(app.nodes["draft-section"].value, "message-handlers");
  assert.equal(handlerMethodSelect(app, "handler-seven").value, "POST");
  assert.equal(handlerPuts(app).length, 0);
  const stale = handlerMethodSelect(app, "handler-seven");
  app.navigation.autoConfirm = true;
  await app.select("existing-draft", "6");
  await settle();
  stale.value = "GET";
  stale.fire("change");
  assert.equal(displayedHandlerValues(app)[0], "handler-six");
  assert.equal(handlerMethodSelect(app, "handler-six").value, "GET");
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(app.nodes["publish-draft"].disabled, false);
  assert.ok(app.requests.every(({ options }) => options.method === "GET"));
});

test("empty POST content type switches to GET and back without a false save", async () => {
  const payload = draftHandlerPayload("handler-seven");
  payload.handlers[0].httpRequestReply.method = "POST";
  delete payload.handlers[0].httpRequestReply.query;
  const app = start((url, options) => {
    if (url === draftHandlerURL(7)) return reply(payload);
    return linkedRoutes(url, options);
  }, new Map(), dashboardHref);
  await settle();
  await app.select("draft-section", "message-handlers");
  await settle();
  chooseHandlerMethod(app, "handler-seven", "POST");
  assert.equal(app.nodes["submit-button"].disabled, true);
  chooseHandlerMethod(app, "handler-seven", "GET");
  assert.equal(handlerMethodSelect(app, "handler-seven").value, "GET");
  assert.equal(handlerNodes(app, "data-query-add").length, 3);
  assert.equal(queryAddControls(app, "handler-seven").add.type, "button");
  assert.equal(app.nodes["draft-status"].textContent, "Unsaved Draft changes.");
  chooseHandlerMethod(app, "handler-seven", "POST");
  assert.equal(handlerMethodSelect(app, "handler-seven").value, "POST");
  assert.equal(handlerNodes(app, "data-query-add").length, 0);
  assert.equal(app.nodes["draft-status"].textContent, "Draft section is unchanged.");
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes["publish-draft"].disabled, false);
  assert.equal(handlerPuts(app).length, 0);
  assert.equal(handlerInputs(app)[4].value, "basic");
  assert.equal(handlerInputs(app)[5].value, "deployment/http-ref");
  assert.ok(app.requests.every(({ options }) => options.method === "GET"));
});

test("direct Dashboard link and fresh reload reopen exactly the requested Draft with saved values", async () => {
  const storage = new Map();
  let href = dashboardHref;
  for (const language of ["en", "ru"]) {
    const app = start(linkedRoutes, storage, href);
    await settle();
    assert.equal(app.nodes["creation-mode"].value, "existing-draft");
    assert.equal(app.nodes["existing-workspace"].value, "4");
    assert.equal(app.nodes["existing-configuration"].value, "5");
    assert.equal(app.nodes["existing-draft"].value, "7");
    assert.equal(app.nodes["listener-host"].value, "localhost");
    assert.equal(app.nodes["listener-port"].value, "19057");
    assert.equal(app.nodes["submit-button"].disabled, true);
    await app.select("draft-section", "timeouts");
    assert.deepEqual(timeoutIDs.map((id) => app.nodes[id].value), ["37", "41", "53", "97"]);
    assert.equal(app.document.documentElement.lang, language);
    if (language === "en") {
      app.nodes["control-language"].fire("click");
      assert.equal(app.document.documentElement.lang, "ru");
      assert.equal(app.nodes["existing-draft"].value, "7");
      assert.match(app.nodes["draft-status"].textContent, /Раздел изменён/);
    }
    assert.deepEqual(app.replaceHistory, []);
    checkLinkedReads(app);
    href = app.location.href;
  }
});

for (const [label, target] of [
  ["missing", []],
  ["archived", [linkedVersion("Archived")]],
  ["published", [linkedVersion("Published")]],
  ["reused ID", [linkedVersion("Draft", { createdAt: "2026-01-01T12:00:00.123456788Z" })]],
]) {
  test(`Dashboard link does not auto-open another Draft when the target is ${label}`, async () => {
    const other = linkedVersion("Draft", { id: 6, number: 1 });
    const app = start((url, options) => url === dashboardVersions ? reply([other, ...target]) : linkedRoutes(url, options),
      new Map(), dashboardHref);
    await settle();
    assert.match(app.nodes["draft-status"].textContent, /linked Draft is no longer available/);
    assert.equal(app.nodes["existing-draft"].value, "");
    assert.equal(app.nodes["submit-button"].disabled, true);
    assert.equal(app.nodes["publish-draft"].disabled, true);
    assert.equal(app.nodes["reload-draft"].disabled, true);
    checkLinkedReads(app);
    await app.select("existing-draft", "6");
    assert.equal(app.nodes["existing-draft"].value, "6");
    assert.equal(app.location.search, "");
    checkLinkedReads(app, [base, dashboardWorkspace, dashboardVersions, dashboardVersions]);
  });
}

test("invalid or duplicate Dashboard link parameters never request context", async () => {
  const brokenLinks = [
    "http://localhost/?workspaceId=4",
    dashboardHref + "&versionId=7",
    dashboardHref.replace("workspaceId=4", "workspaceId=9007199254740993"),
    dashboardHref.replace("versionId=7", "versionId=07"),
    dashboardHref.replace(encodeURIComponent(dashboardCreatedAt), "2026-02-31T00%3A00%3A00Z"),
  ];
  for (const href of brokenLinks) {
    const app = start(linkedRoutes, new Map(), href);
    await settle();
    assert.match(app.nodes["draft-status"].textContent, /Invalid Draft link/);
    assert.equal(app.nodes["existing-draft"].value, "");
    assert.equal(app.nodes["submit-button"].disabled, true);
    checkLinkedReads(app, []);
  }
});

for (const [label, at, failure, expected, retry] of [
  ["missing Workspace", base, () => reply([{ id: 1, name: "Other" }]), /linked Workspace is unavailable/, false],
  ["missing Configuration", dashboardWorkspace, () => reply([]), /linked Configuration is unavailable/, false],
  ["wrong Workspace scope", dashboardWorkspace, () => reply([{ id: 5, workspaceId: 1, name: "Foreign" }]), /Could not verify/, true],
  ["Workspace deleted during open", dashboardWorkspace, () => apiError(404, "workspace_not_found"), /linked Workspace is unavailable/, false],
  ["Configuration deleted during open", dashboardVersions, () => apiError(404, "configuration_not_found"), /linked Configuration is unavailable/, false],
  ["unauthorized", base, () => reply({}, 401), /denied .*401/, true],
  ["forbidden", dashboardVersions, () => reply({}, 403), /denied .*403/, true],
  ["service failure", dashboardVersions, () => reply({}, 503), /Could not load/, true],
  ["offline", dashboardVersions, () => { throw new Error("offline"); }, /Could not load/, true],
  ["bad response", dashboardVersions, () => reply({}), /Could not verify/, true],
  ["wrong Configuration scope", dashboardVersions, () => reply([linkedVersion("Draft", { configurationId: 2 })]), /Could not verify/, true],
]) {
  test(`Dashboard link handles ${label} without writes or automatic fallback`, async () => {
    let failing = true;
    const app = start((url, options) => failing && url === at ? failure() : linkedRoutes(url, options), new Map(), dashboardHref);
    await settle();
    assert.match(app.nodes["draft-status"].textContent, expected);
    assert.equal(app.nodes["existing-draft"].value, "");
    assert.equal(app.nodes["submit-button"].disabled, true);
    assert.equal(app.nodes["publish-draft"].disabled, true);
    assert.equal(app.nodes["reload-draft"].disabled, !retry);
    const requested = [base, dashboardWorkspace, dashboardVersions];
    const first = requested.slice(0, requested.indexOf(at) + 1);
    checkLinkedReads(app, first);
    app.nodes["control-language"].fire("click");
    assert.match(app.nodes["draft-status"].textContent, /[А-Яа-я]/);
    checkLinkedReads(app, first);
    if (retry) {
      failing = false;
      assert.equal(app.nodes["reload-draft"].textContent, "Повторить открытие черновика");
      await app.nodes["reload-draft"].fire("click");
      assert.equal(app.nodes["existing-draft"].value, "7");
      checkLinkedReads(app, [...first, ...requested]);
    }
  });
}

test("a Dashboard read that finishes after timeout cannot enter the editor", async () => {
  const late = deferred();
  const app = start((url, options) => url === dashboardVersions ? late.promise : linkedRoutes(url, options),
    new Map(), dashboardHref);
  await settle();
  const signal = app.requests.at(-1).options.signal;
  for (const timeout of app.timers.values()) timeout();
  late.resolve(reply([linkedVersion()]));
  await settle();
  assert.equal(signal.aborted, true);
  assert.equal(app.nodes["existing-draft"].value, "");
  assert.equal(app.nodes["reload-draft"].disabled, false);
  assert.match(app.nodes["draft-status"].textContent, /Could not load/);
  checkLinkedReads(app);
});

test("a late Dashboard response cannot replace a manually selected mode and target", async () => {
  const late = deferred();
  const app = start((url, options) => url === dashboardVersions ? late.promise : linkedRoutes(url, options),
    new Map(), dashboardHref);
  await settle();
  const signal = app.requests.at(-1).options.signal;
  await app.select("creation-mode", "existing-configuration");
  await app.select("existing-workspace", "4");
  await app.select("existing-configuration", "2");
  late.resolve(reply([linkedVersion()]));
  await settle();
  assert.equal(signal.aborted, true);
  assert.equal(app.location.search, "");
  assert.equal(app.nodes["creation-mode"].value, "existing-configuration");
  assert.equal(app.nodes["existing-configuration"].value, "2");
  assert.equal(app.nodes["existing-draft"].value, "");
  checkLinkedReads(app, [base, dashboardWorkspace, dashboardVersions, base, dashboardWorkspace]);
});

test("Dashboard URL context clears only after confirmed change of Draft, Workspace, Configuration or mode", async () => {
  for (const [picker, value, pathAfter] of [
    ["existing-draft", "6", dashboardVersions],
    ["existing-workspace", "1", `${base}/1/configurations`],
    ["existing-configuration", "2", `${dashboardWorkspace}/2/versions`],
    ["creation-mode", "new-workspace", null],
  ]) {
    const app = start((url, options) => url === pathAfter && url !== dashboardVersions ? reply([]) : linkedRoutes(url, options),
      new Map(), dashboardHref + "&other=keep#section");
    await settle();
    app.nodes["listener-port"].value = "19058";
    app.decisions.push(false, true);
    await app.select(picker, value);
    assert.equal(app.location.searchParams.get("versionId"), "7");
    assert.deepEqual(app.replaceHistory, []);
    assert.equal(app.nodes["listener-port"].value, "19058");
    checkLinkedReads(app);
    await app.select(picker, value);
    assert.equal(app.nodes[picker].value, value);
    assert.equal(app.location.search, "?other=keep");
    assert.equal(app.location.hash, "#section");
    assert.equal(app.replaceHistory.length, 1);
    checkLinkedReads(app, [base, dashboardWorkspace, dashboardVersions, ...(pathAfter ? [pathAfter] : [])]);
  }
});

test("Publish Draft confirms scope, publishes a TLS-enabled Draft once and refreshes versions", async () => {
  const server = publicationServer(), app = start(server.route);
  await editor(app);
  const { nodes } = app;
  const button = nodes["publish-draft"];
  assert.equal(button.disabled, false);
  const before = app.requests.length;
  app.navigation.autoConfirm = false;
  button.fire("click"); button.fire("click");
  assert.equal(app.confirms.length, 1);
  assert.match(app.confirms[0], /Draft v1 \(#3\).*Configuration Configuration \(#2\).*archived/);
  assert.equal(app.requests.length, before);
  nodes["confirmation-accept"].fire("click");
  nodes["confirmation-accept"].fire("click"); button.fire("click");
  await settle();
  assert.deepEqual(app.requests.slice(before).map(({ url, options }) => [options.method, url.split("/versions").at(-1)]),
    [["GET", ""], ["POST", "/3/publish"], ["GET", ""]]);
  assert.equal(app.requests[before + 1].options.body, "{}");
  assert.equal(server.items[1].state, "Archived");
  assert.equal(nodes["existing-draft"].value, "");
  assert.equal(nodes["existing-draft"].children.length, 1);
  assert.equal(nodes["result-state"].textContent, "Published");
  assert.equal(nodes["result-url-row"].hidden, true);
  assert.equal(nodes["flow-status"].focused, true);
  assert.equal(button.disabled, true);
});

test("Publish Draft Cancel and Escape restore focus, and changed scope cancels the mutation", async () => {
  const server = publicationServer(), app = start(server.route);
  await editor(app);
  const { nodes } = app, button = nodes["publish-draft"];
  const before = app.requests.length;
  app.navigation.autoConfirm = false;
  button.fire("click"); nodes["confirmation-cancel"].fire("click");
  assert.equal(button.focused, true);
  button.focused = false;
  button.fire("click"); nodes["studio-confirmation"].fire("cancel");
  assert.equal(button.focused, true);
  button.fire("click"); nodes["existing-draft"].value = "9";
  nodes["confirmation-accept"].fire("click"); await settle();
  assert.equal(app.requests.length, before);
  assert.equal(server.attempts, 0);
});

test("Dirty listener, dirty timeouts and uncertain Save block Publish Draft", async () => {
  const server = publicationServer();
  const app = start((url, options) => options.method === "PUT" ? reply({}, 503) : server.route(url, options));
  await editor(app);
  const { nodes } = app, button = nodes["publish-draft"];
  nodes["listener-port"].value = "9090"; nodes["listener-port"].fire("input");
  assert.equal(button.disabled, true); button.fire("click");
  await app.select("draft-section", "timeouts");
  assert.equal(button.disabled, false);
  nodes["timeout-read"].value = "17"; nodes["timeout-read"].fire("input");
  assert.equal(button.disabled, true); button.fire("click");
  await app.submit();
  nodes["timeout-read"].value = "0"; nodes["timeout-read"].fire("input");
  assert.equal(button.disabled, true); button.fire("click");
  assert.match(nodes["draft-status"].textContent, /Save outcome unknown/);
  assert.equal(server.attempts, 0);
  await nodes["reload-draft"].fire("click");
  assert.equal(button.disabled, false);
});

test("another Studio tab can change a Draft and stale content requires reload and reconfirmation", async () => {
  const server = publicationServer(), first = start(server.route), second = start(server.route);
  await editor(first); await editor(second);
  first.navigation.autoConfirm = false;
  first.nodes["publish-draft"].fire("click");
  second.nodes["listener-port"].value = "9090";
  await second.submit();
  first.nodes["confirmation-accept"].fire("click"); await settle();
  assert.equal(server.attempts, 0);
  assert.match(first.nodes["draft-status"].textContent, /stored Draft changed/);
  assert.equal(first.nodes["publish-draft"].disabled, true);
  assert.equal(first.nodes["listener-port"].value, "8080");
  await first.nodes["reload-draft"].fire("click");
  assert.equal(first.nodes["listener-port"].value, "9090");
  assert.equal(first.nodes["publish-draft"].disabled, false);
  first.nodes["publish-draft"].fire("click");
  first.nodes["confirmation-accept"].fire("click"); await settle();
  assert.equal(server.attempts, 1);
  assert.equal(server.items[0].listener.port, 9090);
});

test("timestamp-only change, terminal state and missing Draft all prevent a publish POST", async () => {
  for (const change of [
    ({ items }) => { items[0].updatedAt = "2026-01-01T12:00:00.000000001Z"; },
    ({ items }) => { items[0].state = "Archived"; },
    ({ items }) => { items.shift(); },
  ]) {
    const server = publicationServer(), app = start(server.route);
    await editor(app); change(server);
    await app.nodes["publish-draft"].fire("click");
    assert.equal(server.attempts, 0);
    assert.equal(app.nodes["publish-draft"].disabled, true);
  }
});

test("reload of an archived Draft preserves local values and invalidates publish eligibility", async () => {
  const server = publicationServer(), app = start(server.route);
  await editor(app);
  server.items[0].state = "Archived";
  await app.nodes["reload-draft"].fire("click");
  assert.equal(app.nodes["listener-port"].value, "8080");
  assert.equal(app.nodes["publish-draft"].disabled, true);
  app.nodes["publish-draft"].fire("click");
  assert.equal(app.confirms.length, 0);
});

test("a successful section Save enables publication unless the other section changed on the server", async () => {
  for (const remoteChange of [false, true]) {
    const server = publicationServer(), app = start(server.route);
    await editor(app);
    if (remoteChange) server.items[0].listener.timeouts.readSeconds = 15;
    app.nodes["listener-port"].value = "9090";
    await app.submit();
    assert.equal(app.nodes["timeout-read"].value, "0");
    assert.equal(app.nodes["publish-draft"].disabled, remoteChange);
    if (remoteChange) await app.nodes["reload-draft"].fire("click");
    await app.nodes["publish-draft"].fire("click");
    assert.equal(server.attempts, 1);
    assert.equal(server.items[0].listener.port, 9090);
  }
});

test("a typed publish conflict after the fresh read preserves the exact Draft, even when refresh fails", async () => {
  const server = publicationServer(), app = start(server.route);
  await editor(app);
  server.items.push(version("Draft", { id: 6, number: 3 }));
  server.onPublish = (draft) => {
    draft.state = "Archived";
    server.refreshError = true;
    return apiError(409, "version_not_publishable");
  };
  await app.nodes["publish-draft"].fire("click");
  assert.match(app.nodes["flow-status"].textContent, /Version refresh failed/);
  assert.match(app.nodes["draft-status"].textContent, /no longer a Draft/);
  assert.equal(app.nodes["flow-status"].focused, true);
  await assertStaleActionsBlocked(app, 1);
  server.refreshError = false;
  await app.nodes["reload-draft"].fire("click");
  assert.equal(app.requests.at(-1).options.method, "GET");
  assert.match(app.nodes["flow-status"].textContent, /no longer a Draft/);
  assert.deepEqual(app.nodes["existing-draft"].children.map((option) => option.textContent),
    ["Select a Draft", "Draft v3 (#6)", "Unavailable Draft v1 (#3)"]);
  await editHost(app);
  await assertStaleActionsBlocked(app, 1);
});

test("an uncertain publish needs explicit reads, and observed lifecycle alone gives no success", async () => {
  for (const state of ["Published", "Archived", "Draft"]) {
    const server = publicationServer(), app = start(server.route);
    await editor(app);
    server.onPublish = (draft) => {
      draft.state = state;
      if (state === "Published") throw new Error("lost response");
      if (state === "Archived") return reply({}, 503);
      return reply(version("Published", { id: 99 }));
    };
    const before = app.requests.length;
    await app.nodes["publish-draft"].fire("click");
    assert.deepEqual(app.requests.slice(before).map(({ options }) => options.method), ["GET", "POST"]);
    assert.match(app.nodes["flow-status"].textContent, /Publish outcome unknown/);
    assert.equal(app.nodes["submit-button"].disabled, true);
    assert.equal(app.nodes["publish-draft"].disabled, true);
    server.refreshError = true;
    await app.nodes["reload-draft"].fire("click");
    assert.equal(app.nodes["publish-draft"].disabled, true);
    server.refreshError = false;
    await app.nodes["reload-draft"].fire("click");
    assert.equal(server.attempts, 1);
    assert.equal(app.nodes.result.hidden, true);
    assert.match(app.nodes["flow-status"].textContent, new RegExp(`outcome unknown.*${state}`));
    assert.equal(app.nodes["publish-draft"].disabled, state !== "Draft");
    if (state === "Draft") {
      delete server.onPublish;
      app.navigation.autoConfirm = false;
      app.nodes["publish-draft"].fire("click");
      assert.equal(server.attempts, 1);
      app.nodes["confirmation-accept"].fire("click"); await settle();
      assert.equal(server.attempts, 2);
    }
  }
});

test("acknowledged publication stays successful when refresh fails and retry is read-only", async () => {
  const server = publicationServer(), app = start(server.route);
  server.items.pop();
  await editor(app);
  server.onPublish = (draft) => { server.refreshError = true; draft.state = "Published"; return reply(draft); };
  await app.nodes["publish-draft"].fire("click");
  assert.equal(app.nodes["result-state"].textContent, "Published");
  assert.match(app.nodes["flow-status"].textContent, /Draft published.*refresh failed/);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  server.refreshError = false;
  await app.nodes["reload-draft"].fire("click");
  assert.equal(server.attempts, 1);
  assert.equal(app.nodes["existing-draft"].children.length, 1);
});

test("a confirmed publication shows Archived if another version supersedes it before refresh", async () => {
  const server = publicationServer(), app = start(server.route);
  await editor(app);
  server.onPublish = (draft) => {
    draft.state = "Archived";
    return reply({ ...draft, state: "Published" });
  };
  await app.nodes["publish-draft"].fire("click");
  assert.equal(app.nodes["result-state"].textContent, "Archived");
  assert.match(app.nodes["flow-status"].textContent, /Draft published.*Archived/);
  assert.equal(app.nodes["existing-draft"].children.length, 1);
});

test("Publish confirmation and outcome follow the active language", async () => {
  const server = publicationServer(), app = start(server.route);
  await editor(app);
  app.nodes["control-language"].fire("click");
  app.navigation.autoConfirm = false;
  app.nodes["publish-draft"].fire("click");
  assert.equal(app.nodes["confirmation-title"].textContent, "Опубликовать черновик?");
  assert.match(app.nodes["confirmation-message"].textContent, /v1 \(#3\).*Configuration \(#2\).*архивирована/);
  assert.equal(app.nodes["confirmation-accept"].textContent, "Опубликовать черновик");
  app.nodes["confirmation-accept"].fire("click"); await settle();
  assert.match(app.nodes["flow-status"].textContent, /опубликована/);
});
const mutations = (app) => app.requests.filter(({ options }) => options.method !== "GET");
test("name preflight matches Go whitespace and 100-code-point boundaries in each visible field", async () => {
  const versions = `${base}/1/configurations/2/versions`;
  const createConfiguration = [
    ["POST", `${base}/1/configurations`], ["POST", versions],
    ["PUT", `${versions}/3/listener`], ["POST", `${versions}/3/publish`],
  ];
  const cases = [
    ["empty", "", ""],
    ["Go whitespace only", " \t\u00a0\u0085\u3000", ""],
    ["ASCII 100", `\u0085 ${"a".repeat(98)} b\u00a0`, `${"a".repeat(98)} b`],
    ["ASCII 101", ` ${"a".repeat(101)}\u0085`, ""],
    ["Cyrillic 100", ` ${"я".repeat(100)}\u3000`, "я".repeat(100)],
    ["Cyrillic 101", `\u00a0${"я".repeat(101)} `, ""],
    ["non-BMP 100", `\u0085${"😀".repeat(100)} `, "😀".repeat(100)],
    ["non-BMP 101", ` ${"😀".repeat(101)}\u0085`, ""],
    ["BOM remains significant", " \ufeff\u0085", "\ufeff"],
    ["BOM counts at the limit", `\ufeff${"a".repeat(100)}`, ""],
  ];
  for (const [mode, field] of [
    ["new-workspace", "workspace-name"], ["new-workspace", "configuration-name"],
    ["new-configuration", "configuration-name"],
  ]) {
    for (const [label, raw, normalized] of cases) {
      const context = `${mode}, ${field}, ${label}`;
      const app = start(routes);
      if (mode === "new-configuration") {
        await app.select("creation-mode", mode);
        await app.select("existing-workspace", "1");
        app.nodes["workspace-name"].value = "😀".repeat(101);
      }
      app.nodes[field].value = raw;
      await app.submit();
      const writes = mutations(app);
      if (!normalized) {
        assert.equal(writes.length, 0, context);
        assert.equal(app.nodes[field].attributes["aria-invalid"], "true", context);
        assert.equal(app.nodes[field].focused, true, context);
        assert.equal(app.nodes[field].value, raw, context);
        assert.equal(app.nodes["creation-mode"].value, mode, context);
        if (mode === "new-configuration") assert.equal(app.nodes["existing-workspace"].value, "1", context);
      } else {
        const expected = mode === "new-workspace" ? [["POST", base], ...createConfiguration] : createConfiguration;
        assert.deepEqual(writes.map(({ url, options }) => [options.method, url]), expected, context);
        const request = writes[mode === "new-workspace" && field === "configuration-name" ? 1 : 0];
        assert.deepEqual(JSON.parse(request.options.body), { name: normalized, description: "" }, context);
        assert.equal(app.nodes["result-state"].textContent, "Published", context);
      }
    }
  }
});

test("visible name errors translate in place, take focus before Listener and clear on correction", async () => {
  const app = start(routes);
  const workspace = app.nodes["workspace-name"], configuration = app.nodes["configuration-name"];
  const workspaceError = app.nodes["workspace-name-error"], configurationError = app.nodes["configuration-name-error"];
  workspace.value = "\u0085";
  configuration.value = "😀".repeat(101);
  app.nodes["listener-port"].value = "0";
  await app.submit();
  assert.equal(mutations(app).length, 0);
  assert.equal(workspace.focused, true);
  assert.equal(configuration.focused, undefined);
  assert.equal(app.nodes["listener-port"].focused, undefined);
  assert.equal(workspaceError.textContent, "Enter a Workspace name.");
  assert.equal(configurationError.textContent, "Configuration name must not exceed 100 characters.");
  app.nodes["control-language"].fire("click");
  assert.equal(workspaceError.textContent, "Введите имя рабочего пространства.");
  assert.equal(configurationError.textContent, "Имя конфигурации не должно превышать 100 символов.");
  assert.equal(workspace.value, "\u0085");
  assert.equal(configuration.value, "😀".repeat(101));
  assert.equal(app.nodes["listener-port"].value, "0");
  assert.equal(app.nodes["creation-mode"].value, "new-workspace");

  workspace.value = " Workspace ";
  workspace.fire("input");
  assert.equal(workspaceError.textContent, "");
  assert.equal(workspace.attributes["aria-invalid"], undefined);
  await app.submit();
  assert.equal(configuration.focused, true);
  assert.equal(mutations(app).length, 0);

  configuration.value = " Configuration ";
  configuration.fire("input");
  app.nodes["listener-port"].value = "8080";
  assert.equal(configurationError.textContent, "");
  await app.submit();
  assert.equal(mutations(app).length, 5);
});

test("switching to an existing Configuration clears name errors and keeps Draft creation scoped", async () => {
  const app = start(routes);
  app.nodes["workspace-name"].value = "";
  app.nodes["configuration-name"].value = "x".repeat(101);
  await app.submit();
  assert.equal(mutations(app).length, 0);
  await existing(app);
  for (const field of ["workspace-name", "configuration-name"]) {
    assert.equal(app.nodes[field].attributes["aria-invalid"], undefined);
    assert.equal(app.nodes[`${field}-error`].textContent, "");
  }
  await app.submit();
  assert.deepEqual(mutations(app).map(({ url, options }) => [options.method, url]), [
    ["POST", `${base}/1/configurations/2/versions`],
  ]);
});

test("Studio can select Workspace and Configuration names that consist of a Go-significant BOM", async () => {
  const app = start((url, options) => {
    if (options.method === "GET" && url === base) return reply([{ id: 1, name: "\ufeff" }]);
    if (options.method === "GET" && url === `${base}/1/configurations`) {
      return reply([{ id: 2, workspaceId: 1, name: "\ufeff" }]);
    }
    return routes(url, options);
  });
  await existing(app);
  assert.equal(app.nodes["existing-workspace"].disabled, false);
  assert.equal(app.nodes["existing-configuration"].disabled, false);
  await app.submit();
  assert.deepEqual(mutations(app).map(({ url, options }) => [options.method, url]), [
    ["POST", `${base}/1/configurations/2/versions`],
  ]);
});

test("original new parent flow remains complete and same-origin", async () => {
  const app = start(routes); await app.submit();
  assert.deepEqual(mutations(app).map(({ options }) => options.method), ["POST", "POST", "POST", "PUT", "POST"]);
  assert.equal(app.nodes["result-state"].textContent, "Published");
  assert.equal(app.nodes["open-created-draft"].hidden, true);
  for (const { options } of app.requests) {
    assert.equal(options.mode, "same-origin"); assert.equal(options.redirect, "error"); assert.equal(options.cache, "no-store");
  }
});
async function failedFinalPublish({ reuseWorkspace = false, response = () => reply({}, 503), locale = "en" } = {}) {
  const versions = `${base}/1/configurations/2/versions`;
  const server = {
    stored: version(),
    readVersions: () => reply([structuredClone(server.stored)]),
    publish: response,
  };
  const app = start((url, options) => {
    if (url === versions && options.method === "GET") return server.readVersions();
    if (url === versions + "/3/listener") {
      Object.assign(server.stored.listener, JSON.parse(options.body));
      return reply(structuredClone(server.stored));
    }
    if (url === versions + "/3/publish") return server.publish(server.stored);
    return routes(url, options);
  }, new Map([["uwp-control-language", locale]]));
  if (reuseWorkspace) {
    await app.select("creation-mode", "new-configuration");
    await app.select("existing-workspace", "1");
  }
  app.nodes["listener-port"].value = "8081";
  await app.submit();
  return { app, server, versions };
}

for (const reuseWorkspace of [false, true]) {
  test(`known Draft recovery reopens the exact Draft read-only (reuse Workspace: ${reuseWorkspace})`, async () => {
    const {app, server, versions} = await failedFinalPublish({ reuseWorkspace });
    const {nodes, requests} = app;
    assert.equal(nodes["result-state"].textContent, "Unknown");
    assert.match(nodes["result-version"].textContent, /v1 \(#3\).*Workspace #1.*Configuration #2/);
    assert.equal(nodes["open-created-draft"].hidden, true);

    const before = requests.length;
    await nodes["check-saved-version"].fire("click");
    assert.deepEqual(requests.slice(before).map(r => [r.options.method, r.url]), [["GET", versions]]);
    assert.equal(nodes["result-state"].textContent, "Draft");
    assert.equal(nodes["listener-port"].value, "8081");
    assert.equal(nodes["creation-mode"].value, reuseWorkspace ? "new-configuration" : "new-workspace");
    assert.equal(nodes["existing-workspace"].value, reuseWorkspace ? "1" : "");

    server.stored.listener.port = 8082;
    await nodes["open-created-draft"].fire("click");
    assert.equal(nodes["creation-mode"].value, "existing-draft");
    assert.equal(nodes["existing-workspace"].value, "1");
    assert.equal(nodes["existing-configuration"].value, "2");
    assert.equal(nodes["existing-draft"].value, "3");
    assert.equal(nodes["listener-port"].value, "8082");
    assert.equal(nodes["existing-draft"].focused, true);
    assert.ok(requests.slice(before).every(r => r.options.method === "GET"));

    app.navigation.autoConfirm = false;
    server.publish = draft => { draft.state = "Published"; return reply(structuredClone(draft)); };
    const publishBefore = requests.length;
    const pending = nodes["publish-draft"].fire("click");
    assert.equal(requests.length, publishBefore);
    await nodes["confirmation-accept"].fire("click");
    await pending;
    assert.deepEqual(requests.slice(publishBefore).map(r => r.options.method), ["GET", "POST", "GET"]);
  });
}

test("known Draft recovery reports observed Published without claiming the lost POST succeeded in RU", async () => {
  const {app, server, versions} = await failedFinalPublish({
    locale: "ru",
    response: draft => { draft.state = "Published"; throw new TypeError("response lost"); },
  });
  const {nodes, requests} = app;
  assert.equal(nodes["check-saved-version"].textContent, "Проверить сохранённую версию");
  const before = requests.length;
  await nodes["check-saved-version"].fire("click");
  assert.equal(nodes["result-state"].textContent, "Опубликовано");
  assert.match(nodes["flow-status"].textContent, /неизвестен.*Опубликовано/);
  assert.equal(nodes["open-created-draft"].hidden, true);
  await nodes["open-created-draft"].fire("click");
  assert.deepEqual(requests.slice(before).map(r => [r.options.method, r.url]), [["GET", versions]]);
  server.stored.state = "Draft";
  await nodes["check-saved-version"].fire("click");
  assert.equal(nodes["open-created-draft"].hidden, true);
});

for (const [label, change, expected] of [
  ["HTTP failure", () => reply({}, 503), "Unknown"],
  ["unrecognized state", () => reply([version("Unexpected")]), "Unknown"],
  ["missing creation time", () => reply([version("Draft", {createdAt: undefined})]), "Unavailable"],
  ["changed creation time", () => reply([version("Draft", {createdAt: "2026-03-01T00:00:00Z"})]), "Unavailable"],
  ["changed version number", () => reply([version("Draft", {number: 2})]), "Unavailable"],
  ["version absent", () => reply([]), "Unavailable"],
]) {
  test(`known Draft recovery stays read-only and closed on ${label}`, async () => {
    const {app, server} = await failedFinalPublish();
    server.readVersions = change;
    const before = app.requests.length;
    await app.nodes["check-saved-version"].fire("click");
    assert.equal(app.nodes["result-state"].textContent, expected);
    assert.equal(app.nodes["open-created-draft"].hidden, true);
    assert.equal(app.nodes["check-saved-version"].disabled, false);
    await app.nodes["open-created-draft"].fire("click");
    await app.submit();
    assert.deepEqual(app.requests.slice(before).map(r => r.options.method), ["GET"]);
  });
}

test("known Draft recovery does not reopen a contradictory Draft after definitive lifecycle rejection", async () => {
  const {app} = await failedFinalPublish({ response: () => apiError(409, "version_not_publishable") });
  await app.nodes["check-saved-version"].fire("click");
  assert.equal(app.nodes["result-state"].textContent, "Draft");
  assert.match(app.nodes["flow-status"].textContent, /Publish was rejected/);
  assert.equal(app.nodes["open-created-draft"].hidden, true);
  assert.equal(app.nodes["publish-draft"].disabled, true);
});

test("known Draft recovery checks the identity again before entering the editor", async () => {
  const {app, server} = await failedFinalPublish();
  await app.nodes["check-saved-version"].fire("click");
  server.stored.state = "Archived";
  const before = app.requests.length;
  await app.nodes["open-created-draft"].fire("click");
  assert.equal(app.nodes["result-state"].textContent, "Archived");
  assert.equal(app.nodes["creation-mode"].value, "new-workspace");
  assert.equal(app.nodes["open-created-draft"].hidden, true);
  assert.ok(app.requests.slice(before).every(r => r.options.method === "GET"));
});

test("known Draft recovery ignores a reply after leaving the old operation and selecting a new scope", async () => {
  const {app, server} = await failedFinalPublish();
  const late = deferred();
  server.readVersions = () => late.promise;
  const before = app.requests.length;
  const pending = app.nodes["check-saved-version"].fire("click");
  await app.nodes["check-saved-version"].fire("click");
  assert.equal(app.requests.length, before + 1);
  assert.equal(app.nodes["check-saved-version"].attributes["aria-disabled"], "true");

  await app.again();
  assert.match(app.confirms.at(-1), /Starting a new create action can create another Draft/);
  await app.select("creation-mode", "new-configuration");
  await app.select("existing-workspace", "4");
  const lastStatus = app.nodes["flow-status"].textContent;
  assert.equal(app.requests[before].options.signal.aborted, true);
  late.resolve(reply([version()]));
  await pending;
  assert.equal(app.nodes["existing-workspace"].value, "4");
  assert.equal(app.nodes["creation-mode"].value, "new-configuration");
  assert.equal(app.nodes["result"].hidden, true);
  assert.equal(app.nodes["check-saved-version"].hidden, true);
  assert.equal(app.nodes["flow-status"].textContent, lastStatus);
  assert.ok(app.requests.slice(before).every(r => r.options.method === "GET"));
});

test("existing Configuration creates only Draft without parent mutations or publish", async () => {
  const app = start(routes); await existing(app); await app.submit();
  assert.deepEqual(mutations(app).map(({ url }) => url), [`${base}/1/configurations/2/versions`]);
  assert.equal(app.nodes["result-state"].textContent, "Draft");
  assert.equal(app.nodes["result-url-row"].hidden, true);
  assert.equal(app.nodes["open-created-draft"].hidden, false);
  assert.equal(app.nodes["open-created-draft"].focused, true);
});

test("Open created Draft uses one fresh scoped GET and opens the exact Draft with fresh values", async () => {
  const pending = deferred();
  const versionsPath = `${base}/4/configurations/2/versions`;
  const created = version("Draft", { id: 15, number: 2 });
  const app = start((url, options) => {
    if (url === versionsPath) return options.method === "POST" ? reply(created, 201) : pending.promise;
    if (url === `${versionsPath}/15/listener` && options.method === "PUT") {
      return reply({ ...created, listener: { ...created.listener, ...JSON.parse(options.body) } });
    }
    return routes(url, options);
  });
  await app.select("creation-mode", "existing-configuration");
  await app.select("existing-workspace", "4");
  await app.select("existing-configuration", "2");
  await app.submit();
  const button = app.nodes["open-created-draft"];
  const before = app.requests.length;
  const opening = button.fire("click");
  assert.equal(button.disabled, true);
  assert.equal(app.nodes["start-another"].disabled, true);
  await button.fire("click");
  await app.again();
  await app.submit();
  await app.select("existing-workspace", "1");
  pending.resolve(reply([version(), { ...created, listener: { ...created.listener, port: 9015 } }, version("Draft", { id: 17, number: 3 })]));
  await opening;
  assert.deepEqual(app.requests.slice(before).map(({ url, options }) => [options.method, url, options.cache]), [["GET", versionsPath, "no-store"]]);
  assert.equal(app.nodes["creation-mode"].value, "existing-draft");
  assert.equal(app.nodes["existing-workspace"].value, "4");
  assert.equal(app.nodes["existing-configuration"].value, "2");
  assert.equal(app.nodes["existing-draft"].value, "15");
  assert.equal(app.nodes["existing-draft"].focused, true);
  assert.equal(app.nodes["listener-port"].value, "9015");
  assert.equal(app.nodes["listener-port"].disabled, false);
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes.result.hidden, true);
  assert.equal(app.nodes["start-another"].hidden, true);
  await button.fire("click");
  assert.equal(app.requests.length, before + 1);
  await editHost(app, "localhost");
  await app.submit();
  assert.deepEqual(mutations(app).map(({ url, options }) => [options.method, url]), [
    ["POST", versionsPath], ["PUT", `${versionsPath}/15/listener`],
  ]);
  assert.equal(app.nodes["submit-button"].disabled, true);
});

for (const [scenario, replacement] of [
  ["Published", version("Published")], ["Archived", version("Archived")], ["deleted", null],
  ["replaced after ID reuse", version("Draft", { createdAt: "2026-01-01T12:00:00.000000001Z" })],
]) {
  test(`Open created Draft keeps the result when its exact target is ${scenario}`, async () => {
    const versions = [version("Draft", { id: 5, number: 2 })];
    if (replacement) versions.push(replacement);
    const app = start((url, options) => url.endsWith("/versions") && options.method === "GET" ? reply(versions) : routes(url, options));
    await existing(app);
    await app.submit();
    const button = app.nodes["open-created-draft"];
    await button.fire("click");
    assert.equal(app.nodes["creation-mode"].value, "existing-configuration");
    assert.equal(app.nodes["existing-draft"].value, "");
    assert.equal(app.nodes.result.hidden, false);
    assert.equal(button.disabled, false);
    assert.equal(app.nodes["flow-status"].textContent, "The created version is no longer available as a Draft.");
    assert.equal(app.nodes["flow-status"].focused, true);
    assert.equal(mutations(app).length, 1);
  });
}

test("Open created Draft reports a localized read failure and can retry without creating again", async () => {
  let failed = true;
  const app = start((url, options) => {
    if (options.method !== "GET" || !url.endsWith("/versions")) return routes(url, options);
    if (failed) throw new TypeError("network error");
    return reply([version()]);
  });
  await existing(app);
  await app.submit();
  app.nodes["control-language"].fire("click");
  assert.equal(app.nodes["open-created-draft"].textContent, "Открыть созданный черновик");
  await app.nodes["open-created-draft"].fire("click");
  assert.equal(app.nodes["flow-status"].textContent, "Не удалось открыть созданный черновик. Попробуйте открыть его снова.");
  assert.equal(app.nodes["existing-workspace"].value, "1");
  assert.equal(app.nodes["existing-configuration"].value, "2");
  assert.equal(app.nodes["result-version"].textContent, "1");
  assert.equal(app.nodes.result.hidden, false);
  failed = false;
  await app.nodes["open-created-draft"].fire("click");
  assert.equal(app.nodes["existing-draft"].value, "3");
  assert.equal(mutations(app).length, 1);
});
test("new Configuration uses selected Workspace and original publish steps", async () => {
  const app = start(routes); await app.select("creation-mode", "new-configuration");
  await app.select("existing-workspace", "1");
  assert.deepEqual(app.requests.map(({ url, options }) => [options.method, url]), [["GET", base]]);
  assert.equal(app.nodes["retry-configurations"].hidden, true);
  await app.submit();
  assert.equal(mutations(app).length, 4);
  assert.equal(mutations(app)[0].url, `${base}/1/configurations`);
  assert.equal(app.nodes["result-state"].textContent, "Published");
});
test("Workspace changes clear Configuration and stale result", async () => {
  const app = start(routes); await existing(app);
  app.nodes.result.hidden = false;
  await app.select("existing-workspace", "4");
  assert.equal(app.nodes["existing-configuration"].value, "");
  assert.equal(app.nodes.result.hidden, true);
  await app.submit(); assert.equal(mutations(app).length, 0);
});
test("Configuration changes clear prior result", async () => {
  const app = start(routes); await existing(app); app.nodes.result.hidden = false;
  await app.select("existing-configuration", "");
  assert.equal(app.nodes.result.hidden, true); await app.submit(); assert.equal(mutations(app).length, 0);
});
test("late list response cannot overwrite another mode", async () => {
  const old = deferred(); const app = start((url, options) => url === base && options.method === "GET" ? old.promise : routes(url, options));
  const pending = app.select("creation-mode", "existing-configuration");
  await app.select("creation-mode", "new-workspace");
  old.resolve(reply([{ id: 99, name: "Old" }])); await pending;
  assert.equal(app.nodes["existing-workspace"].children.length, 1);
  assert.equal(app.nodes["existing-resources"].hidden, true);
});
test("out-of-order Configuration list cannot replace newer Workspace scope", async () => {
  const old = deferred(); const app = start((url, options) => url === `${base}/1/configurations` ? old.promise : routes(url, options));
  await app.select("creation-mode", "existing-configuration");
  const pending = app.select("existing-workspace", "1");
  await app.select("existing-workspace", "4");
  old.resolve(reply([{ id: 2, workspaceId: 1, name: "Old" }])); await pending;
  assert.equal(app.nodes["existing-configuration"].children[1].textContent, "Configuration (#2)");
  await app.select("existing-configuration", "2"); await app.submit();
  assert.equal(mutations(app)[0].url, `${base}/4/configurations/2/versions`);
});
for (const [name, payload] of [
  ["unsafe ID", [{ id: Number.MAX_SAFE_INTEGER + 1, name: "bad" }]],
  ["zero ID", [{ id: 0, name: "bad" }]],
  ["duplicate ID", [{ id: 1, name: "a" }, { id: 1, name: "b" }]],
  ["wrong payload", {}],
]) test(`rejects Workspace list ${name}`, async () => {
  const app = start(() => reply(payload)); await app.select("creation-mode", "existing-configuration");
  assert.match(app.nodes["list-status"].textContent, /unavailable or invalid/);
  assert.equal(app.nodes["existing-workspace"].disabled, true);
  await app.submit(); assert.equal(mutations(app).length, 0);
});
test("wrong Configuration workspaceId is rejected", async () => {
  const app = start((url, options) => url.endsWith("/configurations") ? reply([{ id: 2, workspaceId: 9, name: "wrong" }]) : routes(url, options));
  await app.select("creation-mode", "existing-configuration"); await app.select("existing-workspace", "1");
  assert.equal(app.nodes["existing-configuration"].disabled, true);
  await app.submit(); assert.equal(mutations(app).length, 0);
});
test("empty Workspace and Configuration lists explain next action", async () => {
  const empty = start(() => reply([])); await empty.select("creation-mode", "existing-configuration");
  assert.match(empty.nodes["list-status"].textContent, /No Workspaces/);
  const app = start((url, options) => url.endsWith("/configurations") ? reply([]) : routes(url, options));
  await app.select("creation-mode", "existing-configuration"); await app.select("existing-workspace", "1");
  assert.match(app.nodes["list-status"].textContent, /No Configurations/);
});
const scopedConfigurations = (workspaceID) => `${base}/${workspaceID}/configurations`;
const configurationModes = ["existing-configuration", "existing-draft"];
const missingWorkspace = () => reply({ error: { code: "workspace_not_found" } }, 404);

for (const mode of configurationModes) {
  test(`Retry Configurations keeps ${mode} scoped and deduplicates clicks`, async () => {
    const response = deferred();
    const scoped = scopedConfigurations(1);
    let attempts = 0;
    const app = start((url, options) => url === scoped
      ? (++attempts === 1 ? reply({}, 503) : response.promise) : routes(url, options));
    await app.select("creation-mode", mode);
    await app.select("existing-workspace", "1");
    const { nodes, requests, document } = app;
    const retry = nodes["retry-configurations"];
    assert.equal(retry.hidden, false);
    assert.equal(retry.disabled, false);
    assert.equal(nodes["list-status"].textContent, "Could not load Configurations. Use Retry Configurations to try again.");
    document.activeElement = retry;
    const pending = retry.fire("click");
    assert.equal(retry.attributes["aria-disabled"], "true");
    assert.equal(nodes["existing-workspace"].disabled, false);
    for (const id of ["existing-configuration", "existing-draft", "submit-button", "publish-draft", "reload-draft"]) {
      assert.equal(nodes[id].disabled, true, id);
    }
    await retry.fire("click");
    await app.submit();
    assert.equal(attempts, 2);
    response.resolve(reply([{ id: 8, workspaceId: 1, name: "Recovered" }]));
    await pending;
    assert.equal(nodes["creation-mode"].value, mode);
    assert.equal(nodes["existing-workspace"].value, "1");
    assert.equal(nodes["existing-configuration"].value, "");
    assert.equal(nodes["existing-configuration"].focused, true);
    assert.equal(nodes["existing-configuration"].children[1].textContent, "Recovered (#8)");
    assert.equal(retry.hidden, true);
    assert.equal(retry.attributes["aria-disabled"], undefined);
    assert.deepEqual(requests.map(({ url, options }) => [options.method, url]), [
      ["GET", base], ["GET", scoped], ["GET", scoped],
    ]);
  });

  for (const firstFailure of [true, false]) {
    test(`typed missing Workspace in ${mode} on ${firstFailure ? "first read" : "retry"} is distinct and stays read-only`, async () => {
      const scoped = scopedConfigurations(1);
      let attempts = 0;
      const app = start((url, options) => url === scoped
        ? (++attempts === 1 && !firstFailure ? reply({}, 503) : missingWorkspace()) : routes(url, options));
      await app.select("creation-mode", mode);
      await app.select("existing-workspace", "1");
      const { nodes, requests, document } = app;
      const retry = nodes["retry-configurations"];
      if (!firstFailure) {
        document.activeElement = retry;
        await retry.fire("click");
        assert.equal(nodes["list-status"].focused, true);
      }
      assert.equal(nodes["list-status"].textContent, "The selected Workspace is no longer available. Choose another Workspace or reload lists.");
      assert.equal(nodes["existing-workspace"].value, "1");
      assert.equal(nodes["existing-configuration"].disabled, true);
      assert.equal(retry.hidden, true);
      const spent = requests.length;
      await retry.fire("click");
      await app.submit();
      assert.equal(requests.length, spent);
      if (firstFailure) {
        await app.select("existing-workspace", "4");
        assert.equal(nodes["existing-configuration"].disabled, false);
        assert.equal(nodes["list-status"].textContent, "Select a resource to continue.");
        assert.equal(requests.at(-1).url, scopedConfigurations(4));
      } else {
        await app.reload();
        assert.equal(nodes["existing-workspace"].value, "");
        assert.equal(requests.at(-1).url, base);
      }
      assert.equal(mutations(app).length, 0);
    });
  }
}

test("retry remains available after network, generic 404, timeout and invalid responses, then an empty list restores focus to status", async () => {
  const scoped = scopedConfigurations(1);
  let attempts = 0;
  const app = start((url, options) => {
    if (url !== scoped) return routes(url, options);
    switch (++attempts) {
      case 1: throw new TypeError("fetch failed");
      case 2: return reply({ error: { code: "configuration_not_found" } }, 404);
      case 3: return new Promise((resolve, reject) => {
        options.signal.addEventListener("abort", () => reject(new Error("timed out")), { once: true });
      });
      case 4: return reply({ invalid: true });
      case 5: return reply([{ id: 9, workspaceId: 4, name: "Wrong Workspace" }]);
      default: return reply([]);
    }
  });
  await app.select("creation-mode", "existing-draft");
  await app.select("existing-workspace", "1");
  const { nodes, document, requests, timers } = app;
  const retry = nodes["retry-configurations"];
  const listStatus = nodes["list-status"];
  document.activeElement = retry;
  const count = requests.length;
  nodes["control-language"].fire("click");
  assert.equal(document.documentElement.lang, "ru");
  assert.equal(retry.textContent, "Повторить загрузку конфигураций");
  assert.match(listStatus.textContent, /Не удалось загрузить конфигурации/);
  assert.equal(requests.length, count);
  for (const attempt of [2, 3, 4, 5]) {
    const pending = retry.fire("click");
    if (attempt === 3) {
      assert.equal(timers.size, 1);
      [...timers.values()][0]();
    }
    await pending;
    assert.equal(retry.hidden, false);
    assert.equal(retry.disabled, false);
    assert.equal(retry.attributes["aria-disabled"], undefined);
    assert.equal(nodes["existing-configuration"].disabled, true);
    assert.match(listStatus.textContent, /Не удалось загрузить конфигурации/);
    assert.equal(nodes["existing-workspace"].value, "1");
  }
  await retry.fire("click");
  assert.equal(retry.hidden, true);
  assert.equal(listStatus.focused, true);
  assert.equal(nodes["existing-configuration"].disabled, true);
  assert.match(listStatus.textContent, /^Конфигураций нет\./);
  assert.deepEqual(requests.map(({ url, options }) => [options.method, url]),
    [["GET", base], ...Array.from({ length: 6 }, () => ["GET", scoped])]);
});

for (const [label, late] of [
  ["success", () => reply([{ id: 8, workspaceId: 1, name: "Old" }])],
  ["503", () => reply({}, 503)],
  ["404", missingWorkspace],
]) test(`late Retry Configurations ${label} cannot change a newly selected Workspace`, async () => {
  const scoped = scopedConfigurations(1);
  let attempts = 0;
  const response = deferred();
  const app = start((url, options) => url === scoped
    ? (++attempts === 1 ? reply({}, 503) : response.promise) : routes(url, options));
  await app.select("creation-mode", "existing-draft");
  await app.select("existing-workspace", "1");
  const { nodes, document, requests } = app;
  const retry = nodes["retry-configurations"];
  document.activeElement = retry;
  const pending = retry.fire("click");
  const retrySignal = requests.at(-1).options.signal;
  await app.select("existing-workspace", "4");
  assert.equal(retrySignal.aborted, true);
  const status = nodes["list-status"].textContent;
  response.resolve(late());
  await pending;
  assert.equal(nodes["existing-workspace"].value, "4");
  assert.equal(nodes["existing-configuration"].disabled, false);
  assert.equal(nodes["existing-configuration"].children[1].textContent, "Configuration (#2)");
  assert.equal(nodes["existing-configuration"].focused, undefined);
  assert.equal(nodes["list-status"].focused, undefined);
  assert.equal(nodes["list-status"].textContent, status);
  assert.equal(retry.hidden, true);
  assert.deepEqual(requests.map(({ url, options }) => [options.method, url]), [
    ["GET", base], ["GET", scoped], ["GET", scoped], ["GET", scopedConfigurations(4)],
  ]);
});

for (const missing of [false, true]) {
  test(`clearing Workspace removes ${missing ? "the missing Workspace status" : "pending retry state"}`, async () => {
    const scoped = scopedConfigurations(1);
    let attempts = 0;
    const response = deferred();
    const app = start((url, options) => url === scoped
      ? (missing ? missingWorkspace() : ++attempts === 1 ? reply({}, 503) : response.promise) : routes(url, options));
    await app.select("creation-mode", "existing-configuration");
    await app.select("existing-workspace", "1");
    const { nodes, requests } = app;
    const retry = nodes["retry-configurations"];
    const pending = missing ? undefined : retry.fire("click");
    const signal = requests.at(-1).options.signal;
    await app.select("existing-workspace", "");
    assert.equal(nodes["list-status"].textContent, "Select a resource to continue.");
    assert.equal(retry.hidden, true);
    assert.equal(retry.attributes["aria-disabled"], undefined);
    assert.equal(nodes["existing-configuration"].disabled, true);
    if (!missing) {
      assert.equal(signal.aborted, true);
      response.resolve(missingWorkspace());
      await pending;
      assert.equal(nodes["list-status"].textContent, "Select a resource to continue.");
    }
    assert.equal(requests.length, missing ? 2 : 3);
    assert.equal(mutations(app).length, 0);
  });
}

for (const leave of ["mode change", "Reload lists"]) {
  test(`late Retry Configurations cannot revive its scope after ${leave}`, async () => {
    const scoped = scopedConfigurations(1);
    let attempts = 0;
    const response = deferred();
    const app = start((url, options) => url === scoped
      ? (++attempts === 1 ? reply({}, 503) : response.promise) : routes(url, options));
    await app.select("creation-mode", "existing-configuration");
    await app.select("existing-workspace", "1");
    const retry = app.nodes["retry-configurations"];
    const pending = retry.fire("click");
    const signal = app.requests.at(-1).options.signal;
    if (leave === "mode change") await app.select("creation-mode", "new-configuration");
    else await app.reload();
    assert.equal(signal.aborted, true);
    const status = app.nodes["list-status"].textContent;
    response.resolve(missingWorkspace());
    await pending;
    assert.equal(app.nodes["existing-workspace"].value, "");
    assert.equal(retry.hidden, true);
    assert.equal(app.nodes["list-status"].textContent, status);
    assert.equal(app.requests.filter(({ url }) => url === scoped).length, 2);
    assert.equal(mutations(app).length, 0);
  });
}

test("failed list is reloadable without mutations", async () => {
  let fail = true; const app = start((url, options) => fail ? Promise.reject(new TypeError("offline")) : routes(url, options));
  await app.select("creation-mode", "existing-configuration");
  assert.match(app.nodes["list-status"].textContent, /unavailable/);
  assert.equal(app.nodes["retry-configurations"].hidden, true);
  fail = false; await app.reload();
  assert.equal(app.nodes["existing-workspace"].children.length, 3);
  assert.equal(mutations(app).length, 0);
});
test("tampered selected IDs never reach mutation routes", async () => {
  const app = start(routes); await existing(app);
  for (const bad of ["2x", "9007199254740992", "99", "0"]) {
    app.nodes["existing-configuration"].value = bad; await app.submit();
  }
  assert.equal(mutations(app).length, 0);
});
test("double submit and selection during mutation cannot duplicate or redirect action", async () => {
  const pending = deferred(); const app = start((url, options) => options.method === "POST" ? pending.promise : routes(url, options));
  await existing(app); const first = app.submit();
  assert.equal(app.nodes["open-created-draft"].hidden, true);
  await app.nodes["open-created-draft"].fire("click");
  await app.submit(); await app.select("existing-workspace", "4");
  assert.equal(mutations(app).length, 1);
  assert.equal(app.nodes["creation-mode"].disabled, true);
  pending.resolve(reply(version(), 201)); await first; await app.submit();
  assert.equal(mutations(app).length, 1);
});
for (const status of [404, 500]) test(`Draft HTTP ${status} never creates parents or claims success`, async () => {
  const app = start((url, options) => options.method === "POST" ? reply({}, status) : routes(url, options));
  await existing(app); await app.submit();
  assert.equal(app.nodes.result.hidden, true); assert.equal(mutations(app).length, 1);
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.match(app.nodes["flow-status"].textContent, /Inspect Dashboard/);
});
test("unknown mutation outcome requires explicit acknowledgement and refreshed selection", async () => {
  const app = start((url, options) => options.method === "POST" ? Promise.reject(new TypeError("offline")) : routes(url, options));
  await existing(app); await app.submit(); await app.submit();
  assert.equal(mutations(app).length, 1);
  assert.equal(app.nodes["open-created-draft"].hidden, true);
  const before = app.requests.length;
  await app.nodes["open-created-draft"].fire("click");
  assert.equal(app.requests.length, before);
  assert.match(app.nodes["start-another"].textContent, /I checked Dashboard/);
  await app.again();
  assert.equal(app.nodes["existing-workspace"].value, "");
  await app.submit(); assert.equal(mutations(app).length, 1);
});
test("malformed Draft scope cannot become success", async () => {
  const app = start((url, options) => options.method === "POST" ? reply(version("Draft", { configurationId: 9 }), 201) : routes(url, options));
  await existing(app); await app.submit();
  assert.equal(app.nodes.result.hidden, true); assert.equal(mutations(app).length, 1);
  assert.equal(app.nodes["open-created-draft"].hidden, true);
});
test("resource labels use text, never HTML", async () => {
  const app = start(() => reply([{ id: 1, name: "<img src=x onerror=alert(1)>" }]));
  await app.select("creation-mode", "existing-configuration");
  assert.equal(app.nodes["existing-workspace"].children[1].textContent, "<img src=x onerror=alert(1)> (#1)");
});
test("bounded GET timeout yields recoverable list failure", async () => {
  const app = start((_, options) => new Promise((resolve, reject) => options.signal.addEventListener("abort", () => reject(new Error("aborted")))));
  const pending = app.select("creation-mode", "existing-configuration");
  for (const callback of app.timers.values()) callback(); await pending;
  assert.match(app.nodes["list-status"].textContent, /unavailable/);
  assert.equal(app.nodes["reload-lists"].disabled, false);
});

test("Reload lists refreshes Workspaces and clears deleted parent selection", async () => {
  let removed = false;
  const app = start((url, options) => removed && url === base ? reply([]) : routes(url, options));
  await existing(app); removed = true; await app.reload();
  assert.equal(app.nodes["existing-workspace"].value, "");
  assert.equal(app.nodes["existing-configuration"].value, "");
  assert.match(app.nodes["list-status"].textContent, /No Workspaces/);
  await app.submit(); assert.equal(mutations(app).length, 0);
});

const versionsURL = `${base}/1/configurations/2/versions`;
function editorRoutes(url, options) {
  if (options.method === "GET" && url.endsWith("/versions")) return reply([
    version(), version("Published", { id: 4, number: 2 }), version("Archived", { id: 5, number: 3 }),
    version("Draft", { id: 6, number: 4, listener: { host: "localhost", port: 9090 } }),
  ]);
  if (options.method === "PUT") return reply(version("Draft", { listener: JSON.parse(options.body) }));
  return routes(url, options);
}
async function editor(app, open = true) {
  await app.select("creation-mode", "existing-draft");
  await app.select("existing-workspace", "1");
  await app.select("existing-configuration", "2");
  if (open) await app.select("existing-draft", "3");
}
async function editHost(app, value = "localhost") {
  app.nodes["listener-host"].value = value;
  await app.nodes["listener-host"].fire("input");
}
test("retry restores the Draft list after HTTP 503 without reselecting parents or writing", async () => {
  const versions = `${base}/1/configurations/2/versions`;
  const retryResponse = deferred();
  let attempts = 0;
  const app = start((url, options) => url === versions
    ? (++attempts === 1 ? reply({}, 503) : retryResponse.promise)
    : routes(url, options));
  await app.select("creation-mode", "existing-draft");
  await app.select("existing-workspace", "1");
  await app.select("existing-configuration", "2");

  const { nodes, requests, document } = app;
  const retry = nodes["reload-draft"];
  assert.equal(retry.textContent, "Retry Draft list");
  assert.equal(retry.disabled, false);
  assert.match(nodes["draft-status"].textContent, /Use Retry Draft list/);
  document.activeElement = retry;
  const pending = retry.fire("click");
  assert.equal(retry.attributes["aria-disabled"], "true");
  await retry.fire("click");
  assert.equal(attempts, 2);

  retryResponse.resolve(reply([version(), version("Published", { id: 8, number: 2 })]));
  await pending;
  assert.equal(nodes["existing-workspace"].value, "1");
  assert.equal(nodes["existing-configuration"].value, "2");
  assert.deepEqual(nodes["existing-draft"].children.map(({ value }) => value), ["", "3"]);
  assert.equal(nodes["existing-draft"].value, "");
  assert.equal(nodes["existing-draft"].focused, true);
  assert.equal(retry.textContent, "Reload Draft");
  assert.equal(retry.disabled, true);
  assert.deepEqual(requests.map(({ url, options }) => [url, options.method]), [
    [base, "GET"], [`${base}/1/configurations`, "GET"], [versions, "GET"], [versions, "GET"],
  ]);
});

test("Russian Draft discovery stays retryable after network failures and reports an empty result", async () => {
  const versions = `${base}/1/configurations/2/versions`;
  let attempts = 0;
  const app = start((url, options) => {
    if (url !== versions) return routes(url, options);
    if (++attempts < 3) throw new TypeError("fetch failed");
    return reply([]);
  }, new Map([["uwp-control-language", "ru"]]));
  await app.select("creation-mode", "existing-draft");
  await app.select("existing-workspace", "1");
  await app.select("existing-configuration", "2");

  const retry = app.nodes["reload-draft"];
  app.document.activeElement = retry;
  assert.equal(retry.textContent, "Повторить загрузку списка черновиков");
  await retry.fire("click");
  assert.equal(retry.disabled, false);
  assert.equal(retry.attributes["aria-disabled"], undefined);
  assert.match(app.nodes["draft-status"].textContent, /Не удалось загрузить список черновиков/);
  await retry.fire("click");

  assert.equal(app.nodes["existing-configuration"].value, "2");
  assert.equal(app.nodes["draft-status"].textContent, "В этой конфигурации нет черновиков.");
  assert.equal(app.nodes["flow-status"].focused, true);
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  assert.equal(attempts, 3);
  assert.ok(app.requests.every(({ options }) => options.method === "GET"));
});

test("switching Configuration during retry discards a late response from the old scope", async () => {
  const configs = `${base}/1/configurations`;
  const oldVersions = `${configs}/2/versions`;
  const newVersions = `${configs}/5/versions`;
  const oldRetry = deferred();
  let oldRequests = 0;
  const app = start((url, options) => {
    if (url === configs) return reply([{ id: 2, workspaceId: 1, name: "Old" }, { id: 5, workspaceId: 1, name: "New" }]);
    if (url === oldVersions) return ++oldRequests === 1 ? reply({}, 503) : oldRetry.promise;
    if (url === newVersions) return reply([version("Draft", { id: 9, configurationId: 5 })]);
    return routes(url, options);
  });
  await app.select("creation-mode", "existing-draft");
  await app.select("existing-workspace", "1");
  await app.select("existing-configuration", "2");

  const { nodes, requests, document } = app;
  const pending = nodes["reload-draft"].fire("click");
  const oldRequest = requests.at(-1);
  assert.equal(nodes["existing-configuration"].disabled, false);
  document.activeElement = nodes["existing-configuration"];
  await app.select("existing-configuration", "5");
  await app.select("existing-draft", "9");
  await editHost(app);
  const localHost = nodes["listener-host"].value;
  assert.equal(nodes["submit-button"].disabled, false);
  assert.equal(oldRequest.options.signal.aborted, true);
  oldRetry.resolve(reply([version()]));
  await pending;

  assert.equal(nodes["existing-configuration"].value, "5");
  assert.equal(nodes["existing-draft"].value, "9");
  assert.deepEqual(nodes["existing-draft"].children.map(({ value }) => value), ["", "9"]);
  assert.equal(nodes["listener-host"].value, localHost);
  assert.equal(nodes["submit-button"].disabled, false);
  assert.equal(nodes["existing-draft"].focused, undefined);
  assert.ok(requests.every(({ options }) => options.method === "GET"));
});

test("editor lists only Drafts and fresh-opens selected ID using GET without mutations", async () => {
  const app = start(editorRoutes); await editor(app);
  assert.deepEqual(app.nodes["existing-draft"].children.map((n) => n.textContent), ["Select a Draft", "Draft v1 (#3)", "Draft v4 (#6)"]);
  assert.equal(app.requests.filter((r) => r.url === versionsURL).length, 2);
  assert.equal(mutations(app).length, 0);
  assert.equal(app.nodes["listener-host"].value, "127.0.0.1");
  assert.equal(app.nodes["submit-button"].disabled, true);
});
test("save sends one pinned listener PUT with only host/port and no publish or POST", async () => {
  const app = start(editorRoutes); await editor(app); await editHost(app, " localhost "); await app.submit();
  assert.equal(mutations(app).length, 1);
  assert.equal(mutations(app)[0].url, `${versionsURL}/3/listener`);
  assert.deepEqual(JSON.parse(mutations(app)[0].options.body), { host: "localhost", port: 8080 });
  assert.match(app.nodes["flow-status"].textContent, /existing Draft/);
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes["existing-draft"].value, "3");
});
for (const [name, action] of [
  ["mode", (app) => app.select("creation-mode", "new-workspace")],
  ["Workspace", (app) => app.select("existing-workspace", "4")],
  ["Configuration", (app) => app.select("existing-configuration", "")],
  ["Draft", (app) => app.select("existing-draft", "6")],
  ["reload lists", (app) => app.reload()],
  ["reload Draft", (app) => app.nodes["reload-draft"].fire("click")],
  ["reset", (app) => app.nodes["configuration-form"].fire("reset")],
]) test(`cancel dirty ${name} navigation restores all selections and local input`, async () => {
  const app = start(editorRoutes); await editor(app); await editHost(app);
  const count = app.requests.length; app.decisions.push(false); await action(app);
  assert.equal(app.nodes["creation-mode"].value, "existing-draft");
  assert.equal(app.nodes["existing-workspace"].value, "1");
  assert.equal(app.nodes["existing-configuration"].value, "2");
  assert.equal(app.nodes["existing-draft"].value, "3");
  assert.equal(app.nodes["listener-host"].value, "localhost");
  assert.equal(app.requests.length, count);
  assert.equal(app.confirms.length, 1);
});
test("confirmed dirty parent change clears dependent Draft and disables Save", async () => {
  const app = start(editorRoutes); await editor(app); await editHost(app); await app.select("existing-workspace", "4");
  assert.equal(app.nodes["existing-draft"].value, "");
  assert.equal(app.nodes["existing-configuration"].value, "");
  assert.equal(app.nodes["submit-button"].disabled, true);
});
test("beforeunload protects dirty edits and pending saves, clean editor is unblocked", async () => {
  const pending = deferred();
  const app = start((url, options) => options.method === "PUT" ? pending.promise : editorRoutes(url, options));
  await editor(app);
  const event = () => ({ prevented: false, preventDefault() { this.prevented = true; } });
  let e = event(); app.windowEvents.beforeunload(e); assert.equal(e.prevented, false);
  await editHost(app); e = event(); app.windowEvents.beforeunload(e); assert.equal(e.prevented, true);
  const saving = app.submit(); await editHost(app, "127.0.0.1");
  e = event(); app.windowEvents.beforeunload(e); assert.equal(e.prevented, true);
  pending.resolve(reply(version("Draft", { listener: { host: "localhost", port: 8080 } }))); await saving;
});
test("late open response cannot rebind a new mode or configuration", async () => {
  const pending = deferred(); let calls = 0;
  const app = start((url, options) => url === versionsURL && ++calls === 2 ? pending.promise : editorRoutes(url, options));
  await editor(app, false); const opening = app.select("existing-draft", "3");
  await app.select("creation-mode", "new-workspace");
  pending.resolve(reply([version()])); await opening;
  assert.equal(app.nodes["creation-mode"].value, "new-workspace");
  assert.equal(app.nodes["existing-draft"].value, "");
});
test("out-of-order opens retain most recent Draft even when aborted response arrives", async () => {
  const pending = deferred(); let calls = 0;
  const app = start((url, options) => url === versionsURL && ++calls === 2 ? pending.promise : editorRoutes(url, options));
  await editor(app, false); const opening = app.select("existing-draft", "3");
  await app.select("existing-draft", "6"); pending.resolve(reply([version()])); await opening;
  assert.equal(app.nodes["existing-draft"].value, "6");
  assert.equal(app.nodes["listener-host"].value, "localhost");
});
test("duplicate Save and navigation while pending cannot redirect pinned request", async () => {
  const pending = deferred(); const app = start((url, options) => options.method === "PUT" ? pending.promise : editorRoutes(url, options));
  await editor(app); await editHost(app); const saving = app.submit(); await app.submit();
  for (const id of ["creation-mode", "existing-workspace", "existing-configuration", "existing-draft", "listener-host", "listener-port", "reload-lists", "reload-draft"]) assert.equal(app.nodes[id].disabled, true, id);
  await app.select("existing-draft", "6"); await app.select("creation-mode", "new-workspace");
  const departure = app.follow("http://localhost/dashboard");
  assert.equal(departure.event.defaultPrevented, true);
  assert.equal(app.confirms.length, 0);
  assert.deepEqual(app.navigationAttempts, []);
  assert.equal(app.nodes["existing-draft"].value, "3");
  assert.equal(app.nodes["creation-mode"].value, "existing-draft");
  pending.resolve(reply(version("Draft", { listener: { host: "localhost", port: 8080 } }))); await saving;
  assert.equal(mutations(app).length, 1);
});
for (const status of [400, 404, 409]) test(`save HTTP ${status} preserves selected Draft and input without fallback`, async () => {
  const app = start((url, options) => options.method === "PUT" ? reply({}, status) : editorRoutes(url, options));
  await editor(app); await editHost(app); await app.submit();
  assert.equal(app.nodes["existing-draft"].value, "3"); assert.equal(app.nodes["listener-host"].value, "localhost");
  assert.match(app.nodes["draft-status"].textContent, /retained/); assert.equal(mutations(app).length, 1);
});
for (const failure of ["network", "HTTP 500", "malformed response", "wrong saved scope", "wrong saved state", "wrong saved settings"]) test(`unknown ${failure} blocks retry until confirmed fresh GET reconciliation`, async () => {
  const app = start((url, options) => {
    if (options.method !== "PUT") return editorRoutes(url, options);
    if (failure === "network") throw new TypeError("private raw error");
    if (failure === "HTTP 500") return reply({}, 500);
    if (failure === "malformed response") return { status: 200, json: async () => { throw new SyntaxError("raw private error"); } };
    return reply(version(failure === "wrong saved state" ? "Published" : "Draft", { configurationId: failure === "wrong saved scope" ? 9 : 2 }));
  });
  await editor(app); await editHost(app); await app.submit(); await app.submit();
  assert.equal(mutations(app).length, 1); assert.equal(app.nodes["submit-button"].disabled, true);
  assert.match(app.nodes["draft-status"].textContent, /outcome unknown/);
  assert.equal(app.nodes["listener-host"].value, "localhost");
  const event = { preventDefault() { this.prevented = true; } }; app.windowEvents.beforeunload(event); assert.equal(event.prevented, true);
  app.decisions.push(false); await app.nodes["reload-draft"].fire("click");
  assert.equal(app.nodes["listener-host"].value, "localhost");
  await app.nodes["reload-draft"].fire("click");
  assert.equal(app.requests.at(-1).options.method, "GET");
  assert.equal(app.nodes["listener-host"].value, "127.0.0.1");
  assert.equal(app.nodes["submit-button"].disabled, true);
  await editHost(app); assert.equal(app.nodes["submit-button"].disabled, false);
});
for (const payload of [[], [version("Published")], [version("Archived")]]) test("missing/nonDraft reconciliation retains unknown lock and local input", async () => {
  let changed = false;
  const app = start((url, options) => {
    if (options.method === "PUT") { changed = true; throw new Error("offline"); }
    if (changed && url === versionsURL) return reply(payload);
    return editorRoutes(url, options);
  });
  await editor(app); await editHost(app); await app.submit(); await app.nodes["reload-draft"].fire("click");
  assert.equal(app.nodes["existing-draft"].value, "3"); assert.equal(app.nodes["listener-host"].value, "localhost");
  assert.equal(app.nodes["submit-button"].disabled, true); assert.equal(mutations(app).length, 1);
});
for (const [name, payload] of [
  ["wrong scope", [version("Draft", { configurationId: 9 })]],
  ["unsafe ID", [version("Draft", { id: Number.MAX_SAFE_INTEGER + 1 })]],
  ["duplicate IDs", [version(), version()]],
  ["invalid listener", [version("Draft", { listener: { host: "", port: 0 } })]],
  ["invalid state", [version("<img src=x>")]],
]) test(`invalid Draft discovery ${name} never opens or saves`, async () => {
  const app = start((url, options) => url === versionsURL ? reply(payload) : editorRoutes(url, options));
  await editor(app, false); await app.submit();
  assert.equal(app.nodes["existing-draft"].children.length, 1);
  assert.equal(app.nodes["submit-button"].disabled, true); assert.equal(mutations(app).length, 0);
});
test("reload network errors preserve old Draft input and selection", async () => {
  let fail = false; const app = start((url, options) => fail && url === versionsURL ? Promise.reject(new Error("secret")) : editorRoutes(url, options));
  await editor(app); await editHost(app); fail = true; await app.nodes["reload-draft"].fire("click");
  assert.equal(app.nodes["existing-draft"].value, "3"); assert.equal(app.nodes["listener-host"].value, "localhost");
  assert.match(app.nodes["draft-status"].textContent, /retained/);
});
test("tampered Draft ID or parents do not reach PUT", async () => {
  const app = start(editorRoutes); await editor(app); await editHost(app);
  for (const value of ["6", "9007199254740992", "3x", "99"]) { app.nodes["existing-draft"].value = value; await app.submit(); }
  assert.equal(mutations(app).length, 0);
});
test("invalid host and port stay local before PUT", async () => {
  const app = start(editorRoutes); await editor(app);
  for (const port of ["0", "65536", "1.5", ""]) { app.nodes["listener-port"].value = port; await app.submit(); }
  app.nodes["listener-port"].value = "8080"; await editHost(app, " "); await app.submit();
  assert.equal(mutations(app).length, 0);
});
test("version metadata remains allowlisted and no Secret references enter rendered labels", async () => {
  const app = start((url, options) => url === versionsURL ? reply([version("Draft", { authentication: { secretRef: "sensitive-reference" }, name: "<img src=x>" })]) : editorRoutes(url, options));
  await editor(app);
  for (const node of Object.values(app.nodes)) {
    assert.doesNotMatch(node.textContent, /sensitive-reference|<img/);
    for (const child of node.children) assert.doesNotMatch(child.textContent, /sensitive-reference|<img/);
  }
});

test("unknown timeout is not automatically retried and Save remains disabled", async () => {
  const app = start((url, options) => options.method === "PUT" ? new Promise((resolve, reject) => options.signal.addEventListener("abort", () => reject(new Error("timeout")))) : editorRoutes(url, options));
  await editor(app); await editHost(app); const saving = app.submit();
  for (const callback of app.timers.values()) callback(); await saving; await app.submit();
  assert.equal(mutations(app).length, 1); assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes["listener-host"].value, "localhost");
});

const timeoutValues = { handshakeSeconds: 25, readSeconds: 40, writeSeconds: 30, idleSeconds: 90 };
function timeoutVersion(timeouts = timeoutValues, extra = {}) {
  return version("Draft", { ...extra, listener: { ...extra.listener, timeouts } });
}
function timeoutRoutes(url, options) {
  if (options.method === "GET" && url === versionsURL) return reply([timeoutVersion()]);
  if (options.method === "PUT") return reply(timeoutVersion(JSON.parse(options.body)));
  return editorRoutes(url, options);
}
async function timeoutEditor(app) { await editor(app); await app.select("draft-section", "timeouts"); }
async function editTimeout(app, value = "45", id = "timeout-handshake") {
  app.nodes[id].value = value; await app.nodes[id].fire("input");
}

test("timeout section loads current values, exposes no references and creates nothing", async () => {
  const app = start(timeoutRoutes); await timeoutEditor(app);
  assert.deepEqual(timeoutIDs.map((id) => app.nodes[id].value), ["25", "40", "30", "90"]);
  assert.equal(app.nodes["listener-fields"].hidden, true);
  assert.equal(app.nodes["timeout-fields"].hidden, false);
  assert.equal(app.nodes["submit-button"].textContent, "Save timeouts");
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(mutations(app).length, 0);
});

test("timeout Save persists one pinned section, reopens same ID without duplicate versions or publication", async () => {
  let stored = timeoutVersion(timeoutValues, { listener: { host: "example.test", tls: { enabled: true, certificateRef: "not-for-ui" } }, authentication: { enabled: true }, routing: { defaultHandlerRef: "echo" } });
  const before = structuredClone(stored);
  const app = start((url, options) => {
    if (url === versionsURL && options.method === "GET") return reply([structuredClone(stored)]);
    if (url === `${versionsURL}/3/listener/timeouts` && options.method === "PUT") {
      stored.listener.timeouts = JSON.parse(options.body); return reply(structuredClone(stored));
    }
    return editorRoutes(url, options);
  });
  await timeoutEditor(app); await editTimeout(app); await app.submit();
  assert.deepEqual(mutations(app).map(({ url, options }) => [url, options.method]), [[`${versionsURL}/3/listener/timeouts`, "PUT"]]);
  assert.deepEqual(JSON.parse(mutations(app)[0].options.body), { ...timeoutValues, handshakeSeconds: 45 });
  assert.equal(app.nodes["submit-button"].disabled, true);
  await app.nodes["reload-draft"].fire("click");
  assert.equal(app.nodes["timeout-handshake"].value, "45");
  assert.equal(app.nodes["existing-draft"].value, "3");
  const after = structuredClone(stored); after.listener.timeouts = before.listener.timeouts;
  assert.deepEqual(after, before);
  for (const node of Object.values(app.nodes)) assert.doesNotMatch(node.textContent, /not-for-ui/);
});

for (const [id, invalid] of [
  ["timeout-handshake", "0"], ["timeout-handshake", "301"],
  ["timeout-write", "0"], ["timeout-write", "301"],
  ["timeout-read", "-1"], ["timeout-read", "86401"],
  ["timeout-idle", "-1"], ["timeout-idle", "86401"],
  ["timeout-read", ""], ["timeout-read", " "], ["timeout-idle", "1.5"], ["timeout-handshake", "1e2"],
]) test(`invalid ${id}=${JSON.stringify(invalid)} retains input without PUT`, async () => {
  const app = start(timeoutRoutes); await timeoutEditor(app); await editTimeout(app, invalid, id); await app.submit();
  assert.equal(mutations(app).length, 0); assert.equal(app.nodes[id].value, invalid);
  assert.match(app.nodes[`${id}-error`].textContent, /timeout must be a whole number/);
  assert.equal(app.nodes[id].attributes["aria-invalid"], "true");
});

test("Save validates every timeout, focuses the first invalid field and clears only corrected errors", async () => {
  const app = start(timeoutRoutes);
  await timeoutEditor(app);
  await editTimeout(app, "301");
  app.nodes["timeout-read"].value = "0x10";
  app.nodes["timeout-write"].value = "0";
  app.nodes["timeout-idle"].value = " 1 ";
  await app.submit();
  assert.equal(mutations(app).length, 0);
  assert.deepEqual(timeoutIDs.map((id) => Boolean(app.nodes[id].focused)), [true, false, false, false]);
  for (const [id, label] of timeoutIDs.map((id, index) => [id, ["Handshake", "Read", "Write", "Idle"][index]])) {
    assert.match(app.nodes[`${id}-error`].textContent, new RegExp(`^${label} timeout`));
    assert.equal(app.nodes[id].attributes["aria-invalid"], "true");
  }
  await editTimeout(app, "0", "timeout-read");
  assert.equal(app.nodes["timeout-read-error"].textContent, "");
  assert.equal(app.nodes["timeout-read"].attributes["aria-invalid"], undefined);
  for (const id of ["timeout-handshake", "timeout-write", "timeout-idle"]) {
    assert.notEqual(app.nodes[`${id}-error`].textContent, "");
    assert.equal(app.nodes[id].attributes["aria-invalid"], "true");
  }
  await editTimeout(app, "300");
  await editTimeout(app, "1", "timeout-write");
  await editTimeout(app, "0", "timeout-idle");
  assert.equal(app.nodes["flow-status"].textContent, "Ready.");
  await app.submit();
  assert.deepEqual(mutations(app).map(({ url, options }) => [url, options.method, JSON.parse(options.body)]), [
    [`${versionsURL}/3/listener/timeouts`, "PUT", { handshakeSeconds: 300, readSeconds: 0, writeSeconds: 1, idleSeconds: 0 }],
  ]);
  assert.equal(app.nodes["existing-draft"].value, "3");
});

test("timeout errors survive cancelled Discard and clear when stored values are restored", async () => {
  const app = start(timeoutRoutes);
  await timeoutEditor(app);
  await editTimeout(app, "301");
  await editTimeout(app, "86401", "timeout-idle");
  await app.submit();
  const errors = () => timeoutIDs.map((id) => app.nodes[`${id}-error`].textContent);
  const invalid = errors();
  app.decisions.push(false);
  await app.select("draft-section", "listener");
  assert.equal(app.nodes["draft-section"].value, "timeouts");
  assert.deepEqual(errors(), invalid);
  assert.equal(app.nodes["timeout-idle"].value, "86401");
  await app.nodes["reload-draft"].fire("click");
  assert.deepEqual(errors(), ["", "", "", ""]);
  assert.equal(app.nodes["timeout-idle"].value, String(timeoutValues.idleSeconds));
  assert.ok(timeoutIDs.every((id) => app.nodes[id].attributes["aria-invalid"] === undefined));
  assert.equal(mutations(app).length, 0);
});

for (const values of [
  { handshakeSeconds: 1, readSeconds: 0, writeSeconds: 1, idleSeconds: 0 },
  { handshakeSeconds: 300, readSeconds: 86400, writeSeconds: 300, idleSeconds: 86400 },
]) test("timeout endpoints accept all four boundary values including explicit zero", async () => {
  const app = start(timeoutRoutes); await timeoutEditor(app);
  for (const [index, value] of Object.values(values).entries()) await editTimeout(app, String(value), timeoutIDs[index]);
  await app.submit(); assert.deepEqual(JSON.parse(mutations(app)[0].options.body), values);
  assert.equal(app.nodes["submit-button"].disabled, true);
});

for (const [name, action] of [
  ["section", (app) => app.select("draft-section", "listener")],
  ["mode", (app) => app.select("creation-mode", "new-workspace")],
  ["Workspace", (app) => app.select("existing-workspace", "4")],
  ["Configuration", (app) => app.select("existing-configuration", "")],
  ["Draft", (app) => app.select("existing-draft", "6")],
  ["reload", (app) => app.nodes["reload-draft"].fire("click")],
  ["reset", (app) => app.nodes["configuration-form"].fire("reset")],
]) test(`Cancel dirty timeout ${name} retains section, selections and values`, async () => {
  const app = start(timeoutRoutes); await timeoutEditor(app); await editTimeout(app);
  const count = app.requests.length; app.decisions.push(false); await action(app);
  assert.equal(app.nodes["draft-section"].value, "timeouts"); assert.equal(app.nodes["timeout-handshake"].value, "45");
  assert.equal(app.nodes["existing-draft"].value, "3"); assert.equal(app.requests.length, count);
  const event = { preventDefault() { this.prevented = true; } }; app.windowEvents.beforeunload(event); assert.equal(event.prevented, true);
});

test("confirmed section switch discards only local edits and keeps address baseline", async () => {
  const app = start(timeoutRoutes); await timeoutEditor(app); await editTimeout(app);
  await app.select("draft-section", "listener");
  assert.equal(app.nodes["listener-host"].value, "127.0.0.1");
  assert.equal(app.nodes["submit-button"].textContent, "Save listener");
  await app.select("draft-section", "timeouts");
  assert.equal(app.nodes["timeout-handshake"].value, "25"); assert.equal(mutations(app).length, 0);
});

test("address dirty section Cancel preserves TASK136 address input", async () => {
  const app = start(timeoutRoutes); await editor(app); await editHost(app);
  app.decisions.push(false); await app.select("draft-section", "timeouts");
  assert.equal(app.nodes["draft-section"].value, "listener"); assert.equal(app.nodes["listener-host"].value, "localhost");
  assert.equal(app.nodes["listener-fields"].hidden, false);
});

test("duplicate timeout Save and pending section changes cannot redirect request", async () => {
  const pending = deferred(); const app = start((url, options) => options.method === "PUT" ? pending.promise : timeoutRoutes(url, options));
  await timeoutEditor(app); await editTimeout(app); const saving = app.submit(); await app.submit();
  for (const id of ["draft-section", ...timeoutIDs]) assert.equal(app.nodes[id].disabled, true);
  await app.select("draft-section", "listener"); assert.equal(app.nodes["draft-section"].value, "timeouts");
  pending.resolve(reply(timeoutVersion({ ...timeoutValues, handshakeSeconds: 45 }))); await saving;
  assert.equal(mutations(app).length, 1); assert.equal(app.nodes["submit-button"].disabled, true);
});

for (const status of [400, 404, 409]) test(`timeout HTTP ${status} retains values and same Draft, no create fallback`, async () => {
  const app = start((url, options) => options.method === "PUT" ? reply({}, status) : timeoutRoutes(url, options));
  await timeoutEditor(app); await editTimeout(app); await app.submit();
  assert.equal(app.nodes["timeout-handshake"].value, "45"); assert.equal(app.nodes["existing-draft"].value, "3");
  assert.match(app.nodes["draft-status"].textContent, /retained/); assert.equal(mutations(app).length, 1);
});

for (const failure of ["network", "500", "invalid JSON", "ID", "scope", "number", "Published", "timeout values"]) test(`timeout unknown ${failure} prevents retry until confirmed fresh read`, async () => {
  const app = start((url, options) => {
    if (options.method !== "PUT") return timeoutRoutes(url, options);
    if (failure === "network") throw new Error("private internal message");
    if (failure === "500") return reply({}, 500);
    if (failure === "invalid JSON") return { status: 200, json: async () => { throw new Error("bad JSON"); } };
    return reply(timeoutVersion(failure === "timeout values" ? timeoutValues : { ...timeoutValues, handshakeSeconds: 45 },
      { id: failure === "ID" ? 6 : 3, configurationId: failure === "scope" ? 9 : 2,
        number: failure === "number" ? 2 : 1, state: failure === "Published" ? "Published" : "Draft" }));
  });
  await timeoutEditor(app); await editTimeout(app); await app.submit(); await app.submit();
  assert.equal(mutations(app).length, 1); assert.equal(app.nodes["timeout-handshake"].value, "45");
  assert.equal(app.nodes["submit-button"].disabled, true); assert.match(app.nodes["draft-status"].textContent, /outcome unknown/);
  app.decisions.push(false); await app.nodes["reload-draft"].fire("click"); assert.equal(app.nodes["timeout-handshake"].value, "45");
  await app.nodes["reload-draft"].fire("click"); assert.equal(app.nodes["timeout-handshake"].value, "25");
  await editTimeout(app); assert.equal(app.nodes["submit-button"].disabled, false);
});

test("unknown timeout result stays locked across section switch and failed reload", async () => {
  let failed = false;
  const app = start((url, options) => {
    if (options.method === "PUT") { failed = true; throw new Error("offline"); }
    if (failed && url === versionsURL) throw new Error("offline");
    return timeoutRoutes(url, options);
  });
  await timeoutEditor(app); await editTimeout(app); await app.submit();
  await app.nodes["reload-draft"].fire("click"); assert.equal(app.nodes["timeout-handshake"].value, "45");
  await app.select("draft-section", "listener"); await editHost(app); await app.submit();
  assert.equal(mutations(app).length, 1); assert.equal(app.nodes["submit-button"].disabled, true);
});

test("late timeout reload cannot overwrite another mode or its creation controls", async () => {
  const pending = deferred(); let calls = 0;
  const app = start((url, options) => url === versionsURL && ++calls === 3 ? pending.promise : timeoutRoutes(url, options));
  await timeoutEditor(app); const loading = app.nodes["reload-draft"].fire("click");
  await app.select("creation-mode", "new-workspace"); pending.resolve(reply([timeoutVersion({ ...timeoutValues, handshakeSeconds: 99 })])); await loading;
  assert.equal(app.nodes["creation-mode"].value, "new-workspace"); assert.equal(app.nodes["timeout-fields"].hidden, true);
  assert.equal(app.nodes["submit-button"].textContent, "Create and publish");
});

test("timeout Save does not adopt unrelated address values from response", async () => {
  const app = start((url, options) => options.method === "PUT"
    ? reply(timeoutVersion(JSON.parse(options.body), { listener: { host: "external.example", port: 9999 } })) : timeoutRoutes(url, options));
  await timeoutEditor(app); await editTimeout(app); await app.submit(); await app.select("draft-section", "listener");
  assert.equal(app.nodes["listener-host"].value, "127.0.0.1"); assert.equal(app.nodes["listener-port"].value, "8080");
});

test("address Save does not adopt unrelated timeout values from response", async () => {
  const app = start((url, options) => options.method === "PUT"
    ? reply(timeoutVersion({ ...timeoutValues, idleSeconds: 888 }, { listener: JSON.parse(options.body) })) : timeoutRoutes(url, options));
  await editor(app); await editHost(app); await app.submit(); await app.select("draft-section", "timeouts");
  assert.equal(app.nodes["timeout-idle"].value, "90");
});

for (const timeouts of [null, {}, { ...timeoutValues, readSeconds: -1 }, { ...timeoutValues, idleSeconds: 86401 }, { ...timeoutValues, writeSeconds: 1.5 }]) test("invalid timeout GET data cannot open Draft or enable Save", async () => {
  const app = start((url, options) => url === versionsURL ? reply([timeoutVersion(timeouts)]) : timeoutRoutes(url, options));
  await editor(app, false); await app.submit(); assert.equal(mutations(app).length, 0); assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes["existing-draft"].children.length, 1);
});

const invalidListenerHosts = [
  "127.0.0.1.4.5.6.7.8.9.0", "192.168.1.999", "127.0.0.1.", "1..2.3", "127.00.0.1",
  "http://localhost", "localhost:8080", "[::1]", "fe80::1%eth0", "::ffff:192.0.02.128", "-bad.host", "bad-.host",
  "2001:::1", "1::2::3", "1:2:3:4:5:6::192.0.2.128", "1:2:3:4:5:6:7", "1:2:3:4:5:6:7:",
  "foo\n.bar", "\ufefflocalhost", "ä.example", "a".repeat(64) + ".example", "a".repeat(256), "", " \t ",
];
const invalidListenerPorts = ["8777777777777777777777", "0", "000", "65536", "99999", "-1", "+1", "1.5", "1e3", "0x50", " 80 ", "80\n", "", "８０"];

async function listenerInput(app, field, value, event = "input") {
  const input = app.nodes[`listener-${field}`];
  input.value = value;
  await input.fire(event, { inputType: "insertFromPaste" });
  return input;
}

for (const [flow, setup, route] of [
  ["new workspace", async () => {}, routes],
  ["existing workspace", async (app) => {
    await app.select("creation-mode", "new-configuration");
    await app.select("existing-workspace", "1");
  }, routes],
  ["existing Draft", editor, editorRoutes],
]) test(`${flow} rejects invalid Listener host and port before any mutation`, async () => {
  const app = start(route);
  await setup(app);
  for (const [field, invalid, valid] of [
    ["host", invalidListenerHosts, "localhost"],
    ["port", invalidListenerPorts, "8081"],
  ]) {
    for (const value of invalid) {
      const input = await listenerInput(app, field, value);
      const error = app.nodes[`listener-${field}-error`];
      assert.notEqual(error.textContent, "", JSON.stringify(value));
      assert.equal(input.attributes["aria-invalid"], "true");
      await input.fire("blur");
      assert.notEqual(error.textContent, "", JSON.stringify(value));
      input.focused = false;
      await app.submit();
      assert.equal(input.focused, true);
      assert.equal(input.value, value);
      assert.equal(mutations(app).length, 0);
      await listenerInput(app, field, valid);
      assert.equal(error.textContent, "");
      assert.equal(input.attributes["aria-invalid"], undefined);
      assert.doesNotMatch(app.nodes["flow-status"].textContent, /highlighted Listener fields/);
    }
  }
});

test("blur validates a field and submit focuses host before port when both are invalid", async () => {
  const app = start(routes);
  const host = await listenerInput(app, "host", "", "blur");
  const port = await listenerInput(app, "port", "", "blur");
  assert.match(app.nodes["listener-host-error"].textContent, /host/);
  assert.match(app.nodes["listener-port-error"].textContent, /port/);
  await app.submit();
  assert.equal(host.focused, true);
  assert.equal(port.focused, undefined);
  assert.equal(mutations(app).length, 0);
});

for (const [host, rawPort, port, canonicalHost = host] of [
  ["127.0.0.1", "1", 1], ["0.0.0.0", "65535", 65535], ["::", "8081", 8081],
  ["2001:DB8::1", "8081", 8081], ["::ffff:192.0.2.128", "8081", 8081],
  ["1:2:3:4:5:6:192.0.2.128", "8081", 8081], ["1:2:3:4:5:6:7:8", "8081", 8081],
  ["localhost", "0".repeat(30) + "8081", 8081], ["App-1.example.", "8081", 8081],
  ["label.123", "8081", 8081], ["123", "8081", 8081], ["\u0085 localhost \u0085", "8081", 8081, "localhost"],
]) test(`same Draft accepts valid Listener address ${JSON.stringify(host)} and port ${port}`, async () => {
  const app = start(editorRoutes);
  await editor(app);
  await listenerInput(app, "host", host);
  await listenerInput(app, "port", rawPort);
  await app.submit();
  const sent = mutations(app);
  assert.equal(sent.length, 1);
  assert.equal(sent[0].url, `${versionsURL}/3/listener`);
  assert.equal(sent[0].options.method, "PUT");
  assert.deepEqual(JSON.parse(sent[0].options.body), { host: canonicalHost, port });
  assert.match(app.nodes["flow-status"].textContent, /saved to the existing Draft/);
});

test("configuration creation accepts IPv6 and keeps its original publish sequence", async () => {
  let listener;
  const app = start((url, options) => {
    if (url.endsWith("/listener")) {
      listener = JSON.parse(options.body);
      return reply(version("Draft", { listener }));
    }
    if (url.endsWith("/publish")) return reply(version("Published", { listener }));
    return routes(url, options);
  });
  await listenerInput(app, "host", "2001:db8::1");
  await listenerInput(app, "port", "65535");
  await app.submit();
  assert.deepEqual(listener, { host: "2001:db8::1", port: 65535 });
  assert.deepEqual(mutations(app).map(({ options }) => options.method), ["POST", "POST", "POST", "PUT", "POST"]);
  assert.equal(app.nodes["result-url"].textContent, "ws://[2001:db8::1]:65535/ws");
});

function previewRoutes(publishedListener = (listener) => listener) {
  let listener;
  return (url, options) => {
    if (url.endsWith("/listener")) {
      listener = JSON.parse(options.body);
      return reply(version("Draft", { listener }));
    }
    if (url.endsWith("/publish")) return reply(version("Published", { listener: publishedListener(listener) }));
    return routes(url, options);
  };
}

const wildcardPreview = "This listener binds to all interfaces. Use an address the WebSocket client can reach.";
const wildcardPreviewRU = "Listener привязан ко всем интерфейсам. Используйте адрес, доступный WebSocket-клиенту.";

for (const [host, origin] of [
  ["0.0.0.0", "http://localhost"],
  ["::", "https://control.example.test:8443"],
  ["0:0:0:0:0:0:0:0", "http://localhost"],
  ["0000::0000", "http://localhost"],
  ["::ffff:0.0.0.0", "http://localhost"],
  ["0:0:0:0:0:FFFF:0000:0000", "http://localhost"],
]) test(`wildcard Preview for ${host} at ${origin} preserves published bind values`, async () => {
  const app = start(previewRoutes(), new Map(), origin);
  if (origin.startsWith("https:")) {
    await app.select("creation-mode", "new-configuration");
    await app.select("existing-workspace", "1");
  }
  await listenerInput(app, "host", host);
  await listenerInput(app, "port", "65535");
  await app.submit();

  assert.deepEqual(JSON.parse(mutations(app).find(({ options }) => options.method === "PUT").options.body), { host, port: 65535 });
  assert.equal(app.nodes["listener-host"].value, host);
  assert.equal(app.nodes["listener-port"].value, "65535");
  assert.equal(app.nodes["result-state"].textContent, "Published");
  assert.equal(app.nodes["result-version"].textContent, "1");
  assert.equal(app.nodes["result-url-row"].hidden, false);
  assert.equal(app.nodes["result-url-warning"].hidden, false);
  assert.equal(app.nodes["result-url"].textContent, wildcardPreview);
  assert.ok(app.requests.every(({ url }) => url.startsWith(base)));
  assert.deepEqual(app.navigationAttempts, []);
});

test("specific Preview preserves the publish response address, scheme, port and path", async () => {
  for (const [host, port, authority] of [
    ["192.0.2.10", 1, "192.0.2.10"],
    ["::1", 65535, "[::1]"],
    ["2001:DB8::1", 8081, "[2001:DB8::1]"],
    ["::ffff:192.0.2.128", 8081, "[::ffff:192.0.2.128]"],
    ["App-1.example.", 8081, "App-1.example."],
    ["0", 8081, "0"],
  ]) {
    const app = start(previewRoutes(() => ({ host, port })), new Map(), "https://control.example.test:8443");
    await app.submit();
    assert.deepEqual(JSON.parse(mutations(app).find(({ options }) => options.method === "PUT").options.body),
      { host: "127.0.0.1", port: 8080 });
    assert.equal(app.nodes["result-url"].textContent, `ws://${authority}:${port}/ws`);
    assert.equal(app.nodes["result-state"].textContent, "Published");
  }
});

test("Preview replaces the localized wildcard guidance and URL in successive results", async () => {
  const app = start(previewRoutes());
  const preview = app.nodes["result-url"];
  const toggle = async (expected) => {
    const before = app.requests.length;
    await app.nodes["control-language"].fire("click");
    assert.equal(preview.textContent, expected);
    assert.equal(app.requests.length, before);
  };

  await listenerInput(app, "host", "0.0.0.0");
  await app.submit();
  assert.equal(preview.textContent, wildcardPreview);
  await toggle(wildcardPreviewRU);

  await app.again();
  assert.equal(preview.textContent, "");
  await toggle("");
  await listenerInput(app, "host", "2001:db8::1");
  await app.submit();
  const url = "ws://[2001:db8::1]:8080/ws";
  assert.equal(preview.textContent, url);
  await toggle(url);

  await app.again();
  await listenerInput(app, "host", "::");
  await app.submit();
  assert.equal(preview.textContent, wildcardPreviewRU);
  await toggle(wildcardPreview);
});

test("an unexpected TLS publish response still leaves the Preview hidden", async () => {
  for (const tls of [{ enabled: true }, {}]) {
    const app = start(previewRoutes((listener) => ({ ...listener, tls })));
    await listenerInput(app, "host", "::");
    await app.submit();
    assert.equal(app.nodes["result-url-row"].hidden, true);
    assert.equal(app.nodes["result-url"].textContent, "");
    assert.match(app.nodes["flow-status"].textContent, /outcome unknown/i);
    assert.equal(mutations(app).filter(({ url }) => url.endsWith("/publish")).length, 1);
  }
});

function fieldRejection(field, message) {
  return reply({ error: { code: "validation_failed", message: `${field}: ${message}` } }, 400);
}

test("Draft API field rejection survives blur and preserves input until correction", async () => {
  const app = start((url, options) => options.method === "PUT" && JSON.parse(options.body).host === "localhost"
    ? fieldRejection("host", "must be a valid IP address or hostname") : editorRoutes(url, options));
  await editor(app);
  const host = await listenerInput(app, "host", "localhost");
  await app.submit();
  assert.equal(host.value, "localhost");
  assert.equal(host.focused, true);
  assert.equal(host.disabled, false);
  assert.equal(host.attributes["aria-invalid"], "true");
  assert.equal(app.nodes["listener-host-error"].textContent, "must be a valid IP address or hostname");
  assert.match(app.nodes["draft-status"].textContent, /changes are retained/);
  await host.fire("blur");
  await app.submit();
  assert.equal(mutations(app).length, 1);
  assert.equal(app.nodes["listener-host-error"].textContent, "must be a valid IP address or hostname");
  await listenerInput(app, "host", "example.test");
  assert.equal(app.nodes["listener-host-error"].textContent, "");
  await app.submit();
  assert.deepEqual(mutations(app).map((entry) => entry.url), [`${versionsURL}/3/listener`, `${versionsURL}/3/listener`]);
  assert.equal(app.nodes["existing-draft"].value, "3");
});

for (const reuseWorkspace of [false, true]) test(`creation reports confirmed partial writes after Listener validation rejection (${reuseWorkspace ? "existing" : "new"} Workspace)`, async () => {
  const app = start((url, options) => url.endsWith("/listener")
    ? fieldRejection("port", "must be between 1 and 65535") : routes(url, options));
  if (reuseWorkspace) {
    await app.select("creation-mode", "new-configuration");
    await app.select("existing-workspace", "1");
  }
  const port = await listenerInput(app, "port", "8081");
  await app.submit();
  assert.equal(port.value, "8081");
  assert.equal(app.nodes["listener-port-error"].textContent, "must be between 1 and 65535");
  assert.equal(app.nodes["listener-host-error"].textContent, "");
  assert.equal(app.nodes["flow-status"].focused, true);
  assert.match(app.nodes["flow-status"].textContent, reuseWorkspace
    ? /Created Configuration #2 in Workspace #1 and Draft #3/ : /Created Workspace #1, Configuration #2 and Draft #3/);
  assert.match(app.nodes["flow-status"].textContent, /Studio did not publish the Draft.*Inspect Dashboard/);
  assert.deepEqual(mutations(app).map(({ options }) => options.method), reuseWorkspace ? ["POST", "POST", "PUT"] : ["POST", "POST", "POST", "PUT"]);
  await app.submit();
  assert.equal(mutations(app).length, reuseWorkspace ? 3 : 4);
  await app.again();
  assert.equal(app.nodes["listener-port-error"].textContent, "");
});

test("timeout validation rejection does not project Listener field errors", async () => {
  const app = start((url, options) => url.endsWith("/listener/timeouts")
    ? fieldRejection("port", "not a Listener address reply") : timeoutRoutes(url, options));
  await timeoutEditor(app);
  await editTimeout(app);
  await app.submit();
  assert.match(app.nodes["flow-status"].textContent, /HTTP 400/);
  assert.equal(app.nodes["listener-port-error"].textContent, "");
});

test("invalid Listener message survives cancelled navigation and clears after confirmed section change", async () => {
  const app = start(editorRoutes);
  await editor(app);
  await listenerInput(app, "host", "127.0.0.1.");
  app.decisions.push(false);
  await app.select("draft-section", "timeouts");
  assert.equal(app.nodes["listener-host"].value, "127.0.0.1.");
  assert.match(app.nodes["listener-host-error"].textContent, /IPv4/);
  await app.select("draft-section", "timeouts");
  assert.equal(app.nodes["listener-host"].value, "127.0.0.1");
  assert.equal(app.nodes["listener-host-error"].textContent, "");
});

test("legacy dotted numeric host stays readable while only address writes require correction", async () => {
  const legacyHost = "127.0.0.1.4.5.6.7.8.9.0";
  const app = start((url, options) => {
    if (options.method === "GET" && url === versionsURL) return reply([
      timeoutVersion(timeoutValues, { listener: { host: legacyHost } }),
    ]);
    if (options.method === "PUT") return reply(
      timeoutVersion(JSON.parse(options.body), { listener: { host: legacyHost } }),
    );
    return timeoutRoutes(url, options);
  });
  await editor(app);
  assert.equal(app.nodes["listener-host"].value, legacyHost);
  await listenerInput(app, "port", "8081");
  await app.submit();
  assert.match(app.nodes["listener-host-error"].textContent, /IPv4/);
  assert.equal(mutations(app).length, 0);
  await app.select("draft-section", "timeouts");
  await editTimeout(app);
  await app.submit();
  const [saved] = mutations(app);
  assert.equal(mutations(app).length, 1);
  assert.equal(saved.url, `${versionsURL}/3/listener/timeouts`);
  assert.deepEqual(JSON.parse(saved.options.body), { ...timeoutValues, handshakeSeconds: 45 });
  assert.match(app.nodes["flow-status"].textContent, /Timeouts saved to the existing Draft/);
});

test("language changes preserve active Draft, local timeout validation and translated Save result", async () => {
  const storage = new Map();
  const app = start(timeoutRoutes, storage);
  assert.equal(app.document.documentElement.lang, "en");
  assert.equal(app.nodes["control-language-code"].textContent, "EN");
  assert.equal(app.nodes["control-language"].attributes["aria-label"], "EN (English). Switch to Russian.");
  await timeoutEditor(app);
  await editTimeout(app, "301");
  await editTimeout(app, "-1", "timeout-idle");
  await app.submit();
  const values = () => ["creation-mode", "existing-workspace", "existing-configuration", "existing-draft",
    "draft-section", "timeout-handshake"].map((id) => app.nodes[id].value);
  const before = values();
  const reads = app.requests.length;
  for (const locale of ["ru", "en", "ru"]) {
    await app.nodes["control-language"].fire("click");
    assert.equal(app.document.documentElement.lang, locale);
    assert.equal(app.nodes["control-language-code"].textContent, locale.toUpperCase());
    assert.equal(app.nodes["control-language"].attributes["aria-label"], locale === "ru"
      ? "RU (русский). Переключить на английский." : "EN (English). Switch to Russian.");
    assert.match(app.nodes["timeout-handshake-error"].textContent, locale === "ru" ? /Таймаут рукопожатия.*1.*300/ : /Handshake timeout.*1.*300/);
    assert.match(app.nodes["timeout-idle-error"].textContent, locale === "ru" ? /Таймаут простоя.*0.*86400/ : /Idle timeout.*0.*86400/);
    assert.deepEqual(values(), before);
    assert.equal(app.requests.length, reads);
  }
  await editTimeout(app, "35");
  await editTimeout(app, String(timeoutValues.idleSeconds), "timeout-idle");
  await app.submit();
  assert.match(app.nodes["flow-status"].textContent, /Таймауты сохранены/);
  await app.nodes["control-language"].fire("click");
  assert.match(app.nodes["flow-status"].textContent, /Timeouts saved/);
  await app.nodes["control-language"].fire("click");
  assert.match(app.nodes["flow-status"].textContent, /Таймауты сохранены/);
  assert.deepEqual(values().slice(0, -1), before.slice(0, -1));
  assert.equal(app.nodes["timeout-handshake"].value, "35");
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.deepEqual(mutations(app).map(({ url, options }) => [url, JSON.parse(options.body)]), [
    [`${versionsURL}/3/listener/timeouts`, { ...timeoutValues, handshakeSeconds: 35 }],
  ]);
  assert.equal(app.requests.length, reads + 1);
  assert.equal(app.confirms.length, 0);
  assert.equal(start(timeoutRoutes, storage).document.documentElement.lang, "ru");
});

test("translated listener rejection stays pinned until the rejected value is corrected", async () => {
  const app = start((url, options) => options.method === "PUT" && JSON.parse(options.body).host === "localhost"
    ? fieldRejection("host", "must be a valid IP address or hostname") : editorRoutes(url, options));
  await editor(app);
  const input = await listenerInput(app, "host", "localhost");
  await app.submit();
  await app.nodes["control-language"].fire("click");
  assert.match(app.nodes["listener-host-error"].textContent, /корректный IP-адрес/);
  assert.match(app.nodes["flow-status"].textContent, /выделенные поля/);
  assert.equal(input.attributes["aria-invalid"], "true");
  await input.fire("blur");
  await app.submit();
  assert.equal(mutations(app).length, 1);
  await listenerInput(app, "host", "example.test");
  assert.equal(app.nodes["listener-host-error"].textContent, "");
  assert.equal(app.nodes["flow-status"].textContent, "Готово.");
});

test("missing translation uses English and both pages have a Russian entry for all marked content", () => {
  const nodes = [new Element(), new Element()];
  const code = new Element();
  const unlisted = "Unlisted message {0}";
  for (const file of ["index.html", "dashboard.html"]) {
    const html = fs.readFileSync(path.join(__dirname, "assets", file), "utf8");
    for (const [, copy, label] of html.matchAll(/\bdata-i18n>([^<]+)|\bdata-i18n-label aria-label="([^"]+)"/g)) {
      const key = copy || label;
      if (key) {
        const node = new Element();
        node.textContent = key;
        nodes.push(node);
      }
    }
  }
  nodes[1].textContent = unlisted;
  const env = vm.createContext({
    window: { addEventListener() {} },
    document: { documentElement: {}, getElementById: (id) => id === "control-language" ? nodes[0] : code,
      querySelectorAll: (selector) => selector === "[data-i18n]" ? nodes.slice(1) : [] },
    localStorage: { getItem: () => "unsupported", setItem: () => { throw new Error("storage unavailable"); } },
  });
  vm.runInContext(languageScript, env);
  assert.equal(env.document.documentElement.lang, "en");
  nodes[0].fire("click");
  assert.equal(code.textContent, "RU");
  assert.equal(env.document.documentElement.lang, "ru");
  assert.equal(vm.runInContext('ControlLanguage.text(ControlLanguage.message("Unlisted message {0}", 1))', env), "Unlisted message 1");
  for (const node of nodes.slice(2)) assert.match(node.textContent, /[А-Яа-яЁё]/);
});

test("dirty internal navigation opens one dialog and Escape preserves the draft", async () => {
  const app = start(editorRoutes);
  await editor(app);
  await editHost(app);
  app.navigation.autoConfirm = false;
  const original = app.follow("http://localhost/dashboard#workspaces");
  const duplicate = app.follow("http://localhost/dashboard#configurations");
  assert.equal(original.event.defaultPrevented, true);
  assert.equal(duplicate.event.defaultPrevented, true);
  assert.equal(app.confirms.length, 1);
  const before = app.requests.length;
  await app.nodes["studio-confirmation"].fire("cancel");
  await original.result;
  assert.equal(app.requests.length, before);
  assert.deepEqual(app.navigationAttempts, []);
  assert.equal(app.nodes["listener-host"].value, "localhost");
  assert.equal(app.nodes["existing-draft"].value, "3");
  assert.equal(app.nodes["draft-section"].value, "listener");
  assert.equal(original.link.focused, true);
  assert.equal(app.nodes["studio-confirmation"].attributes["aria-describedby"], "confirmation-message");
});

test("confirmed departure attempts the captured route once and later edits still trigger native unload", async () => {
  const app = start(editorRoutes);
  await editor(app);
  await editHost(app);
  app.navigation.autoConfirm = false;
  app.navigation.fail = true;
  const leaving = app.follow("http://localhost/dashboard#workspaces");
  await app.nodes["confirmation-accept"].fire("click");
  await app.nodes["confirmation-accept"].fire("click");
  await leaving.result;
  assert.deepEqual(app.navigationAttempts, ["http://localhost/dashboard#workspaces"]);
  assert.equal(app.nodes["listener-host"].value, "127.0.0.1");
  assert.equal(app.nodes["existing-draft"].value, "3");
  assert.match(app.nodes["flow-status"].textContent, /Could not open the requested page/);
  await editHost(app);
  const unload = { preventDefault() { this.prevented = true; } };
  app.windowEvents.beforeunload(unload);
  assert.equal(unload.prevented, true);
});

test("dirty desktop self reload is guarded while anchors, external and new-tab links retain browser behavior", async () => {
  const app = start(editorRoutes);
  await editor(app);
  await editHost(app);
  app.decisions.push(false);
  const same = app.follow("http://localhost/");
  assert.equal(same.event.defaultPrevented, true);
  await same.result;
  for (const [url, opts] of [
    ["http://localhost/#studio"], ["https://example.test/"],
    ["http://localhost/dashboard", { ctrlKey: true }],
    ["http://localhost/dashboard", { link: { target: "_blank" } }],
    ["http://localhost/dashboard", { link: { hasAttribute: () => true } }],
  ]) assert.equal(app.follow(url, opts).event.defaultPrevented, false);
  assert.equal(app.confirms.length, 1);
});

test("unknown save departure keeps its warning and requires a fresh read before Save on return", async () => {
  const app = start((url, options) => options.method === "PUT" ? reply({}, 500) : editorRoutes(url, options));
  await editor(app);
  await editHost(app);
  await app.submit();
  app.navigation.autoConfirm = false;
  const pending = app.follow("http://localhost/dashboard");
  assert.equal(app.nodes["confirmation-warning"].hidden, false);
  assert.equal(app.nodes["studio-confirmation"].attributes["aria-describedby"], "confirmation-message confirmation-warning");
  await app.nodes["confirmation-accept"].fire("click");
  await pending.result;
  assert.deepEqual(app.navigationAttempts, ["http://localhost/dashboard"]);
  assert.equal(app.nodes["existing-draft"].value, "");
  assert.equal(app.nodes["submit-button"].disabled, true);
  const count = app.requests.length;
  await app.select("existing-draft", "3");
  assert.equal(app.requests.length, count + 1);
  assert.equal(app.requests.at(-1).options.method, "GET");
});

function apiError(status, code) {
  return reply({ error: { code, message: "server detail" } }, status);
}

async function assertStaleActionsBlocked(app, mutationCount) {
  assert.equal(app.nodes["existing-draft"].value, "3");
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes["publish-draft"].disabled, true);
  await app.submit();
  await app.submit();
  await app.nodes["publish-draft"].fire("click");
  assert.equal(mutations(app).length, mutationCount);
}

for (const [section, field, original, local] of [
  ["listener", "listener-host", "127.0.0.1", "localhost"],
  ["timeouts", "timeout-handshake", "10", "45"],
]) test(`typed lifecycle rejection blocks ${section} Save and Publish with retained input and focus`, async () => {
  const app = start((url, options) => options.method === "PUT"
    ? apiError(409, "version_not_editable") : editorRoutes(url, options));
  await editor(app);
  await app.select("draft-section", section);
  const input = app.nodes[field];
  input.value = local;
  await input.fire("input");
  await app.submit();
  assert.equal(input.value, local);
  assert.match(app.nodes["flow-status"].textContent, /no longer a Draft.*still in the form/);
  assert.equal(app.nodes["flow-status"].focused, true);
  assert.equal(app.nodes["existing-draft"].children.some((option) => option.value === "6"), true);
  await assertStaleActionsBlocked(app, 1);

  input.value = original;
  await input.fire("input");
  await assertStaleActionsBlocked(app, 1);
  input.value = local;
  await input.fire("input");
  await app.nodes["reload-draft"].fire("click"); // A contradictory read cannot unlock this editor.
  assert.equal(input.value, local);
  assert.equal(app.confirms.length, 0);
  assert.match(app.nodes["draft-status"].textContent, /no longer a Draft/);
  await assertStaleActionsBlocked(app, 1);

  app.decisions.push(false);
  const leave = app.follow("http://localhost/dashboard");
  assert.equal(leave.event.defaultPrevented, true);
  await leave.result;
  assert.equal(input.value, local);
  app.decisions.push(false);
  await app.select("existing-draft", "6");
  await assertStaleActionsBlocked(app, 1);
  app.decisions.push(true);
  await app.select("existing-draft", "6");
  assert.equal(app.nodes["existing-draft"].value, "6");
  assert.equal(app.nodes["publish-draft"].disabled, false);
});

for (const [name, result, expected] of [
  ["Published", () => reply([version("Published"), version("Draft", { id: 6, number: 2 })]), /no longer a Draft/],
  ["Archived", () => reply([version("Archived")]), /no longer a Draft/],
  ["missing Draft", () => reply([version("Draft", { id: 6, number: 2 })]), /Draft is unavailable/],
  ["reused ID", () => reply([version("Draft", { createdAt: "2026-01-02T12:00:00Z" })]), /Draft is unavailable/],
  ["missing Configuration", () => apiError(404, "configuration_not_found"), /Draft is unavailable/],
]) test(`Reload confirms ${name} and preserves dirty local values`, async () => {
  let changed = false;
  const app = start((url, options) => changed && url === versionsURL ? result() : editorRoutes(url, options));
  await editor(app);
  await editHost(app);
  changed = true;
  await app.nodes["reload-draft"].fire("click");
  assert.equal(app.nodes["listener-host"].value, "localhost");
  assert.match(app.nodes["draft-status"].textContent, expected);
  await assertStaleActionsBlocked(app, 0);
});

for (const code of ["configuration_not_found", "version_not_found"]) test(`Save reports scoped ${code} in RU`, async () => {
  const app = start((url, options) => options.method === "PUT" ? apiError(404, code) : editorRoutes(url, options),
    new Map([["uwp-control-language", "ru"]]));
  await editor(app);
  await editHost(app);
  await app.submit();
  assert.equal(app.nodes["listener-host"].value, "localhost");
  assert.match(app.nodes["draft-status"].textContent, /Этот черновик недоступен.*правки остались/);
  assert.equal(app.nodes["flow-status"].focused, true);
  await assertStaleActionsBlocked(app, 1);
});

test("ambiguous HTTP conflicts do not prove lifecycle state", async () => {
  for (const response of [reply({}, 409), apiError(409, "version_not_publishable"), reply({}, 404),
    { status: 409, json: async () => { throw new SyntaxError("malformed"); } }]) {
    const app = start((url, options) => options.method === "PUT" ? response : editorRoutes(url, options));
    await editor(app);
    await editHost(app);
    await app.submit();
    assert.equal(app.nodes["listener-host"].value, "localhost");
    assert.doesNotMatch(app.nodes["draft-status"].textContent, /no longer a Draft|Draft is unavailable/);
    assert.equal(app.nodes["submit-button"].disabled, false);
  }

  const server = publicationServer(), app = start(server.route);
  server.onPublish = () => apiError(409, "version_not_editable");
  await editor(app);
  await app.nodes["publish-draft"].fire("click");
  assert.match(app.nodes["flow-status"].textContent, /Publish outcome unknown/);
  await app.nodes["reload-draft"].fire("click");
  assert.equal(app.nodes["publish-draft"].disabled, false);
  assert.equal(server.attempts, 1);
});

test("Publish preflight distinguishes scoped absence from an untrusted status or failed read", async () => {
  let failure;
  const app = start((url, options) => {
    if (url === versionsURL && failure) return failure();
    return editorRoutes(url, options);
  });
  await editor(app);
  for (const read of [() => { throw new TypeError("offline"); }, () => reply({}, 503),
    () => reply({}, 404), () => apiError(404, "version_not_found"),
    () => reply([version("Archived", { configurationId: 99 })]),
    () => reply([version("Draft", { createdAt: "2026" })])]) {
    failure = read;
    await app.nodes["publish-draft"].fire("click");
    assert.match(app.nodes["flow-status"].textContent, /Could not check the stored Draft/);
    assert.equal(app.nodes["existing-draft"].value, "3");
    assert.equal(app.nodes["publish-draft"].disabled, false);
  }
  failure = () => apiError(404, "configuration_not_found");
  await app.nodes["publish-draft"].fire("click");
  assert.match(app.nodes["draft-status"].textContent, /Draft is unavailable/);
  await assertStaleActionsBlocked(app, 0);
});

test("malformed creation timestamp on Reload preserves the active editor without marking it stale", async () => {
  let malformed = false;
  const app = start((url, options) => malformed && url === versionsURL
    ? reply([version("Draft", { createdAt: "not a timestamp" })]) : editorRoutes(url, options));
  await editor(app);
  await editHost(app);
  malformed = true;
  await app.nodes["reload-draft"].fire("click");
  assert.equal(app.nodes["existing-draft"].value, "3");
  assert.equal(app.nodes["listener-host"].value, "localhost");
  assert.equal(app.nodes["submit-button"].disabled, false);
  assert.match(app.nodes["flow-status"].textContent, /Could not open Drafts/);
  assert.equal(mutations(app).length, 0);
});

test("late scoped 404 from Reload cannot invalidate a Draft in a newer editor selection", async () => {
  const oldRead = deferred();
  let delay = false;
  const app = start((url, options) => delay && url === versionsURL ? oldRead.promise : editorRoutes(url, options));
  await editor(app);
  delay = true;
  const pending = app.nodes["reload-draft"].fire("click");
  await settle();
  await app.select("creation-mode", "new-workspace");
  delay = false;
  await editor(app, false);
  await app.select("existing-draft", "6");
  oldRead.resolve(apiError(404, "configuration_not_found"));
  await pending;
  assert.equal(app.nodes["existing-draft"].value, "6");
  assert.equal(app.nodes["publish-draft"].disabled, false);
  assert.doesNotMatch(app.nodes["draft-status"].textContent, /unavailable/);
});

const previewCreatedAt = "2026-01-01T12:00:00Z";
const previewQuery = `sourcePreview=1&workspaceId=1&configurationId=2&versionId=3&createdAt=${encodeURIComponent(previewCreatedAt)}`;
const copiedAt = "2026-02-02T03:04:05Z";
function previewVersion(state, extra = {}) {
  return {
    id: 3, configurationId: 2, number: 4, state, createdAt: previewCreatedAt, updatedAt: previewCreatedAt,
    ...extra,
  };
}
function previewHandlers() {
  return { handlers: [], routing: null };
}
function previewRoute(state, copy) {
  return (url, options) => {
    if (options.method === "GET" && String(url).split("?")[0].endsWith("/versions")) return reply([previewVersion(state)]);
    if (options.method === "GET") return reply(previewHandlers());
    if (options.method === "POST") return copy();
    return reply({}, 500);
  };
}
function assertPreviewShell(app) {
  assert.equal(app.nodes["studio-editor-panel"].hidden, true);
  assert.equal(app.nodes["studio-editor-panel"].inert, true);
  assert.equal(app.nodes["source-preview-panel"].hidden, false);
  assert.equal(app.nodes["result"].hidden, true);
  assert.equal(app.nodes["submit-button"].disabled, true);
  assert.equal(app.nodes["creation-mode"].value, "new-workspace");
}
function previewGets(app) {
  return app.requests.filter((entry) => entry.options.method === "GET");
}
async function loadedPreview(state = "Published", copy = () => reply({
  id: 9, configurationId: 2, number: 5, state: "Draft", createdAt: copiedAt,
}, 201), storage) {
  const app = start(previewRoute(state, copy), storage, `http://localhost/?${previewQuery}`);
  await settle();
  assert.equal(previewGets(app).length, 2);
  assert.equal(app.requests.some((entry) => entry.options.method !== "GET" || entry.url === base), false);
  assertPreviewShell(app);
  assert.equal(app.nodes["source-preview-copy"].disabled, false);
  assert.equal(app.navigationAttempts.length, 0);
  return app;
}

for (const state of ["Published", "Archived"]) test(`Source preview reads ${state} with two GETs and copies one Draft`, async () => {
  const app = await loadedPreview(state);
  await app.nodes["source-preview-copy"].fire("click");
  await settle();
  const posts = app.requests.filter((entry) => entry.options.method === "POST");
  assert.equal(posts.length, 1);
  assert.match(posts[0].url, /\/api\/v1\/workspaces\/1\/configurations\/2\/versions$/);
  assert.deepEqual(JSON.parse(posts[0].options.body), { sourceVersionId: 3 });
  assert.equal(app.navigationAttempts.length, 1);
  assert.equal(app.navigationAttempts[0], `http://localhost/?workspaceId=1&configurationId=2&versionId=9&createdAt=${encodeURIComponent(copiedAt)}`);
  assert.equal(app.nodes["source-preview-copy"].disabled, true);
  await app.nodes["source-preview-copy"].fire("click");
  await settle();
  assert.equal(app.requests.filter((entry) => entry.options.method === "POST").length, 1);
});

for (const query of [
  `sourcePreview=1&sourcePreview=1&workspaceId=1&configurationId=2&versionId=3&createdAt=${encodeURIComponent(previewCreatedAt)}`,
  `${previewQuery}&mode=existing-draft`,
  `sourcePreview=2&workspaceId=1&configurationId=2&versionId=3&createdAt=${encodeURIComponent(previewCreatedAt)}`,
  "sourcePreview=1",
  `sourcePreview=1&workspaceId=0&configurationId=2&versionId=3&createdAt=${encodeURIComponent(previewCreatedAt)}`,
  `sourcePreview=1&workspaceId=1&configurationId=2&versionId=3&createdAt=2026-01-01`,
]) test(`Invalid source preview link makes no requests: ${query}`, async () => {
  const app = start(() => { throw new Error("unexpected request"); }, undefined, `http://localhost/?${query}`);
  await settle();
  assert.equal(app.requests.length, 0);
  assertPreviewShell(app);
  assert.equal(app.nodes["source-preview-copy"].disabled, true);
  assert.equal(app.nodes["source-preview-status"].textContent, "Source preview is unavailable. Return to Dashboard.");
  assert.equal(app.navigationAttempts.length, 0);
});

test("Source preview denies a Draft state or a different createdAt without writing", async () => {
  for (const versions of [
    [previewVersion("Draft")],
    [previewVersion("Published", { createdAt: "2026-01-02T12:00:00Z" })],
    [previewVersion("Published", { configurationId: 8 })],
  ]) {
    const app = start((url, options) => {
      if (options.method === "POST") return reply({ id: 9, configurationId: 2, number: 5, state: "Draft", createdAt: copiedAt }, 201);
      if (String(url).split("?")[0].endsWith("/versions")) return reply(versions);
      return reply(previewHandlers());
    }, undefined, `http://localhost/?${previewQuery}`);
    await settle();
    assert.equal(app.requests.filter((entry) => entry.options.method === "POST").length, 0);
    await app.nodes["source-preview-copy"].fire("click");
    await settle();
    assert.equal(app.requests.filter((entry) => entry.options.method === "POST").length, 0);
    assert.equal(app.navigationAttempts.length, 0);
    assert.equal(app.nodes["source-preview-copy"].disabled, true);
  }
});

for (const body of [
  { id: 3, configurationId: 2, number: 5, state: "Draft", createdAt: copiedAt },
  { id: 9, configurationId: 2, number: 5, state: "Published", createdAt: copiedAt },
  { id: 9, configurationId: 8, number: 5, state: "Draft", createdAt: copiedAt },
  { id: 9, configurationId: 2, number: 5, state: "Draft", createdAt: "not-a-timestamp" },
  {},
]) test("Malformed source copy does not navigate or retry", async () => {
  const app = await loadedPreview("Published", () => reply(body, 201));
  await app.nodes["source-preview-copy"].fire("click");
  await settle();
  assert.equal(app.navigationAttempts.length, 0);
  assert.equal(app.requests.filter((entry) => entry.options.method === "POST").length, 1);
  await app.nodes["source-preview-copy"].fire("click");
  await settle();
  assert.equal(app.requests.filter((entry) => entry.options.method === "POST").length, 1);
  assert.equal(app.nodes["source-preview-copy"].disabled, true);
});

test("Failed Draft navigation stays on the disabled preview", async () => {
  const app = await loadedPreview();
  app.navigation.fail = true;
  await app.nodes["source-preview-copy"].fire("click");
  await settle();
  assert.equal(app.navigationAttempts.length, 1);
  assert.equal(app.nodes["source-preview-status"].textContent, "Draft was created but could not open. Return to Dashboard.");
  assert.equal(app.nodes["source-preview-copy"].disabled, true);
  await app.nodes["source-preview-copy"].fire("click");
  await settle();
  assert.equal(app.requests.filter((entry) => entry.options.method === "POST").length, 1);
});

test("pagehide disposes a source preview and drops a late read or copy", async () => {
  const pending = deferred();
  const app = start(() => pending.promise, undefined, `http://localhost/?${previewQuery}`);
  await settle();
  assert.equal(previewGets(app).length >= 1, true);
  app.windowEvents.pagehide({ persisted: true });
  pending.resolve(reply([previewVersion("Published")]));
  await settle();
  await app.nodes["source-preview-copy"].fire("click");
  await settle();
  assert.equal(app.requests.filter((entry) => entry.options.method === "POST").length, 0);
  assert.equal(app.navigationAttempts.length, 0);
  assert.equal(app.nodes["source-preview-copy"].disabled, true);
  assert.equal(app.nodes["source-preview-details"].textContent, "");
  assert.equal(app.nodes["source-preview-status"].textContent, "Source preview closed. Return to Dashboard and open it again.");
  assert.equal(app.nodes["creation-mode"].value, "new-workspace");
});

test("Operator resume closes source preview without opening the editor or copying", async () => {
  const app = await loadedPreview();
  await app.resume();
  await settle();
  assert.equal(app.requests.filter((entry) => entry.options.method === "POST").length, 0);
  assert.equal(app.navigationAttempts.length, 0);
  assert.equal(app.nodes["source-preview-copy"].disabled, true);
  assert.equal(app.nodes["studio-editor-panel"].hidden, true);
  assert.equal(app.nodes["source-preview-status"].textContent, "Source preview closed. Return to Dashboard and open it again.");
  await app.nodes["source-preview-copy"].fire("click");
  await settle();
  assert.equal(app.requests.filter((entry) => entry.options.method === "POST").length, 0);
});

test("Source preview status labels are fixed in Russian", async () => {
  const storage = new Map([["uwp-control-language", "ru"]]);
  const invalid = start(() => { throw new Error("unexpected request"); }, storage, "http://localhost/?sourcePreview=1");
  assert.equal(invalid.nodes["source-preview-status"].textContent, "Предпросмотр источника недоступен. Вернитесь в Dashboard.");
  const failed = await loadedPreview("Archived", () => reply({
    id: 9, configurationId: 2, number: 5, state: "Draft", createdAt: copiedAt,
  }, 201), storage);
  failed.navigation.fail = true;
  await failed.nodes["source-preview-copy"].fire("click");
  await settle();
  assert.equal(failed.nodes["source-preview-status"].textContent, "Черновик создан, но открыть его не удалось. Вернитесь в Dashboard.");
  const retained = await loadedPreview("Published", undefined, storage);
  retained.windowEvents.pagehide({ persisted: true });
  assert.equal(retained.nodes["source-preview-status"].textContent, "Предпросмотр источника закрыт. Вернитесь в Dashboard и откройте его снова.");
});
