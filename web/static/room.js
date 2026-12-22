(function () {
  "use strict";

  const NAME_KEY = "pp_name";
  const RECOVERY_PREFIX = "pp_recovery_";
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
      return date.toLocaleString([], {
        month: "short",
        day: "numeric",
        hour: "2-digit",
        minute: "2-digit",
      });
    } catch (_) {
      return date.toLocaleString();
    }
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

  function showNotFound(closed) {
    document.title = "Room not found · Planning Poker";
    $("topbar").hidden = true;
    $("app").hidden = true;
    $("conn-banner").hidden = true;
    $("notfound").hidden = false;
    if (closed) {
      const heading = $("notfound").querySelector("h1");
      const text = $("notfound").querySelector("p");
      if (heading) heading.textContent = "Room closed";
      if (text) text.textContent = "This room was deleted by the facilitator.";
    }
  }

  function setConnected(ok) {
    const el = $("conn");
    el.classList.toggle("online", ok);
    el.classList.toggle("offline", !ok);
    el.title = ok ? "Connected" : "Reconnecting…";
    const banner = $("conn-banner");
    if (ok) {
      if (lostConnection) PP.announce("Reconnected.");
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
      banner.textContent = "You’re offline. Waiting for the network…";
    } else if (firstAttempt) {
      banner.textContent = "Connecting…";
    } else {
      banner.textContent = "Connection lost — reconnecting…";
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
      throw new Error(data.error || "Could not load the room.");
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
      throw new Error(data.error || "Request failed.");
    }
    return res.json().catch(function () {
      return {};
    });
  }

  function connect() {
    if (stream) stream.close();
    setConnected(false);
    stream = new EventSource(
      "/api/rooms/" + encodeURIComponent(roomId) + "/events"
    );
    stream.onopen = function () {
      streamErrors = 0;
      setConnected(true);
    };
    stream.onerror = function () {
      setConnected(false);
      streamErrors += 1;
      if (streamErrors >= 3) {
        streamErrors = 0;
        fetchState()
          .then(function (fresh) {
            state = fresh;
            render();
          })
          .catch(function (err) {
            if (err && err.notFound && stream) {
              stream.close();
              stream = null;
              showNotFound(everConnected);
            }
          });
      }
    };
    stream.onmessage = function (event) {
      try {
        state = JSON.parse(event.data);
        render();
      } catch (_) {
        /* ignore malformed events */
      }
    };
  }

  function openDialog(id) {
    const dialog = $(id);
    if (!dialog || dialog.open) return;
    dialog.showModal();
    const input = dialog.querySelector("input:not([readonly]):not([disabled])");
    if (input) {
      setTimeout(function () {
        input.focus();
        input.select();
      }, 20);
    }
  }

  function closeDialog(id) {
    const dialog = $(id);
    if (dialog && dialog.open) dialog.close();
  }

  function setTextError(id, message) {
    const el = $(id);
    if (!el) return;
    el.textContent = message || "";
    el.hidden = !message;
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
    $("participant-role-label").textContent = watching ? "Watcher" : "Voter";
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
    $("participant-title").textContent =
      "Settings for " + (p.name || "Anonymous");
    $("participant-name").textContent = p.name || "Anonymous";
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
      let label = "Split decision";
      let kind = "bad";
      if (conf >= 0.9) {
        label = "Strong agreement";
        kind = "good";
      } else if (conf >= 0.75) {
        label = "Good agreement";
        kind = "good";
      } else if (conf >= 0.5) {
        label = "Some disagreement";
        kind = "warn";
      }
      return {
        label: label,
        kind: kind,
        detail:
          "std dev " +
          fmt(stats.stdDev) +
          " · confidence " +
          Math.round(conf * 100) +
          "%",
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
        label: "Consensus",
        kind: "good",
        detail: "everyone picked the same estimate",
      };
    }
    return {
      label: "Mixed estimates",
      kind: "warn",
      detail: unique + " distinct estimates",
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
      ? "weighted average"
      : "average";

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
      empty.textContent = "No votes were cast.";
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

    const name = document.createElement("span");
    name.className = "seat-name";
    name.textContent = p.name || "Anonymous";

    const weight = document.createElement(isModerator() ? "button" : "span");
    weight.className = "weight-chip";
    if (p.isWatcher) {
      weight.classList.add("is-watcher");
      weight.textContent = "watching";
    } else {
      weight.textContent = fmtWeight(p.weight) + "×";
    }
    if (isModerator()) {
      weight.type = "button";
      weight.title = "Change vote weight and role";
      weight.setAttribute(
        "aria-label",
        "Change settings for " + (p.name || "Anonymous")
      );
      weight.addEventListener("click", function () {
        openParticipantDialog(p);
      });
    } else {
      weight.title = p.isWatcher ? "Watcher" : "Vote weight";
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
      $("deck-title").textContent = "Enter your estimate";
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
      $("deck-title").textContent = "Choose your card";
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
      $("deck-hint").textContent = "Join the game to cast your vote.";
    } else if (state.revealed) {
      $("deck-hint").textContent =
        "Results are revealed. Change a card to start a new vote.";
    } else {
      $("deck-hint").textContent =
        "Your vote stays hidden until the facilitator reveals the cards.";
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
        up.title = "Move up";
        up.setAttribute("aria-label", "Move topic up: " + topic);
        up.disabled = index === 0;
        up.addEventListener("click", function () {
          moveQueue(index, index - 1);
        });
        const down = document.createElement("button");
        down.type = "button";
        down.className = "icon-btn queue-btn";
        down.textContent = "↓";
        down.title = "Move down";
        down.setAttribute("aria-label", "Move topic down: " + topic);
        down.disabled = index === queue.length - 1;
        down.addEventListener("click", function () {
          moveQueue(index, index + 1);
        });
        const remove = document.createElement("button");
        remove.type = "button";
        remove.className = "icon-btn queue-btn";
        remove.textContent = "×";
        remove.title = "Remove from queue";
        remove.setAttribute("aria-label", "Remove topic from queue: " + topic);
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
        title.textContent = round.topic || "Untitled topic";
        const meta = document.createElement("span");
        meta.className = "history-meta";
        meta.textContent =
          (round.deckName || round.deck || "") + " · " + formatTime(round.at);
        head.append(title, meta);

        const statsRow = document.createElement("div");
        statsRow.className = "history-stats";
        if (round.stats && round.stats.count > 0) {
          const avg = document.createElement("span");
          avg.className = "history-stat";
          avg.textContent = "avg " + fmt(round.stats.average);
          statsRow.appendChild(avg);
          const spread = document.createElement("span");
          spread.className = "history-stat";
          spread.textContent =
            "min " +
            fmt(round.stats.min) +
            " · max " +
            fmt(round.stats.max) +
            " · σ " +
            fmt(round.stats.stdDev);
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
              Math.round((round.stats.confidence || 0) * 100) +
              "% confidence";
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
          none.textContent = "No votes recorded.";
          votes.appendChild(none);
        } else {
          listVotes.forEach(function (vote) {
            const pill = document.createElement("span");
            pill.className = "vote-pill";
            pill.textContent =
              (vote.name || "Anonymous") + ": " + (vote.vote || "—");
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
      chip.hidden = true;
      return;
    }
    const end = Date.parse(state.timerEndsAt);
    if (isNaN(end)) {
      chip.hidden = true;
      return;
    }
    const remaining = Math.max(0, end - Date.now());
    const total = Math.ceil(remaining / 1000);
    const minutes = Math.floor(total / 60);
    const seconds = total % 60;
    chip.hidden = false;
    chip.classList.toggle("is-expired", remaining <= 0);
    $("timer-text").textContent =
      remaining <= 0
        ? "Time’s up"
        : String(minutes).padStart(2, "0") +
          ":" +
          String(seconds).padStart(2, "0");
    if (remaining <= 0 && timerExpiredFor !== state.timerEndsAt) {
      timerExpiredFor = state.timerEndsAt;
      PP.announce("Voting timer finished.");
      if (isModerator()) PP.toast("Time’s up!", "info");
    }
  }

  function render() {
    if (!state) return;

    document.title = state.name + " · Planning Poker";
    $("room-name").textContent = state.name;
    $("topic").textContent = state.topic;
    $("topic").title = state.topic;
    $("deck-badge").textContent = state.deckName;
    $("locked-badge").hidden = !state.locked;
    const queue = state.queue || [];
    $("queue-badge").hidden = queue.length === 0;
    $("queue-badge").textContent = queue.length + " queued";

    const self = selfParticipant();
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
        ? "You’re watching this room. The facilitator controls voting and weights."
        : "The facilitator reveals the cards, starts topics, and can adjust vote weights.";
    } else {
      roleHint.hidden = true;
      roleHint.textContent = "";
    }
    document.querySelector(".round-controls").hidden = !mod && !showRoleHint;

    const voters = state.voterCount || 0;
    const watchers = state.watcherCount || 0;
    const watcherNote = watchers > 0 ? " · " + watchers + " watching" : "";
    if (state.revealed) {
      $("table-status").textContent = "Results";
      const stats = state.stats;
      $("table-sub").textContent =
        stats && stats.count > 0
          ? "min " + fmt(stats.min) + " · max " + fmt(stats.max) + watcherNote
          : voters + (voters === 1 ? " voter" : " voters") + watcherNote;
    } else {
      $("table-status").textContent =
        voters > 0 && state.votedCount === voters
          ? "All votes are in"
          : "Waiting for players’ votes…";
      $("table-sub").textContent =
        voters === 0
          ? "No voters yet — share the invite link."
          : state.votedCount + " of " + voters + " voters voted" + watcherNote;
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
          ? "Results revealed. Average " + fmt(stats.average) + "."
          : "Results revealed."
      );
    }
    if (lastTopic !== null && state.topic !== lastTopic) {
      PP.announce("New topic: " + state.topic);
    }
    if (lastLocked !== null && state.locked !== lastLocked) {
      PP.announce(state.locked ? "Room locked." : "Room unlocked.");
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
        showNotFound(everConnected);
        return;
      }
      PP.toast(err.message || "Could not refresh the room.", "error");
      if (!navigator.onLine) setConnected(false);
    }
  }

  $("join-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    setTextError("join-error", "");
    const name = $("join-name").value.trim();
    if (!name) {
      setTextError("join-error", "Enter a name so teammates can see who voted.");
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
      setTextError("join-error", err.message);
      if (state && state.passcodeRequired && !$("join-passcode").value.trim()) {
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
    openDialog("join-dialog");
  });

  $("join-dialog").addEventListener("close", function () {
    if (!selfParticipant()) joinDismissed = true;
  });

  $("hours-btn").addEventListener("click", function () {
    const value = $("hours").value.trim();
    if (value === "") {
      $("hours").focus();
      PP.toast("Enter a number of hours first.", "error");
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
      PP.toast("Round reset.", "info");
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  function openTopicDialog() {
    if (!state) return;
    setTextError("topic-error", "");
    $("topic-input").value = state.topic;
    $("topic-deck").value = state.deck;
    openDialog("topic-dialog");
  }

  $("edit-topic").addEventListener("click", openTopicDialog);
  $("new-topic").addEventListener("click", openTopicDialog);

  $("topic-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    setTextError("topic-error", "");
    const topic = $("topic-input").value.trim();
    if (!topic) {
      setTextError("topic-error", "Enter a topic to vote on.");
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
      PP.toast("New voting topic started.", "success");
    } catch (err) {
      setTextError("topic-error", err.message);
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
      !confirm(
        "Start the next topic? The current unrevealed votes will be discarded."
      )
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
      PP.toast("Voting timer started.", "info");
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  $("stop-timer").addEventListener("click", async function () {
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/timer", {
        seconds: 0,
      });
      PP.toast("Voting timer stopped.", "info");
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  $("edit-room").addEventListener("click", function () {
    if (!state) return;
    setTextError("rename-error", "");
    $("rename-input").value = state.name;
    openDialog("rename-dialog");
  });

  $("rename-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    setTextError("rename-error", "");
    const name = $("rename-input").value.trim();
    if (!name) {
      setTextError("rename-error", "Enter a room name.");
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
      PP.toast("Room name updated.", "success");
    } catch (err) {
      setTextError("rename-error", err.message);
    } finally {
      button.disabled = false;
    }
  });

  function updateInvite() {
    const link = shareBase + "/" + encodeURIComponent(roomId);
    $("invite-link").value = link;
    const roomName = state ? state.name : "Planning Poker";
    $("invite-message").value =
      'Join our planning poker room "' + roomName + '": ' + link;
    const qr = $("invite-qr");
    const hint = $("invite-qr-hint");
    qr.hidden = true;
    hint.hidden = false;
    hint.textContent = "Scan to join";
    qr.onload = function () {
      qr.hidden = false;
      hint.hidden = true;
    };
    qr.onerror = function () {
      qr.hidden = true;
      hint.hidden = false;
      hint.textContent = "QR code unavailable.";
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
      option.textContent = index === 0 ? base + " (current)" : base;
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
      PP.toast("Invite link copied.", "success");
    } else {
      const input = $("invite-link");
      input.focus();
      input.select();
      PP.toast(
        "Copy failed — the link is selected, press ⌘C or Ctrl+C.",
        "error"
      );
    }
  });

  $("copy-message").addEventListener("click", async function () {
    const message = $("invite-message").value;
    const ok = await PP.copyText(message);
    if (ok) {
      PP.toast("Invite message copied.", "success");
    } else {
      const input = $("invite-message");
      input.focus();
      input.select();
      PP.toast(
        "Copy failed — the message is selected, press ⌘C or Ctrl+C.",
        "error"
      );
    }
  });

  function openRoomMenu() {
    if (!state) return;
    const self = selfParticipant();
    if (!self) return;
    const status = [];
    status.push(state.locked ? "Joins are locked." : "Joins are open.");
    status.push(
      state.passcodeRequired ? "Passcode required to join." : "No passcode set."
    );
    const queue = state.queue || [];
    if (queue.length > 0) {
      status.push(
        queue.length + (queue.length === 1 ? " topic queued." : " topics queued.")
      );
    }
    $("menu-status").textContent = status.join(" ");
    const mod = isModerator();
    $("menu-mod").hidden = !mod;
    $("menu-lock").textContent = state.locked ? "Unlock joins" : "Lock joins";
    $("menu-recovery").hidden = !mod || !getStoredRecovery();
    const reclaim = $("menu-reclaim");
    reclaim.hidden = mod;
    reclaim.disabled = isWatcher();
    reclaim.title = isWatcher()
      ? "Join as a voter to reclaim facilitator"
      : "";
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
      PP.toast(state.locked ? "Room unlocked." : "Room locked.", "success");
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  $("menu-passcode").addEventListener("click", function () {
    closeDialog("room-menu-dialog");
    setTextError("passcode-error", "");
    $("passcode-input").value = "";
    openDialog("passcode-dialog");
  });

  $("passcode-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    setTextError("passcode-error", "");
    const passcode = $("passcode-input").value.trim();
    const button = $("passcode-form").querySelector('button[type="submit"]');
    button.disabled = true;
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/passcode", {
        passcode: passcode,
      });
      $("passcode-dialog").close();
      PP.toast(
        passcode ? "Room passcode saved." : "Room passcode removed.",
        "success"
      );
    } catch (err) {
      setTextError("passcode-error", err.message);
    } finally {
      button.disabled = false;
    }
  });

  $("menu-extend").addEventListener("click", async function () {
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/extend", {});
      closeDialog("room-menu-dialog");
      PP.toast("Room kept active for 12 more hours.", "success");
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  function showRecoveryDialog() {
    const code = getStoredRecovery();
    if (!code) {
      PP.toast("No saved recovery code was found in this browser.", "error");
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
    if (ok) PP.toast("Recovery code copied.", "success");
    else PP.toast("Copy failed — select the code and copy it manually.", "error");
  });

  $("menu-delete").addEventListener("click", async function () {
    if (!confirm("Delete this room for everyone? This cannot be undone.")) {
      return;
    }
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/delete", {});
      closeDialog("room-menu-dialog");
      window.location.href = "/";
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  $("menu-leave").addEventListener("click", async function () {
    if (!state) return;
    const mod = isModerator();
    const message = mod
      ? "Leave this room? Facilitator access will be handed to the next voter."
      : "Leave this room?";
    if (!confirm(message)) return;
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/leave", {});
      closeDialog("room-menu-dialog");
      window.location.href = "/";
    } catch (err) {
      PP.toast(err.message, "error");
    }
  });

  $("menu-reclaim").addEventListener("click", function () {
    closeDialog("room-menu-dialog");
    setTextError("reclaim-error", "");
    $("reclaim-input").value = getStoredRecovery();
    openDialog("reclaim-dialog");
  });

  $("reclaim-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    setTextError("reclaim-error", "");
    const code = $("reclaim-input").value.trim();
    if (!code) {
      setTextError("reclaim-error", "Enter the recovery code.");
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
      PP.toast("You’re the facilitator again.", "success");
    } catch (err) {
      setTextError("reclaim-error", err.message);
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
    if (!confirm("Make " + (p.name || "Anonymous") + " the facilitator?")) {
      return;
    }
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/transfer", {
        participantId: participantTarget,
      });
      $("participant-dialog").close();
      PP.toast("Facilitator transferred.", "success");
    } catch (err) {
      setTextError("participant-error", err.message);
    }
  });

  $("remove-participant").addEventListener("click", async function () {
    const p = currentParticipant();
    if (!p) return;
    if (!confirm("Remove " + (p.name || "Anonymous") + " from the room?")) {
      return;
    }
    try {
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/kick", {
        participantId: participantTarget,
      });
      $("participant-dialog").close();
      PP.toast("Participant removed.", "success");
    } catch (err) {
      setTextError("participant-error", err.message);
    }
  });

  $("participant-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    if (!participantTarget) return;
    setTextError("participant-error", "");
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
      PP.toast("Participant settings saved.", "success");
    } catch (err) {
      setTextError("participant-error", err.message);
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
        PP.toast(err.message || "Could not load the room.", "error");
      }
      showNotFound(false);
      return;
    }
    $("topbar").hidden = false;
    $("app").hidden = false;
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
