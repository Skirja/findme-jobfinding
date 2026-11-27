import { expect, test, type Browser, type Page } from "@playwright/test";
import { submitLogin } from "../support/ratelimit";

// U6 campus area and admin against the running stack (design doc §C U6). Each part keeps its
// own describe block and helpers; seeded data comes from services/*/seeds.

// ---- CMS (TC-UX-605, TC-UX-606; H-10, campus-admin-12, T4) ----
// The S1 seed has admin@findme.local (password DemoPass123!). Every item is created by the
// test with a unique slug and deleted at the end, so the seeded content stays as it is.
test.describe("U6 CMS editor", () => {
  const CMS_ADMIN = "admin@findme.local";
  const CMS_PASSWORD = "DemoPass123!";
  let cmsAdmin: Page | null = null;

  async function cmsAdminPage(browser: Browser): Promise<Page> {
    if (cmsAdmin && !cmsAdmin.isClosed()) {
      // A full load signs in again through the refresh cookie: let that rotation finish.
      const refreshed = cmsAdmin.waitForResponse(
        (r) => new URL(r.url()).pathname === "/api/v1/auth/refresh",
      );
      await cmsAdmin.goto("/admin/cms");
      expect((await refreshed).status()).toBe(200);
      await expect(cmsAdmin).toHaveURL(/\/admin\/cms$/);
      return cmsAdmin;
    }
    const page = await (await browser.newContext()).newPage();
    await page.goto("/login");
    await page.getByLabel("Email").fill(CMS_ADMIN);
    await page.getByLabel("Kata sandi").fill(CMS_PASSWORD);
    await submitLogin(page, () =>
      page.getByRole("button", { name: "Masuk" }).last().click(),
    );
    await expect(page).toHaveURL(/\/admin\/dashboard$/);
    cmsAdmin = page;
    return page;
  }

  async function newItem(
    page: Page,
    item: { title: string; slug: string; body: string },
  ) {
    await page.goto("/admin/cms/new");
    await page.getByTestId("cms-title").fill(item.title);
    await page.getByTestId("cms-slug").fill(item.slug);
    await page.getByTestId("cms-body").fill(item.body);
  }

  async function deleteItem(page: Page, editor: string, title: string) {
    await page.goto(editor);
    await page.getByTestId("cms-delete").click();
    await page.getByTestId("cms-delete-confirm").click();
    await expect(page.getByText(`${title} dihapus.`)).toBeVisible();
    await expect(page).toHaveURL(/\/admin\/cms$/);
  }

  test("TC-UX-605 TC-UX-606 parent by title, save & publish, unsaved guard, delete dialog", async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const tag = `${Date.now()}${Math.floor(Math.random() * 1000)}`;
    const parentTitle = `Induk U6 ${tag}`;
    const childTitle = `Anak U6 ${tag}`;
    const admin = await cmsAdminPage(browser);

    // A parent saved as a draft: no status field, the split button saves it.
    await newItem(admin, {
      title: parentTitle,
      slug: `u6-induk-${tag}`,
      body: "Isi induk.",
    });
    await expect(admin.getByTestId("cms-field-status")).toHaveCount(0);
    const saveGroup = admin.getByRole("group", { name: "Simpan konten" });
    await saveGroup.getByRole("button", { name: "Simpan draf" }).click();
    await expect(admin.getByText("Konten dibuat.")).toBeVisible();
    await expect(admin).toHaveURL(/\/admin\/cms\/[0-9a-f-]{36}$/);
    const parentEditor = admin.url();

    // The child picks its parent by title and is published with its input in one save.
    await newItem(admin, {
      title: childTitle,
      slug: `u6-anak-${tag}`,
      body: "Isi anak.",
    });
    const parentSearch = admin.getByRole("searchbox", {
      name: "Konten induk (opsional)",
    });
    await parentSearch.fill(parentTitle);
    await admin
      .getByRole("list", { name: "Hasil pencarian konten induk" })
      .getByRole("button", { name: new RegExp(parentTitle) })
      .click();
    await expect(
      admin.getByRole("button", { name: `Hapus induk ${parentTitle}` }),
    ).toBeVisible();
    await saveGroup.getByRole("button", { name: "Simpan & terbitkan" }).click();
    await expect(admin.getByText("Konten diterbitkan.")).toBeVisible();
    await expect(admin).toHaveURL(/\/admin\/cms\/[0-9a-f-]{36}$/);
    await expect(admin.getByTestId("cms-current-status")).toHaveText("Terbit");
    await expect(admin.getByTestId("cms-publish")).toHaveCount(0);
    const childEditor = admin.url();

    // After a reload the parent shows as its title, never its ID.
    await admin.reload();
    await expect(
      admin.getByRole("button", { name: `Hapus induk ${parentTitle}` }),
    ).toBeVisible();

    // Unsaved input holds an in-app navigation until the admin chooses to leave.
    await admin.getByTestId("cms-body").fill("Isi anak yang diubah.");
    await admin.getByRole("link", { name: "Kembali ke konten" }).click();
    const leave = admin.getByRole("dialog", {
      name: "Tinggalkan halaman ini?",
    });
    await expect(leave).toBeVisible();
    await expect(leave).toContainText("Perubahan konten ini belum disimpan.");
    await leave.getByRole("button", { name: "Batal" }).click();
    await expect(admin).toHaveURL(childEditor);
    await expect(admin.getByTestId("cms-body")).toHaveValue(
      "Isi anak yang diubah.",
    );

    // Archiving is a save from the menu: it keeps the edited body.
    await admin.getByRole("button", { name: "Opsi simpan lainnya" }).click();
    await admin.getByRole("menuitem", { name: "Simpan & arsipkan" }).click();
    await expect(admin.getByText("Konten diarsipkan.")).toBeVisible();
    await expect(admin.getByTestId("cms-current-status")).toHaveText(
      "Diarsipkan",
    );
    await admin.reload();
    await expect(admin.getByTestId("cms-body")).toHaveValue(
      "Isi anak yang diubah.",
    );

    // The delete dialog starts on "Batal"; a parent with a child stays and says why.
    await admin.goto(parentEditor);
    await admin.getByTestId("cms-delete").click();
    const dialog = admin.getByTestId("cms-delete-dialog");
    const cancel = dialog.getByRole("button", { name: "Batal" });
    await expect(cancel).toBeFocused();
    await expect(dialog.getByTestId("cms-delete-confirm")).toHaveAttribute(
      "data-variant",
      "destructive",
    );
    await dialog.getByTestId("cms-delete-confirm").click();
    await expect(dialog.getByRole("alert")).toContainText(
      "masih punya konten turunan",
    );
    await expect(cancel).toBeFocused();
    await cancel.click();
    await expect(dialog).toHaveCount(0);
    await expect(admin).toHaveURL(parentEditor);

    await deleteItem(admin, childEditor, childTitle);
    await deleteItem(admin, parentEditor, parentTitle);
  });
});

// ---- Campus (TC-UX-601; campus-admin-04, -09, -14, -20; design doc §B.13) ----
// The S3/S10/S16 seeds: campus@findme.local (password DemoPass123!) runs "Universitas Demo
// FINDME"; "Unverified Seeker" (NIM 2306000001) waits in its queue without an evidence file and
// "Siti Rahma" (NIM 2306000002) is verified. This block only reads: it decides no request.
test.describe("U6 campus students", () => {
  const CAMPUS = "campus@findme.local";
  const CAMPUS_PASSWORD = "DemoPass123!";
  const PENDING = { name: "Unverified Seeker", nim: "2306000001" };
  const VERIFIED = { name: "Siti Rahma", nim: "2306000002" };

  async function campusPage(browser: Browser): Promise<Page> {
    const page = await (await browser.newContext()).newPage();
    await page.goto("/login");
    await page.getByLabel("Email").fill(CAMPUS);
    await page.getByLabel("Kata sandi").fill(CAMPUS_PASSWORD);
    await submitLogin(page, () =>
      page.getByRole("button", { name: "Masuk" }).last().click(),
    );
    await expect(page).toHaveURL(/\/campus$/);
    return page;
  }

  function campusTab(page: Page, name: string) {
    return page.getByRole("tab", { name: new RegExp(`^${name}`) });
  }

  test("TC-UX-601 dashboard waiting card, FAB and the students tablist in the URL", async ({
    browser,
  }) => {
    test.setTimeout(90_000);
    const page = await campusPage(browser);

    // The dashboard leads with the waiting verifications; the FAB posts an internship.
    const waiting = page.getByRole("region", { name: "Verifikasi menunggu" });
    await expect(waiting).toBeVisible();
    await expect(
      page.locator("a:not(main a)").and(page.getByRole("link", { name: "Posting magang" })),
    ).toHaveAttribute("href", "/campus/jobs/new");
    await expect(page.getByTestId("count-pending")).not.toHaveText("0");
    await waiting.getByRole("link", { name: "Tinjau antrean" }).click();
    await expect(page).toHaveURL(/\/campus\/students$/);

    // A real tablist: the queue is chosen, arrow keys move and write the tab to the URL.
    await expect(page.getByRole("tablist", { name: "Status permintaan" })).toBeVisible();
    await expect(campusTab(page, "Menunggu")).toHaveAttribute("aria-selected", "true");
    const panel = page.getByRole("tabpanel");
    await expect(
      panel.getByTestId("campus-student").filter({ hasText: PENDING.name }),
    ).toContainText(PENDING.nim);
    await campusTab(page, "Menunggu").focus();
    await page.keyboard.press("ArrowRight");
    await expect(campusTab(page, "Terverifikasi")).toBeFocused();
    await expect(page).toHaveURL(/[?&]status=verified/);
    await expect(
      panel.getByTestId("campus-student").filter({ hasText: VERIFIED.name }),
    ).toContainText(VERIFIED.nim);

    // The search joins the tab in the URL and both survive a reload.
    await page.keyboard.press("End");
    await expect(campusTab(page, "Semua")).toBeFocused();
    await page.getByRole("searchbox", { name: "Cari nama atau NIM" }).fill(VERIFIED.nim);
    await expect(page).toHaveURL(/[?&]q=2306000002/);
    await page.reload();
    await expect(campusTab(page, "Semua")).toHaveAttribute("aria-selected", "true");
    await expect(page.getByRole("searchbox", { name: "Cari nama atau NIM" })).toHaveValue(
      VERIFIED.nim,
    );
    await expect(page.getByRole("tabpanel").getByTestId("campus-student")).toHaveCount(1);

    await page.context().close();
  });

  test("TC-UX-601 the request opens in the detail pane with its evidence state; Back closes it", async ({
    browser,
  }) => {
    test.setTimeout(90_000);
    const page = await campusPage(browser);
    await page.goto("/campus/students");
    const row = page.getByTestId("campus-student").filter({ hasText: PENDING.name });
    await row.getByRole("button", { name: `Tinjau ${PENDING.name}` }).click();
    await expect(page).toHaveURL(/[?&]selected=[0-9a-f-]{36}/);

    // The stack project is Desktop Chrome (1280 px): the detail is a pane beside the list.
    const pane = page.getByRole("region", { name: "Detail mahasiswa" });
    await expect(pane).toContainText(PENDING.nim);
    // The seeded request has no evidence file, so the pane says so instead of a broken image.
    await expect(pane.getByText("Tidak ada bukti untuk permintaan ini.")).toBeVisible();
    await expect(pane.getByRole("button", { name: "Verifikasi" })).toBeVisible();
    await expect(pane.getByRole("button", { name: "Tolak" })).toBeVisible();

    await page.goBack();
    await expect(page).not.toHaveURL(/[?&]selected=/);
    await expect(pane.getByRole("heading", { name: "Pilih mahasiswa" })).toBeVisible();

    await page.context().close();
  });
});

// ---- Admin moderation (TC-UX-602, TC-UX-603, TC-UX-604, TC-UX-606; H-11, H-12,
// campus-admin-05, -07, -08) ----
// Seeds: admin@findme.local (S1, password DemoPass123!) made the S18 decisions; S18 has a
// pending report on the S17 job "Digital Marketing Intern" (…1742) and one on the account
// …0005; S17 has the pending job "Content Writer Intern" of Karya Digital Nusantara. The block
// only reads and cancels, so the seeded data stays as it is for the other specs.
test.describe("U6 admin moderation", () => {
  const MOD_ADMIN = "admin@findme.local";
  const MOD_PASSWORD = "DemoPass123!";
  const REPORTED_USER = "01990000-0000-7000-8000-000000000005";
  let modAdmin: Page | null = null;

  async function moderatorPage(browser: Browser): Promise<Page> {
    if (modAdmin && !modAdmin.isClosed()) {
      // A full load signs in again through the refresh cookie: let that rotation finish.
      const refreshed = modAdmin.waitForResponse(
        (r) => new URL(r.url()).pathname === "/api/v1/auth/refresh",
      );
      await modAdmin.goto("/admin/dashboard");
      expect((await refreshed).status()).toBe(200);
      await expect(modAdmin).toHaveURL(/\/admin\/dashboard$/);
      return modAdmin;
    }
    const page = await (await browser.newContext()).newPage();
    await page.goto("/login");
    await page.getByLabel("Email").fill(MOD_ADMIN);
    await page.getByLabel("Kata sandi").fill(MOD_PASSWORD);
    await submitLogin(page, () =>
      page.getByRole("button", { name: "Masuk" }).last().click(),
    );
    await expect(page).toHaveURL(/\/admin\/dashboard$/);
    modAdmin = page;
    return page;
  }

  test.afterAll(async () => {
    await modAdmin?.context().close();
    modAdmin = null;
  });

  test("TC-UX-602 the report queue opens on pending with server-resolved targets", async ({
    browser,
  }) => {
    const admin = await moderatorPage(browser);
    await admin.goto("/admin/reports");
    await expect(admin.getByLabel("Status", { exact: true })).toHaveValue(
      "pending",
    );
    const rows = admin.getByRole("main").getByTestId("admin-report-row");
    const job = rows.filter({ hasText: "Lowongan meminta biaya pendaftaran" });
    await expect(job).toHaveCount(1, { timeout: 15_000 });
    // H-11: the job is shown by its title from Job, never by its UUID.
    await expect(job).toContainText("Digital Marketing Intern");
    await expect(job).not.toContainText("01990000-0000-7000-8000-000000001742");
    const user = rows.filter({ hasText: "Mengirim pesan promosi berulang" });
    await expect(
      user.getByRole("link").first(),
    ).toHaveAttribute("href", new RegExp(`/admin/users/${REPORTED_USER}$`));
    // Only pending reports by default; the dismissed message report needs "Semua".
    await expect(rows.filter({ hasText: "Pesan di chat" })).toHaveCount(0);
    await admin.getByLabel("Status", { exact: true }).selectOption("all");
    await expect(admin).toHaveURL(/status=all/);
    await expect(rows.filter({ hasText: "Pesan di chat" }).first()).toBeVisible({
      timeout: 15_000,
    });
  });

  test("TC-UX-606 resolving starts with no action and Batal changes nothing", async ({
    browser,
  }) => {
    const admin = await moderatorPage(browser);
    await admin.goto("/admin/reports?target_type=user");
    const row = admin
      .getByRole("main")
      .getByTestId("admin-report-row")
      .filter({ hasText: "Mengirim pesan promosi berulang" });
    await expect(row).toHaveCount(1, { timeout: 15_000 });
    await row.getByTestId("report-resolve").click();
    const dialog = admin.getByTestId("report-resolve-dialog");
    await expect(dialog.getByTestId("resolve-action")).toHaveValue("");
    await dialog.getByTestId("resolve-submit").click();
    await expect(dialog.getByText("Pilih tindakan dulu.")).toBeVisible();
    await dialog.getByTestId("resolve-action").selectOption("ban_user");
    await expect(dialog.getByTestId("resolve-submit")).toHaveAttribute(
      "data-variant",
      "destructive",
    );
    await dialog.getByRole("button", { name: "Batal" }).click();
    await expect(dialog).toBeHidden();
    await expect(row.getByTestId("report-status")).toHaveText("Menunggu");
  });

  test("TC-UX-603 the job content is read in the preview, where Setujui lives", async ({
    browser,
  }) => {
    const admin = await moderatorPage(browser);
    await admin.goto("/admin/jobs?status=pending");
    const main = admin.getByRole("main");
    const row = main
      .getByTestId("admin-job-row")
      .filter({ hasText: "Content Writer Intern" });
    await expect(row).toHaveCount(1, { timeout: 15_000 });
    await expect(main.getByRole("button", { name: /^Setujui/ })).toHaveCount(0);
    await expect(
      row.getByRole("link", { name: "Karya Digital Nusantara" }),
    ).toHaveAttribute("href", /\/organizations\/karya-digital-nusantara$/);

    await row.getByRole("button", { name: /^Pratinjau/ }).click();
    const sheet = admin.getByRole("dialog", { name: "Content Writer Intern" });
    await expect(sheet).toContainText("Tulis artikel blog dan naskah media sosial");
    await expect(sheet).toContainText("Punya contoh tulisan");
    await expect(sheet.getByRole("button", { name: "Setujui" })).toBeVisible();
    // Read only: the seeded job stays pending for the other specs.
    await sheet.getByRole("button", { name: "Tutup" }).first().click();
    await expect(sheet).toBeHidden();
  });

  test("TC-UX-604 the log shows the masked admin email and filters by email", async ({
    browser,
  }) => {
    const admin = await moderatorPage(browser);
    await admin.goto("/admin/logs?entity_type=report");
    const entries = admin.getByRole("main").getByTestId("log-entry");
    await expect(entries.first()).toBeVisible({ timeout: 15_000 });
    await expect(entries.first().getByTestId("log-actor")).toHaveText(
      /a\*\*\*@findme\.local/,
    );
    await expect(admin.getByRole("main")).not.toContainText(MOD_ADMIN);

    await admin.getByLabel("Email admin").fill(MOD_ADMIN);
    await admin.getByRole("button", { name: "Terapkan" }).click();
    await expect(admin).toHaveURL(/admin_email=admin%40findme\.local/);
    await expect(entries.first()).toBeVisible({ timeout: 15_000 });

    await admin.getByLabel("Email admin").fill("bukan.admin@findme.local");
    await admin.getByRole("button", { name: "Terapkan" }).click();
    await expect(
      admin.getByRole("heading", { name: "Belum ada log" }),
    ).toBeVisible({ timeout: 15_000 });
  });
});
