import { expect, test, type Browser, type Page } from "@playwright/test";
import { submitLogin, submitRegister } from "../support/ratelimit";

// S20 (ADR-0032): company reviews. The test seeds its own employer, company, job and seeker
// (unique per run) through the UI; the S1 seed has admin@findme.local with DemoPass123!.
const PASSWORD = "SecurePass123!";
const SEED_PASSWORD = "DemoPass123!";
const ADMIN = "admin@findme.local";

function uniqueEmail(tag: string): string {
  return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

/** A minimal one-page PDF that passes the magic-byte check. */
function makePdf(text: string): Buffer {
  const content = `BT /F1 12 Tf 72 760 Td (${text}) Tj ET`;
  const objs = [
    "<< /Type /Catalog /Pages 2 0 R >>",
    "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
    "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
    `<< /Length ${content.length} >>\nstream\n${content}\nendstream`,
    "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
  ];
  let out = "%PDF-1.4\n";
  const offsets: number[] = [];
  objs.forEach((o, i) => {
    offsets.push(out.length);
    out += `${i + 1} 0 obj\n${o}\nendobj\n`;
  });
  const xref = out.length;
  out += `xref\n0 ${objs.length + 1}\n0000000000 65535 f \n`;
  for (const off of offsets)
    out += `${String(off).padStart(10, "0")} 00000 n \n`;
  out += `trailer\n<< /Size ${objs.length + 1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`;
  return Buffer.from(out, "latin1");
}

async function register(
  page: Page,
  role: RegExp,
  name: string,
  email: string,
  home: RegExp,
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
  await expect(page).toHaveURL(home);
}

async function adminPage(browser: Browser): Promise<Page> {
  const page = await (await browser.newContext()).newPage();
  await page.goto("/login");
  await page.getByLabel("Email").fill(ADMIN);
  await page.getByLabel("Kata sandi").fill(SEED_PASSWORD);
  await submitLogin(page, () => page.getByRole("button", { name: "Masuk" }).last().click());
  await expect(page).toHaveURL(/\/admin\/dashboard$/);
  return page;
}

/**
 * An employer with a company and the Starter trial publishes one job; returns the company
 * name and the path of its public page.
 */
async function publishJob(
  page: Page,
  title: string,
): Promise<{ company: string; path: string }> {
  const company = `E2E Ulasan ${Date.now()}`;
  await register(
    page,
    /Pemberi kerja/,
    "E2E Recruiter",
    uniqueEmail("rev-owner"),
    /\/employer$/,
  );
  await page.goto("/employer/organization");
  await page.getByLabel("Nama", { exact: true }).fill(company);
  await page.getByRole("button", { name: "Buat organisasi" }).click();
  await expect(page.getByText("Langkah 2 dari 2")).toBeVisible();
  await page.getByRole("button", { name: "Selesai" }).click();
  await page.getByRole("link", { name: "Lihat halaman publik" }).click();
  await expect(
    page.getByRole("heading", { name: company, level: 1 }),
  ).toBeVisible();
  const path = new URL(page.url()).pathname;

  await page.goto("/employer/billing");
  const starter = page
    .getByRole("listitem")
    .filter({ has: page.getByRole("heading", { name: "Starter" }) });
  await starter.getByRole("button", { name: "Coba gratis 14 hari" }).click();
  await page.getByRole("button", { name: "Mulai uji coba" }).click();
  await expect(page.getByText("Uji coba Starter dimulai.")).toBeVisible();

  await page.goto("/employer/jobs/new");
  await page.getByLabel("Judul lowongan").fill(title);
  await page
    .getByLabel("Deskripsi pekerjaan")
    .fill(
      "Membangun antarmuka web bersama tim produk setiap minggu.\n- Svelte\n- TypeScript",
    );
  await page.getByLabel("Kota").fill("Jakarta");
  await page.getByRole("button", { name: "Simpan draf" }).click();
  await expect(page.getByText("Draf lowongan dibuat")).toBeVisible();
  await page.getByRole("button", { name: "Terbitkan", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Terbitkan sekarang" })
    .click();
  await expect(page.getByText("sudah terbit")).toBeVisible();
  return { company, path };
}

/** Fills the review form: four star ratings, a title and the body. */
async function fillReview(page: Page, body: string) {
  await page.getByTestId("review-star-rating_overall-4").click();
  await page.getByTestId("review-star-rating_culture-5").click();
  await page.getByTestId("review-star-rating_compensation-3").click();
  await page.getByTestId("review-star-rating_work_life_balance-4").click();
  await page.getByTestId("review-title-input").fill("Magang yang bermakna");
  await page.getByTestId("review-body-input").fill(body);
}

// TC-REVIEW-1101 TC-REVIEW-1102 TC-REVIEW-1103 TC-REVIEW-1104: a seeker without an offer is
// refused; once offered they review the company once (a second review is refused); the
// pending review is not public until an admin approves it, which updates the rating summary
// at once; a rejection takes it off again. Campus pages have no reviews.
test("TC-REVIEW-1101 TC-REVIEW-1102 TC-REVIEW-1103 TC-REVIEW-1104 review, moderate and read", async ({
  page,
  browser,
}) => {
  test.setTimeout(180_000);
  const word = `beo${Date.now() % 100000}`;
  const title = `Magang Data ${word}`;
  const { company, path } = await publishJob(page, title);
  const reviewsPath = `${path}/reviews`;
  const body = `Mentor sabar dan proyek nyata setiap minggu ${word}.`;

  // The public profile links to the reviews of a company (FR-1102).
  await page.goto(path);
  await page.getByTestId("org-reviews-link").click();
  await expect(page).toHaveURL(new RegExp(`${reviewsPath}$`));
  await expect(
    page.getByRole("heading", { level: 1, name: `Ulasan ${company}` }),
  ).toBeVisible();
  // Another role than seeker sees neither the form nor the sign-in link.
  await expect(page.getByTestId("review-summary")).toBeVisible();
  await expect(page.getByTestId("review-form")).toHaveCount(0);
  await expect(page.getByTestId("review-sign-in")).toHaveCount(0);

  // A seeker applies to the job.
  const seeker = await (await browser.newContext()).newPage();
  await register(
    seeker,
    /Pencari kerja/,
    "E2E Pengulas",
    uniqueEmail("rev-seeker"),
    /\/seeker$/,
  );
  await seeker.goto("/seeker/profile");
  await seeker.getByLabel("Unggah CV").setInputFiles({
    name: "cv-ulasan.pdf",
    mimeType: "application/pdf",
    buffer: makePdf("E2E Pengulas"),
  });
  await expect(
    seeker.getByTestId("resume-list").getByText("cv-ulasan.pdf"),
  ).toBeVisible();
  await seeker.goto(`/jobs?q=${word}`);
  await seeker.getByRole("link", { name: title }).click();
  await seeker.getByTestId("apply-button").click();
  await seeker.getByTestId("apply-dialog").getByTestId("apply-submit").click();
  await expect(seeker.getByTestId("applied-state")).toBeVisible();

  // FR-1101: the form checks the ratings and the body before anything is sent.
  await seeker.goto(reviewsPath);
  await expect(seeker.getByTestId("review-form")).toBeVisible();
  await seeker.getByTestId("review-body-input").fill("Terlalu pendek");
  await seeker.getByTestId("review-submit").click();
  await expect(
    seeker.getByText("Pilih 1 sampai 5 bintang.").first(),
  ).toBeVisible();
  await expect(
    seeker.getByText("Tulis 20 sampai 5000 karakter."),
  ).toBeVisible();

  // FR-1101: without an offered application the server refuses (403) and the message
  // replaces the form.
  await fillReview(seeker, body);
  await seeker.getByTestId("review-submit").click();
  await expect(seeker.getByTestId("review-blocked")).toHaveAttribute(
    "data-reason",
    "not_eligible",
  );
  await expect(
    seeker.getByText(/Hanya orang yang pernah magang atau bekerja/),
  ).toBeVisible();
  await expect(seeker.getByTestId("review-form")).toHaveCount(0);

  // The employer makes an offer.
  await page.goto("/employer/jobs");
  await page.getByTestId("applicants-link").first().click();
  const row = page.getByTestId("applicant-row");
  await expect(row).toHaveCount(1);
  await row.getByTestId("status-menu").click();
  await page
    .locator('[data-testid="status-option"][data-status="offered"]')
    .click();
  await page.getByTestId("status-confirm").click();
  await expect(row.getByTestId("application-status")).toHaveAttribute(
    "data-status",
    "offered",
  );

  // FR-1101: now the review is accepted and waits for moderation.
  await seeker.reload();
  await fillReview(seeker, body);
  await seeker.getByTestId("review-submit").click();
  await expect(seeker.getByTestId("review-sent")).toBeVisible();
  await expect(
    seeker.getByText(/akan tampil setelah dimoderasi/),
  ).toBeVisible();

  // One review per company: a second one is refused (409).
  await seeker.reload();
  await fillReview(seeker, `${body} Lagi.`);
  await seeker.getByTestId("review-submit").click();
  await expect(seeker.getByTestId("review-blocked")).toHaveAttribute(
    "data-reason",
    "duplicate",
  );

  // FR-1102: a pending review is not public; visitors get a sign-in link and no "Report".
  const visitor = await (await browser.newContext()).newPage();
  await visitor.goto(reviewsPath);
  await expect(visitor.getByTestId("review-count")).toHaveText("0 ulasan");
  await expect(visitor.getByTestId("review-average-overall")).toHaveText("—");
  await expect(visitor.getByText("Belum ada ulasan")).toBeVisible();
  await expect(visitor.getByTestId("review-sign-in")).toBeVisible();
  await expect(visitor.getByTestId("review-card")).toHaveCount(0);

  // FR-1104: the admin finds it in the pending queue and approves it.
  const admin = await adminPage(browser);
  await admin.getByRole("link", { name: "Ulasan perusahaan" }).click();
  await expect(admin).toHaveURL(/\/admin\/reviews$/);
  await expect(admin.getByTestId("review-tab-pending")).toHaveAttribute(
    "aria-current",
    "page",
  );
  const pending = admin
    .getByTestId("admin-review-row")
    .filter({ hasText: body });
  await expect(pending).toHaveCount(1);
  await expect(pending.getByTestId("review-status")).toHaveText("Menunggu");
  await expect(pending.getByTestId("review-public-link")).toHaveAttribute(
    "href",
    new RegExp(`${reviewsPath}$`),
  );
  await expect(pending.getByTestId("review-author-link")).toHaveAttribute(
    "href",
    /\/admin\/users\/[0-9a-f-]{36}$/,
  );
  // The company filter keeps the queue to this company.
  await pending.getByTestId("review-org-filter-link").click();
  await expect(admin).toHaveURL(/organization_id=[0-9a-f-]{36}/);
  await expect(admin.getByTestId("reviews-org-filter")).toContainText(company);
  await admin
    .getByTestId("admin-review-row")
    .filter({ hasText: body })
    .getByTestId("review-approve")
    .click();
  await expect(admin.getByText("Ulasan disetujui.")).toBeVisible();
  await expect(
    admin.getByTestId("admin-review-row").filter({ hasText: body }),
  ).toHaveCount(0);

  // FR-1102, FR-1103: the approved review is public and the summary is updated at once.
  await visitor.reload();
  const card = visitor.getByTestId("review-card").filter({ hasText: body });
  await expect(card).toHaveCount(1);
  await expect(card.getByTestId("review-title")).toHaveText(
    "Magang yang bermakna",
  );
  await expect(card).toContainText("Mantan magang/karyawan terverifikasi");
  await expect(card).not.toContainText("E2E Pengulas");
  await expect(visitor.getByTestId("review-count")).toHaveText("1 ulasan");
  await expect(visitor.getByTestId("review-average-overall")).toHaveText("4,0");
  await expect(
    visitor
      .getByTestId("review-distribution-4")
      .getByTestId("review-distribution-count"),
  ).toHaveText("1");
  await expect(
    visitor
      .getByTestId("review-distribution-5")
      .getByTestId("review-distribution-count"),
  ).toHaveText("0");
  await expect(
    visitor
      .getByTestId("review-category-rating_culture")
      .getByTestId("review-category-average"),
  ).toHaveText("5,0");
  await expect(
    visitor
      .getByTestId("review-category-rating_compensation")
      .getByTestId("review-category-average"),
  ).toHaveText("3,0");
  await expect(
    visitor
      .getByTestId("review-category-rating_work_life_balance")
      .getByTestId("review-category-average"),
  ).toHaveText("4,0");
  await expect(card.getByTestId("report-open")).toHaveCount(0);

  // Signed-in users may report a review (ADR-0030 §10).
  await page.goto(reviewsPath);
  await expect(
    page
      .getByTestId("review-card")
      .filter({ hasText: body })
      .getByTestId("report-open"),
  ).toBeVisible();

  // The English route.
  await visitor.goto(`/en${reviewsPath}`);
  await expect(
    visitor.getByRole("heading", { level: 1, name: `Reviews of ${company}` }),
  ).toBeVisible();
  await expect(visitor.getByTestId("review-count")).toHaveText("1 review");

  // FR-1104: rejecting the approved review takes it off the page and out of the summary.
  await admin.goto("/admin/reviews?status=approved");
  const approved = admin
    .getByTestId("admin-review-row")
    .filter({ hasText: body });
  await expect(approved.getByTestId("review-status")).toHaveText("Disetujui");
  await approved.getByTestId("review-reject").click();
  const dialog = admin.getByTestId("review-reject-dialog");
  await dialog.getByTestId("review-reject-submit").click();
  await expect(dialog.getByText("Isi alasan.")).toBeVisible();
  await dialog
    .getByTestId("review-reject-reason")
    .fill("Berisi informasi pribadi rekan kerja.");
  await dialog.getByTestId("review-reject-submit").click();
  await expect(admin.getByText("Ulasan ditolak.")).toBeVisible();
  await admin.getByTestId("review-tab-rejected").click();
  await expect(
    admin
      .getByTestId("admin-review-row")
      .filter({ hasText: body })
      .getByTestId("review-approve"),
  ).toBeVisible();

  await visitor.goto(reviewsPath);
  await expect(visitor.getByTestId("review-count")).toHaveText("0 ulasan");
  await expect(visitor.getByTestId("review-card")).toHaveCount(0);

  // A campus has no reviews.
  await visitor.goto("/organizations/universitas-demo-findme");
  await expect(visitor.getByText("Ilmu Komputer")).toBeVisible();
  await expect(visitor.getByTestId("org-reviews-link")).toHaveCount(0);
  await visitor.goto("/organizations/universitas-demo-findme/reviews");
  await expect(visitor.getByTestId("reviews-not-found")).toBeVisible();
  await visitor.goto(`/organizations/tidak-ada-${word}/reviews`);
  await expect(visitor.getByTestId("reviews-not-found")).toBeVisible();

  await Promise.all([
    admin.context().close(),
    visitor.context().close(),
    seeker.context().close(),
  ]);
});
