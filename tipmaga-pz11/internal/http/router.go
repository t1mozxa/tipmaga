package httpx

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"tipmaga-pz11/internal/http/handlers"
)

func NewRouter(h *handlers.NotesHandler) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Mount("/api/v1/notes", h.Routes())
	return r
}
