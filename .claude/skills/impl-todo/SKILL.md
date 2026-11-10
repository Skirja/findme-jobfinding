---
name: impl-todo
description: Kerjakan satu slice dari ai_docs/TODO.md sampai tuntas tanpa berhenti — implementasi, demo browser, 2x code-review xhigh, tes browser akhir, steps-done, lalu buka PR. Jalankan hanya saat user memanggilnya.
argument-hint: "<slice atau pekerjaan, mis. S8>"
disable-model-invocation: false
---

# Impl TODO

Jalankan hanya saat user memanggilnya secara eksplisit.

**Target:** $ARGUMENTS

Kerjakan target di atas dari awal sampai PR terbuka, dalam satu jalan, tanpa menunggu owner. Owner tidak mengawasi sesi ini: ia baru membaca hasilnya di PR. Jadi apa pun yang kamu putuskan, lewati, atau tidak berhasil kamu buktikan harus tertulis di tempat yang akan ia baca (ADR, arsip steps-done, deskripsi PR), bukan hanya di percakapan.

Kalau target kosong, ambil slice berikutnya: baca "Next action" di `ai_docs/CURRENT_STATE.md`, lalu pilih slice pertama di `ai_docs/TODO.md` yang belum ✅ di `ai_docs/TRACEABILITY.md` dan semua *Depends on*-nya sudah selesai. Sebutkan slice yang kamu pilih dalam satu kalimat, lalu langsung kerjakan.

`AGENTS.md` tetap berlaku seluruhnya. Skill ini hanya mengubah dua hal, dan keduanya memang kemauan owner:

| AGENTS.md | Di skill ini |
|---|---|
| §8: docs tidak jelas → berhenti dan tanya owner | Putuskan sendiri, catat di ADR (lihat [Keputusan](#keputusan)) |
| §9: tanya owner sebelum buka PR | Memanggil skill ini adalah izinnya. Buka PR sendiri begitu semua gerbang di bawah lolos |

---

## Keputusan

Keputusan proyek ada di `ai_docs/adr/`. Baca ADR yang relevan sebelum mendesain apa pun, dan ikuti.

Kalau ada hal yang harus diputuskan dan belum tercakup ADR maupun docs lain (sudah dicari di `ai_docs/` dan `contracts/`), jangan berhenti untuk bertanya. Timbang 2–3 opsi yang masuk akal, pilih yang menurutmu terbaik untuk proyek ini, lalu:

1. tulis ADR baru dengan nomor berikutnya di `ai_docs/adr/`, mengikuti format ADR yang sudah ada: konteks, opsi yang ditimbang, keputusan, alasan, konsekuensi. Beberapa keputusan kecil dari slice yang sama boleh digabung dalam satu ADR;
2. perbarui dokumen yang terdampak (SRS/API/ERD/TDD) di commit yang sama;
3. daftarkan keputusan itu di arsip steps-done dan di deskripsi PR, supaya owner bisa membatalkannya saat review.

Batasnya: ADR yang kamu tulis sendiri belum disetujui owner. Jadi hal-hal yang menurut AGENTS.md butuh persetujuan owner tetap tidak boleh: daftar anti-overengineering (§4), service baru, dan kategori dependency baru (§5). Kalau slice tidak bisa selesai tanpa salah satu dari itu, cari desain lain yang tetap di dalam batas. Kalau memang tidak ada, itu blocker sungguhan (lihat [Kalau macet](#kalau-macet)).

---

## Alur

Kerjakan berurutan. Setiap tahap adalah gerbang: jangan lanjut selagi tahap sebelumnya belum lolos.

### 1. Persiapan

- Baca docs sesuai AGENTS §1 untuk slice ini, plus `ai_docs/CURRENT_STATE.md` (keputusan yang dikunci dan batasan lingkungan dev, misalnya port bentrok dan cara menyalakan stack).
- Pastikan semua *Depends on* sudah ✅ di TRACEABILITY. Kalau belum, slice ini belum boleh dimulai: laporkan dan berhenti.
- Perbarui `main`, lalu buat branch `slice/<id>-<nama-pendek>` dari situ. Jangan pernah commit ke `main`.

### 2. Implementasi

Ikuti urutan wajib AGENTS §3: contract → tes (harus merah dulu) → migrasi → backend → frontend → seeds.

**Commit setiap satu task atau satu batch task selesai**, dengan Conventional Commits (§9), di branch slice. Commit kecil membuat kesalahan mudah dilacak dan dibalik, dan sesi yang terputus tidak kehilangan pekerjaan. Jangan push dulu.

### 3. Verifikasi lokal

Jalankan AGENTS §3 langkah 7 secara penuh: `pnpm gen && pnpm lint && pnpm typecheck && pnpm test`, tes integrasi service yang disentuh, dan e2e slice ini. Kalau ada yang gagal, perbaiki kodenya, bukan tesnya.

### 4. Demo browser pertama

Tes otomatis yang hijau belum membuktikan fiturnya bisa dipakai. Nyalakan stack dan uji fiturnya langsung di browser (lihat [Tes browser](#tes-browser)). Perbaiki setiap kegagalan, commit, lalu uji ulang skenario yang gagal sampai lolos.

### 5. Code review, tepat dua putaran

Jalankan skill `code-review` dengan argumen `xhigh main...HEAD`, supaya seluruh diff branch direview, bukan hanya perubahan terakhir.

- **Putaran 1:** review → perbaiki temuannya → jalankan ulang verifikasi yang relevan → commit.
- **Putaran 2:** review sekali lagi → perbaiki temuannya → jalankan ulang verifikasi yang relevan → commit.

Berhenti setelah putaran 2. Tidak ada putaran ketiga, juga kalau putaran 2 masih menghasilkan temuan: perbaiki, lalu lanjut. Perbaikan putaran 2 dijaga oleh tes otomatis dan tes browser akhir.

Untuk setiap temuan, periksa dulu apakah benar. Yang benar diperbaiki. Yang tidak diperbaiki (salah, di luar slice, atau bertentangan dengan SRS/ADR) dicatat beserta alasannya untuk arsip dan PR. Aturan integritas tes di AGENTS §3 tetap berlaku: temuan review tidak pernah jadi alasan melemahkan tes.

### 6. Tes browser akhir

Setelah perbaikan putaran 2 di-commit, jalankan lagi verifikasi lokal penuh (tahap 3), lalu uji **semuanya** di browser: setiap FR di slice, bukan hanya bagian yang berubah sejak demo pertama. Kode sudah berubah dua kali sejak demo itu, jadi hasil demo pertama tidak lagi berlaku.

Kalau ada yang gagal: perbaiki, commit, uji ulang. Tahap ini lolos hanya kalau putaran terakhirnya bersih.

### 7. Docs dan steps-done

- Tandai FR yang selesai ✅ di `ai_docs/TRACEABILITY.md` dan centang checkbox slice di `ai_docs/TODO.md`.
- Periksa Definition of Done di AGENTS §7 butir demi butir.
- Jalankan skill `steps-done`. Baris Review di arsipnya harus jujur: kode final memuat perbaikan putaran 2 yang tidak direview ulang, jadi tulis begitu.
- Commit semuanya.

### 8. PR

Buka PR hanya kalau tahap 3, 6, dan 7 lolos. Push branch, lalu `gh pr create` ke `main` dengan judul Conventional Commits seperti PR slice sebelumnya (lihat `git log`). Deskripsinya memuat:

- FR yang dikirim dan ID tesnya;
- hasil verifikasi yang benar-benar dijalankan, termasuk hasil dua tes browser;
- ringkasan dua putaran review: jumlah temuan, yang diperbaiki, yang dilewati beserta alasannya;
- keputusan yang kamu ambil sendiri, dengan tautan ke ADR-nya;
- perubahan docs, deviasi, dan batasan yang tersisa;
- rujukan ke arsip `ai_docs/steps_done/<NN>-....md`.

Jangan merge PR-nya. Itu bagian owner.

---

## Tes browser

Setiap tes browser dijalankan oleh **subagent dengan model `opus` dan effort `low`** (tool Agent: `model: "opus"`, `effort: "low"`). Ini aturan owner dan berlaku untuk demo pertama maupun tes akhir. Jangan mengemudikan browser dari sesi utama: screenshot dan isi halaman akan memenuhi konteks yang masih kamu butuhkan untuk memperbaiki kode.

Subagent mulai tanpa konteks apa pun, jadi brief-nya harus berdiri sendiri:

- URL yang diuji dan cara masuk: akun seed per role (ambil dari `services/*/seeds/`), Mailpit `http://localhost:8025` kalau alurnya butuh email;
- daftar skenario bernomor, masing-masing dengan langkah dan hasil yang diharapkan;
- larangan mengubah kode: tugasnya hanya menguji dan melapor;
- format laporan: PASS/FAIL per skenario, apa yang benar-benar terlihat di layar, serta error konsol dan request yang gagal.

Turunkan skenario dari SRS dan kontrak, bukan dari implementasimu. Skenario yang ditulis dari kodenya hanya membuktikan kode melakukan apa yang kode lakukan. Untuk setiap FR, cakup yang relevan:

- jalur sukses, dari sudut setiap role yang berhak;
- input tidak valid dan pesan validasinya;
- akses yang harus ditolak: anonim, role lain, data milik user atau organisasi lain;
- state kosong, loading, dan error (TDD §7.5);
- viewport mobile, dan bahasa `id` serta `en`.

Tes akhir menambah satu hal: smoke test alur dari slice lama yang ikut tersentuh perubahanmu.

Baca laporannya dengan kritis. "PASS" tanpa keterangan apa yang terlihat belum jadi bukti: minta subagent mengulang skenario itu. Untuk FAIL, cari akar masalahnya di kode sebelum memperbaiki.

---

## Kalau macet

Hambatan biasa bukan alasan berhenti: stack belum menyala, port bentrok, tes flaky, tool gagal. Diagnosa dulu (banyak yang sudah tercatat di bagian batasan `CURRENT_STATE.md`), selesaikan, lanjut.

Berhenti hanya untuk blocker sungguhan, yaitu yang tidak bisa kamu lewati tanpa melanggar AGENTS.md atau tanpa hal yang hanya dimiliki owner (kredensial, persetujuan atas hal di [batas keputusan](#keputusan)). Dalam kasus itu jangan buka PR. Commit pekerjaan yang ada, jalankan `steps-done` dengan status `partial` atau `blocked`, lalu laporkan persis apa yang menghalangi dan apa yang kamu butuhkan.

Jangan pernah membuka PR dengan gerbang yang belum lolos, dan jangan pernah menulis sesuatu lolos tanpa menjalankannya.

---

## Selesai ketika

Semua ini benar, dan masing-masing bisa kamu tunjukkan buktinya:

- [ ] setiap FR slice terimplementasi dan Definition of Done AGENTS §7 terpenuhi;
- [ ] verifikasi lokal penuh hijau pada commit terakhir yang mengubah kode;
- [ ] demo browser pertama dan tes browser akhir dijalankan oleh subagent Opus low, dan tes akhir bersih;
- [ ] `code-review xhigh` dijalankan tepat dua kali, dan temuannya diperbaiki atau dicatat alasannya;
- [ ] setiap keputusan yang kamu ambil sendiri punya ADR;
- [ ] `steps-done` sudah dijalankan dan hasilnya ter-commit;
- [ ] PR terbuka ke `main`.

Tutup dengan laporan singkat untuk owner: URL PR, FR yang dikirim, hasil verifikasi, keputusan yang kamu ambil sendiri, dan apa pun yang belum selesai atau belum terverifikasi.
