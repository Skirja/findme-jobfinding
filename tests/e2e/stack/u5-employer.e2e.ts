import AxeBuilder from "@axe-core/playwright";
import {
  expect,
  test,
  type Locator,
  type Page,
  type Request,
  type Response,
} from "@playwright/test";
import {
  applyToOpenJob,
  createOrganization,
  expectMail,
  login as signIn,
  newPage,
  openJobFromSearch,
  PASSWORD,
  register,
  stamp,
  startTrial,
  uniqueEmail,
  uploadResume,
} from "../journeys/support.js";
import { auditBothSchemes, login, report, type Finding } from "./a11y.js";
import { pathname, roleNav, shellReady } from "./u2-nav-spec.js";

// U5: the employer area on the seeded stack (UI-05, UI-23, FR-338, design doc §B.9, §B.10,
// §B.11 and §C U5 with the §Z corrections, audit findings H-02, H-07, H-08, H-09). Written from
// the spec and the existing contract (U5 has no contract change), not from the implementation:
// - The dashboard (§B.9) shows the organization's state from data the contract already has:
//   `GET /jobs/my` `meta.status_counts` (active, draft) and `GET /jobs/entitlements` (posts
//   left). A number the contract does not give is not shown, so no card is asserted for it.
//   The generic "Belum ada yang bisa ditampilkan di sini." empty state is gone (H-07).
// - Every single status change goes through the confirmation that says the applicant gets an
//   email (H-08, FR-338); "Batal" sends nothing.
// - The ATS keeps `?status&sort&skill&badge&min_ats&page&view&selected` in the URL, and the
//   applicant profile's way back keeps it (H-02). The contract has no applicant name search, so
//   there is no `q` (design doc §B.10).
// - The job editor turns "Terbitkan" into "Simpan & terbitkan" while the form has unsaved
//   changes, saves before it publishes, and guards leaving (H-09, T3).
// - The board (`?view=board`) moves a card through its "Pindahkan ke…" menu and the same
//   confirmation; there is no drag and drop in this phase (§B.10).
// Status names are the glossary's (apps_status_*). The seeded demo employer
// (employer@findme.local, FINDME Demo Tech: S3, S6, S7, S8) is only read. Everything this file
// changes belongs to a company, a job and two applicants it creates itself.

const SUBMITTED = "Terkirim";
const REVIEWED = "Ditinjau";
const GENERIC_EMPTY = "Belum ada yang bisa ditampilkan di sini.";
const DESCRIPTION =
  "Membantu tim data menyiapkan laporan mingguan dan dasbor bersama mentor.\n- SQL\n- Spreadsheet";

type StatusCounts = {
  draft: number;
  active: number;
  closed: number;
  expired: number;
};
type Entitlements = {
  plan_name: string | null;
  unlimited_posts: boolean;
  subscription_posts_remaining: number;
  post_credits_remaining: number;
};
type Person = { name: string; email: string };
type Fixture = {
  employer: string;
  jobId: string;
  title: string;
  first: Person;
  second: Person;
};

/** The company, job and applicants of this worker (created once in beforeAll). */
let fx: Fixture;

/** The path of a request or response below /api/v1. */
function apiPath(url: string): string {
  return new URL(url).pathname.replace(/^\/api\/v1/, "");
}

/** A successful response of the REST API at `path` (below /api/v1) with this method. */
function isApi(res: Response, path: string | RegExp, method = "GET"): boolean {
  const p = apiPath(res.url());
  const match = typeof path === "string" ? p === path : path.test(p);
  return match && res.request().method() === method && res.ok();
}

function escape(text: string): string {
  return text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

/** `n` as a whole number in a text ("4" matches "4/5" and "4 lowongan", not "14"). */
function wholeNumber(...n: number[]): RegExp {
  return new RegExp(`(^|\\D)(${n.join("|")})(\\D|$)`);
}

/** A field of the job editor; with the stepper it may sit on a later step ("Lanjut"). */
async function editorField(page: Page, label: string): Promise<Locator> {
  const field = page.getByLabel(label);
  for (let step = 0; step < 5 && !(await field.isVisible()); step++) {
    await page.getByRole("button", { name: /^Lanjut/ }).click();
  }
  await expect(field).toBeVisible();
  return field;
}

async function fillEditor(page: Page, label: string, value: string) {
  await (await editorField(page, label)).fill(value);
}

/** Writes a new job of the signed-in employer and saves it as a draft; returns its id. */
async function createDraft(page: Page, title: string): Promise<string> {
  await page.goto("/employer/jobs/new");
  await fillEditor(page, "Judul lowongan", title);
  await fillEditor(page, "Deskripsi pekerjaan", DESCRIPTION);
  await page.getByRole("button", { name: "Simpan draf" }).click();
  await expect(page.getByText("Draf lowongan dibuat")).toBeVisible();
  await expect(page).toHaveURL(/\/employer\/jobs\/[0-9a-f-]{36}$/);
  return pathname(page).split("/").pop() as string;
}

/** Publishes the saved draft open in the editor (no unsaved changes: "Terbitkan"). */
async function publishSaved(page: Page) {
  await page.getByRole("button", { name: "Terbitkan", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Terbitkan sekarang" })
    .click();
  await expect(page.getByText("sudah terbit")).toBeVisible();
}

async function signInEmployer(page: Page) {
  await signIn(page, fx.employer, PASSWORD, /\/employer$/);
}

/** One KPI card of the dashboard (§B.9): a `kpi-card`, or an item of the "Ringkasan" list. */
function kpi(page: Page, label: RegExp): Locator {
  const main = page.getByRole("main");
  return main
    .getByTestId("kpi-card")
    .or(main.getByRole("list", { name: "Ringkasan" }).getByRole("listitem"))
    .filter({ hasText: label })
    .first();
}

/** The confirm button of the status change dialog. */
function confirmButton(dialog: Locator): Locator {
  return dialog
    .getByTestId("status-confirm")
    .or(dialog.getByRole("button", { name: "Pindahkan", exact: true }))
    .first();
}

/** The applicant's row in the list view of the ATS. */
function applicantRow(page: Page, name: string): Locator {
  return page.getByTestId("applicant-row").filter({ hasText: name });
}

/** An option of the status filter: a connected group whose choice is `?status=` (§B.10). */
function statusOption(page: Page, label: string): Locator {
  const main = page.getByRole("main");
  return main
    .getByRole("group", { name: "Saring menurut status" })
    .or(main.getByRole("tablist", { name: "Saring menurut status" }))
    .locator('a, button, [role="tab"], [role="radio"]')
    .filter({ hasText: new RegExp(`^\\s*${escape(label)}`) });
}

/** The list/board view switch (`?view=`). */
function viewOption(page: Page, label: string): Locator {
  return page
    .getByRole("main")
    .locator('a, button, [role="tab"], [role="radio"]')
    .filter({ hasText: new RegExp(`^\\s*${escape(label)}\\s*$`) });
}

/** One column of the board: a region or list named by its status. */
function column(page: Page, label: string): Locator {
  const main = page.getByRole("main");
  const name = new RegExp(`^${escape(label)}`);
  return main
    .getByRole("region", { name })
    .or(main.getByRole("list", { name }))
    .first();
}

/** Selected the way a toggle, tab, segment or current link says so. */
async function expectSelected(control: Locator, selected = true) {
  await expect
    .poll(() =>
      control.evaluate((el) =>
        ["aria-pressed", "aria-selected", "aria-checked", "aria-current"].some(
          (name) => {
            const value = el.getAttribute(name);
            return value !== null && value !== "false";
          },
        ),
      ),
    )
    .toBe(selected);
}

/** A confirmation dialog (StatusConfirmDialog, ConfirmAction, the unsaved guard). */
function askDialog(page: Page): Locator {
  return page.getByRole("dialog").or(page.getByRole("alertdialog"));
}

function isStatusPatch(req: Request): boolean {
  return (
    req.method() === "PATCH" &&
    /^\/applications\/[0-9a-f-]{36}\/status$/.test(apiPath(req.url()))
  );
}

/** Records every single status change the page sends. */
function recordStatusPatches(page: Page): string[] {
  const seen: string[] = [];
  page.on("request", (req) => {
    if (isStatusPatch(req)) seen.push(req.postData() ?? "");
  });
  return seen;
}

/** The page URL's query as a plain object, for comparisons independent of encoding. */
function query(url: string): Record<string, string> {
  return Object.fromEntries(new URL(url).searchParams);
}

/**
 * Job allows a user 100 requests a minute (go-kit `ratelimit.Default`, for every operation
 * without its own `x-rate-limit`, listApplicants among them), and every test of a worker acts as
 * that worker's one employer. The board alone asks for a page per column, so a test late in a
 * worker can meet that documented limit (429 with Retry-After), which is not a defect of the
 * flow under test (compare `support/ratelimit.ts`). The file keeps the times of the requests its
 * employer pages sent to Job, and before each test waits until the last minute leaves room.
 */
const JOB_LIMIT = 100;
const JOB_ROOM = 35;
const JOB_PATHS =
  /^\/api\/v1\/(organizations|jobs|public\/jobs|applications|saved-jobs|saved-searches|categories|talent-pool|analytics)(\/|$)/;
const jobRequests: number[] = [];

function trackJobRequests(page: Page) {
  page.on("request", (req) => {
    if (JOB_PATHS.test(new URL(req.url()).pathname))
      jobRequests.push(Date.now());
  });
}

async function waitForJobRoom(page: Page) {
  const now = Date.now();
  const recent = jobRequests
    .filter((t) => t > now - 60_000)
    .sort((a, b) => a - b);
  const excess = recent.length + JOB_ROOM - JOB_LIMIT;
  if (excess <= 0) return;
  const wait = recent[excess - 1] + 60_000 - now + 1_000;
  const info = test.info();
  // A timeout of 0 means none (`--debug`, `--timeout=0`): leave it unlimited.
  if (info.timeout > 0) info.setTimeout(info.timeout + wait);
  await page.waitForTimeout(wait);
}

test.beforeAll(async ({ browser }) => {
  test.setTimeout(360_000);
  const tag = stamp();
  const word = `rajawali${tag.slice(-7)}`;
  const title = `Analis ${word} Magang`;
  const employer = uniqueEmail("u5-employer");
  const page = await newPage(browser);
  trackJobRequests(page);
  await register(page, "employer", `U5 Perekrut ${tag}`, employer);
  await createOrganization(page, "employer", `E2E U5 Co ${tag}`);
  await startTrial(page);
  const jobId = await createDraft(page, title);
  await publishSaved(page);
  await page.context().close();

  const applicants: Person[] = [];
  for (const n of ["Satu", "Dua"]) {
    const person = {
      name: `U5 Pelamar ${n} ${tag}`,
      email: uniqueEmail(`u5-applicant-${n}`),
    };
    const seeker = await newPage(browser);
    await register(seeker, "seeker", person.name, person.email);
    await uploadResume(seeker, `cv-u5-${n.toLowerCase()}.pdf`, [
      person.name,
      "Skills",
      "SQL",
    ]);
    await openJobFromSearch(seeker, word, title);
    await applyToOpenJob(seeker, "Saya ingin belajar analisis data.");
    await seeker.context().close();
    applicants.push(person);
  }
  fx = { employer, jobId, title, first: applicants[0], second: applicants[1] };
});

test.beforeEach(async ({ page }) => {
  await waitForJobRoom(page);
  trackJobRequests(page);
});

/**
 * Opens the dashboard with a fresh document and returns what the page was given: the status
 * counts of `GET /jobs/my` and, when the page asked for them, the entitlements.
 */
async function openDashboard(
  page: Page,
): Promise<{ counts: StatusCounts; entitlements: Entitlements | null }> {
  const seen: {
    counts: StatusCounts | null;
    entitlements: Entitlements | null;
  } = {
    counts: null,
    entitlements: null,
  };
  const watch = async (res: Response) => {
    // A body read after the page navigated on is gone; another response of the same call
    // follows, and the poll below waits for one.
    const json = <T>(): Promise<T | null> =>
      res.json().then(
        (b: T) => b,
        () => null,
      );
    if (isApi(res, "/jobs/my")) {
      const body = await json<{ meta: { status_counts: StatusCounts } }>();
      if (body) seen.counts = body.meta.status_counts;
    } else if (isApi(res, "/jobs/entitlements")) {
      const body = await json<{ data: Entitlements }>();
      if (body) seen.entitlements = body.data;
    }
  };
  page.on("response", watch);
  await page.goto("/employer");
  await shellReady(page);
  await expect
    .poll(() => seen.counts, { message: "the dashboard reads GET /jobs/my" })
    .not.toBeNull();
  await page.waitForLoadState("networkidle");
  page.off("response", watch);
  return {
    counts: seen.counts as StatusCounts,
    entitlements: seen.entitlements,
  };
}

test("TC-UX-501 the dashboard shows the seeded company state, not a generic empty state (H-07)", async ({
  page,
}) => {
  // The seeded demo company: verified, one draft (S6) and active jobs (S6, S7).
  await login(page, "employer");
  const { counts } = await openDashboard(page);
  expect(counts.draft, "seed S6: the demo company has a draft").toBeGreaterThan(
    0,
  );
  const main = page.getByRole("main");
  await expect(page.getByRole("heading", { level: 1 })).toHaveCount(1);
  await expect(main.getByText(GENERIC_EMPTY)).toHaveCount(0);
  await expect(kpi(page, /aktif/i)).toContainText(wholeNumber(counts.active));
  await expect(kpi(page, /draf/i)).toContainText(wholeNumber(counts.draft));
  await expect(main.getByText(/Terverifikasi/).first()).toBeVisible();

  // "Perlu tindakan" names the unpublished drafts and leads to them.
  const todo = main
    .getByRole("region", { name: "Perlu tindakan" })
    .or(main.getByRole("list", { name: "Perlu tindakan" }))
    .first();
  await expect(todo).toBeVisible();
  const drafts = todo.getByRole("listitem").filter({ hasText: /draf/i });
  await expect(drafts).toContainText(wholeNumber(counts.draft));
  const next = await drafts.getByRole("link").first().getAttribute("href");
  expect(new URL(next ?? "", page.url()).pathname).toMatch(
    /^\/employer\/jobs(\/|$)/,
  );

  // The latest jobs lead to their applicants.
  await expect(
    main.locator('a[href*="/employer/applicants/"]').first(),
  ).toBeVisible();
});

test("TC-UX-501 the dashboard of a new company on a trial shows its posts left", async ({
  page,
}) => {
  await signInEmployer(page);
  const { counts, entitlements } = await openDashboard(page);
  expect(counts.active, "beforeAll published one job").toBeGreaterThanOrEqual(
    1,
  );
  const main = page.getByRole("main");
  await expect(main.getByText(GENERIC_EMPTY)).toHaveCount(0);
  await expect(kpi(page, /aktif/i)).toContainText(wholeNumber(counts.active));
  await expect(kpi(page, /draf/i)).toContainText(wholeNumber(counts.draft));
  await expect(main.getByText(/Belum diverifikasi/).first()).toBeVisible();

  // The Starter trial has a post limit: the card shows what is left (`GET /jobs/entitlements`).
  expect(
    entitlements,
    "the dashboard reads GET /jobs/entitlements",
  ).not.toBeNull();
  const ent = entitlements as Entitlements;
  expect(ent.plan_name).not.toBeNull();
  expect(ent.unlimited_posts).toBe(false);
  const left = ent.subscription_posts_remaining + ent.post_credits_remaining;
  await expect(kpi(page, /kuota/i)).toContainText(
    wholeNumber(left, ent.subscription_posts_remaining),
  );
});

test("TC-UX-502 a single status change asks first and says the applicant is emailed (H-08, FR-338)", async ({
  page,
}) => {
  // Below 1280 px every applicant is a row with its own status menu (§B.10).
  await page.setViewportSize({ width: 1024, height: 800 });
  await signInEmployer(page);
  const patches = recordStatusPatches(page);
  await page.goto(`/employer/applicants/${fx.jobId}`);
  const row = applicantRow(page, fx.first.name);
  const status = row.getByTestId("application-status");
  await expect(status).toHaveAttribute("data-status", "submitted");
  const dialog = askDialog(page);
  const choose = async () => {
    await row
      .getByRole("button", {
        name: new RegExp(`(Ubah status|Pindahkan).*${escape(fx.first.name)}`),
      })
      .click();
    await page
      .getByRole("menuitem", { name: new RegExp(`^${REVIEWED}`) })
      .click();
    await expect(dialog).toBeVisible();
  };

  // The dialog names the applicant and the new status, and says an email goes out.
  await choose();
  await expect(dialog).toContainText(fx.first.name);
  await expect(dialog).toContainText(REVIEWED);
  await expect(dialog).toContainText(/email/i);

  // "Batal" changes nothing.
  await dialog.getByRole("button", { name: "Batal", exact: true }).click();
  await expect(dialog).toBeHidden();
  expect(patches, "Batal sent a status change").toEqual([]);
  await expect(status).toHaveAttribute("data-status", "submitted");

  // Confirming sends exactly this change, and the applicant is emailed (FR-338).
  await choose();
  const sent = page.waitForRequest(isStatusPatch);
  await confirmButton(dialog).click();
  expect((await sent).postDataJSON()).toMatchObject({ status: "reviewed" });
  await expect(dialog).toBeHidden();
  await expect(status).toHaveAttribute("data-status", "reviewed");
  expect(patches).toHaveLength(1);
  await expectMail(page, fx.first.email, /Status lamaran/);
});

test("TC-UX-503 the ATS filter lives in the URL and the applicant profile leads back to it (H-02)", async ({
  page,
}) => {
  // Below 1280 px an applicant opens the profile page (§B.10: list-detail from 1280 px).
  await page.setViewportSize({ width: 1024, height: 800 });
  await signInEmployer(page);
  const list = `/employer/applicants/${fx.jobId}`;
  await page.goto(list);
  await expect(applicantRow(page, fx.second.name)).toHaveCount(1);

  // Choosing a status writes it to the URL, and only applicants in it are listed.
  await statusOption(page, SUBMITTED).click();
  await expect.poll(() => query(page.url()).status).toBe("submitted");
  await expectSelected(statusOption(page, SUBMITTED));
  await expectSelected(statusOption(page, "Semua"), false);
  await expect(applicantRow(page, fx.second.name)).toHaveCount(1);
  for (const s of await page
    .getByTestId("applicant-row")
    .getByTestId("application-status")
    .all()) {
    await expect(s).toHaveAttribute("data-status", "submitted");
  }

  // A shared link with a filter and a sort opens as it was left.
  await page.goto(
    `${list}?status=submitted&sort=${encodeURIComponent("ats_score:desc")}`,
  );
  await expectSelected(statusOption(page, SUBMITTED));
  await expect(applicantRow(page, fx.second.name)).toHaveCount(1);
  const listUrl = page.url();
  const kept = { status: "submitted", sort: "ats_score:desc" };
  expect(query(listUrl)).toMatchObject(kept);

  // The profile's way back keeps the whole query, and so does the browser's Back.
  const profile = new RegExp(
    `^/employer/applicants/${fx.jobId}/[0-9a-f-]{36}$`,
  );
  const openProfile = async () => {
    await applicantRow(page, fx.second.name)
      .getByRole("link", {
        name: new RegExp(`${escape(fx.second.name)}|^Lihat profil`),
      })
      .first()
      .click();
    await expect.poll(() => pathname(page)).toMatch(profile);
  };
  await openProfile();
  const back = page
    .getByRole("main")
    .getByRole("link", { name: "Kembali ke daftar pelamar" })
    .first();
  const href = new URL((await back.getAttribute("href")) ?? "", page.url());
  expect(href.pathname).toBe(list);
  expect(Object.fromEntries(href.searchParams)).toMatchObject(kept);

  await page.goBack();
  await expect(page).toHaveURL(listUrl);
  await expectSelected(statusOption(page, SUBMITTED));

  await openProfile();
  await back.click();
  await expect.poll(() => pathname(page)).toBe(list);
  expect(query(page.url())).toMatchObject(kept);
  await expectSelected(statusOption(page, SUBMITTED));

  // "Semua" drops the filter from the URL.
  await statusOption(page, "Semua").click();
  await expect.poll(() => query(page.url()).status).toBeUndefined();
  await expectSelected(statusOption(page, "Semua"));
});

test("TC-UX-503 the my-jobs status tab lives in the URL (H-02)", async ({
  page,
}) => {
  await signInEmployer(page);
  await page.goto("/employer/jobs");
  const main = page.getByRole("main");
  await expect(main.getByText(fx.title).first()).toBeVisible();

  await statusOption(page, "Aktif").click();
  await expect.poll(() => query(page.url()).status).toBe("active");
  await expectSelected(statusOption(page, "Aktif"));
  await expect(main.getByText(fx.title).first()).toBeVisible();

  await page.reload();
  await expectSelected(statusOption(page, "Aktif"));
  await expect(main.getByText(fx.title).first()).toBeVisible();

  await statusOption(page, "Draf").click();
  await expect.poll(() => query(page.url()).status).toBe("draft");
  await expect(main.getByText(fx.title)).toHaveCount(0);
  await page.goBack();
  await expect.poll(() => query(page.url()).status).toBe("active");
  await expectSelected(statusOption(page, "Aktif"));
});

test('TC-UX-504 the editor offers "Simpan & terbitkan" for unsaved changes and guards leaving (H-09)', async ({
  page,
}) => {
  test.setTimeout(180_000);
  await signInEmployer(page);
  const title = `Draf U5 ${stamp()}`;
  const ask = askDialog(page);
  const stay = ask.getByRole("button", { name: "Batal", exact: true });

  // A new job with typed input asks before leaving; "Batal" is focused and keeps the input.
  await page.goto("/employer/jobs/new");
  await shellReady(page);
  await fillEditor(page, "Judul lowongan", title);
  await roleNav(page)
    .getByRole("link", { name: /^Dasbor/ })
    .click();
  await expect(ask).toBeVisible();
  await expect(stay).toBeFocused();
  await stay.click();
  await expect(ask).toBeHidden();
  expect(pathname(page)).toBe("/employer/jobs/new");
  await expect(await editorField(page, "Judul lowongan")).toHaveValue(title);

  // Saving the draft clears the guard and opens its editor.
  await fillEditor(page, "Deskripsi pekerjaan", DESCRIPTION);
  await page.getByRole("button", { name: "Simpan draf" }).click();
  await expect(page.getByText("Draf lowongan dibuat")).toBeVisible();
  await expect(page).toHaveURL(/\/employer\/jobs\/[0-9a-f-]{36}$/);
  const editor = pathname(page);
  const jobId = editor.split("/").pop() as string;

  // Saved: "Terbitkan" publishes the saved version.
  const publish = page.getByRole("button", { name: "Terbitkan", exact: true });
  const saveAndPublish = page.getByRole("button", {
    name: "Simpan & terbitkan",
    exact: true,
  });
  await expect(publish).toBeVisible();
  await expect(saveAndPublish).toHaveCount(0);

  // Unsaved changes: the button says it saves first, and leaving asks.
  const edited = `${title} revisi`;
  await fillEditor(page, "Judul lowongan", edited);
  await expect(saveAndPublish).toBeVisible();
  await expect(publish).toHaveCount(0);
  await roleNav(page)
    .getByRole("link", { name: /^Lowongan/ })
    .click();
  await expect(ask).toBeVisible();
  await expect(stay).toBeFocused();
  await stay.click();
  await expect(ask).toBeHidden();
  expect(pathname(page)).toBe(editor);
  await expect(await editorField(page, "Judul lowongan")).toHaveValue(edited);

  // "Simpan & terbitkan" saves the edit, then publishes it.
  const writes: string[] = [];
  let saved = "";
  page.on("request", (req) => {
    const p = apiPath(req.url());
    if (req.method() === "PATCH" && p === `/jobs/${jobId}`) {
      writes.push("save");
      saved = req.postData() ?? "";
    }
    if (req.method() === "POST" && p === `/jobs/${jobId}/publish`)
      writes.push("publish");
  });
  await saveAndPublish.click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Terbitkan sekarang" })
    .click();
  await expect(
    page.getByText(new RegExp(`${escape(edited)}.*sudah terbit`)),
  ).toBeVisible();
  expect(writes, "the edit is saved before the job is published").toEqual([
    "save",
    "publish",
  ]);
  expect(saved).toContain(edited);

  // Nothing is unsaved now: leaving does not ask.
  await roleNav(page)
    .getByRole("link", { name: /^Dasbor/ })
    .click();
  await expect.poll(() => pathname(page)).toBe("/employer");
  await expect(ask).toHaveCount(0);

  // The live job is the edited version.
  await page.goto("/employer/jobs?status=active");
  const main = page.getByRole("main");
  await expect(main.getByText(edited).first()).toBeVisible();
  await expect(main.getByText(title, { exact: true })).toHaveCount(0);

  // Unloading with unsaved input leaves it to the browser's own prompt.
  await page.goto("/employer/jobs/new");
  await shellReady(page);
  await fillEditor(page, "Judul lowongan", `${title} lagi`);
  const prompt = page.waitForEvent("dialog");
  await page.close({ runBeforeUnload: true });
  expect((await prompt).type()).toBe("beforeunload");
});

test("TC-UX-509 the board moves a card through its menu after a confirmation", async ({
  page,
}) => {
  await signInEmployer(page);
  const patches = recordStatusPatches(page);
  await page.goto(`/employer/applicants/${fx.jobId}`);

  // The view is part of the URL.
  await viewOption(page, "Papan").click();
  await expect.poll(() => query(page.url()).view).toBe("board");
  await expectSelected(viewOption(page, "Papan"));
  const main = page.getByRole("main");
  // §B.10: no drag and drop in this phase; cards move through their menu.
  await expect(main.locator('[draggable="true"]')).toHaveCount(0);

  const card = (label: string) =>
    column(page, label)
      .getByRole("listitem")
      .filter({ hasText: fx.second.name });
  await expect(card(SUBMITTED)).toHaveCount(1);
  await expect(card(REVIEWED)).toHaveCount(0);
  const dialog = askDialog(page);
  const move = async () => {
    await card(SUBMITTED)
      .getByRole("button", { name: /Pindahkan/ })
      .click();
    await page
      .getByRole("menuitem", { name: new RegExp(`^${REVIEWED}`) })
      .click();
    await expect(dialog).toBeVisible();
  };

  // Moving asks first, with the same email notice as the list (H-08, FR-338).
  await move();
  await expect(dialog).toContainText(fx.second.name);
  await expect(dialog).toContainText(REVIEWED);
  await expect(dialog).toContainText(/email/i);
  await dialog.getByRole("button", { name: "Batal", exact: true }).click();
  await expect(dialog).toBeHidden();
  expect(patches, "Batal moved the card").toEqual([]);
  await expect(card(SUBMITTED)).toHaveCount(1);
  // Batal returns focus to the card's own "Pindahkan ke…" (WCAG 2.4.3).
  await expect(
    card(SUBMITTED).getByRole("button", { name: /Pindahkan/ }),
  ).toBeFocused();

  await move();
  const sent = page.waitForRequest(isStatusPatch);
  await confirmButton(dialog).click();
  expect((await sent).postDataJSON()).toMatchObject({ status: "reviewed" });
  await expect(dialog).toBeHidden();
  await expect(card(REVIEWED)).toHaveCount(1);
  await expect(card(SUBMITTED)).toHaveCount(0);
  expect(
    patches,
    "Batal sent a status change before the confirmed one",
  ).toHaveLength(1);
  // Focus follows the card to its new column, never to the body.
  await expect(card(REVIEWED).getByTestId("board-card")).toBeFocused();
  // The columns scroll inside the board; the page itself never scrolls sideways (UI-13).
  for (const width of [320, 1280]) {
    await page.setViewportSize({ width, height: 800 });
    await expect
      .poll(() =>
        page.evaluate(
          () => document.documentElement.scrollWidth - window.innerWidth,
        ),
      )
      .toBeLessThanOrEqual(0);
  }
  await page.setViewportSize({ width: 1280, height: 720 });

  // A reload opens the board again with the card where it was moved.
  await page.reload();
  await expectSelected(viewOption(page, "Papan"));
  await expect(card(REVIEWED)).toHaveCount(1);
  await expectMail(page, fx.second.email, /Status lamaran/);
});

/**
 * The contrast ratio of a text element over the first opaque background behind it among its
 * ancestors, measured by painting both computed colors on a canvas (any CSS color space).
 */
async function measuredContrast(
  page: Page,
  selector: string,
): Promise<number | null> {
  return page.evaluate((sel) => {
    const el = document.querySelector<HTMLElement>(sel);
    if (!el) return null;
    const ctx = document
      .createElement("canvas")
      .getContext("2d", { willReadFrequently: true });
    if (!ctx) return null;
    const rgba = (color: string): [number, number, number, number] => {
      ctx.clearRect(0, 0, 1, 1);
      ctx.fillStyle = color;
      ctx.fillRect(0, 0, 1, 1);
      const [r, g, b, a] = ctx.getImageData(0, 0, 1, 1).data;
      return [r, g, b, a / 255];
    };
    // Background layers from the element up to the first opaque one; translucent layers are
    // composited over it, and a background image makes the node unmeasurable.
    const layers: [number, number, number, number][] = [];
    let node: HTMLElement | null = el;
    while (node) {
      const style = getComputedStyle(node);
      if (style.backgroundImage !== "none") return null;
      const c = rgba(style.backgroundColor);
      if (c[3] > 0) layers.push(c);
      if (c[3] === 1) break;
      node = node.parentElement;
    }
    const base = layers.pop();
    if (!base || base[3] !== 1) return null;
    const back = layers.reduceRight<number[]>(
      (below, [r, g, b, a]) =>
        [r, g, b].map((v, i) => v * a + below[i] * (1 - a)),
      base.slice(0, 3),
    );
    const fg = rgba(getComputedStyle(el).color);
    const mixed = [0, 1, 2].map((i) => fg[i] * fg[3] + back[i] * (1 - fg[3]));
    const lum = (c: number[]) =>
      c
        .map((v) => v / 255)
        .map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4))
        .reduce((sum, v, i) => sum + v * [0.2126, 0.7152, 0.0722][i], 0);
    const [hi, lo] = [lum(mixed), lum(back.slice(0, 3))].sort((a, b) => b - a);
    return (hi + 0.05) / (lo + 0.05);
  }, selector);
}

/**
 * Settles the contrast checks axe could not decide inside an open dialog ("partially overlaps
 * other elements": the fixed, centered dialog sits over the page it covers) by measuring each
 * node in the scheme it was found in. Every undecided node is measured (axe is run again for
 * color-contrast, since a finding lists only its first five nodes). A node under 4.5:1, or one
 * that cannot be measured, stays a finding; every other finding stays as it is.
 */
async function decideDialogContrast(
  page: Page,
  findings: Finding[],
): Promise<Finding[]> {
  const left: Finding[] = [];
  for (const f of findings) {
    if (f.rule !== "color-contrast (needs review)") {
      left.push(f);
      continue;
    }
    await page.emulateMedia({ colorScheme: f.scheme as "light" | "dark" });
    await page.waitForTimeout(300);
    const rerun = await new AxeBuilder({ page })
      .withRules(["color-contrast"])
      .analyze();
    const targets = rerun.incomplete
      .filter((r) => r.id === "color-contrast")
      .flatMap((r) => r.nodes.map((n) => n.target.join(" ")));
    expect(
      targets.length,
      `${f.page} (${f.scheme}): axe re-run found the undecided nodes`,
    ).toBeGreaterThan(0);
    const nodes: string[] = [];
    for (const target of targets) {
      const ratio = await measuredContrast(page, target);
      if (ratio === null || ratio < 4.5)
        nodes.push(`${target} (measured ${ratio ?? "n/a"})`);
    }
    if (nodes.length) left.push({ ...f, nodes });
  }
  await page.emulateMedia({ colorScheme: "light" });
  return left;
}

test("TC-NFR-302 the U5 states beyond the first view pass axe in both color schemes", async ({
  page,
}) => {
  test.setTimeout(180_000);
  await signInEmployer(page);
  const findings: Finding[] = [];

  // The board view, then the status confirmation opened from one of its cards.
  await page.goto(`/employer/applicants/${fx.jobId}?view=board`);
  await expect(column(page, SUBMITTED)).toBeVisible();
  findings.push(...(await auditBothSchemes(page, "applicants ?view=board")));
  await page
    .getByTestId("board-card")
    .getByRole("button", { name: /Pindahkan/ })
    .first()
    .click();
  await page.getByRole("menuitem").first().click();
  const dialog = askDialog(page);
  await expect(dialog).toBeVisible();
  findings.push(
    ...(await decideDialogContrast(
      page,
      await auditBothSchemes(page, "status confirmation"),
    )),
  );
  await dialog.getByRole("button", { name: "Batal", exact: true }).click();
  await expect(dialog).toBeHidden();

  // A later step of the job editor.
  await page.goto(`/employer/jobs/${fx.jobId}`);
  await editorField(page, "Gaji minimum");
  findings.push(
    ...(await auditBothSchemes(page, "job editor, step Kompensasi")),
  );

  // A billing dialog: the trial is live, so another plan opens the plan change (no payment).
  await page.goto("/employer/billing");
  await page.getByRole("button", { name: "Berlangganan" }).first().click();
  const change = page.getByRole("dialog").filter({ hasText: /Ganti ke paket/ });
  await expect(change).toBeVisible();
  findings.push(
    ...(await decideDialogContrast(
      page,
      await auditBothSchemes(page, "billing plan change dialog"),
    )),
  );
  await page.keyboard.press("Escape");
  await expect(change).toBeHidden();

  expect(findings, report(findings)).toEqual([]);
});
