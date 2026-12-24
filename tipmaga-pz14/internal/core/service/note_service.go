package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"tipmaga-pz14/internal/core"
)

// ErrValidation — ошибка валидации входных данных.
var ErrValidation = errors.New("validation error")

// NoteRepository — контракт репозитория.
type NoteRepository interface {
	Create(n core.Note) (core.Note, error)
	GetAll() ([]core.Note, error)
	GetByID(id int64) (core.Note, error)
	Update(id int64, title, content *string) (core.Note, error)
	Delete(id int64) error

	ListOffset(limit, offset int) ([]core.Note, error)
	ListKeyset(limit int, afterCreated time.Time, afterID int64) ([]core.Note, error)
	Batch(ids []int64) ([]core.Note, error)
	Search(q string, limit int) ([]core.Note, error)
}

type NoteService struct {
	repo NoteRepository
}

func NewNoteService(r NoteRepository) *NoteService {
	return &NoteService{repo: r}
}

func (s *NoteService) Create(title, content string) (core.Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return core.Note{}, fmt.Errorf("%w: title is required", ErrValidation)
	}
	if len([]rune(title)) > 200 {
		return core.Note{}, fmt.Errorf("%w: title must be <= 200 chars", ErrValidation)
	}
	return s.repo.Create(core.Note{Title: title, Content: strings.TrimSpace(content)})
}

func (s *NoteService) List() ([]core.Note, error) {
	return s.repo.GetAll()
}

func (s *NoteService) Get(id int64) (core.Note, error) {
	return s.repo.GetByID(id)
}

func (s *NoteService) Update(id int64, title, content *string) (core.Note, error) {
	if title == nil && content == nil {
		return core.Note{}, fmt.Errorf("%w: nothing to update", ErrValidation)
	}
	if title != nil {
		t := strings.TrimSpace(*title)
		if t == "" {
			return core.Note{}, fmt.Errorf("%w: title cannot be empty", ErrValidation)
		}
		if len([]rune(t)) > 200 {
			return core.Note{}, fmt.Errorf("%w: title must be <= 200 chars", ErrValidation)
		}
		title = &t
	}
	if content != nil {
		c := strings.TrimSpace(*content)
		content = &c
	}
	return s.repo.Update(id, title, content)
}

func (s *NoteService) Delete(id int64) error {
	return s.repo.Delete(id)
}

// ---- ПЗ14: оптимизированные операции ----

func (s *NoteService) ListOffset(limit, offset int) ([]core.Note, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.ListOffset(limit, offset)
}

func (s *NoteService) ListKeyset(limit int, afterCreated time.Time, afterID int64) ([]core.Note, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	return s.repo.ListKeyset(limit, afterCreated, afterID)
}

func (s *NoteService) Batch(ids []int64) ([]core.Note, error) {
	if len(ids) == 0 {
		return nil, fmt.Errorf("%w: ids required", ErrValidation)
	}
	return s.repo.Batch(ids)
}

func (s *NoteService) Search(q string, limit int) ([]core.Note, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, fmt.Errorf("%w: query is empty", ErrValidation)
	}
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	return s.repo.Search(q, limit)
}
