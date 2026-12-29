"use strict";

const { spawn } = require("node:child_process");
const { existsSync, readFileSync, renameSync, writeFileSync } = require("node:fs");
const path = require("node:path");

const [browser, origin, dir] = process.argv.slice(2);
const password = process.env.UWP_TEST_OPERATOR_PASSWORD || "";
const draftURL = process.env.UWP_TEST_DRAFT_URL || "";
const endpoint = process.env.UWP_TEST_ENDPOINT || "";
const contentType = "text/plain; charset=utf-8";
const handlerID = "inventory";
const secrets = [password, endpoint].filter(Boolean);

const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

function redact(value) {
  let text = String(value);
  for (const secret of secrets) text = text.split(secret).join("[redacted]");
  return text;
}

function fail(label) {
  throw new Error("outbound-post-browser: " + label);
}

function privateIPv4(host) {
  const match = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/.exec(host);
  if (!match) return false;
  const numbers = match.slice(1).map(Number);
  if (numbers.some((item) => item > 255)) return false;
  if (numbers[0] === 10 || numbers[0] === 127) return true;
  if (numbers[0] === 192 && numbers[1] === 168) return true;
  if (numbers[0] === 172 && numbers[1] >= 16 && numbers[1] <= 31) return true;
  return false;
}

function writeAtomic(file, value) {
  const temporary = file + ".tmp";
  writeFileSync(temporary, value);
  renameSync(temporary, file);
}

function containsSecret(value, forbidden) {
  const text = typeof value === "string" ? value : JSON.stringify(value);
  return forbidden.some((secret) => secret && text.includes(secret));
}

async function waitFor(label, check, duration = 15000) {
  const end = Date.now() + duration;
  do {
    const result = await check();
    if (result) return result;
    await delay(50);
  } while (Date.now() < end);
  fail("timed out: " + label);
}

async function main() {
  if (!browser || !origin || !dir) fail("missing arguments");
  const localOrigin = new URL(origin);
  if (localOrigin.origin !== origin || localOrigin.protocol !== "http:" || localOrigin.hostname !== "127.0.0.1" || !localOrigin.port) fail("invalid local origin");
  if (!password || !draftURL || !endpoint) fail("missing fixture env");
  if (secrets.slice(1).some((secret) => secret === password || secret.includes(password))) fail("fixture secret");
  let draft;
  let fixture;
  try {
    draft = new URL(draftURL);
    fixture = new URL(endpoint);
  } catch {
    fail("fixture url");
  }
  const draftKeys = [...draft.searchParams.keys()].join(",");
  const workspaceId = draft.searchParams.get("workspaceId") || "";
  const configurationId = draft.searchParams.get("configurationId") || "";
  const versionId = draft.searchParams.get("versionId") || "";
  const createdAt = draft.searchParams.get("createdAt") || "";
  if (draft.origin !== origin || draft.pathname !== "/" || draftKeys !== "workspaceId,configurationId,versionId,createdAt") fail("draft url");
  if (!/^[1-9]\d*$/.test(workspaceId) || !/^[1-9]\d*$/.test(configurationId) || !/^[1-9]\d*$/.test(versionId) || !createdAt) fail("draft identity");
  if (fixture.protocol !== "https:" || fixture.origin === origin || fixture.pathname.length < 2 || fixture.search || fixture.hash || !privateIPv4(fixture.hostname)) fail("endpoint");
  const handlersPath = "/api/v1/workspaces/" + workspaceId + "/configurations/" + configurationId + "/versions/" + versionId + "/message-handlers";
  const versionsPath = "/api/v1/workspaces/" + workspaceId + "/configurations/" + configurationId + "/versions";
  const publishPath = versionsPath + "/" + versionId + "/publish";
  const startPath = "/api/v1/workspaces/" + workspaceId + "/configurations/" + configurationId + "/runtime/start";
  const stopPath = "/api/v1/workspaces/" + workspaceId + "/configurations/" + configurationId + "/runtime/stop";
  const readyPath = path.join(dir, "ready.json");
  const summaryPath = path.join(dir, "summary.json");
  const markerPath = path.join(dir, "wss-verified.json");
  if (existsSync(readyPath) || existsSync(summaryPath) || existsSync(markerPath)) fail("marker already present");

  const profile = path.join(dir, "profile");
  const child = spawn(browser, [
    "--headless=new", "--disable-gpu", "--no-first-run", "--no-default-browser-check",
    "--disable-background-networking", "--disable-sync", "--no-pings", "--disable-component-update",
    "--no-proxy-server", "--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE localhost, EXCLUDE 127.0.0.1",
    "--lang=en", "--disable-breakpad", "--disable-crash-reporter", ...(process.platform === "win32" ? ["--disable-crashpad-for-testing"] : []),
    "--window-size=1280,920", "--remote-debugging-port=0", "--user-data-dir=" + profile, "about:blank",
  ], { stdio: "ignore" });
  const watchdog = setTimeout(() => {
    if (child.exitCode === null && child.signalCode === null) child.kill();
    console.error("outbound-post-browser: browser watchdog timeout");
    process.exit(1);
  }, 240000);
  child.on("error", (error) => {
    console.error("outbound-post-browser: " + redact(error.message));
    process.exitCode = 1;
  });
  const exited = new Promise((resolve) => child.once("exit", resolve));
  let socket;
  let closeBrowser;
  const writes = [];
  const seen = new Set();
  let phase = "login";
  let externalCount = 0;
  let secretLeak = false;
  let consoleLeak = false;
  let badNav = false;
  try {
    const active = path.join(profile, "DevToolsActivePort");
    await waitFor("Chromium DevTools", () => existsSync(active));
    const debuggingPort = readFileSync(active, "utf8").split("\n")[0];
    const targets = await (await fetch("http://127.0.0.1:" + debuggingPort + "/json/list")).json();
    const page = targets.find((target) => target.type === "page");
    if (!page) fail("no page target");
    socket = new WebSocket(page.webSocketDebuggerUrl);
    await new Promise((resolve, reject) => {
      socket.addEventListener("open", resolve, { once: true });
      socket.addEventListener("error", reject, { once: true });
    });
    let sequence = 0;
    const pending = new Map();
    socket.addEventListener("message", ({ data }) => {
      const result = JSON.parse(data);
      pending.get(result.id)?.(result);
      if (result.method === "Runtime.consoleAPICalled" || result.method === "Runtime.exceptionThrown" || result.method === "Console.messageAdded" || result.method === "Log.entryAdded") {
        if (containsSecret(result.params || {}, secrets)) consoleLeak = true;
      }
      if (result.method === "Page.frameNavigated" && !result.params?.frame?.parentId) {
        const url = result.params.frame.url || "";
        if (url !== "about:blank") {
          try {
            const parsed = new URL(url);
            if ((parsed.protocol === "http:" || parsed.protocol === "https:") && (parsed.origin !== origin || (parsed.pathname !== "/" && parsed.pathname !== "/login" && parsed.pathname !== "/dashboard"))) badNav = true;
          } catch {
            badNav = true;
          }
        }
      }
      if (result.method === "Network.responseReceived") {
        const entry = writes.find((item) => item.requestId === result.params?.requestId);
        if (entry && !entry.status) entry.status = result.params.response?.status;
      }
      if (result.method === "Network.loadingFinished") {
        const entry = writes.find((item) => item.requestId === result.params?.requestId);
        if (entry) entry.finished = true;
      }
      if (result.method !== "Network.requestWillBeSent") return;
      const request = result.params?.request;
      if (!request) return;
      let parsed;
      try { parsed = new URL(request.url); } catch { return; }
      if (secrets.some((secret) => parsed.href.includes(secret))) secretLeak = true;
      if (parsed.origin !== origin && (parsed.protocol === "http:" || parsed.protocol === "https:")) externalCount += 1;
      if (parsed.origin !== origin || seen.has(result.params.requestId)) return;
      seen.add(result.params.requestId);
      const method = request.method;
      if (method !== "POST" && method !== "PUT" && method !== "PATCH" && method !== "DELETE") return;
      const entry = { method, path: parsed.pathname, query: parsed.search, phase, status: 0, requestId: result.params.requestId, body: null };
      if ((method === "POST" && (parsed.pathname === startPath || parsed.pathname === stopPath || parsed.pathname === publishPath)) || method === "PUT") {
        try { entry.body = JSON.parse(request.postData || ""); } catch { entry.body = { invalid: true }; }
      }
      writes.push(entry);
    });
    const call = (method, params) => new Promise((resolve, reject) => {
      const id = ++sequence;
      const timer = setTimeout(() => { pending.delete(id); reject(new Error("outbound-post-browser: no response")); }, 15000);
      pending.set(id, (reply) => {
        clearTimeout(timer);
        pending.delete(id);
        if (reply.error) reject(new Error("outbound-post-browser: devtools"));
        else resolve(reply.result);
      });
      socket.send(JSON.stringify({ id, method, params }));
    });
    closeBrowser = () => call("Browser.close");
    const evaluate = async (expression) => {
      let result;
      try {
        result = await call("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
      } catch (error) {
        if (String(error.message).includes("context")) return false;
        throw error;
      }
      if (result.exceptionDetails) fail("evaluation failed");
      return result.result?.value;
    };
    const field = (id) => "document.getElementById(" + JSON.stringify(id) + ")";
    const visible = (id) => "(" + field(id) + "?.getClientRects().length > 0)";
    const enabled = (id) => visible(id) + " && !" + field(id) + ".disabled";
    const until = (label, condition, duration) => waitFor(label, () => evaluate(condition), duration);
    const click = async (id) => {
      await until(id, enabled(id));
      await evaluate(field(id) + ".click()");
    };
    const fill = (id, value, type = "input") => evaluate("(() => { const input = " + field(id) +
      "; if (!input) return false; input.value = " + JSON.stringify(value) + "; input.dispatchEvent(new Event(" + JSON.stringify(type) + ", { bubbles: true })); return true; })()");
    const guard = () => {
      if (externalCount) fail("nonfixture network");
      if (secretLeak) fail("secret in url");
      if (consoleLeak) fail("console secret");
      if (badNav) fail("unexpected redirect");
    };
    const assertWrites = (expected) => {
      guard();
      if (writes.length !== expected.length) fail("write count " + writes.length);
      expected.forEach((item, index) => {
        const entry = writes[index];
        if (entry.method !== item.method || entry.path !== item.path || entry.phase !== item.phase || entry.query) fail("unexpected write");
        if (item.status && entry.status !== item.status) fail("write status");
      });
    };
    const responseText = async (entry) => {
      await waitFor("complete response", () => entry.status && entry.finished);
      const result = await call("Network.getResponseBody", { requestId: entry.requestId });
      const text = result.base64Encoded ? Buffer.from(result.body, "base64").toString("utf8") : (result.body || "");
      if (text.includes(password)) fail("response secret");
      return text;
    };
    const locationState = () => evaluate("(() => { const params = new URLSearchParams(location.search); return { origin: location.origin, path: location.pathname, keys: [...params.keys()].join(','), workspaceId: params.get('workspaceId'), configurationId: params.get('configurationId'), versionId: params.get('versionId'), createdAt: params.get('createdAt') }; })()");
    const assertLocation = async (mode) => {
      const loc = await locationState();
      if (!loc || loc.origin !== origin || loc.path !== (mode === "dashboard" ? "/dashboard" : "/")) fail("unexpected redirect");
      const sameDraft = loc.keys === draftKeys && loc.workspaceId === workspaceId && loc.configurationId === configurationId && loc.versionId === versionId && loc.createdAt === createdAt;
      if (mode === "draft" && !sameDraft) fail("draft url");
      if (mode === "dashboard" && loc.keys !== "") fail("unexpected redirect");
      if (mode === "stable" && !sameDraft && loc.keys !== "") fail("unexpected redirect");
      guard();
    };
    const readJSON = async (pathname) => {
      const payload = await evaluate("(async () => { const response = await fetch(" + JSON.stringify(pathname) + ", { method: 'GET', headers: { accept: 'application/json' }, credentials: 'same-origin', cache: 'no-store' }); const text = await response.text(); return { status: response.status, text }; })()");
      if (!payload || payload.status !== 200) return null;
      if (String(payload.text).includes(password)) fail("readback secret");
      try { return JSON.parse(payload.text); } catch { return null; }
    };
    const pairFrom = (data) => {
      let best = null;
      const visit = (node) => {
        if (!node || typeof node !== "object") return;
        if (Array.isArray(node)) { node.forEach(visit); return; }
        if (Array.isArray(node.handlers)) best = node;
        for (const value of Object.values(node)) visit(value);
      };
      visit(data);
      if (!best) fail("stored pair missing");
      return best;
    };
    const assertStored = (data) => {
      const pair = pairFrom(data);
      const handler = (pair.handlers || []).find((item) => item && item.id === handlerID);
      const http = handler?.httpRequestReply;
      const query = http?.query;
      const auth = http?.auth;
      if ((pair.handlers || []).length !== 1 || !http || http.url !== endpoint || http.method !== "POST" || http.contentType !== contentType) fail("stored handler mismatch");
      if (String(http.url).includes("?") || String(http.url).includes("#")) fail("stored query mismatch");
      if (query != null && !(Array.isArray(query) && query.length === 0)) fail("stored query mismatch");
      if (auth != null && (auth.mode !== "none" || Object.keys(auth).some((key) => key !== "mode"))) fail("stored auth mismatch");
      if (pair.routing?.defaultHandlerRef !== handlerID) fail("stored default mismatch");
      if (containsSecret(data, [password])) fail("stored raw secret");
      const leaked = JSON.stringify(http);
      if (leaked.includes("secretRef") || /\"query\"\s*:\s*\[\s*\{/.test(leaked)) fail("stored query auth leakage");
    };
    const labeledControl = async (caption, value, eventName) => evaluate("(() => { const caption = " + JSON.stringify(caption) + "; const item = [...document.querySelectorAll('#message-handlers-fields label')].find((el) => el.textContent.trim() === caption || el.getAttribute('data-i18n') === caption); const scope = item?.closest('label')?.parentElement || item?.parentElement; const input = scope?.querySelector('input, select') || item?.querySelector('input, select'); if (!input) return false; input.value = " + JSON.stringify(value) + "; input.dispatchEvent(new Event(" + JSON.stringify(eventName) + ", { bubbles: true })); return input.value === " + JSON.stringify(value) + "; })()");
    const facts = async () => {
      const value = await evaluate("(() => { const root = document.getElementById('runtime-facts'); if (!root) return null; const out = {}; for (const term of root.querySelectorAll('dt')) out[term.textContent.trim()] = term.nextElementSibling?.textContent?.trim() || ''; return out; })()");
      if (!value) fail("runtime facts");
      if (containsSecret(value, secrets)) fail("runtime secret");
      return value;
    };
    const safeID = (value) => typeof value === "string" && value.length > 0 && value.length <= 200 && value !== "\u2014" && !/\s/.test(value);
    const terminal = (map, operation, lifecycle) => {
      const life = String(map["Runtime lifecycle"] || "").trim().toLowerCase();
      const command = String(map["Last command"] || "").trim().toLowerCase();
      return life === lifecycle && command.startsWith(operation) && command.endsWith("succeeded");
    };

    await call("Network.enable", { enableDurableMessages: true, maxTotalBufferSize: 4000000, maxResourceBufferSize: 1000000 });
    await call("Network.setCacheDisabled", { cacheDisabled: true });
    await call("Page.enable");
    await call("Runtime.enable");
    await call("Console.enable");
    await call("Network.setBlockedURLs", { urls: ["https://*/*", "http://synthetic.example.test/*"] });
    const loginNav = await call("Page.navigate", { url: origin + "/login" });
    if (loginNav.errorText) fail("login navigation");
    await until("Login", visible("operator-password"));
    if (!(await fill("operator-password", password))) fail("login failed");
    await evaluate('document.querySelector("form").requestSubmit()');
    await until("Authenticated Dashboard", visible("workspace"));
    guard();
    const draftNav = await call("Page.navigate", { url: draftURL });
    if (draftNav.errorText) fail("draft navigation");
    await until("Draft editor", enabled("draft-section"));
    await assertLocation("draft");
    phase = "draft";
    await fill("draft-section", "message-handlers", "change");
    await until("handlers section", "(() => { const fields = document.getElementById('message-handlers-fields'); const status = document.getElementById('message-handlers-status'); return !!(fields && !fields.hidden && status && /^(HTTP message handlers loaded\\.|No HTTP message handlers are configured\\.)$/.test(status.textContent.trim())); })()");
    assertWrites([{ method: "POST", path: "/login", phase: "login" }]);
    const added = await evaluate("(() => { const input = document.querySelector('[data-handler-add=\"id\"]'); const url = document.querySelector('[data-handler-add=\"url\"]'); const method = document.querySelector('[data-handler-add=\"method\"]'); const button = document.querySelector('[data-handler-add=\"add\"]'); if (!input || !url || !method || !button) return false; input.value = " + JSON.stringify(handlerID) + "; url.value = " + JSON.stringify(endpoint) + "; method.value = 'POST'; input.dispatchEvent(new Event('input', { bubbles: true })); url.dispatchEvent(new Event('input', { bubbles: true })); method.dispatchEvent(new Event('change', { bubbles: true })); button.click(); return true; })()");
    if (!added) fail("handler composer missing");
    await until("handler added", "document.querySelector('[data-handler-method]')?.value === 'POST'");
    await until("content type control", "(() => { const caption = 'HTTP Content-Type'; return [...document.querySelectorAll('#message-handlers-fields label')].some((el) => el.textContent.trim() === caption || el.getAttribute('data-i18n') === caption); })()");
    if (!(await labeledControl("HTTP Content-Type", contentType, "change"))) fail("content type missing");
    const postShape = await evaluate("(() => { const captionOf = (caption) => { const item = [...document.querySelectorAll('#message-handlers-fields label')].find((el) => el.textContent.trim() === caption || el.getAttribute('data-i18n') === caption); const scope = item?.closest('label')?.parentElement || item?.parentElement; return scope?.querySelector('input, select') || item?.querySelector('input, select') || null; }; const type = captionOf('HTTP Content-Type'); const auth = captionOf('HTTP authorization mode'); const secret = captionOf('HTTP authorization reference'); return type?.value === " + JSON.stringify(contentType) + " && auth?.value === 'none' && secret?.value === '' && !document.querySelector('[data-query-add]') && !document.querySelector('[data-query-remove]'); })()");
    if (!postShape) fail("post auth query state");
    await until("default option", "Array.from(document.querySelectorAll('[data-binding-select=\"default\"] option')).some((option) => option.value === " + JSON.stringify(handlerID) + ")");
    const bound = await evaluate("(() => { const select = document.querySelector('[data-binding-select=\"default\"]'); if (!select) return false; select.value = " + JSON.stringify(handlerID) + "; select.dispatchEvent(new Event('change', { bubbles: true })); return select.value === " + JSON.stringify(handlerID) + "; })()");
    if (!bound) fail("default binding failed");
    assertWrites([{ method: "POST", path: "/login", phase: "login" }]);
    await click("submit-button");
    await waitFor("saved", () => evaluate("(/saved to the existing draft/i).test(document.getElementById('flow-status')?.textContent || '')"), 20000);
    if (!(await evaluate("document.getElementById('publish-draft')?.disabled === true"))) fail("publish stayed available after save");
    await waitFor("put response", () => writes.some((entry) => entry.method === "PUT" && entry.status === 200));
    assertWrites([
      { method: "POST", path: "/login", phase: "login" },
      { method: "PUT", path: handlersPath, phase: "draft", status: 200 },
    ]);
    if (writes[1].body?.invalid) fail("put payload");
    if (JSON.stringify(writes[1].body || {}).includes(password)) fail("put secret");
    assertStored(writes[1].body);
    const putText = await responseText(writes[1]);
    if (!putText.includes(handlerID) || !putText.includes(contentType)) fail("put response");
    if (putText.includes("secretRef") || /\"query\"\s*:\s*\[\s*\{/.test(putText)) fail("put query auth leakage");
    const stored = await readJSON(handlersPath);
    if (!stored) fail("stored draft get failed");
    assertStored(stored);
    guard();
    const reloaded = await evaluate("(() => { const known = document.getElementById('reload-draft') || document.getElementById('reload-draft-button'); const button = known || [...document.querySelectorAll('button')].find((item) => (item.getAttribute('data-i18n') || item.textContent || '').includes('Reload Draft')); if (!button || button.disabled) return false; button.click(); return true; })()");
    if (!reloaded) fail("reload control missing");
    await waitFor("reload settled", () => evaluate("(() => { const button = document.getElementById('reload-draft') || document.getElementById('reload-draft-button') || [...document.querySelectorAll('button')].find((item) => (item.getAttribute('data-i18n') || item.textContent || '').includes('Reload Draft')); return !!(button && !button.disabled && document.getElementById('draft-section') && !document.getElementById('draft-section').disabled); })()"), 20000);
    await fill("draft-section", "message-handlers", "change");
    await until("handlers reloaded", "(() => { const captionOf = (caption) => { const item = [...document.querySelectorAll('#message-handlers-fields label')].find((el) => el.textContent.trim() === caption || el.getAttribute('data-i18n') === caption); const scope = item?.closest('label')?.parentElement || item?.parentElement; return scope?.querySelector('input, select') || item?.querySelector('input, select') || null; }; const type = captionOf('HTTP Content-Type'); const auth = captionOf('HTTP authorization mode'); const secret = captionOf('HTTP authorization reference'); return document.querySelector('[data-handler-method]')?.value === 'POST' && type?.value === " + JSON.stringify(contentType) + " && auth?.value === 'none' && secret?.value === '' && !document.querySelector('[data-query-add]') && !document.querySelector('[data-query-remove]'); })()");
    await assertLocation("draft");
    assertWrites([
      { method: "POST", path: "/login", phase: "login" },
      { method: "PUT", path: handlersPath, phase: "draft", status: 200 },
    ]);
    const reloadedStored = await readJSON(handlersPath);
    if (!reloadedStored) fail("reloaded draft get failed");
    assertStored(reloadedStored);
    phase = "publish";
    await until("publish ready", enabled("publish-draft"));
    await click("publish-draft");
    await until("publish confirmation", "document.getElementById('studio-confirmation')?.open === true");
    await click("confirmation-accept");
    await waitFor("publish response", () => writes.some((entry) => entry.path === publishPath && entry.status === 200), 20000);
    assertWrites([
      { method: "POST", path: "/login", phase: "login" },
      { method: "PUT", path: handlersPath, phase: "draft", status: 200 },
      { method: "POST", path: publishPath, phase: "publish", status: 200 },
    ]);
    const publishText = await responseText(writes[2]);
    if (containsSecret(publishText, secrets)) fail("publish response secret");
    const versions = await waitFor("published version", async () => {
      const data = await readJSON(versionsPath);
      if (!Array.isArray(data) || data.length !== 1) return null;
      const version = data[0];
      if (String(version.id) !== versionId || version.state !== "Published" || version.createdAt !== createdAt) return null;
      if (!version.handlerSummary || version.handlerSummary.type !== "http-request-reply" || version.handlerSummary.count !== 1) return null;
      if (containsSecret(data, secrets)) return null;
      return version;
    }, 20000);
    if (String(versions.id) !== versionId) fail("published identity");
    await assertLocation("stable");
    phase = "dashboard";
    const dashboardNav = await call("Page.navigate", { url: origin + "/dashboard" });
    if (dashboardNav.errorText) fail("dashboard navigation");
    await until("dashboard", visible("workspace"));
    await assertLocation("dashboard");
    await waitFor("workspace choice", () => evaluate("(() => { const field = document.getElementById('workspace'); const value = " + JSON.stringify(workspaceId) + "; if (!field || !field.options || ![...field.options].some((option) => option.value === value)) return false; field.value = value; field.dispatchEvent(new Event('change', { bubbles: true })); return field.value === value; })()"));
    await waitFor("configuration choice", () => evaluate("(() => { const field = document.getElementById('configuration'); const value = " + JSON.stringify(configurationId) + "; if (!field || !field.options || ![...field.options].some((option) => option.value === value)) return false; field.value = value; field.dispatchEvent(new Event('change', { bubbles: true })); return field.value === value; })()"));
    await until("runtime card", "document.getElementById('runtime-card') && document.getElementById('runtime-card').hidden !== true");
    assertWrites([
      { method: "POST", path: "/login", phase: "login" },
      { method: "PUT", path: handlersPath, phase: "draft", status: 200 },
      { method: "POST", path: publishPath, phase: "publish", status: 200 },
    ]);
    await until("start ready", enabled("runtime-start"));
    const beforeStart = await readJSON(startPath.slice(0, -6));
    if (!beforeStart || beforeStart.state !== "stopped") fail("pre-start status");
    phase = "start";
    await click("runtime-start");
    const running = await waitFor("running", async () => {
      const map = await facts();
      if (!terminal(map, "start", "running") || map["Running version ID"] !== versionId) return null;
      if (!safeID(map["Instance ID"]) || !safeID(map["Attempt ID"])) return null;
      return map;
    }, 45000);
    await waitFor("start response", () => writes.some((entry) => entry.path === startPath && entry.status >= 200 && entry.status < 300), 20000);
    assertWrites([
      { method: "POST", path: "/login", phase: "login" },
      { method: "PUT", path: handlersPath, phase: "draft", status: 200 },
      { method: "POST", path: publishPath, phase: "publish", status: 200 },
      { method: "POST", path: startPath, phase: "start" },
    ]);
    const start = writes[3];
    const startKeys = Object.keys(start.body || {}).sort().join(",");
    if (start.status < 200 || start.status >= 300 || start.body?.invalid || startKeys !== (beforeStart.instanceId === undefined ? "commandKey,versionId" : "commandKey,instanceId,versionId") || start.body.instanceId !== beforeStart.instanceId || start.body.versionId !== versionId || !/^[a-f0-9]{32}$/.test(start.body.commandKey)) fail("start body");
    const startText = await responseText(start);
    if (containsSecret(startText, secrets)) fail("start response secret");
    guard();
    const ready = {
      ok: true,
      workspaceId,
      configurationId,
      versionId,
      runningVersionId: running["Running version ID"],
      instanceId: running["Instance ID"],
      attemptId: running["Attempt ID"],
      starts: 1,
    };
    if (containsSecret(ready, secrets)) fail("ready secret");
    writeAtomic(readyPath, JSON.stringify(ready));
    phase = "marker";
    const markedWrites = writes.length;
    await waitFor("wss marker", () => existsSync(markerPath), 60000);
    const verified = JSON.parse(readFileSync(markerPath, "utf8"));
    if (verified.ok !== true || verified.instanceId !== ready.instanceId || verified.attemptId !== ready.attemptId || verified.versionId !== ready.versionId || verified.count !== 1) fail("invalid independent marker");
    if (writes.length !== markedWrites) fail("write during marker");
    const unchanged = await facts();
    if (unchanged["Running version ID"] !== ready.runningVersionId || unchanged["Instance ID"] !== ready.instanceId || unchanged["Attempt ID"] !== ready.attemptId || !terminal(unchanged, "start", "running")) fail("identity changed");
    phase = "stop";
    await click("runtime-stop");
    await waitFor("stopped", async () => {
      const map = await facts();
      if (!terminal(map, "stop", "stopped")) return null;
      return map;
    }, 45000);
    await waitFor("stop response", () => writes.some((entry) => entry.path === stopPath && entry.status >= 200 && entry.status < 300), 20000);
    assertWrites([
      { method: "POST", path: "/login", phase: "login" },
      { method: "PUT", path: handlersPath, phase: "draft", status: 200 },
      { method: "POST", path: publishPath, phase: "publish", status: 200 },
      { method: "POST", path: startPath, phase: "start" },
      { method: "POST", path: stopPath, phase: "stop" },
    ]);
    const stop = writes[4];
    const stopKeys = Object.keys(stop.body || {}).sort().join(",");
    if (stop.body?.invalid || stopKeys !== "commandKey,expectedAttemptId,instanceId" || stop.body.instanceId !== ready.instanceId || stop.body.expectedAttemptId !== ready.attemptId || !/^[a-f0-9]{32}$/.test(stop.body.commandKey)) fail("stop attempt");
    const stopText = await responseText(stop);
    if (containsSecret(stopText, secrets)) fail("stop response secret");
    guard();
    const summary = { ok: true, puts: 1, publishPosts: 1, starts: 1, stops: 1, external: 0, published: true, running: true, marker: true, stopped: true };
    if (containsSecret(summary, secrets)) fail("summary secret");
    writeAtomic(summaryPath, JSON.stringify(summary));
    console.log("outbound-post-browser: ok");
  } finally {
    if (closeBrowser) await Promise.race([closeBrowser().catch(() => {}), delay(2000)]);
    if (socket) socket.close();
    if (child.exitCode === null && child.signalCode === null) child.kill();
    await Promise.race([exited, delay(3000)]);
    clearTimeout(watchdog);
  }
}

main().catch((error) => {
  const message = redact(error && error.message || error);
  console.error(message.startsWith("outbound-post-browser:") ? message : "outbound-post-browser: " + message);
  process.exitCode = 1;
});
