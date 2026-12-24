CREATE TABLE IF NOT EXISTS notes (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

-- индекс для сортировки и keyset-пагинации
CREATE INDEX IF NOT EXISTS idx_notes_created_id
    ON notes (created_at DESC, id DESC);

-- покрывающий индекс (INCLUDE): список не лезет в таблицу
CREATE INDEX IF NOT EXISTS idx_notes_created_id_cover
    ON notes (created_at DESC, id DESC) INCLUDE (title, content);

-- GIN для полнотекстового поиска
CREATE INDEX IF NOT EXISTS idx_notes_title_gin
    ON notes USING GIN (to_tsvector('simple', title));