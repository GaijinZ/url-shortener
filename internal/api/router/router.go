package router

import (
	"log"
	"net/http"
	"os"

	"url-shortener/internal/api/config"
	"url-shortener/internal/api/handler"
	"url-shortener/internal/api/middleware"

	"github.com/go-chi/chi/v5"
)

func SetupRoutes(h handler.Shortener) http.Handler {
	r := chi.NewRouter()

	// Initialize middleware
	rateLimiter := middleware.NewRateLimiter(config.RateLimitPerSecond)
	csrfMiddleware := middleware.NewCSRFMiddleware(true) // true = secure cookies for HTTPS
	logger := log.New(os.Stdout, "", log.LstdFlags)
	securityLogger := middleware.NewSecurityLogger(logger)

	// Apply global middleware in order
	r.Use(rateLimiter.RateLimit)     // Rate limiting (outermost)
	r.Use(securityLogger.Middleware) // Security logging
	r.Use(csrfMiddleware.Middleware) // CSRF protection

	// Routes
	r.Post("/v1/urls", h.Add)
	r.Put("/v1/urls/{short}", h.Update)
	r.Delete("/v1/urls/{short}", h.Delete)

	r.Get("/{short}", h.RedirectOrPreview)

	return r
}
