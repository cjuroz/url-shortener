package main

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func setupTestRepository(t *testing.T) (*SQLiteURLRepository, *sql.DB) {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}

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

	err := repo.Create(url)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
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

	if err := repo.Create(url); err != nil {
		t.Fatalf("first insertion failed: %v", err)
	}

	err := repo.Create(url)
	if err == nil {
		t.Fatal("expected an error when inserting a duplicate ShortID")
	}
}

func TestSQLiteURLRepository_CreateAllowsEmptyOriginalURL(t *testing.T) {
	repo, db := setupTestRepository(t)
	defer db.Close()

	url := URL{
		ShortID:     "abc123",
		OriginalURL: "",
	}

	err := repo.Create(url)
	if err != nil {
		t.Fatalf("expected empty string to be accepted by current schema, got %v", err)
	}
}
