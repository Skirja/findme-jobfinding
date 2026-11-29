# FINDME Expressive — dokumen desain (acuan slice U1–U7)

> Status: disetujui owner 2026-11-25. Dokumen ini = rancangan hasil riset M3 + koreksi review. **Bila bagian rancangan bertentangan dengan §0 Keputusan owner atau §Z Koreksi review, §0/§Z yang berlaku.**

## 0. Keputusan owner (2026-11-25)

- Arah: Material Design 3 Expressive (terutama shape) + tipografi besar + micro-animation + gamifikasi progres profil.
- Shell: satu AppShell — navigation rail/sidebar (desktop) + bottom bar 4 item + Lainnya (mobile) untuk seeker/employer/campus/admin.
- Pemecahan: slice U1..U7 berurutan, satu PR per slice.
- Boleh: perubahan kontrak/backend kecil (kontrak dulu), ilustrasi SVG sendiri, ubah teks SRS UI-xx, Docker untuk uji visual.
- F.1 UC-04 ambang 60%: **saran saja, tanpa blokir** (tier Siap Melamar); UC-04 direvisi di U4.
- F.2 Konteks laporan admin: **resolusi di server lewat batch RPC yang sudah ada** (Job GetJobSummaries/GetOrganizationSummaries, User GetUserSummaries) + update allowlist TDD §4.2/API.md; tanpa migrasi; target pesan = label generik.
- F.3 Sapaan: **kamu** di semua area.
- F.4 Testimoni & kanal kontak Bantuan: **disembunyikan** sampai ada konten nyata; lowongan unggulan tampil dari data asli (tidak menunggu F.4).

---


**Tanggal:** 25 November 2026 · **Input:** `ai_docs/ui-ux-audit.md` (141 temuan, T1–T15, 12 High unik), hasil riset M3 (shape, color/type, motion/nav, gamifikasi/web), inventaris kode `apps/web`.
**Keputusan owner yang sudah dikunci:**
- Arah desain M3 Expressive, terutama shape: tipografi besar, micro-animation, dan gamifikasi progres profil.
- Satu AppShell untuk semua peran: rail/sidebar di desktop dan bottom bar di mobile.
- Slice U1..U7 dikerjakan berurutan, satu PR per slice.
- Perubahan kecil pada kontrak/backend diizinkan, dengan syarat kontrak diubah lebih dulu.
- Ilustrasi SVG dibuat sendiri. Teks SRS UI-xx boleh diubah. Docker dipakai untuk uji visual.
- Stack tetap. Tidak memakai `@material/web` dan tidak ada CSS framework lain.

**Asumsi yang saya pakai (dicatat di dokumen terkait dalam PR U1, AGENTS §8.3):**
1. Breakpoint Tailwind default tidak diubah, supaya ratusan kelas `sm:/md:/lg:` tidak bergeser. Window class M3 dipetakan ke breakpoint ini (lihat B.1).
2. File `components/ui/*` tetap ditambahkan lewat `shadcn-svelte add`. Setelah ditambahkan, variannya (`tv()`) boleh disesuaikan di tempat. Klarifikasi ini masuk ke TODO §0.1 aturan 7.
3. Tidak ada dependensi runtime baru. Palet M3 ditulis sebagai token OKLCH statis. Shape library adalah port algoritma `RoundedPolygon` (Apache-2.0, dengan atribusi) ke TS murni. Konfeti cukup CSS. Spring memakai `svelte/motion`.
4. Medium/high contrast scheme (`prefers-contrast: more`) di luar cakupan U1–U7, dan dicatat sebagai follow-up.

---

## Peta cakupan audit ke slice

| Tema | Slice utama | Slice penerap | High terkait |
|---|---|---|---|
| T1 Nav peran persisten | U2 | U6 (campus) | H-01 |
| T2 State URL (TDD §7.5) | U2 (helper `urlState`) | U3, U4, U5, U6 | H-02 |
| T3 Guard perubahan belum disimpan | U2 (util `unsavedGuard`) | U4, U5, U6 | H-09, H-10 |
| T4 Konfirmasi/undo destruktif | U1 (pola `ConfirmAction`, `undoToast`) | U4, U5, U6 | H-06, H-08 |
| T5 Dasbor & onboarding | U4 (seeker), U5 (employer) | U3 (pasca-registrasi) | H-07 |
| T6 Funnel publik | U3 | — | H-03, H-04, H-05 |
| T7 Target sentuh | U1 (primitive) | U7 (sweep) | — |
| T8 Header 320px & offset sticky | U2 | U4, U5 | — |
| T9 Feedback error | U1 (ErrorState, `SubmitError`, label aksi) | U3–U6 | — |
| T10 Paginasi | U1 (`Pager` bersama) | U3–U6 | — |
| T11 Token semantik & konsistensi | U1 | U3–U6 | — |
| T12 Copy & i18n | U1 (glosarium + `state_*`) | U3–U6, U7 (plural en) | — |
| T13 Motion & persepsi performa | U1 (token, loader, skeleton) + U2 (transisi, splash) | U3 (landing), U4 (AI) | — |
| T14 Moderasi admin berkonteks | U6 (kontrak dulu) | — | H-11, H-12 |
| T15 Heading & label aksesibel | U1 (state components) | U3 (404/500), U4 (chat), U6 (tab, label) | — |

Temuan di luar tema ditempatkan per slice di bagian C. Lampiran C.8 berisi daftar lengkap 141 ID beserta slice-nya.

---

## A. Bahasa desain "FINDME Expressive"

### A.1 Prinsip

1. **Satu hal penting per layar.** Ukuran, shape, dan warna dipakai untuk memusatkan perhatian. Setiap viewport hanya punya satu CTA *filled*, dan paling banyak dua shape ekspresif di luar loader. Riset Google sendiri memperingatkan bahwa layout yang acak menurunkan usability.
2. **Bentuk bercerita, bukan berhias.** Shape menyampaikan state (rest, pressed, selected), identitas (logo fallback, tahap lamaran), dan pencapaian. Shape tidak pernah menjadi satu-satunya penanda; teks, ikon, dan ARIA selalu ikut menyertai.
3. **Gerak menjelaskan sebab-akibat.** Perubahan bounds memakai spring spatial, sedangkan perubahan warna dan opacity memakai effects tanpa overshoot. Semua gerak menghormati `prefers-reduced-motion` dan tidak boleh mengorbankan LCP/INP/CLS.
4. **Progres yang jujur.** Gamifikasi hanya diturunkan dari data server (`profile_completeness`, lamaran, badge). Tidak ada streak harian, leaderboard, urgensi palsu, maupun klaim statistik tanpa sumber. Semua elemen gamifikasi bisa ditutup.
5. **Lapang saat menjelajah, padat saat bekerja.** Area publik, seeker, dan auth memakai *expressive*: tipografi display, shape, dan spring. Area kerja employer, campus, dan admin memakai skema motion *standard* dan density compact, dengan token yang sama.

### A.2 Warna (M3 role, seed teal `#0F766E`, tertiary oranye `#F97316`)

Nilai hex berasal dari port HCT (spec 2021, standard contrast). Nilai OKLCH saya konversi dari hex dan sudah diverifikasi. Token baru ditulis di `layout.css` sebagai `--md-<role>`, lalu dipetakan ke variabel shadcn.

| Role M3 | Light | Dark |
|---|---|---|
| primary | `#006A63` oklch(0.472 0.082 186.9) | `#80D5CB` oklch(0.816 0.084 186.1) |
| on-primary | `#FFFFFF` | `#003733` oklch(0.303 0.053 186.9) |
| primary-container | `#9CF2E8` oklch(0.904 0.085 186.5) | `#00504A` oklch(0.388 0.068 186.2) |
| on-primary-container | `#00504A` | `#9CF2E8` |
| secondary | `#4A6360` oklch(0.479 0.030 187.1) | `#B1CCC8` oklch(0.824 0.030 185.8) |
| on-secondary | `#FFFFFF` | `#1C3532` oklch(0.308 0.032 185.9) |
| secondary-container | `#CCE8E3` oklch(0.909 0.030 183.7) | `#324B48` oklch(0.391 0.031 186.6) |
| on-secondary-container | `#324B48` | `#CCE8E3` |
| tertiary (oranye) | `#9D4300` oklch(0.495 0.136 47.3) | `#FFB690` oklch(0.836 0.099 48.4) |
| on-tertiary | `#FFFFFF` | `#552100` oklch(0.320 0.088 47.4) |
| tertiary-container | `#FFDBCA` oklch(0.917 0.046 46.8) | `#783200` oklch(0.408 0.112 47.7) |
| on-tertiary-container | `#783200` | `#FFDBCA` |
| error | `#BA1A1A` oklch(0.506 0.193 27.7) | `#FFB4AB` oklch(0.838 0.089 26.8) |
| on-error | `#FFFFFF` | `#690004` oklch(0.327 0.134 27.7) |
| error-container | `#FFDAD6` oklch(0.918 0.042 25.2) | `#93000A` oklch(0.417 0.170 27.4) |
| on-error-container | `#93000A` | `#FFDAD6` |
| surface | `#F4FBF8` oklch(0.982 0.008 168.8) | `#0E1514` oklch(0.188 0.011 185.6) |
| surface-dim / bright | `#D5DBD9` / `#F4FBF8` | `#0E1514` / `#343A39` oklch(0.342 0.008 184.8) |
| surface-container-lowest | `#FFFFFF` | `#090F0E` oklch(0.162 0.010 183.8) |
| surface-container-low | `#EFF5F3` oklch(0.965 0.007 174.4) | `#161D1C` oklch(0.223 0.010 185.9) |
| surface-container | `#E9EFED` oklch(0.947 0.007 174.4) | `#1A2120` oklch(0.240 0.010 186.0) |
| surface-container-high | `#E3EAE7` oklch(0.931 0.008 168.7) | `#252B2A` oklch(0.283 0.009 184.6) |
| surface-container-highest | `#DDE4E2` oklch(0.913 0.008 177.3) | `#303635` oklch(0.327 0.008 184.8) |
| on-surface | `#161D1C` oklch(0.223 0.010 185.9) | `#DDE4E2` |
| on-surface-variant | `#3F4947` oklch(0.396 0.013 182.2) | `#BEC9C6` oklch(0.827 0.013 177.9) |
| outline | `#6F7977` oklch(0.567 0.012 182.6) | `#899391` oklch(0.654 0.012 182.7) |
| outline-variant | `#BEC9C6` | `#3F4947` |
| inverse-surface / inverse-on-surface | `#2B3231` / `#ECF2F0` | `#DDE4E2` / `#2B3231` |
| inverse-primary | `#80D5CB` | `#006A63` |
| brand-orange (khusus dekorasi/CTA marketing) | `#F97316` oklch(0.705 0.187 47.6), teks wajib `#341100` (6.11:1) | sama |

**Role semantik baru** (menutup T11 / design-system-08). Nilai ini saya hitung dalam OKLCH. Kontras pada kolom terakhir sudah diverifikasi; nilai finalnya dikunci oleh TC-UX-101.

| Role | Light (role / container / on-container) | Dark (role / container / on-container) | Kontras |
|---|---|---|---|
| success | `#23773D` oklch(0.505 0.12 150) / oklch(0.92 0.06 150) / oklch(0.35 0.096 150) | oklch(0.82 0.096 150) / oklch(0.38 0.084 150) / oklch(0.92 0.06 150) | 5.55 vs putih, 8.74 kontainer; dark 7.87 / 7.77 |
| warning | `#955B00` oklch(0.525 0.12 70) / oklch(0.92 0.07 70) / oklch(0.35 0.096 70) | oklch(0.82 0.096 70) / oklch(0.38 0.084 70) / oklch(0.92 0.07 70) | 5.53 / 8.90; dark 7.79 / 7.89 |
| info | `#276AA9` oklch(0.515 0.12 250) / oklch(0.92 0.05 250) / oklch(0.35 0.096 250) | oklch(0.82 0.096 250) / oklch(0.38 0.084 250) / oklch(0.92 0.05 250) | 5.61 / 8.91; dark 7.84 / 7.88 |

**Pemetaan ke variabel shadcn.** Dengan pemetaan ini, 20 primitive lama tetap berfungsi tanpa diubah.

| Variabel shadcn | Light | Dark | Catatan |
|---|---|---|---|
| `--background` / `--foreground` | surface / on-surface | surface / on-surface | — |
| `--card` / `--card-foreground` | surface-container-lowest / on-surface | surface-container-low / on-surface | menyatukan Card.Root dan panel ad-hoc (design-system-11) |
| `--popover` | surface-container | surface-container | menu M3 |
| `--primary` / `-foreground` | primary / on-primary | primary / on-primary | — |
| `--secondary` / `-foreground` | secondary-container / on-secondary-container | sama | tombol tonal |
| `--muted` / `-foreground` | surface-container-high / on-surface-variant | sama | 7.21:1 / 7.25:1 |
| `--accent` / `-foreground` | surface-container-highest / on-surface | sama | **netral**, menutup design-system-09: menu tidak lagi menyala oranye |
| `--tertiary` / `-foreground` (baru) | tertiary / on-tertiary | sama | aksen brand oranye pindah ke sini |
| `--destructive` / `--destructive-foreground` (baru) | error / on-error | sama | — |
| `--success`, `--warning`, `--info` (+ `-container`, `-foreground`) | tabel di atas | tabel di atas | — |
| `--border` | outline-variant | outline-variant | dekoratif saja (1.62:1) |
| `--input` | outline | outline | batas kontrol ≥3:1 (4.49 vs putih, 5.42 dark) |
| `--ring` | primary | primary | 6.17 / 10.83 vs surface |
| `--chart-1..5` | primary, tertiary, secondary, info, success | versi dark | LayerChart |
| `--sidebar-*` | surface-container-low / secondary-container (indikator aktif) / on-secondary-container | sama | dipakai NavRail; container-low (bukan surface) agar rail terpisah dari halaman tanpa garis, dicatat di U1 |
| `--surface-container-*`, `--outline`, `--inverse-*` | diekspos via `@theme inline` sebagai `bg-surface-container-low`, dst. | — | — |

**Aturan pemakaian warna:**
- Oranye brand `#F97316` tidak boleh dipakai bersama teks putih (hanya 2.80:1). Tombol oranye berteks putih memakai `tertiary`.
- Badge status memakai satu peta bersama `#lib/design/status-tone.ts`, yaitu fungsi dari status ke tone `neutral|info|success|warning|error|tertiary`. Peta ini menutup design-system-14, campus-admin-17, employer-21, dan public-23 (Sponsor = tertiary-container, Unggulan = primary-container).
- Teks tidak boleh diletakkan di atas latar translucent atau `backdrop-blur`. Axe menandai kombinasi itu sebagai *incomplete*, dan ADR-0035 menghitungnya sebagai gagal.

### A.3 Shape

**Token** (`@theme`, utilitas `rounded-shape-*`). Nama baru dibuat supaya tidak bentrok dengan `rounded-lg` milik shadcn. `--radius` shadcn diset ke 12px (medium).

| Token | Nilai | Utility |
|---|---|---|
| none | 0 | `rounded-shape-none` |
| extra-small | 4px | `rounded-shape-xs` |
| small | 8px | `rounded-shape-sm` |
| medium | 12px | `rounded-shape-md` |
| large | 16px | `rounded-shape-lg` (+ `-t`, `-s`, `-e` via `rounded-t-shape-lg` dsb.) |
| large-increased | 20px | `rounded-shape-lg-plus` |
| extra-large | 28px | `rounded-shape-xl` |
| extra-large-increased | 32px | `rounded-shape-xl-plus` |
| extra-extra-large | 48px | `rounded-shape-2xl` |
| full | `calc(var(--h)/2)` untuk elemen yang perlu morph; 9999px untuk yang statis | `rounded-shape-full` |

**Pemetaan komponen dan state:**

| Komponen | Rest | Hover/Focus | Pressed | Selected |
|---|---|---|---|---|
| Button S (40px, ukuran default baru) | full (20px) | — | 8px | toggle: square 12px |
| Button M (56px, CTA hero/Lamar) | full (28px) | — | 12px | — |
| Icon button toggle (Simpan) | full | — | md | square lg (16px), filled |
| Connected button group (filter tipe kerja, tab status) | luar full, dalam 8px, gap 2px | — | dalam 4px | pill 50% |
| Chip filter (32px, target 48px) | 8px | — | — | 8→16px (ekstensi) + `secondary-container` |
| Card lowongan/list item | 12px | 16px | 20px | 20px |
| Dialog | 28px | | | |
| Bottom sheet | 28px top | | | |
| Side sheet (detail pane admin/ATS) | 16px detached | | | |
| Menu | 16px container, item 4px, item selected 12px | | | |
| Nav indicator (rail/bar) | pill full 56×32 | state layer | — | `secondary-container` |
| FAB / extended FAB | 16px (56px), 20px (medium 80px) | | | |
| Search bar | full, 56px | | | |
| Text field | 4px (outlined, dipertahankan dari shadcn) | | | |
| Snackbar/toast | 4px → 12px | | | |

Corner morph dikerjakan dengan `transition: border-radius` memakai easing `--ease-spring-fast-spatial`. Nilai full ditulis sebagai `calc(h/2)` agar interpolasinya mulus.

**Shape library terkurasi.** Ada 14 shape dari 35 MaterialShapes. Semuanya di-port ke `#lib/design/shapes/` sebagai path ternormalisasi 0..1. Port ini memakai konstanta dari `MaterialShapes.kt` dan wajib memuat header atribusi Apache-2.0 serta entri `NOTICE`.

| Shape | Dipakai di |
|---|---|
| Circle | avatar kandidat, marker "Dikirim" |
| Cookie12Sided | progress ring profil (track) |
| SoftBurst | profil 100%, marker "Ditawari", akhir determinate loader |
| Cookie9Sided | logo fallback, marker "Interview", loader |
| Clover4Leaf | logo fallback, marker "Shortlist" |
| Pentagon | logo fallback, marker "Ditinjau", loader |
| Cookie4Sided | marker "Ditolak" (tone netral, tanpa animasi), loader |
| Cookie7Sided, Gem, Puffy | logo fallback (dipilih dari hash `organization_id`) |
| Sunny | ikon "skill cocok" 16px, badge earned |
| Pill, Oval | loader |
| Arch, SemiCircle | mosaik hero landing dan panel brand auth |

**Komponen shape** (`src/lib/components/shape/`):
- `ShapeClip`: `<clipPath clipPathUnits="objectBoundingBox">`. Ring fokus dipasang di pembungkus supaya tidak ikut terpotong.
- `ShapeIcon`: SVG kecil.
- `ShapeMorph`: resampling kedua shape ke 64 cubic dengan titik awal yang sama, lalu progress digerakkan `Tween`/`Spring`.
- `LoadingIndicator`: 48px, morph berurutan 7 shape (650ms per morph, rotasi 4666ms). Saat reduced motion, berubah menjadi pulse opacity.
- `ProgressShape`: stroke `pathLength=100` di sepanjang Cookie12Sided, dengan `stroke-dashoffset` (composited). Di 100%, morph ke SoftBurst satu kali.

**Progressive enhancement:** `@supports (corner-shape: squircle)` untuk kontainer hero dan auth. `clip-path: shape()` tidak dipakai; SVG clipPath sudah universal.

### A.4 Tipografi (Plus Jakarta Sans Variable, wght 200–800, lalu Inter)

Token Tailwind v4 (`--text-<n>`, `--text-<n>--line-height`, `--text-<n>--letter-spacing`, `--text-<n>--font-weight`) menghasilkan utilitas `text-display-lg`, dst.

| Style | Size/LH | Weight (emph.) | Tracking | Pemakaian FINDME |
|---|---|---|---|---|
| display-hero (ekstensi) | `clamp(2.25rem, 1.5rem+3.2vw, 4.5rem)` / 1.05 | 800 | -0.03em | h1 landing, panel auth |
| display-lg | 57/64 | 700 | -0.02em | angka KPI besar |
| display-md | 45/52 | 700 | -0.02em | h1 dasbor seeker/employer (≥lg) |
| display-sm | 36/44 | 700 | -0.015em | h1 job detail, h1 dasbor (<lg) |
| headline-lg | 32/40 | 700 | -0.01em | h1 halaman kerja (`PageHeader`) |
| headline-md | 28/36 | 600 | -0.01em | h1 halaman kerja mobile, judul dialog besar |
| headline-sm | 24/32 | 600 | 0 | judul dialog (M3), section hero |
| title-lg | 22/28 | 600 | 0 | **h2 section** |
| title-md | 16/24 | 600 (700) | 0.15px | **h3**, judul kartu |
| title-sm | 14/20 | 600 | 0.1px | h4, header tabel |
| body-lg | 16/24 | 400 | 0.5px→0.01em | deskripsi lowongan, artikel (maks 65ch) |
| body-md | 14/20 | 400 | 0.25px | UI padat, kartu, tabel |
| body-sm | 12/16 | 400 | 0.4px | metadata |
| label-lg | 14/20 | 600 | 0.1px | tombol, chip |
| label-md | 12/16 | 600 | 0.5px | nav bar, badge besar |
| label-sm | 11/16 | 600 | 0.5px | badge, overline |

**Aturan tipografi:**
- `PageHeader` (baru, `components/shell/PageHeader.svelte`) adalah satu-satunya sumber `h1` di halaman kerja. Komponen ini menggantikan 42+8+6+4+5 varian `<h1>` saat ini (menutup design-system-14).
- `text-wrap: balance` dipakai untuk display dan headline. `font-variant-numeric: tabular-nums` dipakai untuk KPI, uang, dan timer. Dukungan `tnum` pada PJS diverifikasi di U1; bila tidak ada, KPI memakai Inter.
- Weight emphasized naik satu tingkat (500→600, 600→700), bukan memakai warna.

### A.5 Elevation & state layer

**Elevation:**
- Utilitas `shadow-e1..e5` mengikuti rumus material-web (key 0.3 + ambient 0.15), misalnya e1 = `0 1px 2px rgb(0 0 0/.3), 0 1px 3px 1px rgb(0 0 0/.15)`.
- Hierarki diutamakan lewat **surface-container**. Shadow hanya untuk elemen mengambang: menu dan popover e2, FAB e3 (hover e4), dialog e3, bottom bar e2, top bar saat scroll (surface-container).

**State layer:**
- `@utility state-layer` memakai `::before` dengan `background: currentColor` dan opacity hover 0.08, focus 0.10, pressed 0.10, dragged 0.16 (nilai Compose).
- Disabled: konten 38%, kontainer 12%. Ini konvensi M3 yang belum diverifikasi dari token, dan dicek ulang di U1.

**Fokus** (menutup design-system-16): `outline: 2px solid var(--ring); outline-offset: 2px`. Nilai ini menggantikan `ring/50`, yang kontrasnya sekitar 1.6:1. Komponen ber-clip-path membawa ring di pembungkus.

### A.6 Motion

**Token CSS** (`layout.css`, namespace Tailwind `--ease-*`):
- `--ease-standard: cubic-bezier(.2,0,0,1)`, `--ease-standard-decel: cubic-bezier(0,0,0,1)`, `--ease-standard-accel: cubic-bezier(.3,0,1,1)`.
- `--ease-emph-decel: cubic-bezier(.05,.7,.1,1)`, `--ease-emph-accel: cubic-bezier(.3,0,.8,.15)`.
- `--ease-emphasized: linear(0, .003 2%, .013 4%, .030 6%, .056 8%, .093 10%, .146 12%, .222 14%, .400 16.7%, .586 19%, .674 21%, .732 23%, .773 25%, .840 30%, .883 35%, .912 40%, .951 50%, .973 60%, .987 70%, .995 80%, 1 100%)`.
- `--ease-spring-fast-spatial: linear(0, .104, .33, .579, .794, .95, 1.044, 1.087, 1.094, 1.08, 1.057, 1.034, 1.015, 1.002, .994, .991, .991, .993, .995, .997, 1)` dengan `--dur-spring-fast: 360ms`.
- `--ease-spring-spatial` (default/slow, kurva sama) dengan `--dur-spring-default: 435ms` dan `--dur-spring-slow: 600ms`.
- `--ease-spring-standard` (utilitarian) dengan 225/317/484ms.
- `--ease-effects: linear(0, .18, .454, .67, .811, .896, .944, .97, .985, .992, .996, .998, 1)` dengan 150/231/326ms.
- Durasi: `--dur-short1..4` 50/100/150/200, `--dur-medium1..4` 250–400, `--dur-long1..4` 450–600.

**Preset Svelte** (`#lib/design/motion.ts`):
- `springs.fastSpatial {stiffness: .136, damping: .393}`, `defaultSpatial {.068, .361}`, `slowSpatial {.040, .287}`, `standard {.104, .468}` (hasil kalibrasi U1; nilai hitungan awal .222/.566, .106/.520, .056/.377, .194/.794 terlalu teredam di integrator Svelte).
- `--ease-spring` (default/slow) memakai kurva ζ 0.8 tersendiri, bukan kurva fast (ADR-0036 keputusan 6).
- Effects selalu memakai `Tween` dengan durasi 150/231/326ms dan easing effects, karena konversi damping-nya di atas 1 tidak stabil di integrator Svelte.
- Nilai di atas adalah hasil hitungan dan **dikalibrasi visual di U1**, dengan hasil kalibrasi dicatat di ADR-0036.

**Pola transisi:**

| Pola | Dipakai untuk | Implementasi |
|---|---|---|
| Fade through (scale 0.92, 35/65) | ganti destinasi top-level (rail/bar) | View Transition same-document, `onNavigate`, ≤250ms |
| Shared axis X (30px) | stepper editor lowongan, onboarding, tab | `fly` + `fade` |
| Shared axis Z | parent → child (daftar → detail di area kerja) | VT class `vt-forward/back` dari `navigation.delta`, tanpa *types* (Firefox) |
| Container transform | kartu lowongan → detail (eksperimen, lihat risiko LCP) | `view-transition-name` pada logo+judul, hanya di ≥md |
| Fade (scale 0.8) | dialog, menu, toast, FAB | `@starting-style` + tw-animate yang sudah ada |
| Reorder | daftar misi, kanban, list pelamar | `animate:flip` |
| Indikator nav | pill aktif "meluncur" antar item | `view-transition-name: nav-indicator` |

**Aturan reduced motion & performa:**
- Saat `prefers-reduced-motion: reduce`, semua gerak spatial (fly, scale, overshoot, morph, rotasi loader, konfeti) diganti fade effects ≤200ms. Stagger dimatikan. Di JS dipakai `prefersReducedMotion.current`, di CSS `motion-safe:`/`motion-reduce:`.
- View Transition tidak dijalankan pada load pertama dan tidak menunggu data di dalam callback. Durasinya ≤250ms, dibatalkan bila ada input, dan paling banyak 3 elemen bernama per halaman.
- Hanya `transform` dan `opacity` yang dianimasikan. Meter memakai `scaleX` atau `stroke-dashoffset`.
- Tidak ada loop dekoratif lebih dari 5 detik tanpa kontrol (WCAG 2.2.2). Gerak idle pada ilustrasi empty berhenti setelah 5 detik.

### A.7 Ilustrasi & ikonografi

**Ikon:**
- lucide 24px untuk nav, 20px untuk UI padat dan tombol, 18px untuk chip, `stroke-width` 2.
- Item nav aktif memakai stroke 2.25 dan indikator pill, karena lucide tidak punya varian filled.
- Tooltip (shadcn `tooltip`) dipasang di semua icon button (design-system-22).

**Ilustrasi** (`src/lib/components/illustrations/`, Svelte inline SVG):
- Ada 10 komposisi buatan sendiri, masing-masing terdiri dari 2–3 shape library dalam tonal container dengan satu glyph lucide di dalamnya: lowongan kosong, hasil pencarian kosong, lamaran kosong, tersimpan kosong, inbox kosong, notifikasi kosong, 404, 500, forbidden, dan sukses/onboarding selesai.
- Semua warna memakai `var(--md-*)` sehingga otomatis ikut dark mode. Elemen memakai `aria-hidden="true"`, ukuran maksimal 3KB per file, tanpa raster.

**Brand mark:** logo tetap. Kontainer hero memakai Arch/SemiCircle. Mosaik dibatasi lima shape per viewport hero.

---

## B. Layout per area

### B.1 Window class ke breakpoint (UI-13 tetap 320/768/1024)

| M3 class | Tailwind | Navigasi | Pane |
|---|---|---|---|
| Compact (<768, termasuk 320) | default, `sm` | top app bar 64 + bottom bar 64 + FAB | 1 pane, margin 16 |
| Medium (768–1023) | `md` | rail collapsed 88px berlabel | 1 pane, margin 24 |
| Expanded (1024–1279) | `lg` | rail expanded 264px (bisa diciutkan ke 88) | 2 pane (list 360 + detail), spacer 24 |
| Large (≥1280) | `xl` | rail expanded | list-detail atau supporting pane 412 |

Pemilihan struktur nav memakai `MediaQuery` dari `svelte/reactivity`. Karena app ini SPA (`ssr=false`), nilai awalnya sudah benar saat render pertama, jadi tidak ada flash dan tidak ada DOM ganda. Grup `(marketing)` yang di-prerender hanya memakai header publik, sehingga aman untuk prerender.

### B.2 AppShell (`src/lib/components/shell/AppShell.svelte`, disuntik di `routes/+layout.svelte`)

```
Expanded (≥1024)                                  Compact (<768)
┌──────────────────────────────────────────────┐  ┌──────────────────────┐
│[skip] TopAppBar: logo · [cari] · ID|EN ◐ ✉ 🔔 ◯│  │[skip] logo  ID ◐ 🔔 ◯ │ 64
├────────────┬─────────────────────────────────┤  ├──────────────────────┤
│[+ Buat     │ PageHeader (h1 headline-lg)     │  │ PageHeader h1        │
│  lowongan] │  subtitle · aksi sekunder       │  │                      │
│            │─────────────────────────────────│  │  konten (1 pane)     │
│ ▣ Beranda  │                                 │  │                      │
│ ▢ Lowongan │  <main id="main"> konten        │  │                ( + ) │ FAB
│ ▢ Pelamar 3│                                 │  ├──────────────────────┤
│ BISNIS     │                                 │  │ ⌂   ▤   ☰3  ✉   ⋯   │ 64
│ ▢ Analitik │                                 │  │Brnda Lwngn Plmr Pesan│
│ ▢ Tagihan  │                                 │  └──────────────────────┘
│ « ciutkan  │                                 │   "Lainnya" → bottom sheet
└────────────┴─────────────────────────────────┘   berisi grup sisanya
```

**Urutan DOM** (dikunci oleh tes):
- skip link → `TopAppBar` (LanguageSwitcher tepat sebelum ThemeToggle, lalu Messages, Bell, AccountMenu) → `NavRail`/`NavBar` (`<nav aria-label>` di luar `<main>`) → satu `<main id="main">` → footer (khusus publik).
- Rail tampil di kiri lewat CSS grid areas, sehingga urutan Tab ke "Menu akun" tetap di bawah 60 stop.
- ThemeToggle dan LanguageSwitcher dirender **sekali**, selalu di top bar. Di compact, LanguageSwitcher tampil sebagai chip "ID/EN" yang tetap memuat teks "English" atau "Bahasa Indonesia" sebagai accessible name.
- Bottom bar dan FAB tidak boleh menutupi fokus. Caranya: `scroll-padding-bottom: calc(var(--bottom-bar-h) + 16px)`, `padding-bottom` pada main, dan FAB disembunyikan saat keyboard virtual muncul.
- Token `--header-h` dan `--bottom-bar-h` dihitung oleh `ResizeObserver`. Semua elemen sticky memakai `top-(--header-h)`, menutup T8 (design-system-03, seeker-01).
- Top bar: header satu baris di 320px. Nav publik di compact pindah ke tombol menu yang membuka sheet, sedangkan nav "Main" tetap ada di DOM untuk ≥md. Latarnya solid `surface`, lalu `surface-container` + e2 saat scroll (sentinel IntersectionObserver). Ini menutup design-system-02 dan public-11.
- AccountMenu diringkas (H-01, auth-comms-21): header berisi nama dan email tersamarkan, lalu `<a href>` Dasbor, Akun, Pengaturan, dan menuitem "Keluar". Role menu dipertahankan.
- Flash "Daftar/Masuk" (design-system-05): kotak aksi akun dicadangkan dengan lebar tetap, dan skeleton netral ditampilkan sampai session bootstrap selesai.

**Model nav** (`src/lib/nav.ts`, `navFor(role)`): grup → item `{href, icon, label(m.*), badge?: 'messages'|'notifications'|'invitations', bar?: true}`.
- Badge hanya diambil dari query yang sudah ada.
- `aria-current="page"` diberikan berdasarkan prefix route.
- Label tidak boleh diawali "Masuk", agar selector `getByRole('button',{name:'Masuk'}).last()` di tes tidak terganggu.

| Peran | Bottom bar (≤4 + Lainnya) | Rail (grup) | FAB |
|---|---|---|---|
| Seeker | Beranda, Cari, Lamaran, Pesan | **Utama**: Beranda, Cari lowongan, Lamaran, Tersimpan (+Pencarian tersimpan), Pesan · **Kembangkan diri**: Profil, Rekomendasi, Asesmen, Analisis CV, Panduan karier, Kampus · **Akun**: Notifikasi, Pengaturan | — (rail header: search bar ringkas) |
| Employer | Beranda, Lowongan, Pelamar, Pesan | **Utama**: Beranda, Lowongan, Pelamar, Talent pool, Pesan · **Bisnis**: Analitik, Tagihan · **Organisasi**: Profil & anggota | "Buat lowongan" (extended di rail, 56px di compact) |
| Campus | Beranda, Mahasiswa, Lowongan, Organisasi | **Utama**: Beranda, Mahasiswa, Lowongan magang, Pelamar · **Organisasi** | "Posting magang" |
| Admin | Dasbor, Laporan, Lowongan, Pengguna | **Ikhtisar**: Dasbor, Analitik · **Moderasi**: Laporan, Lowongan, Ulasan, Organisasi · **Pengguna** · **Konten**: CMS · **Bisnis**: Langganan, Paket, Transaksi · **Sistem**: Log | — |

Status rail diciutkan atau dibuka disimpan di `localStorage` dengan try/catch (kenyamanan per pengguna). Bila kosong, default expanded di ≥1280 dan collapsed di 1024–1279. Admin tetap memenuhi UI-06 (sidebar).

**Global:**
- Indikator navigasi: wavy linear progress 4px di bawah top bar, muncul setelah 150ms `navigating`.
- Splash cold load: shape loader di `app.html` dengan CSS inline yang patuh CSP hash, lalu dihapus saat mount. Menutup design-system-06 dan T13.
- Transisi halaman memakai fade-through.

### B.3 Landing `(marketing)/` (prerender)

```
┌──────────────────────────────────────────────────────┐
│  Magang & kerja pertama,        ╭─────╮  ◖▬▬◗         │ display-hero
│  dekat dengan kampusmu.         │ img │  ✿  ◠         │ + mosaik shape (≤5)
│  [🔍 Posisi, skill, kota   ][Cari]  (search bar 56)  │
│  (Magang) (Full-time) (Remote)  ← chip ke /jobs?...   │
├──────────────────────────────────────────────────────┤
│ [Saya pencari kerja →] [Saya perusahaan →] [Kampus →] │ kartu audiens klik
├──────────────────────────────────────────────────────┤
│ Cara kerja 1-2-3 (marker Circle→Pentagon→SoftBurst)  │
│ Fitur (copy sesuai FR-312) · CTA "Daftar gratis"     │
└──────────────────────────────────────────────────────┘
```

- CTA utama mengarah ke `/register`, dan search bar mengarah ke `/jobs?q=` (public-01, public-02, design-system-19).
- Kartu audiens menuju `/register?role=seeker|employer|campus` (public-12).
- Search bar adalah `<form method="get" action="/jobs">`, jadi tetap berfungsi tanpa JS.
- Elemen LCP adalah teks hero, bukan gambar. Mosaik berupa SVG inline yang ringan.
- Bagian testimoni dan lowongan unggulan (UI-01) menunggu jawaban F.4.

### B.4 Pencarian lowongan `/jobs` (canonical list-detail)

```
≥1280                                                     <768
┌ chips: [Tipe ▾][Lokasi ▾][Gaji ▾][Remote] 3 aktif ✕ ┐   ┌ [🔍 cari     ][⚙ 3]┐
├──────────────┬───────────────────┬──────────────────┤   │ chips aktif ✕      │
│ Filter       │ 128 lowongan  ⇅   │ Pratinjau        │   │ ┌ kartu ─────────┐ │
│ (collapsible │ ┌ kartu ───────┐ ◀│ Logo  Judul      │   │ └────────────────┘ │
│  sidebar,    │ └──────────────┘  │ [Lamar] [♡]      │   │ « 1 2 3 … »        │
│  UI-02)      │ ┌ kartu ───────┐  │ deskripsi ringkas│   └────────────────────┘
│              │ « 1 2 3 … 9 »     │ [Buka detail →]  │   ⚙ → bottom sheet filter
└──────────────┴───────────────────┴──────────────────┘
```

- Pane pratinjau hanya ada di ≥1280. State-nya disimpan di `?selected=<slug>` (URL, TDD §7.5). Di bawah 1280, kartu langsung membuka `/jobs/[slug]`. Di ≥1280 judul kartu tetap tautan ke detail, dan pane dibuka lewat tombol "Pratinjau" yang terlihat di kartu (nama aksesibel "Pratinjau <judul>", `aria-controls` ke pane, `aria-current` saat terpilih); klik pada area kartu yang bukan tautan atau tombol juga memilihnya. Tidak ada overlay seluruh kartu, agar teks kartu tetap terbaca axe dan fokus tidak tertutup (NFR-302).
- Sidebar filter mulai ≥1024. Di bawahnya (compact dan medium, <1024) filter dibuka dari tombol "Filter" sebagai bottom sheet, karena di 768–1023 tiga kolom tidak muat. Edit filter yang belum diterapkan tetap ada saat lowongan dipratinjau atau halaman berganti; hanya filter baru di URL yang mengatur ulang edit itu.
- Chip filter aktif dengan jumlah dan tombol hapus, termasuk `organization_id` dengan nama organisasinya (public-08).
- Input gaji menerima "5.000.000" (public-07). Kota/Provinsi memakai label visible (public-24).
- `Pager` bernomor di dalam `<nav aria-label="Halaman">`, berupa tautan yang bisa di-crawl (`href`, `rel=prev/next`, TDD §6.5) di halaman publik (pencarian, blog, ulasan). Pindah halaman memfokus heading hasil (public-09, T10).
- Filter tipe kerja memakai connected button group.

### B.5 Detail lowongan `/jobs/[slug]` (supporting pane)

```
≥1024                                             <768
┌ ← Kembali ke pencarian (membawa query)  ┐      ┌ ← Kembali              ┐
├──────────────────────────┬──────────────┤      │ ◈ Logo  Judul (disp-sm)│
│ ◈ Logo  Judul (disp-sm)  │ ┌ApplyPanel┐ │      │ chips meta             │
│ Org · kota · chips meta  │ │[Lamar  ] │ │ sticky│ deskripsi body-lg ...  │
│ Deskripsi body-lg 65ch   │ │[♡ Simpan]│ │      │ ...                    │
│ Persyaratan, skill(☀cocok)│ └─────────┘ │      ├────────────────────────┤
│                          │ Kartu org    │      │ [ Lamar sekarang ] [♡] │ sticky bar
│                          │ Lowongan     │      └────────────────────────┘
│                          │ serupa       │
└──────────────────────────┴──────────────┘
```

- Sticky CTA bar mobile (H-04): Lamar dan Simpan, terlihat sejak viewport pertama.
- Untuk tamu: "Daftar untuk melamar" (`/register?next=`) dan "Sudah punya akun? Masuk", ditambah `next` yang diteruskan antara login dan register (H-03).
- Logo memakai `rounded-shape-md`. Fallback inisial memakai shape hash.
- Breadcrumb mengikuti public-25. Copy "lowongan serupa" bersifat kondisional (public-18). Alt logo tidak duplikat (public-22).

### B.6 Dasbor seeker `/seeker` (gamifikasi)

```
┌──────────────────────────────────────────────────────────────┐
│ Halo, Rina (display-md)                                       │
│ ╭─ Progres profil ───────────╮ ╭─ Misi berikutnya ─────────╮ │
│ │   ✺ 72%   ← ring Cookie12  │ │ ○ Tambah 3 skill    +15%  │ │
│ │  "Siap Melamar" (tier)     │ │ ○ Tambah pendidikan +15%  │ │
│ │  [Lengkapi profil]         │ │ ○ Unggah foto       +10%  │ │
│ ╰────────────────────────────╯ ╰──────────── [Sembunyikan] ─╯ │
│ ┌Lamaran aktif┐┌Undangan┐┌Tersimpan┐┌Momentum: 3 lamaran    ┐ │
│ │ 4 · 1 interview││ 2 baru ││   7     ││ minggu ini (tanpa streak)│
│ ├──────────────────────────────────────────────────────────────┤
│ Rekomendasi (RecommendationsWidget) · Undangan (InvitationsW.) │
│ Badge earned: [Verified Student] [Skill: Go ✓] (hanya yang didapat)
└──────────────────────────────────────────────────────────────┘
```

- `profileMissions(profile, counts)` adalah fungsi murni yang menghasilkan 10 item FR-203 berbobot.
  - Jumlah bobotnya harus sama dengan `profile_completeness` (TC-UX-401). Bila tidak sama, yang ditampilkan angka server tanpa rincian.
  - Urutan item: bobot belum selesai terbesar lebih dulu. Setiap item tertaut ke anchor profil.
- Tier diturunkan dari persen (ADR-0038, SRS UI-27): Mulai (< 30), Berkembang (30–60), Siap Melamar (> 60, saran saja; F.1 sudah diputuskan), Bintang (100). Di 100%, meter menyusut menjadi badge "Profil Lengkap" (pola LinkedIn).
- **Momen perayaan** hanya muncul bila ambang terlewati dalam sesi ini (nilai sebelum mutasi dibandingkan dengan sesudah invalidasi):
  - angka bergerak lewat `Tween`;
  - ring morph ke SoftBurst;
  - 16–24 partikel mini-shape CSS (≤900ms, hanya `motion-safe`);
  - pengumuman `aria-live="polite"`.
- Status tutup checklist disimpan di `localStorage` dengan try/catch.
- Menutup T5, seeker-05, seeker-06, dan design-system-18.

### B.7 Profil `/seeker/profile`

```
≥1024                                    <768
┌ Navigasi bagian (sticky) ┬ Kartu bagian┐   ┌ chip bar sticky: Dasar CV Skill … ┐
│ ● Dasar          ✓       │ Dasar       │   │ ring mini 72%                      │
│ ● CV             ✓       │ CV (naik ke │   │ kartu bagian (satu kolom)          │
│ ○ Pendidikan    +15%     │  urutan 2)  │   └────────────────────────────────────┘
│ ○ Keahlian      +15%     │ …           │
│ ring mini 72%            │             │
└──────────────────────────┴─────────────┘
```

- Scrollspy memakai `aria-current="location"`. ID `#skills`, `#experiences`, `#badges`, dan `#verification` dipertahankan.
- Bagian resume dinaikkan (seeker-07). Empty bagian kecil disertai CTA.
- Dialog entri memakai guard draf (T3) dan tombol "Batal" (seeker-23).

### B.8 Lamaran `/seeker/applications` (+detail)

- Tab status memakai connected group dengan `?status=` di URL (seeker-08). Di ≥1280 tampil list-detail.
- Timeline detail memakai marker shape per tahap: submitted Circle, reviewed Pentagon, shortlisted Clover4Leaf, interview Cookie9Sided, offered SoftBurst, rejected Cookie4Sided bertone netral tanpa gerak. Semuanya disertai label teks.
  - `[data-testid="application-timeline"] [aria-current="step"]` dipertahankan.
  - Setiap tahap punya penjelasan "Apa selanjutnya" (seeker-16).

### B.9 Dasbor employer `/employer` (berbasis status)

```
┌ PageHeader: PT Maju · [Verifikasi: menunggu ⚠] ───── [+ Buat lowongan] ┐
│ ┌Aktif 5┐┌Draf 2┐┌Pelamar baru 7h 18┐┌Kuota tersisa 3/5┐  (display-lg) │
│ ╭ Perlu tindakan ───────────────────────╮ ╭ Mulai di FINDME ✺ 3/4 ─╮ │
│ │ • 12 pelamar belum ditinjau — Backend │ │ ✓ Profil organisasi     │ │
│ │ • 2 draf belum terbit        [Lanjut] │ │ ✓ Verifikasi            │ │
│ │ • Kuota habis bulan ini     [Tambah]  │ │ ○ Undang rekan tim      │ │
│ ╰───────────────────────────────────────╯ ╰─────────────────────────╯ │
│ Lowongan terbaru (tabel ringkas → pelamar)                             │
└────────────────────────────────────────────────────────────────────────┘
```

- Data diambil dari list endpoint yang sudah ada (`meta.total` dengan `per_page=1`) dan entitlement. Tidak ada backend baru; bila suatu jumlah tidak tersedia di kontrak, kartunya tidak ditampilkan dan tidak diisi angka palsu.
- Checklist onboarding memakai `ProgressShape` yang sama dengan seeker.
- Menutup H-07 dan employer-02.

### B.10 Pipeline pelamar `/employer/applicants/[job]`

```
≥1280 tampilan Daftar (default)                     tampilan Papan (?view=board)
┌ chips status (URL) · cari · sort ──────────────┐ ┌Dikirim┬Ditinjau┬Shortlist┬Interview┐
├────────────────────┬───────────────────────────┤ │ ▭ ▭ ▭ │ ▭ ▭    │ ▭       │ ▭       │
│ ☐ Rina  · Ditinjau │ Pratinjau profil pelamar  │ │       │        │         │         │
│ ☐ Budi  · Dikirim ◀│ [Pindahkan ke ▾] [Pesan]  │ └ kartu: menu "Pindahkan ke…" + confirm ┘
│ bulk bar sticky    │ CV · jawaban · timeline   │
└────────────────────┴───────────────────────────┘
```

- Semua state disimpan di URL: `?status&q&sort&page&view&selected` (H-02).
  - **Deviasi U5:** tidak ada `q`. Kontrak `GET /jobs/{job_id}/applicants` (listApplicants) tidak punya pencarian nama, dan U5 tidak mengubah kontrak. Parameter yang dipakai: `?status&sort&skill&badge&min_ats&page&view&selected` (filter keahlian, badge, dan skor ATS minimum dari FR-336/FR-340). `badge_name` ikut disimpan di samping `badge` (seperti `skill_name` di talent pool), karena skill badge bisa di luar skill lowongan dan papan tidak punya daftar pelamar untuk menamainya.
- Setiap perubahan status melewati `StatusConfirmDialog` dengan pemberitahuan "pelamar akan menerima email" (H-08).
- Papan tidak memakai drag-and-drop pada fase ini, karena butuh library atau kode DnD dengan alternatif keyboard. Perpindahan lewat menu pada kartu.
- Di bawah 768 px hanya Urutkan yang tetap di halaman; filter keahlian, badge, dan skor ATS ada di bottom sheet yang dibuka tombol "Filter (n aktif)" (pola talent pool, employer-13). Filternya tetap diterapkan saat berubah.
- Tabel daftar muat di panelnya tanpa scroll horizontal: tanggal lamar dan tombol CV, chat, serta surat lamaran ada di sel pelamar, sedangkan ATS dan lencana baru punya kolom sendiri mulai 1024 px. Di list-detail (≥1280) status ditaruh di bawah nama, tanpa kolom Status. Panel pratinjau hanya tampil bila daftar punya pelamar.
- Bulk bar memakai `top-(--header-h)` (design-system-03). Filter diterapkan saat berubah, ada reset, dan empty state memakai CTA (employer-12). Total terfilter ditampilkan (employer-20).

### B.11 Editor lowongan (stepper + preview pane)

```
≥1280
┌ ① Dasar ─ ② Detail ─ ③ Kompensasi ─ ④ Target ─ ⑤ Tinjau ┐ (shared axis X)
├────────────────────────────┬─────────────────────────────┤
│ Form langkah aktif         │ Pratinjau = JobDetailView   │
│ label* wajib / (opsional)  │ (live, employer-23)         │
│ Gaji: Rp 5.000.000 (IDR)   │                             │
├────────────────────────────┴─────────────────────────────┤
│ ⚠ 2 isian perlu diperbaiki [Lihat]   [Simpan draf][Simpan & terbitkan] │ sticky
└───────────────────────────────────────────────────────────┘
```

- Satu form Superforms dengan validasi per langkah. Langkah bisa diklik bila langkah sebelumnya valid. Di compact, stepper berubah menjadi "Langkah 2 dari 5" dengan pratinjau sebagai tab.
- Ringkasan error berada di dekat tombol, dengan fokus dan scroll ke field pertama (employer-07, T9).
- Bila form `tainted`, tombol berubah menjadi "Simpan & terbitkan" (H-09). Guard `beforeNavigate`/`beforeunload` aktif.
- SkillPicker: Enter tidak men-submit form (employer-06). PublishDialog punya "Coba lagi" dan kembali ke draf setelah pembelian (employer-09, employer-10).

### B.12 Chat `/messages` (UI-07 list-detail)

- ≥768: daftar 360px di kiri dan jendela di kanan. Compact: daftar ditampilkan dulu, lalu percakapan layar penuh dengan top bar "←" dan h1 sr-only (auth-comms-20).
- Pemisah hari dan jam per kelompok (auth-comms-14). `last_seen` di header (FR-409, auth-comms-15). Auto-scroll pintar dengan chip "Pesan baru ↓" (auth-comms-07).
- Pada `pointer: coarse`, Enter membuat baris baru dan tombol kirim tampil besar (auth-comms-08).
- `aria-live` hanya pada region "pesan masuk terbaru" (auth-comms-13). Banner koneksi diberi debounce (auth-comms-06).
- Inbox kosong menampilkan CTA per peran: seeker ke "Cari lowongan", employer ke "Lihat pelamar" (auth-comms-12).

### B.13 Campus

- Dasbor: KPI `<dl>` dipertahankan untuk tes, ditambah kartu "Verifikasi menunggu" dan FAB "Posting magang".
- Mahasiswa:
  - Connected group tab yang menjadi tablist asli dengan tabpanel dan navigasi panah (campus-admin-20).
  - Total per tab dan state di URL (campus-admin-04, campus-admin-14).
  - Di ≥1024, list-detail dengan bukti verifikasi tampil inline di pane.
    - **Deviasi U6:** list-detail mulai ≥1280, bukan ≥1024, sama dengan B.4, B.8 dan B.10. Di 1024–1279 rail masih memakan 88–264 px, sehingga tabel mahasiswa dan pane bukti tidak muat berdampingan. Di bawah 1280 detail terbuka di `Sheet` berjudul nama mahasiswa, dan `?selected` menambah entri history sehingga Back menutupnya. Menutup detail di halaman (X, Escape, overlay, atau keputusan di tab Menunggu) mengambil kembali entri itu, sehingga Back sesudahnya keluar dari daftar dan tidak membuka detail lagi. Detail yang dibuka dari tautan langsung tidak punya entri sendiri, jadi ditutup dengan mengganti URL.
    - Bukti tampil inline sebagai gambar. Berkas yang tidak bisa ditampilkan (misalnya PDF) diberi keterangan, dan tautan "Buka bukti di tab baru" selalu ada. URL presigned di-refetch tiap 4 menit karena kedaluwarsa dalam 5 menit, dan langsung di-refetch saat tab kembali aktif setelah URL basi (interval tidak berjalan di tab latar).

### B.14 Admin (tabel padat + detail pane)

```
┌ PageHeader Laporan · filter chips (URL) ─────────────────────────────┐
├──────────────────────────────────────────┬───────────────────────────┤
│ Tabel density compact (48px, ≥44 target)  │ Side sheet detached (16px)│
│ Tipe  Target                 Alasan  Umur │ Pratinjau target: judul   │
│ Job   "Backend Intern" ↗     Spam    2j  ◀│ lowongan, isi, pelapor    │
│ Review "Kantor bagus…" ↗     Kasar   5j   │ [Abaikan][Peringatan][Hapus]│
└──────────────────────────────────────────┴───────────────────────────┘
```

- Target laporan ditampilkan dengan label dan tautan (H-11, kontrak, lihat F.2).
- Moderasi lowongan menampilkan isi lowongan di pane, dan tombol "Setujui" baru aktif setelah pane dibuka (H-12).
- Log menampilkan email admin tersamarkan (campus-admin-08).
- Dialog destruktif punya "Batal" dan varian destructive, dan resolve tidak punya default tindakan (campus-admin-05, campus-admin-24).
- Tabel billing ditumpuk di compact (campus-admin-19). Chip organisasi menampilkan nama dan link profil (campus-admin-15, campus-admin-16).
- **Deviasi U6 (keputusan owner, 2026-11-26):**
  - Detail laporan dan pratinjau lowongan memakai `Sheet` di semua lebar, bukan pane tetap di samping tabel. Baris tetap memuat tombol "Tangani".
  - "Setujui" hanya ada di dalam pratinjau lowongan, bukan tombol baris yang baru aktif setelah pane dibuka. Tombol tandai dan hapus tetap di baris (keduanya membuka dialog beralasan). TC-UX-603 menguji versi ini.
  - Target `message` dan `company_review` diberi label generik per tipe. Tidak ada batch RPC ulasan yang sudah ada, dan admin tidak punya akses chat. Target yang terhapus atau gagal dimuat diberi keterangan, dan hanya path internal app yang dijadikan tautan.
  - Antrean laporan default "Menunggu"; "Semua" ditulis di URL sebagai `?status=all`.
  - Filter organisasi di moderasi lowongan dipasang dari tombol "Hanya organisasi ini" di pratinjau. Nama organisasi di baris membuka halaman publiknya, dan chip filter menampilkan nama, bukan UUID.
  - Filter log memakai email admin lengkap (`admin_email`), bukan ID admin. Kolom "ID admin" diganti "Email admin" yang tersamarkan. Admin yang sudah dihapus tetap bisa dicari lewat emailnya, dan email yang lebih panjang dari batas query Auth (100 karakter) dicari dengan 100 karakter pertamanya.
  - Antrean moderasi lowongan tetap default "Semua" (campus-admin-07 hanya diterapkan pada laporan, sesuai keputusan owner "default antrean laporan Menunggu"). Flag/hapus berlaku juga untuk lowongan yang sudah disetujui, dan journey Q1 serta stack admin memeriksa baris yang baru dihapus di daftar default. Diputuskan tetap "Semua" pada 2026-11-27 (owner menyerahkan keputusan workflow); bisa dibalik nanti dengan menyesuaikan journey tersebut.
  - Tabel billing: chip filter organisasi menampilkan nama atau label generik, bukan UUID (campus-admin-15). Nama organisasi di baris billing tetap memfilter, bukan membuka profil (campus-admin-16 ditunda), karena `AdminSubscription` dan `AdminTransaction` dari Payment tidak membawa slug organisasi; menambahkannya mengubah kontrak Payment di luar Owns U6.
  - Target laporan `job` hanya ditautkan bila lowongan listed dan `public`; halaman lowongan `campus_only` menjawab 404 untuk admin. Target `user` tanpa profil tetap menautkan halaman akun admin dengan label "Profil tidak tersedia".

### B.15 Auth & 404/500

- Auth ≥1024 memakai split layout:
  - kiri: panel brand dengan mosaik shape, display-hero, dan 3 value prop;
  - kanan: kartu form `rounded-shape-xl`.
- Compact memakai satu kolom.
- Fitur form: toggle tampilkan password dan checklist kekuatan live (auth-comms-05), `?role` dan `?next` diteruskan, label Syarat/Privasi dengan penanda tab baru (auth-comms-22).
- Pasca-registrasi menampilkan layar "Cek email kamu" dengan alamat tersamarkan dan tombol kirim ulang (auth-comms-04).
- Halaman 404/500 punya h1, ilustrasi, dan aksi Beranda/Cari/Kembali (design-system-10).

---

## C. Slice U1..U7

Semua slice mengikuti AGENTS §3 (kontrak → tes merah → kode → i18n → verifikasi → dokumen), dengan branch `slice/U<n>-<nama>`. Test ID memakai format baru **`TC-UX-<slice><nn>`** dan dipetakan ke UI-xx/NFR serta ID audit di TRACEABILITY. Tes lama (TC-NFR-302, TC-NFR-310, TC-NFR-807, keyboard-q3, journeys) **wajib tetap hijau tanpa dilemahkan**. Bila copy berubah, SRS/glosarium diubah di PR yang sama, lalu tes disesuaikan dengan penjelasan.

### U1: Design system, primitive & motion foundation
- **Tujuan:** fondasi visual dan pola interaksi bersama, tanpa mengubah layout halaman.
- **Menutup:**
  - UI-16 (teks baru), UI-17, UI-18, UI-19 (infrastruktur), UI-20.
  - T7, T9 (komponen), T10 (komponen), T11, T12 (glosarium + `state_*`), T13 (token/loader/skeleton), T15 (state components), T4 (pola).
  - Temuan: design-system-07, -08, -09, -11, -13, -14, -16, -21, campus-admin-10 (primitive), campus-admin-17, employer-21, public-23, auth-comms-01, auth-comms-03, public-16, campus-admin-23, seeker-22, campus-admin-21, design-system-17, auth-comms-19.
- **Owns:**
  - `apps/web/src/routes/layout.css`
  - `apps/web/src/lib/design/**` (tokens doc, `motion.ts`, `status-tone.ts`, `field.ts`, `shapes/**`)
  - `apps/web/src/lib/components/{state,shape,illustrations}/**`
  - `apps/web/src/lib/components/ui/**` (CLI add: `sheet`, `tooltip`, `toggle-group`, `breadcrumb`, `select`/`native-select` bila tersedia; ditambah penyesuaian varian button/input/badge/card/sonner)
  - `apps/web/messages/{id,en}.json` (kunci `state_*`, `common_*`)
  - `ai_docs/adr/0036-*.md`, `ai_docs/glossary-id.md`
- **Pekerjaan:**
  1. Token warna M3, semantik, dan pemetaan shadcn (A.2). Token shape, tipografi, elevation, state layer, focus, dan motion (A.3–A.6).
  2. Primitive:
     - Ukuran Button baru: default 40px (S), `lg` 56px (M), `xl` 96px khusus hero.
     - `max-sm:min-h-11` pada button, input, dan select di level varian.
     - Icon button 40px dengan target 48px. Chip X ≥24px dengan target 44px (employer-14).
     - Badge tone mengikuti `status-tone`. Toaster memakai `richColors` + `closeButton` + ikon per tipe.
  3. `Pager` bersama (`<nav aria-label="Halaman">`, bernomor, fokus dan scroll ke anchor) menggantikan `billing/Pager` dan `AdminPager`. Adopsinya per area. `NativeSelect`/`field.ts` menggantikan `profile/form.ts selectClass`.
  4. State components:
     - `Empty`/`ErrorState` mendapat prop `headingLevel` (default h2, bisa h3 di dalam section).
     - `Forbidden` mendapat prop `asPageHeading`.
     - `ErrorState` memetakan `error.code` ke pesan manusiawi, dengan `error.message` server tidak pernah ditampilkan.
     - Skeleton berbentuk konten: `Loading variant="list|card|detail|table"`, dengan `aria-busy` dilepas setelah selesai.
     - `SubmitError`: ringkasan error di dekat tombol, dengan fokus dan scroll.
     - Label loading per aksi: `Menghapus…`, `Mengirim…`, `Memblokir…`.
  5. Pola destruktif: `ConfirmAction` (dialog generik yang menyebut nama objek, varian destructive, Batal selalu ada) dan `undoToast(fn, 5s)` (commit tertunda di klien, tanpa backend).
  6. Shape: port `RoundedPolygon`/`customPolygon` beserta 14 shape (A.3), `ShapeClip`, `ShapeIcon`, `ShapeMorph`, `LoadingIndicator`, `ProgressShape`, dan 10 ilustrasi.
  7. Glosarium id: sapaan (menunggu F.3), CV (bukan Resume), Keahlian, Terbitkan, Perusahaan, Tagihan, Lamar cepat. Perbaikan `state_*`.
  8. Kalibrasi Spring Svelte terhadap kurva `linear()`, lalu hasilnya dicatat di ADR-0036.
- **Kontrak/backend:** tidak ada.
- **Dependensi baru:** tidak ada. Port Apache-2.0 bukan dependensi, tetapi wajib atribusi.
- **Tes:**
  - TC-UX-101: kontras semua pasangan role light/dark ≥4.5 (teks) dan ≥3 (batas kontrol/ikon). Vitest mem-parse `layout.css` dan mengonversi oklch→sRGB tanpa library.
  - TC-UX-102: path shape ternormalisasi 0..1 dan tertutup; resampling morph menghasilkan jumlah command yang sama.
  - TC-UX-103: preset motion dan fallback reduced-motion (unit).
  - TC-UX-104: komponen browser test (`*.svelte.test.ts`, vitest-browser-svelte sudah dikonfigurasi) untuk target sentuh ≥44px pada viewport 375.
  - TC-UX-105: level heading state components.
  - TC-UX-106: ErrorState tidak merender pesan server.
  - TC-UX-107: Pager (nav, aria-current, fokus).
  - TC-UX-108: lint copy (tidak ada sapaan terlarang di kunci produk id) dan kesamaan kunci (melengkapi TC-NFR-310).
- **Selesai bila:**
  - Semua halaman lama tampil dengan token baru tanpa regresi fungsi.
  - `pnpm lint/typecheck/test` hijau; a11y-q3 light/dark hijau; keyboard-q3 hijau.
  - Screenshot sebelum/sesudah untuk 6 halaman representatif.
- **Risiko:**
  - Perubahan radius dan ukuran button menggeser layout dan bisa memicu selector `.nth()` yang rapuh.
  - Tombol yang lebih tinggi menaikkan jumlah tab stop atau tinggi halaman.
  - Token surface yang berubah memicu axe contrast di komponen dengan warna mentah, sehingga emerald/amber harus dihapus di slice ini.
  - CSS bertambah; anggaran ≤ +15KB gz.

### U2: AppShell, navigasi & infrastruktur interaksi
- **Tujuan:** satu shell adaptif untuk semua peran, serta helper URL state, unsaved guard, dan transisi halaman.
- **Menutup:**
  - UI-04/05/06 (nav), UI-13, UI-19 (transisi halaman), NFR-308 (≤3 klik).
  - T1, T8, T2 (helper), T3 (util + LanguageSwitcher), T13 (splash, progress, VT).
  - Temuan: H-01, design-system-01/-02/-03/-04/-05/-06/-15/-20/-22, seeker-04, employer-01, auth-comms-21, public-11, campus-admin-09 (shell), campus-admin-18.
- **Owns:**
  - `apps/web/src/lib/components/shell/**`, `apps/web/src/lib/nav.ts`
  - `apps/web/src/routes/+layout.svelte`, `routes/{seeker,employer,campus,admin}/+layout.svelte`
  - `apps/web/src/lib/features/auth/AccountMenu.svelte`, `features/admin/AdminNav.svelte` (dihapus atau diganti)
  - `apps/web/src/lib/{url-state,unsaved}.svelte.ts`, `apps/web/src/app.html` (splash)
  - pesan `shell_*`/`nav_*`
- **Pekerjaan:**
  - AppShell (B.2): TopAppBar, NavRail (collapsible, grup, badge), NavBar plus sheet "Lainnya", FAB per peran, PageHeader, token `--header-h`/`--bottom-bar-h`.
  - `urlState({schema, replace})`: membaca dan menulis `searchParams` dengan `goto(…, {replaceState, keepFocus, noScroll})`, serta `backHref()` yang membawa query.
  - `unsavedGuard(tainted)`: `beforeNavigate` dengan cancel dan konfirmasi, ditambah `beforeunload`.
  - LanguageSwitcher: state busy, memakai guard sebelum reload.
  - `onNavigate` VT fade-through (B.2, A.6), indikator `navigating`, splash.
  - ThemeToggle tiga opsi (Terang/Gelap/Sistem) dalam satu tombol menu bernama "Ganti tema".
- **Kontrak/backend:** tidak ada.
- **Dependensi baru:** tidak ada.
- **Tes:**
  - TC-UX-201: menu per peran dan `aria-current` di chromium + mobile.
  - TC-UX-202: bottom bar compact (4 item + Lainnya, sheet dengan fokus terjebak, Esc).
  - TC-UX-203: rail ciut/buka tersimpan; CLS <0.1 setelah bootstrap.
  - TC-UX-204: di 320px header satu baris dan elemen sticky tidak tertutup (memakai `elementFromPoint`).
  - TC-UX-205: unit `urlState` dan `backHref`.
  - TC-UX-206: unit dan e2e guard.
  - TC-UX-207: VT dilewati pada load pertama dan saat `reducedMotion: 'reduce'`; progress bar muncul pada navigasi lambat.
  - TC-UX-208: setiap rute peran dapat dicapai ≤3 klik dari dasbor (NFR-308).
- **Selesai bila:**
  - keyboard-q3 (skip link, <60 stop ke Menu akun, Shift+Tab ke English, fokus tidak tertutup) hijau.
  - i18n-theme dan auth-journey hijau tanpa mengubah selector.
  - journeys + journeys-mobile hijau.
- **Risiko:**
  - Ini slice paling rawan e2e: strict-mode bila kontrol ganda, `main` harus tepat satu, nav harus di luar `main`.
  - Pindahnya nav publik di compact bisa memengaruhi `getByRole('navigation',{name:'Main'})` di mobile; tes itu harus dicek di proyek `mobile`.
  - VT menaikkan INP; mitigasinya durasi ≤250ms dan VT dibatalkan saat ada input.

### U3: Publik, funnel & auth
- **Tujuan:** landing ekspresif, funnel tamu ke pelamar yang utuh, dan layout pencarian serta detail lowongan.
- **Menutup:**
  - UI-01, UI-02, UI-03, UI-09, UI-10, UI-12, NFR-107/807 (LCP job detail), NFR-312.
  - T6, T2/T10 (publik), T12 (copy landing), T13 (landing), T15 (404/500).
  - Temuan: H-03, H-04, H-05, public-01..-27 (kecuali yang sudah di U1/U2), auth-comms-02, -04, -05, -16, -22, design-system-10, -19.
- **Owns:**
  - `apps/web/src/routes/{(marketing),(public),(auth)/{login,register,forgot-password,reset-password,verify-email,oauth},+error.svelte}/**`
  - `apps/web/src/lib/features/{jobs,organizations,reviews,blog,auth}/**`
  - pesan terkait
- **Pekerjaan:**
  - Landing (B.3), job search list-detail (B.4), detail dengan sticky CTA (B.5), auth split dan pasca-registrasi (B.15), 404/500.
  - ApplyPanel dan SaveJobButton untuk tamu. `withNext()` antara login dan register. `register?role=`. Hint OAuth soal usia dan peran (auth-comms-02).
  - Lowongan di profil organisasi bisa diklik dan ada "Lihat semua". Empty state memakai aksi (public-17).
  - Blog akhir artikel diberi CTA dan artikel terkait (dari list yang sudah ada, kategori sama). Bantuan diberi anchor per FAQ (public-19, kanal kontak menunggu F.4).
  - Ulasan dinaikkan dan syarat kelayakan tampil di hint sebelum submit (public-13, public-20). StarRating dengan label desimal dan null (public-21).
  - LCP job detail: `placeholderData` dari cache hasil pencarian (judul dan org langsung tampil), tanpa VT ke detail sampai terukur, dan font hanya subset latin.
- **Kontrak/backend:** tidak ada.
- **Dependensi baru:** tidak ada.
- **Tes:**
  - TC-UX-301: CTA dan kartu audiens landing.
  - TC-UX-302: tamu → Lamar → daftar → kembali ke lowongan (`next`).
  - TC-UX-303: `register?role=employer`.
  - TC-UX-304: sticky CTA terlihat di viewport pertama (mobile).
  - TC-UX-305: chip filter aktif dan gaji "5.000.000".
  - TC-UX-306: lowongan organisasi bisa diklik.
  - TC-UX-307: 404/500 dengan h1 dan aksi.
  - TC-UX-308: toggle password dan checklist.
  - TC-UX-309: layar cek email.
  - TC-UX-310: `?selected` list-detail dan Back.
  - TC-UX-311: halaman konten publik: tabel perbandingan harga, CTA dan artikel terkait blog, anchor bantuan, syarat undangan, fokus form ulasan.
  - TC-UX-312: semantik halaman auth: layout split, tautan tab baru, error field server diterjemahkan (auth-comms-03), fokus ke judul saat isi berganti.
  - TC-UX-313: paging yang bisa di-crawl (tautan `rel=prev/next`) di pencarian, blog, dan ulasan.
  - TC-UX-314: semantik lowongan: judul kartu h3 di bawah heading hasil, logo dekoratif di samping nama, badge Sponsor/Unggulan konsisten, chip filter tidak terpotong di 320px.
  - Rerun TC-NFR-807 dan Lighthouse untuk `/`, `/jobs`, dan detail.
- **Selesai bila:** semua tes di atas hijau. LCP detail ≤2.5s di Playwright; hasil Lighthouse dicatat jujur bila masih di atas.
- **Risiko:**
  - Prerender landing tidak boleh bergantung pada session.
  - Mosaik shape dan hero bisa menaikkan LCP.
  - Ubahan copy memengaruhi sekitar 96 `getByText` literal; daftar tes yang terdampak disusun lebih dulu.

### U4: Seeker & komunikasi
- **Tujuan:** dasbor gamifikasi, profil bernavigasi, lamaran dengan timeline, AI dan asesmen yang jujur, chat dan notifikasi.
- **Menutup:**
  - UI-04, UI-07, UI-08, FR-203 (tampilan), FR-409 (`last_seen`).
  - T2/T3/T4/T5/T9/T13 (seeker & chat).
  - Temuan: H-06, seeker-01..-23 (sisa), auth-comms-06..-15, -17, -18, -20.
- **Owns:**
  - `apps/web/src/routes/seeker/**`, `apps/web/src/routes/(auth)/{messages,notifications,account}/**`
  - `apps/web/src/lib/features/{profile,applications,saved,recommendations,assessments,ai,campus-affiliation,chat,notifications,account}/**`
  - `contracts/openapi/ai/assessments.yaml` (seeker-12)
- **Pekerjaan:**
  - B.6, B.7, B.8, B.12.
  - Konfirmasi hapus resume, video, dan keahlian dengan peringatan khusus resume utama atau keahlian terverifikasi (H-06).
  - `undoToast` untuk sembunyikan rekomendasi, hapus tersimpan, dan hapus notifikasi (seeker-18, auth-comms-18).
  - URL state untuk lamaran, tersimpan, riwayat AI, notifikasi, dan inbox.
  - Asesmen:
    - guard keluar, timer sticky di `--header-h`, peringatan waktu lewat teks dan live region (seeker-20);
    - pesan waktu habis baru tampil setelah submit selesai (seeker-10);
    - error di dekat tombol Kirim (seeker-11);
    - metadata durasi, jumlah soal, dan skor lulus ditampilkan sebelum mulai (kontrak).
  - AI: panel progres bertahap dengan LoadingIndicator dan teks tahap; riwayat tetap bisa dibuka (seeker-14).
  - Quick apply menyebut CV yang dipakai, draf surat dijaga, dan "Unggah CV" mengarah ke `#resumes?next` (seeker-13, seeker-17).
  - Video CV dengan pratinjau sebelum unggah dan aria-live yang di-throttle (seeker-19).
  - Navigasi notifikasi tidak bergantung pada tandai-dibaca (auth-comms-10). Tombol "Keluarkan" per perangkat diberi label kontekstual (auth-comms-17).
- **Kontrak/backend:** `GET /assessments/{id}` atau list ditambah `duration_seconds`, `question_count`, `pass_score`, bila field itu belum ada. Urutannya: OpenAPI → `pnpm gen` → handler AI service → tes Go conform.
- **Dependensi baru:** tidak ada (konfeti CSS).
- **Tes:**
  - TC-UX-401: jumlah bobot misi = `profile_completeness` untuk fixture seed.
  - TC-UX-402: perayaan hanya saat melewati ambang, tidak saat load, tanpa konfeti saat reduced-motion, dengan aria-live.
  - TC-UX-403: konfirmasi hapus resume, video, dan keahlian.
  - TC-UX-404: URL state dan Back untuk lamaran, tersimpan, notifikasi, dan inbox.
  - TC-UX-405: guard asesmen, timer tidak tertutup di 320px, peringatan non-warna.
  - TC-UX-406: chat (pemisah hari, `last_seen`, Enter coarse, cakupan aria-live).
  - TC-UX-407: undo toast.
  - TC-UX-408: anchor profil dan scrollspy.
  - TC-AI-<FR>: metadata asesmen (Go).
- **Selesai bila:** journeys seeker hijau di desktop dan mobile. Kontrak conform. id/en lengkap.
- **Risiko:**
  - Selisih rincian misi dari server, dengan fallback yang jujur.
  - Animasi angka yang menunda pembaruan `aria-live`.
  - Perubahan struktur chat bisa merusak tes S8/S14.

### U5: Employer
- **Tujuan:** dasbor status, ATS list-detail atau papan, editor stepper dengan pratinjau, talent, billing, dan organisasi.
- **Menutup:**
  - UI-05, UI-23, FR-338 (konfirmasi email status).
  - T2/T3/T4/T5/T9/T10/T12 (employer).
  - Temuan: H-02, H-07, H-08, H-09, employer-06..-23.
- **Owns:**
  - `apps/web/src/routes/employer/**`
  - `apps/web/src/lib/features/{jobs-manage,applicants,talent,analytics,billing,organization}/**` (rute campus yang memakai komponen bersama ikut teruji)
- **Pekerjaan:**
  - B.9, B.10, B.11.
  - Talent: panel filter berubah menjadi sheet di bawah lg, dengan model "Terapkan" yang konsisten (employer-13).
  - Billing: dialog ringkasan dampak saat ganti paket, dialog batal langganan yang spesifik, dan "Coba bayar lagi" (employer-10, employer-11).
  - Organisasi: konfirmasi hapus foto dan batal undangan, dialog keluarkan anggota yang menyebut email, penjelasan hak HR vs Rekruter, badge owner tunggal (employer-15, employer-16).
  - Pager (employer-20): halaman billing, lowongan, pelamar, dan talent memakai `Pager` bersama dengan fokus dan scroll ke daftar.
    - **Deviasi U5:** `features/billing/Pager.svelte` yang lama belum dihapus, karena `CampusStudentsPage` (U6, di luar Owns U5) masih memakainya. U6 menggantinya dengan `Pager` bersama.
  - Bulk bar ATS (§Z "floating toolbar"): kontrak punya `bulkUpdateApplicationStatus` (FR-339), jadi toolbar mengambang untuk pelamar terpilih dipakai, dan perubahannya juga melewati `StatusConfirmDialog` (TC-UX-502).
  - Funnel chart dengan label nilai dan persen konversi, serta penjelasan "—" (employer-19). Undangan kandidat menampilkan judul, kota, dan status lowongan (employer-22).
    - **Deviasi U5:** persen pada funnel adalah porsi dari total lamaran menurut status saat ini, bukan konversi antartahap. Kontrak analitik hanya memberi jumlah per status saat ini dan tidak menyimpan riwayat tahap, jadi konversi tahap ke tahap akan menjadi angka tebakan.
  - Copy employer mengikuti glosarium. Plural en memakai variant paraglide (employer-17, employer-18).
- **Kontrak/backend:** tidak ada (dasbor memakai `meta.total` yang sudah ada).
- **Dependensi baru:** tidak ada.
- **Tes:**
  - TC-UX-501: dasbor merender status dari data dan tidak memakai Empty generik.
  - TC-UX-502: konfirmasi perubahan status satuan.
  - TC-UX-503: URL state ATS, MyJobs, talent, dan analitik, serta `backHref` dari profil pelamar.
  - TC-UX-504: "Simpan & terbitkan" saat `tainted` dan guard.
  - TC-UX-505: Enter di SkillPicker dan CampusPicker.
  - TC-UX-506: PublishDialog retry dan kembali ke draf.
  - TC-UX-507: sheet filter talent.
  - TC-UX-508: konfirmasi foto dan undangan.
  - TC-UX-509: tampilan papan dengan pindah lewat menu dan konfirmasi.
  - TC-UX-510: menu FAB employer (§Z "FAB menu"): FAB tetap tautan "Buat lowongan", tombol menu membuka aksi cepat lain, dan urutan Tab mengikuti urutan baca. Di compact tombol menu ada di kiri FAB; dari 768 px tombol yang sama ada di rail, di samping FAB extended atau di bawah FAB rail yang diciutkan.
  - TC-UX-511: copy employer mengikuti glosarium ("kuota posting", "kredit posting") dan jamak en memakai variant (employer-17, employer-18).
- **Selesai bila:** journey employer hijau di desktop dan mobile.
- **Risiko:**
  - ApplicantsPage (548 baris) dan JobEditor (526 baris) adalah komponen terberat, jadi refactor dipecah per commit.
  - Pratinjau live editor bisa menaikkan INP; mitigasinya debounce 150ms.
  - Rute campus yang memakai komponen bersama wajib ikut dites.

### U6: Campus & admin
- **Tujuan:** area kampus yang lengkap dan moderasi admin berkonteks.
- **Menutup:**
  - UI-06, UI-11, FR-711..713 (moderasi yang bermakna).
  - T1 (campus), T2, T3 (CMS), T4 (dialog admin), T14, T15 (tab, label).
  - Temuan: H-10, H-11, H-12, campus-admin-04..-24.
- **Owns:**
  - `apps/web/src/routes/{campus,admin}/**`, `apps/web/src/lib/features/{campus,admin,cms}/**`
  - `contracts/openapi/admin/{reports,jobs,logs}.yaml`
  - `services/admin/**` (migrasi, query, handler)
  - Bila opsi F.2 memerlukannya: `contracts/proto`/events dan TDD §4.2 allowlist
- **Pekerjaan:**
  - B.13 dan B.14.
  - CMS: `unsavedGuard`, satu cara mengubah status, "Simpan & terbitkan", parent dipilih dengan picker judul alih-alih UUID (H-10, campus-admin-12).
  - KPI revenue menautkan ke transaksi dengan rentang bulan (campus-admin-06). Default antrean diseragamkan ke "Menunggu" (campus-admin-07). Pratinjau `formatIDR` untuk harga paket (campus-admin-13).
- **Kontrak/backend** (kontrak lebih dulu):
  - (1) `AdminReport` ditambah `target_label` dan `target_ref` (slug atau path), sesuai F.2.
  - (2) Item moderasi lowongan ditambah ringkasan isi (deskripsi, persyaratan), atau endpoint detail moderasi.
  - (3) Log audit ditambah `actor_email` tersamarkan dan filter berdasarkan email admin.
  - ERD, API.md, dan seed `services/admin/seeds/U6.sql` diperbarui.
  - **Deviasi U6 (opsi §Z P0-4 (d), keputusan owner):**
    - (1) Label dan tautan target diresolusi di server lewat batch RPC yang sudah ada: Job `GetJobSummaries` dan `GetOrganizationSummaries`, serta User `GetUserSummaries`. Pemanggilannya sekali per tipe target per halaman. Allowlist di TDD §4.2 dan API.md §13 diperbarui, dan Admin ditambah ke caller User (`FINDME_USER_GRPC_CALLER_TOKENS`, `FINDME_USER_GRPC_ADDR`). `AdminReport` juga mendapat `target_resolution` (`resolved`, `missing`, `generic`, `unavailable`), supaya lookup yang gagal tidak menggagalkan list. `OrganizationSummary` (proto) ditambah `slug`.
    - (2) Isi lowongan ditambahkan ke baris moderasi (`description`, `requirements`, `organization_slug` di `AdminJob` dan `GetAllJobs`), bukan endpoint detail terpisah.
    - (3) `actor_email` dibaca dari Auth `GetUser` per admin di halaman. Filter `admin_email` diresolusi lewat Auth `GetAllUsers` (role admin).
    - Tidak ada migrasi, perubahan ERD, maupun seed `U6.sql`, karena tidak ada kolom atau data baru. Tes migrasi roundtrip tidak berlaku.
- **Dependensi baru:** tidak ada.
- **Tes:**
  - TC-UX-601: nav campus, URL state mahasiswa, tabpanel dengan navigasi panah.
  - TC-UX-602: label dan tautan target laporan per tipe (e2e + Go conform).
  - TC-UX-603: "Setujui" baru aktif setelah pratinjau dibuka.
  - TC-UX-604: email admin di log.
  - TC-UX-605: guard CMS dan simpan & terbitkan.
  - TC-UX-606: dialog destruktif dengan Batal, destructive, dan tanpa default.
  - **Deviasi U6:**
    - TC-UX-603 menguji "Setujui" yang hanya ada di pratinjau (lihat deviasi B.14).
    - Tambahan dari audit: TC-ADMIN-701 untuk KPI pendapatan yang menautkan ke transaksi bulan ini (campus-admin-06), dan TC-ADMIN-718 untuk tabel billing yang bertumpuk di compact (campus-admin-19).
    - CMS: status hanya berubah lewat bar simpan sticky. Bar ini berisi split button "Simpan draf | Simpan & terbitkan" (atau "Simpan" untuk konten terbit) dan menu "Opsi simpan lainnya" ("Simpan & arsipkan", "Simpan sebagai draf"). Field status dan tombol "Terbitkan" terpisah dihapus.
    - CMS: setelah konten dihapus, editor kembali ke daftar CMS terakhir yang dikunjungi beserta filternya (`backHref('/admin/cms')`, sama dengan link kembali `PageHeader`, campus-admin-11), bukan ke `/admin/cms` tanpa filter. TC-ADMIN-720 diperbarui untuk aturan ini.
    - Resolve laporan: select tindakan diawali opsi kosong "Pilih tindakan" (nilai `""`) yang terpilih selama belum ada tindakan (TC-UX-606, campus-admin-05). Opsi ini bukan tindakan, jadi TC-ADMIN-715 memeriksa daftar tindakan laporan lowongan tanpa opsi kosong itu, ditambah nilai awal yang kosong.
    - Komponen CMS pindah dari `features/admin` ke `features/cms`. `features/billing/Pager.svelte` dihapus karena pemakai terakhirnya (daftar mahasiswa) beralih ke `components/patterns/Pager.svelte`. Ini perubahan minimal di luar Owns.
  - Tes IDOR/authz Q2 untuk endpoint yang berubah.
  - Migrasi Up/Down dengan roundtrip.
- **Selesai bila:** journey campus dan admin hijau, migrasi roundtrip hijau, conform hijau.
- **Risiko:**
  - Snapshot label bisa usang bila target diubah; ini diterima dan dicatat di ADR.
  - Ada potensi data pribadi di log, sehingga email harus disamarkan (AGENTS security).
  - Penambahan RPC lintas service (bila opsi b dipilih) membutuhkan perubahan allowlist.

### U7: Polish, konsistensi & audit ulang
- **Tujuan:** menutup sisa, memverifikasi seluruh 141 temuan, dan menjalankan ulang gate Q3.
- **Menutup:** T7 (sweep sisa `<button>`/`<input>` mentah), T12 (plural en, ejaan American, Log in), dan sisa Low. Kotak a11y dan vitals Q3 dijalankan ulang.
- **Owns:**
  - perbaikan kecil lintas `apps/web/src/lib/features/**` (diizinkan untuk slice polish dan dijelaskan di PR)
  - `tests/e2e/playwright.config.ts` (proyek `mobile-320`)
  - `ai_docs/ui-ux-audit-followup.md`
- **Pekerjaan:**
  - Proyek Playwright `mobile-320` (320×640) untuk 8 journey.
  - Sweep target sentuh, istilah, dan plural.
  - Ilustrasi untuk empty state yang belum memakainya.
  - Tabel penutupan 141 temuan dengan status fixed, deferred (beserta alasan), atau owner.
  - Lighthouse dan web-vitals ulang. Axe light/dark untuk semua halaman.
- **Tes:**
  - TC-UX-701: journeys di 320px.
  - TC-UX-702: tidak ada overflow horizontal di 320px untuk semua rute (`scrollWidth ≤ innerWidth`).
  - TC-UX-703: plural en dengan n=1.
  - TC-UX-704: anggaran bundle CSS/JS terhadap baseline U0 (`ai_docs/design/baseline.md`). Semula ≤ +15KB CSS gz dan ≤ +20KB JS gz. **Keputusan owner 2026-11-27 (ADR-0036 Amendment U7):** JS gz seluruh app ≤ baseline + 130 KB (773,7 → 903,7 KB) dan CSS gz ≤ baseline + 15 KB (23,2 → 38,2 KB), dikunci dan tidak boleh naik lagi. Script per halaman sebelum LCP dilacak terpisah di `baseline.md`. Setelah U6 JS 909,2 KB, sehingga U7 memangkas ≥ 5,5 KB tanpa membuang fitur (kode mati, komponen ganda seperti `AdminPager` vs `patterns/Pager`, data shape yang tidak dipakai, helper ganda, tabel statis besar).
  - Rerun TC-NFR-302/310/807.
- **Selesai bila:** semua proyek e2e hijau dua kali berturut-turut, dan laporan audit ulang tanpa High atau Medium terbuka (kecuali yang menunggu owner).
- **Risiko:** sweep yang terlalu luas menjadi scope creep, sehingga hanya temuan yang ada di audit atau tabel penutupan yang dikerjakan.

### C.8 Lampiran: ID temuan di luar tema → slice
- **U1:** design-system-07, -08, -09, -11, -13, -14, -16, -17, -21
- **U2:** design-system-02, -03, -04, -05, -06, -12 (bagian Pager/Select di U1), -15, -18 (bagian dasbor di U4/U5), -20, -22
- **U3:** public-01..-27, auth-comms-02, -04, -05, -16, -22, design-system-10, -19
- **U4:** seeker-01..-23, auth-comms-01 (penerapan), -03 (registrasi di U3), -06..-15, -17..-21
- **U5:** employer-01..-23
- **U6:** campus-admin-01..-24 (-10 primitive di U1)

---

## D. Pembaruan dokumen (di PR slice terkait)

| Dokumen | Perubahan | Slice |
|---|---|---|
| SRS §6.1 | **UI-16** diubah menjadi: "Design language FINDME Expressive berbasis Material Design 3 Expressive (shape, color roles, type scale, motion springs), teal primary, orange tertiary; ditranslasikan ke token Tailwind + shadcn-svelte (ADR-0036)" | U1 |
| SRS §6.1 | **UI-19** dipertegas: transisi halaman via View Transitions + `svelte/transition|animate|motion`, wajib menghormati `prefers-reduced-motion`, tanpa VT pada load pertama, ≤250ms | U1 |
| SRS §6.1 | **UI-26 (baru)**: AppShell adaptif, yaitu rail di ≥768 (collapsible, grup, badge) dan bottom bar 4+Lainnya di <768, satu shell untuk semua peran | U2 |
| SRS §6.1 | **UI-27 (baru)**: progres profil bergamifikasi dari `profile_completeness` (misi FR-203, tier, badge earned), dengan larangan streak, leaderboard, dan urgensi palsu (ADR-0038) | U4 |
| SRS §6.1 | UI-13 diberi catatan pemetaan window class (B.1). UI-02 diberi catatan list-detail di ≥1280 | U2/U3 |
| SRS UC-04 | Ambang 60% sesuai jawaban F.1 | U4 |
| ADR-0036 | M3 Expressive design language & token strategy: OKLCH statis, tanpa `@material/web`/MCU runtime, port shape Apache-2.0, kalibrasi spring, breakpoint tetap | U1 |
| ADR-0037 | Adaptive AppShell & navigation model: rail/bar, urutan DOM terkunci tes, `MediaQuery`, URL state helper, unsaved guard, kebijakan VT | U2 |
| ADR-0038 | Gamifikasi etis progres profil: aturan, data sumber, momen perayaan, reduced motion | U4 |
| TDD §7 | §7.6 Design system (token, shape, type, elevation, state), §7.7 App shell & navigasi, §7.8 Motion & view transitions (anggaran performa), §7.9 Pola interaksi (urlState, unsavedGuard, ConfirmAction/undoToast, error mapping, SubmitError). §7.3 dilengkapi `tw-animate-css`, `tailwind-variants`, `@fontsource-variable/*`. §4.2 allowlist bila F.2 memilih opsi (b) | U1/U2/U6 |
| API.md, ERD.md | Field asesmen (U4) dan admin reports/jobs/logs (U6) | U4/U6 |
| TODO.md | Seksi U1..U7 dengan format slice (FRs/UI, Depends on, Owns, Tasks, Done when). Graf: `Q3 --> U1 --> U2 --> U3 --> U4 --> U5 --> U6 --> U7 --> Q4`. §0.1 aturan 7 diklarifikasi: "ditambah via CLI; boleh dikustomisasi setelahnya" | U1 (seluruh seksi), lalu dicentang per slice |
| TRACEABILITY.md | Tabel baru **"UI requirements & UX audit"** dengan kolom `UI-xx | Slice | Test ID (TC-UX-*) | Audit IDs | Status`. Coverage summary ditambah U1..U7 | per slice |
| glossary-id.md (baru) | Sapaan dan istilah baku id/en | U1 |
| CURRENT_STATE, steps_done | Lewat skill `steps-done` di akhir setiap slice | per slice |

---

## E. Strategi verifikasi visual (setiap slice)

1. **Stack:** `pnpm dev:docker` (atau `pnpm infra:up` + `pnpm dev`), `pnpm db:reset && pnpm db:seed`, dengan akun seed untuk 4 peran.
2. **Matriks screenshot** (browser pane, halaman yang disentuh slice):
   - viewport 320×640, 768×1024, 1280×800;
   - light dan dark (`colorScheme`), id dan en untuk satu halaman per area;
   - state loading, empty, error, forbidden lewat seed atau network block;
   - artefak disimpan di folder scratch atau `tests/e2e/.artifacts/` (gitignored), dirangkum di steps_done dan PR.
3. **Motion:** rekam satu interaksi kunci (morph button, fade-through nav, perayaan). Ulangi dengan `reducedMotion: 'reduce'` dan pastikan hanya fade.
4. **Aksesibilitas:** `a11y-q3` (axe WCAG 2.2 AA, light/dark, *incomplete* dihitung gagal), `keyboard-q3`, cek manual Tab dan Shift+Tab di shell, serta pembaca layar ringan (NVDA) untuk nav, perayaan, dan chat.
5. **Performa:** `vitals` (TC-NFR-807, Pixel 7, CPU 4x) dan Lighthouse slow 4G untuk `/`, `/jobs`, detail lowongan di U1, U2, U3, U7. Bila nilai memburuk lebih dari 10% dari baseline, slice belum boleh dianggap selesai.
6. **E2E:**
   - `pnpm test:e2e -g "TC-UX-<n>"` untuk slice itu;
   - `journeys` + `journeys-mobile` untuk seluruh slice;
   - mulai U7, `mobile-320`.
7. **Regresi visual opsional** (bukan gate): `toHaveScreenshot` untuk 6 halaman kunci, hanya di dalam container Docker supaya font konsisten. Dipakai sebagai alat review, bukan assertion CI.
8. **Laporan jujur:** apa pun yang belum diukur atau masih merah ditulis eksplisit di PR dan steps_done.

---

## F. Pertanyaan terbuka untuk owner

1. **Ambang UC-04 "profil >60%"** (seeker-06, tier "Siap Melamar").
   - (a) Hanya tier UI dan hint direvisi menjadi "disarankan", tanpa blokir. **Rekomendasi.** Tidak mengubah kontrak dan tidak menghambat pelamar.
   - (b) Ditegakkan di backend apply: perubahan kontrak, ditambah job service yang butuh data completeness dari user service (RPC atau proyeksi baru).
   - (c) Ambang dihapus dari SRS.
2. **Konteks target laporan admin** (H-11).
   - (a) Snapshot `target_label` dan `target_ref` disimpan saat laporan dibuat (kolom baru di schema admin, dikirim oleh pembuat laporan). **Rekomendasi.** Cepat, tanpa RPC baru, aman bila target sudah terhapus.
   - (b) Lookup langsung lewat RPC baru ke job, user, dan chat (allowlist TDD §4.2 bertambah).
   - (c) Hanya tautan per tipe tanpa label.
3. **Sapaan di UI produk** (T12, menyentuh sekitar 96 tes literal).
   - (a) "kamu" di seluruh UI, termasuk employer, campus, dan admin. **Rekomendasi.** Konsisten dengan brand yang ramah dan dengan mayoritas copy saat ini (sekitar 63 vs 18 baris).
   - (b) "kamu" untuk publik dan seeker, "Anda" untuk employer, campus, dan admin.
4. **Konten nyata untuk landing dan Bantuan** (testimoni dan lowongan unggulan UI-01, kanal kontak public-19).
   - (a) Section ditampilkan hanya bila owner menyediakan konten atau kanal nyata; sebelum itu disembunyikan dan bagian "Cara kerja" yang diperkuat. **Rekomendasi.** Tidak ada testimoni karangan.
   - (b) Owner menyediakan konten sekarang (nama, kutipan, izin, email/WA support) untuk dimasukkan di U3.

---

## Z. Koreksi review (wajib, menimpa rancangan di atas)


**Verdict:** arah desain kuat dan sebagian besar setia ke M3 Expressive. Tapi ada **9 koreksi P0** yang bisa memerahkan tes yang sudah hijau, melanggar Owns, atau gagal secara teknis. Semuanya harus beres sebelum rencana dikunci.

## P0: wajib dikoreksi sebelum U1 dimulai

1. **ThemeToggle jadi menu tiga opsi akan merusak TC-UI-1203, TC-UI-1204 dan TC-NFR-302.**
   - Bukti: `tests/e2e/ui/i18n-theme.e2e.ts:87-130` dan `tests/e2e/stack/keyboard-q3.e2e.ts:179-193`. Tes mengklik tombol "Ganti tema" dan mengharapkan light↔dark langsung (Enter lalu Space). Tes juga mewajibkan tombol disabled sebelum hydrate.
   - Koreksi: tetap satu `button` toggle dengan nama "Ganti tema", ditambah tooltip status. Opsi "Sistem" dipindah ke Pengaturan.
   - Alternatif yang masih lolos tes: siklus terang→gelap→sistem. Secara UX ini kurang jelas.
2. **Nav publik "Main" yang dipindah ke sheet di compact akan merusak i18n-theme di proyek `mobile`.**
   - Proyek `mobile` memakai Pixel 7 (412px, compact) dan tes memanggil `getByRole('navigation',{name:'Main'}).getByRole('link',{name:'About'})`.
   - Koreksi: nav Main tetap terlihat di compact untuk halaman publik, misalnya sebagai baris gulir horizontal di bawah top bar. Sheet hanya untuk area peran.
3. **Owns tidak cocok dengan folder yang benar-benar ada di `apps/web/src/lib/features/`.**
   - Folder yang ada: `job-search`, `organization` (tunggal), `report`, `applications`, `saved`, `auth`. Folder `jobs`, `organizations`, `applicants`, `analytics`, `account` dan `campus-affiliation` tidak ada.
   - Konflik antar slice:
     - H-03 dan H-04 (U3) mengubah `features/applications/ApplyPanel.svelte` dan `features/saved/SaveJobButton.svelte`, padahal keduanya Owns U4.
     - `features/organization` dipakai bersama: `PublicOrganizationView` untuk H-05 di U3, sedangkan `MemberList` dan `PhotoGallery` di U5.
     - `SessionList.svelte` dan `ChangePasswordForm.svelte` ada di `features/auth` (U3), tetapi auth-comms-17 dijadwalkan di U4.
   - Koreksi: Owns ditulis per file untuk komponen lintas slice.
4. **Backend U6 salah asumsi.**
   - Opsi F.2(a), label yang "dikirim oleh pembuat laporan", bisa dipalsukan. Pelapor bisa memberi label menyesatkan ke moderator.
   - Schema admin hanya berisi `reports`, `moderation_logs`, `cms_content` dan `platform_stats`. Tidak ada data lowongan di sana.
   - RPC yang dibutuhkan sudah ada, tetapi belum masuk allowlist Admin (TDD §4.2 baris 169-171):
     - Job: `GetJobSummaries` (title + description) dan `GetOrganizationSummaries`.
     - User: `GetUserSummaries`.
     - Auth: `GetUser` (punya email, sudah di allowlist).
   - H-12 butuh perluasan `GetAllJobs` di `contracts/proto/findme/job/v1/moderation.proto` dan di job service.
   - Koreksi:
     - Tambah **opsi (d)**: resolusi label di server lewat batch RPC yang sudah ada, ditambah update allowlist di TDD dan API. Ini tanpa migrasi dan tanpa RPC baru.
     - Untuk target "pesan", admin tidak punya akses chat. Label generik saja, atau minta keputusan owner.
     - Owns U6 ditambah `contracts/proto/findme/job/v1/moderation.proto`, `services/job/**` (subdomain moderation saja) dan dokumen allowlist.
5. **Owns U4 tidak mencakup `services/ai/**`.**
   - Faktanya, `Assessment` di list (`assessments.yaml:192`) belum punya durasi, jumlah soal maupun skor lulus. Field itu hanya ada di session (`time_limit_minutes`) dan result (`pass_score`, `question_count`). Jadi perubahan kontrak memang perlu.
   - Koreksi:
     - Tulis tegas: OpenAPI → `pnpm gen` → handler dan query AI → tes conform + `go test -tags=integration`.
     - Ganti `TC-AI-<FR>` dengan FR asesmen yang konkret.
6. **Splash di `app.html` dengan "CSS inline patuh CSP hash" tidak akan jalan.**
   - Mode hash SvelteKit hanya meng-hash inline milik SvelteKit sendiri, bukan `<style>` manual di app.html. Ini dicek oleh `security-csp.e2e.ts`.
   - Splash juga menutupi halaman `(marketing)` yang di-prerender, sehingga LCP `/` memburuk dan `marketing-prerender.e2e.ts` terancam.
   - Koreksi:
     - Pakai `static/splash.css` dan JS eksternal, mengikuti pola `theme-init.js`.
     - Sembunyikan splash bila konten prerender ada, misalnya `body:has([data-prerendered]) .splash{display:none}`, atau tampilkan hanya di fallback SPA.
7. **U1 melanggar Owns.**
   - Penghapusan emerald/amber mentah menyentuh sekitar 10 file fitur.
   - U1 juga "menutup" temuan yang lokasi perbaikannya di slice lain: auth-comms-03 (register), public-16 (ReportButton/ReviewForm), campus-admin-23 (admin), seeker-22 (AnalysisResult) dan campus-admin-21 (UsersPage).
   - Koreksi: U1 hanya menyediakan infrastruktur, dan penutupan temuan dicatat di slice penerap. Kalau warna mentah harus hilang di U1 agar axe hijau, daftar file-nya ditulis eksplisit sebagai "minimal touch" di PR.
8. **Baseline "U0" dirujuk tapi tidak pernah didefinisikan.** Rujukannya ada di TC-UX-704 dan E.5 (regresi >10%).
   - Koreksi: commit pertama U1 menangkap baseline, yaitu ukuran bundle CSS/JS gz, Lighthouse, vitals Q3 dan screenshot. Hasilnya disimpan di `ai_docs/`.
9. **Gating pertanyaan F belum dikunci per slice.**
   - F.3 harus terjawab sebelum U1 (glosarium, TC-UX-108).
   - F.4 sebelum U3, F.1 sebelum U4, F.2 sebelum U6.
   - Ini perlu ditulis eksplisit di TODO.

## P1: cakupan audit yang terlewat atau hanya sebagian

**Temuan yang belum punya item pekerjaan:**
- **design-system-12:** string Inggris laten di `ui/pagination` dan `dialog-footer`.
- **public-16:** alasan laporan default "Spam". Yang ditutup baru label loading-nya.
- **public-13:** isian ulasan hilang saat ditolak karena kelayakan. Rencana baru menambah hint.
- **public-27:** copy undangan dan pratinjau peran di `(public)/invitations/accept`. Tidak ada item pekerjaan.
- **auth-comms-16:** CTA "Minta tautan baru" di reset-password dan verify-email. Baru ada di daftar "Menutup".
- **employer-08:** field durasi yang kondisional (hanya untuk magang) dan select mata uang dengan default IDR.
- **employer-14:** tab stop ganda di `LogoUpload`.
- **employer-21:** enum metode bayar belum diterjemahkan.
- **seeker-23:** `type=url` di BasicsForm dan label loading di AffiliationForm.
- **campus-admin-14:** reset untuk empty pencarian. **campus-admin-22:** label "Buka" yang kontekstual.

**Kesalahan lain di rencana:**
- **seeker-13:** `#resumes?next` salah urutan. Yang benar `/seeker/profile?next=…#resumes`, dan `#resumes` perlu masuk daftar ID yang dipertahankan di B.7.
- **UI-01 lowongan unggulan:** tidak perlu menunggu F.4, karena datanya sudah ada (badge Unggulan). Ambil lewat query klien setelah hydrate, dengan ruang dicadangkan agar CLS tetap 0. Yang menunggu F.4 cukup testimoni.
- **UI-09, UI-10, about dan legal:** "ditutup" di U3, tapi tidak ada rancangan layout di bagian B. Tambahkan B.x untuk pricing (kartu paket + tabel perbandingan) dan indeks blog.
- **Pemetaan duplikat:** B.9 menulis "H-07 dan employer-02", padahal keduanya isu yang sama. T6 di tabel cakupan memuat H-05, padahal H-05 adalah public-06 dan ada di luar T6. Tabel C.8 perlu dirapikan.

## P1: kepatuhan AGENTS.md

- **ID tes:** `TC-UX-<slice><nn>` menyimpang dari aturan `TC-<DOMAIN>-<FR>`. Konvensi ini perlu dicatat di header TRACEABILITY. Jangan memakai `TC-UI`, karena sudah dipakai untuk FR-12xx. TC-UX-208 sebaiknya diberi nama **TC-NFR-308**.
- **Tes harus merah dulu:** TC-UX-101 (kontras) kemungkinan langsung hijau pada token lama, karena token lama sudah AA. Tambahkan assertion untuk keberadaan role baru dan pasangan barunya supaya benar-benar merah lebih dulu.
- **Lokasi Pager dan ConfirmAction:** TODO §0.1 aturan 7 menyatakan `components/ui` hanya diisi lewat CLI shadcn. Taruh keduanya di `components/patterns/` atau `components/state/`, bukan di `ui/`.
- **Langkah proses yang belum tertulis:** `svelte-autofixer` untuk setiap komponen, tanya owner sebelum push atau buka PR (§9), isi deskripsi PR, integration tests untuk service yang disentuh di U4 dan U6 (ai, admin, job), dan seed `services/<svc>/seeds/U<n>.sql` hanya bila ada data baru.
- **Gamifikasi menduplikasi aturan bisnis FR-203 di frontend.** Bobot sudah eksplisit di SRS, tetapi klien butuh 5+ query (profil, pendidikan, pengalaman, skill, CV) dan rawan drift.
  - Rekomendasi: tambah kontrak `profile_completeness_items[]` di `contracts/openapi/user/profile-schemas.yaml`. Owns U4 lalu mencakup `services/user/**`.
  - Kalau owner menolak, TC-UX-401 harus memakai fixture TC-USER-203.

## P1: kelayakan teknis

- **WCAG 2.5.3 (Label in Name):** chip "ID" dengan nama aksesibel "Bahasa Indonesia" gagal, karena "id" tidak termuat di nama itu.
  - Koreksi: nama "ID · Bahasa Indonesia". Substring yang dipakai tes tetap cocok.
  - Switcher harus tetap `<a>`, karena tes memakai `role link`. State busy cukup lewat `aria-disabled`.
- **Axe dan animasi:** a11y-q3 menghitung *incomplete* sebagai gagal.
  - Opacity atau transform yang masih berjalan saat scan, VT, dan teks di atas mosaik shape atau panel auth akan memicu *incomplete*.
  - Aturan: tidak ada teks di atas shape atau SVG.
  - Helper a11y menunggu `document.getAnimations()` selesai. Ini menambah tunggu, bukan melemahkan tes.
- **`forced-colors` (Windows High Contrast):** pill indikator nav, state layer dan clip-shape hilang. Tambahkan outline untuk `aria-current` dan state selected di `@media (forced-colors: active)`.
- **Klaim "composited" salah.** `stroke-dashoffset` dan morph lewat atribut `d` sama-sama berjalan di main thread lewat paint.
  - Batasi jumlah loader aktif dan jeda yang offscreen (IntersectionObserver).
  - Hitung path shape saat build (skrip, lalu JSON yang di-commit), jangan kirim port RoundedPolygon ke runtime. Runtime cukup interpolasi morph, dan JS bisa turun beberapa KB.
- **Font:** LCP teks hero memakai PJS. Preload woff2 latin dan pakai fallback dengan metrik yang dicocokkan (`size-adjust` dan `ascent-override`), supaya swap font tidak menimbulkan CLS.
- **Token CSS:** `--header-h` dan `--bottom-bar-h` butuh nilai default sebelum ResizeObserver jalan, misalnya 64px.
- **Namespace Tailwind v4:**
  - Radius harus ditulis `--radius-shape-*` agar menjadi `rounded-shape-*`.
  - Durasi tidak punya namespace theme, jadi pakai `duration-(--dur-…)`.
  - `rounded-shape-full: calc(var(--h)/2)` butuh `--h` di setiap elemen. Lebih sederhana pakai px eksplisit per ukuran di `tv()`.
- **View Transition:**
  - `view-transition-name` hanya dipasang pada kartu yang diklik (di `onNavigate`), karena nama ganda membatalkan VT.
  - "Batal bila ada input" diimplementasikan lewat `skipTransition()`.
  - Selama VT berlangsung, pointer ke halaman terblokir. Ini masuk hitungan INP.
- **Kanban:** `animate:flip` tidak menganimasikan perpindahan antar kolom. Pakai `crossfade` (send/receive).
- **TC-UX-104:** hit area dari pseudo-element tidak terbaca oleh `boundingBox`. Ukur dengan `elementFromPoint` pada grid titik, atau tetapkan min-size di elemen itu sendiri.
- **`undoToast` dengan commit tertunda:**
  - Commit langsung dijalankan saat `beforeNavigate` atau `visibilitychange`.
  - Tulis semantiknya: bila tab ditutup sebelum commit, aksi tidak dijalankan. Itu arah yang aman.
  - Semantik ini juga dites.
- **Admin "Setujui aktif setelah pane dibuka":** tombol disabled tidak bisa difokus dan membingungkan. Lebih baik "Setujui" hanya ada di dalam pane.

## P2: urutan dan risiko

- Pertimbangkan **U5 sebelum U4**. U5 menutup 4 High (H-02, H-07, H-08, H-09), U4 hanya 1 (H-06). Keputusan ada di owner, karena urutan sudah dikunci.
- Blast radius U1 sangat besar: ukuran Button naik dari 32px ke 40px di semua halaman. Wajibkan commit bertahap (token, primitive, shape/motion) dan diff screenshot 6 halaman per commit.
- Copy hero landing yang berubah di U3 memengaruhi `HERO_EN` di i18n-theme. Ubah SRS dan glosarium dulu di PR yang sama, lalu sesuaikan tes dengan penjelasan.
- Penghapusan AdminNav di U2 menyentuh `features/admin` milik U6. Ini sah sebagai minimal touch asal dicatat di PR.

## Kreativitas dan kesetiaan ke M3 Expressive

**Yang sudah kuat dan jelas bukan re-skin:**
- library shape dengan morph;
- marker timeline berbentuk shape per tahap;
- skala display;
- token spring dengan kalibrasi;
- layout kanonik list-detail dan supporting pane;
- gamifikasi yang jujur.

**Yang belum ada, dan ini ciri khas Expressive:**
- **Split button:** "Simpan draf | Terbitkan ▾" di editor lowongan dan CMS.
- **FAB menu:** untuk employer, berisi Buat lowongan, Undang kandidat dan Undang rekan.
- **Floating toolbar:** untuk bulk bar ATS dan aksi editor, menggantikan bar sticky biasa.
- **Carousel multi-browse:** untuk Rekomendasi dan lowongan unggulan di landing.
- **Search view:** search bar di mobile yang mengembang menjadi layar penuh berisi riwayat dan pencarian tersimpan.
- **Segmented list:** daftar berkelompok dengan sudut luar 16px dan sudut dalam 4px, untuk pengaturan dan list pelamar.
- **Animasi axis `wght` font variabel:** PJS mendukung 200–800, bisa dipakai pada label nav yang terpilih dan saat tombol ditekan.
- **Momen sukses "Lamaran terkirim":** ini momen konversi inti dan belum punya perayaan. Usulan: morph Circle→SoftBurst ditambah ringkasan "Apa selanjutnya" (U3/U4).
- **Satu signature moment per area kerja** employer, campus dan admin. Di luar itu, area kerja tetap memakai motion standard.