// Package main Notes API server.
//
// @title           Notes API
// @version         1.1
// @description     REST API заметок (CRUD) + оптимизации PostgreSQL (ПЗ14): пул, keyset, батчинг, поиск.
// @contact.name    Backend Course
// @contact.email   example@university.ru
// @BasePath        /api/v1
//
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Введите токен в формате: Bearer <token>
package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	_ "tipmaga-pz14/docs"

	"tipmaga-pz14/internal/core/service"
	"tipmaga-pz14/internal/db"
	httpx "tipmaga-pz14/internal/http"
	"tipmaga-pz14/internal/http/handlers"
	"tipmaga-pz14/internal/repo"
)

func main() {
	_ = godotenv.Load()

	var (
		noteRepo service.NoteRepository
		pool     *sql.DB
	)

	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		p, err := db.Open(dsn,
			getenvInt("MAX_OPEN_CONNS", 20),
			getenvInt("MAX_IDLE_CONNS", 10),
			getenvDur("CONN_MAX_LIFETIME", 30*time.Minute),
			getenvDur("CONN_MAX_IDLE_TIME", 5*time.Minute))
		if err != nil {
			log.Fatal("db open:", err)
		}
		pool = p
		noteRepo = repo.NewNoteRepoPG(pool)
		log.Println("repo: postgres")
	} else {
		noteRepo = repo.NewNoteRepoMem()
		log.Println("repo: in-memory")
	}

	noteService := service.NewNoteService(noteRepo)
	noteHandler := handlers.NewNotesHandler(noteService)
	r := httpx.NewRouter(noteHandler, pool)

	addr := getenv("APP_ADDR", ":8080")
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getenvInt(k string, def int) int {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	var n int
	if _, err := fmt.Sscanf(v, "%d", &n); err != nil || n <= 0 {
		return def
	}
	return n
}

func getenvDur(k string, def time.Duration) time.Duration {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}
