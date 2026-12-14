package main

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type SQLiteURLRepository struct {
	db *sql.DB
}

// Compile-time check that SQLiteURLRepository implements URLRepository.
var _ URLRepository = (*SQLiteURLRepository)(nil)

func NewSQLiteURLRepository(db *sql.DB) *SQLiteURLRepository {
	return &SQLiteURLRepository{db: db}
}

func (r *SQLiteURLRepository) Create(url URL) (URL, error) {
	query := `
		INSERT INTO urls (short_id, original_url, expires_at) 
		VALUES (?,?,?)
		RETURNING created_at
	`
	var expiresAt time.Time

	if url.ExpiresAt != nil {
		expiresAt = url.ExpiresAt.UTC()
	}

	if err := r.db.QueryRow(
		query,
		url.ShortID,
		url.OriginalURL,
		expiresAt,
	).Scan(&url.CreatedAt); err != nil {
		if isUniqueConstraintError(err) {
			return URL{}, fmt.Errorf("%w: %w", ErrShortIDConflict, err)
		}

		return URL{}, fmt.Errorf("create URL: %w", err)
	}

	return url, nil
}

func (r *SQLiteURLRepository) GetByShortID(shortID string) (URL, error) {
	query := `
		SELECT short_id, original_url, created_at, expires_at
		FROM urls
		WHERE short_id = ?
	`
	var url URL
	var expiresAt sql.NullTime

	if err := r.db.QueryRow(query, shortID).Scan(
		&url.ShortID,
		&url.OriginalURL,
		&url.CreatedAt,
		&expiresAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return URL{}, ErrURLNotFound
		}

		return URL{}, fmt.Errorf("get URL by short ID: %w", err)
	}

	if expiresAt.Valid {
		url.ExpiresAt = &expiresAt.Time
	}

	return url, nil
}

func (r *SQLiteURLRepository) DeleteByShortID(shortID string) error {
	query := `
		DELETE FROM urls
		WHERE short_id = ?
	`

	result, err := r.db.Exec(query, shortID)
	if err != nil {
		return fmt.Errorf("delete URL: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return ErrURLNotFound
	}

	return nil
}

func isUniqueConstraintError(err error) bool {
	var sqliteErr *sqlite.Error

	if !errors.As(err, &sqliteErr) {
		return false
	}

	return sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY ||
		sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
