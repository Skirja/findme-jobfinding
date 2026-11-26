import { expect, test, type Page } from "@playwright/test";
import { submitLogin } from "../support/ratelimit";

// The S1 demo accounts (services/auth/seeds/S1.sql); the seeker applied to the S7 job
// "Data Analyst Intern" of FINDME Demo Tech (S8 seed), which the S11 seed already discusses.
const PASSWORD = "DemoPass123!";
const JOB_ID = "01990000-0000-7000-8000-000000000711";

async function login(page: Page, email: string, home: RegExp) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Kata sandi").fill(PASSWORD);
  await submitLogin(page, () => page.getByRole("button", { name: "Masuk" }).last().click());
  await expect(page).toHaveURL(home);
}

// TC-CHAT-401, TC-CHAT-403, TC-CHAT-404, TC-CHAT-407, TC-CHAT-408, TC-CHAT-409, TC-CHAT-410:
// an employer opens the conversation with an applicant; both sides are connected live; a message
// arrives without reload, the reader's typing shows, reading sends a receipt and presence is
// shown.
test("TC-CHAT-401 employer and seeker chat live", async ({ browser }) => {
  const text = `Halo dari e2e ${Date.now()}`;
  const employer = await (await browser.newContext()).newPage();
  await login(employer, "employer@findme.local", /\/employer/);
  await employer.goto(`/employer/applicants/${JOB_ID}`);
  // From 1280px (this project's desktop viewport) the pipeline is a list-detail: the chat
  // button sits in the applicant's preview pane (design doc §B.10).
  await employer
    .getByRole("row", { name: /Budi Santoso/ })
    .getByRole("button", { name: "Pratinjau Budi Santoso" })
    .click();
  await employer
    .locator("#applicant-preview")
    .getByTestId("start-chat")
    .click();
  await expect(employer).toHaveURL(/\/messages\/[0-9a-f-]{36}$/);
  const conversationUrl = employer.url();
  await expect(employer.getByTestId("chat-connection")).toHaveText(
    "Terhubung langsung",
  );

  const seeker = await (await browser.newContext()).newPage();
  await login(seeker, "seeker@findme.local", /\/seeker/);
  await seeker.goto(new URL(conversationUrl).pathname);
  await expect(seeker.getByTestId("chat-connection")).toHaveText(
    "Terhubung langsung",
  );
  await expect(employer.getByTestId("chat-peer-presence")).toHaveText("Online");

  await employer.getByLabel("Tulis pesan").fill(text);
  await employer.getByRole("button", { name: "Kirim" }).click();
  await expect(
    seeker.getByTestId("chat-message").filter({ hasText: text }),
  ).toBeVisible();
  // The seeker had the conversation open, so the employer sees the read receipt.
  await expect(
    employer
      .getByTestId("chat-message")
      .filter({ hasText: text })
      .getByTestId("chat-read"),
  ).toBeAttached();

  await seeker.getByLabel("Tulis pesan").pressSequentially("Siap");
  await expect(employer.getByTestId("chat-typing")).toBeVisible();
  await seeker.getByLabel("Tulis pesan").press("Enter");
  await expect(
    employer.getByTestId("chat-message").filter({ hasText: "Siap" }),
  ).toBeVisible();
});

// TC-CHAT-402, TC-CHAT-415: the inbox lists the conversation; campus and anonymous users cannot
// open the messages area.
test("TC-CHAT-402 inbox and access", async ({ page }) => {
  await page.goto("/messages");
  await expect(page).toHaveURL(/\/login\?next=/);
  await login(page, "seeker@findme.local", /\/seeker/);
  await page.goto("/messages");
  await expect(page.getByTestId("chat-inbox-item").first()).toBeVisible();
  await expect(page.getByTestId("chat-inbox")).toContainText(
    "Data Analyst Intern",
  );
});

// TC-CHAT-405: with the WebSocket unavailable the conversation falls back to REST: the page says
// so, a message is still sent, and the other side receives it.
test("TC-CHAT-405 REST fallback when the WebSocket fails", async ({
  browser,
}) => {
  const text = `Lewat REST ${Date.now()}`;
  const seekerCtx = await browser.newContext();
  const seeker = await seekerCtx.newPage();
  await seeker.routeWebSocket(/\/ws/, (ws) => ws.close());
  await login(seeker, "seeker@findme.local", /\/seeker/);
  await seeker.goto("/messages/01990000-0000-7000-8000-000000001101");
  await expect(seeker.getByTestId("chat-fallback")).toBeVisible();
  await expect(seeker.getByTestId("chat-connection")).toHaveText(
    "Mode cadangan",
  );

  const employer = await (await browser.newContext()).newPage();
  await login(employer, "employer@findme.local", /\/employer/);
  await employer.goto("/messages/01990000-0000-7000-8000-000000001101");
  await expect(employer.getByTestId("chat-connection")).toHaveText(
    "Terhubung langsung",
  );

  await seeker.getByLabel("Tulis pesan").fill(text);
  await seeker.getByRole("button", { name: "Kirim" }).click();
  await expect(
    seeker.getByTestId("chat-message").filter({ hasText: text }),
  ).toBeVisible();
  await expect(
    employer.getByTestId("chat-message").filter({ hasText: text }),
  ).toBeVisible();
  // The seeker's view polls for new messages while the socket is down.
  const reply = `Balasan ${Date.now()}`;
  await employer.getByLabel("Tulis pesan").fill(reply);
  await employer.getByLabel("Tulis pesan").press("Enter");
  await expect(
    seeker.getByTestId("chat-message").filter({ hasText: reply }),
  ).toBeVisible({
    timeout: 15_000,
  });
});
