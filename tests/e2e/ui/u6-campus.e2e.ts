import { expect, test, type Page, type Route } from "@playwright/test";

// U6 campus area (design doc §B.13, campus-admin-04, -09, -14, -20). TC-UX-601 against the static
// build: the API is answered in the browser (page.route) by a signed-in campus account, so the
// tablist, the URL state and the verification list-detail run on the real build on a desktop
// (chromium, 1280 px: pane) and a phone (mobile, Pixel 7: sheet). The copy is the Indonesian
// text of the spec. The journey against the running stack is stack/u6-campus-admin.e2e.ts.

/** A 1×1 PNG: an image evidence the detail shows inline (the CSP allows data: images). */
const PNG =
  "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=";

const CAMPUS_ORG = "0192a3b4-0000-7000-8000-000000000301";

type Student = {
  id: string;
  user_id: string;
  full_name: string;
  avatar_url: null;
  student_number: string;
  academic_email: string | null;
  has_evidence: boolean;
  status: "pending" | "verified" | "rejected";
  rejection_reason: string | null;
  verified_at: string | null;
  created_at: string;
};

function student(n: number, name: string, status: Student["status"]): Student {
  return {
    id: `0192a3b4-0000-7000-8000-00000000010${n}`,
    user_id: `0192a3b4-0000-7000-8000-00000000020${n}`,
    full_name: name,
    avatar_url: null,
    student_number: `230600000${n}`,
    academic_email: `${name.split(" ")[0].toLowerCase()}@kampus.ac.id`,
    has_evidence: true,
    status,
    rejection_reason: status === "rejected" ? "Foto KTM buram" : null,
    verified_at: status === "pending" ? null : "2026-11-10T08:00:00Z",
    created_at: `2026-11-0${n}T08:00:00Z`,
  };
}

const STUDENTS = [
  student(1, "Rina Mahasiswa", "pending"),
  student(2, "Budi Mahasiswa", "pending"),
  student(3, "Sari Mahasiswa", "verified"),
  student(4, "Tono Mahasiswa", "rejected"),
];

const json = (route: Route, body: unknown, status = 200) =>
  route.fulfill({
    status,
    contentType: "application/json",
    body: JSON.stringify(body),
  });

/** Signs a campus account in and answers the campus API from the fixture above. */
async function asCampus(page: Page) {
  // Anything else the shell asks for (unread counts and the like) is simply not there.
  await page.route("**/api/v1/**", (route) =>
    json(
      route,
      { success: false, message: "Not found", error: { code: "NOT_FOUND" } },
      404,
    ),
  );
  await page.route("**/api/v1/auth/refresh", (route) =>
    json(route, {
      success: true,
      data: {
        access_token: "u6-campus-test-token",
        user: {
          id: "0192a3b4-0000-7000-8000-000000000003",
          email: "campus@findme.local",
          role: "campus",
          email_verified: true,
          last_login_at: null,
        },
      },
    }),
  );
  await page.route("**/api/v1/auth/me", (route) =>
    json(route, {
      success: true,
      data: {
        id: "0192a3b4-0000-7000-8000-000000000003",
        email: "campus@findme.local",
        role: "campus",
        email_verified: true,
        last_login_at: null,
      },
    }),
  );
  await page.route("**/api/v1/organizations/me", (route) =>
    json(route, {
      success: true,
      data: { id: CAMPUS_ORG, name: "Universitas Demo FINDME", type: "campus" },
    }),
  );
  await page.route("**/api/v1/campus/dashboard", (route) =>
    json(route, {
      success: true,
      data: {
        campus_organization_id: CAMPUS_ORG,
        campus_name: "Universitas Demo FINDME",
        affiliations: { pending: 2, verified: 1, rejected: 1 },
      },
    }),
  );
  await page.route(
    (url) => url.pathname === "/api/v1/campus/students",
    (route) => {
      const q = new URL(route.request().url()).searchParams;
      const status = q.get("status");
      const term = (q.get("q") ?? "").toLowerCase();
      const items = STUDENTS.filter(
        (s) =>
          (!status || s.status === status) &&
          (term === "" ||
            s.full_name.toLowerCase().includes(term) ||
            s.student_number.includes(term)),
      );
      return json(route, {
        success: true,
        data: items,
        meta: {
          page: Number(q.get("page") ?? 1),
          per_page: 20,
          total: items.length,
          total_pages: 1,
        },
      });
    },
  );
  await page.route(
    "**/api/v1/campus/student-affiliations/*/evidence",
    (route) =>
      json(route, {
        success: true,
        data: { url: PNG, expires_at: "2099-01-01T00:00:00Z" },
      }),
  );
}

async function openStudents(page: Page, query = "") {
  await asCampus(page);
  await page.goto(`/campus/students${query}`);
  await expect(
    page.getByRole("heading", { level: 1, name: "Mahasiswa" }),
  ).toBeVisible();
}

function tab(page: Page, name: string) {
  return page.getByRole("tab", { name: new RegExp(`^${name}`) });
}

test.describe("TC-UX-601 campus students tablist and URL state", () => {
  test("TC-UX-601 arrow keys move through the tabs and the tab survives a reload", async ({
    page,
  }) => {
    await openStudents(page);
    await expect(
      page.getByRole("tablist", { name: "Status permintaan" }),
    ).toBeVisible();
    await expect(tab(page, "Menunggu")).toHaveAttribute(
      "aria-selected",
      "true",
    );
    await expect(tab(page, "Menunggu")).toContainText("2");
    await expect(tab(page, "Semua")).toContainText("4");
    await expect(
      page.getByRole("tabpanel").getByTestId("campus-student"),
    ).toHaveCount(2);

    await tab(page, "Menunggu").focus();
    await page.keyboard.press("ArrowRight");
    await expect(tab(page, "Terverifikasi")).toBeFocused();
    await expect(page).toHaveURL(/[?&]status=verified/);
    await expect(
      page.getByRole("tabpanel").getByTestId("campus-student"),
    ).toHaveText([/Sari Mahasiswa/]);

    await page.reload();
    await expect(tab(page, "Terverifikasi")).toHaveAttribute(
      "aria-selected",
      "true",
    );
    await expect(page.getByRole("tabpanel")).toContainText("Sari Mahasiswa");
  });

  test("TC-UX-601 the search lives in the URL and an empty search offers a reset", async ({
    page,
  }) => {
    await openStudents(page, "?status=all");
    await page
      .getByRole("searchbox", { name: "Cari nama atau NIM" })
      .fill("zzz");
    await expect(page).toHaveURL(/[?&]q=zzz/);
    await expect(
      page.getByRole("heading", {
        name: "Tidak ada mahasiswa yang cocok dengan “zzz”",
      }),
    ).toBeVisible();
    await page.getByRole("button", { name: "Hapus pencarian" }).click();
    await expect(page).not.toHaveURL(/[?&]q=/);
    await expect(
      page.getByRole("tabpanel").getByTestId("campus-student"),
    ).toHaveCount(4);
  });
});

test.describe("TC-UX-601 verification list-detail", () => {
  test('TC-UX-601 "Tinjau" shows the student and the evidence; Back closes it', async ({
    page,
    isMobile,
  }) => {
    await openStudents(page);
    const row = page
      .getByTestId("campus-student")
      .filter({ hasText: "Rina Mahasiswa" });
    await row.getByRole("button", { name: "Tinjau Rina Mahasiswa" }).click();
    await expect(page).toHaveURL(/[?&]selected=/);

    // From 1280 px a pane beside the list; on a phone a sheet titled with the name.
    const detail = isMobile
      ? page.getByRole("dialog", { name: "Rina Mahasiswa" })
      : page.getByRole("region", { name: "Detail mahasiswa" });
    await expect(detail).toBeVisible();
    await expect(detail).toContainText("2306000001");
    await expect(
      detail.getByRole("img", { name: "Bukti dari Rina Mahasiswa" }),
    ).toBeVisible();
    await expect(
      detail.getByRole("link", { name: "Buka bukti di tab baru" }),
    ).toHaveAttribute("target", "_blank");
    await expect(
      detail.getByRole("button", { name: "Verifikasi" }),
    ).toBeVisible();
    await expect(detail.getByRole("button", { name: "Tolak" })).toBeVisible();

    await page.goBack();
    await expect(page).not.toHaveURL(/[?&]selected=/);
    if (isMobile) await expect(page.getByRole("dialog")).toHaveCount(0);
    else
      await expect(
        page
          .getByRole("region", { name: "Detail mahasiswa" })
          .getByRole("heading", {
            name: "Pilih mahasiswa",
          }),
      ).toBeVisible();
  });

  test("TC-UX-601 the students page does not scroll sideways", async ({
    page,
  }) => {
    await openStudents(page, "?status=all");
    const overflow = await page.evaluate(
      () =>
        document.documentElement.scrollWidth -
        document.documentElement.clientWidth,
    );
    expect(overflow).toBeLessThanOrEqual(0);
  });
});

test.describe("TC-UX-601 campus dashboard", () => {
  test("TC-UX-601 the waiting verifications lead to the queue and the FAB posts an internship", async ({
    page,
  }) => {
    await asCampus(page);
    await page.goto("/campus");
    const waiting = page.getByRole("region", { name: "Verifikasi menunggu" });
    await expect(waiting).toContainText("2");
    await expect(
      page.getByRole("link", { name: "Posting magang" }).first(),
    ).toHaveAttribute("href", "/campus/jobs/new");
    await waiting.getByRole("link", { name: "Tinjau antrean" }).click();
    await expect(page).toHaveURL(/\/campus\/students$/);
    await expect(tab(page, "Menunggu")).toHaveAttribute(
      "aria-selected",
      "true",
    );
  });
});

/** The students as a server that remembers a decision, after `asCampus`. */
async function statefulDecisions(page: Page) {
  const students = STUDENTS.map((s) => ({ ...s }));
  await page.route(
    (url) => url.pathname === "/api/v1/campus/students",
    (route) => {
      const status = new URL(route.request().url()).searchParams.get("status");
      const items = students.filter((s) => !status || s.status === status);
      return json(route, {
        success: true,
        data: items,
        meta: { page: 1, per_page: 20, total: items.length, total_pages: 1 },
      });
    },
  );
  await page.route(
    /\/api\/v1\/campus\/student-affiliations\/[^/]+\/(verify|reject)$/,
    (route) => {
      const parts = new URL(route.request().url()).pathname.split("/");
      const s = students.find((x) => x.id === parts.at(-2));
      if (!s) return json(route, { success: false }, 404);
      if (parts.at(-1) === "verify") {
        Object.assign(s, { status: "verified", verified_at: "2026-11-26T08:00:00Z" });
      } else {
        Object.assign(s, {
          status: "rejected",
          verified_at: "2026-11-26T08:00:00Z",
          rejection_reason: "Foto KTM tidak terbaca",
        });
      }
      return json(route, { success: true, data: s });
    },
  );
}

async function openDecidable(page: Page, query: string) {
  await asCampus(page);
  await statefulDecisions(page);
  await page.goto(`/campus/students${query}`);
  await expect(page.getByRole("heading", { level: 1, name: "Mahasiswa" })).toBeVisible();
}

/** The element that has focus, described for an assertion message. */
function focused(page: Page) {
  return page.evaluate(() => {
    const el = document.activeElement;
    if (!el || el === document.body) return "body";
    return el.id ? `#${el.id}` : (el.getAttribute("data-preview-id") ?? el.tagName);
  });
}

test.describe("TC-UX-601 focus after a decision", () => {
  test("TC-UX-601 rejecting from the queue leaves focus in the list, not on the page body", async ({
    page,
  }) => {
    await openDecidable(page, "");
    const rina = page.getByTestId("campus-student").filter({ hasText: "Rina Mahasiswa" });
    await rina.getByRole("button", { name: "Tolak" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("textbox").fill("Foto KTM tidak terbaca");
    await dialog.getByRole("button", { name: "Tolak" }).click();
    await expect(dialog).toBeHidden();
    await expect(page.getByTestId("campus-student")).toHaveCount(1);
    await expect.poll(() => focused(page)).toBe("#campus-students-results");
  });

  test('TC-UX-601 verifying from "Semua" leaves focus on the student\'s "Tinjau"', async ({
    page,
  }) => {
    await openDecidable(page, "?status=all");
    const rina = page.getByTestId("campus-student").filter({ hasText: "Rina Mahasiswa" });
    await rina.getByRole("button", { name: "Verifikasi" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("button", { name: "Verifikasi" }).click();
    await expect(dialog).toBeHidden();
    await expect(rina.getByRole("button", { name: "Verifikasi" })).toHaveCount(0);
    await expect.poll(() => focused(page)).toBe(STUDENTS[0].id);
  });
});

test.describe("TC-UX-601 closing the detail", () => {
  // §B.13: `?selected` adds a history entry so Back closes the detail. Closing it in the page
  // takes that entry back too, so Back afterwards leaves the list instead of opening it again.
  test("TC-UX-601 after closing the detail, Back leaves the list instead of reopening it", async ({
    page,
    isMobile,
  }) => {
    await asCampus(page);
    await page.goto("/campus");
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await page.goto("/campus/students");
    await page.getByRole("button", { name: "Tinjau Rina Mahasiswa" }).click();
    await expect(page).toHaveURL(/[?&]selected=/);

    if (isMobile) {
      await expect(page.getByRole("dialog", { name: "Rina Mahasiswa" })).toBeVisible();
      await page.keyboard.press("Escape");
      await expect(page.getByRole("dialog")).toHaveCount(0);
    } else {
      await page.getByRole("button", { name: "Tutup detail" }).click();
    }
    await expect(page).toHaveURL(/\/campus\/students$/);

    await page.goBack();
    await expect(page).toHaveURL(/\/campus$/);
    await expect(page.getByRole("dialog")).toHaveCount(0);
  });

  test("TC-UX-601 a decision that closes the detail leaves one Back to the page before the list", async ({
    page,
    isMobile,
  }) => {
    await asCampus(page);
    await statefulDecisions(page);
    await page.goto("/campus");
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await page.goto("/campus/students");
    await page.getByRole("button", { name: "Tinjau Rina Mahasiswa" }).click();
    await expect(page).toHaveURL(/[?&]selected=/);
    const detail = isMobile
      ? page.getByRole("dialog", { name: "Rina Mahasiswa" })
      : page.getByRole("region", { name: "Detail mahasiswa" });
    await detail.getByRole("button", { name: "Verifikasi" }).click();
    await page
      .getByRole("dialog", { name: "Verifikasi mahasiswa ini?" })
      .getByRole("button", { name: "Verifikasi" })
      .click();
    await expect(page).toHaveURL(/\/campus\/students$/);

    await page.goBack();
    await expect(page).toHaveURL(/\/campus$/);
  });
});

test.describe("TC-UX-601 compact layout", () => {
  test("TC-UX-601 at 320px the waiting card wraps its button below the text", async ({
    page,
  }) => {
    await asCampus(page);
    await page.setViewportSize({ width: 320, height: 800 });
    await page.goto("/campus");
    const waiting = page.getByTestId("campus-waiting");
    await expect(waiting).toContainText("2");
    const text = waiting.locator("p");
    const cta = waiting.getByRole("link", { name: "Tinjau antrean" });
    // The words fit their column (nothing spills under the button) ...
    const spill = await text.evaluate((el) => el.scrollWidth - el.clientWidth);
    expect(spill, "the text spills out of its column").toBeLessThanOrEqual(0);
    // ... and the button sits on its own line, inside the card.
    const t = await text.boundingBox();
    const c = await cta.boundingBox();
    const card = await waiting.boundingBox();
    expect(t && c && c.y >= t.y + t.height).toBe(true);
    expect(c && card && c.x >= card.x && c.x + c.width <= card.x + card.width).toBe(true);
  });

  test("TC-UX-601 at 320px the student sheet takes the width minus the gutter and aligns its content", async ({
    page,
  }) => {
    await asCampus(page);
    await page.setViewportSize({ width: 320, height: 800 });
    await page.goto("/campus/students");
    await page.getByRole("button", { name: "Tinjau Rina Mahasiswa" }).click();
    const sheet = page.getByRole("dialog", { name: "Rina Mahasiswa" });
    await expect(sheet).toBeVisible();
    const box = await sheet.boundingBox();
    expect(box && Math.round(box.width)).toBe(320 - 32);

    // The title starts where the details below it start (one padding, not two). Both are
    // measured in the same frame, once the sheet's slide-in has finished.
    await sheet.evaluate((el) =>
      Promise.all(el.getAnimations().map((a) => a.finished)),
    );
    const offset = await sheet.evaluate((el) => {
      const title = el.querySelector("[data-slot=sheet-title]")?.getBoundingClientRect();
      const status = [...el.querySelectorAll("[data-slot=badge]")]
        .find((b) => b.textContent?.trim() === "Menunggu")
        ?.getBoundingClientRect();
      return title && status ? Math.abs(title.left - status.left) : null;
    });
    expect(offset).not.toBeNull();
    expect(offset).toBeLessThanOrEqual(1);

    // The student number is never broken in the middle.
    const lines = await sheet.getByText("2306000001", { exact: true }).evaluate((el) => {
      const range = document.createRange();
      range.selectNodeContents(el);
      return new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size;
    });
    expect(lines).toBe(1);
  });
});
