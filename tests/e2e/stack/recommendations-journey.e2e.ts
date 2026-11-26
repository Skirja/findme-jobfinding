import { expect, test, type Page } from "@playwright/test";
import { submitLogin, submitRegister } from "../support/ratelimit";

// S13 (ADR-0025): recommendations are generated on read from the active seed jobs; the stack
// runs AI_PROVIDER=stub, so the semantic assist is deterministic.
const PASSWORD = "SecurePass123!";

function uniqueEmail(tag: string): string {
  return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

async function registerSeeker(page: Page, email: string) {
  await page.goto("/register");
  await page.getByLabel(/Pencari kerja/).check();
  await page.getByLabel("Nama lengkap").fill("E2E Rekomendasi");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Kata sandi", { exact: true }).fill(PASSWORD);
  await page.getByLabel(/17 tahun/).check();
  await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
  await submitRegister(page, () => page.getByRole("button", { name: "Buat akun" }).click());
  // U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
  await page.getByRole("link", { name: "Lanjutkan", exact: true }).click();
  await expect(page).toHaveURL(/\/seeker$/);
}

// TC-AI-601, TC-AI-602, TC-AI-603, TC-AI-604, TC-AI-605, TC-AI-606: a new seeker sees
// recommendations with a score and reasons, filters them by score and dismisses one, which
// does not come back.
test("TC-AI-601 recommendations: list, explain, filter and dismiss", async ({
  page,
}) => {
  test.setTimeout(60_000);
  await registerSeeker(page, uniqueEmail("rec"));

  await expect(page.getByTestId("rec-widget")).toBeVisible();

  // Q1 (ADR-0033): the first card must carry a reason whatever other jobs the stack holds.
  // Which job ranks first depends on the e2e jobs of other tests (a job without skills gets
  // half the skill weight), so the profile prefers every employment type: the score of every
  // job rises by the same 5 points, the order stays the same, and every job, the first one
  // included, gets the employment-type reason (FR-602, ADR-0025 §2). The rule score stays at
  // most 65 (combined at most 58), so the 70 filter below is still empty. Saving the profile
  // first also waits for the profile the registration event creates (an earlier read finds
  // no profile and lists nothing).
  await page.goto("/seeker/profile");
  await page.getByLabel("Kota").fill("Jakarta");
  await page.getByLabel("Provinsi").fill("DKI Jakarta");
  await page.getByRole("button", { name: "Simpan" }).first().click();
  await expect(page.getByText("Perubahan tersimpan.").first()).toBeVisible();
  await page.goto("/seeker/settings");
  for (const type of ["full_time", "part_time", "contract", "freelance", "internship"]) {
    const box = page.locator(`#pref-et-${type}`);
    await box.click();
    await expect(box).toBeChecked();
  }
  await page
    .locator("form")
    .filter({ has: page.locator("#pref-et-internship") })
    .getByRole("button", { name: "Simpan" })
    .click();
  await expect(page.getByText("Perubahan tersimpan.").first()).toBeVisible();

  await page.goto("/seeker/recommendations?min_score=0");
  const cards = page.getByTestId("rec-card");
  await expect(cards.first()).toBeVisible({ timeout: 20_000 });
  const count = await cards.count();
  expect(count).toBeGreaterThan(0);
  await expect(cards.first().getByTestId("rec-score")).toHaveText(
    /^Cocok \d{1,3}%$/,
  );

  await cards.first().getByTestId("rec-why").click();
  await expect(page.getByTestId("rec-reasons").locator("li").first()).toBeVisible();
  await page.keyboard.press("Escape");

  // TC-AI-621: the skill gap against the job opens in a dialog.
  await cards.first().getByTestId("rec-gap-open").click();
  // A job with skills shows the share the seeker has; one without says so.
  await expect(
    page.getByTestId("rec-gap-percent").or(page.getByTestId("rec-gap-no-skills")),
  ).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByTestId("rec-gap-dialog")).toHaveCount(0);

  const title = await cards.first().getByTestId("rec-title").innerText();
  // U4 (TDD §7.9, design doc §Z): hiding is reversible, so the server is asked only when the
  // undo window ends; a reload before that drops the pending action like a closed tab.
  const dismissed = page.waitForResponse(
    (r) =>
      r.request().method() === "POST" && /\/recommendations\/[^/]+\/dismiss$/.test(r.url()),
    { timeout: 20_000 },
  );
  await cards.first().getByTestId("rec-dismiss").click();
  await expect(page.getByText("Rekomendasi disembunyikan")).toBeVisible();
  await expect(
    page.getByTestId("rec-title").filter({ hasText: title }),
  ).toHaveCount(0);

  // A reload asks the server again: the dismissed job stays hidden.
  expect((await dismissed).ok()).toBe(true);
  await page.reload();
  await expect(cards.first()).toBeVisible({ timeout: 20_000 });
  await expect(
    page.getByTestId("rec-title").filter({ hasText: title }),
  ).toHaveCount(0);

  // The strictest filter leaves a profile without skills with nothing to show.
  await page.getByTestId("rec-min-score").getByRole("button", { name: "70 ke atas" }).click();
  await expect(page).toHaveURL(/min_score=70/);
  await expect(page.getByText("Tidak ada rekomendasi dengan skor 70 ke atas")).toBeVisible();
  await page.getByRole("button", { name: "Tampilkan semua skor" }).click();
  await expect(cards.first()).toBeVisible();
});

// Recommendations are for seekers only: the employer area guard refuses the page.
test("TC-AI-601 the recommendations page is refused to an employer", async ({
  page,
}) => {
  await page.goto("/login");
  await page.getByLabel("Email").fill("employer@findme.local");
  await page.getByLabel("Kata sandi").fill("DemoPass123!");
  await submitLogin(page, () => page.getByRole("button", { name: "Masuk" }).last().click());
  await expect(page).toHaveURL(/\/employer/);
  await page.goto("/seeker/recommendations");
  await expect(page.getByText("Akses ditolak")).toBeVisible();
});
