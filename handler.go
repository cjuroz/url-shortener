package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

const maxExpirationSeconds int64 = (1<<63 - 1) / int64(time.Second)

type createURLRequest struct {
	URL       string `json:"url"`
	ExpiresIn *int64 `json:"expires_in"`
}

type urlResponse struct {
	ShortCode   string     `json:"short_code"`
	ShortURL    string     `json:"short_url"`
	OriginalURL string     `json:"original_url"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

type errorResponse struct {
	Error errorDetails `json:"error"`
}

type errorDetails struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type deleteResponse struct {
	ShortCode string `json:"short_code"`
	Deleted   string `json:"deleted"`
}

type Handler struct {
	service *URLService
	baseURL string
}

func NewHandler(s *URLService, baseURL string) *Handler {
	return &Handler{
		service: s,
		baseURL: baseURL,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/shorten", h.createURL)
	// mux.HandleFunc("GET /api/shorten/{short_code}", h.getURL)
	// mux.HandleFunc("DELETE /api/shorten/{short_code}", h.deleteURL)
	// mux.HandleFunc("GET /{short_code}", h.redirectURL)
}

func (h *Handler) createURL(w http.ResponseWriter, r *http.Request) {
	var req createURLRequest

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Invalid JSON request")
		return
	}

	// Reject additional JSON values after the first object.
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid_request", "Request must contain a single JSON object")
		return
	}

	var expiresIn *time.Duration

	if req.ExpiresIn != nil {
		if *req.ExpiresIn < 0 {
			writeError(w, http.StatusBadRequest, "invalid_expiration", "Expiration cannot be negative")
			return
		}

		if *req.ExpiresIn > maxExpirationSeconds {
			writeError(w, http.StatusBadRequest, "invalid_expiration", "Expiration exceeds maximum supported duration")
			return
		}

		duration := time.Duration(*req.ExpiresIn) * time.Second
		expiresIn = &duration
	}

	u, err := h.service.CreateURL(req.URL, expiresIn)
	if err != nil {
		if errors.Is(err, ErrInvalidURL) {
			writeError(w, http.StatusBadRequest, "invalid_url", "The provided URL is invalid")
			return
		}

		writeError(w, http.StatusInternalServerError, "internal_error", "An unexpected error occurred")
		return
	}

	writeJSON(w, http.StatusCreated, h.toURLResponse(u))
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		// The response may already have been written.
		// There is no reliable way to replace it at this point.
		return
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{
		Error: errorDetails{
			Code:    code,
			Message: message,
		},
	})
}

func (h *Handler) toURLResponse(u URL) urlResponse {
	var expiresAt *time.Time

	if u.ExpiresAt != nil {
		t := u.ExpiresAt.UTC()
		expiresAt = &t
	}

	return urlResponse{
		ShortCode:   u.ShortID,
		ShortURL:    h.baseURL + "/" + u.ShortID,
		OriginalURL: u.OriginalURL,
		CreatedAt:   u.CreatedAt.UTC(),
		ExpiresAt:   expiresAt,
	}
}
