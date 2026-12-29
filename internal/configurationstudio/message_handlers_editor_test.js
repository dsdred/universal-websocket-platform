"use strict";
const { readFileSync } = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const assert = require("node:assert/strict");
const test = require("node:test");

const script = readFileSync(path.join(__dirname, "assets/message-handlers-editor.js"), "utf8");

function load() {
  // Browser fixtures and the classic script share a single realm.
  return vm.runInThisContext("(function () {\n" + script + "\nreturn UWPMessageHandlers;\n})()", { filename: "message-handlers-editor.js" });
}

const api = load();
const secret = "s3cret-payload";
const hiddenURL = "https://hidden.example/private?token=raw";

function draft(state = "Draft") {
  return { workspaceID: 9, configurationID: 8, versionID: 7, state };
}

function validPair() {
  return {
    handlers: [
      {
        id: "inventory",
        type: "http-request-reply",
        httpRequestReply: {
          url: "https://upstream.example.test/inventory",
          method: "GET",
          query: [
            { name: "warehouse", value: "data + test" },
            { name: "First", value: "\uD83D\uDE00" }
          ],
          accept: "application/json",
          timeoutMs: 1500,
          auth: { mode: "basic", secretRef: "outbound/inventory" }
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
            { type: "message-type", value: "text" },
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

function recorder(result) {
  const calls = [];
  const requestJSON = function (pathArg, method, status, body, signal) {
    calls.push({ path: pathArg, method, status, body, signal, length: arguments.length });
    if (typeof result === "function") return Promise.resolve(result(body));
    return Promise.resolve(result);
  };
  return { calls, requestJSON };
}

function declaration(error) {
  assert.equal(error.message, "Invalid message handler declaration.");
  assert.equal(error.message.includes(secret), false);
  assert.equal(error.message.includes(hiddenURL), false);
  assert.equal(error.message.includes("password"), false);
  return true;
}

test("asset is a classic script without fetch, storage, or logging", () => {
  assert.equal(typeof api.clonePair, "function");
  assert.equal(typeof api.read, "function");
  assert.equal(typeof api.save, "function");
  assert.equal(Object.isFrozen(api), true);
  assert.equal(script.includes("fetch("), false);
  assert.equal(script.includes("localStorage"), false);
  assert.equal(script.includes("sessionStorage"), false);
  assert.equal(script.includes("console."), false);
});

function previewParams(fields) {
  const params = new URLSearchParams();
  for (const [key, value] of fields) params.append(key, value);
  return params;
}

function previewFields(createdAt = "2026-12-29T15:04:05.123456789Z", workspaceId = "9", configurationId = "8", versionId = "42") {
  return [
    ["sourcePreview", "1"],
    ["workspaceId", workspaceId],
    ["configurationId", configurationId],
    ["versionId", versionId],
    ["createdAt", createdAt]
  ];
}

function sourceRow(state, createdAt, id = 42, configurationId = 8, number = 3) {
  return {
    id,
    configurationId,
    number,
    state,
    createdAt,
    updatedAt: "2026-12-29T15:04:05.123456789+00:00",
    workspaceID: 1,
    listener: { url: hiddenURL, host: "hidden.example", port: 443 },
    authentication: { secretRef: secret },
    query: hiddenURL,
    auth: { mode: "basic", secretRef: secret },
    handlers: [{ url: hiddenURL }],
    secret,
    endpoint: hiddenURL
  };
}

function previewTransport(onCall) {
  const calls = [];
  const requestJSON = function (pathArg, method, status, body, signal) {
    const call = { path: pathArg, method, status, body, signal, length: arguments.length };
    calls.push(call);
    return Promise.resolve(onCall(call, calls));
  };
  return { calls, requestJSON };
}

function genericPreview(error) {
  assert.equal(error.message, "Control Service request failed.");
  assert.equal(error.status, undefined);
  assert.equal(Object.hasOwn(error, "body"), false);
  assert.equal(JSON.stringify(error).includes(secret), false);
  assert.equal(JSON.stringify(error).includes(hiddenURL), false);
  assert.equal(JSON.stringify(error).includes("sourceVersionId"), false);
  return true;
}

test("parseSourcePreviewTarget accepts only the exact five safe preview keys", () => {
  assert.equal(typeof api.parseSourcePreviewTarget, "function");
  assert.equal(api.parseSourcePreviewTarget.constructor.name, "Function");
  const createdAt = "2026-12-29T15:04:05.123456789Z";
  const parsed = api.parseSourcePreviewTarget(previewParams(previewFields(createdAt)));
  assert.deepEqual(parsed, { workspaceID: 9, configurationID: 8, versionID: 42, createdAt });
  assert.equal(Object.isFrozen(parsed), true);
  assert.equal(Object.keys(parsed).length, 4);
  assert.throws(() => {
    parsed.workspaceID = 1;
  });
  const offset = api.parseSourcePreviewTarget(previewParams(previewFields("2024-02-29T01:02:03.1-05:00", "1", "1", "1")));
  assert.deepEqual(offset, {
    workspaceID: 1,
    configurationID: 1,
    versionID: 1,
    createdAt: "2024-02-29T01:02:03.1-05:00"
  });
  const maxID = "9007199254740991";
  const maxParsed = api.parseSourcePreviewTarget(previewParams(previewFields("2026-12-29T23:59:59+00:00", maxID, maxID, maxID)));
  assert.deepEqual(maxParsed, {
    workspaceID: 9007199254740991,
    configurationID: 9007199254740991,
    versionID: 9007199254740991,
    createdAt: "2026-12-29T23:59:59+00:00"
  });
  assert.equal(Object.isFrozen(maxParsed), true);

  const invalidFields = [
    previewFields().filter(([key]) => key !== "createdAt"),
    previewFields().filter(([key]) => key !== "sourcePreview"),
    previewFields().concat([["sourcePreview", "1"]]),
    previewFields().concat([["workspaceId", "10"]]),
    previewFields().concat([["query", hiddenURL]]),
    previewFields().concat([["ref", secret]]),
    previewFields().concat([["token", secret]]),
    previewFields().map(([key, value]) => key === "sourcePreview" ? [key, "true"] : [key, value]),
    previewFields().map(([key, value]) => key === "sourcePreview" ? [key, "01"] : [key, value]),
    previewFields().map(([key, value]) => key === "sourcePreview" ? [key, "1 "] : [key, value]),
    previewFields().map(([key, value]) => key === "workspaceId" ? [key, "09"] : [key, value]),
    previewFields().map(([key, value]) => key === "configurationId" ? [key, "0"] : [key, value]),
    previewFields().map(([key, value]) => key === "versionId" ? [key, "-1"] : [key, value]),
    previewFields().map(([key, value]) => key === "versionId" ? [key, "1.2"] : [key, value]),
    previewFields().map(([key, value]) => key === "versionId" ? [key, "9007199254740992"] : [key, value]),
    previewFields().map(([key, value]) => key === "versionId" ? [key, "9007199254740993"] : [key, value]),
    previewFields().map(([key, value]) => key === "workspaceId" ? [key, "1e1"] : [key, value]),
    previewFields("2026-12-29 15:04:05Z"),
    previewFields("2026-13-29T15:04:05Z"),
    previewFields("2026-02-31T00:00:00Z"),
    previewFields("2026-12-29T15:04:05.1234567890Z"),
    previewFields(secret),
    previewFields(hiddenURL)
  ];
  for (const fields of invalidFields) {
    assert.equal(api.parseSourcePreviewTarget(previewParams(fields)), null);
  }
  const mixed = previewParams(previewFields());
  mixed.append("sourcePreview", "1");
  assert.equal(api.parseSourcePreviewTarget(mixed), null);
  assert.equal(api.parseSourcePreviewTarget(null), null);
  assert.equal(api.parseSourcePreviewTarget(undefined), null);
  assert.equal(api.parseSourcePreviewTarget("sourcePreview=1&workspaceId=9&configurationId=8&versionId=42&createdAt=" + createdAt), null);
  assert.equal(api.parseSourcePreviewTarget({
    size: 5,
    get(name) {
      return name === "sourcePreview" ? "1" : secret;
    },
    getAll() {
      return ["1"];
    },
    keys() {
      return ["sourcePreview", "workspaceId", "configurationId", "versionId", "createdAt"][Symbol.iterator]();
    }
  }), null);
});

test("loadSourcePreview reads one immutable source through the versions list and the scoped handlers GET", async () => {
  assert.equal(typeof api.loadSourcePreview, "function");
  assert.equal(api.loadSourcePreview.constructor.name, "AsyncFunction");
  const cases = [
    ["Published", "2026-12-29T15:04:05.123456789Z", 3, 42],
    ["Archived", "2024-02-29T01:02:03.1-05:00", 1, 99],
    ["Published", "2026-12-29T23:59:59+00:00", 4294967295, 100]
  ];
  for (const [state, createdAt, number, versionID] of cases) {
    const params = previewParams(previewFields(createdAt, "9", "8", String(versionID)));
    const target = api.parseSourcePreviewTarget(params);
    const signal = { aborted: false };
    const pair = validPair();
    const sink = previewTransport((call) => {
      if (call.path.endsWith("/versions")) {
        return [
          sourceRow("Draft", createdAt, versionID + 1, 8, 1),
          sourceRow(state, createdAt, versionID, 8, number)
        ];
      }
      return pair;
    });
    const loaded = await api.loadSourcePreview(target, sink.requestJSON, signal);
    assert.equal(sink.calls.length, 2);
    assert.deepEqual(sink.calls[0], {
      path: "/api/v1/workspaces/9/configurations/8/versions",
      method: "GET",
      status: 200,
      body: undefined,
      signal,
      length: 5
    });
    assert.deepEqual(sink.calls[1], {
      path: "/api/v1/workspaces/9/configurations/8/versions/" + versionID + "/message-handlers",
      method: "GET",
      status: 200,
      body: undefined,
      signal,
      length: 5
    });
    assert.deepEqual(loaded, {
      scope: { workspaceID: 9, configurationID: 8, versionID, state },
      number,
      createdAt,
      pair
    });
    assert.deepEqual(Object.keys(loaded), ["scope", "number", "createdAt", "pair"]);
    assert.deepEqual(Object.keys(loaded.scope), ["workspaceID", "configurationID", "versionID", "state"]);
    assert.equal(Object.isFrozen(loaded), true);
    assert.equal(Object.isFrozen(loaded.scope), true);
    assert.equal(Object.isFrozen(loaded.pair), true);
    assert.equal(JSON.stringify(loaded).includes(secret), false);
    assert.equal(JSON.stringify(loaded).includes(hiddenURL), false);
    assert.equal(JSON.stringify(sink.calls).includes("POST"), false);
    assert.equal(JSON.stringify(sink.calls).includes("PUT"), false);
    assert.equal(JSON.stringify(sink.calls).includes("sourceVersionId"), false);
    assert.equal(loaded.pair.handlers[0].httpRequestReply.auth.secretRef, "outbound/inventory");
  }
  const bare = previewTransport(() => {
    throw new Error("no request");
  });
  await assert.rejects(() => api.loadSourcePreview(null, bare.requestJSON, undefined), (error) => {
    assert.equal(error.message, "Invalid resource ID.");
    return true;
  });
  const badTime = { workspaceID: 9, configurationID: 8, versionID: 42, createdAt: secret, url: hiddenURL };
  await assert.rejects(() => api.loadSourcePreview(badTime, bare.requestJSON, { aborted: false }), genericPreview);
  assert.equal(bare.calls.length, 0);
});

test("loadSourcePreview rejects unsafe lists before the handlers GET", async () => {
  const createdAt = "2026-12-29T15:04:05.123456789Z";
  const target = { workspaceID: 9, configurationID: 8, versionID: 42, createdAt, secret, url: hiddenURL };
  const lists = [
    [sourceRow("Published", "2026-12-29T15:04:05.123456788Z")],
    [sourceRow("Draft", createdAt)],
    [sourceRow("Validated", createdAt)],
    [sourceRow("Published", createdAt, 7)],
    [sourceRow("Published", createdAt, 42, 4)],
    [sourceRow("Published", createdAt), sourceRow("Archived", createdAt, 42, 8, 4)],
    [sourceRow("Published", createdAt), sourceRow("Validated", createdAt, 7, 8, 2)],
    [sourceRow("Published", createdAt, 42, 8, 0)],
    [sourceRow("Published", createdAt, "42")],
    { secret, endpoint: hiddenURL },
    [sourceRow("Published", createdAt), { id: 0, configurationId: 8, number: 2, state: "Draft", createdAt, secret }]
  ];
  for (const rows of lists) {
    const sink = previewTransport((call) => {
      assert.equal(call.path.endsWith("/message-handlers"), false);
      return rows;
    });
    await assert.rejects(() => api.loadSourcePreview(target, sink.requestJSON, { aborted: false }), genericPreview);
    assert.equal(sink.calls.length, 1);
    assert.equal(sink.calls[0].method, "GET");
    assert.equal(sink.calls[0].status, 200);
    assert.equal(sink.calls[0].body, undefined);
    assert.equal(sink.calls[0].path, "/api/v1/workspaces/9/configurations/8/versions");
  }
});

test("loadSourcePreview honors cancellation and redacts transport failures", async () => {
  const createdAt = "2026-12-29T15:04:05.123456789Z";
  const target = api.parseSourcePreviewTarget(previewParams(previewFields(createdAt)));
  const pair = validPair();
  const rows = [sourceRow("Draft", createdAt, 41, 8, 2), sourceRow("Archived", createdAt, 42, 8, 5)];
  const idle = previewTransport(() => rows);
  await assert.rejects(() => api.loadSourcePreview(target, idle.requestJSON, { aborted: true }), (error) => {
    assert.equal(error.name, "AbortError");
    assert.equal(error.message, "Request aborted.");
    assert.equal(JSON.stringify(error).includes(secret), false);
    assert.equal(JSON.stringify(error).includes(hiddenURL), false);
    return true;
  });
  assert.equal(idle.calls.length, 0);

  const afterList = previewTransport((call) => {
    call.signal.aborted = true;
    return rows;
  });
  const signal = { aborted: false };
  await assert.rejects(() => api.loadSourcePreview(target, afterList.requestJSON, signal), genericPreview);
  assert.equal(afterList.calls.length, 1);
  assert.equal(afterList.calls[0].path.endsWith("/versions"), true);

  const abortList = previewTransport(() => {
    const error = new Error("aborted at " + hiddenURL + " " + secret);
    error.name = "AbortError";
    error.status = 499;
    error.body = secret;
    throw error;
  });
  await assert.rejects(() => api.loadSourcePreview(target, abortList.requestJSON, { aborted: false }), (error) => {
    assert.equal(error.name, "AbortError");
    assert.equal(error.message, "Request aborted.");
    assert.equal(Object.hasOwn(error, "status"), false);
    assert.equal(Object.hasOwn(error, "body"), false);
    assert.equal(JSON.stringify(error).includes(secret), false);
    assert.equal(JSON.stringify(error).includes(hiddenURL), false);
    return true;
  });
  assert.equal(abortList.calls.length, 1);

  const afterPair = previewTransport((call) => {
    if (call.path.endsWith("/message-handlers")) call.signal.aborted = true;
    return call.path.endsWith("/versions") ? rows : pair;
  });
  await assert.rejects(() => api.loadSourcePreview(target, afterPair.requestJSON, { aborted: false }), genericPreview);
  assert.equal(afterPair.calls.length, 2);
  assert.equal(afterPair.calls[1].method, "GET");

  const statusList = previewTransport(() => {
    const error = new Error("raw " + secret + " " + hiddenURL);
    error.status = 503;
    error.response = { detail: secret, url: hiddenURL };
    throw error;
  });
  await assert.rejects(() => api.loadSourcePreview(target, statusList.requestJSON, undefined), (error) => {
    assert.equal(error.message, "Control Service returned HTTP 503.");
    assert.equal(error.status, 503);
    assert.equal(error.response, undefined);
    assert.equal(JSON.stringify(error).includes(secret), false);
    assert.equal(JSON.stringify(error).includes(hiddenURL), false);
    return true;
  });
  assert.equal(statusList.calls.length, 1);

  const leakedPair = previewTransport((call) => {
    if (call.path.endsWith("/versions")) return rows;
    return { handlers: [], routing: null, secret, endpoint: hiddenURL };
  });
  await assert.rejects(() => api.loadSourcePreview(target, leakedPair.requestJSON, undefined), (error) => {
    assert.equal(error.message, "Invalid message handler declaration.");
    assert.equal(JSON.stringify(error).includes(secret), false);
    assert.equal(JSON.stringify(error).includes(hiddenURL), false);
    return true;
  });
  assert.equal(leakedPair.calls.length, 2);
  assert.equal(leakedPair.calls[0].method, "GET");
  assert.equal(leakedPair.calls[1].method, "GET");
  assert.equal(JSON.stringify(leakedPair.calls).includes("PUT"), false);
  assert.equal(JSON.stringify(leakedPair.calls).includes("POST"), false);
});

test("clonePair detaches a typed pair and preserves null, order, and optional fields", () => {
  const source = validPair();
  const cloned = api.clonePair(source);
  assert.deepEqual(cloned, source);
  assert.notEqual(cloned, source);
  assert.notEqual(cloned.handlers, source.handlers);
  assert.notEqual(cloned.handlers[0], source.handlers[0]);
  assert.notEqual(cloned.handlers[0].httpRequestReply, source.handlers[0].httpRequestReply);
  assert.notEqual(cloned.handlers[0].httpRequestReply.query, source.handlers[0].httpRequestReply.query);
  assert.notEqual(cloned.handlers[0].httpRequestReply.auth, source.handlers[0].httpRequestReply.auth);
  assert.notEqual(cloned.routing, source.routing);
  assert.notEqual(cloned.routing.routes, source.routing.routes);
  assert.notEqual(cloned.routing.routes[1], source.routing.routes[1]);
  assert.notEqual(cloned.routing.routes[1].matchers, source.routing.routes[1].matchers);
  assert.equal(cloned.routing.routes[0].enabled, false);
  assert.equal(cloned.routing.routes[0].matchers, null);
  assert.deepEqual(cloned.routing.routes.map((route) => route.id), ["off", "on"]);
  assert.equal(Object.hasOwn(cloned.handlers[0].httpRequestReply, "contentType"), false);
  assert.equal(Object.hasOwn(cloned.handlers[0].httpRequestReply, "query"), true);
  assert.equal(Object.hasOwn(cloned.handlers[1].httpRequestReply, "query"), false);
  assert.equal(Object.hasOwn(cloned.handlers[1].httpRequestReply, "contentType"), true);
  assert.equal(Object.hasOwn(cloned.handlers[1].httpRequestReply, "timeoutMs"), false);
  assert.equal(Object.hasOwn(cloned.handlers[1].httpRequestReply.auth, "secretRef"), false);
  assert.equal(cloned.handlers[0].httpRequestReply.auth.secretRef, "outbound/inventory");
  source.handlers[0].httpRequestReply.query[0].value = "changed";
  source.routing.routes[1].matchers.push({ type: "message-type", value: "extra" });
  assert.equal(cloned.handlers[0].httpRequestReply.query[0].value, "data + test");
  assert.equal(cloned.routing.routes[1].matchers.length, 2);
  assert.equal(Object.isFrozen(source), false);
  assert.equal(Object.isFrozen(cloned), true);
  assert.equal(Object.isFrozen(cloned.routing.routes), true);
  assert.throws(() => { cloned.handlers.push({}); });
  const again = api.clonePair(cloned);
  assert.notEqual(again, cloned);
  assert.deepEqual(again, cloned);
});

test("clonePair preserves empty handlers, null routing, and null versus empty routes", () => {
  const absent = api.clonePair(emptyPair());
  assert.deepEqual(absent, { handlers: [], routing: null });
  assert.equal(absent.routing, null);
  const nilRoutes = api.clonePair({ handlers: [], routing: { routes: null } });
  const emptyRoutes = api.clonePair({ handlers: [], routing: { routes: [] } });
  assert.equal(nilRoutes.routing.routes, null);
  assert.equal(Object.hasOwn(nilRoutes.routing, "defaultHandlerRef"), false);
  assert.deepEqual(emptyRoutes.routing.routes, []);
  assert.notEqual(emptyRoutes.routing.routes, null);
  const matchers = api.clonePair({
    handlers: [],
    routing: {
      routes: [
        { id: "nil", enabled: false, priority: 3, matchers: null, handlerRef: "legacy" },
        { id: "empty", enabled: false, priority: 4, matchers: [], handlerRef: "legacy" }
      ]
    }
  });
  assert.equal(matchers.routing.routes[0].matchers, null);
  assert.deepEqual(matchers.routing.routes[1].matchers, []);
  assert.equal(matchers.routing.routes[0].enabled, false);
});

test("clonePair rejects unknown fields and malformed pairs without echoing them", () => {
  const samples = [
    null,
    [],
    { handlers: [] },
    { routing: null },
    { handlers: null, routing: null },
    { handlers: [], routing: undefined },
    { handlers: [], routing: null, extra: secret },
    { handlers: [{ id: "a", type: "http-request-reply", note: secret }], routing: null },
    { handlers: [{ id: "a", type: "http-request-reply" }], routing: null },
    { handlers: [{ id: "a", type: "unknown", httpRequestReply: { url: "https://upstream.example.test", method: "GET" } }], routing: null },
    {
      handlers: [{
        id: "a",
        type: "http-request-reply",
        httpRequestReply: { url: hiddenURL, method: "GET", password: secret }
      }],
      routing: null
    },
    {
      handlers: [{
        id: "a",
        type: "http-request-reply",
        httpRequestReply: { url: "https://upstream.example.test", method: "GET", auth: { mode: "basic", password: secret } }
      }],
      routing: null
    },
    {
      handlers: [{
        id: "a",
        type: "http-request-reply",
        httpRequestReply: { url: "https://upstream.example.test", method: "GET", query: null }
      }],
      routing: null
    },
    { handlers: [], routing: { routes: [], leaked: secret } },
    { handlers: [], routing: { routes: [{ id: "r", enabled: false, priority: 1, matchers: [], handlerRef: "a", raw: secret }] } },
    { handlers: [], routing: { routes: [{ id: "r", enabled: false, priority: 1, matchers: [{ type: "message-type", value: "x", secret }], handlerRef: "a" }] } },
    { handlers: [], routing: { routes: [{ id: "r", enabled: "false", priority: 1, matchers: [], handlerRef: "a" }] } },
    { handlers: [], routing: { routes: [{ id: "r", enabled: false, priority: 1.5, matchers: [], handlerRef: "a" }] } }
  ];
  for (const sample of samples) {
    assert.throws(() => api.clonePair(sample), declaration);
  }
});

test("read and save use the exact path, status, body, and signal once", async () => {
  const signal = { aborted: false };
  const scope = draft();
  const pair = validPair();
  const readSink = recorder(emptyPair());
  const loaded = await api.read(scope, readSink.requestJSON, signal);
  assert.equal(readSink.calls.length, 1);
  assert.deepEqual(readSink.calls[0], {
    path: "/api/v1/workspaces/9/configurations/8/versions/7/message-handlers",
    method: "GET",
    status: 200,
    body: undefined,
    signal,
    length: 5
  });
  assert.deepEqual(loaded, emptyPair());
  assert.equal(Object.isFrozen(loaded), true);

  const saveSink = recorder((body) => JSON.parse(JSON.stringify(body)));
  const saved = await api.save(scope, pair, saveSink.requestJSON, signal);
  assert.equal(saveSink.calls.length, 1);
  const call = saveSink.calls[0];
  assert.equal(call.path, "/api/v1/workspaces/9/configurations/8/versions/7/message-handlers");
  assert.equal(call.method, "PUT");
  assert.equal(call.status, 200);
  assert.equal(call.signal, signal);
  assert.equal(call.length, 5);
  assert.notEqual(call.body, pair);
  assert.deepEqual(call.body, pair);
  assert.equal(call.body.routing.routes[0].enabled, false);
  assert.equal(call.body.routing.routes[0].matchers, null);
  assert.equal(Object.isFrozen(call.body), true);
  assert.equal(Object.isFrozen(pair), false);
  assert.deepEqual(saved, pair);
  assert.notEqual(saved, call.body);
  assert.equal(pair.handlers[0].httpRequestReply.query[0].value, "data + test");
});

test("preview and unsupported states do not call requestJSON", async () => {
  for (const state of ["Published", "Archived"]) {
    const sink = recorder(emptyPair());
    await assert.rejects(() => api.save(draft(state), validPair(), sink.requestJSON, undefined), (error) => {
      assert.equal(error.message, "Unsupported version state.");
      return true;
    });
    assert.equal(sink.calls.length, 0);
    const readSink = recorder(emptyPair());
    const loaded = await api.read(draft(state), readSink.requestJSON, undefined);
    assert.equal(readSink.calls.length, 1);
    assert.equal(readSink.calls[0].method, "GET");
    assert.equal(readSink.calls[0].body, undefined);
    assert.deepEqual(loaded, emptyPair());
  }
  for (const state of ["Validated", "draft", ""]) {
    const sink = recorder(emptyPair());
    await assert.rejects(() => api.read(draft(state), sink.requestJSON), (error) => {
      assert.equal(error.message, "Unsupported version state.");
      return true;
    });
    await assert.rejects(() => api.save(draft(state), validPair(), sink.requestJSON), (error) => {
      assert.equal(error.message, "Unsupported version state.");
      return true;
    });
    assert.equal(sink.calls.length, 0);
  }
});

test("invalid ids and missing callback fail before a request", async () => {
  const badIDs = [0, -1, 1.5, Number.NaN, Number.POSITIVE_INFINITY, "9", null, undefined, true];
  for (const value of badIDs) {
    for (const key of ["workspaceID", "configurationID", "versionID"]) {
      const sink = recorder(emptyPair());
      const scope = draft();
      scope[key] = value;
      await assert.rejects(() => api.read(scope, sink.requestJSON), (error) => {
        assert.equal(error.message, "Invalid resource ID.");
        return true;
      });
      await assert.rejects(() => api.save(scope, validPair(), sink.requestJSON), (error) => {
        assert.equal(error.message, "Invalid resource ID.");
        return true;
      });
      assert.equal(sink.calls.length, 0);
    }
  }
  const sink = recorder(emptyPair());
  await assert.rejects(() => api.read(null, sink.requestJSON), (error) => {
    assert.equal(error.message, "Invalid resource ID.");
    return true;
  });
  await assert.rejects(() => api.save(draft(), { handlers: [], routing: null, extra: secret }, sink.requestJSON), declaration);
  await assert.rejects(() => api.save(draft(), validPair(), null), (error) => {
    assert.equal(error.message, "Control Service request failed.");
    return true;
  });
  assert.equal(sink.calls.length, 0);
});

test("transport failures stay generic and keep only a safe status", async () => {
  const scope = draft();
  const pair = validPair();
  const abortJSON = async () => {
    const error = new Error("aborted at " + hiddenURL + " " + secret);
    error.name = "AbortError";
    error.status = 499;
    error.body = secret;
    throw error;
  };
  await assert.rejects(() => api.read(scope, abortJSON), (error) => {
    assert.equal(error.name, "AbortError");
    assert.equal(error.message, "Request aborted.");
    assert.equal(Object.hasOwn(error, "status"), false);
    assert.equal(Object.hasOwn(error, "body"), false);
    assert.equal(JSON.stringify(error).includes(secret), false);
    assert.equal(JSON.stringify(error).includes(hiddenURL), false);
    return true;
  });
  const statusJSON = async () => {
    const error = new Error("raw " + secret + " " + hiddenURL);
    error.status = 409;
    error.response = { detail: secret, url: hiddenURL };
    throw error;
  };
  await assert.rejects(() => api.save(scope, pair, statusJSON), (error) => {
    assert.equal(error.message, "Control Service returned HTTP 409.");
    assert.equal(error.status, 409);
    assert.equal(error.response, undefined);
    assert.equal(JSON.stringify(error).includes(secret), false);
    assert.equal(JSON.stringify(error).includes(hiddenURL), false);
    return true;
  });
  const opaqueJSON = async () => {
    const error = new Error(secret + " " + hiddenURL);
    error.status = "400";
    throw error;
  };
  await assert.rejects(() => api.read(scope, opaqueJSON), (error) => {
    assert.equal(error.message, "Control Service request failed.");
    assert.equal(error.status, undefined);
    assert.equal(JSON.stringify(error).includes(secret), false);
    assert.equal(JSON.stringify(error).includes(hiddenURL), false);
    return true;
  });
});

test("unknown raw response fields are rejected and not returned", async () => {
  let calls = 0;
  const requestJSON = async () => {
    calls += 1;
    return { handlers: [], routing: null, secret, endpoint: hiddenURL };
  };
  await assert.rejects(() => api.read(draft(), requestJSON), declaration);
  await assert.rejects(() => api.save(draft(), emptyPair(), requestJSON), declaration);
  assert.equal(calls, 2);
});

function typedHandler(id, method) {
  const httpRequestReply = {
    url: "https://upstream.example.test/" + id,
    method
  };
  if (method === "GET") {
    httpRequestReply.query = [{ name: "q", value: "1" }];
    httpRequestReply.accept = "application/json";
    httpRequestReply.timeoutMs = 10;
    httpRequestReply.auth = { mode: "basic", secretRef: "outbound/" + id };
  } else {
    httpRequestReply.contentType = "text/plain; charset=utf-8";
    httpRequestReply.accept = "application/octet-stream";
    httpRequestReply.auth = { mode: "none" };
  }
  return { id, type: "http-request-reply", httpRequestReply };
}

function boundPair(count) {
  const handlers = [];
  const routes = [];
  for (let index = 1; index <= count; index += 1) {
    const id = "h" + index;
    handlers.push(typedHandler(id, index % 2 === 0 ? "POST" : "GET"));
    routes.push({
      id: "r" + index,
      enabled: true,
      priority: index,
      matchers: [{ type: "message-type", value: "v" + index }],
      handlerRef: id
    });
  }
  return { handlers, routing: { routes, defaultHandlerRef: "h1" } };
}

test("binding helpers are synchronous exports and do not add network access", () => {
  assert.equal(typeof api.appendHandler, "function");
  assert.equal(typeof api.removeHandler, "function");
  assert.equal(typeof api.rebindEnabledRoute, "function");
  assert.equal(typeof api.bindDefaultHandler, "function");
  assert.equal(typeof api.bindingsComplete, "function");
  assert.equal(api.appendHandler.constructor.name, "Function");
  assert.equal(api.removeHandler.constructor.name, "Function");
  assert.equal(api.rebindEnabledRoute.constructor.name, "Function");
  assert.equal(api.bindDefaultHandler.constructor.name, "Function");
  assert.equal(api.bindingsComplete.constructor.name, "Function");
  assert.equal(script.includes("fetch("), false);
  assert.equal(script.includes("XMLHttpRequest"), false);
  assert.equal(script.includes("localStorage"), false);
  assert.equal(script.includes("sessionStorage"), false);
  assert.equal(script.includes("console."), false);
});

function genericCopy(error) {
  assert.equal(error.message, "Control Service request failed.");
  assert.equal(error.status, undefined);
  assert.equal(Object.hasOwn(error, "body"), false);
  assert.equal(JSON.stringify(error).includes(secret), false);
  assert.equal(JSON.stringify(error).includes(hiddenURL), false);
  assert.equal(JSON.stringify(error).includes("sourceVersionId"), false);
  return true;
}

function summary(createdAt, number, id) {
  return {
    id,
    configurationId: 8,
    number,
    state: "Draft",
    createdAt,
    updatedAt: "2026-12-29T15:04:05.123456789+00:00",
    workspaceID: 1,
    listener: { url: hiddenURL },
    authentication: { secretRef: secret },
    query: hiddenURL,
    auth: { mode: "basic", secretRef: secret },
    handlers: [{ url: hiddenURL }],
    secret,
    endpoint: hiddenURL
  };
}

test("copySource posts one exact immutable source and returns only the new draft", async () => {
  assert.equal(typeof api.copySource, "function");
  assert.equal(api.copySource.constructor.name, "AsyncFunction");
  const signal = { aborted: false };
  const cases = [
    ["Published", "2026-12-29T15:04:05.123456789Z", 3, 42],
    ["Archived", "2024-02-29T01:02:03.1-05:00", 1, 99],
    ["Published", "2026-12-29T23:59:59+00:00", 4294967295, 100]
  ];
  for (const [state, createdAt, number, id] of cases) {
    const scope = draft(state);
    scope.secret = secret;
    scope.url = hiddenURL;
    scope.query = "?token=" + secret;
    scope.auth = { secretRef: secret };
    const snapshot = JSON.parse(JSON.stringify(scope));
    const response = summary(createdAt, number, id);
    const responseSnapshot = JSON.parse(JSON.stringify(response));
    const calls = [];
    const requestJSON = function (pathArg, method, status, body, signalArg) {
      calls.push({ path: pathArg, method, status, body, signal: signalArg, length: arguments.length });
      return Promise.resolve(response);
    };
    const copied = await api.copySource(scope, requestJSON, signal);
    assert.equal(calls.length, 1);
    assert.equal(calls[0].path, "/api/v1/workspaces/9/configurations/8/versions");
    assert.equal(calls[0].path.includes("?"), false);
    assert.equal(calls[0].path.includes("/versions/"), false);
    assert.equal(calls[0].path.includes("message-handlers"), false);
    assert.equal(calls[0].method, "POST");
    assert.equal(calls[0].status, 201);
    assert.equal(calls[0].length, 5);
    assert.equal(calls[0].signal, signal);
    assert.notEqual(calls[0].body, scope);
    assert.deepEqual(calls[0].body, { sourceVersionId: 7 });
    assert.deepEqual(Object.keys(calls[0].body), ["sourceVersionId"]);
    assert.equal(JSON.stringify(calls[0].body).includes(secret), false);
    assert.equal(JSON.stringify(calls[0].body).includes(hiddenURL), false);
    assert.deepEqual(copied, {
      workspaceID: 9,
      configurationID: 8,
      versionID: id,
      number,
      createdAt,
      state: "Draft"
    });
    assert.notEqual(copied.versionID, scope.versionID);
    assert.equal(Object.isFrozen(copied), true);
    assert.equal(Object.hasOwn(copied, "updatedAt"), false);
    assert.equal(Object.hasOwn(copied, "secret"), false);
    assert.equal(JSON.stringify(copied).includes(secret), false);
    assert.equal(JSON.stringify(copied).includes(hiddenURL), false);
    assert.deepEqual(scope, snapshot);
    assert.deepEqual(response, responseSnapshot);
  }
});

test("copySource rejects draft, invalid state, and invalid ids before a request", async () => {
  for (const state of ["Draft", "Validated", "draft", "published", "", null, undefined]) {
    const sink = recorder(summary("2026-12-29T15:04:05Z", 1, 42));
    await assert.rejects(() => api.copySource(draft(state), sink.requestJSON, { aborted: false }), (error) => {
      assert.equal(error.message, "Unsupported version state.");
      assert.equal(JSON.stringify(error).includes(secret), false);
      return true;
    });
    assert.equal(sink.calls.length, 0);
  }
  const badIDs = [0, -1, 1.5, Number.NaN, Number.POSITIVE_INFINITY, "9", null, undefined, true];
  for (const value of badIDs) {
    for (const key of ["workspaceID", "configurationID", "versionID"]) {
      const sink = recorder(summary("2026-12-29T15:04:05Z", 1, 42));
      const scope = draft("Published");
      scope[key] = value;
      await assert.rejects(() => api.copySource(scope, sink.requestJSON), (error) => {
        assert.equal(error.message, "Invalid resource ID.");
        return true;
      });
      assert.equal(sink.calls.length, 0);
    }
  }
  const sink = recorder(summary("2026-12-29T15:04:05Z", 1, 42));
  await assert.rejects(() => api.copySource(null, sink.requestJSON), (error) => {
    assert.equal(error.message, "Invalid resource ID.");
    return true;
  });
  await assert.rejects(() => api.copySource(draft("Archived"), null, { aborted: false }), genericCopy);
  await assert.rejects(() => api.copySource(draft("Published"), undefined), genericCopy);
  assert.equal(sink.calls.length, 0);
});

test("copySource cancellation, transport failure, and invalid success do not retry or guess an id", async () => {
  const scope = draft("Published");
  const before = recorder(summary("2026-12-29T15:04:05Z", 4, 42));
  await assert.rejects(() => api.copySource(scope, before.requestJSON, { aborted: true }), (error) => {
    assert.equal(error.name, "AbortError");
    assert.equal(error.message, "Request aborted.");
    assert.equal(Object.hasOwn(error, "status"), false);
    assert.equal(JSON.stringify(error).includes(secret), false);
    assert.equal(JSON.stringify(error).includes(hiddenURL), false);
    return true;
  });
  assert.equal(before.calls.length, 0);
  await assert.rejects(() => api.copySource(scope, null, { aborted: true }), (error) => {
    assert.equal(error.name, "AbortError");
    assert.equal(error.message, "Request aborted.");
    return true;
  });

  const during = { aborted: false };
  let duringCalls = 0;
  const duringJSON = async () => {
    duringCalls += 1;
    const error = new Error("aborted at " + hiddenURL + " " + secret);
    error.name = "AbortError";
    error.status = 499;
    error.body = secret;
    throw error;
  };
  await assert.rejects(() => api.copySource(scope, duringJSON, during), (error) => {
    assert.equal(error.name, "AbortError");
    assert.equal(error.message, "Request aborted.");
    assert.equal(Object.hasOwn(error, "status"), false);
    assert.equal(JSON.stringify(error).includes(secret), false);
    assert.equal(JSON.stringify(error).includes(hiddenURL), false);
    return true;
  });
  assert.equal(duringCalls, 1);

  const after = { aborted: false };
  let afterCalls = 0;
  const afterJSON = async () => {
    afterCalls += 1;
    after.aborted = true;
    return summary("2026-12-29T15:04:05.123456789Z", 4, 42);
  };
  await assert.rejects(() => api.copySource(scope, afterJSON, after), genericCopy);
  assert.equal(afterCalls, 1);

  let statusCalls = 0;
  const statusJSON = async () => {
    statusCalls += 1;
    const error = new Error("raw " + secret + " " + hiddenURL);
    error.status = 500;
    error.response = { id: 77, detail: secret, url: hiddenURL };
    throw error;
  };
  await assert.rejects(() => api.copySource(scope, statusJSON, { aborted: false }), (error) => {
    assert.equal(error.message, "Control Service returned HTTP 500.");
    assert.equal(error.status, 500);
    assert.equal(error.response, undefined);
    assert.equal(JSON.stringify(error).includes(secret), false);
    assert.equal(JSON.stringify(error).includes(hiddenURL), false);
    assert.equal(JSON.stringify(error).includes("77"), false);
    return true;
  });
  assert.equal(statusCalls, 1);

  let opaqueCalls = 0;
  const opaqueJSON = async () => {
    opaqueCalls += 1;
    const error = new Error(secret + " " + hiddenURL);
    error.status = "500";
    throw error;
  };
  await assert.rejects(() => api.copySource(draft("Archived"), opaqueJSON), genericCopy);
  assert.equal(opaqueCalls, 1);

  const createdAt = "2026-12-29T15:04:05.123456789Z";
  const badReplies = [
    null,
    [],
    "42",
    { id: 7, configurationId: 8, number: 1, state: "Draft", createdAt, secret, url: hiddenURL },
    { id: 0, configurationId: 8, number: 1, state: "Draft", createdAt },
    { id: 1.5, configurationId: 8, number: 1, state: "Draft", createdAt },
    { id: "42", configurationId: 8, number: 1, state: "Draft", createdAt },
    { id: 42, configurationId: 9, number: 1, state: "Draft", createdAt },
    { id: 42, configurationId: "8", number: 1, state: "Draft", createdAt },
    { id: 42, configurationId: 8, number: -1, state: "Draft", createdAt },
    { id: 42, configurationId: 8, number: 0, state: "Draft", createdAt },
    { id: 42, configurationId: 8, number: 1.2, state: "Draft", createdAt },
    { id: 42, configurationId: 8, number: 4294967296, state: "Draft", createdAt },
    { id: 42, configurationId: 8, number: 1, state: "Published", createdAt },
    { id: 42, configurationId: 8, number: 1, state: "draft", createdAt },
    { id: 42, configurationId: 8, number: 4, state: "Draft" },
    { configurationId: 8, number: 4, state: "Draft", createdAt },
    { id: 42, configurationId: 8, number: 1, state: "Draft", createdAt: "2026-02-31T00:00:00Z" },
    { id: 42, configurationId: 8, number: 1, state: "Draft", createdAt: "2026-12-29T15:04:05.1234567890Z" },
    { id: 42, configurationId: 8, number: 1, state: "Draft", createdAt: "2026-12-29 15:04:05Z" },
    { id: 42, configurationId: 8, number: 1, state: "Draft", createdAt: "2026-12-29T15:04:05+0000", secret, endpoint: hiddenURL }
  ];
  for (const reply of badReplies) {
    let calls = 0;
    const requestJSON = async () => {
      calls += 1;
      return reply;
    };
    await assert.rejects(() => api.copySource(draft("Published"), requestJSON, { aborted: false }), genericCopy);
    assert.equal(calls, 1);
  }
});

test("explicit default initializes null routing and leaves the first unbound handler in draft", () => {
  const blank = emptyPair();
  const first = api.appendHandler(blank, typedHandler("h1", "GET"));
  assert.deepEqual(blank, { handlers: [], routing: null });
  assert.equal(Object.isFrozen(blank), false);
  assert.equal(first.routing, null);
  assert.equal(first.handlers.length, 1);
  assert.equal(first.handlers[0].httpRequestReply.method, "GET");
  assert.equal(Object.hasOwn(first.handlers[0].httpRequestReply, "query"), true);
  assert.equal(Object.hasOwn(first.handlers[0].httpRequestReply, "contentType"), false);
  assert.equal(api.bindingsComplete(first), false);
  assert.equal(Object.isFrozen(first), true);
  assert.throws(() => { first.handlers.push({}); });
  const ready = api.bindDefaultHandler(first, "h1");
  assert.deepEqual(ready.routing, { routes: [], defaultHandlerRef: "h1" });
  assert.equal(api.bindingsComplete(ready), true);
  assert.equal(Object.isFrozen(ready), true);
  assert.notEqual(ready, first);
  const legacyOnly = api.bindDefaultHandler(emptyPair(), "legacy");
  assert.deepEqual(legacyOnly, { handlers: [], routing: { routes: [], defaultHandlerRef: "legacy" } });
  assert.equal(api.bindingsComplete(legacyOnly), true);
  assert.equal(api.bindingsComplete(emptyPair()), true);
  const nullRoutes = api.clonePair({
    handlers: [typedHandler("only", "POST")],
    routing: { routes: null }
  });
  const keptNull = api.bindDefaultHandler(nullRoutes, "only");
  assert.equal(keptNull.routing.routes, null);
  assert.equal(keptNull.routing.defaultHandlerRef, "only");
  assert.equal(Object.hasOwn(keptNull.handlers[0].httpRequestReply, "contentType"), true);
  assert.equal(Object.hasOwn(keptNull.handlers[0].httpRequestReply, "query"), false);
  assert.equal(api.bindingsComplete(keptNull), true);
  const stillThere = api.bindDefaultHandler(nullRoutes, "legacy");
  assert.equal(stillThere.handlers.length, 1);
  assert.equal(stillThere.handlers[0].id, "only");
  assert.equal(stillThere.routing.routes, null);
  assert.equal(api.bindingsComplete(stillThere), false);
});

test("legacy declarations remain readable without relaxing the strict edited-pair guard", () => {
  const legacy = {
    handlers: [],
    routing: {
      routes: [{ id: "on", enabled: true, priority: 1, matchers: [{ type: "message-type", value: "text" }], handlerRef: "not-declared" }],
      defaultHandlerRef: "other-ref"
    }
  };
  const cloned = api.clonePair(legacy);
  assert.deepEqual(cloned, legacy);
  assert.equal(api.bindingsComplete(cloned), false);
  const withHandler = api.appendHandler(cloned, typedHandler("added", "GET"));
  assert.equal(withHandler.routing.routes[0].handlerRef, "not-declared");
  assert.equal(withHandler.routing.defaultHandlerRef, "other-ref");
  assert.equal(withHandler.handlers.length, 1);
  assert.equal(api.bindingsComplete(withHandler), false);

  assert.equal(api.bindingsComplete({ handlers: [], routing: null }), true);

  assert.equal(api.bindingsComplete({
    handlers: [],
    routing: {
      routes: [{ id: "on", enabled: true, priority: 1, matchers: [{ type: "message-type", value: "text" }], handlerRef: "legacy" }],
      defaultHandlerRef: "legacy"
    }
  }), true);

  assert.equal(api.bindingsComplete({
    handlers: [],
    routing: {
      routes: [{ id: "on", enabled: true, priority: 1, matchers: [{ type: "message-type", value: "text" }], handlerRef: "missing" }],
      defaultHandlerRef: "legacy"
    }
  }), false);

  assert.equal(api.bindingsComplete({
    handlers: [],
    routing: {
      routes: [{ id: "on", enabled: true, priority: 1, matchers: [{ type: "message-type", value: "text" }], handlerRef: "legacy" }],
      defaultHandlerRef: "missing"
    }
  }), false);

  assert.equal(api.bindingsComplete({
    handlers: [],
    routing: {
      routes: [{ id: "off", enabled: false, priority: 1, matchers: [{ type: "message-type", value: "text" }], handlerRef: "dangling" }],
      defaultHandlerRef: "legacy"
    }
  }), true);
});

test("disabled references can dangle while enabled and default references stay strict", () => {
  const source = api.clonePair({
    handlers: [typedHandler("kept", "POST"), typedHandler("dangling", "GET")],
    routing: {
      routes: [{ id: "off", enabled: false, priority: 2, matchers: null, handlerRef: "dangling" }],
      defaultHandlerRef: "kept"
    }
  });
  assert.equal(api.bindingsComplete(source), false);
  const removed = api.removeHandler(source, "dangling");
  assert.deepEqual(removed.handlers.map((handler) => handler.id), ["kept"]);
  assert.equal(removed.routing.routes[0].id, "off");
  assert.equal(removed.routing.routes[0].enabled, false);
  assert.equal(removed.routing.routes[0].priority, 2);
  assert.equal(removed.routing.routes[0].matchers, null);
  assert.equal(removed.routing.routes[0].handlerRef, "dangling");
  assert.equal(removed.routing.defaultHandlerRef, "kept");
  assert.equal(api.bindingsComplete(removed), true);
  assert.equal(Object.isFrozen(removed), true);
  const legacyRoute = api.clonePair({
    handlers: [typedHandler("kept", "GET")],
    routing: {
      routes: [
        { id: "off", enabled: false, priority: 4, matchers: [], handlerRef: "missing" },
        { id: "on", enabled: true, priority: 1, matchers: [{ type: "message-type", value: "text" }], handlerRef: "legacy" }
      ],
      defaultHandlerRef: "kept"
    }
  });
  assert.equal(api.bindingsComplete(legacyRoute), true);
  assert.equal(api.bindingsComplete(api.clonePair({
    handlers: [typedHandler("kept", "GET"), typedHandler("extra", "POST")],
    routing: { routes: [], defaultHandlerRef: "kept" }
  })), false);
});

test("delete of a referenced handler waits for an explicit rebind and retains the old handler", () => {
  const source = validPair();
  const snapshot = JSON.parse(JSON.stringify(source));
  assert.throws(() => api.removeHandler(source, "inventory"), declaration);
  assert.throws(() => api.removeHandler(source, "submit"), declaration);
  assert.deepEqual(source, snapshot);
  assert.equal(Object.isFrozen(source), false);
  assert.throws(() => api.rebindEnabledRoute(source, "off", "inventory"), declaration);
  assert.deepEqual(source, snapshot);
  const rebound = api.rebindEnabledRoute(source, "on", "submit");
  assert.equal(rebound.routing.routes[1].handlerRef, "submit");
  assert.equal(rebound.routing.routes[0].handlerRef, "submit");
  assert.equal(rebound.routing.routes[0].enabled, false);
  assert.equal(rebound.routing.routes[0].priority, 2);
  assert.equal(rebound.routing.routes[0].matchers, null);
  assert.equal(rebound.routing.routes[1].priority, 1);
  assert.deepEqual(rebound.routing.routes[1].matchers, snapshot.routing.routes[1].matchers);
  assert.equal(rebound.routing.defaultHandlerRef, "submit");
  assert.deepEqual(rebound.handlers.map((handler) => handler.id), ["inventory", "submit"]);
  assert.equal(rebound.handlers[0].httpRequestReply.query[0].value, "data + test");
  assert.equal(api.bindingsComplete(rebound), false);
  assert.deepEqual(source, snapshot);
  assert.notEqual(rebound.routing.routes[1], source.routing.routes[1]);
  assert.equal(Object.isFrozen(rebound), true);
  const removed = api.removeHandler(rebound, "inventory");
  assert.deepEqual(removed.handlers.map((handler) => handler.id), ["submit"]);
  assert.equal(removed.routing.routes[1].handlerRef, "submit");
  assert.equal(removed.routing.routes[1].matchers.length, 2);
  assert.equal(api.bindingsComplete(removed), true);
  const toLegacy = api.rebindEnabledRoute(source, "on", "legacy");
  assert.equal(toLegacy.routing.routes[1].handlerRef, "legacy");
  assert.equal(toLegacy.handlers[0].id, "inventory");
  assert.equal(api.bindingsComplete(toLegacy), false);
  const afterLegacy = api.removeHandler(toLegacy, "inventory");
  assert.deepEqual(afterLegacy.handlers.map((handler) => handler.id), ["submit"]);
  assert.equal(api.bindingsComplete(afterLegacy), true);
});

test("append rejects duplicates, reserved legacy, bad ids, and the seventeenth handler", () => {
  const sixteen = boundPair(16);
  assert.equal(api.bindingsComplete(sixteen), true);
  assert.equal(api.bindingsComplete(boundPair(17)), false);
  const full = api.clonePair(sixteen);
  assert.throws(() => api.appendHandler(full, typedHandler("h17", "GET")), declaration);
  assert.equal(full.handlers.length, 16);
  const named = api.appendHandler(emptyPair(), typedHandler("Ab", "GET"));
  const both = api.appendHandler(named, typedHandler("ab", "POST"));
  assert.deepEqual(both.handlers.map((handler) => handler.id), ["Ab", "ab"]);
  assert.throws(() => api.appendHandler(both, typedHandler("ab", "GET")), declaration);
  assert.throws(() => api.appendHandler(emptyPair(), typedHandler("legacy", "GET")), declaration);
  assert.equal(api.bindingsComplete(api.clonePair({
    handlers: [typedHandler("legacy", "GET")],
    routing: { routes: [], defaultHandlerRef: "legacy" }
  })), false);
  const longID = "a" + "b".repeat(127);
  const accepted = api.appendHandler(emptyPair(), typedHandler(longID, "POST"));
  assert.equal(accepted.handlers[0].id, longID);
  for (const id of ["", "9no", "a" + "b".repeat(128), "has space", "Legacy".slice(0, 0)]) {
    assert.throws(() => api.appendHandler(emptyPair(), typedHandler(id, "GET")), declaration);
  }
  const legacyCase = api.appendHandler(emptyPair(), typedHandler("Legacy", "GET"));
  assert.equal(legacyCase.handlers[0].id, "Legacy");
  assert.throws(() => api.appendHandler(emptyPair(), {
    id: "read",
    type: "http-request-reply",
    httpRequestReply: { url: hiddenURL, method: "PUT" }
  }), declaration);
  assert.throws(() => api.appendHandler(emptyPair(), {
    id: "read",
    type: "http-request-reply",
    httpRequestReply: { url: hiddenURL, method: "GET", password: secret }
  }), declaration);
  assert.throws(() => api.appendHandler(emptyPair(), {
    type: "http-request-reply",
    httpRequestReply: { url: "https://upstream.example.test", method: "GET" }
  }), declaration);
});

test("missing ids and absent routes are rejected without mutating values", () => {
  const source = validPair();
  const snapshot = JSON.parse(JSON.stringify(source));
  assert.throws(() => api.removeHandler(source, undefined), declaration);
  assert.throws(() => api.removeHandler(source, "missing"), declaration);
  assert.throws(() => api.rebindEnabledRoute(source, undefined, "inventory"), declaration);
  assert.throws(() => api.rebindEnabledRoute(source, "missing", "inventory"), declaration);
  assert.throws(() => api.rebindEnabledRoute(source, "on", "missing"), declaration);
  assert.throws(() => api.rebindEnabledRoute(source, "on", undefined), declaration);
  assert.throws(() => api.bindDefaultHandler(source, undefined), declaration);
  assert.throws(() => api.bindDefaultHandler(source, "missing"), declaration);
  assert.throws(() => api.rebindEnabledRoute(emptyPair(), "on", "legacy"), declaration);
  assert.throws(() => api.rebindEnabledRoute({ handlers: [], routing: { routes: null } }, "on", "legacy"), declaration);
  assert.deepEqual(source, snapshot);
  const duplicated = api.clonePair({
    handlers: [typedHandler("same", "GET"), typedHandler("same", "POST")],
    routing: null
  });
  assert.equal(api.bindingsComplete(duplicated), false);
  assert.throws(() => api.removeHandler(duplicated, "same"), declaration);
  const moved = api.bindDefaultHandler(source, "inventory");
  assert.equal(moved.routing.defaultHandlerRef, "inventory");
  assert.equal(moved.routing.routes.length, 2);
  assert.equal(moved.routing.routes[0].handlerRef, "submit");
  assert.equal(moved.routing.routes[1].handlerRef, "inventory");
  assert.equal(moved.routing.routes[1].priority, 1);
  assert.deepEqual(moved.handlers, snapshot.handlers);
  assert.equal(api.bindingsComplete(moved), false);
  assert.deepEqual(source, snapshot);
  const declarationSource = typedHandler("fresh", "GET");
  const appended = api.appendHandler(emptyPair(), declarationSource);
  declarationSource.httpRequestReply.query[0].value = secret;
  declarationSource.id = "changed";
  assert.equal(appended.handlers[0].id, "fresh");
  assert.equal(appended.handlers[0].httpRequestReply.query[0].value, "1");
  assert.equal(JSON.stringify(appended).includes(secret), false);
  assert.equal(Object.isFrozen(appended.handlers[0].httpRequestReply.query), true);
});
