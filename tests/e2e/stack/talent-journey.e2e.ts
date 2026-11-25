import { expect, test, type Page } from "@playwright/test";
import { submitLogin, submitRegister } from "../support/ratelimit";

// S16 (ADR-0028): the seeds give talent.employer@findme.local the company "Nusantara Talenta"
// with a Pro plan (talent pool) and the active job "Data Analyst Intern"; employer@findme.local
// has no plan. Every seeded password is DemoPass123!.
const SEED_PASSWORD = "DemoPass123!";
const PASSWORD = "SecurePass123!";
const JOB = "Data Analyst Intern";

async function login(page: Page, email: string, password: string, home: RegExp) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Kata sandi").fill(password);
  await submitLogin(page, () => page.getByRole("button", { name: "Masuk" }).last().click());
  await expect(page).toHaveURL(home);
}

async function registerSeeker(page: Page, name: string, email: string) {
  await page.goto("/register");
  await page.getByLabel(/Pencari kerja/).check();
  await page.getByLabel("Nama lengkap").fill(name);
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Kata sandi", { exact: true }).fill(PASSWORD);
  await page.getByLabel(/17 tahun/).check();
  await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
  await submitRegister(page, () => page.getByRole("button", { name: "Buat akun" }).click());
  // U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
  await page.getByRole("link", { name: "Lanjutkan", exact: true }).click();
  await expect(page).toHaveURL(/\/seeker$/);
}

// TC-JOB-363: an employer whose plan has no talent pool sees the upgrade prompt.
test("TC-JOB-363 talent pool needs a plan with the talent pool", async ({ page }) => {
  await login(page, "employer@findme.local", SEED_PASSWORD, /\/employer/);
  await page.goto("/employer/talent");
  await expect(page.getByTestId("talent-upsell")).toBeVisible({ timeout: 15_000 });
  await expect(page.getByRole("link", { name: "Lihat paket" })).toBeVisible();
});

// TC-JOB-361, TC-JOB-362: a seeker opts in to the talent pool; an entitled employer finds
// them by name, sees the seeded candidates filtered by city, invites the seeker to a job, and
// the seeker accepts the invitation from the dashboard and lands on the job page.
test("TC-JOB-361 opt in, search, invite and accept", async ({ browser }) => {
  test.setTimeout(120_000);
  const stamp = `${Date.now()}${Math.floor(Math.random() * 1000)}`;
  const name = `Talenta E2E ${stamp}`;
  const seekerCtx = await browser.newContext();
  const seeker = await seekerCtx.newPage();
  await registerSeeker(seeker, name, `e2e-talent-${stamp}@example.test`);

  // FR-361: no invitation yet; the seeker opts in from the job preferences.
  await expect(seeker.getByTestId("invitations-empty")).toBeVisible({ timeout: 15_000 });
  await seeker.goto("/seeker/settings");
  const optIn = seeker.getByTestId("pref-talent-pool");
  await optIn.click();
  await expect(optIn).toBeChecked();
  await seeker
    .locator("form")
    .filter({ has: optIn })
    .getByRole("button", { name: "Simpan" })
    .click();
  await expect(seeker.getByText("Perubahan tersimpan.")).toBeVisible();

  const employerCtx = await browser.newContext();
  const employer = await employerCtx.newPage();
  await login(employer, "talent.employer@findme.local", SEED_PASSWORD, /\/employer/);
  await employer.goto("/employer/talent");
  // The seeded candidates: Siti lives in Jakarta Selatan, Budi in Bandung.
  await employer.getByTestId("talent-city").fill("Jakarta Selatan");
  await employer.getByTestId("talent-apply").click();
  const cards = employer.getByTestId("talent-candidate");
  await expect(cards.getByText("Siti Rahma")).toBeVisible({ timeout: 15_000 });
  await expect(cards.getByText("Budi Santoso")).toHaveCount(0);
  await employer.getByTestId("talent-reset").click();

  // The new seeker arrives through the profile event; poll the search by name.
  await employer.getByTestId("talent-q").fill(name);
  await expect(async () => {
    await employer.getByTestId("talent-apply").click();
    await expect(cards).toHaveCount(1, { timeout: 2_000 });
  }).toPass({ timeout: 30_000 });
  await expect(cards.first().getByTestId("talent-candidate-name")).toHaveText(name);

  // FR-362: invite to the seeded job.
  await cards.first().getByTestId("talent-invite").click();
  const dialog = employer.getByTestId("invite-dialog");
  await dialog.getByTestId("invite-submit").click();
  await expect(dialog.getByText("Pilih lowongan.")).toBeVisible();
  await dialog.getByTestId("invite-job").selectOption({ label: JOB });
  await dialog.getByTestId("invite-message").fill("Profilmu cocok untuk tim analitik kami.");
  await dialog.getByTestId("invite-submit").click();
  await expect(employer.getByText(`Undangan untuk ${name} terkirim.`)).toBeVisible();
  // A second invitation to the same job is the same invitation.
  await cards.first().getByTestId("talent-invite").click();
  await dialog.getByTestId("invite-job").selectOption({ label: JOB });
  await dialog.getByTestId("invite-submit").click();
  await expect(employer.getByText(`${name} sudah pernah diundang ke lowongan ini.`)).toBeVisible();

  // The seeker sees the invitation and accepts it.
  await seeker.goto("/seeker");
  const invitation = seeker.getByTestId("invitation").filter({ hasText: JOB });
  await expect(invitation).toBeVisible({ timeout: 15_000 });
  await expect(invitation.getByText("Diundang oleh Nusantara Talenta")).toBeVisible();
  await expect(invitation.getByText("Profilmu cocok untuk tim analitik kami.")).toBeVisible();
  await expect(invitation.getByTestId("invitation-status")).toHaveText("Baru");
  await invitation.getByTestId("invitation-apply").click();
  await expect(seeker).toHaveURL(/\/jobs\/data-analyst-intern-nusantara-talenta$/);
  await seeker.goto("/seeker");
  await expect(
    seeker.getByTestId("invitation").filter({ hasText: JOB }).getByTestId("invitation-status"),
  ).toHaveText("Diterima");

  await seekerCtx.close();
  await employerCtx.close();
});
