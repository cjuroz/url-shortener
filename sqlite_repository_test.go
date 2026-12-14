package main

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func setupTestRepository(t *testing.T) (*SQLiteURLRepository, *sql.DB) {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	_, err = db.Exec(`
		CREATE TABLE urls (
			short_id TEXT PRIMARY KEY,
			original_url TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expires_at DATETIME
		)
	`)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}

	repo := NewSQLiteURLRepository(db)
	return repo, db
}

func TestSQLiteURLRepository_Create(t *testing.T) {
	repo, db := setupTestRepository(t)
	defer db.Close()

	url := URL{
		ShortID:     "abc123",
		OriginalURL: "https://example.com",
	}

	created, err := repo.Create(url)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if created.CreatedAt.IsZero() {
		t.Fatal("expected CreatedAt to be populated")
	}

	var originalURL string
	err = db.QueryRow(
		"SELECT original_url FROM urls WHERE short_id = ?",
		url.ShortID,
	).Scan(&originalURL)

	if err != nil {
		t.Fatalf("expected URL to exist, got %v", err)
	}

	if originalURL != url.OriginalURL {
		t.Errorf("expected %q, got %q", url.OriginalURL, originalURL)
	}
}

func TestSQLiteURLRepository_CreateDuplicateShortID(t *testing.T) {
	repo, db := setupTestRepository(t)
	defer db.Close()

	url := URL{
		ShortID:     "abc123",
		OriginalURL: "https://example.com",
	}

	if _, err := repo.Create(url); err != nil {
		t.Fatalf("first insertion failed: %v", err)
	}

	_, err := repo.Create(url)
	if !errors.Is(err, ErrShortIDConflict) {
		t.Errorf("expected ErrShortIDConflict, got %v", err)
	}
}

func TestSQLiteURLRepository_GetByShortID(t *testing.T) {
	repo, db := setupTestRepository(t)
	defer db.Close()

	expected := URL{
		ShortID:     "abc123",
		OriginalURL: "https://example.com/path?a=1",
	}

	if _, err := repo.Create(expected); err != nil {
		t.Fatalf("failed to create URL: %v", err)
	}

	result, err := repo.GetByShortID(expected.ShortID)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ShortID != expected.ShortID {
		t.Errorf("expected short ID %q, got %q", expected.ShortID, result.ShortID)
	}

	if result.OriginalURL != expected.OriginalURL {
		t.Errorf("expected original URL %q, got %q",
			expected.OriginalURL, result.OriginalURL)
	}

	if result.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be populated")
	}
}

func TestSQLiteURLRepository_GetByShortIDNotFound(t *testing.T) {
	repo, db := setupTestRepository(t)
	defer db.Close()

	_, err := repo.GetByShortID("missing")

	if !errors.Is(err, ErrURLNotFound) {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}
}

func TestSQLiteURLRepository_DeleteByShortID(t *testing.T) {
	repo, db := setupTestRepository(t)
	defer db.Close()

	url := URL{
		ShortID:     "abc123",
		OriginalURL: "https://example.com",
	}

	if _, err := repo.Create(url); err != nil {
		t.Fatalf("failed to create URL: %v", err)
	}

	if err := repo.DeleteByShortID(url.ShortID); err != nil {
		t.Fatalf("expected successful deletion, got %v", err)
	}

	_, err := repo.GetByShortID(url.ShortID)

	if !errors.Is(err, ErrURLNotFound) {
		t.Errorf("expected ErrURLNotFound after deletion, got %v", err)
	}
}

func TestSQLiteURLRepository_DeleteByShortIDNotFound(t *testing.T) {
	repo, db := setupTestRepository(t)
	defer db.Close()

	err := repo.DeleteByShortID("missing")

	if !errors.Is(err, ErrURLNotFound) {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}
}

func TestSQLiteURLRepository_CreateWithExpiration(t *testing.T) {
	repo, db := setupTestRepository(t)
	defer db.Close()

	expiresAt := time.Now().Add(24 * time.Hour)

	expected := URL{
		ShortID:     "abc123",
		OriginalURL: "https://example.com",
		ExpiresAt:   &expiresAt,
	}

	if _, err := repo.Create(expected); err != nil {
		t.Fatalf("failed to create URL: %v", err)
	}

	result, err := repo.GetByShortID(expected.ShortID)
	if err != nil {
		t.Fatalf("failed to retrieve URL: %v", err)
	}

	if result.ExpiresAt == nil {
		t.Fatal("expected expiration timestamp")
	}

	if !result.ExpiresAt.Equal(expiresAt) {
		t.Errorf("expected expiration %v, got %v",
			expiresAt, result.ExpiresAt)
	}
}

func TestSQLiteURLRepository_CreateWithoutExpiration(t *testing.T) {
	repo, db := setupTestRepository(t)
	defer db.Close()

	expected := URL{
		ShortID:     "abc123",
		OriginalURL: "https://example.com",
		//ExpiresAt:   nil,
	}

	if _, err := repo.Create(expected); err != nil {
		t.Fatalf("failed to create URL: %v", err)
	}

	result, err := repo.GetByShortID(expected.ShortID)
	if err != nil {
		t.Fatalf("failed to retrieve URL: %v", err)
	}

	if result.ExpiresAt != nil {
		t.Errorf("expected nil expiration, got %v", result.ExpiresAt)
	}
}
