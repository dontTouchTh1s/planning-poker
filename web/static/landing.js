(function () {
  "use strict";

  const NAME_KEY = "pp_name";
  const t = PP.i18n.t;
  const $ = function (id) {
    return document.getElementById(id);
  };
  let lastErrorKey = "";

  function showError(key) {
    lastErrorKey = key || "";
    const el = $("create-error");
    el.textContent = lastErrorKey ? t(lastErrorKey) : "";
    el.hidden = !lastErrorKey;
    $("name").setAttribute(
      "aria-invalid",
      lastErrorKey === "error.enterName" ? "true" : "false"
    );
  }

  $("name").value = localStorage.getItem(NAME_KEY) || "";

  document.addEventListener("pp:langchange", function () {
    const button = $("create-btn");
    if (!button.disabled) button.textContent = t("form.create");
    if (lastErrorKey) showError(lastErrorKey);
  });

  $("create-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    showError("");

    const name = $("name").value.trim();
    if (!name) {
      showError("error.enterName");
      $("name").focus();
      return;
    }
    localStorage.setItem(NAME_KEY, name);

    const button = $("create-btn");
    button.disabled = true;
    button.textContent = t("form.creating");

    try {
      const res = await fetch("/api/rooms", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-CSRF-Token": PP.csrfToken(),
        },
        body: JSON.stringify({
          name: name,
          roomName: $("room-name").value.trim(),
          topic: $("topic").value.trim(),
          deck: $("deck").value,
          passcode: $("passcode").value.trim(),
        }),
      });

      if (!res.ok) {
        const data = await res.json().catch(function () {
          return {};
        });
        throw new Error(data.error || t("error.createFailed"));
      }

      const data = await res.json();
      if (data.id && data.recoveryCode) {
        try {
          localStorage.setItem("pp_recovery_" + data.id, data.recoveryCode);
          sessionStorage.setItem("pp_show_recovery", data.id);
        } catch (_) {
          /* storage may be unavailable in private contexts */
        }
      }
      window.location.href = "/" + encodeURIComponent(data.id);
    } catch (err) {
      const message = err.message || t("error.createFailed");
      lastErrorKey = "";
      const el = $("create-error");
      el.textContent = message;
      el.hidden = false;
      $("name").setAttribute("aria-invalid", "false");
      button.disabled = false;
      button.textContent = t("form.create");
    }
  });

  $("join-form").addEventListener("submit", function (event) {
    event.preventDefault();
    let value = $("code").value.trim();
    if (!value) {
      $("code").focus();
      return;
    }
    value = value.split("?")[0].split("#")[0].replace(/\/+$/, "");
    const code = value.split("/").filter(Boolean).pop();
    if (!code) {
      PP.toast(t("error.badLink"), "error");
      return;
    }
    window.location.href = "/" + encodeURIComponent(code);
  });
})();
