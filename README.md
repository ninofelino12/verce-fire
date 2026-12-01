# BizFlow Data Logger (Go + Vercel + Firebase RTDB)

Serverless Go service for reading/writing Firebase Realtime Database, deployable on Vercel.

## Endpoints

### Health
- `GET /api/health` — service status

### Read
- `GET /api/read/<path>` — reads data from RTDB at `<path>`, with Postgres log fallback

  Example:
  ```
  GET https://<vercel-url>/api/read/sensors/temperature
  ```

### Write
- `POST /api/write/<path>` — writes JSON body to RTDB at `<path>` (PUT semantics, overwrite), also logged to Postgres

- `POST /api/write/<path>?method=POST` — appends to RTDB list

  Example:
  ```
  POST https://<vercel-url>/api/write/logs/2026-12-01
  Content-Type: application/json

  {"value": 23.5, "unit": "c"}
  ```

### Query
- `GET /api/query?path=<path>&limit=50` — returns recent logged data. Tries RTDB first; falls back to Postgres logs if RTDB unreachable.

  Example:
  ```
  GET https://<vercel-url>/api/query?path=sensors/temperature&limit=20
  ```

## Environment Variables (Vercel Dashboard)

| Variable               | Description                              |
|------------------------|------------------------------------------|
| `API_KEY`              | Firebase API key (from Firebase console) |
| `RTDB_URL`             | Realtime Database URL                    |
| `FIREBASE_PROJECT_ID`  | Firebase project ID                      |

## Local Development

```bash
# Install Go 1.21+
go run main.go
# (Vercel local dev: npx vercel dev)
```

## Deployment

```bash
vercel --prod
```

Set environment variables via Vercel dashboard or CLI:
```bash
vercel env add API_KEY
vercel env add RTDB_URL
vercel env add FIREBASE_PROJECT_ID
```

---

## PostgreSQL Logger

Set `DATABASE_URL` environment variable (from Neon or other Postgres) to enable logging. When set, the service:
- Creates `log_entries` table automatically on first write (idempotent)
- Logs every RTDB write (success & failures) to the table
- Logs every RTDB read to the table under `reads:<path>`
- Returns Postgres logs as fallback data source when RTDB is unreachable

Table: `log_entries(id, path, payload JSONB, created_at)`

## Notes

- Vercel cold start reinitializes Firebase client each invocation (no persistent connection).
- RTDB REST API used for I/O (no Firebase Admin SDK required in Go serverless).
- Max request body ~4.5 MB (Vercel limit). Keep payloads small for logger use cases.
- PostgreSQL connection uses `pgx` stdlib driver via `database/sql`; reconnects on each cold start.
