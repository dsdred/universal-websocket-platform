"use strict";
const UWPMessageHandlers = (() => {
  const states = new Set(["Draft", "Published", "Archived"]);

  function invalidDeclaration() {
    throw new Error("Invalid message handler declaration.");
  }

  function isPlainObject(value) {
    if (value === null || typeof value !== "object" || Array.isArray(value)) return false;
    const proto = Object.getPrototypeOf(value);
    return proto === Object.prototype || proto === null;
  }

  function allowlist(value, keys) {
    if (!isPlainObject(value)) invalidDeclaration();
    const allowed = new Set(keys);
    const names = Object.getOwnPropertyNames(value);
    for (const name of names) {
      if (!allowed.has(name)) invalidDeclaration();
      const desc = Object.getOwnPropertyDescriptor(value, name);
      if (!desc || desc.enumerable !== true || !Object.prototype.hasOwnProperty.call(desc, "value")) invalidDeclaration();
    }
    if (Object.getOwnPropertySymbols(value).length !== 0) invalidDeclaration();
  }

  function has(value, key) {
    return Object.prototype.hasOwnProperty.call(value, key);
  }

  function plainArray(value) {
    if (!Array.isArray(value) || Object.getPrototypeOf(value) !== Array.prototype) invalidDeclaration();
    if (Object.getOwnPropertySymbols(value).length !== 0) invalidDeclaration();
    const names = Object.getOwnPropertyNames(value);
    for (const name of names) {
      if (name === "length") continue;
      if (!/^(0|[1-9][0-9]*)$/.test(name)) invalidDeclaration();
      const index = Number(name);
      if (!Number.isSafeInteger(index) || index >= value.length) invalidDeclaration();
      const desc = Object.getOwnPropertyDescriptor(value, name);
      if (!desc || !Object.prototype.hasOwnProperty.call(desc, "value")) invalidDeclaration();
    }
    for (let index = 0; index < value.length; index += 1) {
      if (!Object.prototype.hasOwnProperty.call(value, index)) invalidDeclaration();
    }
  }

  function text(value) {
    if (typeof value !== "string") invalidDeclaration();
    return value;
  }

  function uint32(value) {
    if (typeof value !== "number" || !Number.isInteger(value) || value < 0 || value > 4294967295) invalidDeclaration();
    return value;
  }

  function cloneQuery(query) {
    plainArray(query);
    return query.map((item) => {
      allowlist(item, ["name", "value"]);
      return { name: text(item.name), value: text(item.value) };
    });
  }

  function cloneAuth(auth) {
    allowlist(auth, ["mode", "secretRef"]);
    const copy = { mode: text(auth.mode) };
    if (has(auth, "secretRef")) copy.secretRef = text(auth.secretRef);
    return copy;
  }

  function cloneHTTP(http) {
    allowlist(http, ["url", "method", "query", "contentType", "accept", "timeoutMs", "auth"]);
    if (!has(http, "url") || !has(http, "method")) invalidDeclaration();
    const copy = { url: text(http.url), method: text(http.method) };
    if (has(http, "query")) copy.query = cloneQuery(http.query);
    if (has(http, "contentType")) copy.contentType = text(http.contentType);
    if (has(http, "accept")) copy.accept = text(http.accept);
    if (has(http, "timeoutMs")) copy.timeoutMs = uint32(http.timeoutMs);
    if (has(http, "auth")) copy.auth = cloneAuth(http.auth);
    return copy;
  }

  function cloneHandler(handler) {
    allowlist(handler, ["id", "type", "httpRequestReply"]);
    if (!has(handler, "id") || !has(handler, "type") || handler.type !== "http-request-reply" || !has(handler, "httpRequestReply")) invalidDeclaration();
    return { id: text(handler.id), type: handler.type, httpRequestReply: cloneHTTP(handler.httpRequestReply) };
  }

  function cloneMatchers(matchers) {
    plainArray(matchers);
    return matchers.map((matcher) => {
      allowlist(matcher, ["type", "value"]);
      return { type: text(matcher.type), value: text(matcher.value) };
    });
  }

  function cloneRoute(route) {
    allowlist(route, ["id", "enabled", "priority", "matchers", "handlerRef"]);
    if (!has(route, "id") || !has(route, "enabled") || !has(route, "priority") || !has(route, "matchers") || !has(route, "handlerRef")) invalidDeclaration();
    if (typeof route.enabled !== "boolean") invalidDeclaration();
    const matchers = route.matchers === null ? null : cloneMatchers(route.matchers);
    return {
      id: text(route.id),
      enabled: route.enabled,
      priority: uint32(route.priority),
      matchers,
      handlerRef: text(route.handlerRef)
    };
  }

  function cloneRoutes(routes) {
    if (routes === null) return null;
    plainArray(routes);
    return routes.map(cloneRoute);
  }

  function cloneRouting(routing) {
    if (routing === null) return null;
    allowlist(routing, ["routes", "defaultHandlerRef"]);
    if (!has(routing, "routes")) invalidDeclaration();
    const copy = { routes: cloneRoutes(routing.routes) };
    if (has(routing, "defaultHandlerRef")) copy.defaultHandlerRef = text(routing.defaultHandlerRef);
    return copy;
  }

  function deepFreeze(value) {
    if (value !== null && typeof value === "object" && !Object.isFrozen(value)) {
      Object.freeze(value);
      for (const key of Object.keys(value)) deepFreeze(value[key]);
    }
    return value;
  }

  function clonePair(source) {
    allowlist(source, ["handlers", "routing"]);
    if (!has(source, "handlers") || !has(source, "routing")) invalidDeclaration();
    plainArray(source.handlers);
    return deepFreeze({
      handlers: source.handlers.map(cloneHandler),
      routing: cloneRouting(source.routing)
    });
  }

  function resourceID(value) {
    if (typeof value !== "number" || !Number.isSafeInteger(value) || value < 1) {
      throw new Error("Invalid resource ID.");
    }
    return value;
  }

  function selection(scope, writing) {
    if (!isPlainObject(scope)) throw new Error("Invalid resource ID.");
    const workspaceID = resourceID(scope.workspaceID);
    const configurationID = resourceID(scope.configurationID);
    const versionID = resourceID(scope.versionID);
    if (typeof scope.state !== "string" || !states.has(scope.state) || (writing && scope.state !== "Draft")) {
      throw new Error("Unsupported version state.");
    }
    return { workspaceID, configurationID, versionID };
  }

  function handlersPath(scope) {
    return "/api/v1/workspaces/" + scope.workspaceID + "/configurations/" + scope.configurationID + "/versions/" + scope.versionID + "/message-handlers";
  }

  function redact(error) {
    if (error !== null && typeof error === "object" && error.name === "AbortError") {
      const aborted = new Error("Request aborted.");
      aborted.name = "AbortError";
      throw aborted;
    }
    const status = error !== null && typeof error === "object" ? error.status : undefined;
    if (typeof status === "number" && Number.isInteger(status) && status >= 100 && status <= 599) {
      const failure = new Error("Control Service returned HTTP " + status + ".");
      failure.status = status;
      throw failure;
    }
    throw new Error("Control Service request failed.");
  }

  async function exchange(scope, requestJSON, method, body, signal) {
    if (typeof requestJSON !== "function") throw new Error("Control Service request failed.");
    try {
      return await requestJSON(handlersPath(scope), method, 200, body, signal);
    } catch (error) {
      redact(error);
    }
  }

  async function read(scope, requestJSON, signal) {
    const selected = selection(scope, false);
    const payload = await exchange(selected, requestJSON, "GET", undefined, signal);
    return clonePair(payload);
  }

  async function save(scope, pair, requestJSON, signal) {
    const selected = selection(scope, true);
    const body = clonePair(pair);
    const payload = await exchange(selected, requestJSON, "PUT", body, signal);
    return clonePair(payload);
  }

  const maximumHandlers = 16;
  const legacyHandlerRef = "legacy";
  const handlerIDPattern = /^[A-Za-z][A-Za-z0-9._-]{0,127}$/;

  function declaredID(value) {
    if (typeof value !== "string" || value === legacyHandlerRef || !handlerIDPattern.test(value)) invalidDeclaration();
    return value;
  }

  function detach(pair) {
    return JSON.parse(JSON.stringify(clonePair(pair)));
  }

  function references(routing, id) {
    if (routing === null) return false;
    if (has(routing, "defaultHandlerRef") && routing.defaultHandlerRef === id) return true;
    if (routing.routes === null) return false;
    for (const route of routing.routes) {
      if (route.enabled === true && route.handlerRef === id) return true;
    }
    return false;
  }

  function bindable(handlers, handlerRef) {
    if (handlerRef === legacyHandlerRef) return true;
    if (typeof handlerRef !== "string") return false;
    for (const handler of handlers) {
      if (handler.id === handlerRef) return true;
    }
    return false;
  }

  function appendHandler(pair, declaration) {
    const next = detach(pair);
    const handler = cloneHandler(declaration);
    declaredID(handler.id);
    if (handler.httpRequestReply.method !== "GET" && handler.httpRequestReply.method !== "POST") invalidDeclaration();
    for (const existing of next.handlers) {
      if (existing.id === handler.id) invalidDeclaration();
    }
    if (next.handlers.length >= maximumHandlers) invalidDeclaration();
    next.handlers.push(handler);
    return clonePair(next);
  }

  function removeHandler(pair, id) {
    if (typeof id !== "string") invalidDeclaration();
    const next = detach(pair);
    let index = -1;
    for (let cursor = 0; cursor < next.handlers.length; cursor += 1) {
      if (next.handlers[cursor].id === id) {
        if (index !== -1) invalidDeclaration();
        index = cursor;
      }
    }
    if (index < 0) invalidDeclaration();
    if (references(next.routing, id)) invalidDeclaration();
    next.handlers.splice(index, 1);
    return clonePair(next);
  }

  function rebindEnabledRoute(pair, routeID, handlerRef) {
    if (typeof routeID !== "string") invalidDeclaration();
    const next = detach(pair);
    if (!bindable(next.handlers, handlerRef)) invalidDeclaration();
    if (next.routing === null || next.routing.routes === null) invalidDeclaration();
    let route = null;
    for (const candidate of next.routing.routes) {
      if (candidate.id === routeID) {
        if (route !== null) invalidDeclaration();
        route = candidate;
      }
    }
    if (route === null || route.enabled !== true) invalidDeclaration();
    route.handlerRef = handlerRef;
    return clonePair(next);
  }

  function bindDefaultHandler(pair, handlerRef) {
    const next = detach(pair);
    if (!bindable(next.handlers, handlerRef)) invalidDeclaration();
    if (next.routing === null) {
      next.routing = { routes: [], defaultHandlerRef: handlerRef };
    } else {
      next.routing.defaultHandlerRef = handlerRef;
    }
    return clonePair(next);
  }

  function bindingsComplete(pair) {
    const frozen = clonePair(pair);
    if (frozen.handlers.length > maximumHandlers) return false;
    const ids = new Set();
    for (const handler of frozen.handlers) {
      if (typeof handler.id !== "string" || handler.id === legacyHandlerRef || !handlerIDPattern.test(handler.id) || ids.has(handler.id)) return false;
      ids.add(handler.id);
    }
    if (ids.size === 0 && frozen.routing === null) return true;
    if (frozen.routing === null) return false;
    const used = new Set();
    const accept = (ref) => {
      if (ref === legacyHandlerRef) return true;
      if (!ids.has(ref)) return false;
      used.add(ref);
      return true;
    };
    if (frozen.routing.routes !== null) {
      for (const route of frozen.routing.routes) {
        if (route.enabled === true && !accept(route.handlerRef)) return false;
      }
    }
    if (has(frozen.routing, "defaultHandlerRef") && frozen.routing.defaultHandlerRef !== "" && !accept(frozen.routing.defaultHandlerRef)) return false;
    return used.size === ids.size;
  }

  function validCreationTime(value) {
    if (typeof value !== "string" ||
        !/^\d{4}-\d{2}-\d{2}T(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d{1,9})?(?:Z|[+-]\d{2}:\d{2})$/.test(value) ||
        !Number.isFinite(Date.parse(value))) return false;
    const date = value.slice(0, 10);
    return new Date(date).toISOString().slice(0, 10) === date;
  }

  function immutableSource(scope) {
    if (!isPlainObject(scope)) throw new Error("Invalid resource ID.");
    const workspaceID = resourceID(scope.workspaceID);
    const configurationID = resourceID(scope.configurationID);
    const versionID = resourceID(scope.versionID);
    if (typeof scope.state !== "string" || (scope.state !== "Published" && scope.state !== "Archived")) {
      throw new Error("Unsupported version state.");
    }
    return { workspaceID, configurationID, versionID };
  }

  function versionsPath(scope) {
    return "/api/v1/workspaces/" + scope.workspaceID + "/configurations/" + scope.configurationID + "/versions";
  }

  function requestAborted(signal) {
    return signal !== undefined && signal !== null && typeof signal === "object" && signal.aborted === true;
  }

  function abortRejection() {
    const aborted = new Error("Request aborted.");
    aborted.name = "AbortError";
    throw aborted;
  }

  function copiedVersion(selected, payload) {
    try {
      if (!isPlainObject(payload)) throw new Error("invalid");
      const versionID = resourceID(payload.id);
      const configurationID = resourceID(payload.configurationId);
      const number = payload.number;
      const createdAt = payload.createdAt;
      if (versionID === selected.versionID || configurationID !== selected.configurationID || payload.state !== "Draft") throw new Error("invalid");
      if (typeof number !== "number" || !Number.isInteger(number) || number < 1 || number > 4294967295) throw new Error("invalid");
      if (!validCreationTime(createdAt)) throw new Error("invalid");
      return deepFreeze({
        workspaceID: selected.workspaceID,
        configurationID,
        versionID,
        number,
        createdAt,
        state: "Draft"
      });
    } catch (error) {
      throw new Error("Control Service request failed.");
    }
  }

  async function copySource(scope, requestJSON, signal) {
    const selected = immutableSource(scope);
    if (requestAborted(signal)) abortRejection();
    if (typeof requestJSON !== "function") throw new Error("Control Service request failed.");
    let payload;
    try {
      payload = await requestJSON(versionsPath(selected), "POST", 201, { sourceVersionId: selected.versionID }, signal);
    } catch (error) {
      redact(error);
    }
    if (requestAborted(signal)) throw new Error("Control Service request failed.");
    return copiedVersion(selected, payload);
  }

  const sourcePreviewKeys = Object.freeze(["sourcePreview", "workspaceId", "configurationId", "versionId", "createdAt"]);

  function parseSourcePreviewTarget(params) {
    try {
      if (params === null || typeof params !== "object" || typeof params.get !== "function" || typeof params.getAll !== "function" || typeof params.keys !== "function") return null;
      if (typeof params.size === "number" && params.size !== sourcePreviewKeys.length) return null;
      const seen = [];
      for (const key of params.keys()) {
        if (typeof key !== "string" || !sourcePreviewKeys.includes(key)) return null;
        seen.push(key);
      }
      if (seen.length !== sourcePreviewKeys.length) return null;
      for (const key of sourcePreviewKeys) {
        const values = params.getAll(key);
        if (!Array.isArray(values) || values.length !== 1) return null;
      }
      if (params.get("sourcePreview") !== "1") return null;
      const workspace = params.get("workspaceId");
      const configuration = params.get("configurationId");
      const version = params.get("versionId");
      const createdAt = params.get("createdAt");
      const ids = [workspace, configuration, version];
      if (!ids.every((id) => typeof id === "string" && /^[1-9][0-9]*$/.test(id) && Number.isSafeInteger(Number(id)) && String(Number(id)) === id)) return null;
      if (!validCreationTime(createdAt)) return null;
      return deepFreeze({
        workspaceID: Number(workspace),
        configurationID: Number(configuration),
        versionID: Number(version),
        createdAt
      });
    } catch (error) {
      return null;
    }
  }

  function previewTarget(value) {
    if (!isPlainObject(value)) throw new Error("Invalid resource ID.");
    const workspaceID = resourceID(value.workspaceID);
    const configurationID = resourceID(value.configurationID);
    const versionID = resourceID(value.versionID);
    if (typeof value.createdAt !== "string" || !validCreationTime(value.createdAt)) {
      throw new Error("Control Service request failed.");
    }
    return { workspaceID, configurationID, versionID, createdAt: value.createdAt };
  }

  function acceptedSource(target, payload) {
    try {
      if (!Array.isArray(payload)) throw new Error("invalid");
      const seen = new Set();
      let match = null;
      for (const row of payload) {
        if (!isPlainObject(row)) throw new Error("invalid");
        const versionID = resourceID(row.id);
        const configurationID = resourceID(row.configurationId);
        if (configurationID !== target.configurationID || seen.has(versionID)) throw new Error("invalid");
        seen.add(versionID);
        const number = row.number;
        if (typeof number !== "number" || !Number.isInteger(number) || number < 1 || number > 4294967295) throw new Error("invalid");
        if (row.state !== "Draft" && row.state !== "Published" && row.state !== "Archived") throw new Error("invalid");
        if (versionID === target.versionID) {
          if (row.createdAt !== target.createdAt) throw new Error("invalid");
          if (row.state !== "Published" && row.state !== "Archived") throw new Error("invalid");
          match = { number, createdAt: row.createdAt, state: row.state };
        }
      }
      if (match === null) throw new Error("invalid");
      return match;
    } catch (error) {
      throw new Error("Control Service request failed.");
    }
  }

  async function loadSourcePreview(target, requestJSON, signal) {
    const selectedTarget = previewTarget(target);
    if (requestAborted(signal)) abortRejection();
    if (typeof requestJSON !== "function") throw new Error("Control Service request failed.");
    let listed;
    try {
      listed = await requestJSON(versionsPath(selectedTarget), "GET", 200, undefined, signal);
    } catch (error) {
      redact(error);
    }
    if (requestAborted(signal)) throw new Error("Control Service request failed.");
    const source = acceptedSource(selectedTarget, listed);
    if (requestAborted(signal)) throw new Error("Control Service request failed.");
    const pair = await read({
      workspaceID: selectedTarget.workspaceID,
      configurationID: selectedTarget.configurationID,
      versionID: selectedTarget.versionID,
      state: source.state
    }, requestJSON, signal);
    if (requestAborted(signal)) throw new Error("Control Service request failed.");
    return deepFreeze({
      scope: {
        workspaceID: selectedTarget.workspaceID,
        configurationID: selectedTarget.configurationID,
        versionID: selectedTarget.versionID,
        state: source.state
      },
      number: source.number,
      createdAt: source.createdAt,
      pair
    });
  }

  return Object.freeze({
    clonePair,
    read,
    save,
    copySource,
    appendHandler,
    removeHandler,
    rebindEnabledRoute,
    bindDefaultHandler,
    bindingsComplete,
    parseSourcePreviewTarget,
    loadSourcePreview
  });
})();
