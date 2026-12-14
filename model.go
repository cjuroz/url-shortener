package main

import "time"

type URL struct {
	ShortID     string
	OriginalURL string
	CreatedAt   time.Time
	ExpiresAt   *time.Time
}
