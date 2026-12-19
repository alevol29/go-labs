package main

import (
	"log"
	"net/http"
	"os"

	_ "example.com/pz12-swagger/docs"
	"example.com/pz12-swagger/internal/core/service"
	httpx "example.com/pz12-swagger/internal/http"
	"example.com/pz12-swagger/internal/http/handlers"
	"example.com/pz12-swagger/internal/repo"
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
	log.Println("Server started at", addr, "docs: http://localhost"+addr+"/docs/index.html")
	log.Fatal(http.ListenAndServe(addr, r))
}
