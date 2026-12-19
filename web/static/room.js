(function () {
  "use strict";

  const NAME_KEY = "pp_name";
  const roomId = decodeURIComponent(
    window.location.pathname.split("/").filter(Boolean).pop() || ""
  );
  const $ = function (id) {
    return document.getElementById(id);
  };

  let state = null;
  let stream = null;
  let lastRevealed = false;
  let lastNumericOwn = null;
  let joinDismissed = false;
  let shareBase = window.location.origin;
  let participantTarget = null;

  function selfParticipant() {
    if (!state) return null;
    return state.participants.find(function (p) {
      return p.isSelf;
    }) || null;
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

  function hasCustomWeights() {
    if (!state) return false;
    return state.participants.some(function (p) {
      return !p.isWatcher && Math.abs((p.weight || 1) - 1) > 0.001;
    });
  }

  function eyeIcon() {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("aria-hidden", "true");
    const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
    path.setAttribute("d", "M1.5 12S5.5 4.5 12 4.5 22.5 12 22.5 12 18.5 19.5 12 19.5 1.5 12 1.5 12Z");
    const circle = document.createElementNS("http://www.w3.org/2000/svg", "circle");
    circle.setAttribute("cx", "12");
    circle.setAttribute("cy", "12");
    circle.setAttribute("r", "3.2");
    svg.append(path, circle);
    return svg;
  }

  function showNotFound() {
    document.title = "Room not found · Planning Poker";
    $("topbar").hidden = true;
    $("app").hidden = true;
    $("notfound").hidden = false;
  }

  function setConnected(ok) {
    const el = $("conn");
    el.classList.toggle("online", ok);
    el.classList.toggle("offline", !ok);
    el.title = ok ? "Connected" : "Reconnecting…";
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
      headers: { "Content-Type": "application/json" },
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
      setConnected(true);
    };
    stream.onerror = function () {
      setConnected(false);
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
    const input = dialog.querySelector("input:not([readonly])");
    if (input) {
      setTimeout(function () {
        input.focus();
        input.select();
      }, 20);
    }
  }

  function setTextError(id, message) {
    const el = $(id);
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

  function participantRoleLabel() {
    const watching = $("participant-watcher").checked;
    $("participant-role-label").textContent = watching ? "Watcher" : "Voter";
    $("participant-weight").disabled = watching;
    $("participant-weight-value").classList.toggle("is-disabled", watching);
    document.querySelectorAll(".weight-preset").forEach(function (button) {
      button.disabled = watching;
    });
  }

  function openParticipantDialog(p) {
    participantTarget = p.id;
    setTextError("participant-error", "");
    $("participant-title").textContent = "Settings for " + (p.name || "Anonymous");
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

  function maybePromptJoin() {
    if (!state) return;
    const joined = !!selfParticipant();
    const dialog = $("join-dialog");
    if (!joined && !joinDismissed && !dialog.open) {
      $("join-name").value = localStorage.getItem(NAME_KEY) || "";
      openDialog("join-dialog");
    } else if (joined && dialog.open) {
      dialog.close();
    }
    $("join-btn").hidden = joined;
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
      cards.replaceChildren();
      numeric.hidden = true;
      return;
    }

    if (state.numeric) {
      $("deck-title").textContent = "Enter your estimate";
      cards.hidden = true;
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

  function render() {
    if (!state) return;

    document.title = state.name + " · Planning Poker";
    $("room-name").textContent = state.name;
    $("topic").textContent = state.topic;
    $("topic").title = state.topic;
    $("deck-badge").textContent = state.deckName;

    const self = selfParticipant();
    const chip = $("self-chip");
    if (self) {
      chip.hidden = false;
      const avatar = $("self-avatar");
      avatar.className =
        "avatar " + PP.avatarClass(self.name);
      avatar.textContent = PP.initials(self.name);
      $("self-name").textContent = self.name;
    } else {
      chip.hidden = true;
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
    renderSeats(justRevealed);
    lastRevealed = state.revealed;

    renderResults();
    renderDeck();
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
      PP.toast(err.message || "Could not refresh the room.", "error");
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
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/join", {
        name: name,
        role: roleInput ? roleInput.value : "voter",
      });
      $("join-dialog").close();
      joinDismissed = false;
      await refreshAndConnect();
    } catch (err) {
      setTextError("join-error", err.message);
    } finally {
      button.disabled = false;
    }
  });

  $("join-btn").addEventListener("click", function () {
    joinDismissed = false;
    $("join-name").value =
      localStorage.getItem(NAME_KEY) || $("join-name").value;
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

  async function resolveShareBase() {
    const host = window.location.hostname;
    if (host !== "localhost" && host !== "127.0.0.1" && host !== "::1") {
      return window.location.origin;
    }
    try {
      const res = await fetch("/api/network", { cache: "no-store" });
      if (res.ok) {
        const data = await res.json();
        if (Array.isArray(data.urls) && data.urls.length > 0) {
          return data.urls[0];
        }
      }
    } catch (_) {
      /* fall back to the current origin */
    }
    return window.location.origin;
  }

  function inviterLink() {
    return shareBase + "/" + roomId;
  }

  $("invite-btn").addEventListener("click", async function () {
    shareBase = await resolveShareBase();
    $("invite-link").value = inviterLink();
    openDialog("invite-dialog");
  });

  $("copy-link").addEventListener("click", async function () {
    const link = $("invite-link").value || inviterLink();
    const ok = await PP.copyText(link);
    if (ok) {
      PP.toast("Invite link copied.", "success");
    } else {
      const input = $("invite-link");
      input.focus();
      input.select();
      PP.toast("Copy failed — the link is selected, press ⌘C or Ctrl+C.", "error");
    }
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
      await post("/api/rooms/" + encodeURIComponent(roomId) + "/participant", payload);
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

  async function init() {
    if (!roomId) {
      window.location.href = "/";
      return;
    }
    $("invite-link").value = inviterLink();
    try {
      state = await fetchState();
    } catch (err) {
      if (!err.notFound) {
        PP.toast(err.message || "Could not load the room.", "error");
      }
      showNotFound();
      return;
    }
    $("topbar").hidden = false;
    $("app").hidden = false;
    render();
    connect();
  }

  init();
})();
