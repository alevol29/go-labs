package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"example.com/pz12-swagger/internal/core"
)

var ErrNotFound = errors.New("note not found")

type NoteRepo interface {
	Create(ctx context.Context, n core.Note) (core.Note, error)
	List(ctx context.Context, q string, page, limit int) ([]core.Note, int, error)
	Get(ctx context.Context, id int64) (core.Note, error)
	Update(ctx context.Context, id int64, title, content *string) (core.Note, error)
	Delete(ctx context.Context, id int64) error
}

type NoteService struct {
	repo NoteRepo
}

func NewNoteService(repo NoteRepo) *NoteService { return &NoteService{repo: repo} }

func (s *NoteService) Create(ctx context.Context, in core.NoteCreate) (core.Note, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return core.Note{}, errors.New("title is required")
	}
	now := time.Now().UTC()
	return s.repo.Create(ctx, core.Note{
		Title:     title,
		Content:   in.Content,
		CreatedAt: now,
		UpdatedAt: &now,
	})
}

func (s *NoteService) List(ctx context.Context, q string, page, limit int) ([]core.Note, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.List(ctx, strings.TrimSpace(q), page, limit)
}

func (s *NoteService) Get(ctx context.Context, id int64) (core.Note, error) {
	if id <= 0 {
		return core.Note{}, ErrNotFound
	}
	return s.repo.Get(ctx, id)
}

func (s *NoteService) Update(ctx context.Context, id int64, in core.NoteUpdate) (core.Note, error) {
	if in.Title != nil {
		t := strings.TrimSpace(*in.Title)
		if t == "" {
			return core.Note{}, errors.New("title must not be empty")
		}
		in.Title = &t
	}
	return s.repo.Update(ctx, id, in.Title, in.Content)
}

func (s *NoteService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
