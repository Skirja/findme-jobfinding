import { expect, test, type Page } from "@playwright/test";
import { submitRegister } from "../support/ratelimit";

const PASSWORD = "SecurePass123!";

function uniqueEmail(tag: string): string {
  return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

async function registerEmployerWithCompany(page: Page) {
  await page.goto("/register");
  await page.getByLabel(/Pemberi kerja/).check();
  await page.getByLabel("Nama lengkap").fill("E2E Jobs Owner");
  await page.getByLabel("Email").fill(uniqueEmail("jobs"));
  await page.getByLabel("Kata sandi", { exact: true }).fill(PASSWORD);
  await page.getByLabel(/17 tahun/).check();
  await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
  await submitRegister(page, () => page.getByRole("button", { name: "Buat akun" }).click());
  // U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
  await page.getByRole("link", { name: "Lanjutkan", exact: true }).click();
  await expect(page).toHaveURL(/\/employer$/);
  await page.goto("/employer/organization");
  await page.getByLabel("Nama", { exact: true }).fill(`E2E Jobs ${Date.now()}`);
  await page.getByRole("button", { name: "Buat organisasi" }).click();
  await expect(page.getByText("Langkah 2 dari 2")).toBeVisible();
}

// TC-JOB-301, TC-JOB-304, TC-JOB-305, TC-JOB-306, TC-JOB-309, TC-JOB-303, TC-JOB-310: one
// employer (the Auth register limit is shared by the stack suite) creates a draft, is
// stopped by the FR-310 rules, publishes without posts (refused), starts the free trial,
// publishes with the remaining quota shown, then closes, duplicates and deletes jobs.
test("TC-JOB-304 draft → publish with quota → close → duplicate → delete", async ({
  page,
}) => {
  await registerEmployerWithCompany(page);
  await page.goto("/employer/jobs");
  await expect(
    page.getByRole("heading", { name: "Belum ada lowongan" }),
  ).toBeVisible();

  // Create: FR-310 validation first, then a valid draft.
  await page.getByRole("link", { name: "Buat lowongan" }).first().click();
  await expect(page).toHaveURL(/\/employer\/jobs\/new$/);
  await page.getByLabel("Judul lowongan").fill("Dev");
  await page.getByLabel("Deskripsi pekerjaan").fill("Terlalu pendek.");
  await page.getByRole("button", { name: "Simpan draf" }).click();
  await expect(page.getByText("Judul minimal 5 karakter.")).toBeVisible();
  await expect(page.getByText("Deskripsi minimal 50 karakter.")).toBeVisible();

  await page.getByLabel("Judul lowongan").fill("Frontend Intern E2E");
  await page
    .getByLabel("Deskripsi pekerjaan")
    .fill(
      "Membangun antarmuka web dengan Svelte bersama tim produk.\n- Komponen\n- Tes",
    );
  await page.getByLabel("Kota").fill("Jakarta");
  // The salary sits on the "Kompensasi" step of the editor stepper (design doc §B.11).
  await page.getByRole("button", { name: "Lanjut: Detail" }).click();
  await page.getByRole("button", { name: "Lanjut: Kompensasi" }).click();
  await page.getByLabel("Gaji minimum").fill("3000000");
  await page.getByLabel("Gaji maksimum").fill("5000000");
  await page.getByRole("button", { name: "Simpan draf" }).click();
  await expect(page.getByText("Draf lowongan dibuat")).toBeVisible();
  await expect(page).toHaveURL(/\/employer\/jobs\/[0-9a-f-]{36}$/);
  await expect(
    page.getByRole("heading", { name: "Frontend Intern E2E" }),
  ).toBeVisible();

  // Publish without a plan: the dialog shows no posts left and points to billing.
  await page.getByRole("button", { name: "Terbitkan", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByText("Kuota posting habis.")).toBeVisible();
  // The shared dialog's close button is labelled in the UI language.
  await expect(
    dialog.getByRole("button", { name: "Tutup", exact: true }),
  ).toBeVisible();
  await expect(
    dialog.getByRole("button", { name: "Terbitkan sekarang" }),
  ).toBeDisabled();
  await dialog.getByRole("button", { name: "Batal" }).click();

  // Free trial (3 posts), then publish.
  await page.goto("/employer/billing");
  const starter = page
    .getByRole("listitem")
    .filter({ has: page.getByRole("heading", { name: "Starter" }) });
  await starter.getByRole("button", { name: "Coba gratis 14 hari" }).click();
  await page.getByRole("button", { name: "Mulai uji coba" }).click();
  await expect(page.getByText("Uji coba Starter dimulai.")).toBeVisible();

  await page.goto("/employer/jobs");
  const row = page
    .getByRole("listitem")
    .filter({ hasText: "Frontend Intern E2E" });
  await expect(row.getByText("Draf")).toBeVisible();
  await row.getByRole("button", { name: /Aksi untuk/ }).click();
  await page.getByRole("menuitem", { name: "Terbitkan" }).click();
  await expect(dialog.getByText("Sisa posting paket")).toBeVisible();
  await expect(
    dialog.getByText("Penerbitan ini memakai kuota paket."),
  ).toBeVisible();
  await dialog.getByRole("button", { name: "Terbitkan sekarang" }).click();
  await expect(page.getByText("sudah terbit")).toBeVisible();
  await expect(row.getByText("Aktif")).toBeVisible();

  // Duplicate: a new draft opens in the editor.
  await row.getByRole("button", { name: /Aksi untuk/ }).click();
  await page.getByRole("menuitem", { name: "Duplikat" }).click();
  await expect(page.getByText("Draf salinan dibuat")).toBeVisible();
  await expect(page).toHaveURL(/\/employer\/jobs\/[0-9a-f-]{36}$/);
  await expect(page.getByText("Draf", { exact: true })).toBeVisible();

  // Close the active job.
  await page.goto("/employer/jobs");
  await page.getByRole("button", { name: /^Aktif/ }).click();
  const active = page
    .getByRole("listitem")
    .filter({ hasText: "Frontend Intern E2E" });
  await expect(active).toHaveCount(1);
  await active.getByRole("button", { name: /Aksi untuk/ }).click();
  await page.getByRole("menuitem", { name: "Tutup lowongan" }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Tutup lowongan" })
    .click();
  await expect(page.getByText("Lowongan ditutup")).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Tidak ada lowongan dengan status ini" }),
  ).toBeVisible();

  // Delete the draft copy.
  await page.getByRole("button", { name: /^Draf/ }).click();
  const draft = page
    .getByRole("listitem")
    .filter({ hasText: "Frontend Intern E2E" });
  await expect(draft).toHaveCount(1);
  await draft.getByRole("button", { name: /Aksi untuk/ }).click();
  await page.getByRole("menuitem", { name: "Hapus" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Hapus" }).click();
  await expect(page.getByText("Lowongan dihapus")).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Tidak ada lowongan dengan status ini" }),
  ).toBeVisible();
});
