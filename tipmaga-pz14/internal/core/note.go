package core

import (
	"errors"
	"time"
)

// ErrNotFound — ресурс не найден (единая ошибка для всех слоёв).
var ErrNotFound = errors.New("note not found")

// Note — доменная модель заметки.
type Note struct {
	ID        int64      `json:"id" example:"1"`
	Title     string     `json:"title" example:"Первая заметка"`
	Content   string     `json:"content" example:"Текст заметки"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}
