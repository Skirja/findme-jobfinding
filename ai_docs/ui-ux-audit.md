# Laporan Audit UI/UX: FINDME (apps/web)

**Tanggal:** 25 November 2026 · **Cakupan:** design system & shell, area publik/marketing, auth & komunikasi (chat, notifikasi), seeker, employer, campus & admin · **Metode:** review kode statis. Setiap temuan sudah dicek ulang oleh verifier. Temuan yang terbantah sudah dibuang. Severity yang dipakai adalah hasil penyesuaian verifier.

**Jumlah temuan terverifikasi:** 141 (0 Critical, 14 High, 58 Medium, 69 Low). Setelah duplikat digabung, High menjadi 12 isu unik.

---

## 1. Ringkasan eksekutif

Fondasi teknis UI FINDME sudah kuat. Token warna OKLCH lengkap untuk light dan dark. Tema tidak berkedip saat dimuat (tanpa FOUC). Komponen state bersama (Loading, Empty, ErrorState, Forbidden) dipakai di lebih dari 80 tempat. Semua teks lewat paraglide dan kelengkapannya dijaga tes. Dasar aksesibilitas juga sudah ada: skip link, landmark, dan live region. Masalah terbesarnya ada di arsitektur informasi. Area seeker, employer, dan campus tidak punya navigasi peran yang persisten, sehingga fitur inti tersembunyi di dropdown avatar dan dasbornya nyaris kosong. Ada dua pelanggaran spesifikasi yang berulang. Pertama, state filter dan paginasi tidak disimpan di URL di banyak halaman non-admin, padahal TDD §7.5 mewajibkannya. Kedua, SRS UI-19 (Svelte transitions dan page transitions) belum diimplementasikan sama sekali. Risiko kehilangan data dan salah aksi juga nyata. Tidak ada peringatan perubahan belum disimpan di seluruh aplikasi, dan "Terbitkan" di editor lowongan maupun CMS menerbitkan versi lama. Beberapa aksi destruktif, misalnya hapus resume atau ubah status pelamar yang memicu email, jalan tanpa konfirmasi. Di mobile, CTA "Lamar" baru terlihat setelah seluruh deskripsi lowongan, header menumpuk di 320px, dan target sentuh tidak seragam. Funnel konversi publik juga bocor: CTA landing mengarah ke login, dan tamu yang menekan "Lamar" kehilangan konteks lowongan saat mendaftar.

**Skor kasar per dimensi (1 = buruk, 5 = sangat baik)**

| Dimensi | Skor | Alasan singkat |
|---|---|---|
| Konsistensi visual | 3 | Token dan tema matang, tetapi warna emerald/amber ditulis mentah, ada dua gaya kartu, skala heading tidak dikodifikasi, semantik badge berbeda antar modul, dan ada tiga pola pager |
| Navigasi / IA | 2 | Tiga area peran tanpa nav, menu avatar merangkap navigasi utama, ada dead-end di lowongan organisasi dan inbox kosong, nav header tanpa active state |
| Form & feedback | 3 | Superforms + Zod rapi dan label submit konsisten. Kekurangannya: tidak ada guard perubahan belum disimpan, error tampil jauh dari tombol, pesan server mentah, input gaji menolak format "5.000.000" |
| State wajib (TDD §7.5) | 3 | Loading, empty, error, dan forbidden sangat konsisten (nilai 4–5). Persistensi filter dan paginasi di URL dilanggar di seeker, employer, campus, notifikasi, dan chat |
| Mobile | 2 | CTA lamar terkubur di bawah, header 3 baris dan sticky offset salah di 320px, target sentuh 28–32px tidak seragam, Enter di chat mobile langsung mengirim, panel filter talent menutupi hasil |
| Aksesibilitas | 3 | Fondasinya baik. Kekurangannya: urutan heading tidak konsisten, aria-live pada seluruh daftar chat, label tombol berulang, chip X sekitar 16px (gagal WCAG 2.5.8), peringatan timer hanya lewat warna |
| Copy & i18n | 3 | Cakupan i18n penuh dan dites. Kekurangannya: sapaan "Anda" dan "kamu" bercampur, istilah tidak konsisten (CV/Resume, Skill/Keahlian, terbit/publikasi), plural en salah ("1 credits"), copy landing menjanjikan filter yang tidak ada |

---

## 2. Tema sistemik lintas area

### T1. Area peran tanpa navigasi persisten (High)
- **Masalah:** layout seeker, employer, dan campus hanya berisi `{@render children()}`, sedangkan admin punya `AdminNav`. Satu-satunya navigasi adalah `AccountMenu` di balik ikon avatar. Menu itu memakai `goto()` tanpa href (tidak bisa dibuka di tab baru), tanpa aria-current, dan berisi sekitar 8–10 item. Untuk seeker, menu itu tidak memuat Rekomendasi, Asesmen, Alat AI, maupun Pengaturan. Nav header statis untuk semua peran, berisi link publik saja dan tanpa active state. Bagi employer, "Lowongan" di header justru membuka pencarian publik.
- **Lokasi:** `routes/seeker/+layout.svelte:11`, `routes/employer/+layout.svelte:11`, `routes/campus/+layout.svelte:11`, `lib/features/auth/AccountMenu.svelte:40-91`, `lib/components/shell/SiteHeader.svelte:11-39`, `routes/employer/applicants/+page.svelte:15-21`.
- **Temuan tergabung:** design-system-01, seeker-04, employer-01 (High); campus-admin-09 (M); auth-comms-21, design-system-04 (L); sebagian public-11.

### T2. State filter dan paginasi tidak disimpan di URL, melanggar TDD §7.5 (High/Medium)
- **Masalah:** `let page = $state(1)` dan filter lokal sejenis membuat Back, refresh, dan berbagi link selalu reset ke halaman 1 tanpa filter. Admin, JobSearch, Assessments, dan Recommendations sudah memakai pola URL yang benar, jadi aplikasi juga tidak konsisten dengan dirinya sendiri. Link "Kembali" di beberapa halaman detail di-hardcode tanpa query.
- **Lokasi:** `ApplicantsPage.svelte:48-54`, `MyJobsPage.svelte:27-29`, `TalentSearchPage.svelte:47`, `AnalyticsPage.svelte:32-34`, `MyApplicationsPage.svelte:18-21`, `SavedJobsPage.svelte:18-19`, `ResumeAnalyzerPage.svelte:36`, `CareerGuidePage.svelte:33`, `CampusStudentsPage.svelte:30-34`, `NotificationCenter.svelte:31-33`, `chat/Inbox.svelte:19`; link kembali di `ApplicantProfilePage.svelte:25`, `CandidateProfilePage.svelte:21`, `UserDetailPage.svelte:65-71`, `ContentEditorPage.svelte:29-35`.
- **Temuan tergabung:** employer-03 (High); design-system-12, seeker-08, auth-comms-09, campus-admin-04 (M); campus-admin-11 (L).

### T3. Tidak ada perlindungan perubahan belum disimpan, dan "Terbitkan" memakai versi lama (High)
- **Masalah:** grep `beforeNavigate|beforeunload|tainted` di `src` tidak menemukan apa pun. Form panjang (lowongan, CMS, profil) dan dialog (pengalaman, surat lamaran) kehilangan isian tanpa peringatan. Hal yang sama terjadi saat ganti bahasa, karena prosesnya memicu full reload. Tombol "Terbitkan" di editor lowongan dan CMS menerbitkan versi tersimpan, bukan isi form. Pengguna tes berwaktu bisa keluar dengan satu klik tanpa konfirmasi.
- **Lokasi:** `JobEditPage.svelte:105-130`, `ContentEditor.svelte:91-346`, `LanguageSwitcher.svelte:27-35`, `AssessmentRunner.svelte:153-159`, `ApplyPanel.svelte:133-140`, `EntryList.svelte:102-116`.
- **Temuan tergabung:** employer-05, campus-admin-01 (High); campus-admin-12, design-system-15, seeker-02 (M); seeker-17, seeker-23 (L).

### T4. Aksi destruktif tanpa konfirmasi atau undo, dan polanya tidak konsisten (High/Medium)
- **Masalah:** EntryList, saved search, dan aksi bulk sudah memakai dialog konfirmasi. Aksi berikut tidak: hapus resume, video CV, keahlian, foto galeri, notifikasi, dan undangan anggota; ubah status pelamar non-final (tidak bisa mundur dan mengirim email); serta sembunyikan rekomendasi. Banyak dialog destruktif admin juga tidak punya tombol "Batal", dan resolve laporan default-nya "Beri peringatan".
- **Lokasi:** `ResumeManager.svelte:143-149`, `VideoCvSection.svelte:183-196`, `SkillsSection.svelte:129-136`, `ApplicantsPage.svelte:181-192`, `PhotoGallery.svelte:44-105`, `MemberList.svelte:128-166`, `NotificationItem.svelte:75-84`, `RecommendationsPage.svelte:35-40`, `ResolveReportDialog.svelte:43-171`, `SuspendForm/BanForm/RejectOrgForm/JobRemoveDialog`.
- **Temuan tergabung:** seeker-03, employer-04 (High); employer-15, campus-admin-05 (M); auth-comms-18, seeker-18, campus-admin-24 (L).

### T5. Dasbor dan onboarding tidak memberi status maupun langkah berikutnya (High/Medium)
- **Masalah:** dasbor employer berisi tiga tombol dan Empty "Belum ada yang bisa ditampilkan di sini." yang tampil apa pun datanya. Dasbor seeker berisi 8 tombol setara tanpa link Profil dan tanpa ringkasan. Setelah registrasi tidak ada info soal email verifikasi. Meter kelengkapan profil menampilkan teks statis dan mengklaim ambang 60% yang tidak ditegakkan sistem (UC-04 perlu dikonfirmasi ke owner).
- **Lokasi:** `routes/employer/+page.svelte:16-31`, `routes/seeker/+page.svelte:14-59`, `(auth)/register/+page.svelte:57-64`, `CompletenessMeter.svelte:14-16`.
- **Temuan tergabung:** employer-02 (High); seeker-05, seeker-06, auth-comms-04 (M); design-system-18 (L).

### T6. Funnel konversi publik bocor (High/Medium)
- **Masalah:** CTA landing "Mulai sekarang" mengarah ke `/login`. Hero tidak punya jalur ke `/jobs`, dan kartu audiens tidak bisa diklik. Tamu yang menekan "Lamar" hanya ditawari login, dan link "Daftar" di halaman login membuang `?next`. CTA "Daftar sebagai perusahaan" membuka form dengan peran default seeker. Alur OAuth untuk akun baru bisa mentok di syarat usia. Di mobile, CTA Lamar baru muncul setelah seluruh isi lowongan.
- **Lokasi:** `(marketing)/+page.svelte:42-82`, `ApplyPanel.svelte:33-98`, `(auth)/login/+page.svelte:90-95`, `pricing/+page.svelte:52-57`, `register/+page.svelte:37`, `OAuthButtons.svelte:30-39`, `JobDetailView.svelte:77-207`.
- **Temuan tergabung:** public-04, public-05 (High); public-01, public-02, public-12, auth-comms-02 (M); design-system-19 (L).

### T7. Target sentuh dan ukuran primitive tidak seragam (Medium)
- **Masalah:** ukuran dasar Button `h-8`/`h-7`/`size-8`, Input `h-8` (`input.svelte:28/41`), dan `selectClass` `h-8` (diimpor dari modul profile oleh 25 file). Penambal `max-sm:min-h-11` hanya ada di sekitar 20 file (AI, asesmen, rekomendasi, chat, campus), sementara header, admin, billing, jobs-manage, dan form auth tidak memakainya. Ukuran 28–32px masih lolos WCAG 2.5.8 AA. Pengecualiannya tombol X chip keahlian (sekitar 16px, gagal AA). Link nav header sekitar 20px tingginya.
- **Lokasi:** `ui/button/button.svelte:22-27`, `ui/input/input.svelte:28,41`, `features/profile/form.ts:14-15`, `SkillPicker.svelte:92-99`, `LanguageSwitcher.svelte:51`.
- **Temuan tergabung:** design-system-07, campus-admin-10 (L); public-10, auth-comms-11, seeker-09, employer-14 (M).

### T8. Header mobile di 320px dan offset sticky hardcoded (Medium)
- **Masalah:** di bawah sm, nav header turun ke baris kedua. Di 320px cluster ikon ikut wrap, sehingga header sticky setinggi sekitar 85px (375px) sampai sekitar 125px (320px). Elemen sticky `top-16` (timer asesmen dan bulk-bar pelamar) terpotong sekitar 21px di ponsel umum dan hampir tertutup di 320px. Tidak ada token `--header-height`, dan tidak ada tes e2e di 320px (journeys-mobile memakai Pixel 7, 412px). Overflow horizontal nav di 320px masih estimasi (sekitar 290px vs 288px).
- **Lokasi:** `SiteHeader.svelte:20-50`, `AssessmentRunner.svelte:207`, `ApplicantsPage.svelte:335`.
- **Temuan tergabung:** design-system-02, design-system-03, seeker-01, public-11 (M).

### T9. Feedback error tidak terlihat atau tidak manusiawi (Medium)
- **Masalah:** `ErrorState` menampilkan `error.message` mentah dari server (bahasa Inggris, misalnya "authentication required", "not found") di admin, AI, applications, billing, chat, notifikasi, dan akun. Error submit di form panjang (lowongan, asesmen) tampil di atas halaman, jauh dari tombol, tanpa scroll atau fokus. Registrasi menampilkan alert generik "Terjadi kesalahan" untuk VALIDATION_FAILED. Label loading "Menyimpan..." dipakai untuk hapus, blokir, kirim laporan, dan kirim ulasan.
- **Lokasi:** `components/state/ErrorState.svelte:14-16`, `JobEditor.svelte:116,519`, `AssessmentRunner.svelte:179-199,266-273`, `register/+page.svelte:65-69`, `ChangePasswordForm.svelte:39`.
- **Temuan tergabung:** auth-comms-01, employer-07, seeker-11 (M); auth-comms-03, public-16, campus-admin-23 (L).

### T10. Paginasi: tiga pola, tanpa fokus atau scroll, dan kunci pesan dipinjam (Medium/Low)
- **Masalah:** pencarian lowongan memakai Prev/Next `size sm` (28px) dan kunci `billing_*`. Blog dan ulasan memakai halaman bernomor dengan aria-current. Billing `Pager` (sebuah `<div>`, bukan `<nav>`) diimpor 9 file non-billing, berdampingan dengan `AdminPager` yang hampir identik. Pindah halaman tidak menggulir atau memfokus ke awal daftar.
- **Lokasi:** `JobSearchPage.svelte:189-216`, `BlogIndexPage.svelte:103-145`, `billing/Pager.svelte:6-18`, `admin/AdminPager.svelte:11`.
- **Temuan tergabung:** public-09, design-system-12 (M); seeker-21, employer-20 (L).

### T11. Design token semantik dan konsistensi visual (Low, sistemik)
- **Masalah:** belum ada token `success`, `warning`, `info`, dan `destructive-foreground`, sehingga emerald/amber mentah dipakai di sekitar 10 file. `--accent` diisi oranye brand, padahal shadcn memakai token itu untuk hover dan fokus, sehingga item menu akun menyala oranye. Semantik badge berbeda antar modul: "Ditandai" berwarna primer, sedangkan status invoice gagal, kedaluwarsa, dan menunggu tampil sama. Badge "Sponsor" dan "Unggulan" juga identik. Toast sukses dan error tampil sama. Ada 50 Card.Root berdampingan dengan sekitar 113 panel ad-hoc. Skala heading tidak dikodifikasi.
- **Temuan tergabung:** design-system-08, -09, -11, -14, -21, campus-admin-17, employer-21, public-23 (L).

### T12. Copy dan i18n: sapaan, istilah, dan plural (Medium/Low)
- **Masalah:** sapaan bercampur, sekitar 18 baris "Anda" vs sekitar 63 baris "kamu". Bahkan keluarga `state_*` pun bercampur (`state_error_body` "Anda" vs `state_forbidden_body` "kamu"). Istilah tidak konsisten: CV/Resume, Keahlian/Skill/keterampilan, Terbitkan/dipublikasikan, Pemberi kerja/Perusahaan/"employer", Invoice/Tagihan, Quick apply/Lamar cepat, serta "(UTC)" di analitik. Di en, ejaan organisation/organization bercampur, Log in/sign-in bercampur, dan plural salah ("1 credits", "1 applicants"). Copy landing menjanjikan filter industri dan durasi magang yang tidak ada di FR-312.
- **Temuan tergabung:** public-03, employer-17 (M); design-system-17, public-15, auth-comms-19, seeker-15, employer-18 (L).

### T13. UI-19 (motion) dan persepsi performa (Medium/Low)
- **Masalah:** tidak ada `navigating`, `onNavigate`, `svelte/transition`, `svelte/animate`, maupun `svelte/motion` di seluruh `src`. Yang ada hanya tw-animate pada dialog. Cold load SPA menampilkan layar kosong tanpa splash. Skeleton generik (87 pemakaian `<Loading>`) tidak menyerupai bentuk konten. Proses AI yang bisa sampai 30 detik hanya ditemani skeleton statis, dan riwayat tidak bisa diklik selama proses. Landing terasa datar dibanding arahan "friendly, Duolingo-inspired" (UI-16).
- **Temuan tergabung:** design-system-06, seeker-14 (M); design-system-13, public-26 (L).

### T14. Moderasi admin bekerja dengan UUID, tanpa konteks (High/Medium)
- **Masalah:** antrean laporan hanya menautkan target bertipe user. Lowongan, organisasi, pesan, dan ulasan tampil sebagai UUID. Moderasi lowongan tidak memberi akses ke isi lowongan, padahal tombol "Setujui" langsung mengeksekusi. Log audit meminta filter UUID dan menampilkan "Oleh admin 0190…". Chip filter organisasi fallback ke UUID. Nama organisasi yang berupa link ternyata memfilter, bukan membuka profil. Sebagian perbaikan butuh perubahan kontrak lebih dulu.
- **Temuan tergabung:** campus-admin-02, -03 (High); campus-admin-08 (M); campus-admin-15, -16 (L).

### T15. Struktur heading dan label aksesibel (Low, sistemik)
- **Masalah:** Empty dan ErrorState selalu merender `<h2>`, termasuk di dalam SectionCard yang juga h2. Forbidden memakai `<h1>`, sehingga halaman admin punya dua h1. Halaman 404 dan 500 tanpa h1. Halaman percakapan di mobile juga tanpa h1. Label tombol berulang tanpa konteks ("Buka", "Keluarkan", "Hapus foto", "Hapus notifikasi"). Ada `role=tab` tanpa tabpanel maupun navigasi panah.
- **Temuan tergabung:** design-system-10, seeker-22, auth-comms-17, auth-comms-20, campus-admin-20, -21, -22 (L); bagian aria-label di employer-15 (M).

---

## 3. Temuan prioritas (Critical & High)

Tidak ada temuan Critical. Berikut 12 isu High unik setelah duplikat digabung.

| ID | Judul | Lokasi | Dampak | Rekomendasi |
|---|---|---|---|---|
| H-01 (design-system-01, seeker-04, employer-01) | Area seeker, employer, dan campus tanpa navigasi peran persisten | `routes/{seeker,employer,campus}/+layout.svelte:11`; `AccountMenu.svelte:40-91`; `SiteHeader.svelte:11-17` | Fitur inti (AI, asesmen, pengaturan, tagihan) hanya bisa dicapai lewat dropdown atau dasbor. Seeker butuh 3 klik dari Lamaran ke Analisis resume (tepat di batas NFR-308). Tidak ada penanda "saya di mana", dan "Lowongan" di header menyesatkan employer | Buat `RoleNav` bersama dengan konfigurasi per peran di satu modul (pola AdminNav + aria-current; tab gulir di mobile, sidebar di lg). Ringkas AccountMenu menjadi Akun, Dasbor, dan Keluar, dengan item berupa `<a href>` |
| H-02 (employer-03) | Filter, sort, dan halaman di area employer tidak disimpan di URL (TDD §7.5) | `ApplicantsPage.svelte:48-54`; `MyJobsPage.svelte:27-29`; `TalentSearchPage.svelte:47`; `AnalyticsPage.svelte:32-34` | Rekruter kehilangan filter dan halaman setiap kali membuka profil pelamar lalu kembali. Ini friksi terbesar di alur screening yang berulang | Helper bersama untuk membaca dan menulis `searchParams` dengan `goto(..., {replaceState, keepFocus, noScroll})`. Link "Kembali" meneruskan query. Terapkan juga ke seeker, campus, notifikasi, dan chat (T2) |
| H-03 (public-04) | Tamu yang menekan "Lamar" hanya diarahkan ke login, dan link Daftar membuang `next` | `ApplyPanel.svelte:33-35,94-98`; `login/+page.svelte:90-95`; `SaveJobButton.svelte:45-59` | Pencari kerja baru kehilangan konteks lowongan saat mendaftar. Ini titik drop-off utama dari detail lowongan ke registrasi | Tampilkan dua aksi untuk tamu: "Daftar untuk melamar" (`/register?next=`) dan "Sudah punya akun? Masuk". Teruskan `next` di antara login dan register (seperti pola `withNext()` di invitations) |
| H-04 (public-05) | Di mobile, CTA "Lamar" baru muncul setelah seluruh isi lowongan | `JobDetailView.svelte:77-78,199-207` | Memperlambat alur utama seeker (target NFR-312: quick apply di bawah 1 menit) dan menurunkan konversi dari mobile | Tambahkan bar CTA sticky di bawah layar untuk `<lg` (Lamar + Simpan), atau tampilkan ringkasan ApplyPanel di header detail pada mobile |
| H-05 (public-06) | Daftar "Lowongan terbuka" di profil organisasi tidak bisa diklik | `PublicOrganizationView.svelte:151-161` | Jalan buntu di alur riset perusahaan lalu melamar, padahal `slug` sudah tersedia | Bungkus judul dengan link `/jobs/{slug}` (pola JobCard), lalu tambahkan "Lihat semua lowongan" ke `/jobs?organization_id=` |
| H-06 (seeker-03) | Hapus resume, video CV, dan keahlian langsung jalan tanpa konfirmasi | `ResumeManager.svelte:143-149`; `VideoCvSection.svelte:183-196`; `SkillsSection.svelte:129-136` | File dan status verifikasi keahlian hilang permanen dengan satu klik. Tombol Hapus resume berada tepat di sebelah "Jadikan utama". Perilakunya juga tidak konsisten dengan EntryList | Pakai dialog konfirmasi yang sama dengan EntryList. Sebut nama file atau keahlian di dialog, dan beri peringatan khusus untuk resume utama atau keahlian terverifikasi |
| H-07 (employer-02) | Dasbor employer kosong ("Belum ada yang bisa ditampilkan di sini.") | `routes/employer/+page.svelte:16-31`; `messages/id.json:34` | Halaman pertama setelah login tidak memberi status maupun langkah berikutnya, sehingga produk terkesan rusak, termasuk bagi employer yang punya banyak pelamar | Isi dasbor dari query yang sudah ada: lowongan aktif dan draf, pelamar baru, sisa kuota, verifikasi organisasi, dan checklist onboarding. Hapus Empty generik |
| H-08 (employer-04) | Ubah status pelamar non-final tanpa konfirmasi dan tanpa undo | `ApplicantsPage.svelte:181-192`; `status.ts:238-243` | Salah klik memajukan pipeline (yang tidak bisa mundur) dan mengirim email ke pelamar (FR-338). Aksi bulk sudah dikonfirmasi, aksi satuan belum | Pakai StatusConfirmDialog untuk setiap perubahan (minimal untuk lompatan lebih dari satu tahap), atau toast "Urungkan" dengan penundaan sebelum request dikirim |
| H-09 (employer-05) | "Terbitkan" di editor lowongan menerbitkan versi tersimpan, dan tidak ada peringatan perubahan belum disimpan | `JobEditPage.svelte:105-130`; `JobEditor.svelte:519-525` | Lowongan versi lama tayang dan kuota berbayar terpakai. Ketikan hilang bila link diklik tidak sengaja | Bila form `tainted`: tombol menjadi "Simpan & terbitkan", atau tampilkan peringatan. Tambahkan `beforeNavigate` dan `beforeunload` |
| H-10 (campus-admin-01) | Editor CMS tanpa perlindungan perubahan belum disimpan | `ContentEditor.svelte:151-346`; `ContentEditorPage.svelte:29-35` | Artikel panjang hilang karena klik tab AdminNav, link kembali, atau menutup tab | Lacak `tainted`, pasang `beforeNavigate` (cancel + konfirmasi) dan `beforeunload`. localStorage untuk draf lokal hanya boleh sebagai kenyamanan |
| H-11 (campus-admin-02) | Antrean laporan hanya menampilkan UUID target | `ReportsPage.svelte:162-171`; `admin/params.ts:395-397` | Admin tidak bisa melihat apa yang dilaporkan sebelum memutuskan hapus atau blokir, sehingga keputusan moderasi lambat dan rawan salah | Tautkan atau beri label semua tipe target. Kontrak `AdminReport` hanya punya `target_id`, jadi perlu perubahan kontrak atau endpoint lookup lebih dulu |
| H-12 (campus-admin-03) | Moderasi lowongan tanpa akses ke isi lowongan | `admin/JobsPage.svelte:163-239`; `contracts/openapi/admin/jobs.yaml:171` | Persetujuan atau penghapusan hanya berdasarkan judul, sehingga moderasi FR-711..713 menjadi formalitas | Panel "Lihat detail" di admin (halaman publik mungkin tidak menampilkan lowongan pending). Idealnya konten sudah dilihat sebelum "Setujui" aktif |

---

## 4. Temuan Medium & Low per area

Keterangan: **M** = Medium, **L** = Low. "→ Tx" berarti temuan itu tercakup oleh tema sistemik di bagian 2.

### 4.1 Design system & shell

| ID | Sev | Temuan | Lokasi |
|---|---|---|---|
| design-system-02 | M | Header menumpuk 2–3 baris sticky di 320px, nav tanpa wrap/scroll → T8 | `SiteHeader.svelte:20-50` |
| design-system-03 | M | `top-16` hardcoded sehingga timer dan bulk-bar terpotong di mobile → T8 | `AssessmentRunner.svelte:207`; `ApplicantsPage.svelte:335` |
| design-system-06 | M | Tidak ada indikator navigasi atau bootstrap, UI-19 belum diimplementasikan → T13 | `guards.ts:22`; `app.html:11-12`; `+layout.svelte:57-70` |
| design-system-12 | M | Primitive tersebar di folder fitur (Pager billing di 9 file, selectClass di 25 file), paginasi tidak di URL, string Inggris laten di `ui/pagination` dan `dialog-footer` → T2/T10 | `billing/Pager.svelte`; `profile/form.ts:14-15`; `ui/pagination/*` |
| design-system-15 | M | Ganti bahasa menunggu sampai 3 detik tanpa state busy, lalu reload menghapus isian form → T3 | `LanguageSwitcher.svelte:27-35,49`; `profile/language.ts:17-32` |
| design-system-04 | L | Nav header tanpa active state atau aria-current → T1 | `SiteHeader.svelte:31-39` |
| design-system-05 | L | Flash "Daftar/Masuk" dan CLS di header pada halaman publik dan prerender untuk pengguna yang sudah login | `AccountMenu.svelte:26,97-106` |
| design-system-07 | L | Ukuran primitive di bawah 44px, penambal hanya per-instance → T7 | `button.svelte:22-27`; `input.svelte:28,41` |
| design-system-08 | L | Token success, warning, dan info belum ada, warna emerald/amber ditulis mentah → T11 | `layout.css:9-43` + sekitar 10 file fitur |
| design-system-09 | L | `--accent` berisi oranye brand, sehingga hover menu menyala oranye → T11 | `layout.css:23-24,58-59`; `dropdown-menu-item.svelte:23` |
| design-system-10 | L | Halaman 404/500 tanpa h1, ikon inbox untuk 404, jalan keluar minim → T15 | `routes/+error.svelte:21-33` |
| design-system-11 | L | Dua gaya kartu (Card.Root vs panel ad-hoc), beda nyata di dark mode → T11 | `ui/card/card.svelte:16-20` |
| design-system-13 | L | Skeleton generik tidak menyerupai bentuk konten → T13 | `state/Loading.svelte:8-12` |
| design-system-14 | L | Skala heading tidak dikodifikasi (h3 PlanCards lebih besar dari h2) → T11 | `PlanCards.svelte:30`; `InvoiceView.svelte:76` |
| design-system-16 | L | Outline fokus global `ring/50` lemah pada link shell (polish, setara AAA) | `layout.css:122-124` |
| design-system-17 | L | Sapaan Anda/kamu dan istilah tidak konsisten → T12 | `messages/id.json` |
| design-system-18 | L | Dasbor employer berisi placeholder, dasbor seeker berisi 8 tombol tanpa Profil → T5 | `employer/+page.svelte:74-90`; `seeker/+page.svelte:16-55` |
| design-system-19 | L | CTA landing ke /login, tanpa pintu pencarian → T6 | `(marketing)/+page.svelte:42-52` |
| design-system-20 | L | AdminNav 10 tab tanpa affordance gulir, tab aktif bisa di luar layar | `AdminNav.svelte:28-46` |
| design-system-21 | L | Toaster default: sukses dan error tampil sama, tanpa tombol tutup → T11 | `ui/sonner/sonner.svelte:102-111` |
| design-system-22 | L | Hanya ikon Pesan yang punya tooltip, toggle tema tanpa state dan tanpa opsi "Sistem" | `ThemeToggle.svelte:17-23`; `MessagesLink.svelte:14-15` |

### 4.2 Publik & marketing

| ID | Sev | Temuan | Lokasi |
|---|---|---|---|
| public-01 | M | CTA "Mulai sekarang" mengarah ke /login → T6 | `(marketing)/+page.svelte:43-45` |
| public-02 | M | Landing tanpa jalur ke lowongan, kartu audiens buntu → T6 | `(marketing)/+page.svelte:42-82` |
| public-03 | M | Copy menjanjikan filter industri dan durasi magang yang tidak ada (FR-312) → T12 | `id.json` (`home_feature_search_body`); cek juga en |
| public-07 | M | Input gaji menolak format "5.000.000" secara diam-diam atau menghapus isian | `SearchFilters.svelte:35-38,126-142` |
| public-08 | M | Tidak ada chip atau jumlah filter aktif, filter `organization_id` tidak terlihat | `JobSearchPage.svelte:109-136`; `params.ts:98,124` |
| public-09 | M | Paginasi lowongan berbeda dari blog/ulasan, tombol 28px, kunci `billing_*` → T10 | `JobSearchPage.svelte:189-216` |
| public-10 | M | Kontrol interaktif di bawah 44px di ponsel → T7 | `button.svelte:23-27`; `SearchFilters.svelte:60-63` |
| public-11 | M | Nav header tanpa wrap di 320px dan tanpa active state → T1/T8 | `SiteHeader.svelte:29-41` |
| public-12 | M | "Daftar sebagai perusahaan" membuka form dengan peran default seeker → T6 | `pricing/+page.svelte:52-57`; `register/+page.svelte:37` |
| public-13 | M | Syarat kelayakan ulasan (ADR-0032) baru diketahui setelah submit, isian ikut hilang | `ReviewForm.svelte:59-97`; `reviews/errors.ts:11-15` |
| public-14 | L | Artikel blog berakhir tanpa CTA atau artikel terkait | `BlogArticleView.svelte:59-68` |
| public-15 | L | Sapaan dan istilah id bercampur, ejaan en British/American → T12 | `id.json`, `en.json` |
| public-16 | L | Alasan laporan default "Spam", tombol kirim berlabel "Menyimpan..." → T9 | `ReportButton.svelte:51,155-157`; `ReviewForm.svelte:157-159` |
| public-17 | L | Empty "Organisasi tidak ditemukan" tanpa aksi | `organizations/[slug]/+page.svelte:60-61`; `OrganizationReviewsPage.svelte:75-78` |
| public-18 | L | Copy lowongan tutup merujuk "lowongan serupa di samping" yang bisa tidak ada | `JobDetailView.svelte:79-84,224-240` |
| public-19 | L | Halaman Bantuan tanpa kanal kontak, tautan, maupun anchor (kanal kontak perlu ditanyakan ke owner) | `help/+page.svelte:19-29` |
| public-20 | L | Ulasan perusahaan sulit ditemukan, letaknya di bawah dan sejajar "Laporkan" | `organizations/[slug]/+page.svelte:66-79` |
| public-21 | L | aria-label StarRating membulatkan rata-rata, null diumumkan "0 dari 5" | `StarRating.svelte:8,11`; `RatingSummary.svelte:34,70` |
| public-22 | L | Alt logo organisasi redundan dengan nama, nama link dibaca dua kali | `OrgLogo.svelte:22`; `JobDetailView.svelte:102-105` |
| public-23 | L | Badge Sponsor dan Unggulan memakai varian sama, label id "Sponsor" ambigu → T11 | `JobCard.svelte:33-37` |
| public-24 | L | Input Kota/Provinsi hanya berlabel placeholder secara visual, tanpa saran isian | `SearchFilters.svelte:102-115` |
| public-25 | L | Detail lowongan tanpa "Kembali ke pencarian" atau breadcrumb | `JobDetailView.svelte:77-101` |
| public-26 | L | Ekspresi brand datar, UI-19 tidak dipenuhi di mana pun → T13 | `(marketing)/+page.svelte:37-82` |
| public-27 | L | Copy undangan berbelit, peran yang salah baru ketahuan setelah klik | `invitations/accept/+page.svelte:46-58` |

### 4.3 Auth & komunikasi (chat, notifikasi)

| ID | Sev | Temuan | Lokasi |
|---|---|---|---|
| auth-comms-01 | M | ErrorState menampilkan pesan mentah server berbahasa Inggris → T9 | `state/ErrorState.svelte:14-16` |
| auth-comms-02 | M | OAuth untuk akun baru mentok di syarat usia, hint hanya menyebut usia → T6 | `OAuthButtons.svelte:30-39`; `register/+page.svelte:169-174` |
| auth-comms-04 | M | Tidak ada pemberitahuan email verifikasi atau langkah pertama setelah registrasi → T5 | `register/+page.svelte:57-64`; `account/+page.svelte:44-51` |
| auth-comms-05 | M | Field password tanpa toggle tampilkan/sembunyikan dan tanpa checklist kekuatan live | `register/+page.svelte:119-133`; `reset-password`; `ChangePasswordForm.svelte` |
| auth-comms-07 | M | Chat selalu melompat ke bawah saat ada pesan baru, scroll anchoring tidak didukung Safari | `ConversationView.svelte:109-117,357-367` |
| auth-comms-08 | M | Enter selalu mengirim pesan di keyboard ponsel, sementara hint menyebut Shift+Enter | `ConversationView.svelte:206-208,501` |
| auth-comms-09 | M | Filter dan halaman notifikasi serta tab inbox tidak disimpan di URL → T2 | `NotificationCenter.svelte:31-33`; `Inbox.svelte:19` |
| auth-comms-10 | M | Navigasi notifikasi gagal bila tandai-dibaca gagal | `NotificationCenter.svelte:96-99` |
| auth-comms-11 | M | Target sentuh ikon header, input auth, dan aksi notifikasi 32px → T7 | `MessagesLink.svelte:13`; `NotificationBell.svelte:25`; `NotificationItem.svelte:63-84` |
| auth-comms-12 | M | Inbox kosong tanpa CTA, copy sama untuk semua peran | `chat/Inbox.svelte:62-63` |
| auth-comms-13 | M | Seluruh daftar pesan diberi aria-live, riwayat lama ikut dibacakan | `ConversationView.svelte:377` |
| auth-comms-14 | M | Gelembung pesan lama tanpa jam, tidak ada pemisah hari | `chat/text.ts:42-49`; `ConversationView.svelte:419` |
| auth-comms-15 | M | `last_seen` tidak ditampilkan, padahal diwajibkan FR-409 (Must) | `ConversationView.svelte:300`; `chat/text.ts:25-31` |
| auth-comms-03 | L | Error validasi server registrasi tampil mentah, ditambah alert generik → T9 | `register/+page.svelte:65-69`; `ChangePasswordForm.svelte:39` |
| auth-comms-06 | L | Banner "Koneksi terputus" dan "Mode cadangan" berkedip saat socket masih connecting | `ConversationView.svelte:340-348`; `chat/live.svelte.ts:46-48` |
| auth-comms-16 | L | Reset password (TOKEN_INVALID) dan verifikasi email tanpa CTA lanjut | `reset-password/+page.svelte:53-89`; `verify-email/+page.svelte:71-83` |
| auth-comms-17 | L | Tombol "Keluarkan" per perangkat identik, satu aksi menonaktifkan semua → T15 | `SessionList.svelte:83-90` |
| auth-comms-18 | L | Hapus notifikasi sekali klik tanpa undo, label generik → T4 | `NotificationItem.svelte:75-84` |
| auth-comms-19 | L | Sapaan state_* bercampur, Log in/sign-in di en → T12 | `id.json:21,24,27`; `en.json:226` |
| auth-comms-20 | L | Percakapan di mobile tanpa h1 → T15 | `messages/[id]/+page.svelte:18-20` |
| auth-comms-21 | L | Menu akun memakai `goto()` tanpa href, daftar panjang → T1 | `AccountMenu.svelte:40-91` |
| auth-comms-22 | L | Tautan Syarat/Privasi terpisah dari label, membuka tab baru tanpa penanda | `register/+page.svelte:150-162` |

### 4.4 Seeker

| ID | Sev | Temuan | Lokasi |
|---|---|---|---|
| seeker-01 | M | Timer asesmen sticky terpotong header di ponsel → T8 | `AssessmentRunner.svelte:208` |
| seeker-02 | M | Tidak ada peringatan saat meninggalkan tes berwaktu (jawaban hilang bila tab ditutup) → T3 | `AssessmentRunner.svelte:153-159`; `assessments/storage.ts:19-25` |
| seeker-05 | M | Dasbor hanya deretan tombol tanpa ringkasan status → T5 | `seeker/+page.svelte:14-59` |
| seeker-06 | M | Meter kelengkapan statis, klaim 60% tidak ditegakkan (UC-04 perlu dikonfirmasi ke owner) → T5 | `CompletenessMeter.svelte:14-16` |
| seeker-07 | M | Profil panjang tanpa nav section, resume di urutan ke-6, Empty besar tanpa CTA | `seeker/profile/+page.svelte:91-175`; `EntryList.svelte:71-73` |
| seeker-08 | M | Filter, sort, dan halaman lamaran, tersimpan, dan riwayat AI tidak disimpan di URL → T2 | `MyApplicationsPage.svelte:18-21`; `SavedJobsPage.svelte:18-19` |
| seeker-09 | M | Target sentuh di bawah 44px dan tidak konsisten antar halaman → T7 | `EntryList.svelte:79-94`; `StatusTabs.svelte:26` |
| seeker-10 | M | "Waktu habis, sudah dikirim" tampil sebelum submit selesai dan bisa bertentangan dengan error | `AssessmentRunner.svelte:74-75,121-128,204-206` |
| seeker-11 | M | Error submit asesmen tampil jauh dari tombol Kirim → T9 | `AssessmentRunner.svelte:179-199,266-273` |
| seeker-12 | M | Durasi, jumlah soal, dan skor lulus tidak diketahui sebelum percobaan terpakai (butuh perubahan kontrak) | `AssessmentRunner.svelte:275-308`; `contracts/openapi/ai/assessments.yaml:195` |
| seeker-13 | M | CTA "Unggah CV" ke atas profil tanpa `#resumes` dan tanpa `next` | `ApplyForm.svelte:40`; `ApplyPanel.svelte:123-128`; `ResumeAnalyzerPage.svelte:94` |
| seeker-14 | M | Tunggu AI sampai 30 detik hanya dengan skeleton, riwayat tidak bisa dibuka → T13 | `ResumeAnalyzerPage.svelte:142-143`; `CareerGuidePage.svelte:123-124` |
| seeker-15 | L | Istilah CV/Resume dan keahlian/skill/keterampilan tidak konsisten → T12 | `id.json` |
| seeker-16 | L | Timeline lamaran tanpa penjelasan atau CTA langkah berikutnya | `ApplicationTimeline.svelte:62-69` |
| seeker-17 | L | Lamar cepat tidak menyebut CV yang dikirim, draf surat hilang saat dialog ditutup → T3 | `ApplyPanel.svelte:110-140` |
| seeker-18 | L | Sembunyikan rekomendasi dan hapus simpanan tanpa "Urungkan" → T4 | `RecommendationsPage.svelte:35-40`; `SaveJobButton.svelte:34-42` |
| seeker-19 | L | Video CV langsung diunggah tanpa pratinjau, aria-live diperbarui setiap detik | `VideoCvSection.svelte:88-99,152-155` |
| seeker-20 | L | Peringatan waktu asesmen hanya lewat warna | `AssessmentRunner.svelte:214-223` |
| seeker-21 | L | Pager tidak menggulir atau memfokus ke awal daftar → T10 | `billing/Pager.svelte:11-17` |
| seeker-22 | L | Urutan heading tidak konsisten (h2 dalam h2, lompat dari h1 ke h3/h4) → T15 | `Empty.svelte:17`; `AnalysisResult.svelte:48,77` |
| seeker-23 | L | Link sosial tanpa `type=url`, dialog edit tanpa "Batal", afiliasi tanpa label loading | `BasicsForm.svelte:148-158`; `AffiliationForm.svelte:174` |

### 4.5 Employer

| ID | Sev | Temuan | Lokasi |
|---|---|---|---|
| employer-06 | M | Enter di kolom cari keahlian men-submit seluruh form lowongan (juga CampusPicker) | `SkillPicker.svelte:59-68`; `JobEditor.svelte:117` |
| employer-07 | M | Error server tampil di atas form panjang, jauh dari tombol simpan → T9 | `JobEditor.svelte:116,519` |
| employer-08 | M | Tanpa penanda wajib/opsional, gaji tanpa format Rupiah, durasi selalu tampil (mata uang 3 huruf sesuai kontrak; cukup select default IDR) | `JobEditor.svelte:123,372-433` |
| employer-09 | M | Dialog Terbitkan buntu bila kuota gagal dimuat, tanpa tombol "Coba lagi" | `PublishDialog.svelte:30-31,72-73,107` |
| employer-10 | M | Setelah membeli kuota tidak diarahkan kembali ke draf, hasil bayar gagal tanpa "Coba bayar lagi" | `PublishDialog.svelte:95-100`; `InvoiceView.svelte:74-100` |
| employer-11 | M | Ganti paket tanpa dialog ringkasan dampak, dialog batal langganan generik | `BillingPage.svelte:50-68`; `CurrentPlan.svelte:108-121` |
| employer-12 | M | Filter ATS baru berlaku saat blur, tanpa reset, empty filter tanpa CTA | `ApplicantsPage.svelte:308-329,379-387` |
| employer-13 | M | Model "Terapkan" di Talent pool campur aduk, panel filter menutupi hasil di `<lg` | `TalentSearchPage.svelte:48,141-243` |
| employer-14 | M | Target sentuh kecil, X chip sekitar 16px (gagal AA), input file membuat tab stop ganda → T7 | `SkillPicker.svelte:92-99`; `LogoUpload.svelte:55-62` |
| employer-15 | M | Hapus foto dan batal undangan tanpa konfirmasi, dialog keluarkan anggota tanpa email → T4 | `PhotoGallery.svelte:44-105`; `MemberList.svelte:128-166` |
| employer-16 | M | Undang anggota tanpa penjelasan hak akses HR vs Rekruter, owner tampil dengan badge ganda | `organization/InviteForm.svelte:56-68`; `MemberList.svelte:83-95` |
| employer-17 | M | Terminologi id tidak konsisten dan bercampur Inggris → T12 | `id.json` (beberapa kunci jobs/talent/billing/analytics) |
| employer-18 | L | Plural en salah untuk angka 1 → T12 | `en.json:660-1092` |
| employer-19 | L | Funnel chart tanpa label nilai dan % konversi, "—" tanpa penjelasan | `FunnelChart.svelte:19-27`; `AnalyticsPage.svelte:188-256` |
| employer-20 | L | Pager tanpa scroll/fokus, daftar pelamar tidak menampilkan total terfilter → T10 | `billing/Pager.svelte:11-17`; `ApplicantsPage.svelte:543` |
| employer-21 | L | Badge invoice gagal, menunggu, dan kedaluwarsa identik; enum metode bayar tidak diterjemahkan → T11 | `InvoiceList.svelte:54-56`; `InvoiceView.svelte:114-160` |
| employer-22 | L | Opsi lowongan di undangan kandidat hanya menampilkan judul | `talent/InviteForm.svelte:71-73` |
| employer-23 | L | Pratinjau editor hanya menampilkan deskripsi, bukan tampilan lowongan utuh | `JobEditor.svelte:281-330` |

### 4.6 Campus & admin

| ID | Sev | Temuan | Lokasi |
|---|---|---|---|
| campus-admin-04 | M | Tab, pencarian, dan halaman mahasiswa tidak disimpan di URL → T2 | `CampusStudentsPage.svelte:30-55,217` |
| campus-admin-05 | M | Resolve laporan default "Beri peringatan", tombol ban/suspend tanpa varian destructive → T4 | `ResolveReportDialog.svelte:43-171` |
| campus-admin-07 | M | Antrean lowongan dan laporan default "Semua" dengan select, ulasan default "Menunggu" dengan tab | `admin/params.ts:212-214,341-343`; `AdminReviewsPage.svelte:92-113` |
| campus-admin-08 | M | Log audit mengharuskan admin bekerja dengan UUID (butuh perubahan kontrak) → T14 | `LogsPage.svelte:139-255` |
| campus-admin-09 | M | Area kampus tanpa navigasi area → T1 | `routes/campus/+layout.svelte:11` |
| campus-admin-12 | M | CMS punya dua cara mengubah status, "Terbitkan" mengabaikan editan, parent wajib UUID → T3 | `ContentEditor.svelte:91-345` |
| campus-admin-06 | L | KPI revenue menautkan ke transaksi tanpa rentang bulan ("Laporan terbuka" sudah akurat sesuai kontrak) | `DashboardPage.svelte:41-42,98-101` |
| campus-admin-10 | L | Tap target admin di bawah 44px → T7 | `AdminPager.svelte:12-16`; `AdminNav.svelte:37` |
| campus-admin-11 | L | Link kembali dari detail membuang filter (Back browser masih memulihkan) → T2 | `UserDetailPage.svelte:65-71` |
| campus-admin-13 | L | Harga paket diinput sebagai angka mentah tanpa pratinjau `formatIDR` | `PlanFormDialog.svelte:114-131` |
| campus-admin-14 | L | Verifikasi mahasiswa: bukti di tab terpisah, tanpa total per tab, empty pencarian tanpa reset | `CampusStudentsPage.svelte:61-244` |
| campus-admin-15 | L | Chip filter organisasi fallback ke UUID → T14 | `JobsPage.svelte:48-52`; `SubscriptionsPage.svelte:46-50` |
| campus-admin-16 | L | Link nama organisasi memfilter, bukan membuka organisasi → T14 | `SubscriptionsPage.svelte:177-195`; `TransactionsPage.svelte:225-243` |
| campus-admin-17 | L | Semantik warna badge status tidak konsisten → T11 | `admin/labels.ts:55-341` |
| campus-admin-18 | L | AdminNav 10 item tanpa indikasi gulir | `AdminNav.svelte:28-47` |
| campus-admin-19 | L | Tabel billing memakai scroll horizontal, sedangkan UsersPage bertumpuk | `SubscriptionsPage.svelte:162-215`; `TransactionsPage.svelte:208-260` |
| campus-admin-20 | L | `role=tab` kampus tanpa tabpanel dan tanpa navigasi panah → T15 | `CampusStudentsPage.svelte:115-127` |
| campus-admin-21 | L | Forbidden menghasilkan dua h1 → T15 | `state/Forbidden.svelte`; `UsersPage.svelte:84-89` |
| campus-admin-22 | L | Link "Buka" di kartu KPI berulang tanpa konteks → T15 | `DashboardPage.svelte:98-101` |
| campus-admin-23 | L | "Menyimpan..." dipakai untuk hapus, blokir, dan setujui; tombol kampus tanpa label progres → T9 | `UserActionDialog.svelte:100-104`; `BanForm.svelte:65` |
| campus-admin-24 | L | Tombol "Batal" tidak konsisten antar dialog → T4 | `SuspendForm`, `BanForm`, `RejectOrgForm`, `JobRemoveDialog`, `ResolveReportDialog` |

---

## 5. Kekuatan yang sudah ada

- **Fondasi design system:** token OKLCH light dan dark lengkap dengan target kontras AA, brand teal dipetakan ke token shadcn, dan font Plus Jakarta Sans (UI-17). Tema tidak berkedip saat dimuat (`theme-init.js`, patuh CSP).
- **State wajib konsisten:** Loading (`role=status`, `aria-busy`), Empty, ErrorState (dengan retry), dan Forbidden dipakai di lebih dari 80 tempat. Empty state dibedakan untuk hasil terfilter dan tidak terfilter (dengan CTA reset). Kasus `pastEnd` paginasi juga ditangani. Data lama tetap tampil saat refetch (`isPlaceholderData` dengan opacity).
- **i18n:** semua string lewat paraglide, kelengkapan kunci dan placeholder id/en dijaga `messages.test.ts`, dan teks notifikasi dirender ulang mengikuti bahasa UI. Language switcher matang: hreflang, label-in-name (WCAG 2.5.3), dan query string ikut terbawa.
- **Aksesibilitas dasar:** skip link, landmark `<main>`, nav ber-label, live region pada lonceng notifikasi dan jumlah hasil, tabel sr-only untuk grafik (funnel dan analitik admin), StarInput berbasis radio native, dan aria-label kontekstual di tabel pelamar.
- **Pencarian lowongan:** URL menjadi satu-satunya sumber state, parameter tidak valid dibuang, ruang tombol dicadangkan untuk mencegah CLS, dan ada Web Share dengan fallback clipboard. Fondasi SEO matang (canonical, hreflang, OG, JSON-LD, noindex).
- **Alur penting yang dirancang cermat:** ApplyPanel peka peran dan kondisi, dengan Idempotency-Key. Assessment runner tahan reload dan kebal selisih jam perangkat. Upload divalidasi di klien (ukuran, MIME, ekstensi) dengan progres dan polling parse. Bulk action pipeline hanya menawarkan status yang valid untuk semua pelamar terpilih, bersifat all-or-nothing, dan berubah menjadi kartu di mobile. PublishDialog transparan soal kuota. Halaman hasil pembayaran membedakan empat status dengan copy yang manusiawi.
- **Auth:** autocomplete benar, Zod mencerminkan FR-102 (termasuk batas 72 byte), `safeNext` anti open-redirect, forgot password tidak membocorkan apakah email terdaftar, dan pesan error dipetakan per kode termasuk Retry-After.
- **Admin:** semua filter dan paginasi disimpan di URL sesuai TDD §7.5, aksi moderasi wajib alasan dengan penjelasan dampak, dan error server tampil di dalam dialog.
- **Paywall** analytics dan talent pool tampil sebagai upsell yang jelas, bukan error. Metrik yang belum dilacak ditampilkan "Belum dilacak", bukan angka 0.

---

## 6. Rekomendasi urutan perbaikan

> **Catatan proses (AGENTS.md):** semua perbaikan harus lewat slice/PR: satu slice per branch `slice/<id>-<nama>`, dengan urutan kontrak → tes (TC-ID, merah dulu) → kode → i18n id/en → verifikasi → TRACEABILITY/TODO. Banyak perbaikan menyentuh komponen bersama (`lib/components/ui`, shell, `layout.css`) yang mungkin berada di luar baris **Owns** slice mana pun. Perlu keputusan owner apakah perbaikan ini dibuat sebagai slice UX baru di `ai_docs/TODO.md` atau dititipkan ke slice yang ada. Temuan yang butuh perubahan kontrak (seeker-12, campus-admin-02/08/16) atau keputusan owner (UC-04 ambang 60%, kanal kontak di halaman Bantuan, endpoint undo untuk dismiss rekomendasi) tidak boleh dikerjakan sebelum ada jawaban (§8). PR baru dibuka setelah owner menyetujui.

### Gelombang 1: Quick wins (perubahan kecil, dampak besar)
1. **Funnel publik:** CTA landing ke `/register` atau `/jobs`. Teruskan `?next` di antara login dan register. Dua aksi untuk tamu di ApplyPanel dan tombol Simpan. Dukung `/register?role=employer` (public-01, -04, -12).
2. **Dead-end:** jadikan lowongan di profil organisasi bisa diklik (public-06). Tambahkan aksi di Empty organisasi, ulasan, dan inbox (public-17, auth-comms-12). Tambahkan CTA "Minta tautan baru" di halaman reset (auth-comms-16).
3. **Konfirmasi destruktif:** pakai ulang dialog EntryList untuk resume, video, keahlian, dan foto. StatusConfirmDialog untuk semua perubahan status pelamar (seeker-03, employer-04, -15).
4. **Bug interaksi:** Enter di SkillPicker dan CampusPicker (employer-06). Tombol "Coba lagi" di PublishDialog (employer-09). Navigasi notifikasi tidak lagi bergantung pada tandai-dibaca (auth-comms-10). Pesan waktu habis di asesmen (seeker-10). Anchor `#resumes` (seeker-13).
5. **Copy:** samakan copy landing dengan FR-312 (public-03). Glosarium dan sapaan "kamu" untuk UI produk. Plural en. Label loading spesifik per aksi. Syarat kelayakan di hint ulasan (T12, public-13, public-16, campus-admin-23).
6. **Aksesibilitas ringan:** level heading Empty, ErrorState, dan Forbidden. h1 di 404/500 dan di percakapan mobile. aria-label kontekstual. Hapus aria-live dari daftar chat. Live region ambang waktu asesmen (T15, auth-comms-13, seeker-20).

### Gelombang 2: Perubahan sistemik menengah (satu pola, banyak halaman)
1. **Helper state URL** (misalnya `usePageParam`/`useUrlFilters`) yang diterapkan ke seluruh daftar non-admin, ditambah link kembali yang membawa query (T2). Ini menutup pelanggaran TDD §7.5.
2. **Guard perubahan belum disimpan** (util `beforeNavigate` + `beforeunload` berbasis `tainted` Superforms). Ubah alur "Simpan & terbitkan" di editor lowongan dan CMS (T3).
3. **Primitive bersama:** Pager `<nav>` bernomor di `lib/components/ui` dengan scroll dan fokus, Select dipindahkan dari modul profile, dan ukuran sentuh `max-sm:min-h-11` di level `buttonVariants`, input, dan select (T7, T10).
4. **Token semantik:** `success`, `warning`, `info`, dan `destructive-foreground`. Pisahkan `--accent` dari `--brand-accent`. Varian badge dan alert. Peta status badge bersama. Toaster dengan `richColors` dan `closeButton` (T11).
5. **Pemetaan error manusiawi:** ErrorState tidak lagi menampilkan `error.message`. Error submit dipindah ke dekat tombol atau diberi fokus dan scroll (T9).

### Gelombang 3: Perubahan besar (desain ulang dan kemungkinan butuh kontrak)
1. **RoleNav** untuk seeker, employer, dan campus, serta penyederhanaan AccountMenu (T1).
2. **Dasbor berbasis status** untuk employer dan seeker, checklist onboarding, banner verifikasi email, dan meter kelengkapan dinamis. Ambang 60% perlu dikonfirmasi ke owner (T5).
3. **Mobile:** bar CTA sticky di detail lowongan, header satu baris dengan menu, token `--header-height`, Sheet filter untuk talent pool, perilaku Enter di chat untuk pointer coarse, ditambah tes e2e di 320px (public-05, T8, employer-13, auth-comms-08).
4. **Moderasi admin berkonteks:** tautan dan label target laporan, panel detail lowongan, email admin di log. Kontrak diubah lebih dulu (T14).
5. **UI-19 motion:** progress bar navigasi, splash cold load, transisi halaman yang menghormati `prefers-reduced-motion`, skeleton berbentuk konten, dan panel progres AI (T13).
6. **Chat:** auto-scroll pintar, pemisah hari dan jam, `last_seen` (FR-409), serta state koneksi yang jujur (auth-comms-06, -07, -14, -15).

---

## 7. Batasan audit

- **Berbasis kode saja.** Audit ini membaca source `apps/web` (Svelte, pesan i18n, dan sebagian kontrak, SRS, serta TDD). Stack tidak dijalankan, jadi tidak ada pemeriksaan di browser, screenshot, maupun pengukuran runtime.
- **Estimasi tata letak belum diverifikasi.** Tinggi header di 320/375px, kemungkinan overflow nav (sekitar 290px vs 288px), label funnel yang terpotong, dan kontras fokus (sekitar 1,6:1) adalah hitungan dari kelas Tailwind, bukan hasil render. Semuanya perlu dicek di viewport nyata.
- **Tidak ada uji pengguna nyata,** baik usability test, analitik funnel, maupun pengujian dengan pembaca layar sungguhan. Dampak ke pengguna adalah penilaian heuristik (Nielsen, WCAG 2.2) dan belum diukur.
- **Kontras warna** tidak diukur dengan alat. Klaim AA berasal dari komentar token.
- **Perilaku backend** (misalnya pesan error server, penegakan ambang 60%, penanda salinan dari fitur Duplikat) hanya dicek sejauh terlihat di kode atau kontrak.
- **Severity sudah disesuaikan verifier.** Temuan berstatus *partial* dilaporkan beserta koreksinya. Contohnya: ukuran 28–32px masih lolos WCAG 2.5.8 AA, flash "Masuk" hanya terjadi di halaman publik, dan mata uang 3 huruf sesuai kontrak. Temuan yang terbantah tidak dimasukkan.