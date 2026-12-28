const { test, expect } = require("@playwright/test");
const {
  acceptDialogs,
  createRoom,
  joinRoom,
  newParticipant,
  submitJoin,
} = require("./helpers");

test.describe("Accessibility", () => {
  test("landing skip link and inline validation are keyboard and screen-reader friendly", async ({
    page,
  }) => {
    await page.goto("/");
    const skip = page.locator("[data-skip-link]");
    await expect(skip).toHaveAttribute("href", "#main-content");
    await page.keyboard.press("Tab");
    await expect(skip).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(page.locator("#main-content")).toBeFocused();

    await expect(page.locator("#name")).toHaveAttribute(
      "aria-describedby",
      "create-error"
    );
    await page.locator("#create-btn").click();
    await expect(page.locator("#create-error")).toHaveAttribute("role", "alert");
    await expect(page.locator("#create-error")).toBeVisible();
    await expect(page.locator("#name")).toHaveAttribute("aria-invalid", "true");
    await expect(page.locator("#name")).toBeFocused();
  });

  test("room skip link, dialog focus restoration, and chained dialogs", async ({
    page,
  }) => {
    const roomId = await createRoom(page, { name: "Sara", topic: "Dialog focus" });
    await expect(page.locator("#skip-link")).toBeVisible();
    await expect(page.locator("#skip-link")).toHaveAttribute("href", "#app");
    await page.locator("#skip-link").focus();
    await page.keyboard.press("Enter");
    await expect(page.locator("#app")).toBeFocused();

    const menuButton = page.locator("#room-menu-btn");
    await menuButton.click();
    const menu = page.locator("#room-menu-dialog");
    await expect(menu).toBeVisible();
    await expect(menu).toHaveAttribute("aria-labelledby", "menu-title");
    await expect(menu).toHaveAttribute("aria-describedby", "menu-status");

    await page.locator("#menu-passcode").click();
    const passcode = page.locator("#passcode-dialog");
    await expect(passcode).toBeVisible();
    await expect(page.locator("#passcode-input")).toBeFocused();
    await expect(passcode).toHaveAttribute("aria-labelledby", "passcode-title");
    await expect(passcode).toHaveAttribute("aria-describedby", "passcode-text");
    await page.locator('[data-close="passcode-dialog"]').click();
    await expect(passcode).toBeHidden();
    await expect(menuButton).toBeFocused();

    await menuButton.click();
    await page.locator("#menu-shortcuts").click();
    const shortcuts = page.locator("#shortcuts-dialog");
    await expect(shortcuts).toBeVisible();
    await expect(shortcuts).toHaveAttribute("aria-labelledby", "shortcuts-title");
    await page.keyboard.press("Escape");
    await expect(shortcuts).toBeHidden();
    await expect(menuButton).toBeFocused();

    await expect(page.locator("#join-name")).toHaveAttribute(
      "aria-describedby",
      "join-error"
    );
    await expect(page.locator("#participant-weight")).toHaveAttribute(
      "aria-describedby",
      "participant-weight-hint participant-error"
    );
    await expect(page.locator("#timer-chip")).toHaveAttribute("role", "timer");
    await expect(page.locator("#timer-chip")).toHaveAttribute(
      "aria-live",
      "off"
    );
    await expect(page.locator("#conn")).toHaveAttribute("aria-hidden", "true");

    await page.locator("#timer-preset").selectOption("60");
    await page.locator("#start-timer").click();
    const timer = page.locator("#timer-chip");
    await expect(timer).toBeVisible();
    await expect(timer).toHaveAttribute(
      "aria-label",
      /^Time remaining: 00:5\d$/
    );
    await expect(page.locator("#timer-text")).toHaveText(/^00:5\d$/);
    const polite = page.locator("#toast-live-polite");
    await expect(polite).toHaveAttribute("role", "status");
    await expect(polite).toHaveAttribute("aria-live", "polite");
    await expect(polite).toContainText("Voting timer started.");
    await expect(page.locator("#toast-live-assertive")).toHaveAttribute(
      "aria-live",
      "assertive"
    );
    await expect(page.locator(".toast-host")).toHaveAttribute(
      "aria-hidden",
      "true"
    );
    await page.locator("#stop-timer").click();
    await expect(timer).toBeHidden();
    void roomId;
  });

  test("invalid join fields get aria-invalid and the room can still be joined", async ({
    page,
    browser,
  }) => {
    const roomId = await createRoom(page, { name: "Sara", topic: "Join errors" });
    const guest = await newParticipant(browser);
    await guest.page.goto(`/${roomId}`);
    await expect(guest.page.locator("#join-dialog")).toBeVisible();

    await submitJoin(guest.page);
    await expect(guest.page.locator("#join-error")).toHaveAttribute(
      "role",
      "alert"
    );
    await expect(guest.page.locator("#join-error")).toBeVisible();
    await expect(guest.page.locator("#join-name")).toHaveAttribute(
      "aria-invalid",
      "true"
    );
    await expect(guest.page.locator("#join-name")).toBeFocused();

    await guest.page.locator("#join-name").fill("Ali");
    await submitJoin(guest.page);
    await expect(guest.page.locator("#join-dialog")).toBeHidden();
    await expect(guest.page.locator("#self-name")).toHaveText("Ali");
    await guest.context.close();
  });

  test("kicked participant sees the removed state, focus target, and announcement", async ({
    page,
    browser,
  }) => {
    const roomId = await createRoom(page, { name: "Sara", topic: "Removal" });
    const ali = await newParticipant(browser);
    await joinRoom(ali.page, roomId, { name: "Ali" });
    acceptDialogs(page);

    await page.getByRole("button", { name: "Change settings for Ali" }).click();
    const participant = page.locator("#participant-dialog");
    await expect(participant).toBeVisible();
    await expect(participant).toHaveAttribute(
      "aria-labelledby",
      "participant-title"
    );
    await expect(participant).toHaveAttribute(
      "aria-describedby",
      "participant-text"
    );
    await expect(page.locator("#participant-weight")).toHaveAttribute(
      "aria-labelledby",
      "participant-weight-label"
    );
    await page.locator("#remove-participant").click();
    await expect(participant).toBeHidden();

    await expect(ali.page.locator("#notfound")).toBeVisible({ timeout: 15000 });
    await expect(ali.page.locator("#notfound-title")).toHaveText(
      "You were removed"
    );
    await expect(ali.page.locator("#notfound-title")).toBeFocused();
    await expect(ali.page.locator("#app")).toBeHidden();
    await expect(ali.page.locator("#topbar")).toBeHidden();
    await expect(ali.page.locator("#skip-link")).toHaveAttribute(
      "href",
      "#notfound-title"
    );
    await expect(ali.page.locator("#live")).toContainText(
      "removed from the room"
    );
    await ali.context.close();
  });
});
