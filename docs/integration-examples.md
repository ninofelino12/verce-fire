# BizFlow Data Logger — Contoh Integrasi dari Aplikasi Lain

Akses cross-origin diperbolehkan untuk keperluan pengembangan. Dokumen ini berisi contoh request dari aplikasi lain ke backend BizFlow Data Logger.

URL produksi: `https://firebase-five-mu.vercel.app/`

---

## 1. Akses dari halaman web statis

Contoh halaman HTML sederhana yang membaca health dan data sensor.

```html
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <title>Contoh Integrasi BizFlow Data Logger</title>
</head>
<body>
  <h1>Contoh Integrasi</h1>
  <pre><code id="out">Loading...</code></pre>

  <script>
    const BASE = "https://firebase-five-mu.vercel.app";

    async function run() {
      const lines = [];

      // Health
      const health = await fetch(`${BASE}/api/health`);
      const healthJson = await health.json();
      lines.push("health:", JSON.stringify(healthJson));

      // Read
      const read = await fetch(`${BASE}/api/read/sensors/temperature`);
      const readJson = await read.json();
      lines.push("read:", JSON.stringify(readJson));

      // Paths
      const paths = await fetch(`${BASE}/api/paths`);
      const pathsJson = await paths.json();
      lines.push("paths:", JSON.stringify(pathsJson));

      // Query
      const query = await fetch(
        `${BASE}/api/query?path=sensors/temperature&limit=3`
      );
      const queryJson = await query.json();
      lines.push("query:", JSON.stringify(queryJson));

      document.getElementById("out").textContent = lines.join("\n");
    }

    run().catch((err) => {
      document.getElementById("out").textContent = "Error: " + err.message;
    });
  </script>
</body>
</html>
```

---

## 2. Akses dari aplikasi frontend modern (contoh umum)

### Fetch helper

```js
const BASE = "https://firebase-five-mu.vercel.app";

async function request(path, options = {}) {
  const res = await fetch(`${BASE}${path}`, options);
  if (!res.ok) {
    const body = await res.text();
    throw new Error(`HTTP ${res.status}: ${body}`);
  }
  const contentType = res.headers.get("content-type") || "";
  if (contentType.includes("application/json")) {
    return res.json();
  }
  return res.text();
}

// Health
const health = await request("/api/health");

// Read
const data = await request("/api/read/sensors/temperature");

// Write (overwrite)
await request("/api/write/sensors/temperature", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ value: 28.0, timestamp: new Date().toISOString() }),
});

// Write (append)
await request("/api/write/logs/2026-12-01?method=POST", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ message: "event logged" }),
});

// Query
const recent = await request(
  "/api/query?path=sensors/temperature&limit=10"
);

// Paths
const paths = await request("/api/paths");
```

---

## 3. Akses dari aplikasi backend (contoh ringkas)

### Python (requests)

```python
import requests

BASE = "https://firebase-five-mu.vercel.app"

# Health
r = requests.get(f"{BASE}/api/health")
print(r.json())

# Read
r = requests.get(f"{BASE}/api/read/sensors/temperature")
print(r.json())

# Write
r = requests.post(
    f"{BASE}/api/write/sensors/temperature",
    json={"value": 30.0, "timestamp": "2026-12-01T12:00:00Z"},
)
print(r.json())

# Write (append)
r = requests.post(
    f"{BASE}/api/write/logs/2026-12-01?method=POST",
    json={"message": "backend wrote"},
)
print(r.json())

# Query
r = requests.get(
    f"{BASE}/api/query",
    params={"path": "sensors/temperature", "limit": 5},
)
print(r.json())

# Paths
r = requests.get(f"{BASE}/api/paths")
print(r.json())
```

### Node.js (undici/fetch)

```js
const BASE = "https://firebase-five-mu.vercel.app";

async function main() {
  const health = await fetch(`${BASE}/api/health`).then((r) => r.json());
  console.log("health", health);

  const read = await fetch(`${BASE}/api/read/sensors/temperature`).then(
    (r) => r.json()
  );
  console.log("read", read);

  const write = await fetch(`${BASE}/api/write/sensors/temperature`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ value: 31.0, timestamp: new Date().toISOString() }),
  }).then((r) => r.json());
  console.log("write", write);

  const paths = await fetch(`${BASE}/api/paths`).then((r) => r.json());
  console.log("paths", paths);
}

main().catch(console.error);
```

---

## 4. Contoh preflight dan verifikasi CORS

### Preflight OPTIONS

```bash
curl -i -X OPTIONS \
  https://firebase-five-mu.vercel.app/api/read/sensors/temperature \
  -H "Origin: https://contoh.app" \
  -H "Access-Control-Request-Method: GET" \
  -H "Access-Control-Request-Headers: Content-Type"
```

Header respons yang diharapkan:
- `Access-Control-Allow-Origin: *`
- `Access-Control-Allow-Methods: GET, POST, PUT, OPTIONS`
- `Access-Control-Allow-Headers: Content-Type, Authorization`
- `Access-Control-Max-Age: 86400`
- Status `204 No Content`

### Request cross-origin biasa

```bash
curl -i \
  https://firebase-five-mu.vercel.app/api/read/sensors/temperature \
  -H "Origin: https://contoh.app"
```

---

## 5. Penanganan respons

Server dapat mengembalikan:
- JSON pada endpoint API.
- `204 No Content` untuk preflight OPTIONS.
- Kode error seperti `400`, `404`, `500`, `503` sesuai kondisi.

Contoh penanganan dasar:

```js
async function safeFetch(path, options = {}) {
  const res = await fetch(`${BASE}${path}`, options);
  const body = await res.json().catch(() => res.text());
  if (!res.ok) {
    throw new Error(`${res.status} ${res.statusText}: ${JSON.stringify(body)}`);
  }
  return body;
}
```

---

## 6. Catatan penting untuk integrasi

- Gunakan HTTPS jika memanggil dari aplikasi lain di luar Vercel.
- Preflight terjadi untuk request non-simple (misalnya POST dengan Content-Type bukan 단순 form).
- CORS saat ini bersifat permissive untuk pengembangan; untuk produksi, pertimbangkan pembatasan origin jika perlu.
- Path harus di-encode jika mengandung karakter khusus (contoh: `encodeURIComponent` di JS, `urllib.parse.quote` di Python).
- Jika menggunakan `?method=POST`, pastikan query string tidak mengganggu encoding path.

---

## 7. Endpoint yang sering digunakan

| Tujuan                     | Method | Path                                 |
|----------------------------|--------|--------------------------------------|
| Cek kesehatan              | GET    | `/api/health`                        |
| Baca data satu path        | GET    | `/api/read/<path>`                   |
| Tulis/overwrite data       | POST   | `/api/write/<path>`                  |
| Append ke list             | POST   | `/api/write/<path>?method=POST`      |
| Kueri data terbaru         | GET    | `/api/query?path=<path>&limit=50`    |
| Daftar path root           | GET    | `/api/paths`                         |
