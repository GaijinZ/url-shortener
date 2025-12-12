package router

import (
	"net/http"

	"url-shortener/internal/api/handler"

	"github.com/go-chi/chi/v5"
)

func SetupRoutes(h handler.Shortener) http.Handler {
	r := chi.NewRouter()

	r.Post("/v1/urls", h.Add)
	r.Put("/v1/urls/{short}", h.Update)
	r.Delete("/v1/urls/{short}", h.Delete)

	r.Get("/{short}", h.RedirectOrPreview)

	return r
}
