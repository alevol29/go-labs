package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"example.com/pz16-integration/internal/db"
	"example.com/pz16-integration/internal/httpapi"
	"example.com/pz16-integration/internal/repo"
	"example.com/pz16-integration/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://test:test@localhost:54321/notes_test?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := pgxpool.New(ctx, dsn)
	cancel()
	if err != nil {
		log.Fatal("db connect: ", err)
	}
	defer pool.Close()

	mctx, mcancel := context.WithTimeout(context.Background(), 10*time.Second)
	err = db.MustApplyMigrations(mctx, pool)
	mcancel()
	if err != nil {
		log.Fatal("migrate: ", err)
	}

	svc := &service.Service{Notes: repo.NewNoteRepo(pool)}
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, httpapi.NewRouter(svc)))
}
