"use strict";
const { readFileSync } = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const assert = require("node:assert/strict");
const test = require("node:test");

const root = __dirname;
const previewSource = readFileSync(path.join(root, "assets/source-preview.js"), "utf8");
const handlerSource = readFileSync(path.join(root, "assets/message-handlers-editor.js"), "utf8");
const languageSource = readFileSync(path.join(root, "assets/control-language.js"), "utf8");
const realSetTimeout = global.setTimeout;
const realClearTimeout = global.clearTimeout;

function installDocument() {
  const nodes = [];
  const byId = new Map();
  function createElement(tag) {
    const node = {
      tagName: String(tag).toLowerCase(),
      childNodes: [],
      attrs: {},
      listeners: {},
      disabled: false,
      _text: "",
      set textContent(value) {
        this._text = String(value);
        this.childNodes.length = 0;
      },
      get textContent() {
        if (this.childNodes.length === 0) return this._text;
        let combined = "";
        for (const child of this.childNodes) combined += child.textContent;
        return combined;
      },
      get firstChild() {
        return this.childNodes[0] || null;
      },
      setAttribute(name, value) {
        this.attrs[name] = String(value);
      },
      getAttribute(name) {
        return Object.prototype.hasOwnProperty.call(this.attrs, name) ? this.attrs[name] : null;
      },
      appendChild(child) {
        this.childNodes.push(child);
        return child;
      },
      removeChild(child) {
        const index = this.childNodes.indexOf(child);
        if (index >= 0) this.childNodes.splice(index, 1);
        return child;
      },
      addEventListener(type, fn) {
        if (!this.listeners[type]) this.listeners[type] = [];
        this.listeners[type].push(fn);
      },
      removeEventListener(type, fn) {
        const list = this.listeners[type] || [];
        this.listeners[type] = list.filter((entry) => entry !== fn);
      },
      dispatch(type) {
        const list = (this.listeners[type] || []).slice();
        for (const fn of list) fn();
      }
    };
    nodes.push(node);
    return node;
  }
  const documentStub = {
    documentElement: { lang: "" },
    createElement: createElement,
    getElementById(id) {
      if (!byId.has(id)) byId.set(id, createElement("button"));
      return byId.get(id);
    },
    querySelectorAll(selector) {
      if (selector === "[data-i18n]") return nodes.filter((node) => node.getAttribute("data-i18n") !== null);
      if (selector === "[data-i18n-label]") return nodes.filter((node) => node.getAttribute("data-i18n-label") !== null);
      return [];
    }
  };
  global.document = documentStub;
  global.window = { addEventListener() {} };
  global.localStorage = {
    getItem() { return null; },
    setItem() { throw new Error("storage write"); }
  };
  return { createElement: createElement };
}

installDocument();
const studio = vm.runInThisContext(
  handlerSource +
  "\n" +
  languageSource +
  "\n" +
  previewSource +
  "\n;({ UWPMessageHandlers: UWPMessageHandlers, ControlLanguage: ControlLanguage, UWPSourcePreview: UWPSourcePreview });",
  { filename: "source-preview-bundle.js" }
);
const api = studio.UWPMessageHandlers;
const previewApi = studio.UWPSourcePreview;
const canary = "<a href=\"https://evil.example/path?token=raw-token\"><img src=x onerror=alert(1)></a>";
const createdAt = "2026-12-29T15:04:05.123456789Z";
const allowedTags = new Set(["h2", "section", "dl", "dt", "dd", "p", "table", "thead", "tbody", "tr", "th", "td"]);

function pair() {
  return {
    handlers: [
      {
        id: "inventory",
        type: "http-request-reply",
        httpRequestReply: {
          url: "https://upstream.example.test/inventory " + canary,
          method: "GET",
          query: [{ name: "warehouse<script>", value: canary }],
          accept: "application/json",
          timeoutMs: 1500,
          auth: { mode: "basic", secretRef: "opaque-ref-inventory" }
        }
      },
      {
        id: "submit",
        type: "http-request-reply",
        httpRequestReply: {
          url: "https://upstream.example.test/submit",
          method: "POST",
          contentType: "text/plain; charset=utf-8",
          accept: "application/octet-stream",
          auth: { mode: "none" }
        }
      }
    ],
    routing: {
      routes: [
        { id: "off", enabled: false, priority: 2, matchers: null, handlerRef: "submit" },
        {
          id: "on",
          enabled: true,
          priority: 1,
          matchers: [
            { type: "message-type", value: canary },
            { type: "principal-kind", value: "authenticated" }
          ],
          handlerRef: "inventory"
        }
      ],
      defaultHandlerRef: "submit"
    }
  };
}

function emptyPair() {
  return { handlers: [], routing: null };
}

function target(versionID) {
  return {
    workspaceID: 9,
    configurationID: 8,
    versionID: versionID,
    createdAt: createdAt
  };
}

function sourceRow(versionID, number, state) {
  return {
    id: versionID,
    configurationId: 8,
    number: number,
    state: state,
    createdAt: createdAt
  };
}

function walk(node, visit) {
  visit(node);
  for (const child of node.childNodes) walk(child, visit);
}

function tagsOf(node) {
  const tags = [];
  walk(node, (entry) => tags.push(entry.tagName));
  return tags;
}

function panel(options) {
  const dom = global.document;
  const status = dom.createElement("div");
  const details = dom.createElement("div");
  const copyButton = dom.createElement("button");
  copyButton.disabled = false;
  const created = [];
  const calls = [];
  const mounted = previewApi.mount({
    status: status,
    details: details,
    copyButton: copyButton,
    target: options.target,
    requestJSON: function (pathArg, method, statusCode, body, signal) {
      calls.push({ path: pathArg, method: method, status: statusCode, body: body, signal: signal, length: arguments.length });
      if (typeof options.requestJSON === "function") return options.requestJSON({ path: pathArg, method: method, status: statusCode, body: body, signal: signal });
      return Promise.resolve(options.result);
    },
    onCreated: (draft) => {
      created.push(draft);
    }
  });
  return { status: status, details: details, copyButton: copyButton, created: created, calls: calls, mounted: mounted };
}

function transport(versionID, state, body, number) {
  return (call) => {
    if (call.method === "POST") return body;
    if (call.path.endsWith("/message-handlers")) return pair();
    return [
      sourceRow(versionID + 3, 1, "Draft"),
      sourceRow(versionID, number, state)
    ];
  };
}

function flush() {
  return new Promise((resolve) => {
    realSetTimeout(resolve, 0);
  });
}

test("preview asset is classic, frozen, and has no network, storage, or markup sinks", () => {
  assert.equal(typeof previewApi.mount, "function");
  assert.equal(Object.isFrozen(previewApi), true);
  assert.equal(previewSource.includes("innerHTML"), false);
  assert.equal(previewSource.includes("outerHTML"), false);
  assert.equal(previewSource.includes("insertAdjacentHTML"), false);
  assert.equal(previewSource.includes("localStorage"), false);
  assert.equal(previewSource.includes("sessionStorage"), false);
  assert.equal(previewSource.includes("fetch("), false);
  assert.equal(previewSource.includes("XMLHttpRequest"), false);
  assert.equal(previewSource.includes(".href"), false);
  assert.equal(previewSource.includes("document.write"), false);
  assert.equal(previewSource.includes("eval("), false);
  assert.equal(previewSource.includes("Publish"), false);
  assert.equal(previewSource.includes("UWPMessageHandlers.loadSourcePreview"), true);
  assert.equal(previewSource.includes("UWPMessageHandlers.copySource"), true);
});

test("load is a readonly GET preview and markup canaries stay inert text", async () => {
  const view = panel({
    target: target(7),
    requestJSON: transport(7, "Published", null, 4)
  });
  assert.equal(view.copyButton.disabled, true);
  assert.equal(view.copyButton.textContent, "Copy source into a new Draft");
  assert.equal(view.created.length, 0);
  await view.mounted.ready;
  assert.equal(view.calls.length, 2);
  assert.equal(view.calls[0].method, "GET");
  assert.equal(view.calls[0].status, 200);
  assert.equal(view.calls[0].body, undefined);
  assert.equal(view.calls[0].path, "/api/v1/workspaces/9/configurations/8/versions");
  assert.equal(view.calls[1].method, "GET");
  assert.equal(view.calls[1].path, "/api/v1/workspaces/9/configurations/8/versions/7/message-handlers");
  assert.equal(view.calls[0].signal, view.calls[1].signal);
  assert.equal(view.calls[0].signal.aborted, false);
  assert.equal(view.copyButton.disabled, false);
  assert.equal(view.status.textContent, "HTTP message handlers loaded.");
  const text = view.details.textContent;
  assert.equal(text.includes("Source preview"), true);
  assert.equal(text.includes("v4 · ID 7"), true);
  assert.equal(text.includes("Published"), true);
  assert.equal(text.includes(createdAt), true);
  assert.equal(text.includes("inventory"), true);
  assert.equal(text.includes("submit"), true);
  assert.equal(text.includes("GET"), true);
  assert.equal(text.includes("POST"), true);
  assert.equal(text.includes("text/plain; charset=utf-8"), true);
  assert.equal(text.includes("application/json"), true);
  assert.equal(text.includes("1500"), true);
  assert.equal(text.includes("basic"), true);
  assert.equal(text.includes("opaque-ref-inventory"), true);
  assert.equal(text.includes("none"), true);
  assert.equal(text.includes("Not configured"), true);
  assert.equal(text.includes("off"), true);
  assert.equal(text.includes("Disabled"), true);
  assert.equal(text.includes("Enabled"), true);
  assert.equal(text.includes("message-type"), true);
  assert.equal(text.includes("authenticated"), true);
  assert.equal(text.includes(canary), true);
  assert.equal(text.includes("warehouse<script>"), true);
  const tags = tagsOf(view.details);
  assert.equal(tags.includes("input"), false);
  assert.equal(tags.includes("textarea"), false);
  assert.equal(tags.includes("select"), false);
  assert.equal(tags.includes("button"), false);
  assert.equal(tags.includes("a"), false);
  assert.equal(tags.includes("script"), false);
  for (const tag of tags.slice(1)) assert.equal(allowedTags.has(tag), true, tag);
  walk(view.details, (node) => {
    assert.equal(Object.prototype.hasOwnProperty.call(node.attrs, "href"), false);
    assert.equal(Object.prototype.hasOwnProperty.call(node.attrs, "src"), false);
    for (const name of Object.keys(node.attrs)) {
      assert.equal(node.attrs[name].includes("raw-token"), false);
      assert.equal(node.attrs[name].includes("opaque-ref"), false);
    }
  });
  view.mounted.dispose();
  assert.equal(view.details.textContent, "");
  assert.equal(view.copyButton.disabled, true);
});

test("fixed labels translate and source values stay untranslated", async () => {
  const view = panel({
    target: target(11),
    requestJSON: transport(11, "Archived", null, 2)
  });
  await view.mounted.ready;
  assert.equal(view.details.textContent.includes("Archived"), true);
  assert.equal(view.details.textContent.includes(canary), true);
  global.document.getElementById("control-language").dispatch("click");
  const translated = view.details.textContent;
  assert.equal(translated.includes("Предпросмотр источника"), true);
  assert.equal(translated.includes("ID HTTP-обработчика"), true);
  assert.equal(translated.includes("Не настроено"), true);
  assert.equal(translated.includes("Выключено"), true);
  assert.equal(translated.includes(canary), true);
  assert.equal(translated.includes("Archived"), true);
  assert.equal(translated.includes("opaque-ref-inventory"), true);
  assert.equal(view.copyButton.textContent, "Копировать источник в новый черновик");
  global.document.getElementById("control-language").dispatch("click");
  view.mounted.dispose();
});

test("source preview routing heading is separate from the studio route count label", async () => {
  assert.equal(languageSource.includes('"Configured message routes": "Количество маршрутов сообщений"'), true);
  assert.equal(languageSource.includes('"Message routing": "Маршрутизация сообщений"'), true);
  const view = panel({
    target: target(11),
    requestJSON: transport(11, "Published", null, 3)
  });
  await view.mounted.ready;
  assert.equal(view.details.textContent.includes("Message routing"), true);
  assert.equal(view.details.textContent.includes("Configured message routes"), false);
  global.document.getElementById("control-language").dispatch("click");
  const translated = view.details.textContent;
  assert.equal(translated.includes("Маршрутизация сообщений"), true);
  assert.equal(translated.includes("Количество маршрутов сообщений"), false);
  global.document.getElementById("control-language").dispatch("click");
  view.mounted.dispose();
});

test("empty source states are explicit and copy stays disabled until a preview exists", async () => {
  const view = panel({
    target: target(12),
    requestJSON: (call) => {
      if (call.path.endsWith("/message-handlers")) return emptyPair();
      return [sourceRow(12, 1, "Published")];
    }
  });
  view.copyButton.disabled = false;
  view.copyButton.dispatch("click");
  await view.mounted.ready;
  assert.equal(view.calls.some((call) => call.method === "POST"), false);
  assert.equal(view.created.length, 0);
  assert.equal(view.details.textContent.includes("No HTTP message handlers are configured."), true);
  assert.equal(view.details.textContent.includes("No message routing is configured."), true);
  assert.equal(view.copyButton.disabled, false);
  view.mounted.dispose();
});

test("one explicit copy posts the loaded scope once and returns only a validated Draft", async () => {
  const createdDraft = {
    id: 50,
    configurationId: 8,
    number: 5,
    state: "Draft",
    createdAt: "2026-12-29T16:00:00Z"
  };
  const view = panel({
    target: target(7),
    requestJSON: transport(7, "Published", createdDraft, 4)
  });
  await view.mounted.ready;
  const sourceDetails = view.details.textContent;
  view.copyButton.dispatch("click");
  view.copyButton.dispatch("click");
  await flush();
  await flush();
  const posts = view.calls.filter((call) => call.method === "POST");
  assert.equal(posts.length, 1);
  assert.equal(posts[0].path, "/api/v1/workspaces/9/configurations/8/versions");
  assert.equal(posts[0].status, 201);
  assert.deepEqual(posts[0].body, { sourceVersionId: 7 });
  assert.equal(view.created.length, 1);
  assert.equal(view.created[0].state, "Draft");
  assert.equal(view.created[0].versionID, 50);
  assert.equal(view.created[0].number, 5);
  assert.equal(view.created[0].workspaceID, 9);
  assert.equal(view.created[0].configurationID, 8);
  assert.match(view.details.textContent, /v4 .* ID 7/);
  assert.equal(view.details.textContent, sourceDetails);
  assert.equal(view.status.textContent, "Draft created from this source. It has not been published.");
  assert.equal(view.copyButton.disabled, true);
  view.copyButton.dispatch("click");
  await flush();
  assert.equal(view.calls.filter((call) => call.method === "POST").length, 1);
  assert.equal(view.created.length, 1);
  view.mounted.dispose();
});

test("malformed copy and unknown errors stay redacted without another copy", async () => {
  const secret = "hunter2-raw-error-secret";
  const view = panel({
    target: target(7),
    requestJSON: (call) => {
      if (call.method === "POST") {
        return { id: "not-a-number", note: secret, configurationId: 8, number: 1, state: "Draft", createdAt: createdAt };
      }
      if (call.path.endsWith("/message-handlers")) return pair();
      return [sourceRow(7, 4, "Published")];
    }
  });
  await view.mounted.ready;
  view.copyButton.dispatch("click");
  await flush();
  await flush();
  assert.equal(view.created.length, 0);
  assert.equal(view.status.textContent, "Could not copy this source. Return to Dashboard and inspect existing Drafts. No new Draft was confirmed.");
  assert.equal(view.status.textContent.includes(secret), false);
  assert.equal(view.details.textContent.includes(secret), false);
  assert.equal(view.copyButton.disabled, true);
  view.copyButton.dispatch("click");
  await flush();
  assert.equal(view.calls.filter((call) => call.method === "POST").length, 1);
  view.mounted.dispose();

  const failed = panel({
    target: target(8),
    requestJSON: () => {
      const error = new Error("database password " + secret);
      error.status = 500;
      error.body = secret;
      throw error;
    }
  });
  await failed.mounted.ready;
  assert.equal(failed.status.textContent, "Could not load the source preview. Return to Dashboard and inspect existing Drafts.");
  assert.equal(failed.details.textContent.includes(secret), false);
  assert.equal(failed.status.textContent.includes(secret), false);
  assert.equal(failed.status.textContent.includes("HTTP 500"), false);
  assert.equal(failed.status.textContent.includes("Control Service"), false);
  assert.equal(failed.copyButton.disabled, true);
  assert.equal(failed.created.length, 0);
  failed.mounted.dispose();
});

test("deadline aborts a hung load and does not reveal the abort reason", async () => {
  const pending = new Map();
  let nextId = 1;
  global.setTimeout = (fn, ms) => {
    const id = nextId;
    nextId += 1;
    pending.set(id, { fn: fn, ms: ms });
    return id;
  };
  global.clearTimeout = (id) => {
    pending.delete(id);
  };
  try {
    const view = panel({
      target: target(7),
      requestJSON: (call) => new Promise((resolve, reject) => {
        call.signal.addEventListener("abort", () => {
          const error = new Error("late secret payload");
          error.name = "AbortError";
          reject(error);
        });
      })
    });
    assert.equal(view.copyButton.disabled, true);
    for (const entry of pending.values()) {
      assert.equal(entry.ms, 15000);
      entry.fn();
    }
    await view.mounted.ready;
    assert.equal(view.calls[0].signal.aborted, true);
    assert.equal(view.status.textContent, "Could not load the source preview. Return to Dashboard and inspect existing Drafts.");
    assert.equal(view.status.textContent.includes("late secret"), false);
    assert.equal(view.status.textContent.includes("AbortError"), false);
    assert.equal(view.details.textContent, "");
    assert.equal(view.copyButton.disabled, true);
    assert.equal(view.created.length, 0);
    view.mounted.dispose();
  } finally {
    global.setTimeout = realSetTimeout;
    global.clearTimeout = realClearTimeout;
  }
});

test("dispose before load or copy ignores late results and does not navigate", async () => {
  const pending = [];
  const early = panel({
    target: target(7),
    requestJSON: () => new Promise((resolve) => {
      pending.push(resolve);
    })
  });
  assert.equal(early.copyButton.disabled, true);
  early.mounted.dispose();
  pending[0]([sourceRow(7, 4, "Published")]);
  await early.mounted.ready;
  await flush();
  assert.equal(early.details.textContent, "");
  assert.equal(early.created.length, 0);
  assert.equal(early.copyButton.disabled, true);
  assert.equal(early.calls.some((call) => call.method !== "GET"), false);

  let finishCopy = null;
  const late = panel({
    target: target(7),
    requestJSON: (call) => {
      if (call.method === "POST") {
        return new Promise((resolve) => {
          finishCopy = resolve;
        });
      }
      if (call.path.endsWith("/message-handlers")) return pair();
      return [sourceRow(7, 4, "Published")];
    }
  });
  await late.mounted.ready;
  late.copyButton.dispatch("click");
  assert.equal(typeof finishCopy, "function");
  late.mounted.dispose();
  finishCopy({
    id: 60,
    configurationId: 8,
    number: 6,
    state: "Draft",
    createdAt: "2026-12-29T17:00:00Z",
    leak: canary
  });
  await flush();
  await flush();
  assert.equal(late.created.length, 0);
  assert.equal(late.details.textContent, "");
  assert.equal(late.status.textContent.includes(canary), false);
  assert.equal(late.status.textContent.includes("60"), false);
  assert.equal(late.copyButton.disabled, true);
  late.copyButton.dispatch("click");
  await flush();
  assert.equal(late.calls.filter((call) => call.method === "POST").length, 1);
});
