# Riset Material Design 3 Expressive & inventaris kode (2026-11-25)

> Bahan mentah riset untuk ai_docs/design/findme-expressive.md. Fakta bersumber URL di tiap bagian.

## shape

**Riset M3 Shape (scale corner, pemetaan komponen, shape library, morph, implementasi web, ide untuk FINDME)**

Halaman m3.material.io tidak bisa dibaca karena SPA (yang terambil hanya `<title>`). Jadi semua angka di bawah diambil dari token resmi `material-components/material-web` (`tokens/versions/latest/sass`) dan source atau dokumen `androidx.compose.material3`. Klaim yang hanya dari pihak ketiga atau dari perhitungan saya sendiri diberi tanda.

### 1. Corner radius scale (`md.sys.shape.corner.*`)
Sumber: https://raw.githubusercontent.com/material-components/material-web/main/tokens/versions/latest/sass/_md-sys-shape.scss

| Token | Nilai |
|---|---|
| `corner-none` | 0px |
| `corner-extra-small` | 4px (varian `-top` = `4px 4px 0 0`) |
| `corner-small` | 8px |
| `corner-medium` | 12px |
| `corner-large` | 16px (varian `-top` 16 16 0 0, `-start` 16 0 0 16, `-end` 0 16 16 0) |
| `corner-large-increased` | 20px (baru di Expressive) |
| `corner-extra-large` | 28px (varian `-top` 28 28 0 0) |
| `corner-extra-large-increased` | 32px (baru) |
| `corner-extra-extra-large` | 48px (baru) |
| `corner-full` | 9999px. Catatan di source: "Use for: Badge, Buttons, Icon buttons, Sliders, Switches, Search bar" |

Ada juga token `corner-value-*` (angka mentah tanpa varian sisi). Di Compose namanya `Shapes.extraSmall`, `small`, `medium`, `large`, `largeIncreased`, `extraLarge`, `extraLargeIncreased`, `extraExtraLarge`. Tiga yang terakhir ditambahkan di material3 1.5.0. Default dari dokumen Compose:
- extraSmall dipakai menu, select, autocomplete, snackbar, text field.
- small dipakai chip.
- medium dipakai card dan small FAB.
- large dipakai FAB, extended FAB, navigation drawer.
- extraLarge dipakai large FAB.

Sumber: https://developer.android.com/reference/kotlin/androidx/compose/material3/Shapes

### 2. Pemetaan komponen ke level shape (token material-web latest)

**Button (Expressive, 5 ukuran).** Pola untuk semua ukuran:
- `container.shape.round` = full
- `container.shape.square` = level tertentu
- `pressed.container.shape` = level lebih kecil, jadi saat ditekan button tampak mengencang
- `selected.container.shape.round` = level square
- `selected.container.shape.square` = full

Artinya button toggle bertukar bentuk antara bulat dan kotak saat selected.

| Ukuran | Tinggi | Padding | Ikon | Square | Pressed |
|---|---|---|---|---|---|
| xsmall | 32px | 12px | 20px | medium (12) | small (8) |
| small | 40px | 16px | 20px | medium | small |
| medium | 56px | 24px | 24px | large (16) | medium |
| large | 96px | 48px | 32px | extra-large (28) | large |
| xlarge | 136px | 64px | 40px | extra-large | large |

Motion pressed corner memakai `md.comp.button.pressed.container.corner-size.motion.spring.*`, yang mengarah ke `spring-fast-spatial`. Sumber: `_md-comp-button.scss` dan `_md-comp-button-{xsmall,small,medium,large,xlarge}.scss` di folder token yang sama.

**Icon button medium:** 56px, round = full, square = large, pressed = medium, selected round = large, selected square = full (`_md-comp-icon-button-medium.scss`).

**Button group:**
- Standard small: between-space 12px, tinggi 40px. Item yang ditekan melebar `pressed.item.width.multiplier` 15% dengan spring fast-spatial, dan tetangganya menyempit.
- Connected small: container full, inner corner = small (8px), inner corner saat pressed = extra-small (4px), inner corner saat selected = 50%, gap 2px.

Sumber: `_md-comp-button-group-standard-small.scss` dan `_md-comp-button-group-connected-small.scss`.

**FAB:**
- FAB: 56px, large (16px).
- Medium FAB: 80px, large-increased (20px), ikon 28px.
- Large FAB: 96px, extra-large (28px), ikon 36px.

Sumber: `_md-comp-fab*.scss`.

**Card:** elevated card = medium (12px) (`_md-comp-elevated-card.scss`).

**Chip:** filter chip tinggi 32px, small (8px).

**Dialog:** extra-large (28px).

**Sheet:**
- Bottom sheet docked = extra-large-top (28 28 0 0). Saat minimized = none.
- Side sheet detached = large, docked = none, docked modal = large-start.

**Nav bar:** tinggi 64px, container none, active indicator full (pill) 56×32px, jarak ikon ke label 4px. Sumber: `_md-comp-nav-bar.scss` dan `_md-comp-nav-bar-item-vertical.scss`.

**Text field:** filled = extra-small-top (4 4 0 0), tinggi 56px (token tingginya ditandai deprecated).

**Menu:**
- Baseline: extra-small.
- Expressive (`md.comp.menus`): container large (16), container inactive small, item extra-small, item selected medium, first/last item medium dengan inner corner extra-small, gap 2px, menu horizontal full.

**Search:** search bar 56px full, docked search view extra-large, full-screen search view none.

**List Expressive:** container large. Item bertambah bulat sesuai state: extra-small, lalu medium saat hovered, lalu large saat focused, pressed, selected, atau dragged. Segmented gap 2px, avatar full, leading image small (`_md-comp-list.scss`).

**Lainnya:**
- Snackbar extra-small.
- Floating toolbar full, tinggi 64px, between-space 4px, leading/trailing 8px.
- Loading indicator container 48px full, active indicator 38px.

### 3. Prinsip pemakaian
- Fungsi shape menurut Compose: "Shapes direct attention, identify components, communicate state, and express brand." (https://developer.android.com/reference/kotlin/androidx/compose/material3/Shapes)
- Pedoman Wear M3 Expressive: corner bisa dibulatkan atau dipertajam untuk shape-morphing pada list dan state button. Corner shape dipakai "to enable variety, distinction, and relationship between container shapes". Container yang dikelompokkan memakai layout fleksibel untuk membangun hierarki. (https://developer.android.com/design/ui/wear/guides/get-started/design-language)
- Shape morphing disebut "foundational pillar" untuk fluid motion. Button berubah shape dan ukuran untuk efek springy dan untuk kontras antar state (misalnya play dan pause, confirm dan cancel). (https://android-developers.googleblog.com/2025/08/introducing-material-3-expressive-for-wear-os.html)
- Riset Google tentang Expressive: lima elemen (shape, color, size, motion, containment) "draw attention to what matters". Elemen kunci ditemukan hingga 4× lebih cepat. Pengguna 45+ setara dengan pengguna muda. 87% responden usia 18–24 lebih memilih desain expressive. Peringatan dari riset yang sama: layout yang "haphazard" dan memecah pola menurunkan usability. (https://design.google/library/expressive-material-design-google-research)
- Kontras dan tension yang terbaca dari token:
  - Pressed mengencang (contoh medium: full ke 12px).
  - Selected bertukar antara round dan square.
  - Item yang aktif dibuat lebih bulat (list dan menu).
  - Inner corner kecil dipasang di samping outer corner penuh pada connected group dan menu first/last, sehingga terbentuk asimetri yang disengaja.
  - Corner per sisi (`-top`, `-start`, `-end`) dipakai untuk elemen yang menempel ke tepi layar.
- Ringkasan pihak ketiga yang tidak resmi menyarankan morph dipakai seperlunya untuk penekanan khusus, misalnya circle berubah menjadi burst saat sesuatu selesai. (https://skills.sh/shelbeely/shelbeely-agent-skills/material-design-3-shape)

### 4. Shape library (35 shape, `MaterialShapes`, material3 1.5.0, experimental)
Sumber: https://developer.android.com/reference/kotlin/androidx/compose/material3/MaterialShapes. Semua shape berbentuk `RoundedPolygon` yang sudah dinormalisasi ke kotak satuan.

Daftar lengkap: Circle, Square, Slanted, Arch, Fan, Arrow, SemiCircle, Oval, Pill, Triangle, Diamond, ClamShell, Pentagon, Gem, Sunny, VerySunny, Cookie4Sided, Cookie6Sided, Cookie7Sided, Cookie9Sided, Cookie12Sided, Ghostish, Clover4Leaf, Clover8Leaf, Burst, SoftBurst, Boom, SoftBoom, Flower, Puffy, PuffyDiamond, PixelCircle, PixelTriangle, Bun, Heart.

Parameter konstruksi dari `MaterialShapes.kt` (androidx-main, Apache 2.0, https://raw.githubusercontent.com/androidx/androidx/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/MaterialShapes.kt). Angka ini bisa langsung di-port:
- Konstanta rounding: cornerRound15/20/30/50/100 = `CornerRounding(0.15 / 0.2 / 0.3 / 0.5 / 1.0)`.
- Circle: `circle(numVertices=10)`.
- Square: `rectangle(1, 1, rounding=0.3)`.
- Sunny: `star(8, innerRadius=0.8, rounding=0.15)`.
- Cookie7Sided: `star(7, 0.75, 0.5)` lalu diputar −90°.
- Cookie9Sided: `star(9, 0.8, 0.5)` lalu diputar −90°.
- Cookie12Sided: `star(12, 0.8, 0.5)` lalu diputar −90°.
- Triangle: `RoundedPolygon(3, rounding=0.2)` lalu diputar −90°.
- Oval: circle di-scale (1, 0.64) lalu diputar −45°.
- Arch: 4 vertex dengan rounding [1, 1, 0.2, 0.2] lalu diputar −135°.
- SemiCircle: rectangle 1.6×1 dengan rounding [0.2, 0.2, 1, 1].
- Shape lain (Pill, Gem, Clover4Leaf/8Leaf, Flower, Burst/SoftBurst, Boom/SoftBoom, Puffy, Heart, Pixel*) memakai `customPolygon(points, reps, mirroring)`. Contohnya Clover4Leaf: reps 4, mirror, titik (0.5, 0.074) dan (0.725, −0.099) dengan rounding 0.476. Burst: reps 12. SoftBurst: reps 10. Boom: reps 15.

Loading indicator Expressive (https://raw.githubusercontent.com/androidx/androidx/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/LoadingIndicator.kt):
- Indeterminate melakukan morph berurutan melalui 7 shape: SoftBurst, Cookie9Sided, Pentagon, Pill, Sunny, Cookie4Sided, Oval.
- Interval morph 650ms. Rotasi global 360° per 4666ms (linear). Sudut bertambah 90° setiap kali satu morph selesai. Spring morph: damping 0.6, stiffness 200.
- Determinate: Circle (diputar 18°) berubah menjadi SoftBurst sesuai progress 0 sampai 1.

### 5. Cara kerja shape morph
Sumber: https://developer.android.com/develop/ui/compose/graphics/draw/shapes
- `CornerRounding(radius, smoothing)`:
  - smoothing 0 = satu cubic busur lingkaran.
  - smoothing di atas 0 (maksimal 1) = 3 cubic, yaitu busur di tengah dan dua kurva "flanking" yang menyambung ke sisi.
- `Morph(start, end).toPath(progress 0..1)`. Library mencocokkan fitur (corner dan edge) antara dua polygon, lalu menginterpolasi kurva cubic. Library ini tidak ditujukan untuk path arbitrer (misalnya ikon play ke pause), hanya untuk polygon ber-rounding.
- Contoh tombol yang morph saat ditekan memakai `spring(dampingRatio=0.4, stiffness=Medium)`. Contoh avatar morph tanpa henti memakai tween 2000ms linear reverse dan rotasi 6000ms.

Spring MotionScheme:

| Spring | Expressive (Compose `ExpressiveMotionTokens.kt`) | Standard (material-web `_md-sys-motion.scss`) |
|---|---|---|
| default spatial | damping 0.8 / stiffness 380 | 0.9 / 700 |
| fast spatial | 0.6 / 800 | 0.9 / 1400 |
| slow spatial | 0.8 / 200 | 0.9 / 300 |
| effects (default/fast/slow) | 1.0 / 1600, 3800, 800 | 1.0 / 1600, 3800, 800 |

Untuk spring fast-spatial Expressive (0.6/800), estimasi waktu settle hasil hitungan saya (bukan dari sumber): ω ≈ 28.3 rad/s, sehingga settle ≈ 4/(ζω) ≈ 235ms. Kalau perlu durasi CSS tetap, pakai sekitar 250–350ms.

Easing dan durasi (material-web):
- `emphasized-decelerate` = cubic-bezier(0.05, 0.7, 0.1, 1)
- `emphasized-accelerate` = cubic-bezier(0.3, 0, 0.8, 0.15)
- `standard` = cubic-bezier(0.2, 0, 0, 1)
- Durasi: short1–4 = 50/100/150/200ms, medium1–4 = 250–400ms, long1–4 = 450–600ms, extra-long1–4 = 700–1000ms.

### 6. Implementasi di web (diurutkan dari yang paling aman)
1. **`border-radius` dengan custom property** untuk scale dan morph button. Contoh: `--md-sys-shape-corner-medium: 12px`. Transisi `border-radius` didukung semua browser. Untuk button state:
   - default `full`
   - `:active` ke token pressed
   - `[aria-pressed=true]` atau selected ke token square
   Ini memenuhi morph pressed/selected M3 tanpa library.
   - Catatan: transisi dari 9999px ke 12px terlihat terlambat. Pakai `calc(height/2)` (misalnya 28px untuk 56px) sebagai nilai "full" supaya interpolasinya mulus.
   - Spring bisa didekati dengan easing CSS `linear()` yang berisi sampel kurva spring.
2. **SVG `<clipPath clipPathUnits="objectBoundingBox">`** dengan path yang dinormalisasi ke rentang 0..1. Ini cocok karena MaterialShapes memang sudah normalized. Dukungan browser universal dan responsif. Path bisa dibuat sekali saat build lewat script yang meng-port `RoundedPolygon`/`customPolygon` (algoritmanya sekitar 1 file). Hasilnya disimpan sebagai konstanta string path, jadi tidak perlu dependency runtime.
3. **CSS `clip-path: shape(...)`**: responsif dengan unit %. Didukung Chrome/Edge 135+ dan Safari 18.4+. Firefox tercatat di caniuse mulai 148, tapi data antar sumber tidak konsisten. Pakai `@supports (clip-path: shape(from 0 0, line to 1px 1px))` dan fallback ke opsi 2. (https://developer.chrome.com/blog/css-shape, https://caniuse.com/mdn-css_types_basic-shape_shape)
4. **CSS `corner-shape`** (`round | squircle | scoop | bevel | notch | superellipse(k)`; squircle = superellipse(2)): hanya Chromium 139+. Safari dan Firefox belum mendukung. Cocok untuk progressive enhancement di card, avatar, atau hero lewat `@supports (corner-shape: squircle)`, dengan fallback `border-radius` biasa. (https://caniuse.com/mdn-css_properties_corner-shape_squircle, https://frontendmasters.com/blog/understanding-css-corner-shape-and-the-power-of-the-superellipse/)
5. **Morph shape library di web.** `clip-path` path()/shape() hanya bisa diinterpolasi CSS jika jumlah dan jenis command-nya sama. Ada dua cara:
   - (a) Saat build, sampling kedua shape ke jumlah cubic yang sama (misalnya 64 segmen, dimulai dari sudut yang sama). Setelah itu transisi atau animasi CSS bisa langsung jalan.
   - (b) Interpolasi di JS, mengatur `d` pada `<path>` SVG per frame. Nilai progress digerakkan oleh `Spring` dari `svelte/motion` (bawaan Svelte 5, jadi tidak menambah dependency). Parameter stiffness/damping Svelte memakai skala berbeda dari Compose, jadi perlu dikalibrasi secara visual.

   Saya belum menemukan port JS resmi dari androidx graphics-shapes. Yang ada hanya port Dart (https://pub.dev/documentation/androidx_graphics_shapes/1.6.1/). Library morph pihak ketiga dianggap dependency baru, jadi wajib ada justifikasi sesuai AGENTS.md §5.
6. **Selalu**:
   - Hormati `prefers-reduced-motion`: morph dan rotasi diganti crossfade atau tanpa animasi.
   - Shape tidak boleh menjadi satu-satunya penanda state. Tetap sertakan teks, ikon, dan atribut ARIA.
   - Saat memakai clip-path, outline fokus akan ikut terpotong. Taruh ring fokus di elemen pembungkus.

### 7. Ide konkret untuk portal lowongan (FINDME)
- **Logo dan avatar perusahaan.** Default memakai `corner-medium`/`large` (logo tidak terpotong). Perusahaan terverifikasi atau featured diberi clip Cookie9Sided atau Clover4Leaf. Fallback inisial (tanpa logo) memakai shape deterministik dari hash ID perusahaan, dipilih dari set kurasi 6 shape (Cookie7Sided, Cookie9Sided, Clover4Leaf, Pentagon, Gem, Puffy) dengan warna tonal container. Hasilnya konsisten dan setiap perusahaan punya identitas visual.
- **Avatar kandidat:** circle (list avatar = full). Saat profil 100% lengkap atau "Open to work", avatar morph satu kali ke SoftBurst atau Sunny, meniru pola determinate loading Circle ke SoftBurst.
- **Progress kelengkapan profil:** determinate indicator yang morph Circle ke SoftBurst sesuai persentase. Di 100%, efek "burst" sekali, diiringi teks persentase dan label.
- **Badge skill:** chip dengan `corner-small` (8px) sesuai spec. Skill yang cocok dengan lowongan diberi ikon kecil berbentuk Sunny/Flower 16–20px di posisi leading, bukan dengan mengubah bentuk chip, supaya chip tetap konsisten. Filter chip yang selected bisa morph corner 8px ke 16px dengan spring fast-spatial (ini ekstensi, bukan token resmi chip).
- **Kartu lowongan:** mengikuti pola list Expressive: rest medium (12), hover large (16), pressed atau selected large-increased (20), dengan transisi `border-radius`. Gunakan corner asimetris untuk label "Baru" atau "Urgent" di pojok kartu: kartu berpojok `large-start`, badge berpojok `full`.
- **Tombol "Lamar" atau CTA utama:** button medium/large, default full, saat ditekan menjadi `corner-medium`/`large`. Tombol simpan/bookmark berupa toggle icon button: saat selected bertukar round ke square (large) dengan warna filled.
- **Segmented filter** (Magang / Full-time / Remote): connected button group dengan outer full, inner 8px, inner 4px saat pressed, inner 50% saat selected, gap 2px.
- **Loading state:** loading indicator 48px yang menjalankan urutan 7 shape (650ms per morph, rotasi 4666ms). Skeleton kartu memakai `corner-medium`.
- **Empty state** (lowongan tidak ditemukan, belum ada lamaran): komposisi 2–3 shape besar (Puffy, Arch, Cookie12Sided) dalam tonal surface container, ditambah ilustrasi atau ikon di dalam salah satunya. Gerakan idle lambat diperbolehkan, dimatikan saat reduced-motion.
- **Hero landing (marketing, prerender):** grid "shape mosaic" berisi foto atau ilustrasi yang di-clip Arch, Pill, SemiCircle, Cookie12Sided, dan ClamShell dengan ukuran berbeda. Satu shape besar memakai `corner-extra-extra-large` (48px) atau squircle (`corner-shape`) sebagai container headline dan search bar (full, 56px). Jumlah shape ekspresif per viewport dibatasi supaya tidak "haphazard" (peringatan dari riset Google).
- **Timeline status lamaran:** setiap tahap diberi marker shape berbeda (misalnya Dikirim = Circle, Ditinjau = Pentagon, Interview = Clover4Leaf, Diterima = SoftBurst), selalu disertai label teks. Saat status berubah, marker morph ke shape tahap baru.
- **Dialog dan sheet:** dialog extra-large (28). Bottom sheet filter di mobile memakai extra-large-top. Side sheet detail lowongan di desktop memakai detached large.

### Sumber lain yang dipakai
- https://developer.android.com/reference/kotlin/androidx/compose/material3/LoadingIndicatorDefaults
- https://raw.githubusercontent.com/androidx/androidx/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/ExpressiveMotionTokens.kt
- https://raw.githubusercontent.com/material-components/material-web/main/tokens/versions/latest/sass/_md-sys-motion.scss
- https://web-platform-dx.github.io/web-features-explorer/features/shape-function
- https://pub.dev/packages/material_expressive (port Flutter tidak resmi, menyebut 35 MaterialShapes ditambah morphing)

### Catatan keterbatasan
- Teks prinsip resmi di m3.material.io (overview-principles, shape-morph) tidak bisa diambil, jadi prinsip "tension/kontras/asimetri" di atas saya simpulkan dari token dan pedoman Wear Expressive.
- Angka "35 shape" cocok dengan jumlah properti `MaterialShapes` (35). Klaim tekstual "35 new shapes" hanya ditemukan di snippet pencarian dan port Flutter.

---

## color-type

# Riset M3 Color, Typography, Elevation dan State Layer untuk FINDME

Palet teal/oranye di bawah saya hitung sendiri dengan porting algoritma HCT (CAM16 + L*) dari material-color-utilities (MCU), lewat `node -` di stdin. Tidak ada paket yang diinstal dan tidak ada file yang ditulis. Validasinya: seed baseline M3 `#6750A4` menghasilkan tone40 = `#6750A4`, tone90 = `#E9DDFF` (resminya `#EADDFF`), dan palet error tone40 = `#BA1A1A` / tone90 = `#FFDAD6`, sama dengan Theme Builder. Akurasinya kira-kira ±1 per kanal hex. Tone 99 untuk hue berchroma tinggi kurang akurat (oranye/error t99 keluar `#FCFCFC`, MCU kemungkinan `#FFFBFF`).

Halaman m3.material.io tidak terbaca (SPA, hanya judul yang keluar), jadi semua fakta di bawah diambil dari source code resmi.

## 1. Color

### 1a. Tone per role (MCU spec 2021, default `DEFAULT_SPEC_VERSION = '2021'`)
Sumber: [color_spec_2021.ts](https://raw.githubusercontent.com/material-foundation/material-color-utilities/main/typescript/dynamiccolor/color_spec_2021.ts), [dynamic_scheme.ts](https://raw.githubusercontent.com/material-foundation/material-color-utilities/main/typescript/dynamiccolor/dynamic_scheme.ts).

Format: tone light / tone dark, lalu contrastCurve (low, normal, medium, high).

**Primary, secondary, tertiary, error** (polanya sama untuk keempatnya)
| Role | Tone light / dark | contrastCurve |
|---|---|---|
| X | 40 / 80 | (3, 4.5, 7, 7) |
| onX | 100 / 20 | (4.5, 7, 11, 21) |
| XContainer | 90 / 30 | (1, 1, 3, 4.5) |
| onXContainer | 30 / 90 | (3, 4.5, 7, 11) |

- `onXContainer` light sekarang tone **30**, bukan 10 seperti spec lama.
- `inversePrimary` = 80 / 40.
- Fixed roles bernilai sama di light dan dark:

| Fixed role | Tone |
|---|---|
| XFixed | 90 |
| XFixedDim | 80 |
| onXFixed | 10 |
| onXFixedVariant | 30 |

**Surface**
| Role | Light | Dark |
|---|---|---|
| surface, background | 98 | 6 |
| surfaceDim | 87, curve (87, 87, 80, 75) | 6 |
| surfaceBright | 98 | 24, curve (24, 24, 29, 34) |
| surfaceContainerLowest | 100 | 4, curve (4, 4, 2, 0) |
| surfaceContainerLow | 96, curve (96, 96, 96, 95) | 10, curve (10, 10, 11, 12) |
| surfaceContainer | 94, curve (94, 94, 92, 90) | 12, curve (12, 12, 16, 20) |
| surfaceContainerHigh | 92, curve (92, 92, 88, 85) | 17, curve (17, 17, 21, 25) |
| surfaceContainerHighest | 90, curve (90, 90, 84, 80) | 22, curve (22, 22, 26, 30) |

**Neutral dan neutral-variant**
| Role | Tone light / dark | contrastCurve |
|---|---|---|
| onSurface | 10 / 90 | (4.5, 7, 11, 21) |
| surfaceVariant | 90 / 30 | – |
| onSurfaceVariant | 30 / 80 | (3, 4.5, 7, 11) |
| outline | 50 / 60 | (1.5, 3, 4.5, 7) |
| outlineVariant | 80 / 30 | (1, 1, 3, 4.5) |
| inverseSurface | 20 / 90 | – |
| inverseOnSurface | 95 / 20 | – |
| shadow, scrim | 0 | – |
| surfaceTint | 40 / 80 | – |

**Spec 2025 (opsional, phone).** Surface: dark 4 / dim 4 / bright 18 / cLowest 0 / cLow 6 / c 9 / cHigh 12 / cHighest 15. Light (hue selain kuning): 98 / 87 / 98 / 100 / 96 / 94 / 92 / 90. Sumber: [color_spec_2025.ts](https://raw.githubusercontent.com/material-foundation/material-color-utilities/main/typescript/dynamiccolor/color_spec_2025.ts).

### 1b. Contrast levels
`contrastLevel` berkisar -1..1: **0 = standard, 0.5 = medium, 1.0 = high**, dan -1 = minimum ([dynamic_scheme.ts](https://raw.githubusercontent.com/material-foundation/material-color-utilities/main/typescript/dynamiccolor/dynamic_scheme.ts)). `ContrastCurve.get()` melakukan lerp low→normal pada [-1, 0), normal→medium pada [0, 0.5), medium→high pada [0.5, 1), lalu `high` untuk ≥1 ([contrast_curve.ts](https://raw.githubusercontent.com/material-foundation/material-color-utilities/main/typescript/dynamiccolor/contrast_curve.ts)). Untuk role foreground, angka curve adalah **rasio kontras target** terhadap background; untuk surface, angkanya **tone**.

### 1c. Palet per variant
- **TONAL_SPOT 2021:** primary (hue seed, chroma 36); secondary (hue seed, 16); tertiary (hue+60°, 24); neutral (hue seed, 6); neutralVariant (hue seed, 8).
- **Error:** fallback hue 25, chroma 84.
- **TONAL_SPOT 2025 (phone):** primary chroma 32 di light dan 26 di dark; tertiary 28 dengan hue rotasi piecewise; neutral 5; neutralVariant 5×1.7.

Sumber: [@poupe/material-color-utilities dynamic_scheme.js](https://app.unpkg.com/@poupe/material-color-utilities@0.3.6/files/dynamiccolor/dynamic_scheme.js), changelog chroma 40→36 di [pub.dev](https://pub.dev/packages/material_color_utilities/changelog). CorePalette lama (non-content): a1 = max(48, C), a2 = 16, a3 = hue+60 / 24, n1 = 4, n2 = 8, error = 25/84 ([core_palette.ts](https://raw.githubusercontent.com/material-foundation/material-color-utilities/main/typescript/palettes/core_palette.ts)).

### 1d. Palet FINDME (hitungan HCT saya)
**Seed:**
| Seed | Hue | Chroma | Tone |
|---|---|---|---|
| Teal `#0F766E` | 188.40 | 36.47 | 44.50 |
| Oranye `#F97316` | 46.41 | 69.99 | 63.72 |

**Skema yang saya pakai ("custom core colors", seperti Theme Builder saat key color di-override):**
- primary = HCT teal (h 188.4, c 36.5). Chroma ini kebetulan hampir sama dengan TONAL_SPOT (36), jadi hasilnya identik ±1.
- secondary = h 188.4, c 16
- tertiary = HCT oranye (h 46.4, c 70)
- neutral = c 6, neutralVariant = c 8
- error = 25/84

Sebagai pembanding, TONAL_SPOT murni memberi tertiary hue+60 = biru keabuan (`#47617A` / `#CEE5FF`), bukan oranye. Karena itu tertiary harus di-override dengan oranye.

**Tonal palette** (tone 0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 95, 99, 100):
- **primary:** `#000000 #00201D #003733 #00504A #006A63 #27847C #479E96 #64BAB0 #80D5CB #9CF2E8 #B2FFF5 #F2FFFC #FFFFFF`
- **secondary:** `#000000 #051F1D #1C3532 #324B48 #4A6360 #627C78 #7B9692 #96B1AC #B1CCC8 #CCE8E3 #DAF7F2 #F2FFFC #FFFFFF`
- **tertiary:** `#000000 #341100 #552100 #783200 #9D4300 #C55600 #EC6A06 #FF8D4B #FFB690 #FFDBCA #FFEDE6 (t99 ≈ #FFFBFF) #FFFFFF`
- **neutral:** `#000000 #161D1C #2B3231 #414847 #59605E #727877 #8B9290 #A6ADAB #C1C8C6 #DDE4E2 #ECF2F0 #F7FEFB #FFFFFF`
- **neutralVariant:** `#000000 #141D1C #293231 #3F4947 #56605F #6F7977 #899391 #A3ADAB #BEC9C6 #DAE5E2 #E9F3F0 #F4FEFC #FFFFFF`
- **error:** `#000000 #410002 #690004 #93000A #BA1A1A #DE3730 #FF5449 #FF897D #FFB4AB #FFDAD6 #FFEDEA (t99 ≈ #FFFBFF) #FFFFFF`

**Role, standard contrast** (OKLCH dihitung dari hex):
| Role | Light | Dark |
|---|---|---|
| primary | `#006A63` oklch(0.472 0.082 186.9) | `#80D5CB` oklch(0.816 0.084 186.1) |
| onPrimary | `#FFFFFF` | `#003733` oklch(0.303 0.053 186.9) |
| primaryContainer | `#9CF2E8` oklch(0.904 0.085 186.5) | `#00504A` oklch(0.388 0.068 186.2) |
| onPrimaryContainer | `#00504A` | `#9CF2E8` |
| inversePrimary | `#80D5CB` | `#006A63` |
| primaryFixed / FixedDim | `#9CF2E8` / `#80D5CB` | sama |
| onPrimaryFixed / FixedVariant | `#00201D` / `#00504A` | sama |
| surfaceTint | `#006A63` | `#80D5CB` |
| secondary | `#4A6360` oklch(0.479 0.030 187.1) | `#B1CCC8` oklch(0.824 0.030 185.8) |
| onSecondary | `#FFFFFF` | `#1C3532` |
| secondaryContainer | `#CCE8E3` oklch(0.909 0.030 183.7) | `#324B48` |
| onSecondaryContainer | `#324B48` | `#CCE8E3` |
| secondaryFixed / Dim / on / onVariant | `#CCE8E3` / `#B1CCC8` / `#051F1D` / `#324B48` | sama |
| tertiary | `#9D4300` oklch(0.495 0.136 47.3) | `#FFB690` oklch(0.836 0.099 48.4) |
| onTertiary | `#FFFFFF` | `#552100` |
| tertiaryContainer | `#FFDBCA` oklch(0.917 0.046 46.8) | `#783200` oklch(0.408 0.112 47.7) |
| onTertiaryContainer | `#783200` | `#FFDBCA` |
| tertiaryFixed / Dim / on / onVariant | `#FFDBCA` / `#FFB690` / `#341100` / `#783200` | sama |
| error | `#BA1A1A` oklch(0.506 0.193 27.7) | `#FFB4AB` |
| onError | `#FFFFFF` | `#690004` |
| errorContainer | `#FFDAD6` | `#93000A` |
| onErrorContainer | `#93000A` | `#FFDAD6` |
| surface / background | `#F4FBF8` oklch(0.982 0.008 168.8) | `#0E1514` oklch(0.188 0.011 185.6) |
| surfaceDim | `#D5DBD9` | `#0E1514` |
| surfaceBright | `#F4FBF8` | `#343A39` |
| surfaceContainerLowest | `#FFFFFF` | `#090F0E` |
| surfaceContainerLow | `#EFF5F3` | `#161D1C` |
| surfaceContainer | `#E9EFED` | `#1A2120` |
| surfaceContainerHigh | `#E3EAE7` | `#252B2A` |
| surfaceContainerHighest | `#DDE4E2` | `#303635` |
| onSurface / onBackground | `#161D1C` oklch(0.223 0.010 185.9) | `#DDE4E2` |
| surfaceVariant | `#DAE5E2` | `#3F4947` |
| onSurfaceVariant | `#3F4947` | `#BEC9C6` |
| outline | `#6F7977` | `#899391` |
| outlineVariant | `#BEC9C6` | `#3F4947` |
| inverseSurface | `#2B3231` | `#DDE4E2` |
| inverseOnSurface | `#ECF2F0` | `#2B3231` |
| shadow / scrim | `#000000` | `#000000` |

**Rasio kontras WCAG yang sudah diverifikasi** (light / dark):
| Pasangan | Light | Dark |
|---|---|---|
| primary / onPrimary | 6.48 | 7.71 |
| primaryContainer / onPrimaryContainer | 7.25 | 7.25 |
| tertiary / onTertiary | 6.49 | 7.70 |
| tertiaryContainer / onTertiaryContainer | 7.20 | 7.20 |
| error / onError | 6.46 | 7.72 |
| surface / onSurface | 16.31 | 14.32 |
| surface / onSurfaceVariant | 8.87 | 10.88 |
| surface / primary | 6.17 | 10.83 |
| surface / outline | 4.28 | 5.85 |
| surface / outlineVariant | 1.62 | 1.99 |

outlineVariant hanya untuk dekorasi, bukan untuk batas kontrol yang wajib 3:1.

**Temuan penting untuk brand:**
- Oranye brand `#F97316` setara tone ≈64 (t65 = `#FD761A`). Teks putih di atasnya hanya **2.80:1 (gagal AA)**. Dengan tone10 `#341100` hasilnya 6.11:1, dengan hitam 7.49:1. Jadi CTA oranye "brand-exact" harus memakai teks gelap (`#341100`). Kalau tombol oranye butuh teks putih, pakai `tertiary` `#9D4300` (6.49:1).
- Teal brand `#0F766E` (tone 44.5) dengan teks putih = 5.47:1, lolos AA. Ini hampir sama dengan primary t40 `#006A63`, t45 = `#12776F`.

**Tone surface untuk medium/high contrast:**
| Mode | Medium | High |
|---|---|---|
| Light | surfaceDim `#C1C8C6`, cLow `#EFF5F3`, c `#E3EAE7`, cHigh `#D8DEDC`, cHighest `#CCD3D1` | dim `#B4BAB8`, cLow `#ECF2F0`, c `#DDE4E2`, cHigh `#CFD6D4`, cHighest `#C1C8C6` |
| Dark | bright `#3F4644`, cLowest `#040808`, cLow `#181F1E`, c `#232928`, cHigh `#2D3433`, cHighest `#383F3E` | bright `#4B5150`, cLowest `#000000`, cLow `#1A2120`, c `#2B3231`, cHigh `#363D3B`, cHighest `#414847` |

Untuk role foreground di medium/high, tone-nya diselesaikan solver DynamicColor agar mencapai rasio curve (misalnya onSurface 11:1 di medium, 21:1 di high). Ini **belum saya hitung**. Untuk implementasi, sebaiknya generate offline sekali dengan MCU lalu commit sebagai CSS statis. Itu butuh justifikasi dependency atau ADR, atau cukup skrip sekali jalan yang tidak di-ship.

**Spec 2025, dark surface** dari palet neutral ini: t4 `#090F0E`, t6 `#0E1514`, t9 `#141B1A`, t12 `#1A2120`, t15 `#212726`, t18 `#272D2C`.

## 2. Typography

### 2a. Type scale M3
Sumber: [material-web _md-sys-typescale.scss](https://raw.githubusercontent.com/material-components/material-web/main/tokens/versions/v0_192/_md-sys-typescale.scss) dan [Compose TypeScaleTokens.kt](https://raw.githubusercontent.com/androidx/androidx/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/TypeScaleTokens.kt). Weight: regular 400, medium 500, bold 700 ([_md-ref-typeface.scss](https://raw.githubusercontent.com/material-components/material-web/main/tokens/versions/v0_192/_md-ref-typeface.scss)).

| Style | Size / line-height (px) | rem | Weight | Tracking | Emphasized weight |
|---|---|---|---|---|---|
| display-large | 57 / 64 | 3.5625 / 4 | 400 | -0.25px | 500 |
| display-medium | 45 / 52 | 2.8125 / 3.25 | 400 | 0 | 500 |
| display-small | 36 / 44 | 2.25 / 2.75 | 400 | 0 | 500 |
| headline-large | 32 / 40 | 2 / 2.5 | 400 | 0 | 500 |
| headline-medium | 28 / 36 | 1.75 / 2.25 | 400 | 0 | 500 |
| headline-small | 24 / 32 | 1.5 / 2 | 400 | 0 | 500 |
| title-large | 22 / 28 | 1.375 / 1.75 | 400 | 0 | 500 |
| title-medium | 16 / 24 | 1 / 1.5 | 500 | 0.15px | 700 |
| title-small | 14 / 20 | 0.875 / 1.25 | 500 | 0.1px | 700 |
| body-large | 16 / 24 | 1 / 1.5 | 400 | 0.5px | 500 |
| body-medium | 14 / 20 | 0.875 / 1.25 | 400 | 0.25px | 500 |
| body-small | 12 / 16 | 0.75 / 1 | 400 | 0.4px | 500 |
| label-large | 14 / 20 | 0.875 / 1.25 | 500 | 0.1px | 700 |
| label-medium | 12 / 16 | 0.75 / 1 | 500 | 0.5px | 700 |
| label-small | 11 / 16 | 0.6875 / 1 | 500 | 0.5px | 700 |

- Display, headline dan title-large memakai font "Brand"; sisanya font "Plain".
- Emphasized = ukuran sama, weight naik satu tingkat. Di Compose, komentar source masih menyebutnya "TODO update with the generated tokens", jadi belum final dari generator token.
- material-web hanya punya `label-*-weight-prominent: bold`.
- Konteks M3 Expressive (Mei 2025): blog Wear OS menyatakan Expressive "embraces the versatility of variable fonts" dengan sumbu weight dan width ([Android Developers Blog](https://android-developers.googleblog.com/2025/08/introducing-material-3-expressive-for-wear-os.html), [Wear design language](https://developer.android.com/design/ui/wear/guides/get-started/design-language)). Riset Expressive: 46 studi, 18.000+ partisipan ([design.google](https://design.google/library/expressive-material-design-google-research), [Dezeen](https://dezeen.com/2025/05/28/google-ushers-in-age-of-expressive-interfaces-with-material-design-update/)).

### 2b. Pemetaan ke Plus Jakarta Sans (SRS UI-17: Plus Jakarta Sans, fallback Inter)
Fakta: file `PlusJakartaSans[wght].ttf` plus Italic, axis `wght` **200–800**, subset latin dan latin-ext ([google/fonts METADATA.pb](https://raw.githubusercontent.com/google/fonts/main/ofl/plusjakartasans/METADATA.pb)).

Yang berikut ini **rekomendasi saya, bukan token M3:**
- **Brand dan plain sama-sama Plus Jakarta Sans.** Weight 400/500/700 dipakai apa adanya; emphasized naik ke 600/700.
- **Display dan headline:** PJS geometris dan agak lebar, jadi tracking `-0.02em` (display) dan `-0.01em` (headline) lebih rapat daripada M3. Sebagai perbandingan, M3 display-large -0.25px/57px = -0.0044em.
- **Hero display (tipografi besar):** M3 tidak mendefinisikan ukuran di atas 57px.
  - Hero mobile→desktop: `font-size: clamp(2.25rem, 1.5rem + 3.2vw, 3.5625rem)` (display-small→display-large), weight 700–800, line-height ≈ 1.1, `text-wrap: balance`.
  - Untuk hero "expressive" ekstra: sampai 4.5–6rem (72–96px) di ≥1280px, weight 800, tracking -0.03em.
- **Angka statistik besar:** gunakan display-medium/large emphasized (weight 700–800), `font-variant-numeric: tabular-nums` (dukungan fitur `tnum` di PJS **belum diverifikasi**), label-medium di bawahnya dengan warna onSurfaceVariant.
- **Body:** body-large 16/24 untuk konten panjang (deskripsi lowongan), body-medium 14/20 untuk UI padat (kartu, tabel).

## 3. Elevation dan state layers

**Level elevation:** 0 / 1 / 3 / 6 / 8 / 12 dp untuk level 0–5 ([Compose ElevationTokens.kt](https://raw.githubusercontent.com/androidx/androidx/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/ElevationTokens.kt), [material-web _md-sys-elevation.scss](https://raw.githubusercontent.com/material-components/material-web/main/tokens/versions/v0_192/_md-sys-elevation.scss)).

**Shadow.** Rumus material-web: key shadow dengan opacity 0.3 dan ambient shadow dengan opacity 0.15 ([_elevation.scss](https://raw.githubusercontent.com/material-components/material-web/main/elevation/internal/_elevation.scss)). Nilai yang saya hitung dari rumus `clamp()` tersebut:
| Level | box-shadow |
|---|---|
| 1 | `0 1px 2px rgb(0 0 0/.3), 0 1px 3px 1px rgb(0 0 0/.15)` |
| 2 | `0 1px 2px …/.3, 0 2px 6px 2px …/.15` |
| 3 | `0 1px 3px …/.3, 0 4px 8px 3px …/.15` |
| 4 | `0 2px 3px …/.3, 0 6px 10px 4px …/.15` |
| 5 | `0 4px 4px …/.3, 0 8px 12px 6px …/.15` |

**Tonal elevation.** M3 terutama memakai tonal overlay; warna overlay berasal dari primary ([developer.android.com M3](https://developer.android.com/develop/ui/compose/designsystems/material3)). Rumus Compose `surfaceColorAtElevation`: `alpha = (4.5·ln(dp+1) + 2)/100` dari `surfaceTint`, ditumpuk di atas `surface` ([ColorScheme.kt](https://raw.githubusercontent.com/androidx/androidx/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/ColorScheme.kt)). Hasilnya 1dp 5.12%, 3dp 8.24%, 6dp 10.76%, 8dp 11.89%, 12dp 13.54%.

Saran untuk web: pakai role `surfaceContainer*` sebagai pengganti overlay tint, dan shadow hanya untuk elemen yang mengambang (menu, dialog, FAB, sticky bar).

**State layers** (opacity warna "on-" di atas container):
| State | Opacity |
|---|---|
| hover | 0.08 |
| focus | 0.10 |
| pressed | 0.10 |
| dragged | 0.16 |

Sumber: [Compose StateTokens.kt](https://raw.githubusercontent.com/androidx/androidx/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/StateTokens.kt). material-web v0_192 masih memakai focus dan pressed **0.12** ([_md-sys-state.scss](https://raw.githubusercontent.com/material-components/material-web/main/tokens/versions/v0_192/_md-sys-state.scss)). Saya sarankan ikut Compose (0.10) karena itu yang terbaru.

Opacity disabled 38% (konten) dan 12% (container) adalah konvensi umum M3, tapi **tidak diverifikasi di sesi ini**.

Contoh implementasi CSS: `color-mix(in oklab, var(--md-sys-color-on-primary) 8%, var(--md-sys-color-primary))`.

## 4. Sumber tambahan
- [M3 Compose design systems](https://developer.android.com/develop/ui/compose/designsystems/material3)
- [Flutter SchemeTonalSpot](https://api.flutter.dev/flutter/package-material_color_utilities_scheme_scheme_tonal_spot/SchemeTonalSpot-class.html)
- [material_dynamic_colors.ts](https://raw.githubusercontent.com/material-foundation/material-color-utilities/main/typescript/dynamiccolor/material_dynamic_colors.ts) (di `main` saat ini mendelegasikan ke `color_spec_2026.js`, sedangkan nilai di atas dari spec 2021 yang masih menjadi default `DynamicScheme`)

Tidak ada file proyek yang dibuat atau diubah.

---

## motion-nav

# Riset M3: Motion, Navigation, Komponen, Layout (untuk FINDME web SPA)

Catatan sumber: m3.material.io adalah SPA. WebFetch hanya mengembalikan judul halaman (`/components/navigation-bar/guidelines`) atau 404 (`/foundations/layout/applying-layout/window-size-classes`). Halaman blog M3 Expressive juga tidak bisa dibaca isinya. Karena itu fakta di bawah diambil dari source token resmi: material-web, androidx Compose material3, dan MDC-Android docs/source. Klaim yang hanya berasal dari sumber sekunder diberi tanda **[sekunder]**.

Singkatan URL:
- **MW** = `https://raw.githubusercontent.com/material-components/material-web/main/tokens/versions/v0_192/`
- **CT** = `https://raw.githubusercontent.com/androidx/androidx/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/`
- **CM** = `https://raw.githubusercontent.com/androidx/androidx/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/`
- **MDC** = `https://raw.githubusercontent.com/material-components/material-components-android/master/`

---

## 1. MOTION

### 1.1 Easing tokens (sumber: MW `_md-sys-motion.scss`, CT `MotionTokens.kt`; isinya identik)

| Token | CSS |
|---|---|
| `--md-sys-motion-easing-emphasized` | `cubic-bezier(0.2, 0, 0, 1)` (versi web) |
| emphasized-decelerate | `cubic-bezier(0.05, 0.7, 0.1, 1)` |
| emphasized-accelerate | `cubic-bezier(0.3, 0, 0.8, 0.15)` |
| standard | `cubic-bezier(0.2, 0, 0, 1)` |
| standard-decelerate | `cubic-bezier(0, 0, 0, 1)` |
| standard-accelerate | `cubic-bezier(0.3, 0, 1, 1)` |
| legacy | `cubic-bezier(0.4, 0, 0.2, 1)` |
| legacy-decelerate | `cubic-bezier(0, 0, 0.2, 1)` |
| legacy-accelerate | `cubic-bezier(0.4, 0, 1, 1)` |
| linear | `cubic-bezier(0, 0, 1, 1)` |

**Emphasized di Android adalah path 2 segmen**, bukan satu cubic-bezier. Path-nya `M 0,0 C 0.05,0 0.133333,0.06 0.166666,0.4 C 0.208333,0.82 0.25,1 1,1` (MDC `docs/theming/Motion.md`). Saya sampling path ini menjadi CSS `linear()` (dihitung sendiri, perkiraan):

```
linear(0, .003 2%, .013 4%, .030 6%, .056 8%, .093 10%, .146 12%, .222 14%, .400 16.7%, .586 19%, .674 21%, .732 23%, .773 25%, .840 30%, .883 35%, .912 40%, .951 50%, .973 60%, .987 70%, .995 80%, 1 100%)
```

### 1.2 Duration tokens (MW, CT `MotionTokens.kt`)

| Grup | Token dan nilai |
|---|---|
| short | short1=50, short2=100, short3=150, short4=200ms |
| medium | medium1=250, medium2=300, medium3=350, medium4=400ms |
| long | long1=450, long2=500, long3=550, long4=600ms |
| extra-long | xl1=700, xl2=800, xl3=900, xl4=1000ms |

Tabel pattern di MDC Motion.md menulis long1=300ms, dan itu bertentangan dengan tabel token di file yang sama (450ms). Yang dipakai adalah token source.

### 1.3 Spring physics M3 Expressive (`MotionScheme`)

Sumber: CT `ExpressiveMotionTokens.kt`, CT `StandardMotionTokens.kt`, MDC Motion.md (spring attrs).

| Spring | Expressive (damping / stiffness) | Standard (damping / stiffness) |
|---|---|---|
| fastSpatial | 0.6 / 800 | 0.9 / 1400 |
| defaultSpatial | 0.8 / 380 | 0.9 / 700 |
| slowSpatial | 0.8 / 200 | 0.9 / 300 |
| fastEffects | 1.0 / 3800 | 1.0 / 3800 |
| defaultEffects | 1.0 / 1600 | 1.0 / 1600 |
| slowEffects | 1.0 / 800 | 1.0 / 800 |

**Arti spatial dan effects** (https://developer.android.com/reference/kotlin/androidx/compose/material3/MotionScheme):
- **Spatial** untuk animasi yang mengubah shape atau bounds: posisi, ukuran, scale.
- **Effects** untuk animasi yang tidak mengubah bounds: warna dan alpha. Effects menjamin gerak yang "non-spatial" (tanpa overshoot).

**Arti expressive dan standard** (sumber yang sama):
- **Expressive** adalah skema yang direkomendasikan untuk elemen menonjol dan "hero interactions".
- **Standard** untuk elemen utilitarian dan interaksi yang berulang, dengan rasa gerak "linear".

**Fast, default, slow** (MDC Motion.md):
- **fast**: komponen kecil seperti switch dan button.
- **default**: elemen yang mengisi sebagian layar, seperti bottom sheet dan nav drawer.
- **slow**: gerak layar penuh.

Contoh pemakaian di Compose: FAB menu memakai SlowEffects untuk stagger item, FastSpatial untuk lebar item dan toggle, dan FastEffects untuk alpha (CM `FloatingActionButtonMenu.kt`). Snackbar memakai FastEffects untuk opacity 0→1 dan FastSpatial untuk scale 0.8→1 (CM `SnackbarHost.kt`).

**Konversi ke CSS `linear()`.** Saya hitung dari solusi analitik pegas teredam dengan massa 1. Durasi = waktu settle ke ±0.1%. Titik-titik di bawah berjarak sama dari 0 sampai durasi; nilai terakhir dibulatkan ke 1.

| Spring | Durasi | Overshoot |
|---|---|---|
| Expressive fastSpatial | ≈360ms | 9.5% |
| Expressive defaultSpatial | ≈435ms | 1.5% |
| Expressive slowSpatial | ≈600ms | 1.5% |
| Standard fast / default / slow Spatial | ≈225 / 317 / 484ms | 0.2% |
| Effects fast / default / slow | ≈150 / 231 / 326ms | 0% |

Kurva `linear()` per jenis:

- **Expressive fastSpatial:**
  ```
  linear(0, .104, .33, .579, .794, .95, 1.044, 1.087, 1.094, 1.08, 1.057, 1.034, 1.015, 1.002, .994, .991, .991, .993, .995, .997, 1)
  ```
- **Expressive defaultSpatial dan slowSpatial** (bentuk kurva sama karena ζ sama; hanya durasinya beda):
  ```
  linear(0, .071, .227, .405, .572, .712, .82, .898, .95, .983, 1.002, 1.012, 1.015, 1.015, 1.013, 1.01, 1.007, 1.005, 1.003, 1.002, 1)
  ```
- **Standard spatial** (semua varian):
  ```
  linear(0, .068, .213, .377, .529, .658, .76, .837, .893, .933, .959, .977, .988, .995, .998, 1, 1.001, 1.002, 1.001, 1.001, 1)
  ```
- **Effects** (ζ=1):
  ```
  linear(0, .18, .454, .67, .811, .896, .944, .97, .985, .992, .996, .998, 1)
  ```

**Konversi ke Svelte 5 `Spring`.** Defaultnya `stiffness=0.15`, `damping=0.8`, `precision=0.01`. Svelte menghitung dt sebagai `elapsed*60/1000`, yaitu 1 = satu frame 60fps, dan dt dibatasi maksimal sekitar 33ms (https://raw.githubusercontent.com/sveltejs/svelte/main/packages/svelte/src/motion/spring.js). Karena itu pendekatannya:

- `S ≈ k/3600`
- `D ≈ 2ζ√k/60`

| Spring | Nilai Svelte (S / D, perkiraan) |
|---|---|
| Expressive fastSpatial | 0.222 / 0.566 |
| Expressive defaultSpatial | 0.106 / 0.520 |
| Expressive slowSpatial | 0.056 / 0.377 |
| Standard default | 0.194 / 0.794 |

Untuk **effects**, D hasil konversi lebih dari 1 (1.33–2.05). Pada integrator Svelte nilai ini membuat velocity berbalik arah dan tidak stabil. Jadi effects dibuat dengan `Tween` atau transisi CSS ber-easing `linear()` effects dengan durasi 150, 231, atau 326ms. Svelte `Spring` dipakai hanya untuk spatial.

Ini kesimpulan saya dari source Svelte, belum diuji di browser.

API yang tersedia (https://svelte.dev/docs/svelte/svelte-motion):
- `new Spring(v, opts)`
- `Spring.of(fn)`, harus dipanggil di dalam effect root
- `set(v, {instant, preserveMomentum})`
- `Tween` dengan opsi `{delay, duration, easing, interpolate}`
- `prefersReducedMotion.current`, sejak Svelte 5.7

### 1.4 Transition patterns

Sumber: MDC source `lib/java/com/google/android/material/transition/*.java`.

**Container transform** (card, list item, FAB, atau search yang membuka jadi detail):
- Durasi enter = `motionDurationLong2` (500ms). Durasi return = `motionDurationMedium4` (400ms).
- Easing emphasized.
- Scrim `0x52000000` (32% hitam). Fade mode IN.
- Threshold enter: fade 0–0.25, scale 0–1, shapeMask 0–0.75.
- Threshold return: fade 0.60–0.90, scaleMask 0–0.90, shapeMask 0.30–0.90.
- Sumber: `MaterialContainerTransform.java`.

**Shared axis X/Y/Z:**
- Kegunaan: X untuk onboarding atau langkah sejajar, Y untuk stepper, Z untuk navigasi parent-child.
- Durasi `motionDurationLong1` (450ms), easing emphasized (`MaterialSharedAxis.java`).
- Slide distance X/Y = **30dp** (`transition/res/values/dimens.xml`).
- Scale untuk Z: masuk 0.8→1, keluar 1→1.1 (`ScaleProvider.java`).
- Fade-through dipakai sebagai efek sekunder.

**Fade through** (ganti destinasi top-level, misalnya tab bottom nav):
- 450ms, emphasized.
- Elemen masuk mulai dari scale **0.92** (`MaterialFadeThrough.java`).
- Elemen lama fade-out pada progres 0–35%, elemen baru fade-in pada 35–100% (`FadeThroughProvider.java`, `FADE_THROUGH_THRESHOLD = 0.35F`).

**Fade** (dialog, menu, snackbar, FAB muncul dan hilang):
- Masuk `motionDurationMedium4` (400ms) dengan emphasized-decelerate, mulai dari scale **0.8**. Fade selesai di 30% durasi masuk.
- Keluar `motionDurationShort3` (150ms) dengan emphasized-accelerate.
- Sumber: `MaterialFade.java`.

Pemetaan ke Svelte dan web:
- **Fade through dan fade** → `svelte/transition` `fade` dan `scale`, dengan opsi `start: 0.92` atau `0.8`.
- **Shared axis X** → `fly` dengan `x: 30` plus `fade`.
- **Container transform** → `crossfade` (`svelte/transition`) atau View Transitions dengan `view-transition-name` yang sama pada card dan header detail.
- **Reorder list** → `animate:flip`.

Pola View Transitions di SvelteKit (https://svelte.dev/blog/view-transitions):

```js
onNavigate((nav) => {
  if (!document.startViewTransition) return;
  return new Promise((res) => {
    document.startViewTransition(async () => {
      res();
      await nav.complete;
    });
  });
});
```

Artikel yang sama menyarankan memberi nama pada header (`view-transition-name: header`) supaya tidak ikut bergeser, dan memberi nama pada indikator aktif (`active-page`) supaya indikator itu bergerak ke posisi baru.

### 1.5 Reduced motion

- Blog Svelte: reduced motion tidak harus berarti tanpa animasi. Gerak slide bisa dimatikan sambil tetap mempertahankan crossfade (https://svelte.dev/blog/view-transitions).
- Rekomendasi (sintesis): saat `prefers-reduced-motion: reduce`, ganti semua spatial (fly, scale, overshoot, shape morph, amplitudo wavy) dengan fade effects ≤ short4 (200ms). Nonaktifkan stagger dan parallax.
- Pola CSS dengan durasi `--md-sys-motion-*` → `0.01ms` hanya untuk animasi dekoratif.

---

## 2. NAVIGATION DAN KOMPONEN

### Navigation bar (bawah, untuk window compact)

Sumber: MDC `docs/components/BottomNavigation.md`, MW `_md-comp-navigation-bar.scss`, CT `NavigationBar*Tokens.kt`.

- Jumlah destinasi **3–5**, maksimal 5.
- Mode label: auto (berlabel jika ≤3 item, hanya yang terpilih jika ≥4), selected, labeled, unlabeled.
- **Baseline M3:**
  - Tinggi 80dp.
  - Active indicator pill **64×32**, corner-full.
  - Icon 24dp.
  - Elevation level2 (3dp).
  - Warna: container `surface-container`, indicator `secondary-container`, ikon aktif `on-secondary-container`.
  - Label: label-medium, dengan bobot "prominent" untuk item aktif.
- **Expressive ("flexible nav bar"):**
  - Tinggi **64dp**; varian tall 80dp.
  - Indicator vertikal **56×32**, jarak ikon ke label 4dp, padding atas dan bawah 6dp.
  - Di window **≥600dp** item menjadi horizontal (label di kanan ikon): indicator tinggi 40dp, padding kiri dan kanan 16dp (CT `NavigationBarHorizontalItemTokens`).
  - Nav bar lama dinyatakan deprecated (https://9to5google.com/2025/05/14/material-3-expressive-navigation/) **[sekunder]**.

### Navigation rail (medium ke atas)

Sumber: MDC `docs/components/NavigationRail.md`, MW `_md-comp-navigation-rail.scss`, CT `NavigationRailCollapsedTokens`, `NavigationRailExpandedTokens`, `NavigationRailVertical/HorizontalItemTokens`.

**Collapsed:**
- Lebar 80dp (baseline). Pada Expressive lebar 96dp, varian narrow 80dp.
- 3–7 destinasi.
- Indicator 56×32; tanpa label 56×56.
- Jarak atas 44dp.
- Container `surface`, elevation 0.

**Expanded:**
- Lebar **220–360dp**.
- Item horizontal dengan indicator tinggi 56dp, padding 16dp, jarak ikon ke label 8dp, label-large.
- Jumlah item tidak dibatasi; submenu ikut tampil.
- Varian modal: elevation level2, shape corner-large (16dp), warna `surface-container`.

**Header:** FAB, extended FAB, atau menu ditaruh di atas rail. Margin bawah header 40dp di Expressive (8dp di baseline).

**Expanded rail menggantikan navigation drawer** (NavigationRail.md). Drawer lama memakai lebar 360px dan active indicator 336×56 (MW `_md-comp-navigation-drawer.scss`).

Kaitannya dengan window size class:
- Bar dipakai jika lebar atau tinggi compact. Selain itu rail (https://developer.android.com/develop/adaptive-apps/guides/build-adaptive-navigation).
- Rail ditujukan untuk window medium, expanded, large, dan XL **[sekunder, 9to5google]**.

### Top app bar

Sumber: CT `AppBarTokens`, `AppBarSmallTokens`, `AppBarMediumFlexibleTokens`, `AppBarLargeFlexibleTokens`.

- **Small:** tinggi 64dp, judul title-large, subtitle label-medium.
- **Medium flexible:** 112dp, atau 136dp jika ada subtitle. Judul headline-medium, subtitle label-large.
- **Large flexible:** 120dp, atau 152dp jika ada subtitle. Judul display-small, subtitle title-medium.
- **Umum:** container `surface` dengan elevation 0. Saat konten di-scroll berubah menjadi `surface-container` dengan elevation level2. Padding kiri dan kanan 4dp, ikon 24dp, avatar 32dp.

### FAB

Sumber: MW `_md-comp-fab-primary.scss`, CT `FabMediumTokens`, `FabLargeTokens`, `ExtendedFabSmallTokens`, `FabMenuBaselineTokens`, CM `FloatingActionButtonMenu.kt`.

- **FAB baseline:** 56×56, corner-large (16dp), ikon 24dp. Elevation level3, naik ke level4 saat hover.
- **Medium (Expressive):** 80×80, ikon 28dp, radius awal 20dp.
- **Large:** 96×96, ikon 32dp (Compose memakai 36dp), corner-extra-large (28dp).
- **Extended FAB small:** tinggi 56dp, padding 16dp, jarak ikon ke label 8dp, corner-large.
- **FAB menu:**
  - Item berbentuk pill dengan tinggi 56dp, padding 24dp, jarak antar-item 4dp, ikon 24dp, jarak ikon ke label 8dp, elevation level3.
  - Tombol close 56dp, corner-full, ikon 20dp, berjarak 8dp dari item.
  - Padding menu 16dp.
  - FAB berubah bentuk (morph) menjadi tombol close.

### Search bar dan search view

Sumber: CT `SearchBarTokens`, MW `_md-comp-search-view.scss`.

- **Search bar:**
  - Tinggi 56dp, corner-full.
  - Container `surface-container-high`, elevation level3.
  - Input body-large.
  - Avatar 30dp.
- **Search view:**
  - Varian docked: header 56dp, shape corner-extra-large (28dp).
  - Varian full-screen: header 72dp, tanpa corner.
- Search bar yang membuka menjadi view adalah kasus container transform.

### Chips

Sumber: MDC `docs/components/Chip.md`, CT `FilterChipTokens`, `InputChipTokens`.

**Kapan dipakai:**
- **Assist:** aksi pintar atau otomatis.
- **Filter:** tag untuk menyaring konten; alternatif ringkas dari toggle atau checkbox.
- **Input:** informasi yang dibuat pengguna (orang, tempat, teks) yang diubah menjadi chip.
- **Suggestion:** saran dinamis yang dihasilkan sistem.

**Dimensi:**
- Tinggi 32dp, touch target 48dp.
- Corner-small (8dp).
- Ikon 18dp.
- Outline 1dp saat unselected, 0 saat selected. Container selected `secondary-container`.
- Avatar pada input chip 24dp.
- Jarak antar-chip 8dp.
- Label label-large.

### Cards

Sumber: CT `ElevatedCardTokens`, `FilledCardTokens`, `OutlinedCardTokens`. Semua card memakai shape corner-medium (12dp).

| Jenis | Container | Elevation | Catatan |
|---|---|---|---|
| Elevated | `surface-container-low` | level1, hover level2 | — |
| Filled | `surface-container-highest` | 0, hover level1 | — |
| Outlined | `surface` | 0 | outline 1dp `outline-variant` |

Saat di-drag, elevation naik ke level3 atau level4.

### Lists

Sumber: CT `ListTokens`.

- **Tinggi item:** 1 baris 56dp, 2 baris 72dp, 3 baris 88dp.
- **Spasi:** padding kiri dan kanan 16dp, atas dan bawah 10dp, jarak antar-elemen 12dp.
- **Elemen leading:** avatar 40dp, image 56×56, ikon 24dp (20dp di Expressive). Video 100×56 (small) atau 114×64 (large).
- **Tipografi:** label body-large, supporting body-medium, overline label-small.
- **List segmented (Expressive):** jarak antar-item 2dp.

### Button

Sumber: CT `ButtonXSmall/Small/Medium/Large/XLargeTokens`.

| Ukuran | Tinggi | Ikon | Padding kiri/kanan | Shape square | Shape saat pressed |
|---|---|---|---|---|---|
| XS | 32dp | 20 | 16 | 12dp | 8dp |
| S | 40dp | 20 | 16 | 12dp | 8dp |
| M | 56dp | 24 | 24 | 16dp | 12dp |
| L | 96dp | 32 | 48 | 28dp | — |
| XL | 136dp | 40 | 64 | 28dp | 16dp |

Shape default round (full). Saat ditekan, shape square berubah bentuk (morph) ke radius yang lebih kecil.

### Button group, connected button group, split button

Sumber: CT `ButtonGroupSmallTokens`, `ConnectedButtonGroupSmallTokens`, `SplitButtonSmallTokens`.

- **Standard button group (S):** tinggi 40dp, jarak antar-tombol 12dp.
- **Connected button group (S):**
  - Tinggi 40dp, jarak antar-tombol 2dp.
  - Sisi luar corner-full, sudut dalam 8dp; saat ditekan sudut dalam menjadi 4dp.
  - Tombol yang terpilih berubah menjadi pill (sudut 50%).
  - Ini pengganti segmented button di Expressive.
- **Split button (S):**
  - Tinggi 40dp, jarak antar-bagian 2dp.
  - Sudut dalam 4dp; 12dp saat hover atau pressed.
  - Tombol utama: padding kiri 16dp, kanan 12dp.
  - Tombol trailing: padding 13dp, ikon 22dp; menjadi lingkaran (50%) saat terpilih.

### Loading indicator (Expressive)

Sumber: CT `LoadingIndicatorTokens`, CM `LoadingIndicator.kt`, MDC `docs/components/LoadingIndicator.md`.

- Shape aktif 38dp di dalam container 48×48 yang corner-full.
- Varian contained: container `primary-container`, shape `on-primary-container`. Varian biasa: shape `primary`.
- Morph indeterminate melewati 7 shape: SoftBurst, Cookie9Sided, Pentagon, Pill, Sunny, Cookie4Sided, Oval.
- Satu morph setiap **650ms**; rotasi global 4666ms.
- Dipakai untuk tunggu **di bawah 5 detik** dan menggantikan sebagian besar pemakaian circular indeterminate. Jika proses bisa berubah menjadi determinate, pakai progress indicator.
- `MaterialShapes` berisi **35 shape** (CM `MaterialShapes.kt`).

### Progress indicator (wavy)

Sumber: CT `LinearProgressIndicatorTokens`, `CircularProgressIndicatorTokens`, MDC `docs/components/ProgressIndicator.md`.

- **Linear:**
  - Track 4dp; varian thick 8dp.
  - Amplitudo wave 3dp, wavelength 40dp (indeterminate 20dp), tinggi wave 10dp.
  - Celah antara indikator dan track 4dp; stop indicator 4dp.
- **Circular:**
  - Diameter 40dp; wavy 48dp (thick wavy 52dp).
  - Amplitudo 1.6dp, wavelength 15dp, track 4dp.
- **Pemakaian:** wavy untuk proses panjang yang cocok dengan gaya ekspresif. Determinate jika lama tunggu diketahui.

### Badge

Sumber: CT `BadgeTokens`.

- Small: titik 6dp.
- Large: 16dp dengan label-small.
- Warna `error` / `on-error`, corner-full.

### Snackbar

Sumber: CT `SnackbarTokens`, CM `Snackbar.kt`, CM `SnackbarHost.kt`.

- Tinggi 48dp untuk 1 baris, 68dp untuk 2 baris.
- Lebar maksimal 600dp.
- Container `inverse-surface`, aksi berwarna `inverse-primary`.
- Shape corner-extra-small (4dp), elevation level3.
- Padding horizontal 16dp.
- Durasi tampil: short 4000ms, long 10000ms, indefinite. Durasi disesuaikan untuk aksesibilitas, terutama bila ada aksi.

### Bottom sheet

Sumber: CT `SheetBottomTokens`, CM `SheetDefaults.kt`.

- Lebar maksimal **640dp**.
- Shape corner-extra-large-top (28dp).
- Container `surface-container-low`, elevation level1.
- Drag handle 32×4dp dengan padding vertikal 22dp.
- Peek height 56dp.

### Side sheet

Sumber: MW `_md-comp-sheet-side.scss`, MDC `docs/components/SideSheet.md`.

- Docked: lebar 256dp.
- Varian modal: shape corner-large-start, elevation level1, dengan scrim.
- Varian detached: corner-large.
- Varian coplanar tidak disarankan untuk layar sempit.

### Dialog

Sumber: CT `DialogTokens`, CM `AlertDialog.kt`.

- Lebar 280–560dp.
- Shape corner-extra-large (28dp), elevation level3.
- Padding 24dp; jarak di bawah judul 16dp; jarak antar-tombol 8dp.
- Judul headline-small, isi body-medium.

### Toolbar (Expressive)

Sumber: CT `FloatingToolbarTokens`, `DockedToolbarTokens`.

- **Floating toolbar:** tinggi 64dp, corner-full, padding luar 16dp, padding kiri dan kanan 8dp, jarak antar-item 4dp. Varian standard `surface-container`, varian vibrant `primary-container`.
- **Docked toolbar:** tinggi 64dp, padding 16dp, jarak antar-item 4–32dp.

### Token sistem pendukung

- **Shape** (CT `ShapeTokens`): none 0, XS 4, S 8, M 12, L 16, L-increased 20, XL 28, XL-increased 32, XXL 48, full.
- **Elevation** (CT `ElevationTokens`): level0–5 = 0, 1, 3, 6, 8, 12dp.
- **Opacity state layer** (MW `_md-sys-state.scss`): hover 0.08, focus 0.12, pressed 0.12, dragged 0.16.

---

## 3. LAYOUT

### Window size class

Sumber: https://developer.android.com/develop/ui/compose/layouts/adaptive/use-window-size-classes

**Lebar:**

| Class | Rentang |
|---|---|
| Compact | <600 |
| Medium | 600–839 |
| Expanded | 840–1199 |
| Large | 1200–1599 |
| Extra-large | ≥1600 |

**Tinggi:**

| Class | Rentang |
|---|---|
| Compact | <480 |
| Medium | 480–899 |
| Expanded | ≥900 |

Window class ditentukan oleh ukuran window, bukan perangkat. Untuk web, pakai px CSS sebagai breakpoint: `600px`, `840px`, `1200px`, `1600px`.

### Pane, spacer, dan margin

Sumber: CM adaptive `PaneScaffoldDirective.kt` (https://raw.githubusercontent.com/androidx/androidx/androidx-main/compose/material3/adaptive/adaptive-layout/src/commonMain/kotlin/androidx/compose/material3/adaptive/layout/PaneScaffoldDirective.kt).

| Class | Jumlah pane maksimal | Spacer antar-pane |
|---|---|---|
| Compact | 1 | 0dp |
| Medium | 1 | 0dp |
| Expanded | 2 | **24dp** |
| Large ke atas | 3 | 24dp |

- Lebar pane yang disarankan **360dp**; **412dp** untuk large ke atas. Tinggi yang disarankan 420dp.
- Pembagian vertikal menjadi 2 dengan spacer 24dp hanya jika 1 kolom dan tinggi expanded, atau pada posisi tabletop.

**Margin:** 16dp untuk compact dan 24dp untuk medium dan expanded **[sekunder]**. Angka ini dari SAP Fiori (https://www.sap.com/design-system/fiori-design-android/v26-4/foundations/adaptive-layout/canonical-layouts) dan port Bevy yang mengutip m3.material.io. Halaman resmi tidak bisa dibaca.

Pane yang direkomendasikan menurut SAP: 1, 1, 2, 2, lalu 2–3 untuk XL. Pane ketiga di XL bisa berupa side sheet standar **[sekunder]**.

### Canonical layouts

Sumber: https://developer.android.com/codelabs/adaptive-material-guidance, plus pane directive di atas.

**List-detail:**
- Compact dan medium menampilkan 1 pane yang bergantian antara list dan detail.
- Expanded ke atas menampilkan list ±360dp dan detail di sisa lebar.
- Di codelab, detail memakai container `surface-container` atau lebih tinggi dengan padding 16dp. Judul display-small, isi body-medium atau body-large.

**Supporting pane:**
- Konten utama ditambah pane pendukung 360dp (412dp di large ke atas).
- Di compact, pane pendukung pindah ke bawah atau menjadi bottom sheet.

**Feed:**
- Grid kartu berjarak 24dp.
- Di grid 12 kolom: kartu unggulan 11 kolom, kartu lain 5 kolom.

**Tipografi:** panjang baris maksimal sekitar 60 karakter.

---

## Gap dan kontradiksi yang tercatat

1. **Halaman m3.material.io tidak terbaca.** Angka margin per class, jumlah destinasi rail 3–7, dan pemakaian chip diambil dari mirror MDC docs dan SAP, bukan dari halaman resmi.
2. **MDC Motion.md menulis angka durasi pattern yang usang:** long1=300ms dan fade 150/75ms. Ini bertentangan dengan token (long1=450ms) dan dengan source class terbaru (`MaterialFade` memakai medium4/short3). Yang dipakai adalah source class.
3. **Emphasized easing di web dan Android berbeda.** material-web memakai `cubic-bezier(0.2,0,0,1)` (sama dengan standard). Android memakai path 2 segmen. Jika butuh rasa yang sama dengan Android, pakai `linear()` di §1.1.
4. **Spring `linear()` dan mapping ke Svelte `Spring` saya hitung sendiri** (lewat skrip Python) dan belum diuji di browser. Effects jangan dibuat dengan Svelte `Spring` karena damping hasil konversinya lebih dari 1.
5. **Varian "large" pada top app bar Expressive** adalah 120/152dp. Varian large baseline tidak saya ambil karena token baseline-nya tidak saya fetch.

---

## gamify-motion-web

## 1. Gamifikasi progres profil

### 1a. Pola dari platform lain (fakta dan sumber)

| Platform | Mekanisme | Fakta konkret | Sumber |
|---|---|---|---|
| LinkedIn | Profile level meter | Ada 3 tingkat resmi: semua akun mulai di **Beginner**. Setelah **4 bagian** terisi naik ke **Intermediate**. Ketujuh bagian (Photo, Location, Industry, Education, Position, Skills, Summary) membuat profil **All-star**. Setelah All-star, meter **disembunyikan**. Help page resmi tidak menyebut syarat Advanced/Expert (situs pihak ketiga menyebut 5 tingkat). | https://www.linkedin.com/help/learning/answer/391 |
| LinkedIn | Klaim "40x" | Profil All-Star disebut "40x lebih mungkin dapat peluang". Klaim ini dikaitkan ke LinkedIn lewat The Muse dan Irish Tech News, tapi sumber primernya tidak ketemu. **Jangan dipakai sebagai copy UI.** | https://www.themuse.com/advice/allstar-linkedin-users-are-40-times-more-likely-to-get-contactedheres-how-to-score-that-rating · https://irishtechnews.ie/7-steps-to-becoming-a-linkedin-all-star-by-darain-faraz-global-head-of-consumer-communications-at-linkedin/amp/ |
| Duolingo | Streak | Pengguna dengan streak 7 hari **2.4x** lebih mungkin kembali besok. Mereka juga **3.6x** lebih mungkin menyelesaikan kursus (korelasional). Animasi milestone streak menaikkan retensi D7 pengguna baru **+1.7%**. Streak Freeze bisa dipasang sampai **2** sekaligus (+0.38% DAU). Memisahkan streak dari daily goal: D14 **+3.3%**, DAU +1%, pengguna ber-streak 7+ hari naik >40%. Prinsip yang dipakai: loss aversion, "slack" (izin libur), dan rasa progres yang mengecil (2→3 hari = +50%, 200→201 = +0.5%). | https://blog.duolingo.com/how-duolingo-streak-builds-habit · https://blog.duolingo.com/improving-the-streak |
| Duolingo | Streak Wager | Retensi D7 **+14%** relatif (eksperimen). | https://making.duolingo.com/how-streaks-keep-duolingo-learners-committed-to-their-language-goals |
| Handshake | Kelengkapan profil | Support Handshake hanya menyebut employer "more likely to proactively reach out" ke profil lengkap, tanpa angka. Career center memakai angka yang berbeda-beda: "5x" (Amherst, handout 2019) dan "50%" (U. Cincinnati). Jadi **angkanya tidak terverifikasi**. Profil hanya berguna kalau visibilitasnya Community/Employers. | https://support.joinhandshake.com/hc/en-us/articles/115009543967 · https://careers.amherst.edu/resources/handshake-profile-checklist/ · https://www.uc.edu/campus-life/career-co-op-support/resumes-profiles/digital-profiles/handshake-profile |
| Indeed | Toggle "Ready to work" | Toggle ini ada di tab Profile/Preferences/Resume dan memberi sinyal ke employer bahwa kandidat siap mulai segera. Visibilitas profil diatur seeker, termasuk memblokir employer tertentu. Badge skill-assessment Indeed **tidak terkonfirmasi**. | https://www.indeed.com/help/job-seekers/articles/29271461896077-adding-or-editing-profile-preferences · https://id.indeed.com/help/job-seekers/articles/32650363302285-profile-purpose-benefits-and-actions |
| Glints | Tidak ada | Help Center tidak punya dokumentasi meter kelengkapan. Blog Glints hanya menyarankan "lengkapi biodata, keterampilan, riwayat". | https://help.glints.com/hc/en-us/categories/5732833882777-Glints-for-Job-Seekers · https://glints.com/id/lowongan/deskripsi-diri-profil-glints/ |
| Riset | Endowed progress | Nunes & Drèze 2006 (JCR 32(4):504–512): progres awal yang "dihadiahkan" menaikkan persistensi dan penyelesaian. Progres palsu bisa berbalik merugikan kalau ketahuan. | https://www.econbiz.de/Record/the-endowed-progress-effect-how-artificial-advancement-increases-effort/10012776821 |
| Riset | Indikator progres | Indikator yang terasa lebih cepat dari ekspektasi memperbaiki pengalaman, tapi belum tentu completion. Indikator yang lambat merugikan keduanya. | https://api.isr.umich.edu/?p=187306 |

### 1b. Risiko dark pattern dan cara yang etis

- Studi kualitatif Duolingo (Mogavi et al. 2022) membagi penyalahgunaan gamifikasi jadi dua kelompok. Aktif: kompetitif, terlalu main-main, mengakali sistem. Pasif: dark nudge, kompulsi, herding. https://arxiv.org/pdf/2203.16175.pdf
- Tinjauan sistematis etika gamifikasi menemukan pola bahaya yang berulang: distres psikologis, eksploitasi, hilangnya agensi. Umpan balik yang terlalu sering bisa memicu kecemasan. https://trepo.tuni.fi/bitstream/10024/146603/1/0107.pdf
- Mengenali pola manipulatif ternyata tidak cukup menurunkan engagement yang merugikan, jadi transparansi saja belum cukup. https://eprints.bournemouth.ac.uk/42451/1/PACMHCIv10i7-4290.pdf
- Konsekuensi untuk FINDME:
  - **Jangan pakai daily streak.** Mencari kerja bukan kebiasaan harian. Kehilangan streak saat sedang menganggur menambah stres. Loss aversion juga diakui Duolingo sendiri sebagai pendorongnya.
  - Jangan pakai leaderboard antar-seeker.
  - Jangan pakai progres palsu. Persen yang tampil harus selalu `profile_completeness` dari server.
  - Jangan pakai klaim statistik tanpa sumber, seperti "40x".
  - Jangan pakai urgensi palsu atau notifikasi "kamu akan kehilangan…".
  - Setiap misi harus bisa ditutup atau disembunyikan.
  - Meter disembunyikan setelah 100%, meniru LinkedIn.

### 1c. Data yang sudah ada di FINDME

- **FR-203** (SRS.md:353) memakai bobot: full name 10, headline 10, bio 10, phone 5, lokasi (kota **dan** provinsi) 5, avatar 10, ≥1 pendidikan 15, ≥1 pengalaman 10, ≥3 skill 15, ≥1 resume 10. Totalnya 100.
- Implementasi server ada di `C:/Users/Skirja/Documents/AeU/CPP401/findme-jobfinding/services/user/internal/domain/profile.go:265` (`Completeness`).
- API `Profile` hanya mengembalikan **angka total** `profile_completeness`, tanpa rincian (`apps/web/src/lib/api/schema.d.ts:3602`). Rincian per item **bisa diturunkan di klien tanpa backend baru**:
  - field `full_name/headline/bio/phone/location_city/location_province/avatar_url` ada di `Profile`;
  - jumlah education, experience, skill dan resume diambil dari query daftar yang sudah dipakai halaman profil (`apps/web/src/lib/features/profile/queries.ts`, yang menginvalidasi profil saat daftar berubah).
- **UC-04** (SRS.md:849) menyebut prasyarat "profile completeness > 60%". Audit (`ai_docs/ui-ux-audit.md:215`) mencatat aturan ini **tidak ditegakkan**, padahal pesan `profile_completeness_hint` (messages id/en:270) mengklaimnya. Ini perlu dikonfirmasi ke owner.
- Data bonus yang **tidak** dihitung dalam persen tapi bisa jadi misi atau badge:
  - portfolio;
  - video CV;
  - preferences dan social links;
  - `verified_campuses` (badge "Verified Student", FR-804);
  - skill badge AI (FR-634/635, yang memberi `verified` pada skill, sudah dipetakan di `preview.ts`);
  - lamaran pertama, yang punya `created_at`.
- Komponen sekarang (`apps/web/src/lib/features/profile/CompletenessMeter.svelte`) hanya `Progress` statis, angka `text-2xl`, dan satu hint.
- Belum ada `onNavigate`, `prefers-reduced-motion`, `svelte/motion` atau `svelte/transition` di `src` (grep kosong). Yang sudah terpasang: `tw-animate-css` (`routes/layout.css:2`) dan font Plus Jakarta Sans Variable (`layout.css:80`).
- UI-16 meminta gaya "friendly and colorful (Duolingo-inspired)". UI-19 meminta "Svelte transitions, motion, and `animate`".

### 1d. Usulan sistem untuk FINDME (frontend saja)

1. **Checklist misi berbobot.** Satu fungsi murni `profileMissions(profile, counts)` di `features/profile` menghasilkan 10 item FR-203 dengan `{key, weight, done, href/anchor}`.
   - Ada unit test yang memastikan `sum(done weights) === profile.profile_completeness` untuk fixture seed, agar klien tidak melenceng dari server.
   - Item diurutkan berdasarkan "bobot terbesar yang belum selesai" (pendidikan 15 dan skill 15 duluan), dengan CTA "+15%" di tiap baris.
   - Kalau jumlah turunan klien berbeda dari server, tampilkan angka server dan sembunyikan rinciannya. Ini fallback yang jujur.
2. **Tier yang selaras dengan ambang yang ada** (tanpa poin atau XP baru):
   - 0–30 "Mulai";
   - 31–60 "Berkembang";
   - **>60 "Siap Melamar"**, terkait UC-04;
   - 100 "Bintang" (All-star).
   - Label tier diturunkan dari persen saja. Ambang 60 menunggu konfirmasi owner.
3. **Momen perayaan.** Momen dipicu hanya saat ambang terlewati di sesi itu: angka di klien sebelum mutasi dibandingkan dengan sesudah invalidasi.
   - Jangan merayakan saat halaman dimuat, supaya tidak berulang.
   - Bentuknya: animasi angka (Svelte `Tween`), fill meter dengan `transform: scaleX()`, plus satu konfeti ringan saat melewati 60 dan 100.
   - Konfeti dibuat dengan ±24 `<span>` CSS memakai transform/opacity, **tanpa dependensi**.
   - Kalau tetap mau library, `canvas-confetti` (ISC) punya `disableForReducedMotion` (default `false`, jadi harus di-set `true`), `useWorker` (off-main-thread) dan `confetti.create(canvas)`. Ini dependensi baru yang perlu justifikasi di PR. https://github.com/catdad/canvas-confetti
   - Pengumuman lewat `aria-live="polite"`, misalnya "Profil 65% — kamu siap melamar".
4. **Badge dari data yang ada.** Badge hanya tampil sebagai pencapaian yang sudah didapat, tanpa versi abu-abu yang belum didapat, supaya tidak memicu kompulsi:
   - "Verified Student" (`verified_campuses`);
   - skill badge AI;
   - "Profil Lengkap" (100);
   - "Lamaran Pertama".
5. **Pengganti streak.** "Momentum mingguan" yang diturunkan dari `created_at` lamaran, misalnya "3 lamaran minggu ini".
   - Tanpa hukuman dan tanpa hitungan mundur.
   - Jangan simpan streak di `localStorage`. Itu business-ish state dan rapuh (aturan AGENTS.md hanya mengizinkan per-viewer convenience).
   - Dismiss checklist boleh disimpan di localStorage dengan try/catch.
6. **Di dashboard seeker** (audit T5): kartu ringkas berisi tier, meter, 1–3 misi teratas, dan momentum. Datanya dari query yang sudah ada.

## 2. Micro-interaction dan tipografi web (status per November 2026)

| Fitur | Chrome/Edge | Firefox | Safari | Baseline | Sumber |
|---|---|---|---|---|---|
| Same-document View Transitions (`startViewTransition`, `view-transition-name`) | 111 | 144 (14 Okt 2025) | 18 | Newly available 2025-10-14 | https://web-platform-dx.github.io/web-features-explorer/features/view-transitions · https://web.dev/blog/same-document-view-transitions-are-now-baseline-newly-available |
| `view-transition-class` | 125 | 144 | 18.2 | Newly 2025-10-14 | https://web-platform-dx.github.io/web-features-explorer/features/view-transition-class |
| View transition **types** | sejak 2024 | **tidak ada** di implementasi awal FF | – | – | https://developer.chrome.com/blog/view-transitions-in-2025 |
| `view-transition-name: match-element` | 137 | 144 | 18.4 | – | idem |
| Nested VT groups | 140 | tidak | tidak | – | idem |
| `document.activeViewTransition` | 142 | 147 | 26.2 | – | idem |
| Cross-document VT (`@view-transition{navigation:auto}`) | 126 | **tidak** (bug 1860854) | 18.2 | Limited | https://web-platform-dx.github.io/web-features-explorer/features/cross-document-view-transitions |
| Scroll-driven animations (`animation-timeline`, `view()`/`scroll()`) | 115 | **159** (27 Okt 2026) | 26 | **Newly 2026-10-27** | https://web-platform-dx.github.io/web-features-explorer/features/scroll-driven-animations · https://web.dev/blog/web-platform-10-2026 |
| `@starting-style` | 117 | 129 | 17.5 | Newly 2024-08-06 (Widely 2027-02-06) | https://web-platform-dx.github.io/web-features-explorer/features/starting-style |
| `interpolate-size: allow-keywords` / `calc-size()` | 129 | tidak | tidak | Limited | https://web-platform-dx.github.io/web-features-explorer/features/interpolate-size · https://developer.chrome.com/docs/css-ui/animate-to-height-auto |
| `linear()` easing | 113 | 112 | 17.2 | **Widely 2026-06-11** | https://web-platform-dx.github.io/web-features-explorer/features/linear-easing |
| `corner-shape` (`squircle` = `superellipse(2)`, `scoop`, `bevel`, `notch`) | 139 | tidak | tidak | Limited | https://web-platform-dx.github.io/web-features-explorer/features/corner-shape · https://developer.mozilla.org/en-US/docs/Web/CSS/corner-shape-value |
| CSS `shape()` (clip-path/shape-outside) | 135 | 148 (Feb 2026) | 18.4 | Newly 2026-02-24 | https://web-platform-dx.github.io/web-features-explorer/features/shape-function |
| `text-wrap: balance` | 114 | 121 | 17.5 | **Widely 2026-11-13** | https://web-platform-dx.github.io/web-features-explorer/features/text-wrap-balance |
| `text-wrap: pretty` | 117 | tidak | 26 | Limited | https://web-platform-dx.github.io/web-features-explorer/features/text-wrap-pretty |

### Catatan implementasi

- **SvelteKit `onNavigate`** (sejak SvelteKit 1.24).
  - Callback berjalan sebelum navigasi client-side, tidak untuk full reload. Kalau callback mengembalikan Promise, SvelteKit menunggu promise itu. Kalau mengembalikan fungsi, fungsi itu dipanggil setelah DOM diperbarui. Docs memperingatkan "Avoid promises that are slow to resolve". `navigation.complete` reject saat navigasi gagal atau dibatalkan.
  - Pola resminya di root `+layout.svelte`:
    ```js
    onNavigate((navigation) => {
      if (!document.startViewTransition) return;
      return new Promise((resolve) => {
        document.startViewTransition(async () => { resolve(); await navigation.complete; });
      });
    });
    ```
  - Sumber: https://svelte.dev/blog/view-transitions · https://svelte.dev/docs/kit/$app-navigation
  - Karena FINDME adalah SPA (adapter-static, `ssr=false`), yang relevan adalah **same-document VT**, yang sudah Baseline. Cross-document tidak dibutuhkan.
  - Jangan bergantung pada *types* (Firefox tidak punya). Bedakan arah lewat `view-transition-class` atau atribut pada `<html>` dari `navigation.type`/`delta`.
- **Svelte motion**:
  - `Spring` dan `Tween` (sejak 5.8.0) serta `prefersReducedMotion` (sejak 5.7.0) ada di `svelte/motion`. https://svelte.dev/docs/svelte/svelte-motion
  - Default `Spring`: stiffness **0.15**, damping **0.8**, precision **0.01**. https://raw.githubusercontent.com/sveltejs/svelte/main/packages/svelte/src/motion/spring.js
- **Pegas di CSS lewat `linear()`**: pakai generator https://linear-easing-generator.netlify.app, yang punya preset Spring, Bounce, Elastic dan Material emphasized. Durasinya tetap, jadi ini bukan fisika sungguhan. https://developer.chrome.com/docs/css-ui/css-linear-easing-function
- **Nilai pegas M3 resmi** (androidx Compose, `tokens/*MotionTokens.kt`), bisa dipakai sebagai acuan saat men-generate `linear()` atau `Spring`:

  | Skema | Spatial (damping / stiffness) | Effects (damping / stiffness) |
  |---|---|---|
  | **Expressive** | default 0.8/380, fast 0.6/800, slow 0.8/200 | default 1.0/1600, fast 1.0/3800, slow 1.0/800 |
  | **Standard** | default 0.9/700, fast 0.9/1400, slow 0.9/300 | sama dengan Expressive |

  - Sumber: https://raw.githubusercontent.com/androidx/androidx/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/ExpressiveMotionTokens.kt · .../StandardMotionTokens.kt
  - Satuan stiffness Compose (fisika) **tidak sama** dengan Svelte `Spring` (0–1), jadi nilainya tidak bisa disalin langsung.
- **Progressive enhancement**: `corner-shape: squircle`, `interpolate-size` dan `text-wrap: pretty` hanya ada di Chromium, jadi bungkus dengan `@supports` dan biarkan fallback `border-radius` biasa. `text-wrap: balance` aman untuk judul besar. Scroll-driven animations sekarang Baseline, tapi tetap pakai `@supports (animation-timeline: view())` untuk Firefox <159.

## 3. Batasan performa dan aksesibilitas

- **Target**:
  - NFR-107: LCP < 2.5 s.
  - NFR-108: INP ≤ 200 ms p75.
  - NFR-807: LCP < 2.5 s, INP < 200 ms, CLS < 0.1 (`ai_docs/SRS.md:642-643,751`).
  - ADR-0035 menguji dengan Playwright (Pixel 7, CPU 4x) di `tests/e2e/stack/web-vitals-q3.e2e.ts` dan Lighthouse (slow 4G) pada `/`, `/jobs` dan job detail.
  - Hasil 2026-11-16: landing LCP 908 ms, `/jobs` 1 165 ms, **job detail LCP 4 790 ms sudah gagal** di Lighthouse. CLS ≈ 0.
  - Layout `(public)` sudah mencadangkan satu viewport untuk mencegah CLS. Animasi tidak boleh merusak itu.
  - axe memperlakukan `color-contrast` yang `incomplete` (latar translucent atau berlapis, pseudo-element) **sebagai gagal**. Efek glass atau gradien di belakang teks berisiko memerahkan `TC-NFR-302`.
  - Sumber: `C:/Users/Skirja/Documents/AeU/CPP401/findme-jobfinding/ai_docs/adr/0035-performance-and-accessibility-gate.md`.
- **Transform/opacity**:
  - Animasi composited dikecualikan dari CLS. Animasi `top/left/right/bottom` tetap terhitung layout shift. Pakai `translate()`.
  - Shift dalam 500 ms setelah input (`hadRecentInput`) dikecualikan.
  - Sumber: https://developer.chrome.com/docs/lighthouse/performance/non-composited-animations · https://shopify.dev/docs/storefronts/themes/best-practices/performance/use-transform-for-animations · https://web.dev/articles/cls
  - Meter progres: animasikan `scaleX` pada fill, jangan `width`.
  - `interpolate-size` (height:auto) memicu layout, jadi pakai hanya untuk accordion kecil.
- **Risiko View Transitions terhadap vitals**:
  - VT bisa memperburuk LCP, makin parah di CPU lambat. https://www.corewebvitals.io/pagespeed/view-transition-web-performance
  - Interaksi selama "freeze period" VT menaikkan INP, jadi selesaikan fetch sebelum transisi dimulai. https://kurtextrem.de/preview/improve-inp-vt
  - Shopify menyarankan membatalkan VT saat ada interaksi. https://shopify.dev/docs/storefronts/themes/best-practices/performance/cancel-view-transitions-on-interaction
  - Konsekuensi untuk FINDME:
    - durasi VT pendek (≤250 ms);
    - jangan menunggu data di dalam callback `startViewTransition`;
    - **lewati VT pada load pertama**, yang memang tidak lewat `onNavigate`;
    - pertimbangkan melewati VT ke job detail, karena LCP-nya sudah gagal;
    - batasi elemen ber-`view-transition-name`;
    - jalankan ulang `TC-NFR-807` dan Lighthouse setelah VT ditambahkan.
- **Reduced motion**:
  - Hormati `prefers-reduced-motion` secara global, dengan crossfade atau tanpa VT, serta varian Tailwind `motion-safe:`/`motion-reduce:`. Di JS pakai `prefersReducedMotion.current` dari `svelte/motion`.
  - Konfeti dimatikan saat reduced motion.
  - WCAG 2.2.2 (Level A, masuk dalam NFR-302 AA): gerakan yang mulai otomatis, berjalan >5 detik dan tampil bersama konten lain wajib bisa di-pause, stop atau hide. Scroll-into-view terhitung otomatis, jadi jangan buat marquee atau loop dekoratif tanpa kontrol. https://www.w3.org/WAI/WCAG22/Understanding/pause-stop-hide.html
- **Dependensi**: semua usulan di atas bisa dibuat tanpa dependensi baru, cukup CSS, `svelte/motion`, `svelte/transition` dan `tw-animate-css` yang sudah ada. `canvas-confetti` bersifat opsional dan perlu justifikasi di PR (AGENTS.md §5).

## Pertanyaan untuk owner

1. Apakah ambang UC-04 ">60%" harus ditegakkan di backend (perubahan kontrak), atau cukup sebagai tier "Siap Melamar" di UI dengan hint yang direvisi?
2. Apakah boleh menambah `canvas-confetti`, atau konfeti dibuat CSS-only?

---

## codebase

# Inventaris web FINDME untuk redesign U1..U7

Root: `C:/Users/Skirja/Documents/AeU/CPP401/findme-jobfinding/apps/web`. Inventaris ini read-only, tidak ada file yang diubah. Hitungan pemakaian diambil dengan grep atas `src/` dan tidak menghitung `src/lib/components/ui/**`.

## (1) Primitive di `src/lib/components/ui/**`

Ada 20 primitive. Semuanya keluaran CLI shadcn. Di `eslint.config.js:41` ada override lint khusus untuk folder ini.

| Primitive | Varian / catatan | File pemakai | Jumlah tag |
|---|---|---|---|
| button | `tv()`. Variant: default, outline, secondary, ghost, destructive, link. Size: default h-8, xs h-6, sm h-7, lg h-9, icon size-8, icon-xs, icon-sm, icon-lg. Bisa jadi `<a>` lewat `href`. | 110 | `<Button` 168, `buttonVariants(` 123 |
| badge | Variant: default, secondary, destructive, outline, ghost, link. h-5, `rounded-4xl`. | 48 | 89 |
| input | h-8, rounded-lg | 39 | 95 |
| form (formsnap) | — | 36 | — |
| dialog | — | 26 | Dialog.Root 30 |
| textarea | — | 23 | 29 |
| label | — | 16 | — |
| card | `size` = default atau sm, `ring-1 ring-foreground/10`, rounded-xl, sub-komponen action/content/description/footer/header/title | 14 | Card.Root 25 |
| checkbox | — | 9 | — |
| progress | — | 8 | — |
| avatar | — | 5 | — |
| radio-group | — | 5 | — |
| table | — | 4 | Table.Root 4 |
| dropdown-menu | — | 3 | — |
| alert | — | 2 | Alert.Root 1 |
| skeleton | — | 2 | 3 |
| popover | — | 1 | — |
| tabs | — | 1 | Tabs.Root 1 |
| sonner | — | 1 | — |
| pagination | — | **0 (tidak terpakai)** | — |

Varian yang benar-benar dipakai:
- `variant=`: outline 110, ghost 23, secondary 21, destructive 18.
- `size=`: sm 54, icon 11, lg 1, icon-sm 1.

Elemen mentah di luar primitive:
- `<select` 48. Belum ada primitive Select.
- `<input` 10 dan `<button` 7.
- Pola kartu buatan sendiri `rounded-(xl|lg) border` muncul 116 kali, jauh lebih banyak dari Card.Root (25).

Ada tiga pola pager:
- `src/lib/features/admin/AdminPager.svelte`
- `src/lib/features/billing/Pager.svelte`
- `ui/pagination`, yang tidak terpakai.

Warna palet mentah (emerald/amber) ada 13 kemunculan di 10 file:
- `features/ai/{AnalysisResult,CareerPathResult,ScoreGauge}.svelte`
- `features/assessments/SkillBadgeItem.svelte`
- `features/chat/{ConversationView,PresenceDot}.svelte`
- `features/jobs-manage/ai-generate.svelte`
- `features/reviews/{RatingSummary,StarInput,StarRating}.svelte`

Gaya `<h1>`:
- `text-3xl font-extrabold tracking-tight` 42 kali, ditambah 8 kali dengan `break-words`.
- `text-2xl font-bold` 6 kali.
- `text-4xl…` 4 kali.
- Ada 5 varian lain.
- Belum ada komponen PageHeader.

Import `svelte/transition|animate|motion`: **0 file**. Padahal SRS UI-19 mewajibkan transisi.

## (2) Shell dan titik injeksi AppShell

**`src/routes/+layout.svelte`**
- Isinya: import `layout.css`, QueryClientProvider, `<ModeWatcher disableHeadScriptInjection/>`, `<Toaster/>`.
- Strukturnya `div.flex.min-h-dvh.flex-col`, lalu skip link `href="#main"` dengan teks `m.shell_skip_to_content`, lalu `<SiteHeader/>`, lalu `<main id="main" class="mx-auto w-full max-w-6xl flex-1 px-4 py-10">`, lalu `<SiteFooter/>`.
- Effect untuk account cache guard dan sinkron bahasa profil (FR-1202) ada di sini.
- **Ini titik injeksi utama.** Bungkus `<main>` dengan AppShell yang memilih tata letak dari `session.role` dan route group. `<main>` harus tetap **satu** dan `id="main"` tetap ada.

**`src/routes/+layout.ts`**: `ssr=false`, `prerender=false`, plus redirect locale.

**Layout per area:**
- `admin/+layout.svelte`: `<meta robots noindex>`, lalu `div.mx-auto.max-w-6xl.flex-col.gap-6` berisi `<AdminNav/>` dan children.
- `seeker`, `employer`, `campus` `/+layout.svelte`: hanya noindex dan `{@render children()}`. Tidak ada navigasi peran. **Di sini sidebar/rail per peran diinjeksi.**
- `(public)/+layout.svelte`: `div.min-h-dvh` untuk menjaga CLS (komentarnya menyebut NFR-107/807).
- `(auth)/messages/+layout.svelte`: `<ChatProvider>`. Guard-nya ada di `+layout.ts`: `requireRole(url,'seeker','employer')`.
- `(marketing)/+layout.ts`: ssr dan prerender bernilai true, plus `syncRenderLocale`. Shell untuk grup ini harus aman di-prerender, artinya tidak boleh bergantung pada session saat build.
- Guard ada di `admin|seeker|employer|campus/+layout.ts` lewat `requireRole` (`src/lib/guards.ts`).

**`src/lib/nav.ts`**: hanya berisi `localized(path)` dan tipe `LocalizedPath='/(marketing)'`. Belum ada model navigasi. Ini kandidat tempat definisi menu per peran.

**`src/lib/components/shell/`**:
- `SiteHeader.svelte`:
  - `header.sticky.top-0.z-40`.
  - Logo memakai `aria-label=m.shell_home_label`.
  - `<nav aria-label={m.shell_nav_main()}>` berisi `/jobs`, `/blog`, `/about`, `/pricing`, `/help`. Statis, tanpa active state. Di mobile `order-last w-full`, sehingga header menumpuk.
  - Di kanan, urutannya: LanguageSwitcher, ThemeToggle, MessagesLink, NotificationBell, AccountMenu.
- `SiteFooter.svelte`: 3 kolom (brand, product, legal).
- `ThemeToggle.svelte` (32 baris), label `shell_theme_toggle` = "Ganti tema".
- `LanguageSwitcher.svelte` (57 baris), berupa link.

**`src/lib/features/auth/AccountMenu.svelte`**:
- DropdownMenu dengan trigger Button ghost icon `aria-label=m.shell_account_menu` ("Menu akun").
- Item navigasi per peran memakai `goto()` tanpa `href`.
  - seeker: profile, applications, saved, saved/searches, campus.
  - employer/campus: organization. Employer juga: jobs, analytics, talent, billing. Campus juga: students, jobs.
  - Semua peran: account, lalu logout ("Keluar").
- Saat anonim, tampil link Daftar dan Masuk.
- Rute seeker yang tidak ada di menu ini: recommendations, assessments, ai/*, settings.

**`src/lib/features/admin/AdminNav.svelte`**: tab horizontal yang bisa digulir (10 link: dashboard sampai logs), `aria-label=m.admin_nav_label` ("Menu admin"), `aria-current` lewat `page.url.pathname`. Polanya bisa dipakai ulang untuk sidebar.

**Komponen terkait shell lain:**
- `features/chat/MessagesLink.svelte`
- `features/notifications/NotificationBell.svelte`, dengan testid `notification-bell` yang dipakai 6 kali di e2e.

**Batasan kepemilikan:** TODO §0.1 aturan 7 menyatakan `components/ui` hanya boleh diisi lewat `shadcn-svelte add`. Komponen shell custom (AppShell, Sidebar, BottomBar, PageHeader) karena itu harus diletakkan di `src/lib/components/shell/` atau `components/<baru>`.

## (3) Komponen state bersama

Lokasi: `src/lib/components/state/`, dengan barrel `index.ts`.

| Komponen | Isi | Dipakai di |
|---|---|---|
| `Loading.svelte` | `role=status aria-live=polite aria-busy=true`, N baris Skeleton h-5 | 68 file |
| `Empty.svelte` | ikon Inbox, `h2`, description, snippet `action`, `rounded-xl border-dashed py-12` | 53 file |
| `ErrorState.svelte` | `role=alert`, border dan background destructive, `h2`, tombol retry outline | 64 file |
| `Forbidden.svelte` | ikon ShieldX, **`h1`**, link outline ke `/` | 19 file |

Catatan:
- `Forbidden` memakai `h1`, jadi shell tidak boleh menambah `h1` lain.
- `settle()` di e2e menunggu `[aria-busy=true]` bernilai 0. Shell tidak boleh menyisakan skeleton yang `aria-busy` secara permanen.

## (4) `layout.css` dan `components.json`

**`src/routes/layout.css`** (131 baris):
- Import: `tailwindcss`, `tw-animate-css`, `shadcn-svelte/tailwind.css`, `@fontsource-variable/plus-jakarta-sans`, `@fontsource-variable/inter`.
- `@custom-variant dark (&:is(.dark *))`.
- `:root` dan `.dark` berisi token OKLCH: background, foreground, card, popover, primary (teal `oklch(0.47 0.1 185)`, dark `0.75 0.12 182`), secondary, muted, accent (oranye `0.72 0.17 55`), destructive, border, input, ring, chart-1..5, `--radius: 0.75rem`, sidebar-* lengkap (sudah ada tapi belum dipakai).
- **Belum ada token** success/warning/info. Itu sebabnya amber dan emerald ditulis mentah.
- `@theme inline`: `--font-sans` Plus Jakarta lalu Inter, pemetaan `--color-*` (termasuk sidebar), `--radius-sm` sampai `4xl` sebagai turunan `--radius`.
- `@layer base`: border-border, outline-ring/50, body bg/text, html font-sans.
- **Tidak ada utilitas custom** (`@utility`) maupun token tipografi atau shadow.

**`components.json`**: `style: "nova"`, `baseColor: neutral`, css `src/routes/layout.css`, alias `#lib/components`, `#lib/components/ui`, `#lib/utils`, `#lib/hooks`, `iconLibrary: lucide`, `menuColor: default`, `menuAccent: subtle`, registry shadcn-svelte.

## (5) Tes yang akan terdampak

Root: `C:/Users/Skirja/Documents/AeU/CPP401/findme-jobfinding/tests/e2e`.

**Proyek Playwright** (`playwright.config.ts`):
- `chromium` dan `mobile` (Pixel 7) di `ui/`
- `stack`
- `vitals` (web-vitals, serial)
- `journeys` dan `journeys-mobile`
- `security`

**Visual snapshot:** tidak ada (`toHaveScreenshot`/`toMatchSnapshot` = 0). Unit test komponen `*.svelte.test.ts` juga tidak ada, walaupun proyek browser Vitest sudah dikonfigurasi di `vite.config.ts:128`. Semua Vitest yang ada adalah `*.test.ts` logika, jumlahnya 37.

**Jumlah selector:** getByTestId 553 (172 ID unik, 420 `data-testid` di src), getByRole 336, getByLabel 247, getByText 191 (96 di antaranya literal copy Indonesia, di 18 file), `locator('…')` CSS 57, `.first()` 47, `.nth(` 12.

Selector rapuh terhadap redesign shell:
1. **`getByRole('button',{name:'Masuk'}).last()`** muncul sekitar 20 kali, di `stack/a11y.ts:22`, `journeys/support.ts:56`, `auth-`, `admin-`, `ai-`, `assessments-`, `blog-s19`, `chat-`, `notification-`, `profile-`, `recommendations-`, `reviews-s20`, `talent-`. Nama dicocokkan sebagai substring dan bergantung pada urutan DOM. Tombol bernama "Masuk…" yang diletakkan setelah form, misalnya di bottom bar, akan merusaknya.
2. **Duplikasi kontrol menyebabkan strict-mode violation.** Kalau ThemeToggle, LanguageSwitcher, atau AccountMenu dirender dua kali (header dan drawer/bottom bar), selector berikut gagal: `getByRole('button',{name:'Ganti tema'})` di `ui/i18n-theme.e2e.ts` dan `stack/web-vitals-q3.e2e.ts:121,148`; `getByRole('link',{name:'English'|'Bahasa Indonesia'})` di `ui/i18n-theme.e2e.ts` dan `ui/auth-pages.e2e.ts:7`; `getByRole('button',{name:'Menu akun'})` di `stack/auth-journey.e2e.ts:76` dan `notification-journey.e2e.ts:70`.
3. **`getByRole('navigation',{name:'Main'})`** di `ui/i18n-theme.e2e.ts:23`. Label nav header harus tetap `shell_nav_main` dan berisi link "About".
4. **`menuitem 'Keluar'`**: AccountMenu harus tetap DropdownMenu ber-role menu.
5. **`stack/keyboard-q3.e2e.ts`** (TC-NFR-302):
   - Tab pertama harus mendarat di skip link "Langsung ke konten utama". Setelah Enter, URL berakhir `#main` dan Tab berikutnya harus berada di dalam `<main>`.
   - Shift+Tab dari "Ganti tema" harus mendarat di elemen yang memuat "English". Artinya LanguageSwitcher harus tepat sebelum ThemeToggle dalam urutan DOM.
   - `tabUntil(...'Menu akun')` di `/seeker` dibatasi **60 stop**. Sidebar yang diletakkan sebelum header di DOM bisa melewati batas itu.
   - Pengecekan `obscured` memakai `elementFromPoint`. Sidebar atau bottom bar fixed tidak boleh menutupi elemen yang sedang fokus.
   - Indikator fokus membandingkan outline, shadow, border, dan background antara fokus dan blur.
   - Satu halaman publik harus punya kurang dari 150 tab stop.
6. **`stack/a11y.ts` `settle()`**: `page.locator('main')` harus tepat satu, dan `[aria-busy="true"]` harus 0. `links()` mengambil `main a[href]` sesuai urutan halaman untuk mencari rute dinamis, jadi nav peran harus berada **di luar** `<main>`.
7. **`stack/a11y-q3.e2e.ts`**: axe WCAG 2.2 AA di light dan dark untuk semua halaman per peran. Hasil `color-contrast` yang `incomplete` ikut dihitung gagal. Background translucent atau berlapis (misalnya `bg-background/90 backdrop-blur`, glass) berisiko "needs review".
8. **`stack/web-vitals-q3.e2e.ts`**: LCP < 2500 ms, INP < 200 ms, CLS < 0.1 dengan CPU 4x di viewport ponsel. Selector: `getByRole('main').getByLabel('Kata kunci')`. Shell yang bergeser setelah session bootstrap (sidebar muncul belakangan) berisiko menaikkan CLS.
9. **`getByRole('heading',{level:1})`** (i18n-theme, keyboard): `h1` hanya boleh satu per halaman, jadi shell tidak boleh memakai `h1`. Selain itu `/help` harus punya 8 `h2` di dalam main (`ui/i18n-theme.e2e.ts:84`).
10. **Struktur DOM yang dikunci tes:**
    - `stats.locator('dd').nth(0..1)` dan `totals.locator('dd').nth(0..2)`: harus tetap `<dl>` (dashboard campus dan analytics).
    - ID: `#verification`, `#skills`, `#experiences`, `#badges`, `#pref-et-${type}`.
    - `[data-testid="status-option"][data-status=…]`.
    - `getByTestId('resolve-action').locator('option')`: harus tetap `<select>` native.
    - `getByTestId('career-steps').locator('> li')`.
    - `navigation {name:'Halaman', exact}` untuk pagination.
    - `[data-testid="application-timeline"] [aria-current="step"]`.
11. **Literal copy Indonesia** di getByText (96 kemunculan) dan nama role: "Lihat halaman publik", "Buka halaman tagihan", "Siapkan organisasi", "Preferensi notifikasi", "Kembali ke notifikasi", "Transaksi", "Keluarkan", dan lain-lain. Mengubah copy atau menyamakan sapaan berarti tes ini ikut diubah, dan perubahan SRS/spec harus ada di PR yang sama.
12. **`src/lib/messages.test.ts`** (TC-NFR-310): kunci `id` dan `en` harus identik, tidak kosong, placeholder sama, dan variant hanya memakai nama yang dideklarasikan. Semua kunci baru (nav, shell) wajib ada di kedua locale. Katalognya tunggal dengan kunci berprefiks fitur: `messages/{id,en}.json`, masing-masing 2190 dan 2250 baris.
13. Ada flaky yang sudah dikenal dan tidak terkait redesign: TC-UI-1201/1203/1204 saat paralel (`ai_docs/CURRENT_STATE.md:779`).

## (6) Dependensi yang diizinkan

Sumber: `ai_docs/TDD.md`, §7.3 baris 411–423 dan §10 baris 511–564.
- UI: Tailwind v4, shadcn-svelte/Bits UI, `@lucide/svelte`.
- State: hanya runes, tanpa store library.
- Lainnya: TanStack Query, superforms dengan Zod 4, Paraglide, mode-watcher, svelte-sonner, LayerChart, Vitest dan vitest-browser-svelte, Playwright.
- Dev e2e: `@axe-core/playwright` 4.14.0 (ADR-0035).

Paket yang ada di `package.json` tapi tidak tercantum di §7.3/§10 (output CLI): `@fontsource-variable/*`, `tw-animate-css`, `tailwind-variants`.

**`@material/material-color-utilities` tidak disebut di mana pun** di `ai_docs` (grep "material-color" = 0). Kalau mau dipakai:
- AGENTS §5 mewajibkan satu paragraf justifikasi di PR.
- Karena ini kategori baru (mesin palet atau tema dinamis), kemungkinan besar perlu ADR baru.
- Alternatif tanpa dependensi: token OKLCH statis yang ditulis tangan di `layout.css`.

Batasan spesifikasi yang relevan (`ai_docs/SRS.md:900-924`):
- UI-06: admin panel memakai sidebar navigation.
- UI-07: chat dengan daftar percakapan di kiri dan jendela di kanan.
- UI-13: breakpoint 320/768/1024.
- UI-16: Duolingo-inspired, teal primary, oranye accent.
- UI-17: Plus Jakarta Sans lalu Inter.
- UI-18: shadcn, Bits, Tailwind v4, lucide.
- UI-19: Svelte transitions, motion, `animate`.
- UI-23: LayerChart.

AGENTS §4 juga melarang CSS framework selain Tailwind dan state library.

## (7) Format slice (`ai_docs/TODO.md`)

**Slice template** ada di baris 165–186, berisi 9 langkah: Read, Contract, Tests first (red), Migrations, Backend, Frontend + UI states + id/en, Seeds, Run gen/lint/typecheck/test/e2e, TRACEABILITY. Ditutup dengan blok "Done when (every slice)".

**Header per slice** (contoh S19 di baris 572 dan S20 di baris 583):
```
## S20 — Company reviews
- **FRs:** FR-1101 → FR-1104 (4)
- **Depends on:** S3, S17
- **Owns:** `path/**`, ...
- **Data:** ...            (opsional)
- **Events produced:** ... (opsional)
Tasks
- [x] ...
**Done when** ...          (opsional)
```

Slice Q memakai checklist ditambah paragraf "Delivered note (tanggal, ADR)", di baris 596–622.

Graf dependensi mermaid ada di baris 21–37, saat ini `S20 … → Q1 → Q2 → Q3 → Q4 → D1 → D2`. Slice U1..U7 perlu node dan edge baru, kemungkinan setelah Q3 dan sebelum Q4.

**`ai_docs/TRACEABILITY.md`:**
- Coverage summary (`| Slice | FRs |`) di baris 13.
- Matrix `| FR | Priority | Requirement (short) | Slice | Test ID | Status |` di baris 42.
- Tabel NFR `| NFR group | Verified in |` di baris 241. Baris NFR-3xx berisi `TC-NFR-302` dan `TC-NFR-310`.
- Tabel `### Q2 security gate tests` `| NFR | Test ID | Where | Status |` di baris 256.

Tidak ada FR baru yang khusus redesign. U-slice akan dipetakan ke UI-xx atau NFR-3xx dengan test ID baru, misalnya `TC-UI-<n>` atau `TC-NFR-302`. Itu butuh baris atau tabel baru, misalnya "UI requirements", karena matriks sekarang hanya berisi FR.

Input yang sudah ada: `ai_docs/ui-ux-audit.md`, belum di-commit. Isinya 141 temuan (14 High) dengan tema T1 "area peran tanpa navigasi persisten".

## (8) Halaman per peran dan perkiraan kompleksitas

Hampir semua `+page.svelte` adalah wrapper 5–12 baris. Kompleksitas sebenarnya ada di `src/lib/features/<f>/*Page.svelte`. Total `.svelte` di `features` 19 211 baris. Per folder: admin 4144, applications 1757, profile 1697, jobs-manage 1513, organization 1216.

**Publik / marketing**

| Rute | Ukuran |
|---|---|
| `/` | 82 |
| about | 25 |
| help | 29 |
| legal | ~22 |
| pricing | 73, ditambah PlanCards 58 |
| `/jobs` | JobSearchPage 221 + SearchFilters 171 |
| `/jobs/[slug]` | JobDetailView 242 |
| `/organizations/[slug]` | PublicOrganizationView 163 |
| reviews | OrganizationReviewsPage 191 |
| `/blog` | BlogIndexPage 148 |
| blog/[slug] | BlogArticleView 68 |
| invitations/accept | 60 |
| `+error` | 33 |

**Auth dan bersama**

| Rute | Ukuran |
|---|---|
| login | 99 |
| register | 187 |
| forgot | 64 |
| reset | 90 |
| verify | 84 |
| oauth/callback | 37 |
| AuthCard | 35 |
| account | 74 |
| messages | Inbox 144 |
| messages/[id] | ConversationView 541 |
| notifications | NotificationCenter 224 |
| preferences | 35 |

**Seeker**

| Rute | Ukuran |
|---|---|
| `/seeker` | 59 + RecommendationsWidget 70 + InvitationsWidget 160 |
| profile | 177, plus form section di `features/profile` |
| profile/preview | PublicProfileView 164 |
| settings | 72 + PreferencesForm 173 |
| applications | MyApplicationsPage 117 |
| applications/[id] | ApplicationDetailPage 125 |
| saved | SavedJobsPage 90 |
| saved/searches | 220 |
| recommendations | 132 |
| assessments | 150 |
| assessments/[id] | AssessmentRunner 332 |
| ai/resume | 196 |
| ai/career | 179 |
| campus | AffiliationPage 99 |

**Employer**

| Rute | Ukuran |
|---|---|
| `/employer` | 32 + OrganizationPrompt 37 |
| organization | OrganizationPage 136 |
| jobs | MyJobsPage 205 |
| jobs/new dan [id] | JobEditPage 138 + JobEditor 526 + ai-generate 197 |
| applicants | 22 |
| applicants/[job] | ApplicantsPage 548 |
| applicants/[job]/[user] | ApplicantProfilePage 61 |
| analytics | AnalyticsPage 265 |
| talent | TalentSearchPage 279 |
| talent/[user] | 67 |
| billing | BillingPage 180 |
| invoices/[id] dan result | InvoiceView 176 |

**Campus**

| Rute | Ukuran |
|---|---|
| `/campus` | CampusDashboardPage 170 |
| students | CampusStudentsPage 265 |
| organization | 136 (dipakai bersama employer) |
| jobs | 205 (dipakai bersama) |
| jobs/new dan [id] | dipakai bersama JobEditor |
| applicants/[job] | 548 (dipakai bersama) |
| applicants/[job]/[user] | 61 (dipakai bersama) |

**Admin** (semua lewat AdminNav)

| Rute | Ukuran |
|---|---|
| dashboard | 123 |
| users | 234 |
| users/[id] | 156 |
| organizations | 130 |
| jobs | 252 |
| reports | 207 |
| reviews | AdminReviewsPage 249 |
| analytics | 159 |
| billing | Subscriptions 225 |
| billing/plans | 160 + PlanFormDialog 208 |
| billing/transactions | 270 |
| cms | ContentListPage 195 |
| cms/new dan [id] | ContentEditorPage 58 + ContentEditor 367 |
| logs | 267 |

**Komponen paling berat:**
- ApplicantsPage 548
- ConversationView 541
- JobEditor 526
- ContentEditor 367
- AssessmentRunner 332
- TalentSearchPage 279
- TransactionsPage 270