package core

// NoteCreate — DTO для создания заметки.
type NoteCreate struct {
	Title   string `json:"title" example:"Новая заметка"`
	Content string `json:"content" example:"Текст заметки"`
}

// NoteUpdate — DTO для частичного обновления заметки.
type NoteUpdate struct {
	Title   *string `json:"title,omitempty" example:"Обновлённый заголовок"`
	Content *string `json:"content,omitempty" example:"Новый текст"`
}
