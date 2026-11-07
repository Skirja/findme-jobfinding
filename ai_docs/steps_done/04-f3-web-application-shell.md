# Sesi 04 — F3 Web application shell

**Tanggal:** 2026-11-07 15:58 WIB
**Status:** partial. Slice selesai dan lulus verifikasi lokal; belum di-push, PR belum dibuka.

## Yang dikerjakan
- Membangun shell SPA SvelteKit 3 di branch `slice/F3-web-shell` (7 commit di atas `be40e55`). Isinya:
  - route group dan area yang dijaga;
  - i18n id/en dengan prefix URL;
  - toggle tema;
  - API client, session store, komponen state;
  - 6 halaman marketing yang di-prerender untuk kedua locale;
  - image web (Caddy), profile compose `web`, dan upstream Traefik.
- Memastikan F2 memang sudah di-merge ke `main` (`be40e55`, PR #10).

## Perubahan

### Ditambah
- **Library (`apps/web/src/lib`):**
  - `api/{client,errors,query,index}.ts`;
  - `session.svelte.ts`, `guards.ts`, `i18n.ts`, `nav.ts`, `forms/validation.ts`.
- **Komponen (`apps/web/src/lib/components`):**
  - `state/` (Loading, Empty, ErrorState, Forbidden);
  - `shell/` (SiteHeader, SiteFooter, LanguageSwitcher, ThemeToggle, GuardedArea);
  - `seo/Meta.svelte`, `marketing/LegalPage.svelte`.
- **Komponen shadcn:** button, input, form, label, card, dialog, dropdown-menu, table, tabs, badge, skeleton, sonner, pagination.
- **Rute:**
  - `(marketing)`: `/`, `about`, `pricing`, `help`, `legal/terms`, `legal/privacy`;
  - `(public)/+layout.svelte`;
  - `(auth)/login` (sementara, sampai S1);
  - `seeker`, `employer`, `campus`, `admin`: `+layout.ts` guard, `+layout.svelte`, dan `+page.svelte`.
- **Pesan i18n:** `messages/{id,en}.json`, satu file per locale dengan key berprefix fitur.
- **Docker:** `apps/web/Dockerfile` dan `apps/web/Caddyfile`.
- **Tes unit:** `client.test.ts`, `session.test.ts`, `validation.test.ts`.
- **Tes e2e (`tests/e2e/ui/`):** `i18n-theme`, `marketing-prerender`, `guards`.

### Diubah
- **`vite.config.ts`:**
  - `paths.origin` diambil dari `FINDME_WEB_ORIGIN`;
  - strategi Paraglide dan `trailingSlash: 'never'`;
  - `server.proxy`.
- **Styling dan lint:** `layout.css` (token teal/oranye, Plus Jakarta Sans), `eslint.config.js` (override untuk `components/ui`).
- **Playwright:** `tests/e2e/playwright.config.ts` mendapat `baseURL` dan project `chromium` + `mobile`.
- **Infra:**
  - `compose.yaml`: service `web` dengan profile `[web, all]`;
  - `infra/traefik/dynamic/routes.yml`: upstream web memakai template;
  - `turbo.json`: env build `FINDME_WEB_ORIGIN`;
  - `.env.example`: `FINDME_WEB_ORIGIN`.
- **Dokumen:**
  - TDD §7.1, §7.3, §10, §13 dan §15 (image), §17;
  - SRS UI-25;
  - TRACEABILITY: FR-1201, FR-1203 dan FR-1204 → ✅;
  - TODO F3: semua dicentang.

### Dihapus
- Demo scaffold: `src/routes/demo/**`, `src/lib/vitest-examples/**`, `src/routes/+page.svelte`, `tests/e2e/demo.e2e.ts`.

## Keputusan

### Owner
- **Strategi locale:** prefix URL (`id` tanpa prefix, `en` di bawah `/en`) dengan strategi `['url','cookie','baseLocale']`. Pilihan terakhir diingat lewat cookie `PARAGLIDE_LOCALE`, dan URL tanpa prefix di-redirect ke locale itu hanya pada load pertama.
- **Copy marketing:** id dan en ditulis oleh saya. Teks terms dan privacy masih draf umum (UU PDP, usia 17+, retensi dari SRS §7.3) dan harus ditandai "perlu review hukum" di PR.

### Teknis
- **Sinkronisasi locale saat prerender ada di `(marketing)/+layout.ts`.**
  - Alasan: load layout root ternyata tidak dijalankan di server untuk halaman prerender. Ini sudah dibuktikan dengan throw yang disengaja.
  - Cara kerja: `overwriteGetLocale` di `#lib/i18n.ts`. Ini bergantung pada `prerender.concurrency` = 1.
- **`paths.origin`** diambil dari `FINDME_WEB_ORIGIN` (default `http://localhost:8080`), karena canonical dan OG butuh URL absolut. Variabel ini sudah ditambahkan ke `.env.example`, TDD §17, dan `env` turbo.
- **`twitter:card` memakai `summary`**, bukan `summary_large_image`, karena belum ada gambar OG. Assertion tes ini diubah sebelum implementasi.
- **Session store:**
  - memakai interface `AuthGateway`;
  - di F3 nilainya `anonymousGateway` (selalu anonim) karena spec auth masih `paths: {}`, jadi S1 tinggal menggantinya;
  - bootstrap memanggil refresh lalu `/auth/me`, karena respons refresh tidak berisi `user`.
- **API client:**
  - satu middleware openapi-fetch: Bearer dari memori, refresh single-flight saat 401 dengan retry sekali (tidak berlaku untuk `/auth/refresh`);
  - semua respons non-2xx dan error jaringan dilempar sebagai `ApiError` (`status`, `code`, `errors[]`, `retryAfter`);
  - fallback untuk 429 dari Traefik yang tidak berisi envelope.
- **Import `#lib/...` wajib memakai ekstensi `.js`**, karena subpath import `./src/lib/*` dipetakan apa adanya. Kit 3 memakai `$app/env`, bukan `$app/environment`.
- **`node:26` tidak berisi corepack**, jadi Dockerfile memasang `pnpm@12.18.0` lewat npm.
- **Caddy `try_files`** mendapat langkah `{path}/index.html`, supaya `/` menyajikan `index.html` hasil prerender, bukan `200.html`.
- **Override ESLint `svelte/no-navigation-without-resolve: off`** hanya untuk `src/lib/components/ui/**`, karena kode output CLI shadcn cuma meneruskan `href`. Pemanggilnya tetap memakai `resolve()`.
- **Komponen shadcn diformat ulang dengan Prettier proyek** (commit `style`), karena `pnpm lint` mewajibkannya.
- **`tailwind-variants` turun ke `^3.3.1`** karena CLI shadcn yang menurunkannya. Diterima sebagai output CLI.

## Verifikasi
- `pnpm --filter @findme/web exec vitest --run --project server`: merah sebelum implementasi (modul belum ada), lalu 26/26 lulus.
- `pnpm gen`: exit 0, tanpa drift.
- `pnpm lint`: 22/22 task lulus (setelah format `+layout.svelte`).
- `pnpm typecheck`: 21/21. `pnpm test`: 21/21.
- `pnpm build` di web menghasilkan `index.html`, `en.html`, `about.html`, `en/about.html`, … dan `200.html`. Isi `/en` sudah dalam bahasa Inggris, canonical dan hreflang benar.
- `pnpm test:e2e`: 48/48 lulus (Chromium + Pixel 7). Mencakup:
  - TC-UI-1201 (toggle bahasa dan memori cookie);
  - TC-UI-1203 dan TC-UI-1204;
  - prerender 12 halaman (raw HTML dan meta);
  - redirect guard untuk 4 area (id dan en).
- **Container web dibangun dengan `docker build -f apps/web/Dockerfile .` dan dijalankan.** Hasilnya:
  - `/`, `/en`, `/about` menyajikan HTML prerender;
  - `/seeker` dan path yang tidak dikenal jatuh ke `200.html`;
  - `/_app/immutable/*` diberi `immutable`, selain itu `no-cache`;
  - container jalan sebagai uid 10001 dan status HEALTHCHECK `healthy`.
- **`FINDME_UPSTREAM=docker docker compose --profile infra --profile web up -d --wait traefik web`:** `:8080/`, `/en/pricing` dan `/employer` disajikan oleh `web:8080` lewat Traefik dengan header keamanan. Traefik perlu di-restart agar membaca `routes.yml` yang baru.
- **svelte-autofixer:** semua komponen yang ditulis bersih.
- **Belum dijalankan:**
  - `pnpm dev:docker` penuh;
  - Vite dev proxy terhadap service yang hidup (belum ada endpoint);
  - Firefox dan WebKit;
  - CI.
- **Dites manual:** sebagian, lewat `curl` ke container dan Traefik. Belum dicek visual di browser.

## Dibuang dari CURRENT_STATE
- Batasan "Profile `web` belum ada": sudah dikerjakan di F3.
- Next action "owner merge PR #10": sudah dikerjakan (`be40e55`).

## Review
Direview: `main...slice/F3-web-shell` dengan `/code-review xhigh` → 15 temuan (NEEDS CHANGES).
Setelah review, semua 15 diperbaiki:
- Caddy: chunk `/_app/immutable/*` yang hilang kini 404 tanpa header cache; `/healthz` lewat `handle` sendiri.
- Client: refresh dan retry hanya untuk request bertoken dengan `401 TOKEN_EXPIRED`; request ditahan sampai bootstrap selesai.
- Session: satu refresh in-flight bersama, `logout()` menunggu bootstrap dan mencabut cookie, counter generasi.
- Guard: role salah memberi `error(403)` yang dirender `+error.svelte`; `GuardedArea` dihapus.
- `FINDME_WEB_ORIGIN`: dibaca dari `.env` root, peringatan saat fallback; build arg image wajib (compose dan CI mengirimnya).
- Validasi: path bertitik/berindeks dipetakan ke field nested, memakai `Object.hasOwn`.
- Locale: pilihan eksplisit di localStorage `findme-locale`, strategi cookie dibuang (copy privasi disesuaikan).
- Traefik: failover `web-container` ke `web-vite` dalam mode docker.
- Dockerfile install hanya `--filter @findme/web`; env turbo dipindah ke `apps/web/turbo.json`.
- `tests/e2e/package.json` dikembalikan; FAQ memakai `section` + `h2`.
- Tes baru: `guards.test.ts`, `i18n.test.ts`, `query.test.ts`, tambahan di client/session/validation, dua e2e.
- Tiga assertion di `client.test.ts` diubah dari `UNAUTHORIZED` ke `TOKEN_EXPIRED` karena aturan refresh berubah (temuan review), bukan untuk meloloskan tes.

Verifikasi setelah perbaikan: `pnpm lint` 22/22, `pnpm typecheck` 21/21, `pnpm test` 21/21 (web 45 unit test), `pnpm test:e2e` 52/52. Image dibangun tanpa arg (gagal dengan pesan) dan dengan arg (`healthy`; chunk hilang 404, chunk asli `immutable`, canonical memakai origin yang diberikan). Failover Traefik dites: ada container web → `web:8080`, container dihentikan → Vite host (200).
Kode final belum direview ulang.

## Batasan saat ini
- **Atribut `lang`:** HTML prerender `/en` masih `lang="id"` sampai app jalan, karena `app.html` statis dan `transformPageChunk` butuh `hooks.server`. `og:locale` dan `hreflang` sudah benar di raw HTML.
- **CSP** belum ada (Traefik/Q2). Script inline mode-watcher dan SvelteKit nanti butuh hash.
- **Halaman `/login`** masih sementara, dan link CTA mengarah ke sana. S1 menggantinya, termasuk validasi `next` terhadap open redirect.
- **Banner persetujuan cookie (SRS LEG-03)** belum ada dan belum punya slice di TODO.
- **Watcher file Traefik di Windows** tidak menangkap perubahan `routes.yml` yang di-bind-mount, jadi harus `docker compose restart traefik`.
- **CLI `pnpm i18n:compile`** (dipakai `typecheck`) tidak membawa opsi strategi; vite plugin yang mengompilasi ulang saat dev/build. Ini tidak berdampak pada type.
- **Peer warning:** `openapi-typescript@7.13` mengharapkan TypeScript 5, sedangkan yang terpasang 6. Ini sudah ada sebelum sesi ini.

## Next action
Tanya owner izin untuk push `slice/F3-web-shell` dan membuka PR F3. Deskripsi PR harus mencantumkan: draf hukum, keputusan locale, penyimpangan TDD yang sudah diperbaiki, dan halaman login sementara.
