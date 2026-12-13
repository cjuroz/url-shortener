package main

import (
	"database/sql"
	"fmt"
)

type SQLiteURLRepository struct {
	db *sql.DB
}

// Compile-time check that SQLiteURLRepository implements URLRepository.
var _ URLRepository = (*SQLiteURLRepository)(nil)

func NewSQLiteURLRepository(db *sql.DB) *SQLiteURLRepository {
	return &SQLiteURLRepository{db: db}
}

func (r *SQLiteURLRepository) Create(url URL) error {
	query := `
		INSERT INTO urls (short_id, original_url) 
		VALUES (?,?)
	`

	if _, err := r.db.Exec(query, url.ShortID, url.OriginalURL); err != nil {
		return fmt.Errorf("create URL: %w", err)
	}

	return nil
}
