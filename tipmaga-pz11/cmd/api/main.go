package main

import (
	"log"
	"net/http"

	"tipmaga-pz11/internal/core/service"
	httpx "tipmaga-pz11/internal/http"
	"tipmaga-pz11/internal/http/handlers"
	"tipmaga-pz11/internal/repo"
)

func main() {
	// Слоистая архитектура: repository → service → handler
	noteRepo := repo.NewNoteRepoMem()
	noteService := service.NewNoteService(noteRepo)
	noteHandler := handlers.NewNotesHandler(noteService)

	r := httpx.NewRouter(noteHandler)

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
