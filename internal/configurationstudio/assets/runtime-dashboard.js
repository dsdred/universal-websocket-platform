"use strict";
const RuntimeDashboard = (() => {
  const { message, show } = ControlLanguage;
  const $ = (name) => document.getElementById("runtime-" + name);
  const card = $("card"), primaryFacts = $("primary-facts"), detailFacts = $("details-facts"), notice = $("status");
  const start = $("start"), stop = $("stop"), refresh = $("refresh");
  const records = new Map();
  let selected;

  function pending(path) {
    if (!records.has(path)) {
      let items = [];
      try {
        items = JSON.parse(sessionStorage.getItem(path) || "[]");
      } catch (_) {
        // Commands can still be tracked in this page when storage is disabled.
      }
      records.set(path, new Map(Array.isArray(items) ? items.filter((item) =>
        Array.isArray(item) && ["start", "stop"].includes(item[0]) &&
        /^[a-f0-9]{32}$/.test(item[1]?.key) && typeof item[1]?.confirmed === "boolean") : []));
    }
    return records.get(path);
  }

  function store(path) {
    try { sessionStorage.setItem(path, JSON.stringify([...pending(path)])); } catch (_) {}
  }

  function render(scope) {
    if (scope !== selected) return;
    const value = scope.value;
    const commands = pending(scope.path);
    const pendingStart = value?.lastCommand?.operation === "start" && value.lastCommand.state === "pending";
    const pendingStop = value?.lastCommand?.operation === "stop" && value.lastCommand.state === "pending";
    const barrierMessage = {
      recovery_deferred: "Recovery deferred",
      runtime_status_changed: "Runtime status changed. Refresh Runtime.",
      runtime_command_pending: "Start is already pending.",
    };
    start.disabled = scope.busy || !scope.published || !value || value.blocked ||
      !["stopped", "failed"].includes(value.state) || pendingStart || commands.size > 0;
    const ready = value?.state === "running" && value.runningVersionId;
    const blocksStop = value?.blocked && !(ready && value.reason === "unresolved_command");
    stop.disabled = (scope.busy && !scope.observingStart) || !value?.instanceId || !value.attemptId || blocksStop ||
      !["starting", "launching", "running", "failed"].includes(value.state) || pendingStop || commands.has("stop") ||
      (!ready && commands.has("start") && !commands.get("start").confirmed);
    refresh.disabled = scope.busy;
    const rows = [
      ["Published version", scope.published && message("v{0} · ID {1}", scope.published.number, scope.published.id), true],
      ["Runtime lifecycle", value && message(value.state), true],
      ["Running version ID", value?.runningVersionId],
      ["Confirmed bind", value?.address],
      ["Protocol", value?.protocol?.toUpperCase()],
      ["Admission barrier", value?.blocked && message(barrierMessage[value.reason] || value.reason || "unresolved_command")],
      ["Last command", value?.lastCommand && message("{0} · {1}", message(value.lastCommand.operation), message(value.lastCommand.outcome || value.lastCommand.state))],
      ["Last command reason", value?.lastCommand?.reason && message(value.lastCommand.reason)],
    ];
    const details = [
      ["Instance ID", value?.instanceId, true],
      ["Attempt ID", value?.attemptId, true],
      ["Attempt version ID", value?.attemptVersionId, true],
    ];
    if (value?.recovery) {
      rows.push(["Recovery status", message(value.recovery.state === "verified_release" ? "Recovery verified" : "Recovery deferred")]);
      if (value.recovery.historicalAttemptId) {
        details.push(["Historical Attempt ID", value.recovery.historicalAttemptId, true]);
        const recovered = value.recovery.historicalBasis === "RecoveryReconciled";
        details.push(["Historical outcome", message(recovered ? "Attempt reconciled after process loss" : "Owner shutdown confirmed"), true]);
      }
    }
    function renderFacts(target, entries) {
      target.replaceChildren();
      for (const [label, value, alwaysVisible] of entries) {
        const term = document.createElement("dt"), description = document.createElement("dd");
        show(term, label);
        show(description, value || "—");
        term.hidden = description.hidden = !alwaysVisible && !value;
        target.append(term, description);
      }
    }
    renderFacts(primaryFacts, rows);
    renderFacts(detailFacts, details);
    show(notice, scope.notice);
  }

  async function request(scope, path = "", options = {}) {
    const response = await UWPOperator.send(scope.path + path, { ...options, signal: AbortSignal.timeout(3000) });
    return { status: response.status, body: await response.json().catch(() => null) };
  }

  function commandResult(scope, operation, key, result) {
    const { status, body } = result;
    if ((status !== 200 && status !== 202) || body?.commandKey !== key || body.operation !== operation ||
        !["terminal", "pending", "unknown"].includes(body.state)) return false;
    const records = pending(scope.path);
    if (body.state === "terminal") records.delete(operation);
    else records.set(operation, { key, confirmed: body.state === "pending" });
    store(scope.path);
    return true;
  }

  async function observe(scope, rounds) {
    const observation = scope.observation = Symbol();
    for (let round = 0; round < rounds; round++) {
      if (scope !== selected || scope.observation !== observation) return;
      const commands = pending(scope.path);
      for (const [operation, { key }] of commands) {
        try {
          const result = await request(scope, "/commands/" + operation + "/" + key);
          if (scope.observation !== observation) return;
          commandResult(scope, operation, key, result);
        } catch (_) {
          // A failed observation leaves the exact command available for Refresh.
        }
      }
      try {
        const { status, body } = await request(scope);
        if (status !== 200 || typeof body?.state !== "string" || typeof body.blocked !== "boolean") throw new Error();
        if (scope.observation !== observation) return;
        scope.value = body;
        if (commands.size) {
          const [operation, { key, confirmed }] = commands.entries().next().value;
          scope.notice = message(confirmed ? "Command pending · {0} · {1}" : "Command outcome unknown · {0} · {1}", message(operation), key);
        } else {
          scope.notice = scope.rejection || "";
        }
      } catch (_) {
        if (scope.observation !== observation) return;
        scope.value = null;
        scope.notice = "Runtime status unavailable. Use Refresh Runtime.";
      }
      render(scope);
      if (!commands.size || ![...commands.values()].some((record) => record.confirmed) || round === rounds - 1) return;
      await new Promise((resolve) => setTimeout(resolve, 300));
    }
  }

  async function run(scope, action) {
    if (!scope || scope.busy) return;
    const task = scope.busy = Symbol();
    render(scope);
    try { await action(); }
    finally {
      if (scope.busy === task) {
        scope.busy = false;
        render(scope);
      }
    }
  }

  function submit(operation) {
    const scope = selected;
    if (!scope || (operation === "start" ? start : stop).disabled) return;
    const action = async () => {
      const key = Array.from(crypto.getRandomValues(new Uint8Array(16)), (n) => n.toString(16).padStart(2, "0")).join("");
      const body = operation === "start" ? { commandKey: key, versionId: String(scope.published.id), instanceId: scope.value.instanceId } :
        { commandKey: key, instanceId: scope.value.instanceId, expectedAttemptId: scope.value.attemptId };
      const commands = pending(scope.path);
      commands.set(operation, { key, confirmed: false });
      store(scope.path);
      scope.rejection = "";
      try {
        const result = await request(scope, "/" + operation, {
          method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body),
        });
        if (!commandResult(scope, operation, key, result) &&
            (result.status >= 400 && result.status < 500 || result.body?.error?.code === "runtime_admission_unavailable")) {
          commands.delete(operation);
          store(scope.path);
          scope.rejection = message("Runtime command rejected (HTTP {0}).", result.status);
        }
      } catch (_) {
        // An unknown POST outcome may only be observed by its original key.
      }
      const task = scope.busy;
      if (operation === "start") scope.observingStart = true;
      try { await observe(scope, 6); }
      finally { if (scope.busy === task) scope.observingStart = false; }
    };
    if (operation === "stop" && scope.observingStart && scope.busy) {
      // Supersede the read-only Start observation before dispatching exact Stop.
      scope.observation = null;
      scope.observingStart = false;
      scope.busy = false;
    }
    return run(scope, action);
  }

  start.addEventListener("click", () => submit("start"));
  stop.addEventListener("click", () => submit("stop"));
  refresh.addEventListener("click", () => run(selected, () => {
    selected.rejection = "";
    return observe(selected, 1);
  }));

  return {
    clear() { selected = null; card.hidden = true; },
    select(workspace, configuration, published) {
      const scope = { path: "/api/v1/workspaces/" + workspace + "/configurations/" + configuration + "/runtime", published, notice: "Loading…" };
      selected = scope;
      card.hidden = false;
      return run(scope, () => observe(scope, 1));
    },
  };
})();
