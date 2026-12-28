(function () {
  "use strict";

  const AVATAR_CLASSES = ["av-0", "av-1", "av-2", "av-3", "av-4", "av-5"];
  const THEME_KEY = "pp_theme";
  let toastHost = null;

  function ensureLiveRegion(polite) {
    const id = polite ? "toast-live-polite" : "toast-live-assertive";
    let region = document.getElementById(id);
    if (!region) {
      region = document.createElement("div");
      region.id = id;
      region.className = "sr-only";
      region.setAttribute("role", polite ? "status" : "alert");
      region.setAttribute("aria-live", polite ? "polite" : "assertive");
      region.setAttribute("aria-atomic", "true");
      document.body.appendChild(region);
    }
    return region;
  }

  function ensureToastHost() {
    if (!toastHost) {
      toastHost = document.createElement("div");
      toastHost.className = "toast-host";
      toastHost.setAttribute("aria-hidden", "true");
      document.body.appendChild(toastHost);
    }
    ensureLiveRegion(true);
    ensureLiveRegion(false);
    return toastHost;
  }

  function toast(message, kind) {
    if (!message) return;
    const host = ensureToastHost();
    const el = document.createElement("div");
    el.className = "toast " + (kind || "info");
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

    const region = ensureLiveRegion(kind !== "error");
    region.textContent = "";
    setTimeout(function () {
      region.textContent = message;
    }, 30);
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

  function themeLabel(key, fallback) {
    if (window.PP && window.PP.i18n && window.PP.i18n.t) {
      const value = window.PP.i18n.t(key);
      if (value && value !== key) return value;
    }
    return fallback;
  }

  function updateThemeButtons(dark) {
    document.querySelectorAll("#theme-toggle").forEach(function (btn) {
      const label = dark
        ? themeLabel("theme.switchToLight", "Switch to light mode")
        : themeLabel("theme.switchToDark", "Switch to dark mode");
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

  function prefersReducedMotion() {
    return !!(
      window.matchMedia &&
      window.matchMedia("(prefers-reduced-motion: reduce)").matches
    );
  }

  function toggleTheme() {
    const next = currentTheme() === "dark" ? "light" : "dark";
    const commit = function () {
      try {
        localStorage.setItem(THEME_KEY, next);
      } catch (_) {
        /* ignore */
      }
      applyTheme(next);
    };
    if (
      typeof document.startViewTransition === "function" &&
      !prefersReducedMotion()
    ) {
      document.startViewTransition(commit);
    } else {
      commit();
    }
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
    document.addEventListener("pp:langchange", function () {
      updateThemeButtons(currentTheme() === "dark");
    });
  }

  function initSkipLinks() {
    document.querySelectorAll("[data-skip-link]").forEach(function (link) {
      link.addEventListener("click", function (event) {
        const selector = link.getAttribute("href");
        if (!selector || selector.charAt(0) !== "#") return;
        const target = document.querySelector(selector);
        if (!target) return;
        event.preventDefault();
        target.focus({ preventScroll: true });
        target.scrollIntoView({ block: "start" });
      });
    });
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

  initSkipLinks();
  initTheme();
  registerServiceWorker();

  window.PP = Object.assign(window.PP || {}, {
    toast: toast,
    announce: announce,
    initials: initials,
    avatarClass: avatarClass,
    copyText: copyText,
    csrfToken: csrfToken,
    toggleTheme: toggleTheme,
  });
})();
