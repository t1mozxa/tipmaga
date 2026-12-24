package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	_ "github.com/jackc/pgx/v5/stdlib"

	"tipmaga-pz16/internal/db"
	"tipmaga-pz16/internal/httpapi"
	"tipmaga-pz16/internal/repo"
	"tipmaga-pz16/internal/service"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://test:test@localhost:54321/notes_test?sslmode=disable"
	}
	dbx, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer dbx.Close()

	db.MustApplyMigrations(dbx)

	r := chi.NewRouter()
	svc := service.Service{Notes: repo.NoteRepo{DB: dbx}}
	httpapi.Router{Svc: svc}.Register(r)

	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
