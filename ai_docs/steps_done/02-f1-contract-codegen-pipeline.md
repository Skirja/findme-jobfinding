# Sesi 02 — F1 Contract skeleton and codegen pipeline

**Tanggal:** 2026-11-06 16:47 WIB
**Status:** partial. Slice sudah selesai dan terverifikasi lokal di branch `slice/F1-contract-codegen` (6 commit). Branch belum di-push, PR belum dibuka, dan CI belum jalan.

## Yang dikerjakan
- Kontrak mengikuti ADR-0005, TDD §4 dan API §1/§12/§13/§14:
  - OpenAPI 3.1.2: komponen shared (envelope, ValidationError, PageMeta/CursorMeta, bearerAuth, parameter, header, response standar) dan 8 root spec dengan `paths: {}`;
  - `findme.common.v1` (ActorContext, PageRequest/PageResponse);
  - envelope CloudEvent v1 dan schema frame WS client/server.
- `pnpm gen` sekarang berjalan berurutan lewat turbo `^gen`: Redocly bundle per service lalu `join` ke `dist/findme.yaml`, kemudian `buf generate`, lalu oapi-codegen (strict chi) untuk 8 service, openapi-typescript ke `apps/web/src/lib/api/schema.d.ts`, dan sqlc (dilewati kalau belum ada `sqlc.yaml`).
- `packages/go-kit/eventschema` berisi `ValidateEvent`, `RequireValidEvent` dan `CheckSchemas`, ditambah CLI `cmd/schemacheck` untuk `validate:schemas`.

## Perubahan
- **Ditambah:**
  - `contracts/openapi/{shared/components.yaml,<svc>.yaml}`, `contracts/redocly.yaml`;
  - `contracts/proto/findme/common/v1/context.proto`;
  - `contracts/events/_envelope/cloudevent.v1.schema.json`, `contracts/websocket/v1/{client,server}-frame.schema.json`;
  - `contracts/scripts/{openapi.mjs,gen-go-service.mjs}`;
  - `services/*/oapi-codegen.yaml`, `services/*/internal/transport/http/{server.go,gen/api.gen.go}`;
  - `packages/contracts-go/findme/common/v1/context.pb.go`;
  - `packages/go-kit/{eventschema,cmd/schemacheck}`;
  - `apps/web/src/lib/api/schema.d.ts`.
- **Diubah:**
  - `contracts/package.json` (script `gen`, `lint:openapi`, `validate:schemas`), `contracts/buf.gen.yaml` (plugin lokal), `contracts/scripts/buf.mjs` (`breaking` di-skip selama `main` belum punya proto);
  - `turbo.json` (`gen`: `^gen`, tanpa cache);
  - `package.json` service (script `gen` dan devDep `@findme/contracts`);
  - web: `package.json` (`openapi-typescript`), `.prettierignore`, `eslint.config.js`;
  - `go.mod` service (chi v5.5.0, kin-openapi v0.152.0), go-kit (jsonschema/v6), contracts-go (protobuf, tool protoc-gen-go/-grpc);
  - dokumen: `ai_docs/{API,TDD,TODO}.md`.
- **Dihapus:** `.gitkeep` di `contracts/{openapi,proto,events,websocket}`.

## Keputusan
- **Konflik dokumen diselesaikan lewat urutan precedence** (dicatat untuk deskripsi PR):
  - nama file WS mengikuti API §12 (`client-frame`/`server-frame`), lalu TODO diperbaiki;
  - item `errors[]` berbentuk `{field, code, message}` mengikuti TDD §4.5, lalu contoh di API §1.4/§15 diperbaiki;
  - langkah kontrak berada di job `ci`, bukan job `contracts`, lalu TODO diperbaiki.
- **Library JSON Schema** adalah `santhosh-tekuri/jsonschema/v6` (dipilih owner) dan ditambahkan ke TDD §10 tanpa ADR.
  - Meta-validation memakai program Go (`go-kit/cmd/schemacheck`), bukan modul `contracts/tools` terpisah seperti di rencana, supaya tidak menambah modul Go baru.
- **Plugin protoc dijalankan lokal lewat `go tool`** di `packages/contracts-go` (protoc-gen-go v1.36.12, protoc-gen-go-grpc v1.6.2, versinya sama dengan F0). Plugin remote BSR kena `resource_exhausted: too many requests` saat dites. Ini mengubah keputusan F0.
- **`gen` tidak di-cache turbo.** Alasannya, `buf` menulis ke luar package dan pemeriksaan drift harus selalu melihat kode yang baru di-generate. Sudah dicatat di TDD §12.2.
- **Nama package transport** adalah `httptransport` (direktorinya tetap `internal/transport/http`) supaya tidak bentrok dengan `net/http`.
- **oapi-codegen memangkas komponen yang tidak dipakai.** Model Go baru muncul setelah ada path yang mereferensikannya, sedangkan `schema.d.ts` tetap memuat semua komponen.
- **`redocly join` mengambil `info` dari spec pertama (auth)** untuk `dist/findme.yaml`. Ini hanya artefak build dan tidak di-commit.
- **Proto common sengaja minimal** (`ActorContext{user_id, role}`, `PageRequest`, `PageResponse`) dan dicatat di API §13.

## Verifikasi
- `pnpm gen` sukses. Menjalankannya dua kali tidak menghasilkan diff (`git status --porcelain` kosong).
- `pnpm --filter @findme/contracts` dengan script `lint`, `lint:openapi`, `validate:schemas` dan `breaking` hijau. `breaking` di-skip karena `main` belum punya proto.
- `pnpm lint`, `typecheck`, `test` dan `build` hijau. Run terakhir: `turbo run lint typecheck test build` dengan 55/55 task sukses.
- go-kit: `go test -race` lulus (16 test), dan `golangci-lint` tidak menemukan issue (0 issues).
- Bukti done-when (dicoba lalu dikembalikan):
  - menambah `GET /auth/example` membuat build auth gagal dengan pesan "missing method GetExample";
  - `schema.d.ts` memuat `/auth/example`;
  - setelah stub diimplementasikan, build lulus;
  - mengubah spec yang sudah di-commit lalu menjalankan `pnpm gen` menghasilkan diff, sehingga pemeriksaan drift di CI menangkapnya.
- CI GitHub: tidak dijalankan, karena PR belum dibuka.
- Dites manual: sebagian. Pipeline dan bukti di atas dites lewat CLI.

## Review
Direview: tidak ada review formal (`/code-review` tidak dijalankan).
Setelah review: tidak berlaku.

## Batasan saat ini
- Root spec belum punya path. Path dan model per domain ditambahkan oleh slice S.
- Gaya pagination per endpoint masih terbuka: TDD §4.5 dan API §1.6 berbeda. F1 hanya menyediakan `PageMeta` dan `CursorMeta`. Harus diputuskan di S7/S11.
- Path absolut (`/ws`, `/webhooks/xendit`, sitemap) berada di luar `servers: /api/v1` dan belum ditangani. Ini urusan slice pemiliknya.
- `gen` dijalankan ulang di setiap `turbo run build/lint/test` karena tidak di-cache.

## Next action
- Minta izin owner untuk push `slice/F1-contract-codegen` dan buka PR, lalu pantau CI sampai hijau.
