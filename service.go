package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strings"
	"time"
)

const (
	shortIDLength     = 6
	charset           = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	defaultExpiration = 30 * 24 * time.Hour
)

var (
	ErrShortIDConflict = errors.New("short ID already exists")
	ErrURLNotFound     = errors.New("URL not found")
	ErrURLExpired      = errors.New("URL already expired")
	ErrInvalidURL      = errors.New("URL invalid format")
)

type URLRepository interface {
	Create(url URL) (URL, error)
	GetByShortID(shortID string) (URL, error)
	DeleteByShortID(shortID string) error
}

type URLService struct {
	repo              URLRepository
	defaultExpiration time.Duration
}

func NewURLService(repo URLRepository, defaultExpiration time.Duration) *URLService {
	return &URLService{
		repo:              repo,
		defaultExpiration: defaultExpiration,
	}
}

func (s *URLService) CreateURL(originalURL string, expiresIn *time.Duration) (URL, error) {
	originalURL = strings.TrimSpace(originalURL)

	if err := validateURL(originalURL); err != nil {
		return URL{}, fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}

	var expiration time.Duration

	if expiresIn == nil {
		expiration = s.defaultExpiration
	} else {
		expiration = *expiresIn
	}

	if expiration < 0 {
		return URL{}, errors.New("expiration cannot be negative")
	}

	var expiresAt *time.Time

	if expiration > 0 {
		expiry := time.Now().Add(expiration)
		expiresAt = &expiry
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
			ExpiresAt:   expiresAt,
		}

		createdURL, err := s.repo.Create(url)
		if err != nil {
			if errors.Is(err, ErrShortIDConflict) {
				continue
			}

			return URL{}, fmt.Errorf("save URL: %w", err)
		}

		return createdURL, nil
	}

	return URL{}, fmt.Errorf("failed to generate a unique short ID after %d attempts", maxAttempts)
}

func (s *URLService) GetURL(shortID string) (URL, error) {
	url, err := s.repo.GetByShortID(shortID)
	if err != nil {
		return URL{}, err
	}

	if url.ExpiresAt != nil && !time.Now().Before(*url.ExpiresAt) {
		if err := s.repo.DeleteByShortID(shortID); err != nil {
			return URL{}, fmt.Errorf("delete expired URL: %w", err)
		}

		return URL{}, ErrURLExpired
	}

	return url, err
}

func (s *URLService) DeleteURL(shortID string) error {
	return s.repo.DeleteByShortID(shortID)
}

func validateURL(rawURL string) error {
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
	bytes := make([]byte, shortIDLength)

	for i := range bytes {
		randomByte, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", fmt.Errorf("generate random short ID: %w", err)
		}

		bytes[i] = charset[randomByte.Int64()]
	}

	return string(bytes), nil
}
