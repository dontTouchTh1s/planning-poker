(function () {
  "use strict";

  const NAME_KEY = "pp_name";
  const $ = function (id) {
    return document.getElementById(id);
  };

  function showError(message) {
    const el = $("create-error");
    el.textContent = message;
    el.hidden = !message;
  }

  $("name").value = localStorage.getItem(NAME_KEY) || "";

  $("create-form").addEventListener("submit", async function (event) {
    event.preventDefault();
    showError("");

    const name = $("name").value.trim();
    if (!name) {
      showError("Enter your name to create a game.");
      $("name").focus();
      return;
    }
    localStorage.setItem(NAME_KEY, name);

    const button = $("create-btn");
    button.disabled = true;
    button.textContent = "Creating...";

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
        throw new Error(data.error || "Could not create the game.");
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
      showError(err.message || "Could not create the game.");
      button.disabled = false;
      button.textContent = "Create game";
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
      PP.toast("That room link does not look right.", "error");
      return;
    }
    window.location.href = "/" + encodeURIComponent(code);
  });
})();
