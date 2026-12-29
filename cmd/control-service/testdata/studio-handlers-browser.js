"use strict";

const { spawn } = require("node:child_process");
const { existsSync, readFileSync, writeFileSync } = require("node:fs");
const path = require("node:path");

const [browser, origin, dir] = process.argv.slice(2);
const handlerID = "SyntheticHook";
const endpoint = "https://synthetic.example.test:443/hook";
const unsavedEndpoint = "https://synthetic.example.test:443/unsaved";
const queryName = "hookQuery";
const queryValue = "synthetic-query-literal";
const password = process.env.UWP_TEST_OPERATOR_PASSWORD || "";

const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function waitFor(label, check, duration = 15000) {
  const end = Date.now() + duration;
  do {
    const result = await check();
    if (result) return result;
    await delay(50);
  } while (Date.now() < end);
  throw new Error("handlers-browser: timed out: " + label);
}

async function main() {
  if (!browser || !origin || !dir) throw new Error("handlers-browser: missing arguments");
  if (!password) throw new Error("handlers-browser: missing operator password env");
  const profile = path.join(dir, "profile");
  const child = spawn(browser, [
    "--headless=new", "--disable-gpu", "--no-first-run", "--no-default-browser-check",
    "--disable-background-networking", "--disable-sync", "--no-pings", "--disable-component-update",
    "--no-proxy-server", "--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE localhost, EXCLUDE 127.0.0.1",
    "--lang=en", "--disable-breakpad", "--disable-crash-reporter", ...(process.platform === "win32" ? ["--disable-crashpad-for-testing"] : []),
    "--window-size=1280,920", "--remote-debugging-port=0", "--user-data-dir=" + profile, "about:blank",
  ], { stdio: "ignore" });
  const watchdog = setTimeout(() => { if (child.exitCode === null && child.signalCode === null) child.kill(); console.error("handlers-browser: browser watchdog timeout"); process.exit(1); }, 95000);
  child.on("error", (error) => { console.error("handlers-browser: " + error.message); process.exitCode = 1; });
  const exited = new Promise((resolve) => child.once("exit", resolve));
  let socket;
  let closeBrowser;
  const writes = [];
  const external = [];
  const seen = new Set();
  let phase = "before";
  let putURL = "";
  let urlLeak = false;
  try {
    const active = path.join(profile, "DevToolsActivePort");
    await waitFor("Chromium DevTools", () => existsSync(active));
    const debuggingPort = readFileSync(active, "utf8").split("\n")[0];
    const targets = await (await fetch("http://127.0.0.1:" + debuggingPort + "/json/list")).json();
    const page = targets.find((target) => target.type === "page");
    if (!page) throw new Error("handlers-browser: no page target");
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
      if (result.method !== "Network.requestWillBeSent") return;
      const request = result.params?.request;
      if (!request) return;
      if (seen.has(result.params.requestId)) return;
      seen.add(result.params.requestId);
      let parsed;
      try { parsed = new URL(request.url); } catch { return; }
      if (parsed.origin !== origin && (parsed.protocol === "http:" || parsed.protocol === "https:")) external.push(parsed.pathname);
      if (parsed.href.includes(queryValue)) urlLeak = true;
      const method = request.method;
      if (method === "POST" || method === "PUT" || method === "PATCH" || method === "DELETE") {
        writes.push({ method, path: parsed.pathname, phase, query: parsed.search });
        if (method === "PUT") putURL = parsed.origin + parsed.pathname + parsed.search;
      }
    });
    const call = (method, params) => new Promise((resolve, reject) => {
      const id = ++sequence;
      const timer = setTimeout(() => { pending.delete(id); reject(new Error("handlers-browser: no response: " + method)); }, 15000);
      pending.set(id, (reply) => {
        clearTimeout(timer);
        pending.delete(id);
        if (reply.error) reject(new Error("handlers-browser: " + reply.error.message));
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
      if (result.exceptionDetails) {
        throw new Error("handlers-browser: " + (result.exceptionDetails.exception?.description || result.exceptionDetails.text || "evaluation failed"));
      }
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
    const assertTraffic = (puts) => {
      const putCount = writes.filter((entry) => entry.method === "PUT").length;
      if (putCount !== puts) throw new Error("handlers-browser: put count " + putCount);
      if (writes.some((entry) => entry.method !== "POST" && entry.method !== "PUT")) throw new Error("handlers-browser: unexpected write method");
      if (writes.some((entry) => entry.phase === "before" && entry.method !== "POST")) throw new Error("handlers-browser: non-post before handlers");
      if (writes.some((entry) => entry.phase === "handlers" && entry.method !== "PUT")) throw new Error("handlers-browser: non-put in handlers");
      if (writes.some((entry) => entry.query || /\/runtime\/|\/publish/.test(entry.path))) throw new Error("handlers-browser: unexpected write query, runtime or publish");
      const posts = writes.filter((entry) => entry.method === "POST").map((entry) => entry.path);
      if (posts.length !== 4 || posts[0] !== "/login" || posts[1] !== "/api/v1/workspaces" ||
          !/^\/api\/v1\/workspaces\/[1-9]\d*\/configurations$/.test(posts[2]) ||
          !/^\/api\/v1\/workspaces\/[1-9]\d*\/configurations\/[1-9]\d*\/versions$/.test(posts[3]) ||
          !posts[3].startsWith(posts[2] + "/")) throw new Error("handlers-browser: unexpected create/login writes");
      const putPaths = writes.filter((entry) => entry.method === "PUT").map((entry) => entry.path);
      if (putPaths.some((value) => !value.startsWith(posts[3] + "/") ||
          !/^\/api\/v1\/workspaces\/[1-9]\d*\/configurations\/[1-9]\d*\/versions\/[1-9]\d*\/message-handlers$/.test(value) ||
          value !== putPaths[0])) throw new Error("handlers-browser: write not exact Draft handler route");
      if (external.length) throw new Error("handlers-browser: external request");
      if (urlLeak) throw new Error("handlers-browser: query in url");
    };
    const storageClean = () => evaluate("(() => { const needle = " + JSON.stringify(queryValue) + "; const dump = (store) => { const values = []; for (let i = 0; i < store.length; i += 1) { const key = store.key(i); values.push(key, store.getItem(key)); } return values.join('\\n'); }; return !dump(localStorage).includes(needle) && !dump(sessionStorage).includes(needle) && !location.href.includes(needle) && !document.cookie.includes(needle); })()");
    const readStored = async () => {
      if (!putURL) throw new Error("handlers-browser: missing handlers path");
      const payload = await evaluate("(async () => { const response = await fetch(" + JSON.stringify(putURL) + ", { headers: { accept: 'application/json' }, credentials: 'same-origin' }); const text = await response.text(); return { status: response.status, text }; })()");
      if (!payload || payload.status !== 200) throw new Error("handlers-browser: stored draft get failed");
      let data;
      try { data = JSON.parse(payload.text); } catch { throw new Error("handlers-browser: stored draft is not json"); }
      const versionMatch = putURL.match(/^(.*\/versions)\/([1-9]\d*)\/message-handlers$/);
      if (!versionMatch) throw new Error("handlers-browser: version path mismatch");
      const versionURL = versionMatch[1];
      const version = await evaluate("(async () => { const url = " + JSON.stringify(versionURL) + "; const response = await fetch(url,{headers:{accept:'application/json'},credentials:'same-origin'}); return {status:response.status,data:await response.json()}; })()");
      if (!version || version.status !== 200 || !Array.isArray(version.data) || version.data.length !== 1 || String(version.data[0].id) !== versionMatch[2] || version.data[0].state !== "Draft") throw new Error("handlers-browser: scoped version is not the sole Draft");
      return data;
    };
    const pairFrom = (data, id) => {
      let best = null;
      const visit = (node) => {
        if (!node || typeof node !== "object") return;
        if (Array.isArray(node)) { node.forEach(visit); return; }
        if (Array.isArray(node.handlers)) {
          if (!id || node.handlers.some((item) => item && item.id === id) || node.handlers.length === 0) best = node;
        }
        for (const value of Object.values(node)) visit(value);
      };
      visit(data);
      if (!best) throw new Error("handlers-browser: stored pair missing");
      return best;
    };
    let seenState;
    const noteState = (data, pair) => {
      for (const value of [data?.state, pair?.state]) {
        if (typeof value !== "string") continue;
        if (seenState === undefined) seenState = value;
        else if (seenState !== value) throw new Error("handlers-browser: draft state changed");
      }
    };
    const assertStored = (data, expect) => {
      const pair = pairFrom(data, expect.none ? "" : expect.id);
      noteState(data, pair);
      const handlers = pair.handlers || [];
      const ref = pair.routing ? pair.routing.defaultHandlerRef : undefined;
      if (expect.none) {
        if (handlers.length) throw new Error("handlers-browser: stored handlers remain");
        if (ref && ref !== "legacy") throw new Error("handlers-browser: stored default is not legacy");
        return;
      }
      const handler = handlers.find((item) => item.id === expect.id);
      const http = handler?.httpRequestReply;
      if (!http || http.url !== expect.url || http.method !== expect.method) throw new Error("handlers-browser: stored handler mismatch");
      const query = Array.isArray(http.query) ? http.query : [];
      if (expect.query) {
        if (query.length !== 1 || query[0].name !== expect.query.name || query[0].value !== expect.query.value) throw new Error("handlers-browser: stored query mismatch");
      } else if (query.length) throw new Error("handlers-browser: stored query remains");
      if (expect.method === "POST") {
        if (!http.contentType) throw new Error("handlers-browser: stored content type missing");
      } else if (http.contentType) throw new Error("handlers-browser: stored content type remains");
      if (expect.defaultRef && ref !== expect.defaultRef) throw new Error("handlers-browser: stored default mismatch");
    };
    const statusHas = (pattern) => evaluate("(" + pattern + ").test(document.getElementById('flow-status')?.textContent || '')");
    const clickReload = async () => {
      const clicked = await evaluate("(() => { const known = document.getElementById('reload-draft') || document.getElementById('reload-draft-button'); const button = known || [...document.querySelectorAll('button')].find((item) => (item.getAttribute('data-i18n') || item.textContent || '').includes('Reload Draft')); if (!button || button.disabled) return false; button.click(); return true; })()");
      if (!clicked) throw new Error("handlers-browser: reload control missing");
    };
    const openHandlers = async () => {
      await until("draft section", enabled("draft-section"));
      await fill("draft-section", "message-handlers", "change");
      await until("handlers section", "(() => { const fields = document.getElementById('message-handlers-fields'); const status = document.getElementById('message-handlers-status'); return !!(fields && !fields.hidden && status && /^(HTTP message handlers loaded\\.|No HTTP message handlers are configured\\.)$/.test(status.textContent.trim())); })()");
    };
    const labels = () => evaluate("JSON.stringify({ heading: document.getElementById('message-handlers-heading')?.textContent?.trim() || '', add: document.querySelector('[data-handler-add=\"add\"]')?.textContent?.trim() || '' })");
    const switchLanguage = async (code) => {
      const ok = await evaluate("(() => { const button = document.getElementById('control-language'); const label = document.getElementById('control-language-code'); if (!button || !label) return false; if (label.textContent.trim().toLowerCase() !== " + JSON.stringify(code) + ") button.click(); return true; })()");
      if (!ok) throw new Error("handlers-browser: language control missing");
    };
    const roundTripLanguage = async () => {
      const english = await labels();
      await switchLanguage("ru");
      await waitFor("Russian labels", async () => {
        const next = await labels();
        return next && next !== english ? next : null;
      });
      await switchLanguage("en");
      await waitFor("English labels", async () => (await labels()) === english);
    };
    const setDefault = async (value) => {
      const ok = await evaluate("(() => { const select = document.querySelector('[data-binding-select=\"default\"]'); if (!select) return false; select.value = " + JSON.stringify(value) + "; select.dispatchEvent(new Event('change', { bubbles: true })); return document.querySelector('[data-binding-select=\"default\"]')?.value === " + JSON.stringify(value) + "; })()");
      if (!ok) throw new Error("handlers-browser: default binding failed");
    };
    const setMethod = async (value) => evaluate("(() => { const select = document.querySelector('[data-handler-method]'); if (!select) return ''; select.value = " + JSON.stringify(value) + "; select.dispatchEvent(new Event('change', { bubbles: true })); return document.querySelector('[data-handler-method]')?.value || ''; })()");
    const chooseContentType = async () => {
      const value = await evaluate("(() => { const spans = [...document.querySelectorAll('#message-handlers-fields label')]; const span = spans.find((item) => item.textContent.trim() === 'HTTP Content-Type' || item.getAttribute('data-i18n') === 'HTTP Content-Type'); const scope = span?.closest('label')?.parentElement || span?.parentElement; const select = scope?.querySelector('select'); if (!select) return ''; const option = [...select.options].find((item) => item.value); if (!option) return ''; select.value = option.value; select.dispatchEvent(new Event('change', { bubbles: true })); return select.value; })()");
      if (!value) throw new Error("handlers-browser: content type missing");
      return value;
    };
    const clearContentType = async () => {
      const ok = await evaluate("(() => { const spans = [...document.querySelectorAll('#message-handlers-fields label')]; const span = spans.find((item) => item.textContent.trim() === 'HTTP Content-Type' || item.getAttribute('data-i18n') === 'HTTP Content-Type'); const scope = span?.closest('label')?.parentElement || span?.parentElement; const select = scope?.querySelector('select'); if (!select) return false; select.value = ''; select.dispatchEvent(new Event('change', { bubbles: true })); return select.value === ''; })()");
      if (!ok) throw new Error("handlers-browser: content type clear failed");
    };
    const captionValues = (caption) => evaluate("(() => { const caption = " + JSON.stringify(caption) + "; return [...document.querySelectorAll('#message-handlers-fields label')].filter((item) => item.textContent.trim() === caption || item.getAttribute('data-i18n') === caption).map((item) => { const label = item.closest('label'); const input = label?.querySelector('input, select') || label?.parentElement?.querySelector('input, select'); return input ? input.value : ''; }); })()");
    const saveOnce = async (expect) => {
      const before = writes.filter((entry) => entry.method === "PUT").length;
      await click("submit-button");
      await waitFor("saved", () => statusHas("/saved to the existing draft/i"), 20000);
      const needsReload = await evaluate("document.getElementById('publish-draft')?.disabled === true");
      if (!needsReload) throw new Error("handlers-browser: publish stayed available after save");
      if (writes.filter((entry) => entry.method === "PUT").length !== before + 1) throw new Error("handlers-browser: save did not record one put");
      assertTraffic(before + 1);
      assertStored(await readStored(), expect);
      if (!(await storageClean())) throw new Error("handlers-browser: query in storage");
    };
    const reloadHandlers = async (discard = false) => {
      await clickReload();
      if (discard) { await until("discard confirmation", "document.getElementById('studio-confirmation')?.open === true"); await click("confirmation-accept"); }
      await waitFor("reload settled", () => evaluate("(() => { const button = document.getElementById('reload-draft') || document.getElementById('reload-draft-button') || [...document.querySelectorAll('button')].find((item) => (item.getAttribute('data-i18n') || item.textContent || '').includes('Reload Draft')); return !!(button && !button.disabled && document.getElementById('draft-section') && !document.getElementById('draft-section').disabled); })()"), 20000);
      await openHandlers();
    };

    await call("Network.enable");
    await call("Network.setBlockedURLs", {urls: ["https://*/*", "http://synthetic.example.test/*"]});
    const nav = await call("Page.navigate", { url: origin + "/login" });
    if (nav.errorText) throw new Error("handlers-browser: login navigation failed: " + nav.errorText);
    try { await until("Login", visible("operator-password")); } catch (error) { const state = await evaluate("({origin:location.origin,path:location.pathname,title:document.title,ready:document.readyState})"); throw new Error("handlers-browser: login not visible: " + JSON.stringify(state)); }
    try {
      await fill("operator-password", password);
      await evaluate('document.querySelector("form").requestSubmit()');
    } catch {
      throw new Error("handlers-browser: login failed");
    }
    await until("Authenticated Dashboard", visible("workspace"));
    await call("Page.navigate", { url: origin + "/" });
    await until("Authenticated Studio", enabled("create-draft-only"));
    await fill("workspace-name", "Browser Handlers");
    await fill("configuration-name", "Browser Handlers Draft");
    await click("create-draft-only");
    await click("open-created-draft");
    await until("Draft editor", enabled("listener-port"));
    await until("initial clean Draft publish available", enabled("publish-draft"));
    const publishWasEnabled = true;
    await until("Section control", enabled("draft-section"));
    await waitFor("create settled", async () => {
      const mark = writes.length;
      await delay(200);
      return writes.length === mark;
    });
    if (writes.filter((entry) => entry.phase === "before" && entry.method === "POST" && !/\/login$/.test(entry.path)).length !== 3) {
      throw new Error("handlers-browser: missing create post");
    }
    phase = "handlers";
    await openHandlers();
    assertTraffic(0);
    await roundTripLanguage();
    assertTraffic(0);

    await fill("draft-section", "message-handlers", "change");
    await evaluate("(() => { const input = document.querySelector('[data-handler-add=\"id\"]'); input.value = " + JSON.stringify(handlerID) + "; input.dispatchEvent(new Event('input', { bubbles: true })); const url = document.querySelector('[data-handler-add=\"url\"]'); url.value = " + JSON.stringify(endpoint) + "; url.dispatchEvent(new Event('input', { bubbles: true })); const method = document.querySelector('[data-handler-add=\"method\"]'); method.value = 'GET'; method.dispatchEvent(new Event('change', { bubbles: true })); document.querySelector('[data-handler-add=\"add\"]').click(); return true; })()");
    await until("handler added", "document.querySelector('[data-handler-method]')?.value === 'GET'");
    await evaluate("(() => { const name = document.querySelector('[data-query-add=\"name\"]'); const value = document.querySelector('[data-query-add=\"value\"]'); name.value = " + JSON.stringify(queryName) + "; value.value = " + JSON.stringify(queryValue) + "; name.dispatchEvent(new Event('input', { bubbles: true })); value.dispatchEvent(new Event('input', { bubbles: true })); document.querySelector('[data-query-add=\"add\"]').click(); return true; })()");
    await until("query added", "!!document.querySelector('[data-query-remove]')");
    await until("default option", "Array.from(document.querySelectorAll('[data-binding-select=\"default\"] option')).some(option => option.value === " + JSON.stringify(handlerID) + ")");
    await setDefault(handlerID);
    assertTraffic(0);
    await saveOnce({ id: handlerID, url: endpoint, method: "GET", query: { name: queryName, value: queryValue }, defaultRef: handlerID });
    const edited = await evaluate("(() => { const spans = [...document.querySelectorAll('#message-handlers-fields label')]; const span = spans.find((item) => item.textContent.trim() === 'HTTPS endpoint' || item.getAttribute('data-i18n') === 'HTTPS endpoint'); const input = span?.closest('label')?.querySelector('input') || span?.parentElement?.querySelector('input'); if (!input || input.value !== " + JSON.stringify(endpoint) + ") return false; input.value = " + JSON.stringify(unsavedEndpoint) + "; input.dispatchEvent(new Event('input', { bubbles: true })); return true; })()");
    if (!edited) throw new Error("handlers-browser: unsaved endpoint edit not applied");
    if (!(await captionValues("HTTPS endpoint")).includes(unsavedEndpoint)) throw new Error("handlers-browser: edit not visible");
    await delay(150);
    assertTraffic(1);
    assertStored(await readStored(), { id: handlerID, url: endpoint, method: "GET", query: {name:queryName,value:queryValue}, defaultRef:handlerID });
    await reloadHandlers(true);
    const urls = await captionValues("HTTPS endpoint");
    if (!urls.includes(endpoint) || urls.includes(unsavedEndpoint)) throw new Error("handlers-browser: reload did not restore handler");
    if ((await evaluate("document.querySelector('[data-handler-method]')?.value || ''")) !== "GET") throw new Error("handlers-browser: dom method is not get");
    const names = await captionValues("Fixed query name");
    const values = await captionValues("Fixed query value");
    if (!names.includes(queryName) || !values.includes(queryValue)) throw new Error("handlers-browser: dom query missing");
    if (publishWasEnabled && await evaluate("document.getElementById('publish-draft')?.disabled === true")) {
      throw new Error("handlers-browser: publish stayed blocked after reload");
    }
    await roundTripLanguage();
    if ((await evaluate("document.querySelector('[data-handler-method]')?.value || ''")) !== "GET") throw new Error("handlers-browser: language toggle changed method");
    if (!(await captionValues("Fixed query value")).includes(queryValue)) throw new Error("handlers-browser: language toggle changed query");

    await setMethod("POST");
    if ((await evaluate("document.querySelector('[data-handler-method]')?.value || ''")) !== "GET") throw new Error("handlers-browser: method changed while query remained");
    await waitFor("post blocked", () => statusHas("/Remove all query parameters before switching/i"));
    assertTraffic(1);
    await evaluate("document.querySelector('[data-query-remove]').click()");
    await until("query removed", "!document.querySelector('[data-query-remove]')");
    if ((await setMethod("POST")) !== "POST") throw new Error("handlers-browser: post switch failed");
    await chooseContentType();
    assertTraffic(1);
    await saveOnce({ id: handlerID, url: endpoint, method: "POST", defaultRef: handlerID });
    await reloadHandlers();
    if ((await evaluate("document.querySelector('[data-handler-method]')?.value || ''")) !== "POST") throw new Error("handlers-browser: dom method is not post");
    if (await evaluate("!!document.querySelector('[data-query-remove]')")) throw new Error("handlers-browser: dom query remains");
    if (!(await captionValues("HTTP Content-Type")).some(Boolean)) throw new Error("handlers-browser: dom content type missing");

    await setMethod("GET");
    if ((await evaluate("document.querySelector('[data-handler-method]')?.value || ''")) !== "POST") throw new Error("handlers-browser: method changed while content type remained");
    await waitFor("get blocked", () => statusHas("/Clear HTTP Content-Type before switching/i"));
    assertTraffic(2);
    await clearContentType();
    if ((await setMethod("GET")) !== "GET") throw new Error("handlers-browser: get switch failed");
    await until("query composer", "!!document.querySelector('[data-query-add=\"add\"]')");
    await evaluate("(() => { const name = document.querySelector('[data-query-add=\"name\"]'); const value = document.querySelector('[data-query-add=\"value\"]'); name.value = " + JSON.stringify(queryName) + "; value.value = " + JSON.stringify(queryValue) + "; document.querySelector('[data-query-add=\"add\"]').click(); return true; })()");
    await until("query restored", "!!document.querySelector('[data-query-remove]')");
    assertTraffic(2);
    await saveOnce({ id: handlerID, url: endpoint, method: "GET", query: { name: queryName, value: queryValue }, defaultRef: handlerID });
    await reloadHandlers();
    if ((await evaluate("document.querySelector('[data-handler-method]')?.value || ''")) !== "GET") throw new Error("handlers-browser: restored method mismatch");
    if (!(await captionValues("Fixed query value")).includes(queryValue)) throw new Error("handlers-browser: restored query mismatch");

    await evaluate("document.querySelector('[data-handler-delete]')?.click()");
    await waitFor("delete blocked", () => statusHas("/before deleting this handler/i"));
    if (!(await evaluate("!!document.querySelector('[data-handler-delete]')"))) throw new Error("handlers-browser: bound handler disappeared");
    assertTraffic(3);
    await setDefault("legacy");
    await evaluate("document.querySelector('[data-handler-delete]')?.click()");
    await until("handler deleted", "!document.querySelector('[data-handler-delete]') && !document.querySelector('[data-handler-method]')");
    assertTraffic(3);
    await saveOnce({ none: true });
    await reloadHandlers();
    const empty = await evaluate("(() => { const status = document.getElementById('message-handlers-status')?.textContent || ''; return status.includes('No HTTP message handlers') && !document.querySelector('[data-handler-delete]') && !document.querySelector('[data-handler-method]'); })()");
    if (!empty) throw new Error("handlers-browser: handlers remain visible");
    assertTraffic(4);
    if (!(await storageClean())) throw new Error("handlers-browser: query in storage");
    const createPosts = writes.filter((entry) => entry.phase === "before" && entry.method === "POST" && !/\/login$/.test(entry.path)).length;
    writeFileSync(path.join(dir, "summary.json"), JSON.stringify({ ok: true, puts: 4, createPosts, external: external.length, cleared: true }));
    console.log("handlers-browser: ok");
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
  if (password && message.includes(password)) console.error("handlers-browser: failed");
  else console.error(message.startsWith("handlers-browser:") ? message : "handlers-browser: " + message);
  process.exitCode = 1;
});
