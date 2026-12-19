package main

import (
	"log"
	"net/http"

	"example.com/pz9-auth/internal/http/handlers"
	"example.com/pz9-auth/internal/platform/config"
	"example.com/pz9-auth/internal/repo"
	"github.com/go-chi/chi/v5"
)

func main() {
	cfg := config.Load()
	if cfg.DBDSN == "" {
		cfg.DBDSN = "postgres://postgres:postgres@localhost:5432/pz9?sslmode=disable"
	}
	db, err := repo.Open(cfg.DBDSN)
	if err != nil {
		log.Fatal("db connect: ", err)
	}
	users := repo.NewUserRepo(db)
	if err := users.AutoMigrate(); err != nil {
		log.Fatal("migrate: ", err)
	}
	auth := &handlers.AuthHandler{Users: users, BcryptCost: cfg.BcryptCost}

	r := chi.NewRouter()
	r.Post("/auth/register", auth.Register)
	r.Post("/auth/login", auth.Login)

	log.Println("listening on", cfg.Addr)
	log.Fatal(http.ListenAndServe(cfg.Addr, r))
}
