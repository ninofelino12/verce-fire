# BizFlow Data Logger — Dokumentasi Lanjutan

Lanjutan dari `docs/usage.md`. Dokumen ini mencakup referensi endpoint yang lebih lengkap, contoh integrasi dari aplikasi lain, setup lingkungan, log/Vercel observability, dan panduan pengembangan.

URL produksi: `https://firebase-five-mu.vercel.app/`

---

## 1. Ringkasan endpoint (tabel)

| Method   | Path                             | Keterangan                                       | CORS |
|----------|----------------------------------|--------------------------------------------------|------|
| GET      | `/api/health`                    | Status servis                                    | Ya   |
| GET      | `/api/read/<path>`               | Baca data RTDB pada path tertentu                | Ya   |
| POST     | `/api/write/<path>`              | Tulis/overwrite data JSON ke path (PUT semantics)| Ya   |
| POST     | `/api/write/<path>?method=POST`  | Append ke list di RTDB (POST semantics)          | Ya   |
| GET      | `/api/query?path=<path>&limit=50`| Kueri data terbaru; fallback ke Postgres         | Ya   |
| GET      | `/api/paths`                     | Daftar path yang tersedia di root RTDB           | Ya   |

Semua route `/api/*` membungkus middleware `WithCORS` yang mengizinkan preflight `OPTIONS` dan mengeset header CORS secara permissive untuk pengembangan.

---

## 2. Contoh request dan respons

### Health

**Request:**

```bash
curl https://firebase-five-mu.vercel.app/api/health
```

**Respons:**

```json
{"status": "ok"}
```

---

### Read

**Request:**

```bash
curl https://firebase-five-mu.vercel.app/api/read/sensors/temperature
```

**Respons (contoh RTDB sudah ada data):**

```json
{"value": 25.5, "timestamp": "2026-12-01T10:00:00Z"}
```

Jika RTDB tidak reachable, respons bisa berupa log Postgres bila `DATABASE_URL` diatur.

---

### Write (overwrite)

**Request:**

```bash
curl -X POST https://firebase-five-mu.vercel.app/api/write/sensors/temperature \
  -H "Content-Type: application/json" \
  -d '{"value": 26.0, "timestamp": "2026-12-01T11:00:00Z"}'
```

**Respons:**

```json
{"status": "written"}
```

---

### Write (append, method=POST)

**Request:**

```bash
curl -X POST "https://firebase-five-mu.vercel.app/api/write/logs/2026-12-01?method=POST" \
  -H "Content-Type: application/json" \
  -d '{"message": "sensor checked"}'
```

**Respons:**

```json
{"status": "pushed"}
```

---

### Query

**Request:**

```bash
curl "https://firebase-five-mu.vercel.app/api/query?path=sensors/temperature&limit=5"
```

**Respons (contoh Postgres log):**

```json
[
  {
    "path": "sensors/temperature",
    "payload": {"value": 26.0, "timestamp": "2026-12-01T11:00:00Z"},
    "created_at": "2026-12-01T11:00:00Z"
  }
]
```

Jika data ada di RTDB, respons bisa berupa objek/skalar langsung sesuai data RTDB.

---

### Daftar path

**Request:**

```bash
curl https://firebase-five-mu.vercel.app/api/paths
```

**Respons:**

```json
["sensors/temperature", "logs/2026-12-01"]
```

---

## 3. Integrasi dari aplikasi lain

### JavaScript (browser)

Akses langsung dari halaman web (CORS diizinkan untuk pengembangan):

```js
// Health
const health = await fetch("https://firebase-five-mu.vercel.app/api/health");
const healthJson = await health.json();

// Read
const read = await fetch(
  "https://firebase-five-mu.vercel.app/api/read/sensors/temperature"
);
const readJson = await read.json();

// Write
const write = await fetch(
  "https://firebase-five-mu.vercel.app/api/write/sensors/temperature",
  {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ value: 27.0, timestamp: new Date().toISOString() }),
  }
);
const writeJson = await write.json();

// Query
const query = await fetch(
  "https://firebase-five-mu.vercel.app/api/query?path=sensors/temperature&limit=10"
);
const queryJson = await query.json();

// Paths
const paths = await fetch(
  "https://firebase-five-mu.vercel.app/api/paths"
);
const pathsJson = await paths.json();
```

### JavaScript (Node/React/frontend umum)

```js
const BASE = "https://firebase-five-mu.vercel.app";

async function apiHealth() {
  const res = await fetch(`${BASE}/api/health`);
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

async function apiRead(path) {
  const res = await fetch(`${BASE}/api/read/${encodeURIComponent(path)}`);
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

async function apiWrite(path, payload, method = "PUT") {
  const url = method === "POST"
    ? `${BASE}/api/write/${encodeURIComponent(path)}?method=POST`
    : `${BASE}/api/write/${encodeURIComponent(path)}`;
  const res = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

async function apiQuery(path, limit = 50) {
  const res = await fetch(
    `${BASE}/api/query?path=${encodeURIComponent(path)}&limit=${limit}`
  );
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

async function apiPaths() {
  const res = await fetch(`${BASE}/api/paths`);
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}
```

### cURL (ringkasan)

Lihat contoh di atas untuk bentuk perintah lengkap. Untuk kustomisasi, ubah:
- `<path>` sesuai struktur RTDB.
- `limit` untuk query.
- `?method=POST` untuk append.

---

## 4. Setup lingkungan

### Variabel wajib

| Variable               | Keterangan                                |
|------------------------|-------------------------------------------|
| `API_KEY`              | Firebase API key                          |
| `RTDB_URL`             | URL Realtime Database                     |
| `FIREBASE_PROJECT_ID`  | Firebase project ID                       |

### Variabel opsional

| Variable        | Keterangan                           |
|-----------------|--------------------------------------|
| `DATABASE_URL`  | URL Postgres untuk logging (Neon dsn)|

### Local dengan .env

Contoh file lokal (jangan commit rahasia):

```bash
# .env.local
API_KEY=AIza...
RTDB_URL=https://...firebasedatabase.app
FIREBASE_PROJECT_ID=...
DATABASE_URL=postgresql://...
```

Servis membaca dari `os.Getenv`. Untuk development lokal tanpa Vercel:

```bash
go run main.go
```

Jika menggunakan Vercel dev:

```bash
npx vercel dev
```

### Checklist pertama kali

1. Dapatkan Firebase API key dari Firebase console.
2. Dapatkan URL RTDB dari Firebase console (Realtime Database).
3. Dapatkan Firebase project ID.
4. (Opsional) Buat Postgres database dan atur `DATABASE_URL`.
5. Set variabel di Vercel dashboard atau lewat CLI.
6. Deploy: `vercel --prod`.

---

## 5. Observability dan log

### Log dari servis

Servis mencetak log ke stdout. Contoh pesan:
- `[Firebase] GET <url>`
- `[Firebase] PUT <url>`
- Firebase read/write failure logs.

Di Vercel, log tersedia di dasbor Vercel (Logs).

### Log database (opsional)

Jika `DATABASE_URL` diatur, servis:
- Membuat tabel `log_entries` otomatis jika belum ada.
- Mencatat baca/tulis ke tabel.
- Menyimpan payload sebagai JSONB.

Struktur tabel:

```sql
CREATE TABLE IF NOT EXISTS log_entries (
  id SERIAL PRIMARY KEY,
  path TEXT NOT NULL,
  payload JSONB,
  created_at TIMESTAMPTZ DEFAULT NOW()
);
```

Untuk inspeksi manual:

```sql
SELECT path, payload, created_at
FROM log_entries
WHERE path = 'sensors/temperature'
ORDER BY created_at DESC
LIMIT 50;
```

---

## 6. Keterbatasan dan catatan pengembangan

- Cold start Vercel membuat klien Firebase diinisialisasi tiap invocation; tidak ada koneksi persisten.
- I/O Firebase menggunakan REST API RTDB, bukan Firebase Admin SDK di Go.
- Ukuran body request dibatasi oleh batas Vercel (~4.5 MB). Untuk logger, pertahankan payload kecil.
- Preflight `OPTIONS` dijahit dengan `204 No Content` dan header CORS di-set untuk semua route `/api/*`.
- Header CORS bersifat permissive (`Access-Control-Allow-Origin: *`) untuk pengembangan. Untuk produksi, pertimbangkan pembatasan origin jika perlu.
- `/api/paths` memfilter path yang mengandung karakter aneh (misalnya HTML comment).
- Jika RTDB tidak reachable dan Postgres tidak tersedia, endpoint mungkin mengembalikan `503` atau `404` sesuai kondisi.

---

## 7. Referensi cepat error umum

| Gejala                                 | Kemungkinan penyebab                       |
|----------------------------------------|--------------------------------------------|
| `firebase not configured`              | `FIREBASE_PROJECT_ID` / `RTDB_URL` kosong  |
| `not found`                            | Path belum ada di RTDB atau log             |
| `invalid json`                         | Body POST bukan JSON valid                  |
| `write failed` / `read failed`         | RTDB error; fallback ke Postgres jika ada   |
| Preflight gagal di browser              | CORS belum di-set atau origin diblokir      |

---

## 8. File terkait

- `main.go` — implementasi servis, handler, dan middleware CORS.
- `vercel.json` — konfigurasi Vercel Go.
- `public/index.html` — frontend bawaan.
`