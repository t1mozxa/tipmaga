package main

import (
	"log"
	"net/http"

	"tipmaga-pz6/internal/db"
	"tipmaga-pz6/internal/httpapi"
	"tipmaga-pz6/internal/models"

	"github.com/joho/godotenv"
)

func main() {
	// Загружаем .env
	_ = godotenv.Load()

	d := db.Connect()

	// Автоматически создаёт/обновляет таблицы
	if err := d.AutoMigrate(&models.User{}, &models.Note{}, &models.Tag{}); err != nil {
		log.Fatal("migrate:", err)
	}
	log.Println("Tables migrated successfully")

	r := httpapi.BuildRouter(d)

	addr := ":8080"
	log.Printf("Listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
