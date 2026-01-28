package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"time"
)

const (
	csrfTokenLength = 32
	csrfCookieName  = "csrf-token"
	csrfHeaderName  = "X-CSRF-Token"
)

// CSRFMiddleware implements CSRF protection for state-changing operations
type CSRFMiddleware struct {
	secureCookie bool
}

// NewCSRFMiddleware creates a new CSRF middleware
func NewCSRFMiddleware(secureCookie bool) *CSRFMiddleware {
	return &CSRFMiddleware{
		secureCookie: secureCookie,
	}
}

// generateToken creates a random CSRF token
func generateToken() (string, error) {
	b := make([]byte, csrfTokenLength)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(b), nil
}

// Middleware applies CSRF protection to POST, PUT, DELETE requests
func (cm *CSRFMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, _ := generateToken()

		// For GET requests, set CSRF token in cookie and response header
		if r.Method == http.MethodGet {
			http.SetCookie(w, &http.Cookie{
				Name:     csrfCookieName,
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				Secure:   cm.secureCookie,
				SameSite: http.SameSiteStrictMode,
				MaxAge:   int(time.Hour.Seconds()),
			})
			w.Header().Set(csrfHeaderName, token)
			next.ServeHTTP(w, r)
			return
		}

		// For state-changing requests, verify CSRF token
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodDelete {
			// Get token from request header
			requestToken := r.Header.Get(csrfHeaderName)
			if requestToken == "" {
				http.Error(w, "CSRF token missing", http.StatusForbidden)
				return
			}

			// Get token from cookie
			cookie, err := r.Cookie(csrfCookieName)
			if err != nil {
				http.Error(w, "CSRF cookie missing", http.StatusForbidden)
				return
			}

			// Compare tokens
			if requestToken != cookie.Value {
				http.Error(w, "CSRF token invalid", http.StatusForbidden)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
