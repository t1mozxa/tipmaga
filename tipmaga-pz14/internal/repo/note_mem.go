package repo

import (
	"sort"
	"strings"
	"sync"
	"time"

	"tipmaga-pz14/internal/core"
)

type NoteRepoMem struct {
	mu    sync.RWMutex
	notes map[int64]core.Note
	next  int64
}

func NewNoteRepoMem() *NoteRepoMem {
	return &NoteRepoMem{notes: make(map[int64]core.Note)}
}

func (r *NoteRepoMem) Create(n core.Note) (core.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	n.ID = r.next
	n.CreatedAt = time.Now()
	n.UpdatedAt = nil
	r.notes[n.ID] = n
	return n, nil
}

func (r *NoteRepoMem) GetAll() ([]core.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]core.Note, 0, len(r.notes))
	for _, n := range r.notes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *NoteRepoMem) GetByID(id int64) (core.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.notes[id]
	if !ok {
		return core.Note{}, core.ErrNotFound
	}
	return n, nil
}

func (r *NoteRepoMem) Update(id int64, title, content *string) (core.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.notes[id]
	if !ok {
		return core.Note{}, core.ErrNotFound
	}
	if title != nil {
		n.Title = *title
	}
	if content != nil {
		n.Content = *content
	}
	now := time.Now()
	n.UpdatedAt = &now
	r.notes[id] = n
	return n, nil
}

func (r *NoteRepoMem) Delete(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notes[id]; !ok {
		return core.ErrNotFound
	}
	delete(r.notes, id)
	return nil
}

// ---- ПЗ14: оптимизированные операции (in-memory fallback) ----

func (r *NoteRepoMem) ListOffset(limit, offset int) ([]core.Note, error) {
	all := r.sorted()
	if offset >= len(all) {
		return []core.Note{}, nil
	}
	end := offset + limit
	if end > len(all) {
		end = len(all)
	}
	return all[offset:end], nil
}

func (r *NoteRepoMem) ListKeyset(limit int, afterCreated time.Time, afterID int64) ([]core.Note, error) {
	out := make([]core.Note, 0, limit)
	for _, n := range r.sorted() {
		if !afterCreated.IsZero() {
			if n.CreatedAt.After(afterCreated) || (n.CreatedAt.Equal(afterCreated) && n.ID >= afterID) {
				continue
			}
		}
		out = append(out, n)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

func (r *NoteRepoMem) Batch(ids []int64) ([]core.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]core.Note, 0, len(ids))
	for _, id := range ids {
		if n, ok := r.notes[id]; ok {
			out = append(out, n)
		}
	}
	return out, nil
}

func (r *NoteRepoMem) Search(q string, limit int) ([]core.Note, error) {
	q = strings.ToLower(q)
	out := make([]core.Note, 0)
	for _, n := range r.sorted() {
		if strings.Contains(strings.ToLower(n.Title), q) {
			out = append(out, n)
			if len(out) == limit {
				break
			}
		}
	}
	return out, nil
}

func (r *NoteRepoMem) sorted() []core.Note {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]core.Note, 0, len(r.notes))
	for _, n := range r.notes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID > out[j].ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}
