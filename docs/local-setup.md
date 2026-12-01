# BizFlow Data Logger — Panduan Setup Lingkungan

Dokumen ini menjelaskan cara menyiapkan lingkungan lokal untuk development BizFlow Data Logger.

---

## 1. Persyaratan

- Go 1.21+ (untuk menjalankan `main.go` dan build check).
- Vercel CLI (opsional, untuk `npx vercel dev` atau deploy).
- Akses ke Firebase project dengan RTDB aktif.
- (Opsional) Postgres database dengan `DATABASE_URL` untuk logging.

---

## 2. Salin file env contoh

Repo ini memiliki file lingkungan untuk referensi:

- `rtdb.env` — contoh variabel yang berkaitan dengan RTDB dan Postgres.

Jangan commit rahasia. Salin contoh ke file lokal yang di-ignore oleh git:

```bash
cp rtdb.env .env.local
```

Edit `.env.local` dan pastikan nilainya sesuai project:

```bash
# .env.local
API_KEY=AIza...
RTDB_URL=https://...firebasedatabase.app
FIREBASE_PROJECT_ID=...
DATABASE_URL=postgresql://...
```

Catatan: `rtdb.env` disertakan di repo hanya sebagai contoh/referensi.

---

## 3. Menjalankan lokal dengan Go

### Tanpa Vercel dev

```bash
go run main.go
```

Servis akan listen di port yang ditentukan oleh variabel `PORT`, atau `3000` jika tidak diatur.

### Build check

```bash
go build -buildvcs=false -o /dev/null .
```

### Dengan variabel lingkungan

Jika menggunakan `.env.local`, jalankan dengan environment yang sesuai sistem Anda. Contoh umum di Bash:

```bash
set -a
source .env.local
set +a
go run main.go
```

atau jalankan dengan inline env:

```bash
env $(cat .env.local | xargs) go run main.go
```

---

## 4. Menjalankan lokal dengan Vercel dev

Jika ingin lingkungan yang lebih mirip deploy Vercel:

```bash
npx vercel dev
```

Pastikan variabel lingkungan sudah tersedia di lingkungan lokal Vercel dev.

---

## 5. Endpoint lokal

Setelah servis lokal berjalan, endpoint tersedia di:

- `http://localhost:3000/api/health`
- `http://localhost:3000/api/read/<path>`
- `http://localhost:3000/api/write/<path>`
- `http://localhost:3000/api/query?path=<path>&limit=50`
- `http://localhost:3000/api/paths`

Jika `PORT` diatur, ganti `3000` dengan nilai tersebut.

---

## 6. Verifikasi lokal

Contoh verifikasi cepat:

```bash
curl http://localhost:3000/api/health

curl http://localhost:3000/api/paths

curl http://localhost:3000/api/read/sensors/temperature

curl -X POST http://localhost:3000/api/write/sensors/temperature \
  -H "Content-Type: application/json" \
  -d '{"value": 22.0, "timestamp": "2026-12-01T09:00:00Z"}'

curl "http://localhost:3000/api/query?path=sensors/temperature&limit=5"
```

Untuk tes CORS dari origin lain di lokal, gunakan curl dengan header `Origin`.

---

## 7. Firebase RTDB

Pastikan RTDB sudah aktif dan reachable dari environment lokal atau Vercel. Variabel yang harus diset:

- `RTDB_URL`
- `FIREBASE_PROJECT_ID`
- `API_KEY`

Jika variabel ini kosong, servis dapat me-return error terkait Firebase tidak dikonfigurasi.

---

## 8. Postgres (opsional)

Jika ingin logging ke Postgres:

1. Siapkan database Postgres.
2. Atur `DATABASE_URL` dengan DSN yang didukung `pgx` stdlib.
3. Servis akan membuat tabel `log_entries` otomatis jika belum ada.

Struktur tabel:

```sql
CREATE TABLE IF NOT EXISTS log_entries (
  id SERIAL PRIMARY KEY,
  path TEXT NOT NULL,
  payload JSONB,
  created_at TIMESTAMPTZ DEFAULT NOW()
);
```

---

## 9. Tips development

- Gunakan `go run main.go` untuk iterasi cepat.
- Perhatikan log stdout; servis mencetak info mengenai request Firebase dan kegagalan.
- Jika ingin mendekati behavior Vercel, gunakan `npx vercel dev`.
- Untuk testing lintas-origin di lokal, akses dari origin berbeda atau gunakan curl dengan header `Origin`.

---

## 10. Deploy ringkas

Setelah siap, deploy ke Vercel:

```bash
vercel --prod
```

Pastikan variabel lingkungan sudah diset di Vercel dashboard atau CLI sebelum deploy.
