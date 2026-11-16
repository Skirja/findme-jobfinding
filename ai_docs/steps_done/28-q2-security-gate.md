# Sesi 28 — Q2 Security gate

**Tanggal:** 2026-11-16 WIB
**Status:** completed (dengan deviasi; lihat "Deviasi dan temuan terbuka")

## Yang dikerjakan
- Gate Q2 (NFR-201..NFR-220) di branch `slice/Q2-security-gate` (worktree `findme-wt/Q2`). Dikerjakan paralel dengan Q1 dan Q3 di worktree masing-masing.
- Kelima box Q2 di TODO.md dicentang: checklist OWASP Top 10 (2025), bukti ASVS 5.0 L2, matrix otorisasi/IDOR, replay + upload abuse + rate limit, scan secret/log + govulncheck/pnpm audit/Trivy.
- Defect nyata yang ditemukan dan diperbaiki, masing-masing dengan tes regresi:
  - **Q2-01** GO-2026-6859 (crash server HTTP/1 lewat `httpx.BodyLimit`) → Go 1.27.4 di semua `go.mod`, `go.work`, Dockerfile.
  - **Q2-02** NFR-210 default 100 req/menit per user tidak pernah diterapkan → `go-kit/ratelimit.SpecMiddleware` menerapkan `ratelimit.Default` per user per service (`TestTC_SEC_210_DefaultUserLimit`, red dulu).
  - **Q2-03** NFR-208 tanpa CSP/Permissions-Policy/HSTS → CSP SvelteKit hash mode (`<meta>`), `static/theme-init.js`, Zod jitless, middleware Traefik `headers`/`api-headers`, `connect-src` menyebut origin ws(s) chat.
  - **Q2-04** NFR-214 access log Traefik menulis token sekali pakai di query string → log JSON tanpa `RequestPath`.
  - **Q2-05** Garage menulis presigned URL beserta signature → `RUST_LOG=warn`.
  - **Q2-06** NFR-211 `s3x.Confirm` menerima magic bytes yang tidak cocok dengan tipe yang dideklarasikan → ditolak (integrasi s3x red dulu).
  - **Q2-07** 2 HIGH di binary caddy image web, tidak terjangkau di setup static → `.trivyignore` dengan alasan, expiry 2027-02-28.
  - Build arg `FINDME_S3_PUBLIC_ENDPOINT` image web jadi wajib (dulu diam-diam default localhost).
- Tes baru `TC-SEC-<NFR>`: `tests/e2e/stack/security/{authz-matrix,idor,replay,uploads,hardening}.e2e.ts` (project Playwright `security`, `workers: 1`) dan `tests/e2e/ui/security-csp.e2e.ts`.
- Scan: `scripts/security-scan.mjs` (`pnpm security:scan`): govulncheck v1.9.0, pnpm audit, Trivy 0.69.3 (docker), gitleaks v8.24.3 (docker), pencarian log container.

## Perubahan
- **Ditambah:** `ai_docs/security-review.md`, `ai_docs/adr/0034-security-gate.md` (Proposed), `scripts/security-scan.mjs`, `.trivyignore`, `apps/web/static/theme-init.js`, `apps/web/src/hooks.client.ts`, e2e security di atas, seed undangan talent untuk seeker@ (`services/job/seeds`), devDependency `yaml@2.9.1` di `@findme/e2e`.
- **Diubah:** `packages/go-kit/{ratelimit,s3x}`, Go toolchain semua modul + Dockerfile, `apps/web/{vite.config.ts,Dockerfile,src/app.html}`, Traefik config, `compose.yaml` (build arg web, Garage `RUST_LOG`), `.github/workflows/ci.yml` (build arg, bundle OpenAPI di job e2e, timeout 40), `tests/e2e/playwright.config.ts`, root `package.json` (`security:scan`), docs SRS NFR-208 (catatan), TDD §5.3/§5.5/§5.6/§7/§10/§12/§13/§18, API §1.8/§2.4, TRACEABILITY (tabel TC-SEC), TODO Q2, CURRENT_STATE.
- **Dihapus:** tidak ada.

## Keputusan
ADR-0034 (Proposed, keputusan agen):
- Default limit 100 req/menit per user, satu bucket per user per service; trafik anonim tetap memakai limit per IP Traefik.
- CSP halaman via `kit.csp` hash mode sebagai `<meta>`; `style-src 'unsafe-inline'`, `img-src https:` + origin storage. Traefik menambah `frame-ancestors`, Permissions-Policy, HSTS; router API `default-src 'none'`.
- Access log Traefik JSON tanpa path; Garage `RUST_LOG=warn`.
- `s3x.Confirm` mewajibkan magic bytes cocok dengan Content-Type yang terikat di presign.
- Scanner lewat docker image / `go run` dengan versi di-pin, tidak di-install.
- Matrix otorisasi berupa tabel di tes, dicek terhadap bundle kontrak (operasi tak terklasifikasi = gagal); role yang ditolak wajib `403 ROLE_NOT_ALLOWED`, 3 pengecualian terdokumentasi.
- TC-SEC-206 yang flaky dari host Windows tidak diubah (batasan port forwarding Docker Desktop, bukan bug produk).

## Verifikasi
- `pnpm gen && pnpm lint && pnpm typecheck && pnpm test` → exit 0, tanpa drift (dijalankan ulang di langkah eksklusif).
- Integrasi `TESTCONTAINERS_RYUK_DISABLED=true go test -race -tags=integration -p 1 ./...` di go-kit dan 8 service → semua ok.
- Red-first: `TC_SEC_210` dan integrasi s3x gagal sebelum fix, lulus sesudahnya.
- Setelah rebuild stack dari branch ini (akses eksklusif): `pnpm security:scan` 36/36 PASS; project e2e `security` 31/31 (run akhir); stack journeys per file 38/38 tanpa 429 dari default limit dan tanpa pelanggaran CSP.
- Full `pnpm test:e2e` satu run: tidak hijau (±22 journey kena 429 Login/Register per IP — batas suite yang sudah diketahui; UI 2 flaky i18n-theme yang juga ada di `main`).
- Dites manual: sebagian.
  - Demo browser putaran 1: semua 10 skenario BLOCKED (Docker Desktop API 500, stack mati).
  - Tes browser akhir (satu putaran, tanpa fix/retest atas keputusan owner): `PREP-UI-reachable` FAIL — halaman `:8080` 502 karena Traefik saat itu memakai config native-dev (`web@file` → `host.docker.internal:5173`); `Q2-03/04-traefik-config-deployed` FAIL — Traefik yang berjalan bukan config branch ini (log CLF dengan path, tanpa HSTS/Permissions-Policy). 7 skenario lain BLOCKED (token di web storage, IDOR via URL, upload, logout, mobile, id/en, smoke flow lama). API lewat gateway tetap jalan (jobs 200, login 200).

## Review
Direview: `main...HEAD`, dua kali `code-review xhigh` (skill berjalan forked tanpa mengembalikan temuan, jadi review dilakukan manual setara xhigh).
- **Putaran 1** → NEEDS CHANGES, 10 temuan, 10 diperbaiki (cross-user confirm, kode `ROLE_NOT_ALLOWED`, bulk 404, batas bawah default limit, retry 429 + project serial, build arg web wajib, cookie refresh, kasus IDOR tambahan, escape fixture DOCX, catatan NFR-208). 0 dilewati.
- **Putaran 2** → NEEDS CHANGES, 9 temuan, 9 diperbaiki (bundle OpenAPI di CI e2e, status jujur, canary TC-SEC-214, perbandingan state bersama, cleanup try/finally, klaim ADR, bukti object-level, CSP fallback SPA, ws di connect-src). 0 dilewati.

Setelah review: fix putaran 2, seed undangan talent (`eef2767`) dan penutupan docs (`6d3e5bf`) **tidak direview ulang**. Kode final bukan kode yang terakhir direview.

## Deviasi dan temuan terbuka
- Tes browser akhir hanya satu putaran, tanpa fix/retest (keputusan owner demi waktu); 2 FAIL + 7 BLOCKED di atas belum diverifikasi ulang di UI. Penyebab FAIL adalah konfigurasi stack bersama saat itu (Traefik native-dev), bukan regresi kode yang terbukti — tetapi belum dibuktikan di browser.
- Rebuild container per gate dilewati kalau image tidak berubah; stack bersama bisa sedang menjalankan config/image dari gate atau branch lain.
- TC-SEC-206 flaky dari host Windows (1/5 di `--repeat-each=5`; 6/6 dari dalam network compose).
- Full `pnpm test:e2e` tidak bisa hijau dalam satu run di satu host (limit 10/menit per IP).
- Residual risk untuk owner (security-review.md §7): R1 tanpa throttle login per akun; R5 AI service me-log ≤300 karakter jawaban LLM yang invalid.
- ADR-0034 Proposed, menunggu owner.

## Batasan saat ini
- Lihat CURRENT_STATE "Batasan yang diketahui" (TC-SEC-206 host Windows, flaky i18n-theme, run stack per file).
- Branch Q1/Q2/Q3 dikembangkan paralel; konflik di CURRENT_STATE/TODO/TRACEABILITY mungkin saat merge.

## Next action
Owner mereview PR Q2, merge dengan urutan Q1 → Q2 → Q3, lalu jalankan CI manual dengan e2e dan ulangi tes browser Q2 di stack yang di-rebuild dari `main`.
