package service

import (
	"context"
	"strings"

	"example.com/pz16-integration/internal/models"
	"example.com/pz16-integration/internal/repo"
)

type Service struct {
	Notes *repo.NoteRepo
}

func (s *Service) Create(ctx context.Context, n *models.Note) error {
	n.Title = strings.TrimSpace(n.Title)
	if n.Title == "" {
		return ErrValidation
	}
	return s.Notes.Create(ctx, n)
}

func (s *Service) Get(ctx context.Context, id int64) (models.Note, error) {
	return s.Notes.Get(ctx, id)
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]models.Note, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.Notes.List(ctx, limit, offset)
}

func (s *Service) Update(ctx context.Context, id int64, title, content string) (models.Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return models.Note{}, ErrValidation
	}
	return s.Notes.Update(ctx, id, title, content)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.Notes.Delete(ctx, id)
}
