# Sesi 25 — S19 Blog dan career resources (publik)

**Tanggal:** 2026-11-15 WIB
**Status:** completed (branch `slice/S19-blog`; PR dibuka sesudah arsip ini)

## Yang dikerjakan
- FR-1001, FR-1002, FR-1003 dikerjakan lewat skill `impl-todo` dengan ultracode: backend admin dan web dikerjakan paralel oleh dua agent workflow.
- Endpoint publik di service admin:
  - `GET /api/v1/content/blog` (kategori, paginasi);
  - `GET /api/v1/content/blog/{slug}` (404 untuk yang tidak publik);
  - `GET /sitemaps/blog.xml`.
- Web:
  - `/blog` (chip kategori, paginasi bernomor, state di URL);
  - `/blog/[slug]` (judul, meta, canonical per locale + hreflang, Open Graph `article`, JSON-LD `Article`, state not-found dengan `noindex`).
  - Keduanya juga tersedia di `/en`, dan header kini punya link Blog.
- CMS S18: field `metadata.category` (select hanya muncul untuk tipe blog).
- Seed `services/admin/seeds/S19.sql`: 6 artikel terbit, 1 draf, 1 arsip.

## Perubahan
- Ditambah:
  - `contracts/openapi/admin/blog.yaml`;
  - `ai_docs/adr/0031-public-blog-and-career-resources.md`;
  - `services/admin/internal/{domain/blog.go,app/blog/*,adapter/postgres/{blog.go,queries/blog.sql,blog_integration_test.go},transport/http/{blog_handlers.go,blog_server_test.go},app/cms/blog_category_test.go,app/moderation/moderationtest/blog.go}`;
  - `services/admin/seeds/S19.sql`;
  - `apps/web/src/lib/features/blog/**`;
  - `apps/web/src/routes/(public)/blog/**`;
  - `tests/e2e/stack/blog-s19.e2e.ts`.
- Diubah:
  - `contracts/openapi/{admin.yaml,admin/cms.yaml}` (`BlogCategory`);
  - S18: `services/admin/internal/{domain/cms.go,app/cms/service.go,adapter/postgres/cms.go,transport/http/{server.go,s18_handlers.go}}`, `services/admin/internal/config/config.go` (`FINDME_WEB_ORIGIN` wajib), `services/admin/cmd/admin/main.go`, `compose.yaml` (env admin);
  - web: `apps/web/src/lib/features/admin/{ContentEditor.svelte,schemas.ts,types.ts}`, `apps/web/src/lib/features/cms/{markdown.ts,MarkdownPreview.svelte}` (`headingShift`), `SiteHeader.svelte`, `apps/web/messages/{id,en}.json`;
  - tes: `s18_integration_test.go` (seed S18 dihitung per id);
  - docs: `ai_docs/{API.md,ERD.md,TRACEABILITY.md,TODO.md}`.
- Dihapus: tidak ada.

## Keputusan
ADR-0031, Proposed; keputusan agen yang bisa dibatalkan owner:
- "career resources" = artikel `blog` yang dikelompokkan per kategori, bukan tipe konten baru;
- kategori = `metadata.category` opsional dengan daftar tetap `career_tips|cv_resume|interview|internship|workplace`, tanpa migrasi;
- excerpt = `seo_description`, atau 200 karakter pertama teks polos isi artikel. Baris heading `#`–`###` (juga di dalam kutipan) dilewati, kecuali isinya hanya heading. Baris list hanya membaca 2000 karakter pertama isi artikel;
- canonical mengikuti locale halaman (pola `Meta.svelte`, NFR-805), bukan selalu `/blog/{slug}`;
- isi artikel memakai renderer markdown ADR-0030 §9 dengan heading diturunkan satu level, supaya halaman hanya punya satu h1;
- web meminta 12 artikel per halaman.

## Verifikasi
- `pnpm gen && pnpm lint && pnpm typecheck && pnpm test`: lulus pada commit kode terakhir (`f349272`), tanpa drift gen. Setelah itu hanya ada perubahan seed dan docs.
- Integrasi admin (`TESTCONTAINERS_RYUK_DISABLED=true go test -race -count=1 -p 1 -tags=integration ./...` di `services/admin`): semua paket ok. Setelah seed diubah, tes seed dan `TC_BLOG` diulang: lulus.
- E2E stack:
  - `pnpm test:e2e --project stack -g "TC-BLOG|TC-ADMIN-71|TC-ADMIN-72|admin journey"`: 6 lulus;
  - e2e S18 CMS (`TC-ADMIN-720`) sempat gagal karena bug skema kategori, lalu lulus setelah diperbaiki.
- E2E UI (`--project chromium --project mobile`):
  - run paralel penuh, saat stack e2e dan tes browser juga berjalan: 3 gagal, lalu 2 gagal (`TC-UI-1201` language memory, `TC-UI-1204` tema localStorage);
  - dijalankan terpisah 2×: 5/5 lulus;
  - suite penuh dengan `--workers=1`: 84/84 lulus;
  - tidak dibandingkan dengan `main`.
- Red-first:
  - Go: dibuktikan untuk blog/CMS awal (vet gagal karena `blog.New` belum ada; tes kategori CMS gagal);
  - web: modul belum ada;
  - tes regresi skema kategori (merah lalu hijau);
  - tes excerpt baru dari review putaran 1: ditulis setelah perbaikan, tidak dibuktikan merah.
- Dites manual: ya, dua tes browser oleh subagent Opus low.
  - Demo 1: 10 skenario lulus, 1 dilewati (simulasi error API). Temuan: dua h1, canonical `/en` (sesuai pola proyek, ADR diluruskan), sitemap di-cache 1 jam (sesuai kontrak).
  - Tes akhir: 12/12 lulus. Mencakup anonim, kategori, URL tepi, SEO head, not-found tanpa sisa tag, sitemap, en, mobile 375px, alur CMS buat/terbit/ubah kategori/hapus, validasi, dan smoke `/jobs`, detail lowongan, `/admin/cms`, `/admin/dashboard`.
  - Catatan tes akhir: judul dobel di isi seed (diperbaiki di seed), dua `ERR_NAME_NOT_RESOLVED` dari host tak dikenal (sumber tidak teridentifikasi, juga muncul di demo 1).

## Review
Direview: `code-review xhigh main...HEAD`, dua putaran.
- **Putaran 1** (13 temuan) → NEEDS CHANGES.
  - 8 diperbaiki (`f49ccad`): heading di kutipan, excerpt kosong, level heading berbeda dengan renderer, error refetch menyembunyikan artikel/daftar, tanggal "diperbarui" UTC vs lokal, ORDER BY COALESCE melewati index, e2e meninggalkan artikel.
  - 5 dilewati:
    - count+list dua query (sama dengan list S18; `pastEnd` butuh total);
    - kategori diterima untuk konten non-blog (tidak berdampak publik; web membuangnya);
    - `ArticleHead` menduplikasi `Meta.svelte` (di luar Owns);
    - fake blog di `moderationtest` (fake CMS memang ada di sana);
    - encoder sitemap sama dengan milik Job (lintas service hanya lewat go-kit).
- **Putaran 2** (5 temuan) → NEEDS CHANGES.
  - 2 diperbaiki (`f349272`): query detail menangkap slug key-nya; tes seed S18 tidak bergantung pada seed S19.
  - 3 dilewati:
    - fallback heading pada prefix list yang terpotong (kasus sangat jarang);
    - sitemap juga terpasang di `/api/v1/sitemaps/blog.xml` (pola Job, tidak di-route Traefik);
    - urutan vs `published_at` COALESCE untuk baris yang dibuat manual lewat SQL.

Setelah review: perbaikan putaran 2 dan perubahan seed `d2039cc` tidak direview ulang. Kode final ≠ kode yang direview di putaran 2. Yang menjaganya hanya tes otomatis dan tes browser akhir.

## Batasan saat ini
- `/sitemaps/blog.xml` di-cache 1 jam (`public, max-age=3600`), jadi artikel baru bisa butuh hingga 1 jam untuk muncul di sitemap pada cache klien.
- Kategori berupa daftar tetap. Kategori baru butuh perubahan kontrak.
- `FINDME_WEB_ORIGIN` kini wajib untuk Admin; compose memberi default `http://localhost:8080`.
- E2E UI `TC-UI-1201`/`TC-UI-1204` flaky di bawah beban paralel tinggi.
- Data dev: dua artikel `e2e-*` dari run sebelum perbaikan e2e di-soft-delete manual lewat SQL. Seed S19 di DB dev masih memakai isi lama (heading judul), karena seed idempoten `ON CONFLICT DO NOTHING`.

## Next action
Owner mereview dan me-merge PR S19, memutuskan ADR-0031, lalu menjalankan CI manual dengan e2e. Slice berikutnya: S20.
