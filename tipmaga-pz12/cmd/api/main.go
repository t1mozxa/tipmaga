// Package main Notes API server.
//
// @title           Notes API
// @version         1.0
// @description     Учебный REST API для заметок (CRUD) с автогенерацией Swagger.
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
	"log"
	"net/http"

	_ "tipmaga-pz12/docs" // сгенерированная спецификация (swag init)

	"tipmaga-pz12/internal/core/service"
	httpx "tipmaga-pz12/internal/http"
	"tipmaga-pz12/internal/http/handlers"
	"tipmaga-pz12/internal/repo"
)

func main() {
	// Слоистая архитектура: repository → service → handler
	noteRepo := repo.NewNoteRepoMem()
	noteService := service.NewNoteService(noteRepo)
	noteHandler := handlers.NewNotesHandler(noteService)

	r := httpx.NewRouter(noteHandler)

	log.Println("Server started at :8080")
	log.Println("Swagger UI: http://localhost:8080/docs/index.html")
	log.Fatal(http.ListenAndServe(":8080", r))
}
