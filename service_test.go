package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

type MockURLRepository struct {
	createFunc func(url URL) (URL, error)
	getFunc    func(shortID string) (URL, error)
	deleteFunc func(shortID string) error

	createCalls int
	getCalls    int
	deleteCalls int

	created      []URL
	retrievedIDs []string
	deletedIDs   []string
}

func (m *MockURLRepository) Create(url URL) (URL, error) {
	m.createCalls++
	m.created = append(m.created, url)

	if m.createFunc != nil {
		return m.createFunc(url)
	}

	return url, nil
}

func (m *MockURLRepository) GetByShortID(shortID string) (URL, error) {
	m.getCalls++
	m.retrievedIDs = append(m.retrievedIDs, shortID)

	if m.getFunc != nil {
		return m.getFunc(shortID)
	}

	return URL{}, ErrURLNotFound
}

func (m *MockURLRepository) DeleteByShortID(shortID string) error {
	m.deleteCalls++
	m.deletedIDs = append(m.deletedIDs, shortID)

	if m.deleteFunc != nil {
		return m.deleteFunc(shortID)
	}

	return ErrURLNotFound
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"valid HTTPS", "https://example.com", false},
		{"valid HTTP", "http://localhost:8080", false},
		{"valid URL with path and query", "https://example.com/path?a=1", false},
		{"empty URL", "", true},
		{"whitespace URL", "   ", true},
		{"missing scheme", "example.com", true},
		{"relative URL", "/some/path", true},
		{"unsupported scheme", "ftp://example.com", true},
		{"missing host", "https://", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateURL(tt.url)

			if (err != nil) != tt.wantErr {
				t.Errorf("validateURL(%q) error = %v, wantErr %v",
					tt.url, err, tt.wantErr)
			}
		})
	}
}

func TestGenerateShortID(t *testing.T) {
	// Generate multiple IDs to test their format and length.
	const numberOfIDs = 100

	generatedIDs := make(map[string]bool)

	for range numberOfIDs {
		id, err := generateShortID()
		if err != nil {
			t.Fatalf("generateShortID() returned an error: %v", err)
		}

		// Check length.
		if len(id) != shortIDLength {
			t.Errorf("expected ID length %d, got %d", shortIDLength, len(id))
		}

		// Check allowed characters.
		for _, char := range id {
			if !strings.ContainsRune(charset, char) {
				t.Errorf("ID %q contains invalid character %q", id, char)
			}
		}

		// Check for duplicates in this test run.
		if generatedIDs[id] {
			t.Errorf("duplicate ID generated: %s", id)
		}

		generatedIDs[id] = true
	}
}

func TestCreateURL_Success(t *testing.T) {
	repo := &MockURLRepository{}

	service := NewURLService(repo, defaultExpiration)

	result, err := service.CreateURL("https://example.com/path", nil)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ShortID == "" {
		t.Fatal("expected a generated short ID")
	}

	if result.OriginalURL != "https://example.com/path" {
		t.Errorf("unexpected original URL: %s", result.OriginalURL)
	}

	if repo.createCalls != 1 {
		t.Errorf("expected 1 repository call, got %d", repo.createCalls)
	}
}

func TestCreateURL_NormalizesWhitespace(t *testing.T) {
	repo := &MockURLRepository{}
	service := NewURLService(repo, defaultExpiration)

	result, err := service.CreateURL("  https://example.com/path  ", nil)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	const expectedURL = "https://example.com/path"

	if result.OriginalURL != expectedURL {
		t.Errorf("expected %q, got %q", expectedURL, result.OriginalURL)
	}

	if len(repo.created) != 1 {
		t.Fatalf("expected 1 stored URL, got %d", len(repo.created))
	}

	if repo.created[0].OriginalURL != expectedURL {
		t.Errorf("repository received %q, expected %q",
			repo.created[0].OriginalURL, expectedURL)
	}
}

func TestCreateURL_InvalidURL(t *testing.T) {
	repo := &MockURLRepository{}
	service := NewURLService(repo, defaultExpiration)

	_, err := service.CreateURL("ftp://example.com", nil)

	if err == nil {
		t.Fatal("expected validation error")
	}

	if repo.createCalls != 0 {
		t.Errorf("expected repository not to be called, got %d calls", repo.createCalls)
	}
}

func TestCreateURL_RetryOnConflict(t *testing.T) {
	repo := &MockURLRepository{}
	repo.createFunc = func(url URL) (URL, error) {
		if repo.createCalls == 1 {
			return URL{}, ErrShortIDConflict
		}
		return url, nil
	}

	service := NewURLService(repo, defaultExpiration)

	result, err := service.CreateURL("https://example.com", nil)

	if err != nil {
		t.Fatalf("expected successful retry, got %v", err)
	}

	if result.ShortID == "" {
		t.Fatal("expected a generated short ID")
	}

	if repo.createCalls != 2 {
		t.Errorf("expected 2 repository calls, got %d", repo.createCalls)
	}

	if repo.created[0].ShortID == repo.created[1].ShortID {
		t.Error("expected a different short ID after collision")
	}
}

func TestCreateURL_NonConflictError(t *testing.T) {
	dbErr := errors.New("database unavailable")

	repo := &MockURLRepository{
		createFunc: func(url URL) (URL, error) {
			return URL{}, dbErr
		},
	}

	service := NewURLService(repo, defaultExpiration)

	_, err := service.CreateURL("https://example.com", nil)

	if err == nil {
		t.Fatal("expected database error")
	}

	if !errors.Is(err, dbErr) {
		t.Errorf("expected wrapped database error, got %v", err)
	}

	if repo.createCalls != 1 {
		t.Errorf("expected no retry, got %d calls", repo.createCalls)
	}
}

func TestCreateURL_MaxRetriesExceeded(t *testing.T) {
	repo := &MockURLRepository{
		createFunc: func(url URL) (URL, error) {
			return URL{}, ErrShortIDConflict
		},
	}

	service := NewURLService(repo, defaultExpiration)

	_, err := service.CreateURL("https://example.com", nil)

	if err == nil {
		t.Fatal("expected error after exhausting retries")
	}

	if repo.createCalls != 5 {
		t.Errorf("expected 5 repository calls, got %d", repo.createCalls)
	}

	if !strings.Contains(err.Error(), "after 5 attempts") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestGetURL_Success(t *testing.T) {
	expected := URL{
		ShortID:     "abc123",
		OriginalURL: "https://example.com",
	}

	repo := &MockURLRepository{
		getFunc: func(shortID string) (URL, error) {
			return expected, nil
		},
	}

	service := NewURLService(repo, defaultExpiration)

	result, err := service.GetURL("abc123")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result != expected {
		t.Errorf("expected URL %+v, got %+v", expected, result)
	}

	if repo.getCalls != 1 {
		t.Errorf("expected 1 repository call, got %d", repo.getCalls)
	}

	if repo.retrievedIDs[0] != "abc123" {
		t.Errorf("expected short ID abc123, got %s", repo.retrievedIDs[0])
	}
}

func TestGetURL_NotFound(t *testing.T) {
	repo := &MockURLRepository{
		getFunc: func(shortID string) (URL, error) {
			return URL{}, ErrURLNotFound
		},
	}

	service := NewURLService(repo, defaultExpiration)

	_, err := service.GetURL("missing")

	if !errors.Is(err, ErrURLNotFound) {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}

	if repo.getCalls != 1 {
		t.Errorf("expected 1 repository call, got %d", repo.getCalls)
	}
}

func TestDeleteURL_Success(t *testing.T) {
	repo := &MockURLRepository{
		deleteFunc: func(shortID string) error {
			return nil
		},
	}

	service := NewURLService(repo, defaultExpiration)

	err := service.DeleteURL("abc123")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if repo.deleteCalls != 1 {
		t.Errorf("expected 1 repository call, got %d", repo.deleteCalls)
	}

	if repo.deletedIDs[0] != "abc123" {
		t.Errorf("expected short ID abc123, got %s", repo.deletedIDs[0])
	}
}

func TestDeleteURL_NotFound(t *testing.T) {
	repo := &MockURLRepository{
		deleteFunc: func(shortID string) error {
			return ErrURLNotFound
		},
	}

	service := NewURLService(repo, defaultExpiration)

	err := service.DeleteURL("missing")

	if !errors.Is(err, ErrURLNotFound) {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}

	if repo.deleteCalls != 1 {
		t.Errorf("expected 1 repository call, got %d", repo.deleteCalls)
	}
}

func TestCreateURL_DefaultExpiration(t *testing.T) {
	repo := &MockURLRepository{}
	service := NewURLService(repo, defaultExpiration)

	before := time.Now()

	result, err := service.CreateURL("https://example.com", nil)

	after := time.Now()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ExpiresAt == nil {
		t.Fatal("expected expiration timestamp")
	}

	if result.ExpiresAt.Before(before.Add(defaultExpiration)) ||
		result.ExpiresAt.After(after.Add(defaultExpiration)) {
		t.Errorf("unexpected expiration timestamp: %v", result.ExpiresAt)
	}
}

func TestCreateURL_CustomExpiration(t *testing.T) {
	repo := &MockURLRepository{}
	service := NewURLService(repo, defaultExpiration)

	customExpiration := 7 * 24 * time.Hour

	before := time.Now()

	result, err := service.CreateURL("https://example.com", &customExpiration)

	after := time.Now()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ExpiresAt == nil {
		t.Fatal("expected expiration timestamp")
	}

	if result.ExpiresAt.Before(before.Add(customExpiration)) ||
		result.ExpiresAt.After(after.Add(customExpiration)) {
		t.Errorf("custom expiration was not applied correctly")
	}
}

func TestCreateURL_NoExpiration(t *testing.T) {
	repo := &MockURLRepository{}
	service := NewURLService(repo, defaultExpiration)

	var d0 time.Duration
	result, err := service.CreateURL(
		"https://example.com",
		&d0,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ExpiresAt != nil {
		t.Errorf("expected nil expiration, got %v", result.ExpiresAt)
	}
}

func TestCreateURL_NegativeExpiration(t *testing.T) {
	repo := &MockURLRepository{}
	service := NewURLService(repo, defaultExpiration)

	var dnegative time.Duration = -time.Hour
	_, err := service.CreateURL(
		"https://example.com",
		&dnegative,
	)

	if err == nil {
		t.Fatal("expected error for negative expiration")
	}

	if repo.createCalls != 0 {
		t.Errorf("repository should not be called")
	}
}

func TestGetURL_Expired(t *testing.T) {
	expiredAt := time.Now().Add(-time.Hour)

	repo := &MockURLRepository{
		getFunc: func(shortID string) (URL, error) {
			return URL{
				ShortID:     shortID,
				OriginalURL: "https://example.com",
				ExpiresAt:   &expiredAt,
			}, nil
		},
		deleteFunc: func(shortID string) error {
			return nil
		},
	}

	service := NewURLService(repo, defaultExpiration)

	_, err := service.GetURL("abc123")

	if !errors.Is(err, ErrURLExpired) {
		t.Errorf("expected ErrURLExpired, got %v", err)
	}

	if repo.deleteCalls != 1 {
		t.Errorf("expected 1 deletion, got %d", repo.deleteCalls)
	}

	if repo.deletedIDs[0] != "abc123" {
		t.Errorf("unexpected deleted ID: %s", repo.deletedIDs[0])
	}
}

func TestGetURL_ExpiredDeleteFailure(t *testing.T) {
	expiredAt := time.Now().Add(-time.Hour)
	dbErr := errors.New("database unavailable")

	repo := &MockURLRepository{
		getFunc: func(shortID string) (URL, error) {
			return URL{
				ShortID:   shortID,
				ExpiresAt: &expiredAt,
			}, nil
		},
		deleteFunc: func(shortID string) error {
			return dbErr
		},
	}

	service := NewURLService(repo, defaultExpiration)

	_, err := service.GetURL("abc123")

	if !errors.Is(err, dbErr) {
		t.Errorf("expected database error, got %v", err)
	}

	if errors.Is(err, ErrURLExpired) {
		t.Error("should not report expiration as successfully handled")
	}
}
