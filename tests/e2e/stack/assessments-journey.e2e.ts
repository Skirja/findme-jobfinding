import { expect, test, type Page } from "@playwright/test";
import { submitLogin, submitRegister } from "../support/ratelimit";

// S14 (ADR-0026): the stack runs AI_PROVIDER=stub. The stub writes 10 questions of 4 options;
// the question text names the attempt and question number ("Percobaan a, soal n") and the
// correct option of question n in attempt a is (a + n) % 4 (`llm.StubCorrectIndex`).
const PASSWORD = "SecurePass123!";
const OPTIONS = 4;

function uniqueEmail(tag: string): string {
  return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

async function registerSeeker(page: Page, email: string) {
  await page.goto("/register");
  await page.getByLabel(/Pencari kerja/).check();
  await page.getByLabel("Nama lengkap").fill("E2E Asesmen");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Kata sandi", { exact: true }).fill(PASSWORD);
  await page.getByLabel(/17 tahun/).check();
  await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
  await submitRegister(page, () => page.getByRole("button", { name: "Buat akun" }).click());
  // U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
  await page.getByRole("link", { name: "Lanjutkan", exact: true }).click();
  await expect(page).toHaveURL(/\/seeker$/);
}

/**
 * Answers the open session's questions: right (the stub's correct option) or wrong (the
 * next one), leaving out the question numbers in `skip`.
 */
async function answerAll(page: Page, right: boolean, skip: number[] = []) {
  const questions = page.getByTestId("assess-question");
  await expect(questions).toHaveCount(10, { timeout: 20_000 });
  for (let i = 0; i < 10; i++) {
    const q = questions.nth(i);
    const text = await q.locator("legend").innerText();
    const match = /Percobaan (\d+), soal (\d+)/.exec(text);
    expect(match, `stub question text: ${text}`).not.toBeNull();
    const attempt = Number(match?.[1]);
    const n = Number(match?.[2]);
    if (skip.includes(n)) continue;
    const correct = (attempt + n) % OPTIONS;
    const pick = right ? correct : (correct + 1) % OPTIONS;
    await q.getByTestId("assess-option").nth(pick).click();
  }
}

// TC-AI-631, TC-AI-632, TC-AI-633, TC-AI-634, TC-AI-635, TC-AI-636, TC-AI-637: a seeker adds a
// skill, finds its assessment, fails a timed attempt, passes the next one (one question left
// unanswered after confirming), earns the badge, sees it on the profile, and cannot start the
// passed assessment again.
test("TC-AI-631 skill assessment: list, fail, retry, pass and earn a badge", async ({
  page,
}) => {
  test.setTimeout(120_000);
  await registerSeeker(page, uniqueEmail("assess"));

  // FR-631: without skills there is nothing to assess.
  await page.goto("/seeker/assessments");
  await expect(page.getByText("Belum ada keahlian untuk diuji")).toBeVisible();
  await expect(page.getByText("Belum ada lencana")).toBeVisible();

  await page.goto("/seeker/profile");
  await page.getByLabel("Cari keahlian…").fill("JavaScript");
  await page.getByRole("button", { name: "+ JavaScript" }).click();
  await expect(
    page.locator("#skills").getByText("JavaScript", { exact: true }),
  ).toBeVisible();
  // FR-637: the profile shows the badges section, empty for now.
  await expect(
    page.locator("#badges").getByText("Belum ada lencana"),
  ).toBeVisible();

  await page.goto("/seeker/assessments");
  const card = page
    .getByTestId("assess-card")
    .filter({ hasText: "JavaScript" });
  await expect(card).toBeVisible({ timeout: 20_000 });
  await expect(card.getByTestId("assess-title")).toHaveText(
    "Asesmen JavaScript",
  );
  await expect(card.getByTestId("assess-attempts")).toHaveText("Percobaan 0/3");
  await expect(card.getByTestId("assess-best")).toHaveText("Belum dinilai");

  // The skill filter narrows the list through ?skill_id=.
  await page
    .getByTestId("assess-skill-filter")
    .selectOption({ label: "JavaScript" });
  await expect(page).toHaveURL(/skill_id=[0-9a-f-]{36}/);
  await expect(page.getByTestId("assess-card")).toHaveCount(1);

  // FR-632: a timed session with multiple-choice questions.
  await card.getByTestId("assess-open").click();
  await expect(page).toHaveURL(/\/seeker\/assessments\/[0-9a-f-]{36}$/);
  await page.getByTestId("assess-start").click();
  await expect(page.getByTestId("assess-timer")).toHaveText(/^\d{2}:\d{2}$/, {
    timeout: 20_000,
  });

  // FR-633, FR-636: a failed attempt has a score and leaves two attempts.
  await answerAll(page, false);
  await expect(page.getByTestId("assess-progress")).toHaveText(
    "10 dari 10 terjawab",
  );
  await page.getByTestId("assess-submit").click();
  const result = page.getByTestId("assess-result");
  await expect(result).toHaveAttribute("data-passed", "false");
  await expect(page.getByTestId("assess-result-score")).toHaveText("Skor 0");
  await expect(page.getByTestId("assess-result-correct")).toHaveText(
    "0 dari 10 benar",
  );
  await expect(page.getByTestId("assess-result-attempts")).toHaveText(
    "Sisa percobaan: 2",
  );

  // FR-633, FR-634, FR-635: the next attempt passes with one question unanswered (90).
  await page.getByTestId("assess-try-again").click();
  await answerAll(page, true, [10]);
  await page.getByTestId("assess-submit").click();
  await expect(page.getByTestId("assess-confirm-dialog")).toContainText(
    "1 soal belum dijawab",
  );
  await page.getByTestId("assess-confirm-submit").click();
  await expect(result).toHaveAttribute("data-passed", "true");
  await expect(page.getByTestId("assess-result-score")).toHaveText("Skor 90");
  await expect(page.getByTestId("assess-result-badge")).toContainText(
    "JavaScript",
  );
  await expect(page.getByTestId("assess-result-verified")).toBeVisible();

  // FR-637: the badge is on the profile.
  await page.getByTestId("assess-view-badges").click();
  await expect(page).toHaveURL(/\/seeker\/profile/);
  const badge = page.locator("#badges").getByTestId("skill-badge");
  await expect(badge).toHaveCount(1);
  await expect(badge.getByTestId("skill-badge-name")).toHaveText("JavaScript");
  await expect(badge.getByTestId("skill-badge-score")).toHaveText("Skor 90");

  // FR-636: a passed assessment cannot start again.
  await page.goto("/seeker/assessments");
  const passed = page
    .getByTestId("assess-card")
    .filter({ hasText: "JavaScript" });
  await expect(passed.getByTestId("assess-passed")).toBeVisible();
  await expect(passed.getByTestId("assess-attempts")).toHaveText(
    "Percobaan 2/3",
  );
  await expect(passed.getByTestId("assess-best")).toHaveText("Skor terbaik 90");
  await expect(passed.getByTestId("assess-open")).toBeDisabled();
  await expect(
    page.getByTestId("badges").getByTestId("skill-badge"),
  ).toHaveCount(1);
});

// Assessments are for seekers only: the employer area guard refuses the page.
test("TC-AI-631 the assessments page is refused to an employer", async ({
  page,
}) => {
  await page.goto("/login");
  await page.getByLabel("Email").fill("employer@findme.local");
  await page.getByLabel("Kata sandi").fill("DemoPass123!");
  await submitLogin(page, () => page.getByRole("button", { name: "Masuk" }).last().click());
  await expect(page).toHaveURL(/\/employer/);
  await page.goto("/seeker/assessments");
  await expect(page.getByText("Akses ditolak")).toBeVisible();
});

// TC-AI-638, TC-JOB-340: the employer sees the seeded applicant's ATS score and Go badge in the
// pipeline, opens the applicant's public profile from it and sees the same badge there (seeds
// S8 + S14: Budi Santoso applied to Data Analyst Intern and holds a verified Go badge, 85).
test("TC-AI-638 the employer sees an applicant's badges in the pipeline and the public profile", async ({
  page,
}) => {
  const jobId = "01990000-0000-7000-8000-000000000711";
  const seekerId = "01990000-0000-7000-8000-000000000001";
  await page.goto("/login");
  await page.getByLabel("Email").fill("employer@findme.local");
  await page.getByLabel("Kata sandi").fill("DemoPass123!");
  await submitLogin(page, () => page.getByRole("button", { name: "Masuk" }).last().click());
  await expect(page).toHaveURL(/\/employer/);

  await page.goto(`/employer/applicants/${jobId}`);
  const row = page
    .getByTestId("applicants-table")
    .getByRole("row")
    .filter({ hasText: "Budi Santoso" });
  await expect(row).toContainText("78", { timeout: 20_000 });
  await expect(row).toContainText("Go");

  await row.getByTestId("applicant-name").click();
  await expect(page).toHaveURL(
    new RegExp(`/employer/applicants/${jobId}/${seekerId}$`),
  );
  await expect(
    page.getByRole("heading", { name: "Budi Santoso" }),
  ).toBeVisible();
  const badge = page
    .getByTestId("public-skill-badges")
    .getByTestId("skill-badge")
    .filter({ hasText: "Go" });
  await expect(badge.getByTestId("skill-badge-score")).toHaveText("Skor 85");

  await page.getByTestId("applicant-profile-back").click();
  await expect(page).toHaveURL(new RegExp(`/employer/applicants/${jobId}$`));
});
