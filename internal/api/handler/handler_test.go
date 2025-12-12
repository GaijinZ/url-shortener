package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"url-shortener/internal/api/config"
	"url-shortener/internal/api/models"
)

// MockRepository is a mock implementation of ShortenerRepository for testing
type MockRepository struct {
	addFunc            func(ctx context.Context, original, short string) error
	updateFunc         func(ctx context.Context, original, short string) error
	deleteFunc         func(ctx context.Context, keys ...string) error
	getFunc            func(ctx context.Context, url string) (string, error)
	checkCollisionFunc func(ctx context.Context, short string) (int64, error)
}

func (m *MockRepository) Add(ctx context.Context, original, short string) error {
	return m.addFunc(ctx, original, short)
}

func (m *MockRepository) Update(ctx context.Context, original, short string) error {
	return m.updateFunc(ctx, original, short)
}

func (m *MockRepository) Delete(ctx context.Context, keys ...string) error {
	return m.deleteFunc(ctx, keys...)
}

func (m *MockRepository) Get(ctx context.Context, url string) (string, error) {
	return m.getFunc(ctx, url)
}

func (m *MockRepository) CheckCollision(ctx context.Context, short string) (int64, error) {
	return m.checkCollisionFunc(ctx, short)
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		body           models.URLRequest
		mockGet        func(ctx context.Context, url string) (string, error)
		mockCheckColl  func(ctx context.Context, short string) (int64, error)
		mockAdd        func(ctx context.Context, original, short string) error
		expectedStatus int
		shouldContain  string
		shouldNotExist bool
	}{
		{
			name:   "successful add new URL",
			method: http.MethodPost,
			body:   models.URLRequest{URL: "https://example.com"},
			mockGet: func(ctx context.Context, url string) (string, error) {
				return "", nil
			},
			mockCheckColl: func(ctx context.Context, short string) (int64, error) {
				return 0, nil
			},
			mockAdd: func(ctx context.Context, original, short string) error {
				return nil
			},
			expectedStatus: http.StatusOK,
			shouldContain:  "short",
		},
		{
			name:   "URL already exists",
			method: http.MethodPost,
			body:   models.URLRequest{URL: "https://example.com"},
			mockGet: func(ctx context.Context, url string) (string, error) {
				return "abc123", nil
			},
			mockCheckColl: func(ctx context.Context, short string) (int64, error) {
				return 0, nil
			},
			mockAdd: func(ctx context.Context, original, short string) error {
				return nil
			},
			expectedStatus: http.StatusOK,
			shouldContain:  "abc123",
		},
		{
			name:           "wrong HTTP method",
			method:         http.MethodGet,
			body:           models.URLRequest{URL: "https://example.com"},
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:   "invalid JSON body",
			method: http.MethodPost,
			body:   models.URLRequest{},
			mockGet: func(ctx context.Context, url string) (string, error) {
				return "", nil
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{ShortURLMaxLen: 6}
			mockRepo := &MockRepository{
				getFunc:            tt.mockGet,
				checkCollisionFunc: tt.mockCheckColl,
				addFunc:            tt.mockAdd,
			}

			handler := NewShortenerHandler(cfg, mockRepo)

			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(tt.method, "/v1/urls", bytes.NewReader(body))
			w := httptest.NewRecorder()

			handler.Add(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Add() status = %d, want %d", w.Code, tt.expectedStatus)
			}

			if tt.shouldContain != "" && !bytes.Contains(w.Body.Bytes(), []byte(tt.shouldContain)) {
				t.Errorf("Add() response should contain %q, got %q", tt.shouldContain, w.Body.String())
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		body           models.UpdateURLRequest
		mockGet        func(ctx context.Context, url string) (string, error)
		mockDelete     func(ctx context.Context, keys ...string) error
		mockUpdate     func(ctx context.Context, original, short string) error
		expectedStatus int
		shouldContain  string
	}{
		{
			name:   "successful update",
			method: http.MethodPut,
			body:   models.UpdateURLRequest{Short: "abc123", Original: "https://example.com"},
			mockGet: func(ctx context.Context, url string) (string, error) {
				return "abc123", nil
			},
			mockDelete: func(ctx context.Context, keys ...string) error {
				return nil
			},
			mockUpdate: func(ctx context.Context, original, short string) error {
				return nil
			},
			expectedStatus: http.StatusOK,
			shouldContain:  "updated",
		},
		{
			name:   "URL does not exist",
			method: http.MethodPut,
			body:   models.UpdateURLRequest{Short: "notfound", Original: "https://example.com"},
			mockGet: func(ctx context.Context, url string) (string, error) {
				return "", nil
			},
			expectedStatus: http.StatusNotFound,
			shouldContain:  "URL does not exist",
		},
		{
			name:           "wrong HTTP method",
			method:         http.MethodPost,
			body:           models.UpdateURLRequest{},
			expectedStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{ShortURLMaxLen: 6}
			mockRepo := &MockRepository{
				getFunc:    tt.mockGet,
				deleteFunc: tt.mockDelete,
				updateFunc: tt.mockUpdate,
			}

			handler := NewShortenerHandler(cfg, mockRepo)

			body, _ := json.Marshal(tt.body)
			// put short parameter into chi route context
			shortParam := "abc123"
			req := httptest.NewRequest(tt.method, "/v1/urls/"+shortParam, bytes.NewReader(body))
			rc := chi.NewRouteContext()
			rc.URLParams.Add("short", shortParam)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))
			w := httptest.NewRecorder()

			handler.Update(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Update() status = %d, want %d", w.Code, tt.expectedStatus)
			}

			if tt.shouldContain != "" && !bytes.Contains(w.Body.Bytes(), []byte(tt.shouldContain)) {
				t.Errorf("Update() response should contain %q, got %q", tt.shouldContain, w.Body.String())
			}
		})
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		body           models.DeleteShortRequest
		mockGet        func(ctx context.Context, url string) (string, error)
		mockDelete     func(ctx context.Context, keys ...string) error
		expectedStatus int
		shouldContain  string
	}{
		{
			name:   "successful delete",
			method: http.MethodDelete,
			body:   models.DeleteShortRequest{Short: "SktLvItn1f"},
			mockGet: func(ctx context.Context, url string) (string, error) {
				return "https://example.com", nil
			},
			mockDelete: func(ctx context.Context, keys ...string) error {
				return nil
			},
			expectedStatus: http.StatusOK,
			shouldContain:  "deleted",
		},
		{
			name:           "wrong HTTP method",
			method:         http.MethodPost,
			body:           models.DeleteShortRequest{Short: "SktLvItn1f"},
			expectedStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{ShortURLMaxLen: 6}
			mockRepo := &MockRepository{
				getFunc:    tt.mockGet,
				deleteFunc: tt.mockDelete,
			}

			handler := NewShortenerHandler(cfg, mockRepo)

			// delete uses path param
			shortParam := tt.body.Short
			req := httptest.NewRequest(tt.method, "/v1/urls/"+shortParam, nil)
			rc := chi.NewRouteContext()
			rc.URLParams.Add("short", shortParam)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))
			w := httptest.NewRecorder()

			handler.Delete(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Delete() status = %d, want %d", w.Code, tt.expectedStatus)
			}

			if tt.shouldContain != "" && !bytes.Contains(w.Body.Bytes(), []byte(tt.shouldContain)) {
				t.Errorf("Delete() response should contain %q, got %q", tt.shouldContain, w.Body.String())
			}
		})
	}
}

func TestHandleRedirectOrPreview(t *testing.T) {
	tests := []struct {
		name           string
		path           string
		mockGet        func(ctx context.Context, url string) (string, error)
		expectedStatus int
		checkResponse  func(string) bool
	}{
		{
			name: "redirect to original URL",
			path: "/abc123",
			mockGet: func(ctx context.Context, url string) (string, error) {
				return "https://example.com", nil
			},
			expectedStatus: http.StatusFound,
		},
		{
			name: "preview mode",
			path: "/!abc123",
			mockGet: func(ctx context.Context, url string) (string, error) {
				return "https://example.com", nil
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(body string) bool {
				return bytes.Contains([]byte(body), []byte("https://example.com"))
			},
		},
		{
			name:           "missing short URL",
			path:           "/",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "short URL not found",
			path: "/notfound",
			mockGet: func(ctx context.Context, url string) (string, error) {
				return "", nil
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{ShortURLMaxLen: 6}
			mockRepo := &MockRepository{
				getFunc: tt.mockGet,
			}

			handler := NewShortenerHandler(cfg, mockRepo)

			// extract short param from path (trim leading '/')
			shortParam := strings.TrimPrefix(tt.path, "/")
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rc := chi.NewRouteContext()
			if shortParam != "" && shortParam != "/" {
				rc.URLParams.Add("short", shortParam)
			}
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))
			w := httptest.NewRecorder()

			handler.RedirectOrPreview(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("HandleRedirectOrPreview() status = %d, want %d", w.Code, tt.expectedStatus)
			}

			if tt.checkResponse != nil && !tt.checkResponse(w.Body.String()) {
				t.Errorf("HandleRedirectOrPreview() response check failed: %q", w.Body.String())
			}
		})
	}
}
