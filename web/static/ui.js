(function () {
  "use strict";

  const AVATAR_CLASSES = ["av-0", "av-1", "av-2", "av-3", "av-4", "av-5"];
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

  window.PP = {
    toast: toast,
    initials: initials,
    avatarClass: avatarClass,
    copyText: copyText,
  };
})();
