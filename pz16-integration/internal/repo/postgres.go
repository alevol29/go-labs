package repo

import (
	"context"
	"errors"

	"example.com/pz16-integration/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type NoteRepo struct {
	DB *pgxpool.Pool
}

func NewNoteRepo(db *pgxpool.Pool) *NoteRepo { return &NoteRepo{DB: db} }

func (r *NoteRepo) Create(ctx context.Context, n *models.Note) error {
	return r.DB.QueryRow(ctx,
		`INSERT INTO notes (title, content) VALUES ($1, $2)
		 RETURNING id, created_at, updated_at`,
		n.Title, n.Content,
	).Scan(&n.ID, &n.CreatedAt, &n.UpdatedAt)
}

func (r *NoteRepo) Get(ctx context.Context, id int64) (models.Note, error) {
	var n models.Note
	err := r.DB.QueryRow(ctx,
		`SELECT id, title, content, created_at, updated_at FROM notes WHERE id = $1`, id,
	).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Note{}, ErrNotFound
	}
	return n, err
}

func (r *NoteRepo) List(ctx context.Context, limit, offset int) ([]models.Note, error) {
	rows, err := r.DB.Query(ctx,
		`SELECT id, title, content, created_at, updated_at FROM notes
		 ORDER BY id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Note, 0)
	for rows.Next() {
		var n models.Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *NoteRepo) Update(ctx context.Context, id int64, title, content string) (models.Note, error) {
	var n models.Note
	err := r.DB.QueryRow(ctx,
		`UPDATE notes SET title = $2, content = $3 WHERE id = $1
		 RETURNING id, title, content, created_at, updated_at`,
		id, title, content,
	).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Note{}, ErrNotFound
	}
	return n, err
}

func (r *NoteRepo) Delete(ctx context.Context, id int64) error {
	tag, err := r.DB.Exec(ctx, `DELETE FROM notes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
