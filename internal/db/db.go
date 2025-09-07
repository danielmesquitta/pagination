package db

import "database/sql"

func Init() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "file:app.db?_busy_timeout=10000&_journal_mode=WAL")
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
  CREATE TABLE IF NOT EXISTS articles (
    id INTEGER PRIMARY KEY,
    title TEXT NOT NULL,
    created_at INTEGER NOT NULL
  );
  CREATE INDEX IF NOT EXISTS idx_articles_created_at_id
    ON articles(created_at DESC, id DESC);
`)
	if err != nil {
		return nil, err
	}

	return db, nil
}
