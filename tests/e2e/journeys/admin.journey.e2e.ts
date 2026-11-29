import { expect, test, type Locator, type Page } from "@playwright/test";
import {
  ADMIN,
  applyToOpenJob,
  createOrganization,
  expectSearchSettled,
  login,
  newPage,
  openJobFromSearch,
  PASSWORD,
  publishJob,
  register,
  SEED_PASSWORD,
  setApplicantStatus,
  stamp,
  startTrial,
  submitThroughRateLimit,
  uniqueEmail,
  uploadResume,
} from "./support";

// Q1 admin journey (ADR-0033), run on the desktop and the mobile project: verify organization →
// moderate job → handle report → manage plan → CMS post → review moderation → user
// suspend/restore. The company, its job, the seeker (who applies, is offered, reviews the
// company and reports the job), the plan and the article are created by the journey; the
// admin is the seeded admin@findme.local.

test("TC-Q1-ADMIN full admin journey", { tag: "@TC-UX-701" }, async ({ page, browser }) => {
  test.setTimeout(480_000);
  const tag = stamp();
  const word = `rajawali${tag.slice(-7)}`;
  const title = `Operasional ${word} Magang`;
  const company = `E2E Q1 Admin Co ${tag}`;
  const seekerName = `Q1 Pengulas ${tag}`;
  const seekerEmail = uniqueEmail("admin-seeker");
  const reviewBody = `Mentor sabar dan proyek nyata setiap minggu ${word}.`;
  const reportText = `Gaji tidak masuk akal ${tag}`;

  // An employer asks for verification and publishes a job.
  const employer = await newPage(browser);
  await register(
    employer,
    "employer",
    "Q1 Pemilik Dimoderasi",
    uniqueEmail("admin-employer"),
  );
  await createOrganization(employer, "employer", company, "Logistik");
  await employer.getByRole("button", { name: "Selesai" }).click();
  await employer.getByRole("button", { name: "Ajukan verifikasi" }).click();
  await expect(
    employer.locator("#verification").getByText("Sedang ditinjau"),
  ).toBeVisible();
  await employer.getByRole("link", { name: "Lihat halaman publik" }).click();
  await expect(
    employer.getByRole("heading", { name: company, level: 1 }),
  ).toBeVisible();
  const orgPath = new URL(employer.url()).pathname;
  const reviewsPath = `${orgPath}/reviews`;
  const bySlug = await employer.request.get(
    `/api/v1/organizations/by-slug/${orgPath.split("/").pop()}`,
  );
  expect(bySlug.status()).toBe(200);
  const orgId = ((await bySlug.json()) as { data: { id: string } }).data.id;
  await startTrial(employer);
  await publishJob(employer, "employer", title, "Surabaya");

  // A seeker applies, is offered the internship, reviews the company and reports the job.
  const seeker = await newPage(browser);
  await register(seeker, "seeker", seekerName, seekerEmail);
  await uploadResume(seeker, "cv-pengulas.pdf", [seekerName]);
  await openJobFromSearch(seeker, word, title);
  await applyToOpenJob(seeker, "Saya siap belajar operasional gudang.");
  await employer.goto("/employer/jobs");
  await employer.getByTestId("applicants-link").first().click();
  await setApplicantStatus(employer, seekerName, "offered");
  await seeker.goto(reviewsPath);
  await seeker.getByTestId("review-star-rating_overall-5").click();
  await seeker.getByTestId("review-star-rating_culture-4").click();
  await seeker.getByTestId("review-star-rating_compensation-4").click();
  await seeker.getByTestId("review-star-rating_work_life_balance-5").click();
  await seeker.getByTestId("review-body-input").fill(reviewBody);
  await seeker.getByTestId("review-submit").click();
  await expect(seeker.getByTestId("review-sent")).toBeVisible();
  await openJobFromSearch(seeker, word, title);
  await seeker.getByTestId("report-open").click();
  const report = seeker.getByTestId("report-dialog");
  await report.getByTestId("report-reason-fraud").click();
  await report.getByTestId("report-description").fill(reportText);
  await report.getByTestId("report-submit").click();
  await expect(
    seeker.getByText("Terima kasih, laporanmu terkirim."),
  ).toBeVisible();

  // FR-701, FR-702: the admin dashboard.
  await login(page, ADMIN, SEED_PASSWORD, /\/admin\/dashboard$/);
  await expect(page.getByTestId("kpi-total_users")).toBeVisible({
    timeout: 15_000,
  });

  // FR-708, FR-709: verify the organization from the queue.
  const org = await findInVerificationQueue(page, company);
  await org.getByTestId("org-verify").click();
  const orgDialog = page.getByTestId("org-decision-dialog");
  await orgDialog.getByTestId("decision-note").fill(`Dokumen lengkap ${tag}`);
  await orgDialog.getByTestId("decision-submit").click();
  await expect(page.getByText(`${company} terverifikasi.`)).toBeVisible();
  await employer.goto("/employer/organization");
  await expect(
    employer.locator("#verification").getByTestId("verified-badge"),
  ).toBeVisible();

  // FR-714, FR-715: handle the report with a warning.
  await page.goto("/admin/reports?status=pending&target_type=job");
  const reportRow = page
    .getByTestId("admin-report-row")
    .filter({ hasText: reportText });
  await expect(reportRow).toHaveCount(1, { timeout: 15_000 });
  await reportRow.getByTestId("report-resolve").click();
  const resolve = page.getByTestId("report-resolve-dialog");
  await resolve.getByTestId("resolve-action").selectOption("warn");
  await resolve.getByTestId("resolve-note").fill(`Peringatan ${tag}`);
  await resolve.getByTestId("resolve-submit").click();
  await expect(
    page.getByText("Laporan ditangani: Beri peringatan."),
  ).toBeVisible();

  // FR-711, FR-713: moderate the job: remove it from the public listing.
  await page.goto(`/admin/jobs?organization_id=${orgId}`);
  const job = page.getByTestId("admin-job-row").filter({ hasText: title });
  await expect(job).toHaveCount(1, { timeout: 15_000 });
  await job.getByTestId("job-remove").click();
  const jobDialog = page.getByTestId("job-remove-dialog");
  await jobDialog
    .getByTestId("remove-reason")
    .fill("Konten tidak sesuai kebijakan");
  await jobDialog.getByTestId("remove-submit").click();
  await expect(
    page.getByText("Lowongan dihapus dari daftar publik."),
  ).toBeVisible();
  await expect(job.getByTestId("job-moderation")).toHaveText("Dihapus");
  // Search pages are cached for up to 10 s (ADR-0035 decision 12), and this run searched the
  // same word above while the job was listed: the removal shows once that page expires.
  const visitor = await newPage(browser);
  await expect(async () => {
    await visitor.goto(`/jobs?q=${word}`);
    await expectSearchSettled(visitor);
    await expect(visitor.getByRole("link", { name: title })).toHaveCount(0, {
      timeout: 3_000,
    });
  }).toPass({ timeout: 30_000 });

  // FR-719: create a plan, stop offering it, delete it.
  const planName = `Q1 ${tag.slice(-6)}`;
  const planSlug = `q1-plan-${tag}`;
  await page.goto("/admin/billing/plans");
  await page.getByTestId("plan-new").click();
  const plan = page.getByTestId("plan-dialog");
  await plan.getByTestId("plan-name").fill(planName);
  await plan.getByTestId("plan-slug").fill(planSlug);
  await plan.getByTestId("plan-price").fill("150000");
  await plan.getByTestId("plan-duration").fill("30");
  await plan.getByTestId("plan-posts").fill("3");
  await plan.getByTestId("plan-features").fill("3 lowongan\nDukungan email");
  await plan.getByTestId("plan-submit").click();
  await expect(page.getByText(`Paket ${planName} dibuat.`)).toBeVisible();
  const planRow = page
    .getByTestId("admin-plan-row")
    .filter({ hasText: planSlug });
  await expect(planRow.getByTestId("plan-active")).toHaveText("Ditawarkan");
  await planRow.getByTestId("plan-edit").click();
  await plan.getByTestId("plan-is_active").click();
  await plan.getByTestId("plan-submit").click();
  await expect(page.getByText(`Paket ${planName} disimpan.`)).toBeVisible();
  await expect(planRow.getByTestId("plan-active")).toHaveText(
    "Tidak ditawarkan",
  );
  await planRow.getByTestId("plan-delete").click();
  await page.getByTestId("plan-delete-confirm").click();
  await expect(page.getByText(`Paket ${planName} dihapus.`)).toBeVisible();

  // FR-720, FR-1001, FR-1002: publish a blog post and read it publicly.
  const postSlug = `q1-artikel-${tag}`;
  const postTitle = `Tips magang pertama ${tag}`;
  await page.goto("/admin/cms/new");
  await page.getByTestId("cms-title").fill(postTitle);
  await page.getByTestId("cms-slug").fill(postSlug);
  await page.getByTestId("cms-field-type").selectOption("blog");
  await page.getByTestId("cms-field-category").selectOption("internship");
  await page
    .getByTestId("cms-body")
    .fill("# Bersiap\n\nKenali tim **lebih awal**.");
  await page.getByTestId("cms-save").click();
  await expect(page.getByText("Konten dibuat.")).toBeVisible();
  await page.getByTestId("cms-publish").click();
  await expect(page.getByText("Konten diterbitkan.")).toBeVisible();
  await visitor.goto(`/blog/${postSlug}`);
  await expect(
    visitor.getByRole("heading", { level: 1, name: postTitle }),
  ).toBeVisible();
  await expect(
    visitor.getByTestId("markdown-preview").locator("strong"),
  ).toHaveText("lebih awal");

  // FR-1104: approve the pending review; it becomes public.
  await page.goto(`/admin/reviews?organization_id=${orgId}`);
  const review = page
    .getByTestId("admin-review-row")
    .filter({ hasText: reviewBody });
  await expect(review).toHaveCount(1, { timeout: 15_000 });
  await review.getByTestId("review-approve").click();
  await expect(page.getByText("Ulasan disetujui.")).toBeVisible();
  await visitor.goto(reviewsPath);
  await expect(visitor.getByTestId("review-count")).toHaveText("1 ulasan");
  await expect(
    visitor.getByTestId("review-card").filter({ hasText: reviewBody }),
  ).toHaveCount(1);

  // FR-704, FR-706: suspend the seeker (who can no longer sign in), then restore the account.
  await page.goto("/admin/users");
  await page.getByTestId("users-q").fill(seekerEmail);
  await page.getByTestId("users-apply").click();
  const user = page
    .getByTestId("admin-user-row")
    .filter({ hasText: seekerEmail });
  await expect(user).toHaveCount(1, { timeout: 15_000 });
  await user.getByRole("link", { name: seekerEmail }).click();
  await page.getByTestId("user-action-suspend").click();
  const action = page.getByTestId("user-action-dialog");
  await action.getByTestId("action-reason").fill("Laporan palsu berulang");
  await action.getByTestId("action-duration").fill("3");
  await action.getByTestId("action-submit").click();
  await expect(page.getByText("Akun ditangguhkan.")).toBeVisible();
  // A finger leaves no hover behind. At 320 px the toast opens under the pointer that pressed
  // the dialog button, and a toast under a resting mouse never times out (it pauses on hover),
  // so it would keep covering "Pulihkan" at the end of the page. The pointer moves off, as a
  // tap would, and the toast closes on its own.
  await page.mouse.move(0, 0);
  await expect(page.getByTestId("user-status")).toHaveText("Ditangguhkan");
  const blocked = await newPage(browser);
  await blocked.goto("/login");
  await blocked.getByLabel("Email").fill(seekerEmail);
  await blocked.getByLabel("Kata sandi").fill(PASSWORD);
  const refused = await submitThroughRateLimit(
    blocked,
    "/api/v1/auth/login",
    () => blocked.getByRole("button", { name: "Masuk" }).last().click(),
  );
  expect(refused.status()).toBe(403);
  await expect(
    blocked.getByText("Akun ini ditangguhkan atau tidak tersedia lagi."),
  ).toBeVisible();
  await page.getByTestId("user-action-restore").click();
  await action.getByTestId("action-submit").click();
  await expect(page.getByText("Akun dipulihkan.")).toBeVisible();
  await expect(page.getByTestId("user-status")).toHaveText("Aktif");
  await login(blocked, seekerEmail, PASSWORD, /\/seeker/);

  // FR-721: the decisions are in the moderation log.
  await page.goto("/admin/logs?entity_type=organization&action=verify");
  await expect(
    page.getByTestId("log-entry").filter({ hasText: `Dokumen lengkap ${tag}` }),
  ).toHaveCount(1, {
    timeout: 15_000,
  });

  for (const p of [employer, seeker, visitor, blocked])
    await p.context().close();
});

/**
 * The verification queue lists the oldest request first, 20 per page, so on a used database
 * the journey's company can be on any page: walk the pages until its card shows up. Other
 * workers (the other viewport, the stack admin tests) verify organizations of the same queue
 * meanwhile, and a row removed from an earlier page moves the company one page back, past the
 * walker, or leaves the page after the last empty: a walk that misses it starts again from
 * the first page until the time runs out.
 */
async function findInVerificationQueue(
  page: Page,
  company: string,
): Promise<Locator> {
  const cards = page.getByTestId("org-review");
  const org = cards.filter({ hasText: company });
  await expect(async () => {
    for (let n = 1; ; n++) {
      await page.goto(`/admin/organizations?type=company&page=${n}`);
      await expect(cards.first()).toBeVisible({ timeout: 15_000 });
      if ((await org.count()) === 1) return;
      const next = page
        .getByRole("navigation", { name: "Halaman", exact: true })
        .getByRole("button", { name: "Berikutnya" });
      const more = (await next.count()) === 1 && (await next.isEnabled());
      expect(more, `${company} is not in the verification queue`).toBe(true);
    }
  }).toPass({ timeout: 90_000 });
  return org;
}
