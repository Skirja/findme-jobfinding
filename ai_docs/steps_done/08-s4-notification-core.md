# Sesi 08 — S4 Notification core

**Tanggal:** 2026-11-10 02:10 WIB
**Status:** completed (lokal; PR dibuka di akhir sesi)

## Yang dikerjakan
- Slice S4 (FR-901..909) di branch `slice/S4-notification-core`, 12 commit di atas `fb69695`:
  - inbox in-app (list dengan filter `is_read`/`type` + page, mark read, read-all, delete);
  - preferensi GET/PATCH;
  - consumer event (`notification-contacts`: `user.registered`/`user.deleted`; `notification-organization-verification`);
  - email worker dengan retry/backoff dan `email_logs`;
  - adapter Brevo + SMTP;
  - web: bell di header, `/notifications`, `/notifications/preferences`.
- Demo browser (agent Opus effort low) dua kali. Code review xhigh dua putaran: 13 temuan di putaran 1 dan 7 di putaran 2, semuanya diperbaiki kecuali 1 yang di-skip.
- Dokumen: TRACEABILITY FR-901..909 ✅, checkbox TODO S4 + delivered note, API §11, ERD §11, TDD §4.3 dan env.

## Perubahan
- **Ditambah:**
  - `contracts/openapi/notification/{notifications,schemas}.yaml`;
  - migrasi `20261109175808_notifications.sql`;
  - `services/notification/internal/{domain,app/mail,app/notify(+notifytest),adapter/brevo,adapter/postgres/store.go,transport/events/*,transport/http/notification_handlers.go}`;
  - `seeds/S4.sql`;
  - `apps/web/src/lib/features/notifications/**`, `routes/(auth)/notifications/**`;
  - e2e `stack/notification-journey`, `ui/notification-guards`.
- **Diubah:**
  - Notification: `cmd/notification/main.go` (wiring, retry consumer), `transport/grpc/email.go` (memakai `app/mail`, menulis `email_logs`), `adapter/smtp` (mengembalikan Message-ID), config (Brevo, `WEB_ORIGIN`, `JWKS_URL`);
  - `compose.yaml`, `.env.example`;
  - web di luar Owns, perubahan minimal: `#lib/nav.ts` (`LocalizedPath`), cast di `LanguageSwitcher`, `auth/navigation.ts`, `verify-email`, `invitations/accept`; `lib/api/account-cache.ts` (`forgetAccount`); `routes/+layout.svelte`; `SiteHeader` (bell).
- **Dihapus:** `services/notification/internal/transport/grpc/templates.go`, dipindah ke `app/mail/transactional.go`.

## Keputusan
Owner mendelegasikan keputusan ke agent; semua dicatat di TODO delivered note, API §11, ERD §11, dan TDD §4.3.
- **Preferensi:**
  - `email_notifications` adalah saklar master email event;
  - toggle tipe yang mati menahan in-app dan email;
  - `payment` dan `organization_verified` tanpa toggle.
- **List:** berbasis page, `meta` = PageMeta + `unread_count` (global, tidak dipengaruhi filter).
- **Email:**
  - di-queue di transaksi consumer; worker 5 detik dengan lease 2 menit dan `SKIP LOCKED`;
  - retry 30 detik / 2 menit / 10 menit, maksimal 4 attempt; error 4xx permanen;
  - Brevo dipakai kalau API key di-set, selain itu SMTP;
  - email event bilingual (id lalu en), karena event tidak membawa bahasa.
- **In-app:** title/body disimpan dalam bahasa Indonesia, plus `data.kind` yang dirender web sesuai bahasa UI.
- **Route web:** satu route untuk semua role (`/notifications`, seperti `/account`).

## Verifikasi
- Go notification:
  - `go test -race ./...` → 32 lulus;
  - `go test -race -tags=integration ./...` → 41 lulus;
  - `golangci-lint` → 0 issue.
- Monorepo:
  - `pnpm gen` → tanpa drift;
  - `pnpm lint` 22/22, `pnpm typecheck` 21/21, `pnpm test` 21/21;
  - OpenAPI lint valid, `validate:schemas` 8 valid.
- Web: vitest 163 lulus; svelte-autofixer bersih (saran `$effect` clamp dan `use:enhance` sengaja diabaikan).
- E2E:
  - stack 9/9 lulus. `TC-USER-201` sekali flaky di run paralel, lalu lulus 2× saat diulang;
  - UI chromium + mobile 74/74;
  - `TC-NOTIF-909` lulus setelah fix terakhir.
- Migrasi notification `down` → `up` → `seed` di stack dev: berhasil.
- Dites manual: ya, dengan agent browser (Opus low) tiga kali.
  - Final: aksi cepat pada 2 item PASS (setelah data employer di-set 2 unread), badge muncul ±3,5 detik setelah registrasi, regresi PASS.
- Setelah PR dibuka (tindak lanjut hook):
  - ADR 0004/0005/0007/0008/0009/0011/0018 dicek; semuanya dipatuhi;
  - coverage ADR-0018: domain 100%, app/mail 93,4%, app/notify 91,9%;
  - lonceng polling 3 detik selama 30 detik setelah sign-in/registrasi;
  - waktu relatif berjalan (`createSubscriber`, tick 30 detik);
  - `Known` (dead code) dihapus;
  - `pnpm lint`/`typecheck`/`test` hijau; Go 39 unit + 48 integrasi lulus; e2e 83/83 lulus.

## Review
- Direview: `main...slice/S4-notification-core` dengan code-review xhigh 2×.
  - Putaran 1: 13 temuan → 12 fixed, 1 skipped (key per-user di bell dipertahankan).
  - Putaran 2: 7 temuan → 7 fixed.
- Verifikasi review atas delta yang belum direview (perbaikan putaran 2 + tindak lanjut pasca-PR, `48cca50..HEAD`): 1 temuan (warm-up lonceng ter-reset saat objek `session.user` diganti) → fixed.
  - Setelah itu tidak ada perubahan kode lagi, kecuali penggabungan commit.
  - Diverifikasi ulang: lint, typecheck, vitest 164, e2e 83/83, dan QA browser Opus low (badge ±0,3 detik setelah registrasi; polling 3 detik selama 30 detik, lalu 30 detik).
- Commit branch disatukan menjadi satu commit (`2075d31`, permintaan owner: tidak ada commit per task). Commit per batch sempat dibuat selama sesi, lalu digabung.
- **Review xhigh penuh atas kode final** (diminta hook): 7 temuan, semua diperbaiki.
  - Tombstone `erased_users` (migrasi `20261109193752`) supaya registrasi yang di-redeliver atau event verifikasi setelah akun dihapus tidak menghidupkan lagi data user.
  - `MarkEmailSent` tetap mencatat `sent` untuk email yang terlanjur terkirim walau sempat dibatalkan.
  - Warm-up lonceng hanya untuk sign-in/registrasi, tidak saat halaman dimuat.
  - Live region di lonceng (WCAG 4.1.3).
  - Konstanta string `RecipientDeletedMessage`.
  - Satu query `CountNotificationTotals` untuk total dan unread.
  - Diverifikasi ulang:
    - lint, typecheck, test (22/21/21);
    - Go unit dan integrasi lulus; coverage notify 92%, mail 93,4%;
    - migrasi `erased_users` down/up;
    - e2e 83/83;
    - QA browser Opus low: semua langkah PASS, termasuk aksi cepat pada 2 item (data employer di-set 2 unread). Badge muncul ±3,4 detik setelah registrasi, dan tidak ada polling cepat setelah reload.

## Batasan saat ini
- Request unread count lonceng kadang terkirim 2× saat halaman dimuat (boros, tapi tidak salah).
- Durable baru mulai dari awal stream: deploy pertama mengirim welcome ke akun 7 hari terakhir.
- Email event tidak punya preferensi bahasa (dikirim bilingual).
- `LocalizedPath` sengaja diketik sebagai satu route ID (`'/(marketing)'`). Type check `resolve()` untuk path lokal tidak lagi memvalidasi route.
- Retry consumer start hanya untuk error sementara (stream belum ada, timeout, no responders).

## Next action
- Owner mereview dan merge PR S4. Setelah merge, cek CI `main` dan jalankan e2e manual.
