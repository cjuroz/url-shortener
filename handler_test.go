package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func setupTestHandler(repo *MockURLRepository) *Handler {
	service := NewURLService(repo, defaultExpiration)
	return NewHandler(service, "http://localhost:8080")
}

func TestCreateURLHandler_Success(t *testing.T) {
	repo := &MockURLRepository{
		createFunc: func(url URL) (URL, error) {
			url.CreatedAt = time.Now().UTC()
			return url, nil
		},
	}

	h := setupTestHandler(repo)

	body := `{"url":"https://example.com/path"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/shorten",
		strings.NewReader(body),
	)

	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	h.createURL(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s",
			http.StatusCreated, rec.Code, rec.Body.String())
	}

	var response urlResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.ShortCode == "" {
		t.Error("expected generated short code")
	}

	if response.ShortURL != "http://localhost:8080/"+response.ShortCode {
		t.Errorf("unexpected short URL: %s", response.ShortURL)
	}

	if response.OriginalURL != "https://example.com/path" {
		t.Errorf("unexpected original URL: %s", response.OriginalURL)
	}

	if response.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be populated")
	}

	if response.ExpiresAt == nil {
		t.Fatal("expected default expiration")
	}

	if repo.createCalls != 1 {
		t.Errorf("expected 1 repository call, got %d", repo.createCalls)
	}
}

func TestCreateURLHandler_CustomExpiration(t *testing.T) {
	repo := &MockURLRepository{}
	h := setupTestHandler(repo)

	body := `{"url":"https://example.com","expires_in":3600}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/shorten",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	before := time.Now()

	h.createURL(rec, req)

	after := time.Now()

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s",
			rec.Code, rec.Body.String())
	}

	if len(repo.created) != 1 {
		t.Fatalf("expected 1 created URL, got %d", len(repo.created))
	}

	expiresAt := repo.created[0].ExpiresAt

	if expiresAt == nil {
		t.Fatal("expected expiration timestamp")
	}

	if expiresAt.Before(before.Add(time.Hour)) ||
		expiresAt.After(after.Add(time.Hour)) {
		t.Errorf("unexpected expiration: %v", expiresAt)
	}
}

func TestCreateURLHandler_NoExpiration(t *testing.T) {
	repo := &MockURLRepository{}
	h := setupTestHandler(repo)

	body := `{"url":"https://example.com","expires_in":0}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/shorten",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	h.createURL(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s",
			rec.Code, rec.Body.String())
	}

	if len(repo.created) != 1 {
		t.Fatalf("expected 1 created URL, got %d", len(repo.created))
	}

	if repo.created[0].ExpiresAt != nil {
		t.Errorf("expected nil expiration, got %v", repo.created[0].ExpiresAt)
	}
}

func TestCreateURLHandler_InvalidRequests(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{
			name:       "malformed JSON",
			body:       `{"url":`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_request",
		},
		{
			name:       "multiple JSON objects",
			body:       `{"url":"https://example.com"} {"url":"https://google.com"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_request",
		},
		{
			name:       "missing URL",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_url",
		},
		{
			name:       "invalid URL",
			body:       `{"url":"ftp://example.com"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_url",
		},
		{
			name:       "negative expiration",
			body:       `{"url":"https://example.com","expires_in":-1}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_expiration",
		},
		{
			name:       "expiration overflow",
			body:       `{"url":"https://example.com","expires_in":9223372037}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_expiration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockURLRepository{}
			h := setupTestHandler(repo)

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/shorten",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()

			h.createURL(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s",
					tt.wantStatus, rec.Code, rec.Body.String())
			}

			var response errorResponse

			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Fatalf("failed to decode error response: %v", err)
			}

			if response.Error.Code != tt.wantCode {
				t.Errorf("expected error code %q, got %q",
					tt.wantCode, response.Error.Code)
			}

			if repo.createCalls != 0 {
				t.Errorf("repository should not be called, got %d calls",
					repo.createCalls)
			}
		})
	}
}

func TestCreateURLHandler_InternalError(t *testing.T) {
	repo := &MockURLRepository{
		createFunc: func(url URL) (URL, error) {
			return URL{}, errors.New("database unavailable")
		},
	}

	h := setupTestHandler(repo)

	body := `{"url":"https://example.com"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/shorten",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	h.createURL(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", rec.Code)
	}

	var response errorResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Error.Code != "internal_error" {
		t.Errorf("unexpected error code: %s", response.Error.Code)
	}
}
