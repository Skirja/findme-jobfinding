import { expect, test, type Page } from "@playwright/test";
import { submitRegister } from "../support/ratelimit";

const PASSWORD = "SecurePass123!";

function uniqueEmail(tag: string): string {
  return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

/** An employer with a company and the Starter trial publishes one job. */
async function publishJob(page: Page, title: string) {
  await page.goto("/register");
  await page.getByLabel(/Pemberi kerja/).check();
  await page.getByLabel("Nama lengkap").fill("E2E Search Owner");
  await page.getByLabel("Email").fill(uniqueEmail("search"));
  await page.getByLabel("Kata sandi", { exact: true }).fill(PASSWORD);
  await page.getByLabel(/17 tahun/).check();
  await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
  await submitRegister(page, () => page.getByRole("button", { name: "Buat akun" }).click());
  // U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
  await page.getByRole("link", { name: "Lanjutkan", exact: true }).click();
  await expect(page).toHaveURL(/\/employer$/);
  await page.goto("/employer/organization");
  await page
    .getByLabel("Nama", { exact: true })
    .fill(`E2E Search ${Date.now()}`);
  await page.getByRole("button", { name: "Buat organisasi" }).click();
  await expect(page.getByText("Langkah 2 dari 2")).toBeVisible();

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
      "Menganalisis data pencarian kerja bersama tim produk setiap minggu.\n- SQL\n- Dashboard",
    );
  await page.getByLabel("Kota").fill("Jakarta");
  // The salary sits on the "Kompensasi" step of the editor stepper (design doc §B.11).
  await page.getByRole("button", { name: "Lanjut: Detail" }).click();
  await page.getByRole("button", { name: "Lanjut: Kompensasi" }).click();
  await page.getByLabel("Gaji minimum").fill("4000000");
  await page.getByRole("button", { name: "Simpan draf" }).click();
  await expect(page.getByText("Draf lowongan dibuat")).toBeVisible();
  await page.getByRole("button", { name: "Terbitkan", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Terbitkan sekarang" })
    .click();
  await expect(page.getByText("sudah terbit")).toBeVisible();
}

// TC-JOB-311, TC-JOB-312, TC-JOB-315, TC-JOB-316, TC-JOB-318, TC-JOB-319, TC-JOB-320: a
// published job is found by an anonymous visitor (also with a typo), filtered, opened at its
// SEO URL with JSON-LD and a canonical link, counted once per day, and listed in the sitemap.
test("TC-JOB-311 anonymous search → detail with JSON-LD → sitemap", async ({
  page,
  browser,
}) => {
  const word = `zebrafinch${Date.now() % 100000}`;
  const title = `Analis ${word} Magang`;
  await publishJob(page, title);

  const visitor = await (await browser.newContext()).newPage();
  await visitor.goto("/jobs");
  await visitor.getByLabel("Kata kunci").fill(word);
  await visitor.getByRole("button", { name: "Cari", exact: true }).click();
  await expect(visitor).toHaveURL(new RegExp(`\\?q=${word}$`));
  const card = visitor.getByTestId("job-card").filter({ hasText: title });
  await expect(card).toHaveCount(1);

  // Typo tolerance (FR-318): one dropped letter still finds the title word.
  await visitor.goto(`/jobs?q=${word.replace("finch", "fnch")}`);
  await expect(
    visitor.getByTestId("job-card").filter({ hasText: title }),
  ).toHaveCount(1);

  // Filters (FR-312) live in the URL.
  await visitor.goto(`/jobs?q=${word}&employment_type=contract`);
  await expect(
    visitor.getByRole("heading", { name: "Tidak ada lowongan yang cocok" }),
  ).toBeVisible();
  await visitor.goto(
    `/jobs?q=${word}&employment_type=internship&location_city=jakarta`,
  );
  await expect(
    visitor.getByTestId("job-card").filter({ hasText: title }),
  ).toHaveCount(1);

  // Detail (FR-315, FR-316, FR-319) and its SEO tags.
  await visitor.getByRole("link", { name: title }).click();
  await expect(visitor).toHaveURL(/\/jobs\/analis-zebrafinch\d+-magang-/);
  const slug = new URL(visitor.url()).pathname.split("/").pop()!;
  await expect(
    visitor.getByRole("heading", { level: 1, name: title }),
  ).toBeVisible();
  await expect(visitor.getByTestId("job-views")).toContainText(
    "1 kali dilihat",
  );
  // S8 (FR-331) with UI-03 (U3, H-03): an anonymous visitor signs up as a job seeker to apply,
  // or logs in; both come back to this job through `next`.
  const next = encodeURIComponent(`/jobs/${slug}`);
  await expect(visitor.getByTestId("apply-register")).toHaveAttribute(
    "href",
    `/register?role=seeker&next=${next}`,
  );
  await expect(visitor.getByTestId("apply-login")).toHaveAttribute(
    "href",
    `/login?next=${next}`,
  );
  await expect(visitor.locator('link[rel="canonical"]')).toHaveAttribute(
    "href",
    new RegExp(`/jobs/${slug}$`),
  );
  const ld = JSON.parse(
    (await visitor
      .locator('script[type="application/ld+json"]')
      .textContent()) ?? "{}",
  );
  expect(ld["@type"]).toBe("JobPosting");
  expect(ld.title).toBe(title);
  expect(ld.hiringOrganization.name).toMatch(/^E2E Search /);
  await visitor.reload();
  await expect(visitor.getByTestId("job-views")).toContainText(
    "1 kali dilihat",
  );

  // Sitemap and robots (FR-320).
  const sitemap = await visitor.request.get("/sitemaps/jobs.xml");
  expect(sitemap.ok()).toBe(true);
  expect(await sitemap.text()).toContain(`/jobs/${slug}</loc>`);
  const robots = await (await visitor.request.get("/robots.txt")).text();
  expect(robots).toContain("Disallow: /api/");
  expect(robots).toMatch(/Sitemap: .*\/sitemap\.xml/);
});
