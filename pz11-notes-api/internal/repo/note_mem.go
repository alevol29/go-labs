package repo

import (
	"context"
	"sort"
	"sync"
	"time"

	"example.com/notes-api/internal/core"
	"example.com/notes-api/internal/core/service"
)

type NoteRepoMem struct {
	mu    sync.RWMutex
	notes map[int64]*core.Note
	next  int64
}

func NewNoteRepoMem() *NoteRepoMem {
	return &NoteRepoMem{notes: make(map[int64]*core.Note)}
}

func (r *NoteRepoMem) Create(_ context.Context, n core.Note) (core.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	n.ID = r.next
	cp := n
	r.notes[n.ID] = &cp
	return n, nil
}

func (r *NoteRepoMem) List(_ context.Context) ([]core.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]core.Note, 0, len(r.notes))
	for _, n := range r.notes {
		out = append(out, *n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *NoteRepoMem) Get(_ context.Context, id int64) (core.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.notes[id]
	if !ok {
		return core.Note{}, service.ErrNotFound
	}
	return *n, nil
}

func (r *NoteRepoMem) Update(_ context.Context, id int64, title, content *string) (core.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.notes[id]
	if !ok {
		return core.Note{}, service.ErrNotFound
	}
	if title != nil {
		n.Title = *title
	}
	if content != nil {
		n.Content = *content
	}
	now := time.Now().UTC()
	n.UpdatedAt = &now
	return *n, nil
}

func (r *NoteRepoMem) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notes[id]; !ok {
		return service.ErrNotFound
	}
	delete(r.notes, id)
	return nil
}
