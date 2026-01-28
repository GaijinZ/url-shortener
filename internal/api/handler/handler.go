package handler

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strings"

	"url-shortener/internal/api/config"
	"url-shortener/internal/api/models"
	"url-shortener/internal/api/repository"
	"url-shortener/utils"

	"github.com/go-chi/chi/v5"
)

type Shortener interface {
	Add(w http.ResponseWriter, r *http.Request)
	Update(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
	RedirectOrPreview(w http.ResponseWriter, r *http.Request)
}

type ShortenerImpl struct {
	cfg           *config.Config
	shortenerRepo repository.ShortenerRepository
}

func NewShortenerHandler(cfg *config.Config, shortenerRepo repository.ShortenerRepository) Shortener {
	return &ShortenerImpl{
		cfg:           cfg,
		shortenerRepo: shortenerRepo,
	}
}

func (s *ShortenerImpl) Add(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Limit request body size to prevent DoS
	r.Body = http.MaxBytesReader(w, r.Body, config.RequestBodyMaxBytes)

	var req models.URLRequest
	ctx := r.Context()

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if err == io.EOF {
			http.Error(w, "request body is empty", http.StatusBadRequest)
		} else {
			http.Error(w, "invalid request payload", http.StatusBadRequest)
		}
		return
	}

	if !utils.IsValidURL(req.URL) {
		http.Error(w, "invalid URL", http.StatusBadRequest)
		return
	}

	original := strings.TrimSpace(req.URL)
	if original == "" {
		http.Error(w, "original URL is required", http.StatusBadRequest)
		return
	}

	exists, err := s.shortenerRepo.Get(ctx, original)
	if err != nil {
		http.Error(w, "failed to check existing url", http.StatusInternalServerError)
		return
	}

	if exists != "" {
		writeJSON(w, http.StatusOK, map[string]string{"short": exists})
		return
	}

	maxAttempts := 5
	var shortURL string
	for i := 0; i < maxAttempts; i++ {
		shortURL, err = utils.GenerateShortURL(s.cfg.ShortURLMaxLen)
		if err != nil {
			http.Error(w, "failed to generate short url", http.StatusInternalServerError)
			return
		}

		// Validate short URL length
		if len(shortURL) > config.MaxShortPathLength {
			http.Error(w, "generated short URL exceeds maximum length", http.StatusInternalServerError)
			return
		}

		collision, err := s.shortenerRepo.CheckCollision(ctx, shortURL)
		if err != nil {
			http.Error(w, "failed to check existing url", http.StatusInternalServerError)
			return
		}

		if collision == 0 {
			break
		}

		if i == maxAttempts-1 {
			http.Error(w, "failed to generate unique short URL after multiple attempts", http.StatusConflict)
			return
		}
	}

	if err := s.shortenerRepo.Add(ctx, original, shortURL); err != nil {
		http.Error(w, "failed to save URL", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"short": shortURL})
}

func (s *ShortenerImpl) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.UpdateURLRequest
	ctx := r.Context()

	short := chi.URLParam(r, "short")
	if short == "" {
		http.Error(w, "short URL missing in path", http.StatusBadRequest)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request payload", http.StatusBadRequest)
		return
	}

	original := strings.TrimSpace(req.Original)
	if original == "" {
		http.Error(w, "original URL is required", http.StatusBadRequest)
		return
	}

	if _, err := url.ParseRequestURI(original); err != nil {
		http.Error(w, "invalid original URL", http.StatusBadRequest)
		return
	}

	exists, err := s.shortenerRepo.Get(ctx, short)
	if err != nil {
		http.Error(w, "failed to check existing url", http.StatusInternalServerError)
		return
	}

	if exists == "" {
		http.Error(w, "short URL does not exist", http.StatusNotFound)
		return
	}

	if err := s.shortenerRepo.Delete(ctx, short, exists); err != nil {
		http.Error(w, "failed to delete existing URL", http.StatusInternalServerError)
		return
	}

	if err := s.shortenerRepo.Update(ctx, short, original); err != nil {
		http.Error(w, "failed to update URL", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"updated": short, "original": original})
}

func (s *ShortenerImpl) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()
	short := chi.URLParam(r, "short")
	if short == "" {
		http.Error(w, "short URL missing in path", http.StatusBadRequest)
		return
	}

	// Validate short URL length
	if len(short) > config.MaxShortPathLength {
		http.Error(w, "short URL path exceeds maximum length", http.StatusBadRequest)
		return
	}

	orginal, err := s.shortenerRepo.Get(ctx, short)
	if err != nil {
		http.Error(w, "failed to check existing url", http.StatusInternalServerError)
		return
	}

	if err := s.shortenerRepo.Delete(ctx, short, orginal); err != nil {
		http.Error(w, "failed to delete URL", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"deleted": short})
}

func (s *ShortenerImpl) RedirectOrPreview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	short := chi.URLParam(r, "short")
	if short == "" {
		http.Error(w, "short URL missing", http.StatusBadRequest)
		return
	}

	preview := false
	if strings.HasPrefix(short, "!") {
		preview = true
		short = strings.TrimPrefix(short, "!")
	}

	original, err := s.shortenerRepo.Get(ctx, short)
	if err != nil {
		http.Error(w, "short URL not found", http.StatusNotFound)
		return
	}

	if original == "" {
		http.Error(w, "short URL not found", http.StatusNotFound)
		return
	}

	if preview {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		html := fmt.Sprintf(`<html><body>Short URL points to: <a href="%s">%s</a></body></html>`,
			template.HTMLEscapeString(original),
			template.HTMLEscapeString(original))
		fmt.Fprint(w, html)
		return
	}

	if !utils.IsSafeRedirectURL(original) {
		http.Error(w, "invalid redirect target", http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, original, http.StatusFound)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
