// Business Logic Layer
package main

import (
	"bytes"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// ---------------------------------------------------------------------------
// Firebase RTDB client
// ---------------------------------------------------------------------------

type Firebase struct {
	ProjectID string
	BaseURL   string
}

func NewFirebase() *Firebase {
	return &Firebase{
		ProjectID: os.Getenv("FIREBASE_PROJECT_ID"),
		BaseURL:   os.Getenv("RTDB_URL"),
	}
}

func (f *Firebase) path(p string) string {
	p = strings.TrimPrefix(p, "/")
	if f.BaseURL == "" || f.ProjectID == "" {
		return ""
	}
	u := strings.TrimRight(f.BaseURL, "/")
	return fmt.Sprintf("%s/%s.json", u, p)
}

func (f *Firebase) Get(p string) ([]byte, error) {
	p = strings.TrimSpace(p)
	url := f.path(p)
	if url == "" {
		return nil, fmt.Errorf("firebase not configured")
	}
	log.Printf("[Firebase] GET %s", url)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	log.Printf("[Firebase] GET %s status=%d body=%s", url, resp.StatusCode, string(body))
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("firebase returned %d", resp.StatusCode)
	}
	var out []byte
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&out); err != nil {
		// could be a scalar value like "3" or "true"; raw bytes from body
		return body, nil
	}
	return out, nil
}

func (f *Firebase) Set(p string, v interface{}) error {
	url := f.path(p)
	if url == "" {
		return fmt.Errorf("firebase not configured")
	}
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	log.Printf("[Firebase] PUT %s body=%s", url, string(body))
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Client-Agent", "BizFlowApp")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	log.Printf("[Firebase] PUT %s status=%d body=%s", url, resp.StatusCode, string(respBody))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("firebase returned %d", resp.StatusCode)
	}
	return nil
}

// ---------------------------------------------------------------------------
// CORS middleware: sets permissive CORS headers and handles OPTIONS preflight
// for development so that other applications can call the API without CORS errors.
// In production, narrow origins/methods/headers or gate this behind an env flag.
// ---------------------------------------------------------------------------

// WithCORS wraps an http.Handler and returns a handler that always sets CORS
// headers on the response and short-circuits preflight OPTIONS requests.
func WithCORS(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		h.ServeHTTP(w, r)
	})
}

func (f *Firebase) Push(p string, v interface{}) error {
	url := f.path(p)
	if url == "" {
		return fmt.Errorf("firebase not configured")
	}
	// use POST to append a new child with auto-generated key
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("firebase returned %d", resp.StatusCode)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Postgres logger
// ---------------------------------------------------------------------------

type PGLogger struct {
	db *sql.DB
}

func NewPGLogger() (*PGLogger, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, nil
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	l := &PGLogger{db: db}
	if err := l.ensureTable(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *PGLogger) ensureTable() error {
	_, err := l.db.Exec(`
		CREATE TABLE IF NOT EXISTS log_entries (
			id SERIAL PRIMARY KEY,
			path TEXT NOT NULL,
			payload JSONB,
			created_at TIMESTAMPTZ DEFAULT NOW()
		);
	`)
	return err
}

func (l *PGLogger) LogWrite(path string, payload interface{}, success bool) error {
	if l.db == nil {
		return nil
	}
	_, err := l.db.Exec(
		`INSERT INTO log_entries (path, payload, created_at) VALUES ($1, $2, $3)`,
		path, payload, time.Now().UTC(),
	)
	return err
}

func (l *PGLogger) LogRead(path string, payload interface{}) error {
	if l.db == nil {
		return nil
	}
	_, err := l.db.Exec(
		`INSERT INTO log_entries (path, payload, created_at) VALUES ($1, $2, $3)`,
		"reads:"+path, payload, time.Now().UTC(),
	)
	return err
}

func (l *PGLogger) Query(path string, limit int) ([]map[string]interface{}, error) {
	if l.db == nil {
		return nil, nil
	}
	rows, err := l.db.Query(
		`SELECT path, payload, created_at FROM log_entries
		 WHERE path = $1
		 ORDER BY created_at DESC LIMIT $2`,
		path,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]interface{}
	for rows.Next() {
		var p string
		var pay json.RawMessage
		var c time.Time
		if err := rows.Scan(&p, &pay, &c); err != nil {
			return nil, err
		}
		var m map[string]interface{}
		json.Unmarshal(pay, &m)
		out = append(out, map[string]interface{}{
			"path":       p,
			"payload":    m,
			"created_at": c.Format(time.RFC3339),
		})
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// CORS
// ---------------------------------------------------------------------------

// corsHeaders sets permissive CORS headers for development use by other applications.
// In production, narrow origins/methods/headers or gate this behind an env flag.
func corsHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Access-Control-Max-Age", "86400")
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

//go:embed prompt.md
var promptText string

// promptHandler membaca isi prompt.md (di-embed) dan mengembalikannya sebagai plain text.
// Berguna untuk developer yang ingin melihat ringkasan API via HTTP.
func promptHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if promptText == "" {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "prompt not found"})
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(promptText))
	}
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func readHandler(l *PGLogger, f *Firebase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		path := vars["path"]
		if path == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path required"})
			return
		}

		data, ferr := f.Get(path)
		if ferr != nil && f.ProjectID == "" {
			// firebase not configured at all
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "firebase not configured"})
			return
		}
		if ferr != nil {
			log.Printf("firebase read failed for %s: %v", path, ferr)
			// fallback to postgres
			pg, err := l.Query(path, 50)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "read failed"})
				return
			}
			if pg == nil {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
				return
			}
			l.LogRead(path, pg)
			writeJSON(w, http.StatusOK, pg)
			return
		}

		l.LogRead(path, data)
		if data == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		// Firebase may return a JSON object, array, or scalar; decode it for clean JSON output
		var parsed interface{}
		if err := json.Unmarshal(data, &parsed); err != nil {
			// fallback: return raw string
			writeJSON(w, http.StatusOK, string(data))
			return
		}
		writeJSON(w, http.StatusOK, parsed)
	}
}

func writeHandler(l *PGLogger, f *Firebase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		path := vars["path"]
		if path == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path required"})
			return
		}

		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}

		method := r.URL.Query().Get("method")
		if method == "POST" {
			if err := f.Push(path, body); err != nil {
				log.Printf("firebase push failed for %s: %v", path, err)
				l.LogWrite(path, body, false)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "write failed"})
				return
			}
			l.LogWrite(path, body, true)
			writeJSON(w, http.StatusCreated, map[string]string{"status": "pushed"})
			return
		}

		// PUT semantics by default
		if err := f.Set(path, body); err != nil {
			log.Printf("firebase set failed for %s: %v", path, err)
			l.LogWrite(path, body, false)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "write failed"})
			return
		}
		l.LogWrite(path, body, true)
		writeJSON(w, http.StatusOK, map[string]string{"status": "written"})
	}
}

func queryHandler(l *PGLogger, f *Firebase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Query().Get("path")
		if path == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path required"})
			return
		}
		limit := 50
		if s := r.URL.Query().Get("limit"); s != "" {
			if v, err := strconv.Atoi(s); err == nil && v > 0 {
				limit = v
			}
		}

		// try RTDB first
		data, ferr := f.Get(path)
		if ferr == nil && data != nil {
			l.LogRead(path, data)
			// Parse Firebase response as JSON for clean output
			var parsed interface{}
			if err := json.Unmarshal(data, &parsed); err != nil {
				writeJSON(w, http.StatusOK, string(data))
				return
			}
			writeJSON(w, http.StatusOK, parsed)
			return
		}
		if ferr != nil && f.ProjectID != "" {
			log.Printf("firebase query failed for %s: %v", path, ferr)
		}

		// fallback to postgres
		pg, err := l.Query(path, limit)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query failed"})
			return
		}
		if pg == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, pg)
	}
}

// pathsHandler returns a list of top-level paths available in RTDB root.
// It filters out paths that contain unusual characters (e.g., HTML comments).
func pathsHandler(fb *Firebase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := fb.Get("")
		if err != nil || data == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		var obj map[string]interface{}
		if err := json.Unmarshal(data, &obj); err != nil {
			// If root is a scalar, return empty list
			writeJSON(w, http.StatusOK, []interface{}{})
			return
		}
		paths := make([]string, 0, len(obj))
		for k := range obj {
			// skip paths that look like HTML comments or contain suspicious chars
			if strings.Contains(k, "<") || strings.Contains(k, ">") || strings.Contains(k, "!") {
				continue
			}
			paths = append(paths, k)
		}
		writeJSON(w, http.StatusOK, paths)
	}
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

func main() {
	r := mux.NewRouter()

	fb := NewFirebase()
	logger, err := NewPGLogger()
	if err != nil {
		log.Fatalf("pg logger init: %v", err)
	}

	r.Handle("/api/health", WithCORS(http.HandlerFunc(health))).Methods("GET", "OPTIONS")
	r.Handle("/api/read/{path:.*}", WithCORS(readHandler(logger, fb))).Methods("GET", "OPTIONS")
	r.Handle("/api/write/{path:.*}", WithCORS(writeHandler(logger, fb))).Methods("POST", "OPTIONS")
	r.Handle("/api/query", WithCORS(queryHandler(logger, fb))).Methods("GET", "OPTIONS")
	r.Handle("/api/paths", WithCORS(pathsHandler(fb))).Methods("GET", "OPTIONS")
	r.Handle("/api/prompt", WithCORS(http.HandlerFunc(promptHandler()))).Methods("GET", "OPTIONS")

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
