# BizFlow Data Logger — Observability dan Log

Dokumen ini menjelaskan cara membaca log servis, apa yang dicatat, dan cara inspeksi troubleshooting.

URL produksi: `https://firebase-five-mu.vercel.app/`

---

## 1. Log dari servis

Servis menulis log ke stdout. Log ini nanti tersedia di Vercel logs jika deploy ke Vercel.

Pesan log yang umum:

- Inisialisasi servis dan port.
- `[Firebase] GET <url>` untuk baca RTDB.
- `[Firebase] PUT <url>` untuk tulis RTDB.
- Status HTTP dan body Ringkas RTDB.
- Kegagalan request Firebase.
- Fallback ke Postgres jika RTDB gagal.

Contoh snippet log:

```text
listening on :3000
[Firebase] GET https://...firebasedatabase.app/sensors/temperature.json
[Firebase] GET https://...firebasedatabase.app/sensors/temperature.json status=200 body={"value":25.5,...}
```

---

## 2. Log di Vercel

Untuk melihat log deployment Vercel:

- Buka dasbor Vercel.
- Pilih project `firebase`.
- Buka tab Logs.

Log cocok untuk:
- Memastikan apakah RTDB berhasil diakses.
- Memastikan apakah fallback Postgres terjadi.
- Melihat error request Firebase.

---

## 3. Log database (opsional)

Jika `DATABASE_URL` diatur, servis mencatat:
- Setiap write (success dan failure).
- Setiap read (log baca).
- Fallback data dari Postgres ketika RTDB tidak reachable.

Tabel yang digunakan:

```sql
CREATE TABLE IF NOT EXISTS log_entries (
  id SERIAL PRIMARY KEY,
  path TEXT NOT NULL,
  payload JSONB,
  created_at TIMESTAMPTZ DEFAULT NOW()
);
```

---

## 4. Inspeksi manual di Postgres

Contoh kueri inspeksi:

```sql
-- Semua log terbaru
SELECT id, path, payload, created_at
FROM log_entries
ORDER BY created_at DESC
LIMIT 50;

-- Log untuk path tertentu
SELECT id, path, payload, created_at
FROM log_entries
WHERE path = 'sensors/temperature'
ORDER BY created_at DESC
LIMIT 50;

-- Log baca (dicatat dengan prefix reads:)
SELECT id, path, payload, created_at
FROM log_entries
WHERE path LIKE 'reads:%'
ORDER BY created_at DESC
LIMIT 50;
```

---

## 5. Error dan kode respons

Beberapa kondisi yang bisa mempengaruhi log dan respons:

| Kondisi                          | Respons yang mungkin | Catatan                              |
|----------------------------------|----------------------|--------------------------------------|
| RTDB tidak dikonfigurasi         | `503`                | `FIREBASE_PROJECT_ID` kosong         |
| Path tidak ada                   | `404`                | Bisa juga fallback ke Postgres       |
| Write/read RTDB gagal            | `500`                | Log kegagalan; fallback Postgres jika ada |
| Request JSON tidak valid         | `400`                | Body tidak bisa di-parse             |
| Tidak ada data sama sekali       | `404` atau kosong    | Tergantung endpoint                  |

---

## 6. Tips troubleshooting

- Periksa apakah `RTDB_URL` dan `FIREBASE_PROJECT_ID` sudah benar.
- Lihat log Vercel untuk informasi apakah request RTDB berhasil.
- Jika Postgres diatur dan RTDB gagal, cek apakah fallback log Postgres ada.
- Jika CORS bermasalah di aplikasi lain, pastikan request melewati preflight yang diizinkan.
- Untuk path aneh, `/api/paths` memfilter karakter yang mencurigakan.

---

## 7. Cold start

Di Vercel, setiap invocation dapat melakukan inisialisasi klien Firebase baru. Artinya:
- Tidak ada koneksi persisten antar request.
- Log akan muncul per invocation sesuai request yang diproses.

Jika ada masalah koneksi, revisi konfigurasi RTDB dan pastikan URL/proj ID sudah benar.
