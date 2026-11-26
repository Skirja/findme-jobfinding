import { expect, test, type Browser, type Page } from "@playwright/test";
import { submitLogin, submitRegister } from "../support/ratelimit";

// S17 (ADR-0029): the S1 seed has admin@findme.local (role admin) and seeker@findme.local.
// Every seeded password is DemoPass123!. The accounts, the organization and the job acted on
// here are created by the test, so the seeded data stays as it is for the other journeys.
const SEED_PASSWORD = "DemoPass123!";
const ADMIN = "admin@findme.local";
const PASSWORD = "SecurePass123!";

function stamp(): string {
  return `${Date.now()}${Math.floor(Math.random() * 1000)}`;
}

async function login(
  page: Page,
  email: string,
  password: string,
  home: RegExp,
) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Kata sandi").fill(password);
  await submitLogin(page, () => page.getByRole("button", { name: "Masuk" }).last().click());
  await expect(page).toHaveURL(home);
}

async function register(
  page: Page,
  role: RegExp,
  name: string,
  email: string,
  area: string,
) {
  await page.goto("/register");
  await page.getByLabel(role).check();
  await page.getByLabel("Nama lengkap").fill(name);
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Kata sandi", { exact: true }).fill(PASSWORD);
  await page.getByLabel(/17 tahun/).check();
  await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
  await submitRegister(page, () => page.getByRole("button", { name: "Buat akun" }).click());
  // U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
  await page.getByRole("link", { name: "Lanjutkan", exact: true }).click();
  await expect(page).toHaveURL(new RegExp(`/${area}$`));
}

async function adminPage(browser: Browser): Promise<Page> {
  const ctx = await browser.newContext();
  const page = await ctx.newPage();
  await login(page, ADMIN, SEED_PASSWORD, /\/admin\/dashboard$/);
  return page;
}

// TC-ADMIN-701, TC-ADMIN-702: a non-admin gets the forbidden state; the admin lands on the
// dashboard, whose revenue (S18, ADR-0030 §6) is in rupiah while Payment answers.
test("TC-ADMIN-701 admin area is for admins only", async ({
  page,
  browser,
}) => {
  await login(page, "seeker@findme.local", SEED_PASSWORD, /\/seeker/);
  await page.goto("/admin/users");
  await expect(
    page.getByRole("heading", { name: "Akses ditolak" }),
  ).toBeVisible();
  await expect(page.getByTestId("admin-users")).toHaveCount(0);

  const admin = await adminPage(browser);
  await expect(admin.getByTestId("kpi-total_users")).toBeVisible({
    timeout: 15_000,
  });
  await expect(admin.getByTestId("kpi-revenue_this_month")).toContainText("Rp");
  await admin.context().close();
});

// TC-ADMIN-702, 703, 704, 706: the admin finds a new seeker by email, suspends the account
// (the seeker can no longer sign in), then restores it (the seeker signs in again). Both
// actions are in the moderation log.
test("TC-ADMIN-704 suspend and restore an account", async ({ browser }) => {
  test.setTimeout(120_000);
  const email = `e2e-admin-seeker-${stamp()}@example.test`;
  const seekerCtx = await browser.newContext();
  const seeker = await seekerCtx.newPage();
  await register(seeker, /Pencari kerja/, "Seeker Moderasi", email, "seeker");
  await seekerCtx.close();

  const admin = await adminPage(browser);
  await admin.goto("/admin/users");
  await admin.getByTestId("users-q").fill(email);
  await admin.getByTestId("users-apply").click();
  const row = admin.getByTestId("admin-user-row").filter({ hasText: email });
  await expect(row).toHaveCount(1, { timeout: 15_000 });
  await row.getByRole("link", { name: email }).click();
  await expect(admin).toHaveURL(/\/admin\/users\/[0-9a-f-]{36}$/);
  await expect(admin.getByTestId("user-status")).toHaveText("Aktif");

  // FR-704: the form checks the bounds before anything is sent.
  await admin.getByTestId("user-action-suspend").click();
  const dialog = admin.getByTestId("user-action-dialog");
  await dialog.getByTestId("action-duration").fill("400");
  await dialog.getByTestId("action-submit").click();
  await expect(dialog.getByText("Isi alasan.")).toBeVisible();
  await expect(dialog.getByText("Durasi 1–365 hari.")).toBeVisible();
  await dialog.getByTestId("action-reason").fill("Spam berulang di pesan");
  await dialog.getByTestId("action-duration").fill("3");
  await dialog.getByTestId("action-submit").click();
  await expect(admin.getByText("Akun ditangguhkan.")).toBeVisible();
  await expect(admin.getByTestId("user-status")).toHaveText("Ditangguhkan");
  await expect(admin.getByTestId("user-reason")).toHaveText(
    "Spam berulang di pesan",
  );

  // The suspended seeker cannot sign in.
  const blockedCtx = await browser.newContext();
  const blocked = await blockedCtx.newPage();
  await blocked.goto("/login");
  await blocked.getByLabel("Email").fill(email);
  await blocked.getByLabel("Kata sandi").fill(PASSWORD);
  await submitLogin(blocked, () => blocked.getByRole("button", { name: "Masuk" }).last().click());
  await expect(
    blocked.getByText("Akun ini ditangguhkan atau tidak tersedia lagi."),
  ).toBeVisible();
  await blockedCtx.close();

  // FR-706: restore, and the seeker signs in again.
  await admin.getByTestId("user-action-restore").click();
  await dialog.getByTestId("action-submit").click();
  await expect(admin.getByText("Akun dipulihkan.")).toBeVisible();
  await expect(admin.getByTestId("user-status")).toHaveText("Aktif");
  const againCtx = await browser.newContext();
  await login(await againCtx.newPage(), email, PASSWORD, /\/seeker/);
  await againCtx.close();

  // FR-721: both actions are logged for this account, newest first.
  await admin.getByTestId("user-logs-link").click();
  await expect(admin).toHaveURL(/\/admin\/logs\?/);
  const entries = admin.getByTestId("log-entry");
  await expect(entries).toHaveCount(2, { timeout: 15_000 });
  await expect(entries.nth(0).getByTestId("log-action")).toHaveText("Pulihkan");
  await expect(entries.nth(1).getByTestId("log-action")).toHaveText(
    "Tangguhkan",
  );
  // Known status values show as their labels, not as stored
  // ("active" -> "suspended"). The arrow between them is an icon (Q3,
  // ADR-0035: axe cannot decide the contrast of a symbol glyph); screen
  // readers hear "menjadi".
  await expect(entries.nth(1)).toContainText(
    /Status: Aktif\s*menjadi\s*Ditangguhkan/,
  );
  await admin.context().close();
});

// TC-ADMIN-708, 709, 711, 713, 721: an employer requests verification and publishes a job;
// the admin verifies the organization from the queue and removes the job; both decisions are
// in the log.
test("TC-ADMIN-709 verify an organization and remove a job", async ({
  browser,
}) => {
  test.setTimeout(180_000);
  const tag = stamp();
  const company = `E2E Moderasi ${tag}`;
  const title = `Admin Moderation Intern ${tag}`;
  const employerCtx = await browser.newContext();
  const employer = await employerCtx.newPage();
  await register(
    employer,
    /Pemberi kerja/,
    "E2E Moderated Owner",
    `e2e-admin-owner-${tag}@example.test`,
    "employer",
  );
  await employer.goto("/employer/organization");
  await employer.getByLabel("Nama", { exact: true }).fill(company);
  await employer.getByLabel("Industri").fill("Teknologi");
  await employer.getByRole("button", { name: "Buat organisasi" }).click();
  await expect(employer.getByText("Langkah 2 dari 2")).toBeVisible();
  await employer.getByRole("button", { name: "Selesai" }).click();
  await employer.getByRole("button", { name: "Ajukan verifikasi" }).click();
  await expect(
    employer.locator("#verification").getByText("Sedang ditinjau"),
  ).toBeVisible();

  // A published job (free trial).
  await employer.goto("/employer/billing");
  await employer
    .getByRole("listitem")
    .filter({ has: employer.getByRole("heading", { name: "Starter" }) })
    .getByRole("button", { name: "Coba gratis 14 hari" })
    .click();
  await employer.getByRole("button", { name: "Mulai uji coba" }).click();
  await expect(employer.getByText("Uji coba Starter dimulai.")).toBeVisible();
  await employer.goto("/employer/jobs/new");
  await employer.getByLabel("Judul lowongan").fill(title);
  await employer
    .getByLabel("Deskripsi pekerjaan")
    .fill(
      "Membantu tim produk menguji fitur baru dan menulis laporan mingguan.",
    );
  await employer.getByLabel("Kota").fill("Jakarta");
  await employer.getByRole("button", { name: "Simpan draf" }).click();
  await expect(employer).toHaveURL(/\/employer\/jobs\/[0-9a-f-]{36}$/);
  await employer
    .getByRole("button", { name: "Terbitkan", exact: true })
    .click();
  await employer
    .getByRole("dialog")
    .getByRole("button", { name: "Terbitkan sekarang" })
    .click();
  await expect(employer.getByText("sudah terbit")).toBeVisible();

  // FR-708, FR-709: the queue shows the submitted profile; verify with a note.
  const admin = await adminPage(browser);
  await admin.goto("/admin/organizations?type=company");
  const card = admin.getByTestId("org-review").filter({ hasText: company });
  await expect(card).toHaveCount(1, { timeout: 15_000 });
  await expect(card.getByText("Teknologi")).toBeVisible();
  await card.getByTestId("org-verify").click();
  const orgDialog = admin.getByTestId("org-decision-dialog");
  await orgDialog.getByTestId("decision-note").fill("Profil lengkap");
  await orgDialog.getByTestId("decision-submit").click();
  await expect(admin.getByText(`${company} terverifikasi.`)).toBeVisible();
  await expect(card).toHaveCount(0);

  // FR-711, FR-713: remove the job; the reason is required.
  await admin.goto("/admin/jobs");
  const job = admin.getByTestId("admin-job-row").filter({ hasText: title });
  await expect(job).toHaveCount(1, { timeout: 15_000 });
  await job.getByTestId("job-remove").click();
  const jobDialog = admin.getByTestId("job-remove-dialog");
  await expect(jobDialog.getByTestId("remove-notify")).toBeChecked();
  await expect(
    jobDialog.getByRole("textbox", { name: "Alasan" }),
  ).toBeVisible();
  await jobDialog.getByTestId("remove-submit").click();
  await expect(jobDialog.getByText("Isi alasan.")).toBeVisible();
  await jobDialog
    .getByTestId("remove-reason")
    .fill("Konten tidak sesuai kebijakan");
  await jobDialog.getByTestId("remove-submit").click();
  await expect(
    admin.getByText("Lowongan dihapus dari daftar publik."),
  ).toBeVisible();
  await expect(job.getByTestId("job-moderation")).toHaveText("Dihapus");
  await expect(job.getByTestId("job-remove")).toHaveCount(0);

  // FR-721: the job removal is the newest job entry of the log.
  await admin.goto("/admin/logs?entity_type=job");
  const entry = admin.getByTestId("log-entry").first();
  await expect(entry.getByTestId("log-action")).toHaveText("Tolak", {
    timeout: 15_000,
  });
  await expect(entry).toContainText("Konten tidak sesuai kebijakan");
  await admin.goto("/admin/logs?entity_type=organization&action=verify");
  await expect(admin.getByTestId("log-entry").first()).toContainText(
    "Profil lengkap",
  );

  await admin.context().close();
  await employerCtx.close();
});
