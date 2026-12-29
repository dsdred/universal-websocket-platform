"use strict";
const UWPSourcePreview = (() => {
  const deadlineMs = 15000;
  const show = ControlLanguage.show;
  const message = ControlLanguage.message;
  const loadFailure = "Could not load the source preview. Return to Dashboard and inspect existing Drafts.";
  const copyFailure = "Could not copy this source. Return to Dashboard and inspect existing Drafts. No new Draft was confirmed.";
  const copySuccess = "Draft created from this source. It has not been published.";

  function observe(promise) {
    const guarded = promise.then((value) => value, (error) => {
      throw error;
    });
    guarded.catch(() => {});
    return guarded;
  }

  function abortPromise(signal) {
    return new Promise((resolve, reject) => {
      const fail = () => {
        const error = new Error("Request aborted.");
        error.name = "AbortError";
        reject(error);
      };
      if (signal.aborted === true) {
        fail();
        return;
      }
      signal.addEventListener("abort", fail, { once: true });
    });
  }

  function element(tag) {
    return document.createElement(tag);
  }

  function own(value, key) {
    return Object.prototype.hasOwnProperty.call(value, key);
  }

  function appendLabel(parent, tag, label) {
    const node = element(tag);
    show(node, label);
    parent.appendChild(node);
    return node;
  }

  function raw(dl, label, value) {
    appendLabel(dl, "dt", label);
    const dd = element("dd");
    dd.textContent = value;
    dl.appendChild(dd);
  }

  function absent(dl, label) {
    appendLabel(dl, "dt", label);
    appendLabel(dl, "dd", "Not configured");
  }

  function choice(dl, label, key) {
    appendLabel(dl, "dt", label);
    appendLabel(dl, "dd", key);
  }

  function clear(node) {
    while (node.firstChild) node.removeChild(node.firstChild);
  }

  function renderQueries(section, query) {
    if (!Array.isArray(query) || query.length === 0) {
      appendLabel(section, "p", "No fixed query parameters are configured.");
      return;
    }
    appendLabel(section, "p", "Fixed HTTP query parameter");
    const table = element("table");
    const head = element("thead");
    const headRow = element("tr");
    appendLabel(headRow, "th", "Fixed query name");
    appendLabel(headRow, "th", "Fixed query value");
    head.appendChild(headRow);
    const body = element("tbody");
    for (let index = 0; index < query.length; index += 1) {
      const item = query[index];
      const row = element("tr");
      const name = element("td");
      name.textContent = item.name;
      const value = element("td");
      value.textContent = item.value;
      row.appendChild(name);
      row.appendChild(value);
      body.appendChild(row);
    }
    table.appendChild(head);
    table.appendChild(body);
    section.appendChild(table);
  }

  function renderMatchers(dl, matchers) {
    if (matchers === null || matchers.length === 0) {
      absent(dl, "Route matchers");
      return;
    }
    appendLabel(dl, "dt", "Route matchers");
    const dd = element("dd");
    const table = element("table");
    const head = element("thead");
    const headRow = element("tr");
    appendLabel(headRow, "th", "Matcher type");
    appendLabel(headRow, "th", "Matcher value");
    head.appendChild(headRow);
    const body = element("tbody");
    for (let index = 0; index < matchers.length; index += 1) {
      const matcher = matchers[index];
      const row = element("tr");
      const type = element("td");
      type.textContent = matcher.type;
      const value = element("td");
      value.textContent = matcher.value;
      row.appendChild(type);
      row.appendChild(value);
      body.appendChild(row);
    }
    table.appendChild(head);
    table.appendChild(body);
    dd.appendChild(table);
    dl.appendChild(dd);
  }

  function renderHandler(section, handler) {
    const block = element("section");
    const http = handler.httpRequestReply;
    const identity = element("dl");
    raw(identity, "HTTP handler ID", handler.id);
    raw(identity, "HTTP handler type", handler.type);
    raw(identity, "HTTP method", http.method);
    raw(identity, "HTTPS endpoint", http.url);
    block.appendChild(identity);
    if (http.method === "GET") renderQueries(block, own(http, "query") ? http.query : []);
    if (http.method === "POST") {
      const post = element("dl");
      if (own(http, "contentType")) raw(post, "HTTP Content-Type", http.contentType);
      else absent(post, "HTTP Content-Type");
      block.appendChild(post);
    }
    const meta = element("dl");
    if (own(http, "accept")) raw(meta, "HTTP Accept", http.accept);
    else absent(meta, "HTTP Accept");
    if (own(http, "timeoutMs")) raw(meta, "HTTP timeout (ms)", String(http.timeoutMs));
    else absent(meta, "HTTP timeout (ms)");
    if (own(http, "auth")) {
      raw(meta, "HTTP authorization mode", http.auth.mode);
      if (own(http.auth, "secretRef")) raw(meta, "HTTP authorization reference", http.auth.secretRef);
      else absent(meta, "HTTP authorization reference");
    } else {
      absent(meta, "HTTP authorization mode");
      absent(meta, "HTTP authorization reference");
    }
    block.appendChild(meta);
    section.appendChild(block);
  }

  function renderRouting(details, routing) {
    const section = element("section");
    appendLabel(section, "h2", "Message routing");
    if (routing === null) {
      appendLabel(section, "p", "No message routing is configured.");
      details.appendChild(section);
      return;
    }
    const summary = element("dl");
    if (own(routing, "defaultHandlerRef")) raw(summary, "Default message handler", routing.defaultHandlerRef);
    else absent(summary, "Default message handler");
    section.appendChild(summary);
    const routes = routing.routes;
    if (routes === null || routes.length === 0) {
      appendLabel(section, "p", "No message routes are configured.");
      details.appendChild(section);
      return;
    }
    for (let index = 0; index < routes.length; index += 1) {
      const route = routes[index];
      const block = element("section");
      const dl = element("dl");
      raw(dl, "Route ID", route.id);
      raw(dl, "Route priority", String(route.priority));
      choice(dl, "Route state", route.enabled === true ? "Enabled" : "Disabled");
      raw(dl, "Handler binding", route.handlerRef);
      renderMatchers(dl, route.matchers);
      block.appendChild(dl);
      section.appendChild(block);
    }
    details.appendChild(section);
  }

  function render(details, preview) {
    clear(details);
    appendLabel(details, "h2", "Source preview");
    const meta = element("dl");
    appendLabel(meta, "dt", "Source version");
    appendLabel(meta, "dd", message("v{0} · ID {1}", preview.number, preview.scope.versionID));
    raw(meta, "Version state", preview.scope.state);
    raw(meta, "Created at", preview.createdAt);
    raw(meta, "Workspace ID", String(preview.scope.workspaceID));
    raw(meta, "Configuration ID", String(preview.scope.configurationID));
    details.appendChild(meta);
    const handlers = element("section");
    appendLabel(handlers, "h2", "HTTP message handlers (read-only)");
    if (preview.pair.handlers.length === 0) appendLabel(handlers, "p", "No HTTP message handlers are configured.");
    else {
      for (let index = 0; index < preview.pair.handlers.length; index += 1) renderHandler(handlers, preview.pair.handlers[index]);
    }
    details.appendChild(handlers);
    renderRouting(details, preview.pair.routing);
  }

  function validDraft(scope, value) {
    if (value === null || typeof value !== "object" || Array.isArray(value)) return false;
    const idOk = (id) => typeof id === "number" && Number.isSafeInteger(id) && id >= 1;
    if (!idOk(value.workspaceID) || !idOk(value.configurationID) || !idOk(value.versionID)) return false;
    if (value.workspaceID !== scope.workspaceID || value.configurationID !== scope.configurationID) return false;
    if (value.versionID === scope.versionID) return false;
    if (typeof value.number !== "number" || !Number.isInteger(value.number) || value.number < 1 || value.number > 4294967295) return false;
    if (value.state !== "Draft") return false;
    if (typeof value.createdAt !== "string" || value.createdAt.length === 0) return false;
    return true;
  }

  function mount(options) {
    const status = options.status;
    const details = options.details;
    const copyButton = options.copyButton;
    const target = options.target;
    const requestJSON = options.requestJSON;
    const onCreated = options.onCreated;
    const state = {
      disposed: false,
      generation: 0,
      controller: null,
      timer: null,
      loaded: null,
      copyStarted: false,
      created: false
    };
    let resolveReady = null;
    let readySettled = false;
    const ready = new Promise((resolve) => {
      resolveReady = resolve;
    });

    function settle() {
      if (readySettled) return;
      readySettled = true;
      resolveReady();
    }

    function active(operation) {
      return state.disposed === false && operation.id === state.generation;
    }

    function ownedOperation() {
      const local = new AbortController();
      state.generation += 1;
      const id = state.generation;
      if (state.timer !== null) {
        clearTimeout(state.timer);
        state.timer = null;
      }
      if (state.controller !== null) {
        const previous = state.controller;
        state.controller = null;
        previous.abort();
      }
      state.controller = local;
      state.timer = setTimeout(() => {
        local.abort();
      }, deadlineMs);
      return { id: id, local: local };
    }

    function release(operation) {
      if (!active(operation)) return;
      if (state.timer !== null) {
        clearTimeout(state.timer);
        state.timer = null;
      }
      if (state.controller === operation.local) state.controller = null;
    }

    copyButton.disabled = true;
    show(copyButton, "Copy source into a new Draft");

    async function load() {
      const operation = ownedOperation();
      show(status, "Loading HTTP message handlers…");
      try {
        const preview = await Promise.race([
          observe(UWPMessageHandlers.loadSourcePreview(target, requestJSON, operation.local.signal)),
          abortPromise(operation.local.signal)
        ]);
        if (!active(operation) || operation.local.signal.aborted === true) {
          if (active(operation)) show(status, loadFailure);
          return;
        }
        state.loaded = preview;
        render(details, preview);
        show(status, "HTTP message handlers loaded.");
        if (state.copyStarted === false && state.disposed === false) copyButton.disabled = false;
      } catch (error) {
        if (active(operation)) show(status, loadFailure);
      } finally {
        release(operation);
        settle();
      }
    }

    async function onClick() {
      if (state.disposed || state.copyStarted || state.loaded === null || copyButton.disabled) return;
      state.copyStarted = true;
      copyButton.disabled = true;
      const scope = state.loaded.scope;
      const operation = ownedOperation();
      show(status, "Copying source into a new Draft…");
      try {
        const draft = await Promise.race([
          observe(UWPMessageHandlers.copySource(scope, requestJSON, operation.local.signal)),
          abortPromise(operation.local.signal)
        ]);
        if (!active(operation) || operation.local.signal.aborted === true) {
          if (active(operation)) show(status, copyFailure);
          return;
        }
        if (!validDraft(scope, draft) || state.created) {
          if (state.created === false) show(status, copyFailure);
          return;
        }
        state.created = true;
        show(status, copySuccess);
        try {
          if (typeof onCreated === "function") onCreated(draft);
        } catch (error) {
          // The validated Draft descriptor was delivered once.
        }
      } catch (error) {
        if (active(operation)) show(status, copyFailure);
      } finally {
        release(operation);
      }
    }

    copyButton.addEventListener("click", onClick);
    load();

    function dispose() {
      if (state.disposed) return;
      state.disposed = true;
      state.generation += 1;
      state.loaded = null;
      if (state.timer !== null) {
        clearTimeout(state.timer);
        state.timer = null;
      }
      if (state.controller !== null) {
        const current = state.controller;
        state.controller = null;
        current.abort();
      }
      clear(details);
      copyButton.disabled = true;
      copyButton.removeEventListener("click", onClick);
      show(status, "");
      settle();
    }

    return { dispose: dispose, ready: ready };
  }

  return Object.freeze({ mount: mount });
})();
