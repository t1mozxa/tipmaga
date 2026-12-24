package db

import "database/sql"

func MustApplyMigrations(db *sql.DB) {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS notes (
			id BIGSERIAL PRIMARY KEY,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
		BEGIN
			NEW.updated_at = NOW();
			RETURN NEW;
		END; $$ LANGUAGE plpgsql;

		DROP TRIGGER IF EXISTS trg_notes_updated ON notes;
		CREATE TRIGGER trg_notes_updated
			BEFORE UPDATE ON notes
			FOR EACH ROW EXECUTE FUNCTION set_updated_at();

		CREATE INDEX IF NOT EXISTS idx_notes_title ON notes (title);
	`)
	if err != nil {
		panic(err)
	}
}

func TruncateNotes(db *sql.DB) error {
	_, err := db.Exec(`TRUNCATE TABLE notes RESTART IDENTITY`)
	return err
}
