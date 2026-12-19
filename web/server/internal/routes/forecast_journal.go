package routes

import (
	"github.com/britinogn/ctemzjournal/internal/handler"
	"github.com/britinogn/ctemzjournal/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func MountForecastJournal(r chi.Router, h *handler.ForecastJournal, auth *middleware.Auth) {
	r.Route("/forecast-journal", func(r chi.Router) {
		r.Use(auth.Middleware)
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Patch("/{id}/review", h.Review)
	})
}
