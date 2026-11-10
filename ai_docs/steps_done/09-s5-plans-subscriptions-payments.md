# Sesi 09 — S5 Plans, subscriptions, payments, entitlements

**Tanggal:** 2026-11-10 10:57 WIB
**Status:** completed. PR #16 sudah dibuka; branch di-squash jadi satu commit.

## Yang dikerjakan
- Slice S5 (FR-501..FR-522) di branch `slice/S5-payments`, di atas `5e6486d` (S4 sudah merge lewat PR #15).
- **Payment:**
  - plan publik, harga kredit, subscribe dan pembelian kredit dengan `Idempotency-Key`;
  - checkout Xendit Payments API v3 (adapter `xendit` + `stub`);
  - webhook `/webhooks/xendit`;
  - trial, cancel, invoice (list dan detail);
  - entitlement gRPC: Reserve, Commit, Release, GetOrganizationEntitlements;
  - campus partnership plan (lazy);
  - scheduler: reservation expiry, reminder, expiry, housekeeping.
- **Job:** RPC baru `GetMemberOrganization` (caller Payment).
- **Notification:** consumer `notification-payment` untuk `payment.completed`, `subscription.expiring`, dan `subscription.expired`, plus 3 template email.
- **Web:**
  - kartu plan di `/pricing`;
  - `/employer/billing` (plan aktif, pemakaian, trial dengan konfirmasi, cancel, kredit, invoice);
  - `/employer/billing/result` (polling invoice);
  - `/employer/billing/invoices/[id]`;
  - menu "Tagihan & paket";
  - kind notifikasi payment.
- **go-kit:** `httpx.DeferredValidator` + extension `x-defer-validation`, supaya token webhook dicek sebelum body divalidasi.
- **Gateway:** router Traefik `api-fallback` (`/api/`, `/webhooks/`, priority 2 → auth). Path API yang tidak dimiliki service kini dijawab JSON 404, tidak lagi 405 dari container web.

## Perubahan
- **Ditambah:**
  - `contracts/openapi/payment/{billing,schemas,webhooks}.yaml`
  - `contracts/proto/findme/payment/v1/entitlement.proto`
  - `contracts/events/{payment/completed,subscription/expiring,subscription/expired}.v1.schema.json`
  - `services/payment/internal/**` (domain, app/billing, adapter postgres/xendit/stub/job, transport http/grpc)
  - migrasi `20261110022027_billing.sql`, `seeds/S5.sql`
  - `services/notification/internal/transport/events/{payment_completed,subscription_expiring,subscription_expired}.go`
  - `apps/web/src/lib/features/billing/**`, `apps/web/src/routes/employer/billing/**`
  - `tests/e2e/{stack/billing-journey,ui/billing-guards}.e2e.ts`
- **Diubah (minimal, di luar Owns):**
  - `contracts/proto/findme/job/v1/organization.proto`
  - `services/job/internal/{app/organization/reads.go,transport/grpc/organization.go}`
  - `services/notification/{cmd/notification/main.go,internal/app/mail/templates.go}`
  - `packages/go-kit/httpx/validate.go`
  - `apps/web/src/lib/features/{auth/AccountMenu.svelte,notifications/text.ts}`
  - `routes/(marketing)/pricing/+page.svelte`
  - `compose.yaml`, `.env.example`, `infra/traefik/dynamic/routes.yml`
  - `ai_docs/{API,TDD,ERD,TRACEABILITY,TODO}.md`
- **Dihapus:** tidak ada.

## Keputusan
Owner mendelegasikan semua keputusan ke rekomendasi agent (lihat API §8, "Owner decisions 2026-11-10").

**Scope dan otorisasi**
- **Organisasi:** Payment membaca organisasi pemanggil lewat Job `GetMemberOrganization`. Endpoint employer:
  - role selain employer → 403 `ROLE_NOT_ALLOWED`;
  - tanpa organisasi → 404 `ORGANIZATION_NOT_FOUND`;
  - baca langganan: semua anggota company;
  - endpoint lain: billing permission (owner/hr), selain itu 403 `FORBIDDEN`.
- **Campus partnership:** diberikan saat Payment pertama kali melihat organisasi tanpa langganan live (dari Reserve atau Entitlements), lewat `GetOrganizationBillingInfo`. Tanpa consumer event baru.

**Langganan dan periode**
- **Satu langganan live per org:** dijaga partial unique index. Capture mengganti plan live, lalu emit `subscription.expired` dengan `reason=replaced`; Notification diam untuk `replaced`. Cancel langsung berakhir tanpa refund (`reason=cancelled`).
- **`end_date` eksklusif:** `end = start + duration_days`. UI dan email menampilkan "berlaku sampai" `end − 1` hari.
- **Trial:** subscription aktif dari plan pilihan, 14 hari, 3 post; ditautkan lewat `free_trials.subscription_id`; status API `trial`. Ditolak saat ada plan berbayar live (409 `INVALID_STATE`) atau setelah trial sekali (409 `DUPLICATE_RESOURCE`). `GET /payment/subscription` mengembalikan `meta.trial_available`.

**Checkout dan idempotency**
- **Reference provider:** nomor invoice `INV-<tahun>-<6 digit>` dari sequence.
- **Kegagalan provider:** penolakan pasti → invoice failed, sub/purchase cancelled, replay 502. Ambigu → `reconciling`, tidak di-retry, diselesaikan oleh webhook. `in_flight` lebih dari 5 menit → `reconciling`.
- **Replay:** plan dicek setelah klaim idempotency, jadi replay tetap jalan walau plan ditarik.
- **Idempotency-Key** hanya wajib untuk `subscribe` dan `post-purchases`. `trial` dan `cancel` idempoten alami. Tercatat di API sebagai tafsir ADR-0015.

**Webhook**
- **Urutan proses:** cek token (constant time) → hash body → validasi tertunda.
- **Hasil per kasus:**
  - reference tidak dikenal → 404;
  - mismatch → 422 (receipt `rejected`);
  - replay sama → jawaban pertama;
  - beda hash → 409.
- **Status invoice:** failure atau expiry untuk invoice yang sudah paid adalah no-op; expiry → `void`.
- **Kasus khusus:**
  - capture untuk org yang hilang tetap dicatat tanpa event;
  - pembayaran kedua untuk invoice yang sudah paid dicatat dan diberi log warn.
- **Rute kembar:** `/api/v1/webhooks/xendit` (hasil generate) di-override menjadi 404.

**Entitlement**
- **Lock:** advisory lock per organisasi (`LockOrganization`) untuk reserve, settle, capture, trial, dan cancel.
- **Hold:** dipotong dari `posts_used` saat reserve; dikembalikan saat release atau expiry. TTL 10 menit.
- **Kode gRPC:**
  - `ResourceExhausted`: kuota habis;
  - `AlreadyExists`: key dipakai ulang;
  - `FailedPrecondition`: generation basi atau state salah.

**Lain-lain**
- **Harga kredit:** env `FINDME_PAYMENT_POST_CREDIT_PRICE_IDR` (99 000), 1–50 per pembelian.
- **Provider:** env `PAYMENT_PROVIDER` (nama dari ADR) `stub|xendit`. Channel `FINDME_PAYMENT_XENDIT_CHANNEL_CODE` default `DANA`.
- **Plan publik** (Starter/Pro/Enterprise) hanya di seed dev; campus plan lewat migrasi.
- **Fitur plan di web** dibangun dari flag (i18n), bukan dari teks `features` server.

## Verifikasi
- **Gen dan lint:**
  - `pnpm gen`: bersih, tanpa drift;
  - `pnpm lint`, `pnpm typecheck`, `pnpm test`: hijau (22, 21, 21 task) setelah fix review putaran 2.
- **Integrasi** (`TESTCONTAINERS_RYUK_DISABLED=true go test -race -tags=integration ./...`): payment, job, notification, go-kit semua lulus. Satu flake start container 0.08 s di `adapter/postgres`, lulus saat di-rerun.
- **golangci-lint** (`--build-tags=integration`): payment, job, notification 0 issue.
- **Contracts:** redocly lint valid; `validate:schemas` 11 valid.
- **E2E:**
  - `stack` billing-journey 2/2;
  - final: seluruh `stack` 10/10 dengan `--workers=1`;
  - `TC-UI-1202` (S2) sempat gagal karena batas register 10/menit per IP terlampaui oleh registrasi tambahan S5. Dua tes billing digabung jadi satu journey dengan satu employer;
  - UI `chromium+mobile` 80/80 dengan `--workers=1`. `TC-UI-1203` theme toggle flaky saat paralel.
- **Dites manual:** ya.
  - Demo browser subagent Opus low: 9/10 lulus, lalu 10 temuan UX diperbaiki.
  - Tes akhir pertama: 9/10. Satu-satunya FAIL (405 di `/api/v1/webhooks/xendit`, dari gateway) sudah diperbaiki lewat `api-fallback`.
  - Tes akhir ulang (Opus low) setelah semua fix: 9/9 lulus, tanpa bug.

## Review
- **Putaran 1:** `/code-review xhigh main...HEAD` di `a1371d6` → NEEDS CHANGES, 13 temuan, semua fixed (`02857ee`).
- **Putaran 2:** `/code-review xhigh` di `02857ee` → 8 temuan; 5 fixed (`7e59578`), 3 skipped:
  - late capture checkout lama menggantikan plan baru;
  - cache gRPC membership;
  - refactor loop scheduler.
- **Setelah review:** diff fix putaran 2 diperiksa ulang secara inline. Ditemukan 1 masalah: `lastValidDay` melempar error untuk tanggal yang tidak valid; sudah diberi guard dan tes. Ditambah fix gateway 405 dan penggabungan e2e. Diff perubahan setelah putaran 2 (`7e59578`..HEAD) direview terarah: 1 temuan (assertion 'Aktif' ambigu di e2e gabungan), sudah diperbaiki dan e2e lulus. Semua tes dan tes browser akhir lulus.

## Batasan saat ini
- **Bukan red-first:** tes S5 ditulis setelah implementasi, menyimpang dari urutan AGENTS §3.
- **Activation "last capture wins":** checkout lama yang dibayar belakangan menggantikan plan yang lebih baru.
- **Xendit belum diuji dengan kunci asli:** adapter mengikuti dokumen v3; channel harus punya action `REDIRECT_CUSTOMER`/`WEB_URL`.
- **Docker Desktop (Windows):** port forward Traefik/Mailpit/Garage kadang macet setelah rebuild; perlu `up -d --force-recreate --no-deps <svc>`.
- **Membership:** setiap endpoint billing memanggil Job `GetMemberOrganization` (3× per load dashboard).
- **Label "Close" dialog** shadcn masih bahasa Inggris (komponen bersama).
- **Python di Windows** menulis CRLF; repo memakai `core.autocrlf=true`, jadi blob tetap LF.

## Next action
- Owner review dan merge PR #16. Setelah merge, cek CI `main` dan jalankan e2e manual.
