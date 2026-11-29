import {
  expect,
  test,
  type Locator,
  type Page,
  type Route,
} from "@playwright/test";

// U3 job search (UI-02, design doc §B.4, ADR-0037, TDD §7.5): the canonical list-detail layout,
// active filter chips, the Indonesian salary format and the filter sheet on phones. The static
// build has no backend, so the search API is answered here with contract-shaped fixtures
// (`GET /jobs`, `GET /public/jobs/{slug}`, `GET /categories`); every visitor is signed out.

/** A 1x1 PNG, so the organization logo renders as an image (the CSP allows data: images). */
const LOGO =
  "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=";

const ORG = {
  id: "01990000-0000-7000-8000-000000000301",
  type: "company",
  name: "PT Contoh Kreatif",
  slug: "pt-contoh-kreatif",
  logo_url: LOGO,
  verification_status: "verified",
} as const;

function job(n: number, title: string) {
  return {
    id: `01990000-0000-7000-8000-00000000070${n}`,
    slug: `${title.toLowerCase().replace(/\s+/g, "-")}-000${n}`,
    title,
    organization: ORG,
    employment_type: "full_time",
    experience_level: "entry_level",
    location_city: "Jakarta Selatan",
    location_province: "DKI Jakarta",
    is_remote: true,
    salary_min: 5_000_000,
    salary_max: 8_000_000,
    currency: "IDR",
    duration_months: null,
    application_deadline: null,
    is_featured: n === 1,
    is_sponsored: n === 2,
    view_count: 10,
    application_count: 2,
    posted_at: new Date(Date.now() - 2 * 86_400_000).toISOString(),
    is_saved: false,
  };
}

const JOBS = [
  job(1, "Frontend Intern"),
  job(2, "Data Analyst Entry Level Lulusan Baru"),
  job(3, "Product Designer"),
];
const FRONTEND = JOBS[0];

function detail(item: (typeof JOBS)[number]) {
  return {
    ...item,
    description:
      "Bergabunglah dengan tim produk untuk membangun antarmuka web yang cepat dan mudah diakses.",
    requirements: "Menguasai HTML, CSS dan JavaScript.",
    start_date: null,
    experience_years_min: 0,
    visibility: "public",
    audience_organization_id: null,
    category: null,
    required_skills: [
      { id: "01990000-0000-7000-8000-000000000901", name: "Svelte" },
    ],
    nice_to_have_skills: [],
    status: "active",
    closed_at: null,
    updated_at: item.posted_at,
    similar_jobs: [],
  };
}

/**
 * Answers the search API; returns the query of every `GET /jobs` call, newest last. `total`
 * gives the number of matches of a query (45 by default).
 */
async function mockSearchApi(
  page: Page,
  total: (query: URLSearchParams) => number = () => 45,
): Promise<URLSearchParams[]> {
  const searches: URLSearchParams[] = [];
  const json = (route: Route, body: unknown) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify(body),
    });
  await page.route(/\/api\/v1\/jobs(\?.*)?$/, (route) => {
    const query = new URL(route.request().url()).searchParams;
    searches.push(query);
    const p = Number(query.get("page") ?? "1");
    return json(route, {
      success: true,
      data: JOBS,
      meta: { page: p, per_page: 20, total: total(query), total_pages: 3 },
    });
  });
  await page.route(/\/api\/v1\/public\/jobs\/[^/?]+$/, (route) => {
    const slug = new URL(route.request().url()).pathname.split("/").pop();
    const found = JOBS.find((j) => j.slug === slug);
    if (!found) {
      return route.fulfill({
        status: 404,
        contentType: "application/json",
        body: JSON.stringify({
          success: false,
          message: "not found",
          error: { code: "NOT_FOUND" },
        }),
      });
    }
    return json(route, { success: true, data: detail(found) });
  });
  await page.route(/\/api\/v1\/categories(\?.*)?$/, (route) =>
    json(route, { success: true, data: [] }),
  );
  return searches;
}

async function open(page: Page, path: string, width: number, height = 900) {
  await page.setViewportSize({ width, height });
  await page.goto(path);
  await expect(
    page.getByRole("button", { name: /^(Ganti tema|Toggle theme)$/ }),
  ).toBeEnabled();
  await expect(page.getByTestId("job-card")).toHaveCount(JOBS.length);
}

function results(page: Page) {
  return page.getByRole("region", { name: "Hasil pencarian" });
}

function preview(page: Page) {
  return page.getByRole("region", { name: "Pratinjau lowongan" });
}

test.describe("TC-UX-305 active filter chips and the salary format", () => {
  test('TC-UX-305 filters add chips, "5.000.000" reaches the URL and the API as 5000000, and survive a reload', async ({
    page,
  }) => {
    const searches = await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 1280);
    await expect(page.getByRole("group", { name: "Filter aktif" })).toHaveCount(
      0,
    );

    const filters = page.getByRole("form", { name: "Filter lowongan" });
    const types = filters.getByRole("group", { name: "Jenis pekerjaan" });
    const internship = types.getByRole("button", {
      name: "Magang",
      exact: true,
    });
    await internship.click();
    await expect(internship).toHaveAttribute("aria-pressed", "true");
    await filters.getByLabel("Minimal").fill("5.000.000");
    await filters.getByRole("button", { name: "Terapkan" }).click();

    await expect(page).toHaveURL(/[?&]employment_type=internship(&|$)/);
    await expect(page).toHaveURL(/[?&]salary_min=5000000(&|$)/);
    await expect(page).toHaveURL(/[?&]q=intern(&|$)/);
    await expect.poll(() => searches.at(-1)?.get("salary_min")).toBe("5000000");
    expect(searches.at(-1)?.getAll("employment_type")).toEqual(["internship"]);

    const chips = page.getByRole("group", { name: "Filter aktif" });
    await expect(chips.getByText("2 filter aktif")).toBeVisible();
    await expect(
      chips.getByRole("button", { name: "Hapus filter Magang" }),
    ).toBeVisible();
    await expect(
      chips.getByRole("button", { name: /^Hapus filter Gaji: .*5\.000\.000/ }),
    ).toBeVisible();

    // URL round trip: a reload rebuilds the chips and shows the amount grouped again.
    await page.reload();
    await expect(
      chips.getByRole("button", { name: "Hapus filter Magang" }),
    ).toBeVisible();
    await expect(filters.getByLabel("Minimal")).toHaveValue("5.000.000");
    await expect(
      types.getByRole("button", { name: "Magang", exact: true }),
    ).toHaveAttribute("aria-pressed", "true");
  });

  test('TC-UX-305 removing a chip drops only that filter, and "Hapus semua" keeps the keyword', async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(
      page,
      "/jobs?q=intern&employment_type=internship&location_city=Bandung&salary_min=5000000&page=2",
      1280,
    );
    const chips = page.getByRole("group", { name: "Filter aktif" });
    await expect(chips.getByText("3 filter aktif")).toBeVisible();

    await chips.getByRole("button", { name: /^Hapus filter Gaji: / }).click();
    await expect(page).not.toHaveURL(/salary_min=/);
    await expect(page).toHaveURL(/[?&]employment_type=internship(&|$)/);
    await expect(page).toHaveURL(/[?&]location_city=Bandung(&|$)/);
    await expect(page).not.toHaveURL(/[?&]page=/);
    await expect(chips.getByText("2 filter aktif")).toBeVisible();
    await expect(
      page.getByRole("form", { name: "Filter lowongan" }).getByLabel("Minimal"),
    ).toHaveValue("");
    // Focus stays among the chips (on the one before the last chip removed), so removing several
    // in a row needs no hunting.
    await expect(
      chips.getByRole("button", { name: "Hapus filter Kota: Bandung" }),
    ).toBeFocused();

    await chips
      .getByRole("button", { name: "Hapus semua", exact: true })
      .click();
    await expect(page).toHaveURL(/\/jobs\?q=intern$/);
    await expect(page.getByRole("group", { name: "Filter aktif" })).toHaveCount(
      0,
    );
  });

  test("TC-UX-305 a salary that is not an amount is shown as an error, not dropped", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 1280);
    const filters = page.getByRole("form", { name: "Filter lowongan" });
    const min = filters.getByLabel("Minimal");
    await min.fill("lima juta");
    await filters.getByRole("button", { name: "Terapkan" }).click();
    await expect(min).toHaveAttribute("aria-invalid", "true");
    await expect(min).toHaveValue("lima juta");
    await expect(filters.getByText(/misalnya 5\.000\.000/)).toBeVisible();
    await expect(page).toHaveURL(/\/jobs\?q=intern$/);
  });

  test("TC-UX-305 on a phone the filters open in a bottom sheet that applies with the result count", async ({
    page,
  }) => {
    const searches = await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 412);
    await expect(
      page.getByRole("form", { name: "Filter lowongan" }),
    ).toHaveCount(0);
    await page.getByRole("button", { name: /^Filter/ }).click();
    const sheet = page.getByRole("dialog", { name: "Filter lowongan" });
    await expect(sheet).toBeVisible();
    await sheet
      .getByRole("group", { name: "Jenis pekerjaan" })
      .getByRole("button", { name: "Magang", exact: true })
      .click();
    await sheet.getByLabel("Minimal").fill("5.000.000");
    const show = sheet.getByRole("button", { name: /^Tampilkan \d+ hasil$/ });
    await expect(show).toBeVisible();
    await show.click();
    await expect(sheet).toBeHidden();
    await expect(page).toHaveURL(/[?&]salary_min=5000000(&|$)/);
    await expect(page).toHaveURL(/[?&]employment_type=internship(&|$)/);
    expect(searches.some((q) => q.get("salary_min") === "5000000")).toBe(true);
    await expect(
      page
        .getByRole("group", { name: "Filter aktif" })
        .getByText("2 filter aktif"),
    ).toBeVisible();
    await expect(page.getByRole("button", { name: /^Filter/ })).toContainText(
      "2",
    );
  });
});

test.describe("TC-UX-310 list-detail with ?selected", () => {
  test("TC-UX-310 at 1280px a card opens the preview pane through ?selected and Back closes it", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 1280);
    await expect(preview(page)).toBeVisible();
    await expect(
      preview(page).getByRole("heading", { name: "Pilih lowongan" }),
    ).toBeVisible();

    await results(page)
      .getByRole("button", { name: `Pratinjau ${FRONTEND.title}` })
      .click();
    await expect(page).toHaveURL(
      new RegExp(`[?&]selected=${FRONTEND.slug}(&|$)`),
    );
    await expect(page).toHaveURL(/[?&]q=intern(&|$)/);
    await expect(
      preview(page).getByRole("heading", { level: 2, name: FRONTEND.title }),
    ).toBeVisible();
    await expect(
      preview(page).getByText(/antarmuka web yang cepat/),
    ).toBeVisible();
    await expect(
      preview(page).getByRole("link", { name: "Buka detail lowongan" }),
    ).toHaveAttribute("href", `/jobs/${FRONTEND.slug}`);
    // The list stays in place next to the preview.
    await expect(page.getByTestId("job-card")).toHaveCount(JOBS.length);

    await page.goBack();
    await expect(page).toHaveURL(/\/jobs\?q=intern$/);
    await expect(
      preview(page).getByRole("heading", { name: "Pilih lowongan" }),
    ).toBeVisible();
    await expect(page.getByTestId("job-card")).toHaveCount(JOBS.length);
  });

  test("TC-UX-310 at 1280px a shared ?selected link opens the preview, and Back from the detail page restores it", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, `/jobs?q=intern&page=2&selected=${FRONTEND.slug}`, 1280);
    await expect(
      preview(page).getByRole("heading", { level: 2, name: FRONTEND.title }),
    ).toBeVisible();

    await preview(page)
      .getByRole("link", { name: "Buka detail lowongan" })
      .click();
    await expect(page).toHaveURL(new RegExp(`/jobs/${FRONTEND.slug}$`));
    await expect(
      page.getByRole("heading", { level: 1, name: FRONTEND.title }),
    ).toBeVisible();

    await page.goBack();
    await expect(page).toHaveURL(
      new RegExp(`/jobs\\?q=intern&page=2&selected=${FRONTEND.slug}$`),
    );
    await expect(
      preview(page).getByRole("heading", { level: 2, name: FRONTEND.title }),
    ).toBeVisible();
    await expect(page.getByTestId("job-card")).toHaveCount(JOBS.length);
  });

  test("TC-UX-310 at 1280px the job title is still a link to the detail page", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 1280);
    await results(page).getByRole("link", { name: FRONTEND.title }).click();
    await expect(page).toHaveURL(new RegExp(`/jobs/${FRONTEND.slug}$`));
  });

  for (const width of [1024, 412]) {
    test(`TC-UX-310 at ${width}px there is no preview pane: a card opens the detail page and Back restores the list query`, async ({
      page,
    }) => {
      await mockSearchApi(page);
      await open(
        page,
        `/jobs?q=intern&page=2&selected=${FRONTEND.slug}`,
        width,
      );
      await expect(preview(page)).toHaveCount(0);
      await expect(
        results(page).getByRole("button", {
          name: `Pratinjau ${FRONTEND.title}`,
        }),
      ).toHaveCount(0);

      // A click anywhere on the card opens the job.
      await page
        .getByTestId("job-card")
        .first()
        .click({ position: { x: 24, y: 24 } });
      await expect(page).toHaveURL(new RegExp(`/jobs/${FRONTEND.slug}$`));
      await expect(
        page.getByRole("heading", { level: 1, name: FRONTEND.title }),
      ).toBeVisible();

      await page.goBack();
      await expect(page).toHaveURL(/\/jobs\?q=intern&page=2/);
      await expect(page.getByTestId("job-card")).toHaveCount(JOBS.length);
    });
  }

  test("TC-UX-310 at 320px the job cards and their badges fit without sideways scrolling", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 320);
    const overflow = await page.evaluate(
      () =>
        document.documentElement.scrollWidth -
        document.documentElement.clientWidth,
    );
    expect(overflow, "the page scrolls sideways").toBeLessThanOrEqual(0);
    for (const card of await page.getByTestId("job-card").all()) {
      const spill = await card.evaluate((el) => {
        const box = el.getBoundingClientRect();
        return Math.max(
          0,
          ...[...el.querySelectorAll('[data-slot="badge"]')].map(
            (b) => b.getBoundingClientRect().right - box.right,
          ),
          el.scrollWidth - el.clientWidth,
        );
      });
      expect(spill, "a badge spills out of its card").toBeLessThanOrEqual(0);
    }
  });

  test("TC-UX-310 the pager moves focus to the results heading and keeps the query", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 1280);
    const pager = page.getByRole("navigation", { name: "Halaman" });
    await pager.getByRole("link", { name: "Halaman 2", exact: true }).click();
    await expect(page).toHaveURL(/\/jobs\?q=intern&page=2$/);
    await expect(
      results(page).getByRole("heading", { name: "45 lowongan" }),
    ).toBeFocused();
  });
});

test.describe("TC-UX-305 the filter panel never disagrees with what it applies", () => {
  test('TC-UX-305 in the phone sheet "Atur ulang" clears the salary fields as well as the filters', async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, "/jobs?salary_min=5000000&salary_max=8000000", 412);
    await page.getByRole("button", { name: /^Filter/ }).click();
    const sheet = page.getByRole("dialog", { name: "Filter lowongan" });
    await expect(sheet.getByLabel("Minimal")).toHaveValue("5.000.000");
    await expect(sheet.getByLabel("Maksimal")).toHaveValue("8.000.000");

    await sheet.getByRole("button", { name: "Atur ulang" }).click();
    // What the fields show is what the footer applies: nothing.
    await expect(sheet.getByLabel("Minimal")).toHaveValue("");
    await expect(sheet.getByLabel("Maksimal")).toHaveValue("");
    await sheet.getByRole("button", { name: /^Tampilkan/ }).click();
    await expect(sheet).toBeHidden();
    await expect(page).toHaveURL(/\/jobs$/);
  });

  test("TC-UX-305 at 1280px an inverted salary range stops the keyword search and the sidebar, and takes focus to it", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto("/jobs?q=intern");
    await expect(page.getByTestId("job-card")).toHaveCount(JOBS.length);
    const filters = page.getByRole("form", { name: "Filter lowongan" });
    const min = filters.getByLabel("Minimal");
    await min.fill("9.000.000");
    await filters.getByLabel("Maksimal").fill("1.000.000");

    const keyword = page.getByRole("searchbox");
    await keyword.fill("designer");
    await keyword.press("Enter");
    await expect(min).toBeFocused();
    await expect(min).toBeInViewport();
    await expect(
      filters.getByText("Gaji minimal tidak boleh melebihi gaji maksimal."),
    ).toBeInViewport();
    await expect(page).toHaveURL(/\/jobs\?q=intern$/);

    await keyword.focus();
    await filters.getByRole("button", { name: "Terapkan" }).click();
    await expect(min).toBeFocused();
    await expect(page).toHaveURL(/\/jobs\?q=intern$/);
  });

  test("TC-UX-305 in the phone sheet an inverted salary range keeps the sheet open with focus on it", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 412);
    await page.getByRole("button", { name: /^Filter/ }).click();
    const sheet = page.getByRole("dialog", { name: "Filter lowongan" });
    const min = sheet.getByLabel("Minimal");
    await min.fill("9.000.000");
    await sheet.getByLabel("Maksimal").fill("1.000.000");
    await sheet.getByRole("button", { name: /^Tampilkan/ }).click();
    await expect(sheet).toBeVisible();
    await expect(min).toBeFocused();
    await expect(page).toHaveURL(/\/jobs\?q=intern$/);
  });

  test("TC-UX-305 reopening the sheet never shows the count of edits that were dropped", async ({
    page,
  }) => {
    // Interns are few: a count of 7 can only come from the internship filter.
    await mockSearchApi(page, (q) => (q.has("employment_type") ? 7 : 45));
    await open(page, "/jobs?q=intern", 412);
    const button = page.getByRole("button", { name: /^Filter/ });
    await button.click();
    const sheet = page.getByRole("dialog", { name: "Filter lowongan" });
    await sheet
      .getByRole("group", { name: "Jenis pekerjaan" })
      .getByRole("button", { name: "Magang", exact: true })
      .click();
    const show = sheet.getByRole("button", { name: /^Tampilkan/ });
    await expect(show).toHaveText("Tampilkan 7 hasil");

    // Closing the sheet drops the edit; its count must not come back with the sheet.
    await page.keyboard.press("Escape");
    await expect(sheet).toBeHidden();
    await button.click();
    await expect(sheet).toBeVisible();
    await expect(
      sheet
        .getByRole("group", { name: "Jenis pekerjaan" })
        .getByRole("button", { name: "Magang", exact: true }),
    ).toHaveAttribute("aria-pressed", "false");
    expect(await show.textContent()).not.toContain("7");
    await expect(show).toHaveText("Tampilkan 45 hasil");
  });

  test("TC-UX-305 a salary the field cannot hold is not applied from the URL either", async ({
    page,
  }) => {
    const searches = await mockSearchApi(page);
    // 16 digits: more than the salary field accepts (15).
    await open(page, "/jobs?q=intern&salary_min=1000000000000000", 1280);
    const min = page
      .getByRole("form", { name: "Filter lowongan" })
      .getByLabel("Minimal");
    await expect(min).toHaveValue("");
    await expect(min).not.toHaveAttribute("aria-invalid", "true");
    expect(searches.at(-1)?.has("salary_min")).toBe(false);
    await expect(page.getByRole("group", { name: "Filter aktif" })).toHaveCount(
      0,
    );
  });
});

test.describe("TC-UX-310 the preview keeps unapplied filter edits", () => {
  test("TC-UX-310 at 1280px previewing a job or changing the page keeps the sidebar edits", async ({
    page,
  }) => {
    const searches = await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 1280);
    const filters = page.getByRole("form", { name: "Filter lowongan" });
    const internship = filters
      .getByRole("group", { name: "Jenis pekerjaan" })
      .getByRole("button", { name: "Magang", exact: true });
    const min = filters.getByLabel("Minimal");
    await internship.click();
    await min.fill("5.000.000");

    await results(page)
      .getByRole("button", { name: `Pratinjau ${FRONTEND.title}` })
      .click();
    await expect(page).toHaveURL(new RegExp(`[?&]selected=${FRONTEND.slug}`));
    await expect(
      preview(page).getByRole("heading", { level: 2, name: FRONTEND.title }),
    ).toBeVisible();
    await expect(internship).toHaveAttribute("aria-pressed", "true");
    await expect(min).toHaveValue("5.000.000");

    await page
      .getByRole("navigation", { name: "Halaman" })
      .getByRole("link", { name: "Halaman 2", exact: true })
      .click();
    await expect(page).toHaveURL(/[?&]page=2(&|$)/);
    await expect(internship).toHaveAttribute("aria-pressed", "true");
    await expect(min).toHaveValue("5.000.000");

    await filters.getByRole("button", { name: "Terapkan" }).click();
    await expect(page).toHaveURL(/[?&]employment_type=internship(&|$)/);
    await expect(page).toHaveURL(/[?&]salary_min=5000000(&|$)/);
    await expect.poll(() => searches.at(-1)?.get("salary_min")).toBe("5000000");
  });
});

test.describe("TC-UX-313 crawlable paging (TDD §6.5)", () => {
  test("TC-UX-313 the search pager is made of links with the filters, rel=prev/next and the current page", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, "/jobs?q=intern&employment_type=internship&page=2", 1280);
    const pager = page.getByRole("navigation", { name: "Halaman" });
    const prev = pager.getByRole("link", { name: "Sebelumnya" });
    const next = pager.getByRole("link", { name: "Berikutnya" });
    await expect(prev).toHaveAttribute("rel", "prev");
    await expect(prev).toHaveAttribute(
      "href",
      "/jobs?q=intern&employment_type=internship",
    );
    await expect(next).toHaveAttribute("rel", "next");
    await expect(next).toHaveAttribute(
      "href",
      "/jobs?q=intern&employment_type=internship&page=3",
    );
    await expect(
      pager.getByRole("link", { name: "Halaman 2", exact: true }),
    ).toHaveAttribute("aria-current", "page");
    await expect(
      pager.getByRole("link", { name: "Halaman 1", exact: true }),
    ).toHaveAttribute("href", "/jobs?q=intern&employment_type=internship");
  });

  test("TC-UX-313 the blog pager is made of links too", async ({ page }) => {
    const post = (n: number) => ({
      slug: `artikel-${n}`,
      title: `Artikel ${n}`,
      excerpt: "Ringkasan artikel.",
      category: "career_tips",
      og_image: null,
      published_at: "2026-11-20T03:00:00Z",
      updated_at: "2026-11-20T03:00:00Z",
    });
    await page.route(/\/api\/v1\/content\/blog(\?.*)?$/, (route) =>
      route.fulfill({
        json: {
          success: true,
          data: [post(1), post(2)],
          meta: { page: 1, per_page: 12, total: 30, total_pages: 3 },
        },
      }),
    );
    await page.setViewportSize({ width: 1280, height: 900 });
    await page.goto("/blog");
    const pager = page.getByRole("navigation", { name: "Halaman artikel" });
    await expect(
      pager.getByRole("link", { name: "Halaman 2", exact: true }),
    ).toHaveAttribute("href", "/blog?page=2");
    await expect(pager.getByRole("link", { name: "Berikutnya" })).toHaveAttribute(
      "rel",
      "next",
    );
  });
});

test.describe("TC-UX-314 job semantics: heading outline, logos and badges", () => {
  test("TC-UX-314 the job titles are h3 under the results heading", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 1280);
    await expect(
      results(page).getByRole("heading", { level: 2, name: "45 lowongan" }),
    ).toBeVisible();
    for (const job of JOBS) {
      await expect(
        results(page).getByRole("heading", { level: 3, name: job.title }),
      ).toBeVisible();
    }
    await expect(results(page).getByRole("heading", { level: 2 })).toHaveCount(
      1,
    );
  });

  test("TC-UX-314 the logo beside an organization name is decorative", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 1280);
    const logos = results(page).locator("img");
    await expect(logos).toHaveCount(JOBS.length);
    for (const img of await logos.all()) {
      await expect(img).toHaveAttribute("alt", "");
    }

    await page.goto(`/jobs/${FRONTEND.slug}`);
    await expect(
      page.getByRole("heading", { level: 1, name: FRONTEND.title }),
    ).toBeVisible();
    // The organization link is read as its name once, not "PT X PT X" (audit public-22).
    const orgLink = page
      .getByRole("main")
      .getByRole("link", { name: ORG.name, exact: true })
      .first();
    await expect(orgLink).toBeVisible();
    await expect(orgLink.locator("img")).toHaveAttribute("alt", "");
  });

  test("TC-UX-314 Sponsor and Unggulan keep their own badge style from the card to the detail", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(page, "/jobs?q=intern", 1280);
    const fill = (badge: Locator) =>
      badge.evaluate((el) => getComputedStyle(el).backgroundColor);
    const cards = page.getByTestId("job-card");
    const featured = await fill(
      cards.nth(0).getByText("Unggulan", { exact: true }),
    );
    const sponsored = await fill(
      cards.nth(1).getByText("Bersponsor", { exact: true }),
    );
    expect(featured).not.toBe(sponsored);

    for (const [job, label, colour] of [
      [JOBS[0], "Unggulan", featured],
      [JOBS[1], "Bersponsor", sponsored],
    ] as const) {
      await page.goto(`/jobs/${job.slug}`);
      await expect(
        page.getByRole("heading", { level: 1, name: job.title }),
      ).toBeVisible();
      const badge = page
        .getByRole("main")
        .locator("header")
        .getByText(label, { exact: true });
      expect(await fill(badge)).toBe(colour);
    }
  });

  test("TC-UX-314 at 320px an active filter chip shows its whole value", async ({
    page,
  }) => {
    await mockSearchApi(page);
    await open(
      page,
      "/jobs?salary_min=5000000&salary_max=8000000&location_city=Kota%20Administrasi%20Jakarta%20Selatan",
      320,
    );
    const chips = page
      .getByRole("group", { name: "Filter aktif" })
      .getByRole("listitem");
    await expect(chips).toHaveCount(2);
    for (const chip of await chips.all()) {
      const cut = await chip.evaluate((li) =>
        [...li.querySelectorAll("span")].some(
          (s) => s.scrollWidth > s.clientWidth + 1,
        ),
      );
      expect(cut, "a chip label is cut off").toBe(false);
    }
    const overflow = await page.evaluate(
      () =>
        document.documentElement.scrollWidth -
        document.documentElement.clientWidth,
    );
    expect(overflow).toBeLessThanOrEqual(0);
  });
});
