package repo

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"example.com/pz12-swagger/internal/core"
	"example.com/pz12-swagger/internal/core/service"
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

func (r *NoteRepoMem) List(_ context.Context, q string, page, limit int) ([]core.Note, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	all := make([]core.Note, 0, len(r.notes))
	for _, n := range r.notes {
		if q == "" || strings.Contains(strings.ToLower(n.Title), strings.ToLower(q)) {
			all = append(all, *n)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	total := len(all)
	start := (page - 1) * limit
	if start >= total {
		return []core.Note{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}
	return all[start:end], total, nil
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
