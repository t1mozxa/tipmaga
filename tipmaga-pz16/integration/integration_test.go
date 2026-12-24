package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tipmaga-pz16/internal/db"
	"tipmaga-pz16/internal/httpapi"
	"tipmaga-pz16/internal/models"
	"tipmaga-pz16/internal/repo"
	"tipmaga-pz16/internal/service"
)

// newServer поднимает тестовый HTTP-сервер поверх РЕАЛЬНОЙ БД.
// Перед каждым тестом таблица очищается → тесты не зависят от порядка.
func newServer(t *testing.T) (*httptest.Server, repo.NoteRepo) {
	t.Helper()
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN not set: выполни `docker compose up -d` и задай DB_DSN")
	}
	dbx, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	db.MustApplyMigrations(dbx)
	require.NoError(t, db.TruncateNotes(dbx))
	t.Cleanup(func() { dbx.Close() })

	r := chi.NewRouter()
	noteRepo := repo.NoteRepo{DB: dbx}
	svc := service.Service{Notes: noteRepo}
	httpapi.Router{Svc: svc}.Register(r)

	return httptest.NewServer(r), noteRepo
}

func postJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	require.NoError(t, err)
	return resp
}

func doRequest(t *testing.T, method, url string, body any) *http.Response {
	t.Helper()
	var rdr *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, url, rdr)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

// TestCreateNote — POST /notes → 201 + запись реально в БД
func TestCreateNote(t *testing.T) {
	srv, noteRepo := newServer(t)
	defer srv.Close()

	resp := postJSON(t, srv.URL+"/notes", map[string]string{"title": "Hello", "content": "World"})
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	t.Logf("POST /notes -> %d", resp.StatusCode) // ← вставлено

	assert.Equal(t, "application/json; charset=utf-8", resp.Header.Get("Content-Type"))

	var created models.Note
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	assert.Greater(t, created.ID, int64(0))
	assert.Equal(t, "Hello", created.Title)

	// Эффект в БД: запись реально вставлена
	fromDB, err := noteRepo.Get(context.Background(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, "Hello", fromDB.Title)
	assert.Equal(t, "World", fromDB.Content)
	t.Logf("POST /notes -> %d, id=%d (вставлено в БД)", resp.StatusCode, fromDB.ID)
}

// TestCreateNote_Validation — пустой/пробельный title → 400
func TestCreateNote_Validation(t *testing.T) {
	srv, _ := newServer(t)
	defer srv.Close()

	resp := postJSON(t, srv.URL+"/notes", map[string]string{"title": "", "content": "x"})
	defer resp.Body.Close()
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	t.Logf("POST /notes (пустой title) -> %d", resp.StatusCode) // ← вставлено

	resp2 := postJSON(t, srv.URL+"/notes", map[string]string{"title": "   ", "content": "x"})
	defer resp2.Body.Close()
	require.Equal(t, http.StatusBadRequest, resp2.StatusCode)
	t.Logf("POST /notes (пробелы в title) -> %d", resp2.StatusCode) // ← вставлено
}

// TestGetNote_And_NotFound — GET /notes/{id}: 200 / 404 / 400
func TestGetNote_And_NotFound(t *testing.T) {
	srv, noteRepo := newServer(t)
	defer srv.Close()

	seed := models.Note{Title: "Seed", Content: "Body"}
	require.NoError(t, noteRepo.Create(context.Background(), &seed))

	// 200 — существующая
	resp, err := http.Get(fmt.Sprintf("%s/notes/%d", srv.URL, seed.ID))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	t.Logf("GET /notes/%d -> %d", seed.ID, resp.StatusCode) // ← вставлено
	var got models.Note
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&got))
	assert.Equal(t, seed.ID, got.ID)
	assert.Equal(t, "Seed", got.Title)

	// 404 — несуществующая
	resp404, err := http.Get(srv.URL + "/notes/999999")
	require.NoError(t, err)
	defer resp404.Body.Close()
	require.Equal(t, http.StatusNotFound, resp404.StatusCode)
	t.Logf("GET /notes/999999 -> %d", resp404.StatusCode) // ← вставлено

	// 400 — некорректный id
	resp400, err := http.Get(srv.URL + "/notes/abc")
	require.NoError(t, err)
	defer resp400.Body.Close()
	require.Equal(t, http.StatusBadRequest, resp400.StatusCode)
	t.Logf("GET /notes/abc -> %d", resp400.StatusCode) // ← вставлено
}

// TestUpdateNote — PATCH /notes/{id} → 200 + триггер updated_at
func TestUpdateNote(t *testing.T) {
	srv, noteRepo := newServer(t)
	defer srv.Close()

	seed := models.Note{Title: "Before", Content: "Old"}
	require.NoError(t, noteRepo.Create(context.Background(), &seed))

	resp := doRequest(t, http.MethodPatch,
		fmt.Sprintf("%s/notes/%d", srv.URL, seed.ID),
		map[string]string{"title": "After", "content": "New"})
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	t.Logf("PATCH /notes/%d -> %d", seed.ID, resp.StatusCode) // ← вставлено

	var updated models.Note
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&updated))
	assert.Equal(t, "After", updated.Title)
	assert.Equal(t, "New", updated.Content)

	// Эффект в БД + триггер updated_at
	fromDB, err := noteRepo.Get(context.Background(), seed.ID)
	require.NoError(t, err)
	assert.Equal(t, "After", fromDB.Title)
	assert.False(t, fromDB.UpdatedAt.Before(fromDB.CreatedAt))
	t.Logf("PATCH /notes/%d -> %d, updated_at=%s (триггер сработал)",
		seed.ID, resp.StatusCode, fromDB.UpdatedAt.Format(time.RFC3339))
}

// TestDeleteNote — DELETE /notes/{id} → 204, повторный → 404
func TestDeleteNote(t *testing.T) {
	srv, noteRepo := newServer(t)
	defer srv.Close()

	seed := models.Note{Title: "ToDelete", Content: "x"}
	require.NoError(t, noteRepo.Create(context.Background(), &seed))

	resp := doRequest(t, http.MethodDelete, fmt.Sprintf("%s/notes/%d", srv.URL, seed.ID), nil)
	defer resp.Body.Close()
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	t.Logf("DELETE /notes/%d -> %d", seed.ID, resp.StatusCode) // ← вставлено

	// Эффект в БД: записи больше нет
	_, err := noteRepo.Get(context.Background(), seed.ID)
	assert.ErrorIs(t, err, repo.ErrNotFound)

	// Повторный DELETE → 404
	resp2 := doRequest(t, http.MethodDelete, fmt.Sprintf("%s/notes/%d", srv.URL, seed.ID), nil)
	defer resp2.Body.Close()
	require.Equal(t, http.StatusNotFound, resp2.StatusCode)
	t.Logf("DELETE /notes/%d (повторно) -> %d", seed.ID, resp2.StatusCode) // ← вставлено
}

// TestListNotes — GET /notes → 200, 3 записи
func TestListNotes(t *testing.T) {
	srv, noteRepo := newServer(t)
	defer srv.Close()

	for i := 0; i < 3; i++ {
		n := models.Note{Title: fmt.Sprintf("T%d", i), Content: "c"}
		require.NoError(t, noteRepo.Create(context.Background(), &n))
	}

	resp, err := http.Get(srv.URL + "/notes")
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var items []models.Note
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&items))
	assert.Len(t, items, 3)
	t.Logf("GET /notes -> %d (записей: %d)", resp.StatusCode, len(items)) // ← вставлено
}
