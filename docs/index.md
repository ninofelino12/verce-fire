# BizFlow Data Logger — Dokumentasi

Dokumentasi backend BizFlow Data Logger (Go + Vercel + Firebase RTDB).

URL produksi: `https://firebase-five-mu.vercel.app/`

---

## Dokumen

| Dokumen | Keterangan |
|---------|------------|
| [usage.md](usage.md) | Panduan pemakaian: endpoint dasar, cara akses dari aplikasi lain, CORS, frontend bawaan, environment variables, development, dan deploy. |
| [advanced.md](advanced.md) | Lanjutan: tabel ringkasan endpoint, contoh request/respons lengkap, setup lingkungan, observability, keterbatasan, dan catatan pengembangan. |
| [integration-examples.md](integration-examples.md) | Contoh integrasi dari aplikasi lain: halaman web statis, frontend umum, backend Python/Node, dan verifikasi CORS. |
| [local-setup.md](local-setup.md) | Panduan setup lingkungan lokal: salin file env, jalanin Go, Vercel dev, dan verifikasi. |
| [observability.md](observability.md) | Observability dan log: log servis, log Vercel, log database opsional, inspeksi manual, dan troubleshooting. |
| [development-guide.md](development-guide.md) | Panduan pengembangan: struktur inti, alur request, cara tambah endpoint, wrapper handler, testing, dan checklist deploy. |

---

## Ringkasan cepat

- Endpoint utama: `/api/health`, `/api/read/<path>`, `/api/write/<path>`, `/api/query`, `/api/paths`, `/api/prompt` (prompt developer).
- CORS diizinkan untuk pengembangan; semua route `/api/*` membungkus `WithCORS`.
- Wajib ada: `API_KEY`, `RTDB_URL`, `FIREBASE_PROJECT_ID`.
- Opsional: `DATABASE_URL` untuk logging Postgres.

---

## Cara membaca

Jika baru pertama kali:
1. Baca `usage.md` untuk cara dasar.
2. Lihat `integration-examples.md` jika ingin menghubungkan aplikasi lain.
3. Lihat `local-setup.md` jika mempersiapkan lingkungan lokal.
4. Lihat `advanced.md`, `observability.md`, dan `development-guide.md` untuk topik lebih dalam.
