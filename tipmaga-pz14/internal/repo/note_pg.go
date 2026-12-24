package repo

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"tipmaga-pz14/internal/core"
)

type NoteRepoPG struct {
	db *sql.DB
}

func NewNoteRepoPG(db *sql.DB) *NoteRepoPG { return &NoteRepoPG{db: db} }

func (r *NoteRepoPG) Create(n core.Note) (core.Note, error) {
	now := time.Now()
	err := r.db.QueryRow(
		`INSERT INTO notes (title, content, created_at) VALUES ($1, $2, $3)
		 RETURNING id, created_at`, n.Title, n.Content, now,
	).Scan(&n.ID, &n.CreatedAt)
	n.UpdatedAt = nil
	return n, err
}

func (r *NoteRepoPG) GetAll() ([]core.Note, error) {
	rows, err := r.db.Query(`SELECT id, title, content, created_at, updated_at
		FROM notes ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNotes(rows)
}

func (r *NoteRepoPG) GetByID(id int64) (core.Note, error) {
	var n core.Note
	var upd sql.NullTime
	err := r.db.QueryRow(`SELECT id, title, content, created_at, updated_at
		FROM notes WHERE id = $1`, id,
	).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &upd)
	if errors.Is(err, sql.ErrNoRows) {
		return core.Note{}, core.ErrNotFound
	}
	if upd.Valid {
		n.UpdatedAt = &upd.Time
	}
	return n, err
}

func (r *NoteRepoPG) Update(id int64, title, content *string) (core.Note, error) {
	sets := []string{}
	args := []any{}
	i := 1
	if title != nil {
		sets = append(sets, fmt.Sprintf("title = $%d", i))
		args = append(args, *title)
		i++
	}
	if content != nil {
		sets = append(sets, fmt.Sprintf("content = $%d", i))
		args = append(args, *content)
		i++
	}
	sets = append(sets, fmt.Sprintf("updated_at = $%d", i))
	args = append(args, time.Now())
	i++
	args = append(args, id)

	q := fmt.Sprintf(`UPDATE notes SET %s WHERE id = $%d
		RETURNING id, title, content, created_at, updated_at`,
		strings.Join(sets, ", "), i)

	var n core.Note
	var upd sql.NullTime
	err := r.db.QueryRow(q, args...).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &upd)
	if errors.Is(err, sql.ErrNoRows) {
		return core.Note{}, core.ErrNotFound
	}
	if upd.Valid {
		n.UpdatedAt = &upd.Time
	}
	return n, err
}

func (r *NoteRepoPG) Delete(id int64) error {
	res, err := r.db.Exec(`DELETE FROM notes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return core.ErrNotFound
	}
	return nil
}

// ListOffset — «ДО»: пагинация через OFFSET/LIMIT
func (r *NoteRepoPG) ListOffset(limit, offset int) ([]core.Note, error) {
	rows, err := r.db.Query(`SELECT id, title, content, created_at, updated_at
		FROM notes ORDER BY created_at DESC, id DESC OFFSET $1 LIMIT $2`, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNotes(rows)
}

// ListKeyset — «ПОСЛЕ»: keyset-пагинация
func (r *NoteRepoPG) ListKeyset(limit int, afterCreated time.Time, afterID int64) ([]core.Note, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if afterCreated.IsZero() {
		rows, err = r.db.Query(`SELECT id, title, content, created_at, updated_at
			FROM notes ORDER BY created_at DESC, id DESC LIMIT $1`, limit)
	} else {
		rows, err = r.db.Query(`SELECT id, title, content, created_at, updated_at
			FROM notes WHERE (created_at, id) < ($1, $2)
			ORDER BY created_at DESC, id DESC LIMIT $3`, afterCreated, afterID, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNotes(rows)
}

// Batch — «ПОСЛЕ»: один запрос на множество id (устранение N+1)
func (r *NoteRepoPG) Batch(ids []int64) ([]core.Note, error) {
	rows, err := r.db.Query(`SELECT id, title, content, created_at, updated_at
		FROM notes WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNotes(rows)
}

// Search — полнотекстовый поиск через GIN-индекс
func (r *NoteRepoPG) Search(q string, limit int) ([]core.Note, error) {
	rows, err := r.db.Query(`SELECT id, title, content, created_at, updated_at
		FROM notes
		WHERE to_tsvector('simple', title) @@ plainto_tsquery('simple', $1)
		ORDER BY created_at DESC, id DESC LIMIT $2`, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNotes(rows)
}

func scanNotes(rows *sql.Rows) ([]core.Note, error) {
	out := make([]core.Note, 0)
	for rows.Next() {
		var n core.Note
		var upd sql.NullTime
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &upd); err != nil {
			return nil, err
		}
		if upd.Valid {
			n.UpdatedAt = &upd.Time
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
