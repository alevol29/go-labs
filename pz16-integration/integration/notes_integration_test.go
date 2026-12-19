package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"example.com/pz16-integration/internal/db"
	"example.com/pz16-integration/internal/httpapi"
	"example.com/pz16-integration/internal/models"
	"example.com/pz16-integration/internal/repo"
	"example.com/pz16-integration/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func newServer(t *testing.T) (*httptest.Server, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN not set (use `make up` and `make test`)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.MustApplyMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE notes RESTART IDENTITY`); err != nil {
		t.Fatal(err)
	}
	svc := &service.Service{Notes: repo.NewNoteRepo(pool)}
	srv := httptest.NewServer(httpapi.NewRouter(svc))
	t.Cleanup(func() {
		srv.Close()
		pool.Close()
	})
	return srv, pool
}

func doJSON(t *testing.T, method, url string, body any) (*http.Response, []byte) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, rdr)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, b
}

func TestCreateAndGetNote(t *testing.T) {
	srv, pool := newServer(t)

	resp, body := doJSON(t, http.MethodPost, srv.URL+"/notes",
		map[string]string{"title": "Hello", "content": "World"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status %d != 201, body=%s", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); ct == "" {
		t.Fatal("Content-Type header is empty")
	}
	var created models.Note
	if err := json.Unmarshal(body, &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 || created.Title != "Hello" {
		t.Fatalf("unexpected created note: %+v", created)
	}

	resp2, body2 := doJSON(t, http.MethodGet, fmt.Sprintf("%s/notes/%d", srv.URL, created.ID), nil)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status %d != 200", resp2.StatusCode)
	}
	var got models.Note
	if err := json.Unmarshal(body2, &got); err != nil {
		t.Fatal(err)
	}
	if got.Title != "Hello" || got.Content != "World" {
		t.Fatalf("unexpected note: %+v", got)
	}

	var count int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM notes`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("want 1 row in DB, got %d", count)
	}
}

func TestNotFound(t *testing.T) {
	srv, _ := newServer(t)
	resp, _ := doJSON(t, http.MethodGet, srv.URL+"/notes/9999", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d != 404", resp.StatusCode)
	}
}

func TestCreateValidation(t *testing.T) {
	srv, _ := newServer(t)
	resp, _ := doJSON(t, http.MethodPost, srv.URL+"/notes", map[string]string{"title": "   "})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d != 400", resp.StatusCode)
	}
}

func TestUpdateAndDelete(t *testing.T) {
	srv, _ := newServer(t)
	_, body := doJSON(t, http.MethodPost, srv.URL+"/notes", map[string]string{"title": "Old", "content": "C"})
	var created models.Note
	_ = json.Unmarshal(body, &created)

	resp, body := doJSON(t, http.MethodPut, fmt.Sprintf("%s/notes/%d", srv.URL, created.ID),
		map[string]string{"title": "New", "content": "Updated"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d != 200", resp.StatusCode)
	}
	var updated models.Note
	_ = json.Unmarshal(body, &updated)
	if updated.Title != "New" || updated.Content != "Updated" {
		t.Fatalf("unexpected updated note: %+v", updated)
	}

	resp, _ = doJSON(t, http.MethodDelete, fmt.Sprintf("%s/notes/%d", srv.URL, created.ID), nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status %d != 204", resp.StatusCode)
	}
	resp, _ = doJSON(t, http.MethodGet, fmt.Sprintf("%s/notes/%d", srv.URL, created.ID), nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("after delete status %d != 404", resp.StatusCode)
	}
}

func TestListPagination(t *testing.T) {
	srv, _ := newServer(t)
	for i := 0; i < 5; i++ {
		doJSON(t, http.MethodPost, srv.URL+"/notes",
			map[string]string{"title": fmt.Sprintf("Note %d", i), "content": "x"})
	}
	resp, body := doJSON(t, http.MethodGet, srv.URL+"/notes?limit=2&offset=2", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d != 200", resp.StatusCode)
	}
	var items []models.Note
	_ = json.Unmarshal(body, &items)
	if len(items) != 2 || items[0].Title != "Note 2" || items[1].Title != "Note 3" {
		t.Fatalf("unexpected items: %+v", items)
	}
}

var _ = sql.ErrNoRows
