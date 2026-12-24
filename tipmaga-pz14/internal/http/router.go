package httpx

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"

	"tipmaga-pz14/internal/http/handlers"
)

func NewRouter(h *handlers.NotesHandler, db *sql.DB) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// метрики пула соединений (ПЗ14)
	r.Get("/debug/poolstats", poolStats(db))

	// Swagger UI (из ПЗ12)
	r.Get("/docs", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/docs/index.html", http.StatusMovedPermanently)
	})
	r.Get("/docs/*", httpSwagger.WrapHandler)

	r.Mount("/api/v1/notes", h.Routes())
	return r
}

func poolStats(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if db == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"pool not enabled (in-memory repo)"}`))
			return
		}
		s := db.Stats()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"maxOpenConnections": s.MaxOpenConnections,
			"openConnections":    s.OpenConnections,
			"inUse":              s.InUse,
			"idle":               s.Idle,
			"waitCount":          s.WaitCount,
			"waitDurationMs":     s.WaitDuration.Milliseconds(),
		})
	}
}
