# BizFlow Data Logger — Prompt Developer

Backend Go serverless yang membaca/menulis data ke Firebase Realtime Database (RTDB) dan mengekspornya sebagai API.
URL produksi: `https://firebase-five-mu.vercel.app/`

---

## Untuk apa API ini

- Baca data logger dari RTDB lewat HTTP.
- Tulis data logger ke RTDB lewat HTTP.
- Kueri data terbaru dengan limit.
- Dapat daftar path yang ada di root RTDB.
- Diakses dari aplikasi lain tanpa CORS error (development).

---

## EndpointUtama

| Method | Path | Keterangan |
|--------|------|------------|
| GET | `/api/health` | Status servis |
| GET | `/api/read/<path>` | Baca data RTDB pada path |
| POST | `/api/write/<path>` | Tulis JSON ke RTDB pada path (PUT semantics) |
| POST | `/api/write/<path>?method=POST` | Append ke list RTDB |
| GET | `/api/query?path=<path>&limit=50` | Data terbaru pada path (RTDB atau fallback Postgres) |
| GET | `/api/paths` | Daftar path di root RTDB |
| GET | `/api/prompt` | Prompt developer ini (teks) |

---

## Contoh cepat

Baca:

```bash
curl https://firebase-five-mu.vercel.app/api/read/sensors/temperature
```

Tulis:

```bash
curl -X POST https://firebase-five-mu.vercel.app/api/write/sensors/temperature \
  -H "Content-Type: application/json" \
  -d '{"value": 25.5, "timestamp": "2026-12-01T10:00:00Z"}'
```

Kueri:

```bash
curl "https://firebase-five-mu.vercel.app/api/query?path=sensors/temperature&limit=20"
```

Daftar path:

```bash
curl https://firebase-five-mu.vercel.app/api/paths
```

Prompt developer (via API):

```bash
curl https://firebase-five-mu.vercel.app/api/prompt
```

---

## CORS

Diumkan untuk pengembangan. Header yang dikirim:

- `Access-Control-Allow-Origin: *`
- `Access-Control-Allow-Methods: GET, POST, PUT, OPTIONS`
- `Access-Control-Allow-Headers: Content-Type, Authorization`
- `Access-Control-Max-Age: 86400`

Preflight `OPTIONS` dijahit dengan `204 No Content`.

---

## Environment variables (wajib)

| Variable | Keterangan |
|----------|------------|
| `API_KEY` | Firebase API key |
| `RTDB_URL` | URL Realtime Database |
| `FIREBASE_PROJECT_ID` | Firebase project ID |

Opsional:

| Variable | Keterangan |
|----------|------------|
| `DATABASE_URL` | URL Postgres untuk logging |

---

## Frontend bawaan

`https://firebase-five-mu.vercel.app/`

- Sidebar path (`/api/paths`)
- Panel data (`/api/query`)
- Mode live tiap 3 detik

---

## Lokal

Prasyarat: Go 1.21+.

```bash
go run main.go
```

Cek build:

```bash
go build -buildvcs=false -o /dev/null .
```

---

## Deploy

Dari root:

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

## Struktur repo

- `main.go` — entrypoint, router, handler, CORS, klien Firebase, logger Postgres
- `vercel.json` — konfigurasi Vercel
- `public/index.html` — frontend bawaan
- `docs/` — dokumentasi

---

## Dokumentasi lebih lanjut

- `docs/usage.md`
- `docs/advanced.md`
- `docs/integration-examples.md`
- `docs/local-setup.md`
- `docs/observability.md`
- `docs/development-guide.md`
- `docs/index.md`

---

## Endpoint prompt developer

`GET /api/prompt` mengembalikan teks prompt developer ini. Cocok untuk:

- Mengingat endpoint dan cara pakai cepat saat development.
- Mengakses dokumentasi dasar dari aplikasi lain tanpa buka halaman docs.

Respons: plain text prompt.md.
