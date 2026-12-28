(function () {
  "use strict";

  const NAME_KEY = "pp_name";
  const RECOVERY_PREFIX = "pp_recovery_";
  const t = PP.i18n.t;
  const roomId = decodeURIComponent(
    window.location.pathname.split("/").filter(Boolean).pop() || ""
  );
  const $ = function (id) {
    return document.getElementById(id);
  };

  let state = null;
  let stream = null;
  let lastRevealed = false;
  let lastTopic = null;
  let lastLocked = null;
  let lastNumericOwn = null;
  let joinDismissed = false;
  let shareBase = window.location.origin;
  let shareBases = [];
  let participantTarget = null;
  let participantTargetSelf = false;
  let participantTargetModerator = false;
  let connected = false;
  let everConnected = false;
  let lostConnection = false;
  let streamErrors = 0;
  let timerExpiredFor = "";
  let notFoundReason = "";
  let hadSelf = false;
  let selfLeaving = false;
  let lastTimerText = "";
  let lastTimerExpired = null;
  const dialogOpeners = new Map();
  let rootDialogOpener = null;

  function selfParticipant() {
    if (!state) return null;
    return (
      state.participants.find(function (p) {
        return p.isSelf;
      }) || null
    );
  }

  function isModerator() {
    return !!(state && state.isModerator);
  }

  function isWatcher() {
    return !!(state && state.isWatcher);
  }

  function fmt(value) {
    if (typeof value !== "number" || !isFinite(value)) return "—";
    if (Number.isInteger(value)) return String(value);
    return String(Math.round(value * 100) / 100);
  }

  function fmtWeight(value) {
    const n = typeof value === "number" && isFinite(value) ? value : 1;
    return (Math.round(n * 100) / 100).toString();
  }

  function formatTime(iso) {
    const date = new Date(iso);
    if (isNaN(date.getTime())) return iso || "";
    try {
      const locale = PP.i18n.locale();
      return date.toLocaleString(locale, {
        month: "short",
        day: "numeric",
        hour: "2-digit",
        minute: "2-digit",
      });
    } catch (_) {
      return date.toLocaleString();
    }
  }

  function deckLabel(id, fallback) {
    if (!id) return fallback || "";
    const key = "deck." + id;
    const value = t(key);
    return value === key ? fallback || id : value;
  }

  function hasCustomWeights() {
    if (!state) return false;
    return state.participants.some(function (p) {
      return !p.isWatcher && Math.abs((p.weight || 1) - 1) > 0.001;
    });
  }

  function getStoredRecovery() {
    try {
      return localStorage.getItem(RECOVERY_PREFIX + roomId) || "";
    } catch (_) {
      return "";
    }
  }

  function eyeIcon() {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("aria-hidden", "true");
    const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
    path.setAttribute(
      "d",
      "M1.5 12S5.5 4.5 12 4.5 22.5 12 22.5 12 18.5 19.5 12 19.5 1.5 12 1.5 12Z"
    );
    const circle = document.createElementNS(
      "http://www.w3.org/2000/svg",
      "circle"
    );
    circle.setAttribute("cx", "12");
    circle.setAttribute("cy", "12");
    circle.setAttribute("r", "3.2");
    svg.append(path, circle);
    return svg;
  }

  function showNotFound(reason, opts) {
    const options = opts || {};
    if (reason === true) reason = "closed";
    if (!reason || reason === "missing") reason = "missing";
    notFoundReason = reason;
    if (stream) {
      stream.close();
      stream = null;
    }
    document.title =
      reason === "removed"
        ? t("notfound.removedTitle") + " · " + t("app.title")
        : t("notfound.docTitle");
    $("topbar").hidden = true;
    $("app").hidden = true;
    $("conn-banner").hidden = true;
    $("notfound").hidden = false;
    const skip = $("skip-link");
    if (skip) {
      skip.hidden = false;
      skip.setAttribute("href", "#notfound-title");
    }
    document.querySelectorAll("dialog[open]").forEach(function (dialog) {
      dialog.close();
    });
    const heading = $("notfound-title");
    const text = $("notfound").querySelector("p");
    let titleKey = "notfound.title";
    let textKey = "notfound.text";
    if (reason === "closed") {
      titleKey = "notfound.closedTitle";
      textKey = "notfound.closedText";
    } else if (reason === "removed") {
      titleKey = "notfound.removedTitle";
      textKey = "notfound.removedText";
    }
    if (heading) heading.textContent = t(titleKey);
    if (text) text.textContent = t(textKey);
    if (options.announce !== false) {
      if (reason === "closed") PP.announce(t("announce.roomClosed"));
      else if (reason === "removed") PP.announce(t("announce.removed"));
    }
    if (options.focus !== false && heading) {
      setTimeout(function () {
        if (!$("notfound").hidden) heading.focus({ preventScroll: true });
      }, 20);
    }
  }

  function setConnected(ok) {
    const el = $("conn");
    el.classList.toggle("online", ok);
    el.classList.toggle("offline", !ok);
    el.title = ok ? t("conn.connected") : t("conn.reconnecting");
    const banner = $("conn-banner");
    if (ok) {
      if (lostConnection) PP.announce(t("conn.reconnected"));
      connected = true;
      everConnected = true;
      lostConnection = false;
      banner.hidden = true;
      banner.classList.remove("offline");
      return;
    }
    const firstAttempt = !everConnected;
    if (connected || lostConnection) lostConnection = true;
    connected = false;
    banner.hidden = false;
    const offline = navigator.onLine === false;
    banner.classList.toggle("offline", offline);
    if (offline) {
      banner.textContent = t("conn.offline");
    } else if (firstAttempt) {
      banner.textContent = t("conn.connecting");
    } else {
      banner.textContent = t("conn.lost");
    }
  }

  async function fetchState() {
    const res = await fetch("/api/rooms/" + encodeURIComponent(roomId), {
      cache: "no-store",
    });
    if (!res.ok) {
      if (res.status === 404) {
        const err = new Error("room not found");
        err.notFound = true;
        throw err;
      }
      const data = await res.json().catch(function () {
        return {};
      });
      throw new Error(data.error || t("error.loadRoom"));
    }
    return res.json();
  }

  async function post(path, body) {
    const res = await fetch(path, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-CSRF-Token": PP.csrfToken(),
      },
      body: JSON.stringify(body || {}),
    });
    if (!res.ok) {
      const data = await res.json().catch(function () {
        return {};
      });
      throw new Error(data.error || t("error.requestFailed"));
    }
    return res.json().catch(function () {
      return {};
    });
  }

  function connect() {
    if (stream) stream.close();
    setConnected(false);
    const source = new EventSource(
      "/api/rooms/" + encodeURIComponent(roomId) + "/events"
    );
    stream = source;
    source.onopen = function () {
      if (stream !== source) return;
      streamErrors = 0;
      setConnected(true);
    };
    source.onerror = function () {
      if (stream !== source) return;
      setConnected(false);
      streamErrors += 1;
      if (streamErrors >= 3) {
        streamErrors = 0;
        fetchState()
          .then(function (fresh) {
            if (stream !== source) return;
            state = fresh;
            render();
          })
          .catch(function (err) {
            if (err && err.notFound && stream === source) {
              source.close();
              stream = null;
              showNotFound(everConnected ? "closed" : "missing");
            }
          });
      }
    };
    source.onmessage = function (event) {
      if (stream !== source) return;
      try {
        state = JSON.parse(event.data);
        render();
      } catch (_) {
        /* ignore malformed events */
      }
    };
  }

  function elementVisible(el) {
    return !!(el && el.isConnected && el.getClientRects().length > 0);
  }

  function openDialog(id) {
    const dialog = $(id);
    if (!dialog || dialog.open) return;
    let opener = document.activeElement;
    if (opener && opener.closest && opener.closest("dialog")) {
      opener = rootDialogOpener;
    }
    if (!elementVisible(opener) || opener === document.body) {
      opener = rootDialogOpener;
    }
    if (elementVisible(opener)) {
      dialogOpeners.set(dialog, opener);
      if (!opener.closest("dialog")) rootDialogOpener = opener;
    }
    dialog.showModal();
    const input = dialog.querySelector("input:not([readonly]):not([disabled])");
    if (input) {
      setTimeout(function () {
        if (!dialog.open) return;
        input.focus();
        input.select();
      }, 20);
    }
  }

  function closeDialog(id) {
    const dialog = $(id);
    if (dialog && dialog.open) dialog.close();
  }

  function handleDialogClosed(dialog) {
    const opener = dialogOpeners.get(dialog);
    dialogOpeners.delete(dialog);
    if (document.querySelector("dialog[open]")) return;
    if (!$("notfound").hidden) {
      rootDialogOpener = null;
      return;
    }
    if (elementVisible(opener) && !opener.disabled) {
      opener.focus({ preventScroll: true });
    } else if (elementVisible($("app"))) {
      $("app").focus({ preventScroll: true });
    }
    rootDialogOpener = null;
  }

  function setTextError(id, message) {
    const el = $(id);
    if (!el) return;
    el.textContent = message || "";
    el.hidden = !message;
  }

  function markInvalid(ids, invalid) {
    (ids || []).forEach(function (id) {
      const field = $(id);
      if (field) field.setAttribute("aria-invalid", invalid ? "true" : "false");
    });
  }

  function weightLabel() {
    const slider = $("participant-weight");
    const value = parseFloat(slider.value);
    $("participant-weight-value").textContent = fmtWeight(value) + "×";
    const wrap = slider.closest(".slider");
    if (wrap) {
      const pct = ((value - 0.1) / (10 - 0.1)) * 100;
      wrap.style.setProperty("--_start", "0%");
      wrap.style.setProperty("--_end", Math.max(0, 100 - pct) + "%");
    }
  }

  function currentParticipant() {
    if (!state || !participantTarget) return null;
    return (
      state.participants.find(function (p) {
        return p.id === participantTarget;
      }) || null
    );
  }

  function participantRoleLabel() {
    const watching = $("participant-watcher").checked;
    $("participant-role-label").textContent = watching
      ? t("participant.watcher")
      : t("participant.voter");
    $("participant-weight").disabled = watching;
    $("participant-weight-value").classList.toggle("is-disabled", watching);
    document.querySelectorAll(".weight-preset").forEach(function (button) {
      button.disabled = watching;
    });
    const actions = $("participant-mod-actions");
    if (actions) {
      const mod = isModerator();
      actions.hidden = !mod || participantTargetSelf;
      $("make-facilitator").hidden =
        participantTargetSelf || participantTargetModerator || watching;
      $("remove-participant").hidden = participantTargetSelf;
    }
  }

  function openParticipantDialog(p) {
    participantTarget = p.id;
    participantTargetSelf = !!p.isSelf;
    participantTargetModerator = !!p.isModerator;
    setTextError("participant-error", "");
    markInvalid(["participant-weight"], false);
    const displayName = p.name || t("seat.anonymous");
    $("participant-title").textContent = t("participant.titleFor", {
      name: displayName,
    });
    $("participant-name").textContent = displayName;
    const avatar = $("participant-avatar");
    avatar.className = "avatar " + PP.avatarClass(p.name);
    avatar.textContent = PP.initials(p.name);
    const slider = $("participant-weight");
    const weight = typeof p.weight === "number" ? p.weight : 1;
    slider.value = String(Math.min(10, Math.max(0.1, weight)));
    $("participant-watcher").checked = !!p.isWatcher;
    $("participant-watcher").disabled = !!p.isModerator;
    weightLabel();
    participantRoleLabel();
    openDialog("participant-dialog");
  }

  function updateJoinDialog() {
    const needsPasscode = !!(state && state.passcodeRequired);
    $("join-passcode-field").hidden = !needsPasscode;
    $("join-note").hidden = !(state && state.locked);
    if (!needsPasscode) $("join-passcode").value = "";
  }

  function maybePromptJoin() {
    if (!state) return;
    const joined = !!selfParticipant();
    const dialog = $("join-dialog");
    if (!joined && !joinDismissed && !dialog.open) {
      $("join-name").value = localStorage.getItem(NAME_KEY) || "";
      updateJoinDialog();
      openDialog("join-dialog");
    } else if (joined && dialog.open) {
      dialog.close();
    }
    $("join-btn").hidden = joined;
  }

  function voteKeys(votes) {
    return (votes || [])
      .map(function (v) {
        if (typeof v === "string") return v;
        return v && v.vote ? v.vote : "";
      })
      .filter(Boolean);
  }

  function consensusInfo(stats, votes) {
    if (stats && typeof stats.count === "number" && stats.count > 0) {
      const conf =
        typeof stats.confidence === "number" ? stats.confidence : 1;
      let label = t("consensus.split");
      let kind = "bad";
      if (conf >= 0.9) {
        label = t("consensus.strong");
        kind = "good";
      } else if (conf >= 0.75) {
        label = t("consensus.good");
        kind = "good";
      } else if (conf >= 0.5) {
        label = t("consensus.some");
        kind = "warn";
      }
      return {
        label: label,
        kind: kind,
        detail: t("consensus.detailStd", {
          std: fmt(stats.stdDev),
          pct: Math.round(conf * 100),
        }),
      };
    }
    const seen = {};
    voteKeys(votes).forEach(function (value) {
      seen[value] = true;
    });
    const unique = Object.keys(seen).length;
    if (unique === 0) return null;
    if (unique === 1) {
      return {
        label: t("consensus.consensus"),
        kind: "good",
        detail: t("consensus.same"),
      };
    }
    return {
      label: t("consensus.mixed"),
      kind: "warn",
      detail: t("consensus.distinct", { count: unique }),
    };
  }

  function renderResults() {
    const results = $("results");
    if (!state.revealed) {
      results.hidden = true;
      return;
    }
    results.hidden = false;

    const stats = state.stats;
    const hasNumeric = !!(stats && stats.count > 0);
    const weighted = hasCustomWeights();
    $("avg-block").hidden = !hasNumeric;
    $("avg").textContent = hasNumeric ? fmt(stats.average) : "";
    document.querySelector(".avg-label").textContent = weighted
      ? t("table.weightedAverage")
      : t("table.average");

    const votes = state.participants
      .filter(function (p) {
        return p.hasVoted && !p.isWatcher;
      })
      .map(function (p) {
        return p.vote;
      });
    const info = consensusInfo(hasNumeric ? stats : null, votes);
    if (info) {
      $("insight").hidden = false;
      const badge = $("consensus");
      badge.textContent = info.label;
      badge.className = "consensus " + info.kind;
      $("insight-detail").textContent = info.detail;
    } else {
      $("insight").hidden = true;
    }

    const counts = {};
    state.participants.forEach(function (p) {
      if (!p.hasVoted || p.isWatcher) return;
      const key = p.vote || "—";
      if (!counts[key]) counts[key] = { count: 0, weight: 0 };
      counts[key].count += 1;
      counts[key].weight += typeof p.weight === "number" ? p.weight : 1;
    });

    const keys = Object.keys(counts).sort(function (a, b) {
      const na = parseFloat(a);
      const nb = parseFloat(b);
      if (!isNaN(na) && !isNaN(nb)) return na - nb;
      if (!isNaN(na)) return -1;
      if (!isNaN(nb)) return 1;
      return a.localeCompare(b);
    });

    const dist = $("dist");
    dist.replaceChildren();
    if (keys.length === 0) {
      const empty = document.createElement("span");
      empty.className = "muted dist-empty";
      empty.textContent = t("results.noVotes");
      dist.appendChild(empty);
      return;
    }
    keys.forEach(function (key) {
      const entry = counts[key];
      const chip = document.createElement("span");
      chip.className = "chip";
      const value = document.createElement("strong");
      value.textContent = key;
      const count = document.createElement("span");
      count.className = "chip-count";
      count.textContent = "× " + entry.count;
      chip.append(value, count);
      if (weighted) {
        const weight = document.createElement("span");
        weight.className = "chip-weight";
        weight.textContent = "Σ " + fmtWeight(entry.weight) + "×";
        chip.appendChild(weight);
      }
      dist.appendChild(chip);
    });
  }

  function buildSeat(p) {
    const seat = document.createElement("div");
    seat.className = "seat";
    if (p.isSelf) seat.classList.add("is-self");
    if (p.isModerator) seat.classList.add("is-host");
    if (p.isWatcher) seat.classList.add("is-watcher");

    const card = document.createElement("div");
    card.className = "mini-card";
    if (p.isWatcher) {
      card.classList.add("watcher");
      card.appendChild(eyeIcon());
    } else if (p.hasVoted) {
      card.classList.add("voted");
    }
    if (state.revealed && !p.isWatcher) {
      card.classList.add("revealed");
      const value = document.createElement("span");
      value.className = "mini-value";
      value.textContent = p.hasVoted ? p.vote : "–";
      card.appendChild(value);
    }

    const avatar = document.createElement("span");
    avatar.className = "avatar " + PP.avatarClass(p.name);
    avatar.textContent = PP.initials(p.name);

    const displayName = p.name || t("seat.anonymous");
    const name = document.createElement("span");
    name.className = "seat-name";
    name.textContent = displayName;

    const weight = document.createElement(isModerator() ? "button" : "span");
    weight.className = "weight-chip";
    if (p.isWatcher) {
      weight.classList.add("is-watcher");
      weight.textContent = t("seat.watching");
    } else {
      weight.textContent = fmtWeight(p.weight) + "×";
    }
    if (isModerator()) {
      weight.type = "button";
      weight.title = t("seat.changeWeight");
      weight.setAttribute(
        "aria-label",
        t("seat.changeSettingsFor", { name: displayName })
      );
      weight.addEventListener("click", function () {
        openParticipantDialog(p);
      });
    } else {
      weight.title = p.isWatcher ? t("seat.watcher") : t("seat.voteWeight");
    }

    seat.append(card, avatar, name, weight);
    return seat;
  }

  function renderSeats(justRevealed) {
    const top = $("seats-top");
    const bottom = $("seats-bottom");
    top.classList.toggle("flip", justRevealed);
    bottom.classList.toggle("flip", justRevealed);

    const players = state.participants;
    const half = Math.ceil(players.length / 2);
    const topNodes = players.slice(0, half).map(buildSeat);
    const bottomNodes = players.slice(half).map(buildSeat);

    top.replaceChildren.apply(top, topNodes);
    bottom.replaceChildren.apply(bottom, bottomNodes);
  }

  function renderDeck() {
    const self = selfParticipant();
    const own = self ? self.vote : "";
    const joined = !!self;
    const watching = isWatcher();
    const cards = $("deck");
    const numeric = $("numeric");
    const hours = $("hours");
    const hoursBtn = $("hours-btn");

    $("deck-area").classList.toggle("is-watcher", watching);
    $("watcher-panel").hidden = !watching;
    $("deck-title").hidden = watching;
    $("deck-hint").hidden = watching;

    if (watching) {
      cards.hidden = true;
      delete cards.dataset.count;
      cards.replaceChildren();
      numeric.hidden = true;
      return;
    }

    if (state.numeric) {
      $("deck-title").textContent = t("deck.enterEstimate");
      cards.hidden = true;
      delete cards.dataset.count;
      cards.replaceChildren();
      numeric.hidden = false;
      hours.disabled = !joined;
      hoursBtn.disabled = !joined;
      if (own !== lastNumericOwn) {
        if (document.activeElement !== hours) {
          hours.value = own;
        }
        lastNumericOwn = own;
      }
    } else {
      $("deck-title").textContent = t("deck.choose");
      numeric.hidden = true;
      cards.hidden = false;
      cards.dataset.count = String(state.cards.length);
      cards.replaceChildren();
      state.cards.forEach(function (value) {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "card-btn";
        btn.textContent = value;
        const pressed = own === value;
        btn.setAttribute("aria-pressed", pressed ? "true" : "false");
        btn.disabled = !joined;
        btn.addEventListener("click", function () {
          castVote(pressed ? "" : value);
        });
        cards.appendChild(btn);
      });
    }

    if (!joined) {
      $("deck-hint").textContent = t("deck.hintJoin");
    } else if (state.revealed) {
      $("deck-hint").textContent = t("deck.hintRevealed");
    } else {
      $("deck-hint").textContent = t("deck.hintHidden");
    }
  }

  async function saveQueue(topics) {
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/queue", {
        topics: topics,
      });
    } catch (err) {
      PP.toast(err.message, "error");
    }
  }

  function moveQueue(from, to) {
    if (!state || !state.queue) return;
    if (to < 0 || to >= state.queue.length) return;
    const next = state.queue.slice();
    const item = next.splice(from, 1)[0];
    next.splice(to, 0, item);
    saveQueue(next);
  }

  function renderQueue() {
    const mod = isModerator();
    const queue = state.queue || [];
    $("queue-panel").hidden = !mod && queue.length === 0;
    $("queue-empty").hidden = queue.length > 0;
    $("queue-list").replaceChildren();
    queue.forEach(function (topic, index) {
      const li = document.createElement("li");
      li.className = "queue-item";
      const num = document.createElement("span");
      num.className = "queue-index";
      num.textContent = String(index + 1);
      const text = document.createElement("span");
      text.className = "queue-topic";
      text.textContent = topic;
      li.append(num, text);
      if (mod) {
        const actions = document.createElement("span");
        actions.className = "queue-actions";
        const up = document.createElement("button");
        up.type = "button";
        up.className = "icon-btn queue-btn";
        up.textContent = "↑";
        up.title = t("queue.moveUp");
        up.setAttribute("aria-label", t("queue.moveUpAria", { topic: topic }));
        up.disabled = index === 0;
        up.addEventListener("click", function () {
          moveQueue(index, index - 1);
        });
        const down = document.createElement("button");
        down.type = "button";
        down.className = "icon-btn queue-btn";
        down.textContent = "↓";
        down.title = t("queue.moveDown");
        down.setAttribute(
          "aria-label",
          t("queue.moveDownAria", { topic: topic })
        );
        down.disabled = index === queue.length - 1;
        down.addEventListener("click", function () {
          moveQueue(index, index + 1);
        });
        const remove = document.createElement("button");
        remove.type = "button";
        remove.className = "icon-btn queue-btn";
        remove.textContent = "×";
        remove.title = t("queue.remove");
        remove.setAttribute(
          "aria-label",
          t("queue.removeAria", { topic: topic })
        );
        remove.addEventListener("click", function () {
          saveQueue(
            queue.filter(function (_, i) {
              return i !== index;
            })
          );
        });
        actions.append(up, down, remove);
        li.appendChild(actions);
      }
      $("queue-list").appendChild(li);
    });
    const next = $("next-topic");
    next.hidden = !mod;
    next.disabled = queue.length === 0;
    $("queue-form").hidden = !mod;
  }

  function renderHistory() {
    const history = state.history || [];
    $("history-panel").hidden = history.length === 0;
    const base = "/api/rooms/" + encodeURIComponent(roomId) + "/history";
    $("export-json").href = base + "?format=json";
    $("export-csv").href = base + "?format=csv";
    const list = $("history-list");
    list.replaceChildren();
    history
      .slice()
      .reverse()
      .forEach(function (round) {
        const li = document.createElement("li");
        li.className = "history-item";

        const head = document.createElement("div");
        head.className = "history-head";
        const title = document.createElement("h3");
        title.className = "history-topic";
        title.textContent = round.topic || t("history.untitled");
        const meta = document.createElement("span");
        meta.className = "history-meta";
        meta.textContent =
          deckLabel(round.deck, round.deckName || round.deck) +
          " · " +
          formatTime(round.at);
        head.append(title, meta);

        const statsRow = document.createElement("div");
        statsRow.className = "history-stats";
        if (round.stats && round.stats.count > 0) {
          const avg = document.createElement("span");
          avg.className = "history-stat";
          avg.textContent = t("history.avg", {
            value: fmt(round.stats.average),
          });
          statsRow.appendChild(avg);
          const spread = document.createElement("span");
          spread.className = "history-stat";
          spread.textContent = t("history.spread", {
            min: fmt(round.stats.min),
            max: fmt(round.stats.max),
            std: fmt(round.stats.stdDev),
          });
          statsRow.appendChild(spread);
        }
        const info = consensusInfo(round.stats, round.votes);
        if (info) {
          const badge = document.createElement("span");
          badge.className = "consensus small " + info.kind;
          let text = info.label;
          if (round.stats && round.stats.count > 0) {
            text +=
              " · " +
              t("history.confidence", {
                pct: Math.round((round.stats.confidence || 0) * 100),
              });
          }
          badge.textContent = text;
          statsRow.appendChild(badge);
        }

        const votes = document.createElement("div");
        votes.className = "history-votes";
        const listVotes = round.votes || [];
        if (listVotes.length === 0) {
          const none = document.createElement("span");
          none.className = "muted";
          none.textContent = t("history.noVotes");
          votes.appendChild(none);
        } else {
          listVotes.forEach(function (vote) {
            const pill = document.createElement("span");
            pill.className = "vote-pill";
            pill.textContent =
              (vote.name || t("seat.anonymous")) + ": " + (vote.vote || "—");
            if (
              typeof vote.weight === "number" &&
              Math.abs(vote.weight - 1) > 0.001
            ) {
              pill.textContent += " (" + fmtWeight(vote.weight) + "×)";
            }
            votes.appendChild(pill);
          });
        }
        li.append(head, statsRow, votes);
        list.appendChild(li);
      });
  }

  function updateTimer() {
    const chip = $("timer-chip");
    const start = $("start-timer");
    const stop = $("stop-timer");
    const active = !!(state && state.timerEndsAt);
    if (stop) stop.hidden = !active;
    if (start) start.disabled = active || !!(state && state.revealed);
    if (!active) {
      if (!chip.hidden) chip.hidden = true;
      lastTimerText = "";
      lastTimerExpired = null;
      return;
    }
    const end = Date.parse(state.timerEndsAt);
    if (isNaN(end)) {
      if (!chip.hidden) chip.hidden = true;
      lastTimerText = "";
      lastTimerExpired = null;
      return;
    }
    const remaining = Math.max(0, end - Date.now());
    const total = Math.ceil(remaining / 1000);
    const minutes = Math.floor(total / 60);
    const seconds = total % 60;
    const expired = remaining <= 0;
    const nextText = expired
      ? t("timer.timesUp")
      : String(minutes).padStart(2, "0") +
        ":" +
        String(seconds).padStart(2, "0");
    if (chip.hidden) chip.hidden = false;
    if (lastTimerExpired !== expired) {
      chip.classList.toggle("is-expired", expired);
      lastTimerExpired = expired;
    }
    if (nextText !== lastTimerText) {
      $("timer-text").textContent = nextText;
      chip.setAttribute(
        "aria-label",
        expired ? t("timer.timesUp") : t("timer.remaining", { time: nextText })
      );
      lastTimerText = nextText;
    }
    if (remaining <= 0 && timerExpiredFor !== state.timerEndsAt) {
      timerExpiredFor = state.timerEndsAt;
      PP.announce(t("announce.timerFinished"));
      if (isModerator()) PP.toast(t("toast.timesUp"), "info");
    }
  }

  function render() {
    if (!state) return;
    const self = selfParticipant();
    if (self) {
      hadSelf = true;
    } else if (hadSelf && !selfLeaving) {
      showNotFound("removed");
      return;
    }

    document.title = t("room.docTitle", { room: state.name });
    $("room-name").textContent = state.name;
    $("topic").textContent = state.topic;
    $("topic").title = state.topic;
    $("deck-badge").textContent = deckLabel(state.deck, state.deckName);
    $("locked-badge").hidden = !state.locked;
    const queue = state.queue || [];
    $("queue-badge").hidden = queue.length === 0;
    $("queue-badge").textContent = t("queue.queued", { count: queue.length });

    const chip = $("self-chip");
    if (self) {
      chip.hidden = false;
      const avatar = $("self-avatar");
      avatar.className = "avatar " + PP.avatarClass(self.name);
      avatar.textContent = PP.initials(self.name);
      $("self-name").textContent = self.name;
      $("room-menu-btn").hidden = false;
    } else {
      chip.hidden = true;
      $("room-menu-btn").hidden = true;
    }

    const mod = isModerator();
    document.querySelectorAll(".mod-only").forEach(function (el) {
      el.hidden = !mod;
    });
    if (mod) {
      $("reveal").hidden = state.revealed;
      $("reveal").disabled = state.votedCount === 0;
      $("reset").disabled = state.votedCount === 0 && !state.revealed;
    }
    $("mod-controls").hidden = !mod;

    const roleHint = $("role-hint");
    const showRoleHint = !!self && !mod;
    if (showRoleHint) {
      roleHint.hidden = false;
      roleHint.textContent = isWatcher()
        ? t("role.watcherHint")
        : t("role.voterHint");
    } else {
      roleHint.hidden = true;
      roleHint.textContent = "";
    }
    document.querySelector(".round-controls").hidden = !mod && !showRoleHint;

    const voters = state.voterCount || 0;
    const watchers = state.watcherCount || 0;
    const watcherNote =
      watchers > 0 ? t("table.watching", { count: watchers }) : "";
    if (state.revealed) {
      $("table-status").textContent = t("table.results");
      const stats = state.stats;
      $("table-sub").textContent =
        stats && stats.count > 0
          ? t("table.minMax", {
              min: fmt(stats.min),
              max: fmt(stats.max),
            }) + watcherNote
          : voters +
            " " +
            (voters === 1 ? t("table.voterOne") : t("table.voterMany")) +
            watcherNote;
    } else {
      $("table-status").textContent =
        voters > 0 && state.votedCount === voters
          ? t("table.allVotesIn")
          : t("table.waitingVotes");
      $("table-sub").textContent =
        voters === 0
          ? t("table.noVoters")
          : t("table.votedOf", {
              voted: state.votedCount,
              total: voters,
            }) + watcherNote;
    }

    const justRevealed = state.revealed && !lastRevealed;
    if (
      state.revealed &&
      !lastRevealed &&
      lastTopic !== null
    ) {
      const stats = state.stats;
      PP.announce(
        stats && stats.count > 0
          ? t("announce.revealedAvg", { avg: fmt(stats.average) })
          : t("announce.revealed")
      );
    }
    if (lastTopic !== null && state.topic !== lastTopic) {
      PP.announce(t("announce.newTopic", { topic: state.topic }));
    }
    if (lastLocked !== null && state.locked !== lastLocked) {
      PP.announce(
        state.locked ? t("announce.roomLocked") : t("announce.roomUnlocked")
      );
    }
    lastTopic = state.topic;
    lastLocked = state.locked;
    lastRevealed = state.revealed;

    renderSeats(justRevealed);
    renderResults();
    renderDeck();
    renderQueue();
    renderHistory();
    updateTimer();
    maybePromptJoin();
  }

  async function castVote(value) {
    const self = selfParticipant();
    if (!self) {
      joinDismissed = false;
      openDialog("join-dialog");
      return;
    }
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/vote", {
        value: value,
      });
    } catch (err) {
      PP.toast(err.message, "error");
    }
  }

  async function refreshAndConnect() {
    try {
      state = await fetchState();
      $("app").hidden = false;
      render();
      connect();
    } catch (err) {
      if (err && err.notFound) {
        if (stream) stream.close();
        showNotFound(everConnected ? "closed" : "missing");
        return;
      }
      PP.toast(err.message || t("error.refreshRoom"), "error");
      if (!navigator.onLine) setConnected(false);
    }
  }

  $("join-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    setTextError("join-error", "");
    markInvalid(["join-name", "join-passcode"], false);
    const name = $("join-name").value.trim();
    if (!name) {
      setTextError("join-error", t("join.errorName"));
      markInvalid(["join-name"], true);
      $("join-name").focus();
      return;
    }
    localStorage.setItem(NAME_KEY, name);
    const button = $("join-form").querySelector('button[type="submit"]');
    button.disabled = true;
    try {
      const roleInput = document.querySelector(
        'input[name="join-role"]:checked'
      );
      const payload = {
        name: name,
        role: roleInput ? roleInput.value : "voter",
      };
      if (state && state.passcodeRequired) {
        payload.passcode = $("join-passcode").value.trim();
      }
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/join", payload);
      $("join-dialog").close();
      joinDismissed = false;
      $("join-passcode").value = "";
      await refreshAndConnect();
    } catch (err) {
      const message = err.message || "";
      setTextError("join-error", message);
      const passcodeProblem =
        state &&
        state.passcodeRequired &&
        (!$("join-passcode").value.trim() || /passcode/i.test(message));
      if (passcodeProblem) {
        markInvalid(["join-passcode"], true);
        $("join-passcode").focus();
      }
    } finally {
      button.disabled = false;
    }
  });

  $("join-btn").addEventListener("click", function () {
    joinDismissed = false;
    $("join-name").value =
      localStorage.getItem(NAME_KEY) || $("join-name").value;
    updateJoinDialog();
    setTextError("join-error", "");
    markInvalid(["join-name", "join-passcode"], false);
    openDialog("join-dialog");
  });

  $("join-dialog").addEventListener("close", function () {
    if (!selfParticipant()) joinDismissed = true;
  });

  $("hours-btn").addEventListener("click", function () {
    const value = $("hours").value.trim();
    if (value === "") {
      $("hours").focus();
      PP.toast(t("toast.enterHours"), "error");
      return;
    }
    castVote(value);
  });

  $("hours").addEventListener("keydown", function (event) {
    if (event.key === "Enter") {
      event.preventDefault();
      $("hours-btn").click();
    }
  });

  $("reveal").addEventListener("click", async function () {
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/reveal", {});
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  $("reset").addEventListener("click", async function () {
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/reset", {});
      PP.toast(t("toast.roundReset"), "info");
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  function openTopicDialog() {
    if (!state) return;
    setTextError("topic-error", "");
    markInvalid(["topic-input"], false);
    $("topic-input").value = state.topic;
    $("topic-deck").value = state.deck;
    openDialog("topic-dialog");
  }

  $("edit-topic").addEventListener("click", openTopicDialog);
  $("new-topic").addEventListener("click", openTopicDialog);

  $("topic-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    setTextError("topic-error", "");
    markInvalid(["topic-input"], false);
    const topic = $("topic-input").value.trim();
    if (!topic) {
      setTextError("topic-error", t("topic.errorEmpty"));
      markInvalid(["topic-input"], true);
      $("topic-input").focus();
      return;
    }
    const button = $("topic-form").querySelector('button[type="submit"]');
    button.disabled = true;
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/topic", {
        topic: topic,
        deck: $("topic-deck").value,
      });
      $("topic-dialog").close();
      PP.toast(t("toast.topicStarted"), "success");
    } catch (err) {
      setTextError("topic-error", err.message);
      markInvalid(["topic-input"], true);
    } finally {
      button.disabled = false;
    }
  });

  $("queue-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    if (!state) return;
    const input = $("queue-input");
    const value = input.value.trim();
    if (!value) {
      input.focus();
      return;
    }
    const topics = (state.queue || []).concat([value]);
    await saveQueue(topics);
    input.value = "";
    input.focus();
  });

  $("next-topic").addEventListener("click", async function () {
    if (!state) return;
    if (
      state.votedCount > 0 &&
      !state.revealed &&
      !confirm(t("confirm.nextTopic"))
    ) {
      return;
    }
    try {
      await post(
        "/api/rooms/" + encodeURIComponent(roomId) + "/topic/next",
        {}
      );
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  $("start-timer").addEventListener("click", async function () {
    const seconds = parseInt($("timer-preset").value, 10) || 300;
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/timer", {
        seconds: seconds,
      });
      PP.toast(t("toast.timerStarted"), "info");
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  $("stop-timer").addEventListener("click", async function () {
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/timer", {
        seconds: 0,
      });
      PP.toast(t("toast.timerStopped"), "info");
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  $("edit-room").addEventListener("click", function () {
    if (!state) return;
    setTextError("rename-error", "");
    markInvalid(["rename-input"], false);
    $("rename-input").value = state.name;
    openDialog("rename-dialog");
  });

  $("rename-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    setTextError("rename-error", "");
    markInvalid(["rename-input"], false);
    const name = $("rename-input").value.trim();
    if (!name) {
      setTextError("rename-error", t("rename.errorEmpty"));
      markInvalid(["rename-input"], true);
      $("rename-input").focus();
      return;
    }
    const button = $("rename-form").querySelector('button[type="submit"]');
    button.disabled = true;
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/rename", {
        name: name,
      });
      $("rename-dialog").close();
      PP.toast(t("toast.roomRenamed"), "success");
    } catch (err) {
      setTextError("rename-error", err.message);
      markInvalid(["rename-input"], true);
    } finally {
      button.disabled = false;
    }
  });

  function updateInvite() {
    const link = shareBase + "/" + encodeURIComponent(roomId);
    $("invite-link").value = link;
    const roomName = state ? state.name : t("app.title");
    $("invite-message").value = t("invite.messageTemplate", {
      room: roomName,
      link: link,
    });
    const qr = $("invite-qr");
    const hint = $("invite-qr-hint");
    qr.hidden = true;
    hint.hidden = false;
    hint.textContent = t("invite.scan");
    qr.onload = function () {
      qr.hidden = false;
      hint.hidden = true;
    };
    qr.onerror = function () {
      qr.hidden = true;
      hint.hidden = false;
      hint.textContent = t("invite.qrUnavailable");
    };
    qr.src =
      "/api/rooms/" +
      encodeURIComponent(roomId) +
      "/qr?base=" +
      encodeURIComponent(shareBase);
  }

  async function loadShareBases() {
    const bases = [];
    const add = function (base) {
      if (base && bases.indexOf(base) === -1) bases.push(base);
    };
    add(window.location.origin);
    try {
      const res = await fetch("/api/network", { cache: "no-store" });
      if (res.ok) {
        const data = await res.json();
        if (Array.isArray(data.urls)) data.urls.forEach(add);
      }
    } catch (_) {
      /* fall back to the current origin */
    }
    shareBases = bases;
    const select = $("invite-base");
    select.replaceChildren();
    bases.forEach(function (base, index) {
      const option = document.createElement("option");
      option.value = base;
      option.textContent =
        index === 0 ? t("invite.current", { base: base }) : base;
      select.appendChild(option);
    });
    shareBase = bases[0] || window.location.origin;
    select.value = shareBase;
  }

  $("invite-btn").addEventListener("click", async function () {
    await loadShareBases();
    updateInvite();
    openDialog("invite-dialog");
  });

  $("invite-base").addEventListener("change", function () {
    shareBase = $("invite-base").value;
    updateInvite();
  });

  $("copy-link").addEventListener("click", async function () {
    const link =
      $("invite-link").value || shareBase + "/" + encodeURIComponent(roomId);
    const ok = await PP.copyText(link);
    if (ok) {
      PP.toast(t("toast.inviteLinkCopied"), "success");
    } else {
      const input = $("invite-link");
      input.focus();
      input.select();
      PP.toast(t("toast.copyFailedLink"), "error");
    }
  });

  $("copy-message").addEventListener("click", async function () {
    const message = $("invite-message").value;
    const ok = await PP.copyText(message);
    if (ok) {
      PP.toast(t("toast.inviteMsgCopied"), "success");
    } else {
      const input = $("invite-message");
      input.focus();
      input.select();
      PP.toast(t("toast.copyFailedMsg"), "error");
    }
  });

  function openRoomMenu() {
    if (!state) return;
    const self = selfParticipant();
    if (!self) return;
    const status = [];
    status.push(state.locked ? t("menu.statusLocked") : t("menu.statusOpen"));
    status.push(
      state.passcodeRequired ? t("menu.passcodeRequired") : t("menu.noPasscode")
    );
    const queue = state.queue || [];
    if (queue.length > 0) {
      status.push(
        queue.length === 1
          ? t("menu.topicQueued", { count: queue.length })
          : t("menu.topicsQueued", { count: queue.length })
      );
    }
    $("menu-status").textContent = status.join(" ");
    const mod = isModerator();
    $("menu-mod").hidden = !mod;
    $("menu-lock").textContent = state.locked
      ? t("menu.unlock")
      : t("menu.lock");
    $("menu-recovery").hidden = !mod || !getStoredRecovery();
    const reclaim = $("menu-reclaim");
    reclaim.hidden = mod;
    reclaim.disabled = isWatcher();
    reclaim.title = isWatcher() ? t("menu.reclaimWatcherHint") : "";
    openDialog("room-menu-dialog");
  }

  $("room-menu-btn").addEventListener("click", openRoomMenu);

  $("menu-lock").addEventListener("click", async function () {
    if (!state) return;
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/lock", {
        locked: !state.locked,
      });
      closeDialog("room-menu-dialog");
      PP.toast(
        state.locked ? t("toast.roomUnlocked") : t("toast.roomLocked"),
        "success"
      );
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  $("menu-passcode").addEventListener("click", function () {
    closeDialog("room-menu-dialog");
    setTextError("passcode-error", "");
    markInvalid(["passcode-input"], false);
    $("passcode-input").value = "";
    openDialog("passcode-dialog");
  });

  $("passcode-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    setTextError("passcode-error", "");
    markInvalid(["passcode-input"], false);
    const passcode = $("passcode-input").value.trim();
    const button = $("passcode-form").querySelector('button[type="submit"]');
    button.disabled = true;
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/passcode", {
        passcode: passcode,
      });
      $("passcode-dialog").close();
      PP.toast(
        passcode ? t("toast.passcodeSaved") : t("toast.passcodeRemoved"),
        "success"
      );
    } catch (err) {
      setTextError("passcode-error", err.message);
      markInvalid(["passcode-input"], true);
    } finally {
      button.disabled = false;
    }
  });

  $("menu-extend").addEventListener("click", async function () {
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/extend", {});
      closeDialog("room-menu-dialog");
      PP.toast(t("toast.extended"), "success");
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  function showRecoveryDialog() {
    const code = getStoredRecovery();
    if (!code) {
      PP.toast(t("recovery.none"), "error");
      return;
    }
    $("recovery-code").value = code;
    openDialog("recovery-dialog");
  }

  $("menu-recovery").addEventListener("click", function () {
    closeDialog("room-menu-dialog");
    showRecoveryDialog();
  });

  $("copy-recovery").addEventListener("click", async function () {
    const code = $("recovery-code").value;
    const ok = await PP.copyText(code);
    if (ok) PP.toast(t("toast.recoveryCopied"), "success");
    else PP.toast(t("toast.copyFailedCode"), "error");
  });

  $("menu-delete").addEventListener("click", async function () {
    if (!confirm(t("confirm.deleteRoom"))) {
      return;
    }
    selfLeaving = true;
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/delete", {});
      closeDialog("room-menu-dialog");
      window.location.href = "/";
    } catch (err) {
      selfLeaving = false;
      PP.toast(err.message, "error");
    }
  });

  $("menu-leave").addEventListener("click", async function () {
    if (!state) return;
    const mod = isModerator();
    const message = mod ? t("confirm.leaveMod") : t("confirm.leave");
    if (!confirm(message)) return;
    selfLeaving = true;
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/leave", {});
      closeDialog("room-menu-dialog");
      window.location.href = "/";
    } catch (err) {
      selfLeaving = false;
      PP.toast(err.message, "error");
    }
  });

  $("menu-reclaim").addEventListener("click", function () {
    closeDialog("room-menu-dialog");
    setTextError("reclaim-error", "");
    markInvalid(["reclaim-input"], false);
    $("reclaim-input").value = getStoredRecovery();
    openDialog("reclaim-dialog");
  });

  $("reclaim-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    setTextError("reclaim-error", "");
    markInvalid(["reclaim-input"], false);
    const code = $("reclaim-input").value.trim();
    if (!code) {
      setTextError("reclaim-error", t("reclaim.errorEmpty"));
      markInvalid(["reclaim-input"], true);
      $("reclaim-input").focus();
      return;
    }
    const button = $("reclaim-form").querySelector('button[type="submit"]');
    button.disabled = true;
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/reclaim", {
        code: code,
      });
      $("reclaim-dialog").close();
      PP.toast(t("toast.reclaimed"), "success");
    } catch (err) {
      setTextError("reclaim-error", err.message);
      markInvalid(["reclaim-input"], true);
    } finally {
      button.disabled = false;
    }
  });

  $("menu-shortcuts").addEventListener("click", function () {
    closeDialog("room-menu-dialog");
    openDialog("shortcuts-dialog");
  });

  $("participant-weight").addEventListener("input", weightLabel);
  $("participant-watcher").addEventListener("change", participantRoleLabel);

  document.querySelectorAll(".weight-preset").forEach(function (button) {
    button.addEventListener("click", function () {
      $("participant-weight").value = button.getAttribute("data-weight");
      weightLabel();
    });
  });

  $("participant-dialog").addEventListener("close", function () {
    participantTarget = null;
    participantTargetSelf = false;
    participantTargetModerator = false;
  });

  $("make-facilitator").addEventListener("click", async function () {
    const p = currentParticipant();
    if (!p) return;
    if (!confirm(t("confirm.makeFacilitator", { name: p.name || t("seat.anonymous") }))) {
      return;
    }
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/transfer", {
        participantId: participantTarget,
      });
      $("participant-dialog").close();
      PP.toast(t("toast.facilitatorTransferred"), "success");
    } catch (err) {
      setTextError("participant-error", err.message);
    }
  });

  $("remove-participant").addEventListener("click", async function () {
    const p = currentParticipant();
    if (!p) return;
    if (!confirm(t("confirm.remove", { name: p.name || t("seat.anonymous") }))) {
      return;
    }
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/kick", {
        participantId: participantTarget,
      });
      $("participant-dialog").close();
      PP.toast(t("toast.participantRemoved"), "success");
    } catch (err) {
      setTextError("participant-error", err.message);
    }
  });

  $("participant-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    if (!participantTarget) return;
    setTextError("participant-error", "");
    markInvalid(["participant-weight"], false);
    const weight = parseFloat($("participant-weight").value);
    const role = $("participant-watcher").checked ? "watcher" : "voter";
    const button = $("participant-form").querySelector('button[type="submit"]');
    button.disabled = true;
    const payload = { participantId: participantTarget, role: role };
    if (role !== "watcher") payload.weight = weight;
    try {
      await post(
        "/api/rooms/" + encodeURIComponent(roomId) + "/participant",
        payload
      );
      $("participant-dialog").close();
      PP.toast(t("toast.participantSaved"), "success");
    } catch (err) {
      setTextError("participant-error", err.message);
      markInvalid(["participant-weight"], true);
    } finally {
      button.disabled = false;
    }
  });

  document.querySelectorAll("[data-close]").forEach(function (button) {
    button.addEventListener("click", function () {
      const dialog = $(button.getAttribute("data-close"));
      if (dialog) dialog.close();
    });
  });

  document.querySelectorAll("dialog").forEach(function (dialog) {
    dialog.addEventListener("click", function (event) {
      if (event.target === dialog) dialog.close();
    });
    dialog.addEventListener("close", function () {
      handleDialogClosed(dialog);
    });
  });

  document.addEventListener("keydown", function (event) {
    if (event.defaultPrevented || event.altKey || event.ctrlKey || event.metaKey) {
      return;
    }
    const target = event.target;
    if (
      target &&
      (target.tagName === "INPUT" ||
        target.tagName === "TEXTAREA" ||
        target.tagName === "SELECT" ||
        target.isContentEditable)
    ) {
      return;
    }
    if (document.querySelector("dialog[open]")) return;
    if (event.key === "?") {
      event.preventDefault();
      openDialog("shortcuts-dialog");
      return;
    }
    if (!state) return;
    const key = event.key.toLowerCase();
    if (key === "i") {
      event.preventDefault();
      $("invite-btn").click();
      return;
    }
    if (!isModerator()) return;
    if (key === "r") {
      if (!state.revealed && state.votedCount > 0) {
        event.preventDefault();
        $("reveal").click();
      }
    } else if (key === "n") {
      event.preventDefault();
      openTopicDialog();
    } else if (key === "t") {
      if (!$("start-timer").disabled) {
        event.preventDefault();
        $("start-timer").click();
      }
    } else if (key === "q") {
      event.preventDefault();
      $("queue-input").focus();
    }
  });

  window.addEventListener("online", function () {
    if (state) setConnected(false);
  });

  window.addEventListener("offline", function () {
    if (state) setConnected(false);
  });

  document.addEventListener("pp:langchange", function () {
    lastTimerText = "";
    lastTimerExpired = null;
    if (!$("notfound").hidden) {
      showNotFound(notFoundReason, { focus: false, announce: false });
    }
    if (state) {
      render();
      updateTimer();
    }
    setConnected(connected);
  });

  async function init() {
    if (!roomId) {
      window.location.href = "/";
      return;
    }
    $("invite-link").value = shareBase + "/" + encodeURIComponent(roomId);
    try {
      state = await fetchState();
    } catch (err) {
      if (!err.notFound) {
        PP.toast(err.message || t("error.loadRoom"), "error");
      }
      showNotFound("missing");
      return;
    }
    $("topbar").hidden = false;
    $("app").hidden = false;
    const skip = $("skip-link");
    if (skip) {
      skip.hidden = false;
      skip.setAttribute("href", "#app");
    }
    render();
    connect();
    setInterval(updateTimer, 250);
    updateTimer();
    try {
      if (sessionStorage.getItem("pp_show_recovery") === roomId) {
        sessionStorage.removeItem("pp_show_recovery");
        const code = getStoredRecovery();
        if (code) {
          $("recovery-code").value = code;
          setTimeout(showRecoveryDialog, 80);
        }
      }
    } catch (_) {
      /* sessionStorage unavailable */
    }
  }

  init();
})();
