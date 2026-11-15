-- S19 admin demo data. DEV ONLY. Idempotent: rows whose id or live slug
-- already exist are left as they are.
--
-- Public blog (ADR-0031): six published blog articles across the
-- categories, plus one draft and one archived article that must never be
-- public. Authored by admin@findme.local (…0004), like the S18 content.
INSERT INTO cms_content (id, slug, title, body, type, status, parent_id, metadata, author_id, published_at, created_at, updated_at)
VALUES
    ('01990000-0000-7000-8000-000000001901', 'cara-menulis-cv-untuk-fresh-graduate', 'Cara Menulis CV untuk Fresh Graduate',
     E'# Cara Menulis CV untuk Fresh Graduate\n\nCV adalah kesan pertama Anda di mata perekrut. Sebagai lulusan baru, tonjolkan **potensi** dan **pengalaman relevan**, bukan lamanya bekerja.\n\n## Struktur yang disarankan\n\n1. Data diri singkat dan tautan LinkedIn atau portofolio.\n2. Ringkasan profil dua sampai tiga kalimat.\n3. Pendidikan beserta IPK bila di atas 3,00.\n4. Pengalaman organisasi, magang, atau proyek kuliah.\n5. Keahlian teknis dan bahasa.\n\n## Kesalahan yang sering terjadi\n\n- Menulis CV lebih dari dua halaman.\n- Memakai foto yang tidak formal.\n- Tidak menyesuaikan isi dengan lowongan.\n\n> Simpan CV dalam format PDF dengan nama file yang jelas, misalnya `CV_Nama_Posisi.pdf`.',
     'blog', 'published', NULL,
     '{"category": "cv_resume", "seo_title": "Cara Menulis CV Fresh Graduate yang Dilirik Perekrut", "seo_description": "Panduan menyusun CV satu halaman untuk lulusan baru: struktur, isi, dan kesalahan yang perlu dihindari."}',
     '01990000-0000-7000-8000-000000000004', now() - interval '12 days', now() - interval '13 days', now() - interval '12 days'),
    ('01990000-0000-7000-8000-000000001902', 'menjawab-ceritakan-tentang-diri-anda', 'Menjawab "Ceritakan tentang Diri Anda" saat Wawancara',
     E'# Menjawab "Ceritakan tentang Diri Anda"\n\nPertanyaan pembuka ini menentukan arah wawancara. Gunakan pola **masa kini, masa lalu, masa depan**.\n\n## Pola jawaban\n\n- *Masa kini*: status Anda sekarang, misalnya mahasiswa tingkat akhir Teknik Informatika.\n- *Masa lalu*: pengalaman yang relevan dengan posisi.\n- *Masa depan*: alasan Anda tertarik pada perusahaan dan peran ini.\n\n## Contoh singkat\n\n> Saya mahasiswa semester tujuh yang aktif di himpunan sebagai koordinator acara. Tahun lalu saya magang sebagai analis data dan ingin memperdalam kemampuan itu di tim Anda.\n\nLatih jawaban ini sampai bisa disampaikan dalam **satu sampai dua menit**.',
     'blog', 'published', NULL,
     '{"category": "interview"}',
     '01990000-0000-7000-8000-000000000004', now() - interval '9 days', now() - interval '10 days', now() - interval '8 days'),
    ('01990000-0000-7000-8000-000000001903', 'tips-lolos-seleksi-magang', '7 Tips Lolos Seleksi Magang di Perusahaan Impian',
     E'# 7 Tips Lolos Seleksi Magang\n\nPersaingan magang di perusahaan besar cukup ketat. Berikut langkah yang bisa Anda siapkan sejak sekarang.\n\n1. Mulai mencari lowongan tiga bulan sebelum periode magang.\n2. Lengkapi profil FINDME agar rekomendasi lowongan lebih tepat.\n3. Siapkan portofolio sederhana, misalnya di GitHub atau Behance.\n4. Tulis surat lamaran yang spesifik untuk setiap perusahaan.\n5. Minta surat rekomendasi dari dosen pembimbing.\n6. Latih wawancara bersama teman.\n7. Kirim ucapan terima kasih setelah wawancara.\n\n## Jangan lupa\n\nPerhatikan **persyaratan administrasi** kampus, seperti surat pengantar dan konversi SKS.',
     'blog', 'published', NULL,
     '{"category": "internship", "seo_description": "Tujuh langkah praktis untuk mahasiswa agar lolos seleksi magang, dari mencari lowongan hingga follow-up wawancara."}',
     '01990000-0000-7000-8000-000000000004', now() - interval '6 days', now() - interval '7 days', now() - interval '6 days'),
    ('01990000-0000-7000-8000-000000001904', 'adaptasi-minggu-pertama-kerja', 'Adaptasi di Minggu Pertama Kerja',
     E'# Adaptasi di Minggu Pertama Kerja\n\nMinggu pertama adalah waktu untuk **belajar dan mengamati**. Tidak ada yang mengharapkan Anda langsung sempurna.\n\n## Yang perlu dilakukan\n\n- Catat nama rekan kerja dan peran mereka.\n- Pahami alat kerja tim, misalnya aplikasi chat dan manajemen tugas.\n- Tanyakan ekspektasi atasan untuk tiga bulan pertama.\n\n## Yang sebaiknya dihindari\n\n- Menunda bertanya karena sungkan.\n- Membandingkan cara kerja kantor lama secara berlebihan.\n\nBaca juga [panduan wawancara](/blog/menjawab-ceritakan-tentang-diri-anda) bila Anda masih dalam proses seleksi.',
     'blog', 'published', NULL,
     '{"category": "workplace", "og_image": "https://images.findme.local/blog/minggu-pertama.png"}',
     '01990000-0000-7000-8000-000000000004', now() - interval '4 days', now() - interval '5 days', now() - interval '3 days'),
    ('01990000-0000-7000-8000-000000001905', 'membangun-personal-branding-di-linkedin', 'Membangun Personal Branding di LinkedIn sejak Kuliah',
     E'# Personal Branding di LinkedIn\n\nPerekrut sering memeriksa profil LinkedIn sebelum memanggil kandidat. Profil yang rapi menambah kepercayaan.\n\n## Langkah dasar\n\n1. Gunakan foto profil yang jelas dan latar polos.\n2. Tulis *headline* yang menjelaskan minat, misalnya "Mahasiswa Akuntansi | Tertarik pada Audit".\n3. Isi bagian **Tentang** dengan cerita singkat.\n4. Tambahkan proyek dan sertifikat.\n\n## Konsisten berbagi\n\nBagikan hal yang Anda pelajari minimal sebulan sekali. Konsistensi lebih penting daripada jumlah unggahan.',
     'blog', 'published', NULL,
     '{"category": "career_tips"}',
     '01990000-0000-7000-8000-000000000004', now() - interval '2 days', now() - interval '3 days', now() - interval '2 days'),
    ('01990000-0000-7000-8000-000000001906', 'negosiasi-gaji-pertama', 'Negosiasi Gaji Pertama: Perlukah?',
     E'# Negosiasi Gaji Pertama\n\nBanyak lulusan baru ragu menegosiasikan gaji. Negosiasi yang **sopan dan berbasis data** justru menunjukkan profesionalisme.\n\n## Persiapan\n\n- Cari kisaran gaji posisi serupa di kota yang sama.\n- Hitung kebutuhan bulanan Anda.\n- Siapkan alasan berdasarkan keahlian, bukan kebutuhan pribadi.\n\n## Saat bernegosiasi\n\nSebutkan kisaran, bukan satu angka. Jika gaji pokok tidak bisa naik, tanyakan tunjangan lain seperti pelatihan atau kerja hibrida.',
     'blog', 'published', NULL,
     NULL,
     '01990000-0000-7000-8000-000000000004', now() - interval '1 day', now() - interval '1 day', now() - interval '1 day'),
    ('01990000-0000-7000-8000-000000001907', 'checklist-sebelum-wawancara-online', 'Checklist Sebelum Wawancara Online',
     E'# Checklist Sebelum Wawancara Online\n\n- Uji kamera, mikrofon, dan koneksi.\n- Siapkan latar yang rapi.\n- Tutup notifikasi aplikasi lain.',
     'blog', 'draft', NULL,
     '{"category": "interview"}',
     '01990000-0000-7000-8000-000000000004', NULL, now() - interval '1 day', now() - interval '1 day'),
    ('01990000-0000-7000-8000-000000001908', 'lowongan-magang-ramadan-2025', 'Lowongan Magang Selama Ramadan 2025',
     E'# Lowongan Magang Selama Ramadan 2025\n\nArtikel ini sudah tidak berlaku dan diarsipkan.',
     'blog', 'archived', NULL,
     '{"category": "internship"}',
     '01990000-0000-7000-8000-000000000004', now() - interval '200 days', now() - interval '201 days', now() - interval '30 days')
ON CONFLICT DO NOTHING;
