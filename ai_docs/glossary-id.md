# Glosarium copy FINDME (id / en)

> Acuan teks UI untuk `apps/web/messages/id.json` dan `en.json`. Dikunci di U1 (T12, keputusan owner F.3, [findme-expressive.md](design/findme-expressive.md) §C U1 butir 7).
> Aturan yang bisa dicek mesin dijaga oleh **TC-UX-108** (`apps/web/src/lib/messages-copy.test.ts`). Kelengkapan kunci dan placeholder dijaga oleh **TC-NFR-310** (`apps/web/src/lib/messages.test.ts`).
> Bila menambah istilah baru, tambahkan di sini lebih dulu. Bila istilahnya punya padanan terlarang, tambahkan juga aturannya di TC-UX-108.

## 1. Sapaan

- **id:** sapa pengguna dengan **kamu** di semua area: publik, seeker, employer, campus, admin, serta halaman hukum (Syarat, Privasi, Bantuan). Kata ganti milik boleh **-mu** ("profilmu") atau "kamu" ("organisasi kamu"). Pilih yang paling enak dibaca, tapi tetap satu gaya dalam satu kalimat.
- Jangan memakai **Anda**, **Saudara**, **engkau**, atau **Bapak/Ibu**. Sapaan ini dicek TC-UX-108 tanpa pengecualian.
- Huruf kapital mengikuti posisi: "Kamu" di awal kalimat, "kamu" di tengah.
- FINDME menyebut dirinya **kami**. Label pilihan milik pengguna boleh memakai **saya** ("Tampilkan profil saya di talent pool"), karena pengguna sedang "berbicara".
- **en:** sapa pengguna dengan *you*. Gunakan ejaan **Amerika** (organization, authorized, recognize, license, analyze, canceled). TC-UX-108 mengecek kata-kata dalam daftar itu; penyisiran ejaan Amerika untuk seluruh katalog dikerjakan di U7 (T12).

## 2. Istilah baku

| Konsep | id (pakai) | id (jangan) | en |
|---|---|---|---|
| Dokumen lamaran pencari kerja | **CV** | Resume, resume | resume (file), CV boleh di "video CV" |
| Kemampuan di profil / lowongan | **Keahlian** | Skill, keterampilan | skill |
| Celah kemampuan | **Celah keahlian** | Skill gap | skill gap |
| Lencana hasil asesmen | **Lencana keahlian** | Lencana skill | skill badge |
| Menayangkan lowongan / konten | **Terbitkan**, terbit, diterbitkan, menerbitkan | publikasikan, dipublikasikan, mempublikasikan | publish |
| Lowongan yang dipasang pemberi kerja | **Lowongan** | job, posting (sebagai nama benda lowongan) | job |
| Kuota pemasangan lowongan | **kuota posting**, kredit posting | — | job post credits |
| Orang yang sudah melamar satu lowongan | **Pelamar** | applicant | applicant |
| Pencari kerja di talent pool (belum melamar) | **Kandidat** | — | candidate |
| Peran akun pencari kerja | **Pencari kerja** | seeker | job seeker |
| Peran akun pemberi kerja | **Pemberi kerja** | employer | employer |
| Organisasi jenis perusahaan | **Perusahaan** | company | company |
| Organisasi secara umum (perusahaan atau kampus) | **Organisasi** | — | organization |
| Anggota organisasi yang merekrut | **Perekrut** | Rekruter, recruiter | recruiter |
| Area pembayaran organisasi | **Tagihan & paket** | Billing | Billing & plans |
| Dokumen pembayaran | **Tagihan** | Invoice, Faktur | invoice |
| Lamaran satu klik dengan CV utama | **Lamar cepat** | Quick apply | Quick apply |
| Ajakan untuk tamu di lowongan (U3, H-03) | **Daftar untuk melamar**, "Sudah punya akun? Masuk" | Register untuk melamar | Sign up to apply, "Already have an account? Log in" |
| Lowongan bersponsor atau unggulan di landing (U3, UI-01) | **Lowongan unggulan** | Featured, lowongan pilihan | featured jobs |
| Badge lowongan bersponsor di kartu dan detail lowongan (U7, public-23) | **Bersponsor**, "Lowongan bersponsor" | Sponsor | Sponsored |
| Panel ringkasan lowongan di samping hasil pencarian (U3, ≥1280 px) | **Pratinjau lowongan** | preview | job preview |
| Filter pencarian yang sedang dipakai (U3, public-08) | **Filter aktif**, "Hapus filter {label}" | — | active filters |
| Tombol tampilkan isi field kata sandi (U3, auth-comms-05) | **Tampilkan sandi** / **Sembunyikan sandi** | Lihat password | Show password / Hide password |
| Layar setelah daftar (U3, auth-comms-04) | **Cek email kamu** | Verifikasi email Anda | Check your email |
| Masuk ke akun | **Masuk**, "Terakhir masuk", "sesi masuk" | login, log in | log in (kata kerja), login (kata benda) |
| Keluar dari akun | **Keluar** | logout, log out | log out |
| Mendaftar akun | **Daftar** | register, sign up | sign up |
| Mengirim berkas | **Unggah** | upload | upload |
| Halaman ringkasan peran | **Dasbor** | dashboard | dashboard |
| Tingkat progres profil (U4, UI-27, ADR-0038) | **Tingkat profil**: Mulai, Berkembang, Siap Melamar, Bintang | level, tier, rank | profile level: Getting started, Growing, Ready to apply, Star |
| Langkah melengkapi profil di dasbor (U4, UI-27) | **Misi berikutnya** | tugas, quest | next steps |
| Surat elektronik | **email** | e-mail, surel | email |
| Pengaturan | **Pengaturan** | settings | settings |

Istilah yang sengaja tetap dalam bahasa Inggris di id karena sudah lazim di dunia kerja Indonesia: **ATS**, **talent pool**, **headline**, **entry-level**, **chat**, **online/offline** (status kehadiran), **draf** (sudah baku KBBI).

## 3. Gaya tombol dan aksi

- Label tombol memakai **kata kerja perintah** yang menyebut hasilnya: "Simpan", "Terbitkan", "Unggah CV", "Lamar cepat", "Batalkan langganan". Jangan memakai "OK", "Ya", atau "Submit".
- Gunakan huruf kapital hanya di kata pertama (*sentence case*): "Buat organisasi", bukan "Buat Organisasi".
- Tombol batal di dialog selalu **Batal**. Tombol yang merusak data menyebut aksinya ("Hapus", "Blokir"), bukan "Lanjutkan".
- Judul dialog konfirmasi berupa pertanyaan yang menyebut objeknya: "Batalkan langganan?", "Hapus {name}?".
- Label proses memakai bentuk **me-…** dan elipsis tunggal `…` (U+2026): "Menyimpan…", "Mengirim…", "Menghapus…", "Memblokir…". Pengecualian: kata kerja tanpa bentuk me- yang wajar tetap memakai kata dasarnya, yaitu "Keluar…" untuk proses keluar dari akun (bukan "Mengeluarkan…", yang berarti mengeluarkan orang lain).
- Notifikasi sukses berupa kalimat pendek dalam bentuk pasif atau lampau: "Organisasi dibuat.", "CV diunggah. Kami sedang membacanya."

## 4. Pesan error

- Jelaskan **apa yang terjadi** dan **apa yang bisa dilakukan** dalam satu atau dua kalimat: "Kuota posting habis. Berlangganan atau beli kredit posting untuk menerbitkan."
- Jangan menyalahkan pengguna dan jangan memakai jargon teknis atau kode HTTP. Pesan dari server tidak pernah ditampilkan langsung; `ErrorState` memetakan kode error ke pesan `state_error_*` (TC-UX-106).
- Validasi field ditulis sebagai perintah: "Masukkan alamat email yang valid.", "Pilih CV".
- Pesan izin (403) menyebut siapa yang boleh: "Hanya pemilik dan HR yang dapat mengubah tagihan."
- Akhiri kalimat lengkap dengan titik. Judul, label, dan teks tombol tidak memakai titik.

## 5. Angka, waktu, dan uang

- Uang dalam IDR, diformat lewat `Intl.NumberFormat` sesuai locale (Rp 999.000 / IDR 999,000). Jangan menulis mata uang secara manual di pesan.
- Input nominal (misalnya filter gaji) menerima dan menampilkan pemisah ribuan locale: "5.000.000" di id, "5,000,000" di en (U3, public-07).
- Tanggal dan jam diformat di klien sesuai locale. Pesan menerima `{date}`, bukan string tanggal jadi.
- **en:** bentuk jamak memakai pesan varian (`plural`), jadi tidak ada "1 credits". Perbaikan jamak en dikerjakan di slice area yang memiliki pesannya (T12, employer-18).
