"use strict";

const { spawn } = require("node:child_process");
const { existsSync, readFileSync, writeFileSync } = require("node:fs");
const path = require("node:path");
const [browser, origin, port, dir] = process.argv.slice(2);

const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
async function waitFor(label, check, duration = 10000) {
  const end = Date.now() + duration;
  do {
    const result = await check();
    if (result) return result;
    await delay(50);
  } while (Date.now() < end);
  throw new Error("Timed out: " + label);
}

async function main() {
  const profile = path.join(dir, "profile");
  const child = spawn(browser, ["--headless=new", "--disable-gpu", "--no-first-run",
    "--no-default-browser-check", "--disable-background-networking", "--lang=en",
    "--disable-breakpad", "--disable-crash-reporter", "--disable-crashpad-for-testing", "--window-size=1280,920", "--remote-debugging-port=0", "--user-data-dir=" + profile, "about:blank"],
    { stdio: "ignore" });
  child.on("error", (error) => { console.error(error.message); process.exitCode = 1; });
  const exited = new Promise((resolve) => child.once("exit", resolve));
  let socket, closeBrowser;
  try {
    const active = path.join(profile, "DevToolsActivePort");
    await waitFor("Chromium DevTools", () => existsSync(active));
    const debuggingPort = readFileSync(active, "utf8").split("\n")[0];
    const targets = await (await fetch("http://127.0.0.1:" + debuggingPort + "/json/list")).json();
    socket = new WebSocket(targets.find((target) => target.type === "page").webSocketDebuggerUrl);
    await new Promise((resolve, reject) => {
      socket.addEventListener("open", resolve, { once: true });
      socket.addEventListener("error", reject, { once: true });
    });
    let sequence = 0;
    const pending = new Map();
    socket.addEventListener("message", ({ data }) => {
      const result = JSON.parse(data);
      pending.get(result.id)?.(result);
    });
    const call = (method, params) => new Promise((resolve, reject) => {
      const id = ++sequence;
      const timer = setTimeout(() => { pending.delete(id); reject(new Error("No response: " + method)); }, 5000);
      pending.set(id, (reply) => {
        clearTimeout(timer);
        pending.delete(id);
        if (reply.error) reject(new Error(reply.error.message));
        else resolve(reply.result);
      });
      socket.send(JSON.stringify({ id, method, params }));
    });
    closeBrowser = () => call("Browser.close");
    const evaluate = async (expression) => {
      let result;
      try {
        result = await call("Runtime.evaluate", { expression, returnByValue: true });
      } catch (error) {
        if (error.message.includes("context")) return false;
        throw error;
      }
      if (result.exceptionDetails) throw new Error(result.exceptionDetails.exception?.description || result.exceptionDetails.text);
      return result.result.value;
    };
    const field = (id) => "document.getElementById(" + JSON.stringify(id) + ")";
    const visible = (id) => "(" + field(id) + "?.getClientRects().length > 0)";
    const enabled = (id) => visible(id) + " && !" + field(id) + ".disabled";
    const until = (label, condition) => waitFor(label, () => evaluate(condition));
    const click = async (id) => {
      await until(id, enabled(id));
      await evaluate(field(id) + ".click()");
    };
    const fill = (id, value, type = "input") => evaluate("(() => { const input = " + field(id) +
      "; input.value = " + JSON.stringify(value) + "; input.dispatchEvent(new Event(" + JSON.stringify(type) + ", { bubbles: true })); })()");
    const save = async () => {
      await click("submit-button");
      await until("Draft saved", enabled("publish-draft"));
    };
    await call("Page.navigate", { url: origin + "/login" });
    await until("Login", visible("operator-password"));
    await fill("operator-password", process.env.UWP_TEST_OPERATOR_PASSWORD);
    await evaluate('document.querySelector("form").requestSubmit()');
    await until("Authenticated Dashboard", visible("workspace"));
    await call("Page.navigate", { url: origin + "/" });
    await until("Authenticated Studio", enabled("create-draft-only"));
    await fill("workspace-name", "Browser WSS");
    await fill("configuration-name", "Browser Echo");
    await click("create-draft-only");
    await click("open-created-draft");
    await until("Draft editor", enabled("listener-port"));
    await fill("listener-port", port);
    await save();
    await fill("draft-section", "tls", "change");
    await fill("certificate-ref", "tls-cert");
    await fill("private-key-ref", "tls-key");
    await save();
    await fill("draft-section", "api-key", "change");
    await fill("api-key-ref", "client-key");
    await save();
    await click("publish-draft");
    await click("confirmation-accept");
    await until("Published", field("flow-status") + '?.textContent.includes("version published")');
    await call("Page.navigate", { url: origin + "/dashboard" });
    const selectLabel = async (id, label) => {
      const value = await until(label, "Array.from(" + field(id) + "?.options || []).find(o => o.textContent.includes(" +
        JSON.stringify(label) + "))?.value");
      await fill(id, value, "change");
    };
    await selectLabel("workspace", "Browser WSS");
    await selectLabel("configuration", "Browser Echo");
    await click("runtime-start");
    await until("Runtime confirmed running", field("runtime-facts") + '?.textContent.includes("127.0.0.1:' + port + '")');
    writeFileSync(path.join(dir, "running"), "");
    await waitFor("external WSS Echo", () => existsSync(path.join(dir, "echoed")));
    await click("runtime-stop");
    await until("Runtime confirmed stopped", enabled("runtime-start") + " && " +
      field("runtime-facts") + '?.textContent.includes("stopped")');
    console.log("Browser Login → Workspace → Configuration → Draft → Publish → Start → external WSS text/binary Echo → Stop passed.");
  } finally {
    if (closeBrowser) await Promise.race([closeBrowser().catch(() => {}), delay(1000)]);
    if (socket) socket.close();
    await Promise.race([exited, delay(1500)]);
    if (child.exitCode === null) child.kill();
    await Promise.race([exited, delay(1000)]);
  }
}

main().catch((error) => { console.error(error.message); process.exitCode = 1; });
