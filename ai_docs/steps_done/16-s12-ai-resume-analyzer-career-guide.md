# Sesi 16 — S12 AI resume analyzer dan career guide

**Tanggal:** 2026-11-12 WIB
**Status:** completed

## Yang dikerjakan
- Slice S12 lewat skill `impl-todo`, branch `slice/S12-ai-resume-career` dari `4b1e83e` (S11 sudah di-merge).
- FR-611..617 dan FR-621..625 ✅ (test ID `TC-AI-611..617`, `TC-AI-621..625`).
- Service AI dari template kosong menjadi service penuh: analyzer resume ATS, career guide, skill gap, riwayat, consumer erasure, purge retensi.
- Web: `/seeker/ai/resume` dan `/seeker/ai/career` + link di dasbor seeker.

## Perubahan
- Ditambah:
  - kontrak `contracts/openapi/ai/{resume,career,schemas}.yaml`, event `contracts/events/resume/analysis_completed.v1.schema.json`;
  - `services/ai/internal/{domain,app/resume,app/career,adapter/llm,adapter/resumefile,adapter/user,adapter/postgres/store.go,transport/http/*_handlers.go,transport/events}`, migrasi `20261111161819_resume_career.sql`, seed `seeds/S12.sql`;
  - web `#lib/features/ai/**`, routes `seeker/ai/{resume,career}`, pesan `ai_*` id/en;
  - e2e `tests/e2e/stack/ai-journey.e2e.ts`;
  - ADR-0024.
- Diubah: `services/ai/{cmd/ai/main.go,internal/config,go.mod}` (+`ledongthuc/pdf`, `santhosh-tekuri/jsonschema`, `go-redis` langsung), `compose.yaml` (env ai), `.env.example` (AI), `routes/seeker/+page.svelte`, API.md §9/§15, ERD §9.1–9.2, TDD §6.4, TRACEABILITY, TODO.
- Dihapus: tidak ada.

## Keputusan
Semua di ADR-0024 (Proposed, keputusan agen):
- Klien LLM sendiri di `net/http` (tanpa SDK) → tanpa dependency baru; output divalidasi JSON Schema, 1× retry, lalu `502 AI_SERVICE_ERROR`.
- Timeout/overload → `503 SERVICE_UNAVAILABLE` + `Retry-After: 30` (menyatukan API §9 dan TODO).
- `AI_PROVIDER` wajib (`stub|openai`), tanpa default di kode (temuan review): deploy tidak bisa diam-diam memakai stub.
- Skor ATS deterministik (keyword 40 / section 25 / format 20 / panjang 15); LLM hanya memberi keyword acuan dan saran. Aturan panjang baris dibuang (DOCX vs PDF tidak setara).
- Riwayat page-based + endpoint detail; `resume_file_name` + checksum menggantikan `resume_url` (AI tidak pernah melihat object key).
- `target_job_id` skill gap ditunda (tidak ada RPC Job yang cocok di allowlist AI).

## Verifikasi
- `pnpm gen`, `pnpm lint`, `pnpm typecheck`, `pnpm test`: hijau (setelah fix putaran 2).
- `go test -race -tags=integration -p 1 ./...` di `services/ai`: 55/55 lulus.
- `golangci-lint run` AI: bersih.
- E2E stack: `TC-AI` 2/2, smoke `TC-USER-201` lulus, `TC-CHAT-401` lulus setelah reset data dev chat (gagal pertama karena pesan "Siap" menumpuk dari run lama, bukan regresi).
- Dites manual: ya — subagent Opus low.
  - Demo pertama 10/10 PASS; satu catatan (heading inline "Skills: Go, SQL" tidak terdeteksi) → diperbaiki + tes.
  - Tes akhir 11/11 PASS (setelah putaran 2). Tidak teruji: paging riwayat >10 item.

## Review
Direview: `main...HEAD` dua kali dengan `/code-review xhigh`.
- Putaran 1: 12 temuan → 6 diperbaiki (URL resource duplikat bikin crash keyed each, regex telepon, regex bulan, aturan baris panjang, `AI_PROVIDER` wajib, maxLength Accept-Language), 6 dilewati: log 500 saat klien batal (rendah); cache Valkey tidak dihapus saat user.deleted (key berupa hash, TTL 24 jam); e2e mengisi ulang input karena superforms menulis balik nilai submit (perilaku superforms bersama); count+list dua query (kosmetik); markup riwayat ganda (sengaja eksplisit); ekstraksi teks disalin dari parser User (pindah ke go-kit menyentuh User, tindak lanjut).
- Putaran 2: 5 temuan → 4 diperbaiki (hasil terbaru tidak ikut halaman riwayat, kode validator `maxLength/minLength`, key i18n tak terpakai, `z.uuid`), 1 dilewati (batas kata stub per byte, hanya dev).
Setelah review: perbaikan putaran 2 tidak direview ulang; dijaga tes otomatis dan tes browser akhir.

## Batasan saat ini
- Stub provider rule-based; kualitas LLM asli belum diuji (tidak ada kunci).
- Dropdown resume menampilkan resume utama sementara hasil yang tampil adalah analisis terbaru (bisa beda resume).
- Hasil lama tampil dalam bahasa saat dibuat.
- Tes web (`ai.test.ts`) ditulis bersama helper, bukan red-first; tes backend red-first.

## Next action
Owner review dan merge PR S12 (termasuk ADR-0024).
