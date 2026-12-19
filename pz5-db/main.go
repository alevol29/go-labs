package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {

	_ = godotenv.Load()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {

		dsn = "postgres://postgres:postgres@localhost:5432/todo?sslmode=disable"
	}

	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("openDB error: %v", err)
	}
	defer db.Close()

	repo := NewRepo(db)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := repo.CreateMany(ctx, []string{"Сделать ПЗ №5", "Купить кофе", "Проверить отчёты"}); err != nil {
		log.Printf("CreateMany warning: %v", err)
	}
	id, err := repo.CreateTask(ctx, "Ещё одна задача")
	if err != nil {
		log.Fatalf("CreateTask error: %v", err)
	}
	log.Printf("Inserted task id=%d", id)

	tasks, err := repo.ListTasks(ctx)
	if err != nil {
		log.Fatalf("ListTasks error: %v", err)
	}
	fmt.Println("=== Tasks ===")
	for _, t := range tasks {
		fmt.Printf("#%d | %-24s | done=%-5v | %s\n",
			t.ID, t.Title, t.Done, t.CreatedAt.Format(time.RFC3339))
	}

	if found, err := repo.FindByID(ctx, id); err == nil {
		fmt.Printf("FindByID(%d): %s (done=%v)\n", id, found.Title, found.Done)
	}
	notDone, err := repo.ListDone(ctx, false)
	if err != nil {
		log.Fatalf("ListDone error: %v", err)
	}
	fmt.Printf("Not done tasks: %d\n", len(notDone))
}
