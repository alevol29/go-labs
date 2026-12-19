package notes

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("note not found")

type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

func (r *Repo) Create(ctx context.Context, title, content string) (Note, error) {
	var n Note
	err := r.pool.QueryRow(ctx, `
		INSERT INTO notes (title, content)
		VALUES ($1, $2)
		RETURNING id, title, content, created_at`,
		title, content,
	).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt)
	return n, err
}

func (r *Repo) Get(ctx context.Context, id int64) (Note, error) {
	var n Note
	err := r.pool.QueryRow(ctx, `
		SELECT id, title, content, created_at FROM notes WHERE id = $1`, id,
	).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	return n, err
}

func (r *Repo) ListOffset(ctx context.Context, offset, limit int) ([]Note, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, title, content, created_at
		FROM notes
		ORDER BY created_at DESC, id DESC
		OFFSET $1 LIMIT $2`, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNotes(rows)
}

func (r *Repo) ListKeyset(ctx context.Context, afterTime *time.Time, afterID int64, limit int) ([]Note, error) {
	var rows pgx.Rows
	var err error
	if afterTime == nil {
		rows, err = r.pool.Query(ctx, `
			SELECT id, title, content, created_at
			FROM notes
			ORDER BY created_at DESC, id DESC
			LIMIT $1`, limit)
	} else {
		rows, err = r.pool.Query(ctx, `
			SELECT id, title, content, created_at
			FROM notes
			WHERE (created_at, id) < ($1, $2)
			ORDER BY created_at DESC, id DESC
			LIMIT $3`, *afterTime, afterID, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNotes(rows)
}

func (r *Repo) ByIDs(ctx context.Context, ids []int64) ([]Note, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, title, content, created_at
		FROM notes
		WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNotes(rows)
}

func (r *Repo) Search(ctx context.Context, query string, limit int) ([]Note, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, title, content, created_at
		FROM notes
		WHERE to_tsvector('simple', title) @@ plainto_tsquery('simple', $1)
		ORDER BY created_at DESC, id DESC
		LIMIT $2`, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNotes(rows)
}

func (r *Repo) CreateManyTx(ctx context.Context, titles []string) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	batch := &pgx.Batch{}
	for _, title := range titles {
		batch.Queue(`INSERT INTO notes (title, content) VALUES ($1, $2)`, title, "seed content")
	}
	br := tx.SendBatch(ctx, batch)
	for range titles {
		if _, err := br.Exec(); err != nil {
			_ = br.Close()
			return 0, err
		}
	}
	if err := br.Close(); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(titles), nil
}

func scanNotes(rows pgx.Rows) ([]Note, error) {
	out := make([]Note, 0)
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
