package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/url"
	"strings"
)

const (
	ShortIDLength = 6
	charset       = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

type URLRepository interface {
	Create(url URL) error
}

type URLService struct {
	repo URLRepository
}

func NewURLService(repo URLRepository) *URLService {
	return &URLService{repo: repo}
}

func (s *URLService) CreateURL(originalURL string) (URL, error) {
	if err := validateURL(originalURL); err != nil {
		return URL{}, err
	}

	const maxAttempts = 5

	for range maxAttempts {
		shortID, err := generateShortID()
		if err != nil {
			return URL{}, fmt.Errorf("generate short ID: %w", err)
		}

		url := URL{
			ShortID:     shortID,
			OriginalURL: originalURL,
		}

		if err := s.repo.Create(url); err != nil {
			return URL{}, fmt.Errorf("save URL: %w", err)
		} else {
			return url, nil
		}
	}

	return URL{}, fmt.Errorf("failed to generate a unique short ID after %d attempts", maxAttempts)
}

func validateURL(rawURL string) error {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return fmt.Errorf("URL cannot be empty")
	}

	parsedURL, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("URL scheme must be http or https")
	}

	if parsedURL.Host == "" {
		return fmt.Errorf("URL must contain a host")
	}

	return nil
}

func generateShortID() (string, error) {
	bytes := make([]byte, ShortIDLength)

	for i := range bytes {
		randomByte, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", fmt.Errorf("generate random short ID: %w", err)
		}

		bytes[i] = charset[randomByte.Int64()]
	}

	return string(bytes), nil
}
