package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"tipmaga-pz9/internal/http/handlers"
	"tipmaga-pz9/internal/platform/config"
	"tipmaga-pz9/internal/repo"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()
	if cfg.DB_DSN == "" {
		cfg.DB_DSN = "host=127.0.0.1 user=postgres password= dbname=pz9_auth port=5432 sslmode=disable"
	}

	db, err := repo.Open(cfg.DB_DSN)
	if err != nil {
		log.Fatal("db connect:", err)
	}

	users := repo.NewUserRepo(db)
	if err := users.AutoMigrate(); err != nil {
		log.Fatal("migrate:", err)
	}
	log.Println("Table 'users' migrated successfully")

	auth := &handlers.AuthHandler{Users: users, BcryptCost: cfg.BcryptCost}

	r := chi.NewRouter()
	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})
	r.Post("/auth/register", auth.Register)
	r.Post("/auth/login", auth.Login)

	log.Println("listening on", cfg.Addr)
	log.Fatal(http.ListenAndServe(cfg.Addr, r))
}
