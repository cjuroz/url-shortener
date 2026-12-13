package main

import (
	"strings"
	"testing"
)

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
	const shortIDLength = 6
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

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
