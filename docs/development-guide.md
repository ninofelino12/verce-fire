# BizFlow Data Logger — Panduan Pengembangan

Dokumen ini untuk pengembang yang ingin memodifikasi atau mengembangkan BizFlow Data Logger.

---

## 1. Struktur inti

- `main.go` — entrypoint servis, router, handler, CORS middleware, klien Firebase, dan logger Postgres.
- `vercel.json` — konfigurasi deployment Vercel.
- `public/index.html` — frontend bawaan.
- Dokumen penggunaan ada di folder `docs/`.

---

## 2. Alur request singkat

1. Router menerima request ke `/api/*`.
2. Middleware `WithCORS` men-set header CORS dan menangani preflight OPTIONS.
3. Handler sesuai endpoint memproses request:
   - `health` → status ok.
   - `read` → baca RTDB, fallback Postgres.
   - `write` → tulis RTDB (PUT atau POST append), log ke Postgres jika ada.
   - `query` → kueri RTDB atau Postgres dengan limit.
   - `paths` → daftar path root RTDB.

---

## 3. Menambahkan endpoint baru

Langkah umum:

1. Buat handler baru (atau fungsi yang mengembalikan `http.HandlerFunc`).
2. Jika handler butuh wrapper `WithCORS`, bungkus dengan `WithCORS(...)`.
3. Daftarkan di router `main()` dengan method yang sesuai, termasuk `OPTIONS` jika diperlukan.

Contoh pola route:

```go
r.Handle("/api/contoh", WithCORS(http.HandlerFunc(contohHandler))).Methods("GET", "OPTIONS")
```

Pastikan handler menggunakan `writeJSON` untuk respons JSON agar konsisten.

---

## 4. Tipe handler dan wrapper

Servis menggunakan:

- `http.HandlerFunc` untuk handler biasa.
- `WithCORS(http.Handler) http.Handler` sebagai wrapper.
- `r.Handle(...)` karena `WithCORS(...)` mengembalikan `http.Handler`, bukan func.

Jika perbarui handler dan mendapatkan error tipe, cek apakah route menggunakan `r.HandleFunc` saat seharusnya `r.Handle`.

---

## 5. Respons JSON

Gunakan fungsi `writeJSON(w, code, v)` untuk respons JSON. Contoh:

```go
writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
```

Handler yang ada sudah mengikuti pola ini.

---

## 6. Interaksi dengan Firebase

Klien Firebase pada `main.go`:
- Membaca `FIREBASE_PROJECT_ID` dan `RTDB_URL`.
- Mengonversi path ke URL REST RTDB.
- GET untuk baca.
- PUT untuk overwrite.
- POST untuk append.

Jika perlu memodifikasi behavior RTDB:
- Sesuaikan metode HTTP atau header jika diperlukan.
- Perhatikan encoding path dan trailing `.json`.

---

## 7. Interaksi dengan Postgres

Logger Postgres:
- Diinisialisasi jika `DATABASE_URL` tersedia.
- Membuat tabel `log_entries` otomatis.
- Mencatat baca dan tulis.
- Menyediakan fallback kueri.

Jika perlu menambah fitur logging:
- Tambahkan method pada `PGLogger`.
- Pastikan handle kasus `db == nil` jika Postgres tidak dikonfigurasi.

---

## 8. CORS

CORS saat ini bersifat permissive untuk pengembangan. Jika nanti ingin membatasi:
- Modifikasi `WithCORS` atau tambah logika pilihan berdasarkan environment.
- Pertimbangkan penyesuaian origin, method, atau header.

Current header yang di-set:
- `Access-Control-Allow-Origin: *`
- `Access-Control-Allow-Methods: GET, POST, PUT, OPTIONS`
- `Access-Control-Allow-Headers: Content-Type, Authorization`
- `Access-Control-Max-Age: 86400`

---

## 9. Testing perubahan

1. Jalankan lokal:

```bash
go run main.go
```

2. Lakukan build check:

```bash
go build -buildvcs=false -o /dev/null .
```

3. Uji endpoint dengan curl atau aplikasi klien, termasuk preflight.

4. Jika mengubah CORS atau rute, uji preflight OPTIONS dan request biasa dari origin berbeda.

---

## 10. Pola pengembangan yang disarankan

- Jaga handler tetap kecil dan terfokus.
- Gunakan consistent error response (misalnya `{"error": "..."}`).
- Hindari commit rahasia; gunakan `.env.local` atau environment Vercel.
- Jika menambah dependency, perhatikan kompatibilitas dengan Vercel Go preset.

---

## 11. Hal yang perlu dipertimbangkan sebelum deploy

- Ubah di `main.go` atau file terkait.
- Lakukan build check.
- Pastikan CORS masih sesuai expectation.
- Pastikan RTDB dan Postgres (jika dipakai) masih berfungsi.
- Deploy:

```bash
vercel --prod
```

---

## 12. Sumber referensi dalam repo

- `main.go`
- `vercel.json`
- `public/index.html`
- `docs/usage.md`
- `docs/advanced.md`
- `docs/integration-examples.md`
- `docs/local-setup.md`
- `docs/observability.md`
