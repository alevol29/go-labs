package notes

import (
	"context"
	"os"
	"testing"
	"time"

	"example.com/pz8-mongo/internal/db"
)

func TestCreateAndGet(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("MONGO_URI not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	deps, err := db.ConnectMongo(ctx, uri, "pz8_test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = deps.Database.Drop(context.Background())
		_ = deps.Client.Disconnect(context.Background())
	})
	r, err := NewRepo(deps.Database)
	if err != nil {
		t.Fatal(err)
	}
	created, err := r.Create(ctx, "T1", "C1")
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.ByID(ctx, created.ID.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "T1" {
		t.Fatalf("want T1 got %s", got.Title)
	}
}
