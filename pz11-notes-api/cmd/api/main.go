package main

import (
	"log"
	"net/http"
	"os"

	"example.com/notes-api/internal/core/service"
	httpx "example.com/notes-api/internal/http"
	"example.com/notes-api/internal/http/handlers"
	"example.com/notes-api/internal/repo"
)

func main() {
	repo := repo.NewNoteRepoMem()
	svc := service.NewNoteService(repo)
	h := handlers.NewHandler(svc)
	r := httpx.NewRouter(h)

	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Println("Server started at", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
