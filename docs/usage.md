# BizFlow Data Logger — Panduan Pemakaian

Backend Go serverless untuk membaca/menulis data ke Firebase Realtime Database (RTDB) dan menyajikannya sebagai API, termasuk akses cross-origin untuk keperluan pengembangan.

URL produksi: `https://firebase-five-mu.vercel.app/`

---

## Endpoint

### Kesehatan layanan

`GET /api/health`

Mengembalikan status servis.

```bash
curl https://firebase-five-mu.vercel.app/api/health
```

Contoh respons:

```json
{"status": "ok"}
```

---

### Membaca data

`GET /api/read/<path>`

Membaca data di RTDB pada path tertentu. Jika RTDB tidak reachable, fallback ke log Postgres.

```bash
curl https://firebase-five-mu.vercel.app/api/read/sensors/temperature
```

---

### Menulis data

`POST /api/write/<path>`

Menulis body JSON ke RTDB pada path tertentu (PUT semantics, overwrite). Juga tercatat di Postgres jika `DATABASE_URL` diatur.

```bash
curl -X POST https://firebase-five-mu.vercel.app/api/write/sensors/temperature \
  -H "Content-Type: application/json" \
  -d '{"value": 25.5, "timestamp": "2026-12-01T10:00:00Z"}'
```

Gunakan `?method=POST` untuk append ke list di RTDB:

```bash
curl -X POST "https://firebase-five-mu.vercel.app/api/write/logs/2026-12-01?method=POST" \
  -H "Content-Type: application/json" \
  -d '{"message": "sensor checked"}'
```

---

### Kueri data terbaru

`GET /api/query?path=<path>&limit=50`

Mengembalikan data terbaru pada path tertentu. Coba RTDB dulu; fallback ke log Postgres.

```bash
curl "https://firebase-five-mu.vercel.app/api/query?path=sensors/temperature&limit=20"
```

---

### Daftar path

`GET /api/paths`

Mengembalikan daftar path yang tersedia di root RTDB.

```bash
curl https://firebase-five-mu.vercel.app/api/paths
```

---

### Prompt developer

`GET /api/prompt`

Mengembalikan teks prompt developer (ringkasan API cepat). Cocok untuk developer yang ingin mengingat endpoint dan cara pakai cepat, atau mengakses dokumentasi dasar dari aplikasi lain.

```bash
curl https://firebase-five-mu.vercel.app/api/prompt
```

---

## Akses dari aplikasi lain (CORS)

Servis ini mengizinkan akses cross-origin untuk pengembangan. Header CORS yang dikirim:

- `Access-Control-Allow-Origin: *`
- `Access-Control-Allow-Methods: GET, POST, PUT, OPTIONS`
- `Access-Control-Allow-Headers: Content-Type, Authorization`
- `Access-Control-Max-Age: 86400`

Preflight `OPTIONS` dijahit dengan status `204 No Content`.

Contoh verifikasi dari origin berbeda (bukan domain Vercel):

```bash
# Preflight
curl -i -X OPTIONS https://firebase-five-mu.vercel.app/api/health \
  -H "Origin: https://contoh.app" \
  -H "Access-Control-Request-Method: GET"

# Request biasa
curl -i https://firebase-five-mu.vercel.app/api/read/sensors/temperature \
  -H "Origin: https://contoh.app"
```

---

## Frontend bawaan

Halaman utama tercantum di `https://firebase-five-mu.vercel.app/`.

Fitur:

- Sidebar daftar path (fetch `/api/paths`).
- Panel data logger (fetch `/api/query?path=<path>&limit=...`).
- Mode live: Refresh setiap 3 detik.
- Path bisa dipilih dari sidebar atau diketik di input.

---

## Environment variables (wajib)

Dikonfigurasi di Vercel dashboard atau CLI.

| Variable               | Keterangan                                |
|------------------------|-------------------------------------------|
| `API_KEY`              | Firebase API key                          |
| `RTDB_URL`             | URL Realtime Database                     |
| `FIREBASE_PROJECT_ID`  | Firebase project ID                       |

Opsional:

| Variable        | Keterangan                           |
|-----------------|--------------------------------------|
| `DATABASE_URL`  | URL Postgres untuk logging (Neon dsn)|

Contoh set lewat CLI:

```bash
vercel env add API_KEY
vercel env add RTDB_URL
vercel env add FIREBASE_PROJECT_ID
```

---

## Development lokal

### Go

Prasyarat: Go 1.21+.

```bash
go run main.go
```

Servis listen di `:3000` jika variabel `PORT` tidak diatur.

Build cek:

```bash
go build -buildvcs=false -o /dev/null .
```

### Vercel lokal

```bash
npx vercel dev
```

---

## Deploy ke Vercel

Dari root repo:

```bash
vercel --prod
```

Konfigurasi Vercel sudah ada (`vercel.json`):

```json
{
  "version": 2,
  "framework": "go"
}
```

---

## Arsitektur singkat

- Runtime: Vercel serverless Go.
- I/O Firebase: REST API RTDB (tidak perlu Firebase Admin SDK di Go).
- Logging opsional: Postgres (`DATABASE_URL`) via `pgx` stdlib driver; tabel `log_entries` dibuat otomatis.
- CORS: middleware `WithCORS` membungkus seluruh route `/api/*`.

---

## Catatan

- Cold start Vercel melakukan inisialisasi klien Firebase setiap invocation.
- Ukuran body request maksimal ~4.5 MB (batas Vercel). Untuk logger, pertahankan payload kecil.
- Path yang berisi karakter aneh (misanya HTML comment) disaring di `/api/paths`.
