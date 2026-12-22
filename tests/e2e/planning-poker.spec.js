const { test, expect } = require("@playwright/test");
const {
  acceptDialogs,
  createRoom,
  fillJoin,
  joinRoom,
  newParticipant,
  openJoinDialog,
  reveal,
  submitJoin,
  vote,
} = require("./helpers");

test.describe("Planning Poker", () => {
  test("landing page creates a room and stores a recovery code", async ({ page }) => {
    await page.goto("/");
    await expect(page.locator("#create-form")).toBeVisible();

    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
    await page.locator("#theme-toggle").click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    await page.locator("#theme-toggle").click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");

    const roomId = await createRoom(page, {
      name: "Sara",
      roomName: "Death Star Team",
      topic: "Add CTA to checkout",
    });

    await expect(page.locator("#room-name")).toHaveText("Death Star Team");
    await expect(page.locator("#topic")).toHaveText("Add CTA to checkout");
    await expect(page.locator("#mod-controls")).toBeVisible();

    const recovery = await page.evaluate(
      (id) => localStorage.getItem(`pp_recovery_${id}`),
      roomId
    );
    expect(recovery).toBeTruthy();
  });

  test("requires a creator name before creating a room", async ({ page }) => {
    await page.goto("/");
    await page.locator("#create-btn").click();
    await expect(page.locator("#create-error")).toBeVisible();
    await expect(page.locator("#create-error")).toHaveText(
      "Enter your name to create a game."
    );
  });

  test("joins a room from the landing page code field", async ({ page, browser }) => {
    const roomId = await createRoom(page, { name: "Sara", topic: "Join by code" });

    const guest = await newParticipant(browser);
    await guest.page.goto("/");
    await guest.page.locator("#code").fill(roomId);
    await guest.page.locator('#join-form button[type="submit"]').click();

    await guest.page.waitForURL((url) => url.pathname === `/${roomId}`);
    await expect(guest.page.locator("#join-dialog")).toBeVisible();
    await guest.context.close();
  });

  test("two voters vote and the facilitator reveals results", async ({ page, browser }) => {
    const roomId = await createRoom(page, { name: "Sara", topic: "Add CTA to checkout" });

    const ali = await newParticipant(browser);
    await joinRoom(ali.page, roomId, { name: "Ali" });

    await vote(page, 5);
    await vote(ali.page, 3);
    await expect(page.locator("#table-sub")).toContainText("2 of 2 voters voted");

    await reveal(page);
    await expect(page.locator("#avg")).toHaveText("4");
    await expect(page.locator("#dist .chip")).toHaveCount(2);
    await expect(page.locator("#dist")).toContainText("× 1");
    await expect(ali.page.locator("#results")).toBeVisible();

    await page.locator("#reset").click();
    await expect(page.locator("#results")).toBeHidden();
    await ali.context.close();
  });

  test("queues a topic, starts it, and records round history", async ({ page, browser }) => {
    const roomId = await createRoom(page, { name: "Sara", topic: "First topic" });

    const ali = await newParticipant(browser);
    await joinRoom(ali.page, roomId, { name: "Ali" });
    await vote(page, 5);
    await vote(ali.page, 8);
    await reveal(page);

    await page.locator("#queue-input").fill("Second topic");
    await page.locator("#queue-form button[type='submit']").click();
    await expect(page.locator("#queue-list .queue-item")).toHaveCount(1);
    await expect(page.locator("#queue-list")).toContainText("Second topic");

    await page.locator("#next-topic").click();
    await expect(page.locator("#topic")).toHaveText("Second topic");
    await expect(page.locator("#history-panel")).toBeVisible();
    await expect(page.locator("#history-list .history-item")).toHaveCount(1);
    await expect(page.locator("#history-list")).toContainText("First topic");

    const jsonHref = await page.locator("#export-json").getAttribute("href");
    expect(jsonHref).toContain(`/api/rooms/${roomId}/history?format=json`);
    const csvHref = await page.locator("#export-csv").getAttribute("href");
    expect(csvHref).toContain(`/api/rooms/${roomId}/history?format=csv`);

    const response = await page.request.get(new URL(jsonHref, page.url()).toString());
    expect(response.ok()).toBeTruthy();
    const payload = await response.json();
    expect(Array.isArray(payload.history)).toBeTruthy();
    expect(payload.history.length).toBeGreaterThanOrEqual(1);
    await ali.context.close();
  });

  test("facilitator can change a participant vote weight", async ({ page, browser }) => {
    const roomId = await createRoom(page, { name: "Sara", topic: "Weighted estimate" });

    const ali = await newParticipant(browser);
    await joinRoom(ali.page, roomId, { name: "Ali" });
    await vote(page, 5);
    await vote(ali.page, 3);

    await page.getByRole("button", { name: "Change settings for Ali" }).click();
    await expect(page.locator("#participant-dialog")).toBeVisible();
    await page.locator('.weight-preset[data-weight="2"]').click();
    await expect(page.locator("#participant-weight-value")).toHaveText("2×");
    await page.locator("#participant-form button[type='submit']").click();
    await expect(page.locator("#participant-dialog")).toBeHidden();

    const aliSeat = page.locator(".seat", { hasText: "Ali" });
    await expect(aliSeat.locator(".weight-chip")).toHaveText("2×");

    await reveal(page);
    await expect(page.locator(".avg-label")).toHaveText("weighted average");
    await expect(page.locator("#avg")).toHaveText("3.67");
    await ali.context.close();
  });

  test("watchers follow the room without voting", async ({ page, browser }) => {
    const roomId = await createRoom(page, { name: "Sara", topic: "Watcher" });

    const watcher = await newParticipant(browser);
    await joinRoom(watcher.page, roomId, { name: "Mia", role: "watcher" });
    await expect(watcher.page.locator("#watcher-panel")).toBeVisible();
    await expect(watcher.page.locator("#deck")).toBeHidden();
    await expect(watcher.page.locator("#deck-hint")).toBeHidden();

    await vote(page, 5);
    await reveal(page);
    await expect(watcher.page.locator("#results")).toBeVisible();
    await expect(watcher.page.locator(".seat", { hasText: "Mia" })).toContainText(
      "watching"
    );
    await watcher.context.close();
  });

  test("room passcode is required and then accepted", async ({ page, browser }) => {
    const roomId = await createRoom(page, {
      name: "Sara",
      topic: "Secret topic",
      passcode: "letmein",
    });

    const guest = await newParticipant(browser);
    const dialog = await openJoinDialog(guest.page, roomId);
    await expect(guest.page.locator("#join-passcode-field")).toBeVisible();

    await fillJoin(guest.page, { name: "Ali" });
    await submitJoin(guest.page);
    await expect(guest.page.locator("#join-error")).toContainText(
      "requires a passcode"
    );

    await guest.page.locator("#join-passcode").fill("letmein");
    await submitJoin(guest.page);
    await expect(dialog).toBeHidden();
    await expect(guest.page.locator("#self-name")).toHaveText("Ali");
    await guest.context.close();
  });

  test("locked rooms block new joins until unlocked", async ({ page, browser }) => {
    const roomId = await createRoom(page, { name: "Sara", topic: "Locked topic" });

    await page.locator("#room-menu-btn").click();
    await expect(page.locator("#room-menu-dialog")).toBeVisible();
    await page.locator("#menu-lock").click();
    await expect(page.locator("#room-menu-dialog")).toBeHidden();
    await expect(page.locator("#locked-badge")).toBeVisible();

    const guest = await newParticipant(browser);
    const dialog = await openJoinDialog(guest.page, roomId);
    await expect(guest.page.locator("#join-note")).toBeVisible();
    await fillJoin(guest.page, { name: "Ali" });
    await submitJoin(guest.page);
    await expect(guest.page.locator("#join-error")).toContainText("locked");

    await page.locator("#room-menu-btn").click();
    await page.locator("#menu-lock").click();
    await expect(page.locator("#locked-badge")).toBeHidden();

    await submitJoin(guest.page);
    await expect(dialog).toBeHidden();
    await expect(guest.page.locator("#self-name")).toHaveText("Ali");
    await guest.context.close();
  });

  test("invite dialog shows a shareable link and QR code", async ({ page }) => {
    const roomId = await createRoom(page, { name: "Sara", topic: "Invite" });

    await page.locator("#invite-btn").click();
    await expect(page.locator("#invite-dialog")).toBeVisible();
    await expect(page.locator("#invite-link")).toHaveValue(new RegExp(`/${roomId}$`));
    await expect(page.locator("#invite-qr")).toBeVisible();
  });

  test("deleting a room closes it for everyone", async ({ page }) => {
    acceptDialogs(page);
    const roomId = await createRoom(page, { name: "Sara", topic: "Delete me" });

    await page.locator("#room-menu-btn").click();
    await page.locator("#menu-delete").click();
    await page.waitForURL((url) => url.pathname === "/");
    await expect(page.locator("#create-form")).toBeVisible();

    await page.goto(`/${roomId}`);
    await expect(page.locator("#notfound")).toBeVisible();
    await expect(page.locator("#notfound")).toContainText("Room not found");
  });

  test("facilitator can transfer and reclaim control", async ({ page, browser }) => {
    acceptDialogs(page);
    const roomId = await createRoom(page, { name: "Sara", topic: "Handover" });

    const ali = await newParticipant(browser);
    await joinRoom(ali.page, roomId, { name: "Ali" });

    await page.getByRole("button", { name: "Change settings for Ali" }).click();
    await expect(page.locator("#participant-dialog")).toBeVisible();
    await page.locator("#make-facilitator").click();
    await expect(page.locator("#participant-dialog")).toBeHidden();

    await expect(ali.page.locator("#mod-controls")).toBeVisible();
    await expect(page.locator("#mod-controls")).toBeHidden();

    await page.locator("#room-menu-btn").click();
    await page.locator("#menu-reclaim").click();
    await expect(page.locator("#reclaim-dialog")).toBeVisible();
    await expect(page.locator("#reclaim-input")).not.toHaveValue("");
    await page.locator("#reclaim-form button[type='submit']").click();
    await expect(page.locator("#reclaim-dialog")).toBeHidden();
    await expect(page.locator("#mod-controls")).toBeVisible();
    await ali.context.close();
  });
});
