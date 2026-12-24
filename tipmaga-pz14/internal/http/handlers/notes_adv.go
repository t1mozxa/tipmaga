package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

// advRoutes — маршруты оптимизированных операций (ПЗ14)
func (h *NotesHandler) advRoutes(r chi.Router) {
	r.Get("/keyset", h.listKeyset)
	r.Get("/batch", h.batch)
	r.Get("/nplus1", h.nplus1)
	r.Get("/search", h.search)
}

// ListKeyset godoc
// @Summary      Список заметок (keyset-пагинация)
// @Description  Курсорная пагинация: after_created + after_id вместо OFFSET
// @Tags         notes
// @Produce      json
// @Param        limit          query  int     false  "Размер страницы"
// @Param        after_created  query  string  false  "Курсор: created_at последнего элемента (RFC3339)"
// @Param        after_id       query  int     false  "Курсор: id последнего элемента"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Router       /notes/keyset [get]
func (h *NotesHandler) listKeyset(w http.ResponseWriter, r *http.Request) {
	limit := intQuery(r, "limit", 20)
	var (
		afterCreated time.Time
		afterID      int64
	)
	if ac := r.URL.Query().Get("after_created"); ac != "" {
		t, err := time.Parse(time.RFC3339Nano, ac)
		if err != nil {
			writeErr(w, 400, "bad after_created")
			return
		}
		afterCreated = t
		afterID = int64Query(r, "after_id", 0)
	}
	start := time.Now()
	items, err := h.svc.ListKeyset(limit, afterCreated, afterID)
	if err != nil {
		h.fail(w, err)
		return
	}
	resp := map[string]any{
		"elapsedMs": time.Since(start).Milliseconds(),
		"count":     len(items),
		"items":     items,
	}
	if len(items) > 0 {
		last := items[len(items)-1]
		resp["next_created"] = last.CreatedAt.UTC().Format(time.RFC3339Nano)
		resp["next_id"] = last.ID
	}
	writeJSON(w, 200, resp)
}

// Batch godoc
// @Summary      Получить заметки пачкой по id
// @Description  Один SQL-запрос WHERE id = ANY($1) вместо N одиночных (устранение N+1)
// @Tags         notes
// @Produce      json
// @Param        ids  query  string  true  "Список id через запятую"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Router       /notes/batch [get]
func (h *NotesHandler) batch(w http.ResponseWriter, r *http.Request) {
	ids := parseIDs(r)
	if len(ids) == 0 {
		writeErr(w, 400, "ids required")
		return
	}
	start := time.Now()
	items, err := h.svc.Batch(ids)
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{
		"elapsedMs": time.Since(start).Milliseconds(),
		"queries":   1,
		"count":     len(items),
		"items":     items,
	})
}

// Nplus1 godoc
// @Summary      Демонстрация антипаттерна N+1
// @Description  N отдельных запросов по одному id (для сравнения с /batch)
// @Tags         notes
// @Produce      json
// @Param        ids  query  string  true  "Список id через запятую"
// @Success      200  {object}  map[string]interface{}
// @Router       /notes/nplus1 [get]
func (h *NotesHandler) nplus1(w http.ResponseWriter, r *http.Request) {
	ids := parseIDs(r)
	if len(ids) == 0 {
		writeErr(w, 400, "ids required")
		return
	}
	start := time.Now()
	found := 0
	for _, id := range ids {
		if _, err := h.svc.Get(id); err == nil {
			found++
		}
	}
	writeJSON(w, 200, map[string]any{
		"elapsedMs": time.Since(start).Milliseconds(),
		"queries":   len(ids),
		"count":     found,
	})
}

// Search godoc
// @Summary      Полнотекстовый поиск по заголовку
// @Description  Поиск через GIN-индекс: to_tsvector('simple', title) @@ plainto_tsquery(...)
// @Tags         notes
// @Produce      json
// @Param        q      query  string  true  "Поисковый запрос"
// @Param        limit  query  int     false "Размер выдачи"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Router       /notes/search [get]
func (h *NotesHandler) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	limit := intQuery(r, "limit", 20)
	start := time.Now()
	items, err := h.svc.Search(q, limit)
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{
		"elapsedMs": time.Since(start).Milliseconds(),
		"count":     len(items),
		"items":     items,
	})
}

// helpers
func parseIDs(r *http.Request) []int64 {
	parts := strings.Split(r.URL.Query().Get("ids"), ",")
	ids := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if v, err := strconv.ParseInt(p, 10, 64); err == nil {
			ids = append(ids, v)
		}
	}
	return ids
}

func intQuery(r *http.Request, key string, def int) int {
	if v, err := strconv.Atoi(r.URL.Query().Get(key)); err == nil && v > 0 {
		return v
	}
	return def
}

func int64Query(r *http.Request, key string, def int64) int64 {
	if v, err := strconv.ParseInt(r.URL.Query().Get(key), 10, 64); err == nil && v >= 0 {
		return v
	}
	return def
}
