import { expect, test, type Page } from "@playwright/test";
import { submitLogin, submitRegister } from "../support/ratelimit";

// S12 (ADR-0024): the stack runs AI_PROVIDER=stub, so the answers are deterministic.
const PASSWORD = "SecurePass123!";

function uniqueEmail(tag: string): string {
  return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

/** A one-page PDF with one text line per entry and a valid cross-reference table. */
function makePdf(lines: string[]): Buffer {
  const esc = (s: string) =>
    s.replace(/\\/g, "\\\\").replace(/\(/g, "\\(").replace(/\)/g, "\\)");
  const content = `BT /F1 10 Tf 40 780 Td 12 TL\n${lines.map((l) => `(${esc(l)}) Tj T*`).join("\n")}\nET`;
  const objs = [
    "<< /Type /Catalog /Pages 2 0 R >>",
    "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
    "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
    `<< /Length ${content.length} >>\nstream\n${content}\nendstream`,
    "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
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

async function registerSeeker(page: Page, email: string) {
  await page.goto("/register");
  await page.getByLabel(/Pencari kerja/).check();
  await page.getByLabel("Nama lengkap").fill("E2E AI");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Kata sandi", { exact: true }).fill(PASSWORD);
  await page.getByLabel(/17 tahun/).check();
  await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
  await submitRegister(page, () => page.getByRole("button", { name: "Buat akun" }).click());
  // U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
  await page.getByRole("link", { name: "Lanjutkan", exact: true }).click();
  await expect(page).toHaveURL(/\/seeker$/);
}

// TC-AI-611, TC-AI-612, TC-AI-613, TC-AI-614, TC-AI-615, TC-AI-616, TC-AI-621, TC-AI-622,
// TC-AI-623, TC-AI-624, TC-AI-625: analyze an uploaded resume and create a career guide, then
// find both in the history.
test("TC-AI-611 analyze a resume and create a career guide", async ({
  page,
}) => {
  // A long journey: upload, analysis and guide each take a few seconds.
  test.setTimeout(90_000);
  await registerSeeker(page, uniqueEmail("ai"));

  await page.goto("/seeker/ai/resume");
  await expect(page.getByText("Belum ada CV")).toBeVisible();

  await page.goto("/seeker/profile");
  await page.getByLabel("Unggah CV").setInputFiles({
    name: "cv-ai.pdf",
    mimeType: "application/pdf",
    buffer: makePdf([
      "E2E AI",
      "e2e-ai@example.test | +62 812 3456 7890",
      "Summary",
      "Frontend developer building accessible apps with Svelte and TypeScript.",
      "Experience",
      "- Frontend Intern at Tokopedia, Jun 2025 - Aug 2025",
      "Education",
      "- S1 Computer Science, Universitas Indonesia, 2023 - Present",
      "Skills",
      "- JavaScript, TypeScript, Svelte, HTML, CSS, Git",
    ]),
  });
  await expect(
    page.getByTestId("resume-list").getByText("cv-ai.pdf"),
  ).toBeVisible();

  await page.goto("/seeker/ai/resume");
  await expect(page.getByText("Belum ada analisis")).toBeVisible();
  await expect(page.getByTestId("analyze-resume")).toHaveValue(/[0-9a-f-]{36}/);
  await page.getByTestId("analyze-submit").click();
  const result = page.getByTestId("analysis-result");
  await expect(result).toBeVisible({ timeout: 30_000 });
  await expect(page.getByTestId("ats-score")).toHaveText(/^\d{1,3}$/);
  await expect(page.getByTestId("analysis-file")).toContainText("cv-ai.pdf");
  await expect(page.getByTestId("keywords-found")).toContainText("Svelte");
  await expect(page.getByTestId("suggestion").first()).toBeVisible();
  await expect(page).toHaveURL(/\?analysis=/);
  await expect(page.getByTestId("analysis-history-item")).toHaveCount(1);

  // The analysis link survives a reload.
  await page.reload();
  await expect(page.getByTestId("analysis-file")).toContainText("cv-ai.pdf");

  await page.goto("/seeker/ai/career");
  await expect(page.getByText("Belum ada panduan")).toBeVisible();
  await page.getByTestId("career-role-input").fill("A");
  await page.getByTestId("career-submit").click();
  await expect(page.getByText("Minimal 2 karakter")).toBeVisible();
  // The client validation of the first submit settles asynchronously and writes the
  // submitted value back; fill again until the new value sticks.
  const role = page.getByTestId("career-role-input");
  await expect(async () => {
    await role.fill("  Frontend   Developer ");
    await page.waitForTimeout(300);
    await expect(role).toHaveValue("  Frontend   Developer ");
  }).toPass({ timeout: 10_000 });
  await page.getByTestId("career-submit").click();
  await expect(page.getByTestId("career-role")).toHaveText(
    "Menuju Frontend Developer",
    {
      timeout: 30_000,
    },
  );
  await expect(
    page.getByTestId("career-gap").locator("li").first(),
  ).toBeVisible();
  await expect(
    page.getByTestId("career-steps").locator("> li"),
  ).not.toHaveCount(0);
  await expect(
    page.getByTestId("career-resources").getByRole("link").first(),
  ).toHaveAttribute("href", /^https:\/\//);
  await expect(page.getByTestId("career-history-item")).toHaveCount(1);
});

// The AI tools are for seekers only: the employer area guard refuses them.
test("TC-AI-611 the AI pages are refused to an employer", async ({ page }) => {
  await page.goto("/login");
  await page.getByLabel("Email").fill("employer@findme.local");
  await page.getByLabel("Kata sandi").fill("DemoPass123!");
  await submitLogin(page, () => page.getByRole("button", { name: "Masuk" }).last().click());
  await expect(page).toHaveURL(/\/employer/);
  await page.goto("/seeker/ai/career");
  await expect(page.getByText("Akses ditolak")).toBeVisible();
});
