package core

import (
	"errors"
	"time"
)

// ErrNotFound — ресурс не найден (единая ошибка для всех слоёв).
var ErrNotFound = errors.New("note not found")

// Note — доменная модель заметки.
type Note struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}
