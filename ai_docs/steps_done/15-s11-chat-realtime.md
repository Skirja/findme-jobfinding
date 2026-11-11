# Sesi 15 — S11 Chat (realtime)

**Tanggal:** 2026-11-11 WIB
**Status:** completed

## Yang dikerjakan
- Slice S11 (FR-401..FR-415) selesai end-to-end di branch `slice/S11-chat` lewat skill `impl-todo`.
- Backend Chat:
  - REST: ws-ticket, list/get/create conversation, messages (cursor), kirim (REST fallback), lampiran (presign), read, archive, block, presence.
  - Gateway WebSocket `/ws`: tiket sekali pakai terikat origin, otorisasi per frame, fan-out Valkey per user, presence TTL 30 s.
  - Sweep email unread, consumer `session_revoked` dan `user.deleted`.
- RPC baru: User `GetUserSummaries` dan Job `GetJobSummaries`. Chat ditambahkan ke allowlist Job `GetMemberOrganization`.
- Notification: consumer `notification-messages` dan template `message_unread`.
- Web: route bersama `/messages` dan `/messages/[id]`:
  - inbox dengan tab dan titik presence;
  - percakapan dengan riwayat, tanda baca, indikator ketik, lampiran, arsip/blokir;
  - socket auto-reconnect dengan tiket baru, dan fallback REST + polling;
  - link "Pesan" di header, tombol "Kirim pesan" di halaman pelamar employer.
- Seed `services/chat/seeds/S11.sql`, e2e `tests/e2e/stack/chat-journey.e2e.ts`.

## Perubahan
- Ditambah:
  - kontrak: `contracts/openapi/chat/{chat,schemas}.yaml`, `contracts/events/message/unread.v1.schema.json`;
  - migrasi `services/chat/migrations/20261111132401_chat.sql`;
  - Chat: `services/chat/internal/{domain,app/chat,adapter/{postgres,redis,directory,s3},transport/{http,ws,events}}`;
  - Notification: `services/notification/internal/transport/events/message_unread.go`;
  - web: `apps/web/src/lib/features/chat/**`, `apps/web/src/routes/(auth)/messages/**`;
  - ADR-0023.
- Diubah:
  - kontrak: `contracts/websocket/v1/*`, proto user/job;
  - User: `profiles.sql`, `skills.go`, gRPC `profile.go`;
  - Job: `jobs.sql`, `publish.go`, `applications.go`, gRPC `jobs.go`/`organization.go` (allowlist);
  - Notification: `templates.go`, `main.go`;
  - web: `notifications/text.ts`, `SiteHeader.svelte`, `ApplicantsPage.svelte`, messages id/en;
  - infra: `infra/garage/init.sh` (CORS + lifecycle `findme-chat`), `compose.yaml`, `.env.example` (`FINDME_CHAT_ALLOWED_ORIGINS`), `.redocly.lint-ignore.yaml`;
  - docs: API/TDD/ERD/TODO/TRACEABILITY.
- Tes S5 `TC_PAY_508` diubah: Chat kini diizinkan memanggil `GetMemberOrganization` (penolakan diuji dengan caller `ai`). Alasannya allowlist berubah lewat ADR-0023.
- Dihapus: tidak ada.

## Keputusan
ADR-0023 berstatus Proposed (keputusan agen):
- **Peserta dan organisasi:** percakapan selalu seeker ↔ employer, dan employer wajib punya company. Organisasi employer disimpan di `conversations.organization_id`.
- **Job:** `job_id` divalidasi lewat `GetJobSummaries`. Pasangan + job yang sama → `200` dengan percakapan yang ada.
- **List:** cursor (default 20) dengan filter `status`. `GET /chat/conversations/{id}` ditambahkan.
- **Status:** archived/blocked berlaku untuk kedua peserta. Pesan baru membuka arsip. Blokir final (`409 INVALID_STATE`).
- **Lampiran:** `findme-chat`, JPG/PNG/WebP/PDF/DOCX ≤ 5 MB, presign → `attachment_key`.
- **Gateway:**
  - tiket `chat:ws_ticket:<sha256>` (SET NX EX 30, GETDEL), dengan allowlist origin = `FINDME_WEB_ORIGIN` + `FINDME_CHAT_ALLOWED_ORIGINS`;
  - socket maksimal 15 menit, ditutup dengan kode 4001; sesi dicabut juga 4001 lewat `chat:control`;
  - socket yang diam 3 menit diputus;
  - fan-out lewat channel per user `chat:user:<id>`.
- **Presence:**
  - `away` dilaporkan lewat `ping.status`, lalu diagregasi per user di gateway;
  - `GET /presence` hanya untuk diri sendiri atau partner percakapan.
- **Email unread:** dikirim setelah 1 jam (pesan maksimal 24 jam), satu email per burst sampai pesan dibaca (`messages.unread_notified_at`).
- **Batas laju:** tiket 30, create 20, kirim 60 (WS berbagi bucket `sendMessage`), lampiran 20 per menit.
- **Erasure:** `user.deleted` menghapus percakapan, lampiran, dan presence user.

## Verifikasi
- Root `pnpm gen && pnpm lint && pnpm typecheck && pnpm test`: hijau (22/21/21 task), terakhir dijalankan setelah perbaikan tes akhir.
- Tes integrasi:
  - Chat `go test -race -tags=integration -p 1 ./...`: semua ok (app 16 tes, ws 6, http 1, postgres);
  - user, job, notification: ok. Satu run notification gagal karena testcontainers ("rootless Docker"), lulus saat diulang.
- e2e stack `-g TC-CHAT`: 3/3 lulus (live chat, inbox/akses, fallback REST dengan WebSocket diblok).
- Tes browser:
  - demo pertama 13/15 → perbaikan → retest 6/6;
  - tes akhir 17/19 lolos, 1 dilewati (fallback; kemudian dibuktikan oleh e2e), 2 catatan UI → diperbaiki → retest 3/3.
- Dites manual: ya, lewat subagent Opus low di stack Docker.

## Review
Direview: `main...HEAD` dua kali dengan `code-review xhigh` → NEEDS CHANGES, lalu diperbaiki.
- **Putaran 1:** 15 temuan, 12 diperbaiki. 3 dilewati:
  - invalidasi list per pesan, supaya unread count tetap dari server;
  - Unsubscribe di bawah mutex, untuk mencegah race subscribe/unsubscribe;
  - tes web tidak red-first, karena tidak bisa diperbaiki mundur.
- **Putaran 2:** 8 temuan, 6 diperbaiki. 2 dilewati:
  - duplikat saat retry setelah socket putus, karena butuh kunci idempotensi di kontrak;
  - cache job 10 menit untuk validasi create, karena risikonya kecil.

Setelah review, kode masih berubah dan perubahan ini tidak direview ulang:
- perbaikan putaran 2;
- perbaikan dari tes akhir: tinggi kotak percakapan / komposer mobile, teks percakapan terblokir yang kosong, tes e2e fallback REST.

## Batasan saat ini
- **Presence:**
  - multi-instance eventually consistent;
  - tab tersembunyi yang di-throttle browser bisa tampil offline di antara ping (TTL 30 s sesuai SRS).
- **Blokir:** tidak dipush live ke pihak lain; terlihat setelah refetch atau saat mengirim (409).
- **Mulai percakapan:** seeker tidak bisa memulai lewat UI (tidak tahu user id employer); hanya employer dari halaman pelamar.
- **Data dev:** percakapan demo `…1101` berisi pesan QA. Percakapan Sari Kedua `01a1cb1a-…` terblokir.
- **Container chat dev:** dijalankan dengan `FINDME_CHAT_ALLOWED_ORIGINS` + `127.0.0.1:8080`, dan garage-init dengan CORS `127.0.0.1:8080`, khusus QA dua akun.
- **Proses:** tes web (vitest) ditulis setelah implementasi, bukan red-first.

## Next action
Owner mereview dan merge PR S11 (termasuk keputusan ADR-0023, juga 0020–0022 yang masih Proposed).
