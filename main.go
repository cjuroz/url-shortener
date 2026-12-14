package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
)

const (
	serverAddress        = ":8080"
	serverBaseURL        = "http://localhost:8080"
	urlDefaultExpiration = 30 * 24 * time.Hour
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := connectDB()
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer db.Close()

	log.Println("Database connected successfully")

	if err := initializeDB(db); err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}

	log.Println("Database initialized successfully")

	repository := NewSQLiteURLRepository(db)
	service := NewURLService(repository, urlDefaultExpiration)
	handler := NewHandler(service, serverBaseURL)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              serverAddress,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Server listening on %s", serverBaseURL)

	if err := server.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}

	return nil
}
