"use strict";

const { spawn } = require("node:child_process");
const { existsSync, readFileSync, writeFileSync } = require("node:fs");
const path = require("node:path");

const [browser, origin, dir] = process.argv.slice(2);
const password = process.env.UWP_TEST_OPERATOR_PASSWORD || "";
const handlerID = "SyntheticPreview";
const endpoint = "https://synthetic.example.test:443/preview";
const editedEndpoint = "https://synthetic.example.test:443/preview-edited";
const queryName = "previewQuery";
const queryValue = "synthetic-preview-literal";
const workspaceName = "Synthetic Source Preview";
const configurationName = "Synthetic Source Preview Config";
const description = "Synthetic source preview fixture";
const pair = {
  handlers: [{
    id: handlerID,
    type: "http-request-reply",
    httpRequestReply: { method: "GET", url: endpoint, query: [{ name: queryName, value: queryValue }] }
  }],
  routing: { defaultHandlerRef: handlerID, routes: null }
};

const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function waitFor(label, check, duration = 15000) {
  const end = Date.now() + duration;
  do {
    const result = await check();
    if (result) return result;
    await delay(50);
  } while (Date.now() < end);
  throw new Error("source-preview-browser: timed out: " + label);
}

function stable(value) {
  if (Array.isArray(value)) return value.map(stable);
  if (value && typeof value === "object") {
    const out = {};
    for (const key of Object.keys(value).sort()) out[key] = stable(value[key]);
    return out;
  }
  return value;
}

const canon = (value) => JSON.stringify(stable(value));
const idOf = (version) => version && (version.id ?? version.versionID);

async function main() {
  if (!browser || !origin || !dir) throw new Error("source-preview-browser: missing arguments");
  if (!password) throw new Error("source-preview-browser: missing operator password env");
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
    console.error("source-preview-browser: browser watchdog timeout");
    process.exit(1);
  }, 120000);
  child.on("error", (error) => { console.error("source-preview-browser: " + error.message); process.exitCode = 1; });
  const exited = new Promise((resolve) => child.once("exit", resolve));
  let socket;
  let closeBrowser;
  const writes = [];
  const gets = [];
  const copyResponses = new Map();
  const external = [];
  const seen = new Set();
  let phase = "setup";
  let urlLeak = false;
  try {
    const active = path.join(profile, "DevToolsActivePort");
    await waitFor("devtools", () => existsSync(active));
    const debuggingPort = readFileSync(active, "utf8").split("\n")[0];
    const targets = await (await fetch("http://127.0.0.1:" + debuggingPort + "/json/list")).json();
    const page = targets.find((target) => target.type === "page");
    if (!page) throw new Error("source-preview-browser: no page target");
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
      if (result.method === "Network.responseReceived") {
        const entry = writes.find((item) => item.requestId === result.params?.requestId && item.method === "POST" && (item.phase === "copy" || item.phase === "copy-archived"));
        if (entry) copyResponses.set(entry.requestId, { status: result.params.response.status, body: null });
      }
      if (result.method === "Network.loadingFinished" && copyResponses.has(result.params?.requestId)) {
        const requestID = result.params.requestId;
        call("Network.getResponseBody", { requestId: requestID }).then(reply => {
          try {
            const response = copyResponses.get(requestID);
            if (!reply.base64Encoded) response.body = JSON.parse(reply.body);
          } catch { /* the test requires a captured valid descriptor below */ }
        }).catch(() => {});
      }
      if (result.method !== "Network.requestWillBeSent") return;
      const request = result.params?.request;
      if (!request || seen.has(result.params.requestId)) return;
      seen.add(result.params.requestId);
      let parsed;
      try { parsed = new URL(request.url); } catch { return; }
      if (parsed.href.includes(queryValue)) urlLeak = true;
      if (parsed.origin !== origin && (parsed.protocol === "http:" || parsed.protocol === "https:")) external.push(parsed.pathname);
      if (parsed.origin !== origin) return;
      const entry = { method: request.method, path: parsed.pathname, query: parsed.search, phase, body: request.postData || "", requestId: result.params.requestId };
      if (request.method === "GET") gets.push(entry);
      else if (request.method === "POST" || request.method === "PUT" || request.method === "PATCH" || request.method === "DELETE") writes.push(entry);
    });
    const call = (method, params) => new Promise((resolve, reject) => {
      const id = ++sequence;
      const timer = setTimeout(() => { pending.delete(id); reject(new Error("source-preview-browser: no response")); }, 15000);
      pending.set(id, (reply) => {
        clearTimeout(timer);
        pending.delete(id);
        if (reply.error) reject(new Error("source-preview-browser: devtools"));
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
      if (result.exceptionDetails) throw new Error("source-preview-browser: evaluation failed");
      return result.result?.value;
    };
    const ensureBodies = async () => {
      for (const entry of writes) {
        if (entry.body || !entry.requestId) continue;
        try {
          const result = await call("Network.getRequestPostData", { requestId: entry.requestId });
          entry.body = result.postData || "";
        } catch { entry.body = ""; }
      }
    };
    const until = (label, condition, duration) => waitFor(label, () => evaluate(condition), duration);
    const storageClean = () => evaluate("(() => { const needle = " + JSON.stringify(queryValue) + "; const dump = (store) => { const values = []; for (let i = 0; i < store.length; i += 1) { const key = store.key(i); values.push(key, store.getItem(key)); } return values.join('\\n'); }; return !dump(localStorage).includes(needle) && !dump(sessionStorage).includes(needle) && !location.href.includes(needle) && !document.cookie.includes(needle); })()");
    const failLeak = async () => {
      if (urlLeak || !(await storageClean())) throw new Error("source-preview-browser: query leak");
    };
    const assertQuiet = (phaseName) => {
      if (external.length) throw new Error("source-preview-browser: external request");
      if (urlLeak) throw new Error("source-preview-browser: query leak");
      const later = [...writes, ...gets].filter((entry) => entry.phase !== "setup");
      const dashboardRuntime = "/api/v1/workspaces/" + workspaceID + "/configurations/" + configurationID + "/runtime";
      const unexpected = later.find((entry) => entry.query.includes(queryValue) ||
        (entry.path.startsWith("/api/") && /\/runtime|\/publish/.test(entry.path) &&
          !(entry.method === "GET" && entry.path === dashboardRuntime && entry.phase.startsWith("dashboard-") && entry.query === "")));
      if (unexpected) throw new Error("source-preview-browser: runtime or publish " + unexpected.method + " " + unexpected.path + " phase=" + unexpected.phase + " queryLeak=" + unexpected.query.includes(queryValue));
      if (writes.some((entry) => entry.phase === phaseName)) throw new Error("source-preview-browser: write during preview");
    };
    const assertSourceReads = (phaseName, versionID) => {
      const versionsPath = "/api/v1/workspaces/" + workspaceID + "/configurations/" + configurationID + "/versions";
      const handlersPath = versionsPath + "/" + versionID + "/message-handlers";
      const reads = gets.filter((entry) => entry.phase === phaseName && entry.path.includes("/versions"));
      const paths = reads.map((entry) => entry.path);
      if (reads.some((entry) => entry.query) || paths.length !== 2 || paths.filter((item) => item === versionsPath).length !== 1 || paths.filter((item) => item === handlersPath).length !== 1) {
        throw new Error("source-preview-browser: authoring reads");
      }
    };
    const labels = () => evaluate("JSON.stringify({ heading: document.getElementById('source-preview-heading')?.textContent?.trim() || '', copy: document.getElementById('source-preview-copy')?.textContent?.trim() || '', code: document.getElementById('control-language-code')?.textContent?.trim().toLowerCase() || '' })");
    const roundTripLanguage = async () => {
      const before = await labels();
      const start = before ? JSON.parse(before) : null;
      if (!start || !start.heading || !start.copy) throw new Error("source-preview-browser: language control");
      const clicked = await evaluate("(() => { const button = document.getElementById('control-language'); const label = document.getElementById('control-language-code'); if (!button || !label) return false; if (label.textContent.trim().toLowerCase() !== 'ru') button.click(); return true; })()");
      if (!clicked) throw new Error("source-preview-browser: language control");
      await waitFor("language label", async () => {
        const next = JSON.parse(await labels() || "{}");
        return next.code === "ru" && (next.heading !== start.heading || next.copy !== start.copy) ? true : null;
      });
      await evaluate("(() => { const label = document.getElementById('control-language-code'); if (label && label.textContent.trim().toLowerCase() !== 'en') document.getElementById('control-language').click(); return true; })()");
      await waitFor("language label", async () => {
        const next = JSON.parse(await labels() || "{}");
        return next.code === "en" && next.heading === start.heading && next.copy === start.copy ? true : null;
      });
    };
    const chooseScope = async () => {
      await waitFor("workspace choice", () => evaluate("(() => { const field = document.getElementById('workspace'); const value = " + JSON.stringify(String(workspaceID)) + "; if (!field || !field.options || ![...field.options].some((option) => option.value === value)) return false; field.value = value; field.dispatchEvent(new Event('change', { bubbles: true })); return field.value === value; })()"));
      await waitFor("configuration choice", () => evaluate("(() => { const field = document.getElementById('configuration'); const value = " + JSON.stringify(String(configurationID)) + "; if (!field || !field.options || ![...field.options].some((option) => option.value === value)) return false; field.value = value; field.dispatchEvent(new Event('change', { bubbles: true })); return field.value === value; })()"));
    };
    const openPreview = async (versionID, createdAt) => {
      await waitFor("dashboard source link ready", () => evaluate("Array.from(document.querySelectorAll('a')).some(a => { const url = new URL(a.href, location.origin); return url.searchParams.get('sourcePreview') === '1' && url.searchParams.get('versionId') === " + JSON.stringify(String(versionID)) + "; })"));
      phase = versionID === publishedID ? "published" : "archived";
      const clicked = await waitFor("preview link", () => evaluate("(() => { const versionID = " + JSON.stringify(String(versionID)) + "; const createdAt = " + JSON.stringify(createdAt) + "; const workspaceID = " + JSON.stringify(String(workspaceID)) + "; const configurationID = " + JSON.stringify(String(configurationID)) + "; const link = [...document.querySelectorAll('a')].find((anchor) => { let url; try { url = new URL(anchor.getAttribute('href') || '', location.origin); } catch { return false; } return url.origin === location.origin && url.pathname === '/' && url.searchParams.get('sourcePreview') === '1' && url.searchParams.get('versionId') === versionID; }); if (!link) return false; const url = new URL(link.getAttribute('href'), location.origin); const keys = [...url.searchParams.keys()]; if (keys.join(',') !== 'sourcePreview,workspaceId,configurationId,versionId,createdAt') return 'keys'; if (url.searchParams.get('workspaceId') !== workspaceID || url.searchParams.get('configurationId') !== configurationID || url.searchParams.get('createdAt') !== createdAt) return 'keys'; link.click(); return 'ok'; })()"));
      if (clicked === "keys") throw new Error("source-preview-browser: link keys");
      if (clicked !== "ok") throw new Error("source-preview-browser: preview link");
      await waitFor("preview url", () => evaluate("location.pathname === '/' && new URLSearchParams(location.search).get('sourcePreview') === '1' && new URLSearchParams(location.search).get('versionId') === " + JSON.stringify(String(versionID))));
      await waitFor("preview panel", () => evaluate("(() => { const panel = document.getElementById('source-preview-panel'); const status = document.getElementById('source-preview-status'); return !!(panel && !panel.hidden && panel.getClientRects().length > 0 && status && status.textContent.trim() === 'HTTP message handlers loaded.'); })()"));
    };
    const assertChrome = async () => {
      const state = await evaluate("(() => { const panel = document.getElementById('source-preview-panel'); const editor = document.getElementById('studio-editor-panel'); const details = document.getElementById('source-preview-details'); if (!panel || panel.hidden || panel.getClientRects().length === 0) return 'panel'; if (!editor || editor.hidden !== true || editor.inert !== true) return 'editor'; if (!details || details.querySelector('input, textarea, select, button')) return 'inputs'; return 'ok'; })()");
      if (state === "editor") throw new Error("source-preview-browser: editor active");
      if (state === "inputs") throw new Error("source-preview-browser: preview inputs");
      if (state !== "ok") throw new Error("source-preview-browser: preview panel");
    };
    const detailsText = () => evaluate("document.getElementById('source-preview-details')?.textContent || ''");
    const getJSON = async (pathname) => {
      const payload = await evaluate("(async () => { const response = await fetch(" + JSON.stringify(pathname) + ", { method: 'GET', headers: { accept: 'application/json' }, credentials: 'same-origin', cache: 'no-store' }); let data = null; try { data = await response.json(); } catch { data = null; } return { status: response.status, data }; })()");
      if (!payload || payload.status !== 200 || !payload.data || typeof payload.data !== "object") throw new Error("source-preview-browser: readback");
      return payload.data;
    };
    const assertCopy = async (phaseName, sourceID) => {
      await ensureBodies();
      const posts = writes.filter((entry) => entry.phase === phaseName && entry.method === "POST");
      if (posts.length !== 1 || writes.some((entry) => entry.phase === phaseName && entry.method !== "POST")) {
        throw new Error("source-preview-browser: duplicate copy");
      }
      const entry = posts[0];
      const versionsPath = "/api/v1/workspaces/" + workspaceID + "/configurations/" + configurationID + "/versions";
      let body;
      try { body = JSON.parse(entry.body); } catch { body = null; }
      const keys = body && typeof body === "object" && !Array.isArray(body) ? Object.keys(body) : [];
      if (entry.path !== versionsPath || entry.query || keys.length !== 1 || keys[0] !== "sourceVersionId" || body.sourceVersionId !== sourceID) {
        throw new Error("source-preview-browser: copy body");
      }
    };
    const assertCopyResponse = async (phaseName, version) => {
      const entry = writes.find(item => item.phase === phaseName && item.method === "POST");
      const response = await waitFor("copy response captured", () => {
        const value = copyResponses.get(entry?.requestId);
        return value?.body ? value : null;
      });
      const body = response.body;
      if (response.status !== 201 || body.id !== idOf(version) || body.configurationId !== configurationID || body.state !== "Draft" || body.createdAt !== version.createdAt) {
        throw new Error("source-preview-browser: copy response identity");
      }
    };
    const draftURL = async (version) => {
      const loc = await evaluate("(() => { const params = new URLSearchParams(location.search); return { path: location.pathname, keys: [...params.keys()], sourcePreview: params.has('sourcePreview'), workspaceId: params.get('workspaceId'), configurationId: params.get('configurationId'), versionId: params.get('versionId'), createdAt: params.get('createdAt') }; })()");
      if (!loc || loc.path !== "/" || loc.sourcePreview || loc.keys.join(",") !== "workspaceId,configurationId,versionId,createdAt" || loc.workspaceId !== String(workspaceID) || loc.configurationId !== String(configurationID) || loc.versionId !== String(idOf(version)) || loc.createdAt !== version.createdAt) {
        throw new Error("source-preview-browser: draft url");
      }
    };

    await call("Network.enable", { enableDurableMessages: true, maxTotalBufferSize: 4000000, maxResourceBufferSize: 1000000 });
    await call("Network.setCacheDisabled", { cacheDisabled: true });
    await call("Network.setBlockedURLs", { urls: ["https://*/*", "http://synthetic.example.test/*"] });
    const nav = await call("Page.navigate", { url: origin + "/login" });
    if (nav.errorText) throw new Error("source-preview-browser: login navigation failed");
    try { await until("login", "document.getElementById('operator-password')?.getClientRects().length > 0"); }
    catch { throw new Error("source-preview-browser: login not visible"); }
    try {
      await evaluate("(() => { const input = document.getElementById('operator-password'); input.value = " + JSON.stringify(password) + "; input.dispatchEvent(new Event('input', { bubbles: true })); document.querySelector('form').requestSubmit(); return true; })()");
    } catch { throw new Error("source-preview-browser: login failed"); }
    await until("dashboard", "document.getElementById('workspace')?.getClientRects().length > 0");
    await call("Page.navigate", { url: origin + "/" });
    await until("studio", "typeof requestJSON === 'function'");
    const seeded = await evaluate("(async () => { try { const pair = " + JSON.stringify(pair) + "; const workspace = await requestJSON('/api/v1/workspaces', 'POST', 201, { name: " + JSON.stringify(workspaceName) + ", description: " + JSON.stringify(description) + " }); const workspaceID = workspace.id; const configuration = await requestJSON('/api/v1/workspaces/' + workspaceID + '/configurations', 'POST', 201, { name: " + JSON.stringify(configurationName) + ", description: " + JSON.stringify(description) + " }); const configurationID = configuration.id; const root = '/api/v1/workspaces/' + workspaceID + '/configurations/' + configurationID + '/versions'; const first = await requestJSON(root, 'POST', 201, {}); await requestJSON(root + '/' + first.id + '/publish', 'POST', 200, {}); const second = await requestJSON(root, 'POST', 201, {}); await requestJSON(root + '/' + second.id + '/message-handlers', 'PUT', 200, pair); await requestJSON(root + '/' + second.id + '/publish', 'POST', 200, {}); const list = await requestJSON(root, 'GET', 200); if (!Array.isArray(list) || list.length !== 2) return { ok: false }; const idOf = (version) => version.id ?? version.versionID; const archived = list.find((version) => idOf(version) === first.id); const published = list.find((version) => idOf(version) === second.id); if (!archived || archived.state !== 'Archived' || !published || published.state !== 'Published') return { ok: false }; if (!Number.isSafeInteger(workspaceID) || !Number.isSafeInteger(configurationID) || !Number.isSafeInteger(first.id) || !Number.isSafeInteger(second.id)) return { ok: false }; return { ok: true, workspaceID, configurationID, archivedID: first.id, publishedID: second.id, archivedAt: archived.createdAt, publishedAt: published.createdAt }; } catch { return { ok: false }; } })()");
    if (!seeded || !seeded.ok) throw new Error("source-preview-browser: setup failed");
    var workspaceID = seeded.workspaceID;
    var configurationID = seeded.configurationID;
    const archivedID = seeded.archivedID;
    const publishedID = seeded.publishedID;
    const versionsPath = "/api/v1/workspaces/" + workspaceID + "/configurations/" + configurationID + "/versions";
    await waitFor("setup settled", async () => { const mark = writes.length; await delay(150); return writes.length === mark; });
    await ensureBodies();
    const setupPaths = writes.filter((entry) => entry.phase === "setup").map((entry) => entry.method + " " + entry.path);
    const expectedSetup = [
      "POST /login",
      "POST /api/v1/workspaces",
      "POST /api/v1/workspaces/" + workspaceID + "/configurations",
      "POST " + versionsPath,
      "POST " + versionsPath + "/" + archivedID + "/publish",
      "POST " + versionsPath,
      "PUT " + versionsPath + "/" + publishedID + "/message-handlers",
      "POST " + versionsPath + "/" + publishedID + "/publish"
    ];
    if (setupPaths.join("|") !== expectedSetup.join("|") || writes.filter((entry) => entry.phase === "setup").some((entry) => entry.query)) {
      throw new Error("source-preview-browser: write paths");
    }

    phase = "dashboard-published";
    await call("Page.navigate", { url: origin + "/dashboard" });
    await waitFor("dashboard path", () => evaluate("location.pathname === '/dashboard'"));
    await chooseScope();
    await openPreview(publishedID, seeded.publishedAt);
    await assertChrome();
    const publishedReads = () => {
      try { assertSourceReads("published", publishedID); return true; } catch { return false; }
    };
    await waitFor("authoring reads", publishedReads);
    await delay(200);
    assertSourceReads("published", publishedID);
    const writesAtPreview = writes.length;
    await roundTripLanguage();
    await assertChrome();
    const publishedText = await detailsText();
    if (!publishedText.includes(handlerID) || !publishedText.includes(endpoint) || !publishedText.includes(queryName) || !publishedText.includes(queryValue) || !publishedText.includes("Default message handler") || !publishedText.includes(String(workspaceID)) || !publishedText.includes(String(configurationID)) || !publishedText.includes(String(publishedID)) || !publishedText.includes("Published")) {
      throw new Error("source-preview-browser: preview details");
    }
    if (writes.length !== writesAtPreview) throw new Error("source-preview-browser: write during preview");
    assertSourceReads("published", publishedID);
    assertQuiet("published");
    await failLeak();
    await delay(200);
    if (writes.some((entry) => entry.phase === "published")) throw new Error("source-preview-browser: duplicate copy");

    phase = "copy";
    await evaluate("document.getElementById('source-preview-copy').click()");
    await waitFor("copy post", () => writes.filter((entry) => entry.phase === "copy" && entry.method === "POST").length === 1);
    await assertCopy("copy", publishedID);
    await waitFor("draft url", () => evaluate("location.pathname === '/' && !new URLSearchParams(location.search).has('sourcePreview') && new URLSearchParams(location.search).has('versionId')"));
    await delay(200);
    await assertCopy("copy", publishedID);
    phase = "verify";
    const afterCopy = await getJSON(versionsPath);
    if (!Array.isArray(afterCopy) || afterCopy.length !== 3) throw new Error("source-preview-browser: duplicate copy");
    const firstDraft = afterCopy.find((version) => version.state === "Draft");
    if (!firstDraft || idOf(firstDraft) === publishedID || idOf(firstDraft) === archivedID) throw new Error("source-preview-browser: draft url");
    await assertCopyResponse("copy", firstDraft);
    await draftURL(firstDraft);
    const sourcePair = await getJSON(versionsPath + "/" + publishedID + "/message-handlers");
    const draftPair = await getJSON(versionsPath + "/" + idOf(firstDraft) + "/message-handlers");
    if (canon(sourcePair) !== canon(draftPair)) throw new Error("source-preview-browser: pair mismatch");
    const sourceCanon = canon(sourcePair);
    if (!sourceCanon.includes(endpoint) || sourceCanon.split(endpoint).length !== 2) throw new Error("source-preview-browser: pair mismatch");
    await failLeak();

    phase = "edit";
    await until("draft section", "document.getElementById('draft-section') && !document.getElementById('draft-section').disabled && document.getElementById('studio-editor-panel')?.hidden === false");
    await evaluate("(() => { const field = document.getElementById('draft-section'); field.value = 'message-handlers'; field.dispatchEvent(new Event('change', { bubbles: true })); return true; })()");
    await until("handlers section", "(() => { const fields = document.getElementById('message-handlers-fields'); const status = document.getElementById('message-handlers-status'); return !!(fields && !fields.hidden && status && /^(HTTP message handlers loaded\\.|No HTTP message handlers are configured\\.)$/.test(status.textContent.trim())); })()");
    const edited = await evaluate("(() => { const spans = [...document.querySelectorAll('#message-handlers-fields label')]; const span = spans.find((item) => item.textContent.trim() === 'HTTPS endpoint' || item.getAttribute('data-i18n') === 'HTTPS endpoint'); const input = span?.closest('label')?.querySelector('input') || span?.parentElement?.querySelector('input'); if (!input || input.value !== " + JSON.stringify(endpoint) + ") return false; input.value = " + JSON.stringify(editedEndpoint) + "; input.dispatchEvent(new Event('input', { bubbles: true })); return input.value === " + JSON.stringify(editedEndpoint) + "; })()");
    if (!edited) throw new Error("source-preview-browser: endpoint edit");
    const putsBefore = writes.filter((entry) => entry.method === "PUT").length;
    await evaluate("document.getElementById('submit-button').click()");
    await waitFor("saved", () => evaluate("/saved to the existing draft/i.test(document.getElementById('flow-status')?.textContent || '')"), 20000);
    if (writes.filter((entry) => entry.method === "PUT").length !== putsBefore + 1) throw new Error("source-preview-browser: save put");
    phase = "verify";
    const editedPair = await getJSON(versionsPath + "/" + idOf(firstDraft) + "/message-handlers");
    const sourceAgain = await getJSON(versionsPath + "/" + publishedID + "/message-handlers");
    if (canon(editedPair) !== sourceCanon.split(endpoint).join(editedEndpoint)) throw new Error("source-preview-browser: pair mismatch");
    if (canon(sourceAgain) !== sourceCanon) throw new Error("source-preview-browser: source changed");
    await draftURL(firstDraft);
    await failLeak();

    phase = "dashboard-archived";
    await call("Page.navigate", { url: origin + "/dashboard" });
    await waitFor("dashboard path", () => evaluate("location.pathname === '/dashboard'"));
    await chooseScope();
    await openPreview(archivedID, seeded.archivedAt);
    await assertChrome();
    const archivedReads = () => {
      try { assertSourceReads("archived", archivedID); return true; } catch { return false; }
    };
    await waitFor("authoring reads", archivedReads);
    await delay(200);
    assertSourceReads("archived", archivedID);
    const writesAtArchive = writes.length;
    await roundTripLanguage();
    await assertChrome();
    const archivedText = await detailsText();
    if (!archivedText.includes("No HTTP message handlers are configured.") || !archivedText.includes("No message routing is configured.") || !archivedText.includes("Archived") || !archivedText.includes(String(archivedID)) || archivedText.includes(handlerID) || archivedText.includes(endpoint) || archivedText.includes(queryValue) || archivedText.includes(editedEndpoint)) {
      throw new Error("source-preview-browser: archived absence");
    }
    if (writes.length !== writesAtArchive) throw new Error("source-preview-browser: write during preview");
    assertSourceReads("archived", archivedID);
    assertQuiet("archived");
    await delay(200);
    if (writes.some((entry) => entry.phase === "archived")) throw new Error("source-preview-browser: duplicate copy");

    phase = "copy-archived";
    await evaluate("document.getElementById('source-preview-copy').click()");
    await waitFor("copy post", () => writes.filter((entry) => entry.phase === "copy-archived" && entry.method === "POST").length === 1);
    await assertCopy("copy-archived", archivedID);
    await waitFor("draft url", () => evaluate("location.pathname === '/' && !new URLSearchParams(location.search).has('sourcePreview')"));
    await delay(200);
    await assertCopy("copy-archived", archivedID);
    phase = "verify";
    const afterArchiveCopy = await getJSON(versionsPath);
    if (!Array.isArray(afterArchiveCopy) || afterArchiveCopy.length !== 4) throw new Error("source-preview-browser: duplicate copy");
    const emptyDraft = afterArchiveCopy.find((version) => version.state === "Draft" && idOf(version) !== idOf(firstDraft));
    const stillEdited = afterArchiveCopy.find((version) => idOf(version) === idOf(firstDraft));
    const archivedVersion = afterArchiveCopy.find((version) => idOf(version) === archivedID);
    const publishedVersion = afterArchiveCopy.find((version) => idOf(version) === publishedID);
    if (!emptyDraft || !stillEdited || stillEdited.state !== "Draft" || !archivedVersion || archivedVersion.state !== "Archived" || archivedVersion.createdAt !== seeded.archivedAt || !publishedVersion || publishedVersion.state !== "Published" || publishedVersion.createdAt !== seeded.publishedAt) {
      throw new Error("source-preview-browser: source changed");
    }
    await assertCopyResponse("copy-archived", emptyDraft);
    await draftURL(emptyDraft);
    const archivedPair = await getJSON(versionsPath + "/" + archivedID + "/message-handlers");
    const emptyDraftPair = await getJSON(versionsPath + "/" + idOf(emptyDraft) + "/message-handlers");
    const emptyCanon = canon(archivedPair);
    if (emptyCanon !== canon(emptyDraftPair) || emptyCanon.includes(handlerID) || emptyCanon.includes(endpoint) || emptyCanon.includes(queryValue) || emptyCanon.includes(editedEndpoint)) {
      throw new Error("source-preview-browser: pair mismatch");
    }
    const publishedFinal = await getJSON(versionsPath + "/" + publishedID + "/message-handlers");
    const editedFinal = await getJSON(versionsPath + "/" + idOf(firstDraft) + "/message-handlers");
    if (canon(publishedFinal) !== sourceCanon || canon(editedFinal) !== sourceCanon.split(endpoint).join(editedEndpoint)) {
      throw new Error("source-preview-browser: source changed");
    }
    await failLeak();
    const copyPosts = writes.filter((entry) => entry.method === "POST" && (entry.phase === "copy" || entry.phase === "copy-archived")).length;
    const publishPosts = writes.filter((entry) => entry.method === "POST" && entry.path.endsWith("/publish")).length;
    const puts = writes.filter((entry) => entry.method === "PUT").length;
    if (writes.length !== 11 || puts !== 2 || copyPosts !== 2 || publishPosts !== 2 || external.length !== 0) throw new Error("source-preview-browser: summary");
    if (writes.some((entry) => entry.phase !== "setup" && entry.method === "POST" && !entry.path.endsWith("/versions"))) throw new Error("source-preview-browser: write paths");
    if (writes.some((entry) => entry.method === "PUT" && entry.path !== versionsPath + "/" + publishedID + "/message-handlers" && entry.path !== versionsPath + "/" + idOf(firstDraft) + "/message-handlers")) {
      throw new Error("source-preview-browser: save put");
    }
    writeFileSync(path.join(dir, "summary.json"), JSON.stringify({ ok: true, puts, copyPosts, publishPosts, external: external.length, cleared: true }));
    console.log("source-preview-browser: ok");
  } finally {
    if (closeBrowser) await Promise.race([closeBrowser().catch(() => {}), delay(2000)]);
    if (socket) socket.close();
    if (child.exitCode === null && child.signalCode === null) child.kill();
    await Promise.race([exited, delay(3000)]);
    clearTimeout(watchdog);
  }
}

main().catch((error) => {
  const message = String(error && error.message || error);
  if (password && message.includes(password)) console.error("source-preview-browser: failed");
  else console.error(message.startsWith("source-preview-browser:") ? message : "source-preview-browser: " + message);
  process.exitCode = 1;
});
