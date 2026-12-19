package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"example.com/pz8-mongo/internal/db"
	"example.com/pz8-mongo/internal/notes"
	"github.com/go-chi/chi/v5"
)

func main() {
	uri := getenv("MONGO_URI", "mongodb://localhost:27017")
	dbName := getenv("MONGO_DB", "pz8")
	addr := getenv("HTTP_ADDR", ":8080")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	deps, err := db.ConnectMongo(ctx, uri, dbName)
	cancel()
	if err != nil {
		log.Fatal("mongo connect: ", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = deps.Client.Disconnect(ctx)
	}()

	repo, err := notes.NewRepo(deps.Database)
	if err != nil {
		log.Fatal("notes repo: ", err)
	}
	h := notes.NewHandler(repo)

	r := chi.NewRouter()
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	r.Mount("/api/v1/notes", h.Routes())

	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
