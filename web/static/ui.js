(function () {
  "use strict";

  const AVATAR_CLASSES = ["av-0", "av-1", "av-2", "av-3", "av-4", "av-5"];
  const THEME_KEY = "pp_theme";
  let toastHost = null;

  function ensureToastHost() {
    if (!toastHost) {
      toastHost = document.createElement("div");
      toastHost.className = "toast-host";
      toastHost.setAttribute("aria-live", "polite");
      toastHost.setAttribute("aria-atomic", "false");
      document.body.appendChild(toastHost);
    }
    return toastHost;
  }

  function toast(message, kind) {
    const host = ensureToastHost();
    const el = document.createElement("div");
    el.className = "toast " + (kind || "info");
    el.setAttribute("role", "status");
    el.textContent = message;
    host.appendChild(el);
    requestAnimationFrame(function () {
      el.classList.add("in");
    });
    setTimeout(function () {
      el.classList.remove("in");
      setTimeout(function () {
        el.remove();
      }, 250);
    }, 4200);
  }

  function announce(message) {
    const live = document.getElementById("live");
    if (!live || !message) return;
    live.textContent = "";
    setTimeout(function () {
      live.textContent = message;
    }, 30);
  }

  function initials(name) {
    const clean = (name || "").trim();
    if (!clean) return "?";
    return clean.charAt(0).toUpperCase();
  }

  function avatarClass(name) {
    let hash = 0;
    const value = (name || "").trim();
    for (let i = 0; i < value.length; i += 1) {
      hash = (hash * 31 + value.charCodeAt(i)) >>> 0;
    }
    return AVATAR_CLASSES[hash % AVATAR_CLASSES.length];
  }

  async function copyText(text) {
    try {
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(text);
        return true;
      }
    } catch (_) {
      /* fall through to the legacy path */
    }
    try {
      const helper = document.createElement("textarea");
      helper.value = text;
      helper.setAttribute("readonly", "");
      helper.className = "clip-helper";
      document.body.appendChild(helper);
      helper.select();
      const ok = document.execCommand("copy");
      helper.remove();
      return ok;
    } catch (_) {
      return false;
    }
  }

  function csrfToken() {
    const match = document.cookie.match(/(?:^|;\s*)pp_csrf=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : "";
  }

  function storedTheme() {
    try {
      const value = localStorage.getItem(THEME_KEY);
      if (value === "dark" || value === "light") return value;
    } catch (_) {
      /* localStorage may be unavailable */
    }
    return null;
  }

  function systemTheme() {
    return window.matchMedia &&
      window.matchMedia("(prefers-color-scheme: dark)").matches
      ? "dark"
      : "light";
  }

  function currentTheme() {
    return storedTheme() || systemTheme();
  }

  function updateThemeButtons(dark) {
    document.querySelectorAll("#theme-toggle").forEach(function (btn) {
      const label = dark ? "Switch to light mode" : "Switch to dark mode";
      btn.setAttribute("aria-label", label);
      btn.title = label;
      btn.classList.toggle("is-dark", dark);
    });
  }

  function applyTheme(theme) {
    const dark = theme === "dark";
    document.documentElement.dataset.theme = dark ? "dark" : "light";
    document.documentElement.classList.toggle("dark", dark);
    document.documentElement.classList.toggle("light", !dark);
    updateThemeButtons(dark);
  }

  function toggleTheme() {
    const next = currentTheme() === "dark" ? "light" : "dark";
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch (_) {
      /* ignore */
    }
    applyTheme(next);
  }

  function initTheme() {
    applyTheme(currentTheme());
    document.querySelectorAll("#theme-toggle").forEach(function (btn) {
      btn.addEventListener("click", toggleTheme);
    });
    if (window.matchMedia) {
      const media = window.matchMedia("(prefers-color-scheme: dark)");
      const onChange = function () {
        if (!storedTheme()) applyTheme(systemTheme());
      };
      if (media.addEventListener) media.addEventListener("change", onChange);
      else if (media.addListener) media.addListener(onChange);
    }
  }

  function registerServiceWorker() {
    if (!("serviceWorker" in navigator)) return;
    const register = function () {
      navigator.serviceWorker.register("/sw.js").catch(function () {
        /* offline shell is an enhancement; ignore failures */
      });
    };
    if (document.readyState === "complete") register();
    else window.addEventListener("load", register);
  }

  initTheme();
  registerServiceWorker();

  window.PP = {
    toast: toast,
    announce: announce,
    initials: initials,
    avatarClass: avatarClass,
    copyText: copyText,
    csrfToken: csrfToken,
    toggleTheme: toggleTheme,
  };
})();
