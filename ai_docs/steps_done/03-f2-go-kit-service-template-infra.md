# Sesi 03 — F2 Shared Go kit, service template, infra bootstrap

**Tanggal:** 2026-11-07 12:18 WIB
**Status:** partial. Kode, tes lokal dan dokumen sudah selesai di branch `slice/F2-go-kit-service-template`. Branch ini belum di-push, PR belum dibuka, dan CI belum jalan. "Done when" butuh tes cross-schema yang lolos di CI.

## Yang dikerjakan
- **go-kit:** 12 package lengkap dengan unit test. Daftarnya:
  - `log`
  - `config`
  - `httpx`
  - `authjwt`
  - `ratelimit`
  - `grpcx`
  - `pgtx` (baru)
  - `outbox`
  - `natsx`
  - `s3x`
  - `service` (baru)
  - `testkit`
- **Template service:** kedelapan service punya template yang identik.
  - Subcommand `serve | migrate up|down|status | seed | healthcheck`.
  - Endpoint `/healthz` dan `/readyz`.
  - Strict server dengan validasi OpenAPI di `/api/v1`.
  - Server gRPC, dengan health exempt dari auth, di auth, user, job, payment dan notification.
  - Outbox dispatcher untuk producer.
  - Retensi `processed_events` untuk consumer.
  - Migrasi goose `outbox_events` dan `processed_events` (ERD §13), sqlc, Dockerfile distroless, serta `.air.toml` dengan `serve`.
- **Infra:**
  - `compose.yaml` mendapat profile `services/all`, job one-shot `<svc>-migrate`, dan `develop.watch`.
  - `infra/traefik/dynamic/routes.yml` adalah Go template yang membaca `FINDME_UPSTREAM`.
  - `nats.conf` berisi 7 user dengan izin per subject.
  - `scripts/dev-docker.mjs`, `scripts/db-reset.mjs`, `infra/postgres/reset-schemas.sql` dan `.dockerignore` ditambahkan.
- **Dokumen yang disinkronkan:**
  - TDD §3, §4.1–4.3, §10, §12.4, §13 dan §17;
  - API §13.1;
  - SRS NFR-407;
  - ADR-0006 dan ADR-0012;
  - TODO F2;
  - README.

## Perubahan
- **Ditambah:**
  - `packages/go-kit/{log,config,httpx,authjwt,ratelimit,grpcx,pgtx,outbox,natsx,s3x,service,testkit}`;
  - di tiap service: `services/*/{internal/config,internal/adapter/postgres,migrations,seeds,sqlc.yaml,Dockerfile}`;
  - `infra/traefik/dynamic/routes.yml`, `infra/postgres/reset-schemas.sql`, `scripts/*.mjs`, `.dockerignore`.
- **Diubah:**
  - `services/*/cmd/<svc>/main.go` dan `main_test.go`, `.air.toml`, `package.json` (`db:migrate`, `db:seed`, `test:integration`);
  - `go.mod` dan `go.sum` (go-kit di-replace ke path lokal);
  - `packages/go-kit/eventschema` (+`ValidateEnvelope`);
  - `compose.yaml`, `infra/nats/nats.conf`, `infra/traefik/traefik.yml`, `.env.example`, root `package.json`;
  - `.github/workflows/ci.yml`: job e2e memakai `FINDME_UPSTREAM=docker` dan `--build`;
  - dokumen yang disebut di atas.
- **Dihapus:** `infra/traefik/dynamic/.gitkeep`.
- **Commit:** `d769051`, `a2096e8`, `1c58f54`, `83f3885`, `75fcb98`.

## Keputusan
- **Keputusan owner:**
  - Setiap service konek DB lewat `FINDME_<SVC>_DATABASE_URL`, sebagai role `findme_<svc>`.
  - Peta token gRPC dibaca dari `FINDME_<SVC>_GRPC_CALLER_TOKENS="caller:token,..."`.
  - Ada satu user NATS per service, dengan izin publish per subject.
  - Default JetStream:
    - stream: 7 hari, dedup 2 menit, file storage, 1 replika;
    - consumer: MaxDeliver 5, backoff 1s/5s/30s/2m, AckWait 30s;
    - DLQ: `FINDME_DLQ`, retensi 14 hari.
  - SRS NFR-407 diubah menjadi `/healthz` + `/readyz`.
  - `golang-jwt/jwt/v5` diterima dengan justifikasi di PR, tanpa ADR.
  - Garage menggantikan MinIO di testkit, karena image MinIO tidak bisa di-pull. ADR-0012 sudah diamandemen.
- **Diselesaikan lewat urutan prioritas dokumen:**
  - PK `processed_events` adalah `(consumer, event_id)` sesuai ERD; TDD diperbaiki.
  - Kedua tabel ada di semua 8 schema sesuai ERD; TODO diperbaiki.
- **Penyimpangan dari keputusan owner (perlu konfirmasi):** token keluar per service memakai `FINDME_<SVC>_SERVICE_TOKEN`, bukan satu `FINDME_SERVICE_TOKEN`. Alasannya, service native di `pnpm dev` berbagi satu environment. ADR-0006, TDD dan API sudah diubah, tapi kode F2 belum memakai token keluar ini.
- **Asumsi yang dicatat di TDD §12.4:** middleware Traefik `ratelimit-ip` 300/menit dengan burst 100, `body-limit` 1 MiB (hanya untuk user), `headers`, dan `compress`.
- **Stream tanpa tumpang-tindih subject:** `FINDME_AUTH` memuat `findme.user.registered/deleted.v1` secara eksplisit, dan `FINDME_USER` memuat `skill_profile_updated`.
- **SQL tetap hanya lewat sqlc:** go-kit hanya mendefinisikan interface `outbox.Store` dan `natsx.ProcessedStore`. Implementasinya ada di `services/*/internal/adapter/postgres/eventstore.go`.
- **Fallback `.env`:** service native membaca `.env`, atau `.env.example` kalau `.env` tidak ada, tanpa menimpa env yang sudah di-set.
- **Config minimal untuk `migrate`, `seed` dan `healthcheck`:** `LoadDatabaseURL` dan `LoadHTTPPort` dipakai karena container migrate tidak membawa env lain.
- **Dependensi garage-init:** service yang memakai S3 (user, job, chat, ai) baru start setelah `garage-init` selesai. Tanpa ini, `up --wait` gagal.
- **Versi:** pgx v5.12 (TDD diperbarui dari 5.11) dan `golang.org/x/net` v0.62.0 (Trivy HIGH CVE-2026-78661).

## Verifikasi
- **Unit test:** `go test -race ./...` lulus untuk go-kit dan 8 service.
- **Integration:** `go test -race -tags=integration ./...` lulus di semua modul, dengan `TESTCONTAINERS_RYUK_DISABLED=true` di lokal. Yang tercakup:
  - isolasi cross-schema;
  - migrasi up/down/up dan event store di 8 service;
  - JetStream dedup dan consumer idempoten;
  - sliding window di Valkey;
  - presign, confirm dan tolak spoof di Garage;
  - migrate dan seed.
- **`pnpm gen`:** tidak menghasilkan drift.
- **`pnpm lint`, `pnpm typecheck`, `pnpm test`:** semuanya lulus. Lint sempat gagal karena gofmt, lalu diperbaiki dan dijalankan ulang di go-kit sampai 0 issues.
- **golangci-lint `--build-tags=integration`:** 0 issues di go-kit dan 8 service.
- **`node scripts/dev-docker.mjs -d --wait`:** exit 0, dan semua container healthy.
  - curl `:8080` ke 17 path, dan setiap path sampai ke service yang benar (envelope 404 dari chi, dicek lewat log per service).
  - `/readyz` mengembalikan ok.
- **NATS:** ada 7 stream. Publish ke subject milik service lain ditolak, hapus stream lain ditolak, dan password salah ditolak.
- **`db:reset`:** jalan di mode docker maupun native. Ketiga tabel ada di 8 schema.
- **Mode native:** `job` dijalankan lewat `go run` dan bisa diakses via Traefik dengan upstream `host`.
- **Keamanan:** Trivy (Docker) lulus HIGH/CRITICAL di 8 image. Gitleaks (Docker) `main..HEAD`: tidak ada leak.
- **Tidak dijalankan:**
  - `pnpm dev` penuh (turbo + air + Vite);
  - e2e;
  - CI.
- **Dites manual:** sebagian, yaitu stack Docker, routing, NATS, `db:reset` dan satu service native.

## Review
Direview: `/code-review xhigh` atas diff `main...76d158a` → NEEDS CHANGES (15 temuan).
Setelah review: ke-15 temuan diperbaiki dalam satu commit berikutnya, sehingga kode final berbeda dari yang direview dan belum direview ulang. Yang diperbaiki:
- **natsx:**
  - `MaxDeliver` kini ditegakkan di consumer (server tanpa batas), jadi pesan tidak hilang saat publish ke DLQ gagal;
  - panic di handler di-recover lalu di-rollback.
- **pgtx:** rollback saat panic.
- **grpcx:**
  - interceptor juga untuk stream;
  - call yang ditolak ikut dicatat di log;
  - `traceparent` dipakai dari helper `log` dan diteruskan ke service tujuan.
- **httpx:** parameter salah tipe → 422, body chunked yang terlalu besar → 413.
- **JWKS:** lock tidak lagi ditahan selama fetch.
- **ratelimit:** `X-Forwarded-For` hanya dipercaya dari proxy privat/loopback, dan yang dipakai entri terakhir.
- **s3x:** deteksi DOCX dan MP4 diperketat.
- **outbox:** batch berhenti di publish pertama yang gagal, dan pemotongan string aman untuk UTF-8.
- **`.env`:** fallback ke `.env.example` dihapus.
- **Wiring:** dipindah ke `service.Run` + `Spec`, jadi `main.go` tinggal 70–96 baris.
- **compose:** dependensi infra diberi `required: false`, sehingga profile `services` bisa dipakai sendirian.
- **NATS:** izin consumer dibatasi per stream sesuai katalog, tanpa izin delete.

## Batasan saat ini
- **Ryuk lokal:** testcontainers Ryuk gagal di Docker Desktop lokal ini, jadi tes integrasi lokal butuh `TESTCONTAINERS_RYUK_DISABLED=true`. CI Linux diharapkan normal, tapi belum terbukti.
- **Belum di-wire:** `authjwt`, `ratelimit` dan `s3x` belum di-wire ke service, dan diserahkan ke slice pemiliknya. gRPC baru punya health dengan allowlist kosong, dan belum ada consumer NATS.
- **Urutan start consumer:** consumer di slice berikutnya butuh stream producer sudah ada saat `CreateOrUpdateConsumer`. Belum ada retry.
- **Profile `web`:** belum ada, menunggu F3. Route web di Traefik mengarah ke Vite di host pada kedua mode.
- **Ukuran image:** sekitar 45 MB per image service.

## Next action
Minta persetujuan owner, termasuk soal penyimpangan `FINDME_<SVC>_SERVICE_TOKEN`. Setelah itu push branch, buka PR F2, dan pantau CI sampai hijau.
