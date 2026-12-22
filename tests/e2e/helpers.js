const { expect } = require("@playwright/test");

const BASE_URL =
  process.env.PP_E2E_BASE_URL ||
  `http://127.0.0.1:${process.env.PP_E2E_PORT || 18080}`;

async function newParticipant(browser) {
  const context = await browser.newContext({ baseURL: BASE_URL });
  const page = await context.newPage();
  return { context, page };
}

async function dismissRecovery(page) {
  const dialog = page.locator("#recovery-dialog");
  const deadline = Date.now() + 2000;
  while (Date.now() < deadline) {
    if (await dialog.isVisible()) {
      await page.locator('#recovery-dialog [data-close="recovery-dialog"]').click();
      await expect(dialog).toBeHidden();
      return;
    }
    await page.waitForTimeout(50);
  }
}

async function createRoom(page, options = {}) {
  const {
    name = "Sara",
    roomName = "Death Star Team",
    topic = "Add CTA to checkout",
    deck = "fibonacci",
    passcode = "",
  } = options;

  await page.goto("/");
  await page.locator("#name").fill(name);
  await page.locator("#room-name").fill(roomName);
  await page.locator("#topic").fill(topic);
  await page.locator("#deck").selectOption(deck);
  if (passcode) await page.locator("#passcode").fill(passcode);
  await page.locator("#create-btn").click();

  await page.waitForURL((url) => url.pathname !== "/");
  const roomId = new URL(page.url()).pathname.split("/").filter(Boolean).pop();
  await expect(page.locator("#app")).toBeVisible();
  await dismissRecovery(page);
  return roomId;
}

async function openJoinDialog(page, roomId) {
  await page.goto(`/${roomId}`);
  const dialog = page.locator("#join-dialog");
  await expect(dialog).toBeVisible();
  return dialog;
}

async function fillJoin(page, options = {}) {
  const { name = "Ali", role = "voter", passcode = "" } = options;
  await page.locator("#join-name").fill(name);
  await page.locator(`input[name="join-role"][value="${role}"]`).check();
  if (passcode !== "") await page.locator("#join-passcode").fill(passcode);
}

async function submitJoin(page) {
  await page.locator('#join-form button[type="submit"]').click();
}

async function joinRoom(page, roomId, options = {}) {
  const dialog = await openJoinDialog(page, roomId);
  await fillJoin(page, options);
  await submitJoin(page);
  await expect(dialog).toBeHidden();
  await expect(page.locator("#self-name")).toHaveText(options.name || "Ali");
}

async function vote(page, value) {
  const deck = page.locator("#deck");
  if (await deck.isVisible()) {
    const card = deck.getByRole("button", {
      name: String(value),
      exact: true,
    });
    await card.click();
    await expect(card).toHaveAttribute("aria-pressed", "true");
    return;
  }
  await page.locator("#hours").fill(String(value));
  await page.locator("#hours-btn").click();
}

async function reveal(page) {
  await page.locator("#reveal").click();
  await expect(page.locator("#results")).toBeVisible();
}

function acceptDialogs(page) {
  page.on("dialog", (dialog) => dialog.accept());
}

module.exports = {
  BASE_URL,
  acceptDialogs,
  createRoom,
  dismissRecovery,
  fillJoin,
  joinRoom,
  newParticipant,
  openJoinDialog,
  reveal,
  submitJoin,
  vote,
};
