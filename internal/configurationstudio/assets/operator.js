"use strict";

const UWPOperator = (() => {
  const request = window.fetch.bind(window);
  const channel = "BroadcastChannel" in window ? new BroadcastChannel("uwp-operator") : null;
  const logoutKey = "uwp-operator-logout";
  function lastLogout() {
    try { return window.localStorage.getItem(logoutKey); } catch (_) { return null; }
  }
  const initialLogout = lastLogout();
  const dialog = document.getElementById("operator-sign-in");
  const resume = document.getElementById("operator-resume");
  const status = document.getElementById("operator-session-status");
  let csrf = "", suspended = false, verification, refreshPage, generation = 0;

  function expired() {
    generation++;
    csrf = "";
    suspended = true;
    if (!dialog.open) dialog.showModal();
  }

  function clearAndLeave() {
    document.body.replaceChildren();
    window.location.replace("/login");
  }

  async function check() {
    if (!verification) {
      verification = (async () => {
        const response = await request("/api/v1/operator/session", {
          credentials: "same-origin", cache: "no-store", redirect: "error", signal: AbortSignal.timeout(10000),
        });
        if (response.status === 401) {
          expired();
          return false;
        }
        if (!response.ok) return false;
        const session = await response.json();
        if (!/^[A-Za-z0-9_-]{43}$/.test(session.csrf || "")) return false;
        csrf = session.csrf;
        return true;
      })().finally(() => { verification = undefined; });
    }
    return verification;
  }

  async function send(url, options = {}) {
    const target = new URL(url, window.location.origin);
    if (target.origin !== window.location.origin) throw new Error("Untrusted Control API origin");
    const method = (options.method || "GET").toUpperCase();
    const mutating = method !== "GET" && method !== "HEAD";
    if (mutating) {
      if (suspended || (!(csrf && !verification) && !await check()) || suspended) {
        expired();
        return new Response(null, { status: 401 });
      }
      const headers = new Headers(options.headers);
      headers.set("X-UWP-CSRF", csrf);
      options = { ...options, headers };
    }
    const result = await request(url, options);
    if (result.status === 401) expired();
    if (mutating && result.status === 403) {
      const body = await result.clone().json().catch(() => null);
      if (body?.error?.code === "operator_access_denied") expired();
    }
    return result;
  }

  dialog.addEventListener("cancel", event => event.preventDefault());
  resume.addEventListener("click", async () => {
    resume.disabled = true;
    try {
      if (!await check()) throw new Error("Sign-in required");
      const authenticatedGeneration = generation;
      if (refreshPage) await refreshPage();
      if (authenticatedGeneration !== generation || !csrf) throw new Error("Session changed during refresh");
      suspended = false;
      dialog.close();
    } catch (_) {
      ControlLanguage.show(status, "Sign in, then check the session again.");
    } finally {
      resume.disabled = false;
    }
  });
  document.getElementById("operator-logout").addEventListener("click", async () => {
    try {
      const result = await send("/logout", { method: "POST", credentials: "same-origin", redirect: "error" });
      if (result.status === 204 || result.status === 401) {
        if (result.status === 204) {
          try { window.localStorage.setItem(logoutKey, crypto.randomUUID()); } catch (_) {}
          channel?.postMessage("logout");
        }
        clearAndLeave();
        return;
      }
    } catch (_) {}
    ControlLanguage.show(document.getElementById("operator-logout-status"), "Sign-out could not be confirmed.");
  });
  channel?.addEventListener("message", event => {
    if (event.data === "logout") clearAndLeave();
  });
  window.addEventListener("storage", event => {
    if (event.key === logoutKey && event.newValue !== initialLogout) clearAndLeave();
  });
  window.addEventListener("pageshow", async event => {
    if (!event.persisted) return;
    if (lastLogout() !== initialLogout) {
      clearAndLeave();
      return;
    }
    csrf = "";
    try {
      if (!await check()) expired();
    } catch (_) { expired(); }
  });
  return { send, onResume: handler => { refreshPage = handler; } };
})();
