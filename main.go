package main

import (
	"errors"
	"log"
	"net/http"
	"time"
)

func main() {
	db, err := connectDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Database connected successfully")

	if err := initializeDB(db); err != nil {
		log.Fatal(err)
	}

	log.Println("Database initialized successfully")

	const (
		baseURL           = "http://localhost:8080"
		port              = "8080"
		defaultExpiration = 30 * 24 * time.Hour
	)

	h := NewHandler(NewURLService(NewSQLiteURLRepository(db), defaultExpiration), baseURL)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("Server listening on http://localhost:%s", port)

	if err := server.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
