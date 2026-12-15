package routes

import (
	"github.com/britinogn/ctemzjournal/internal/handler"
	"github.com/britinogn/ctemzjournal/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func MountWeeklyReviews(r chi.Router, h *handler.WeeklyReviews, auth *middleware.Auth) {
	r.Route("/weekly-reviews", func(r chi.Router) {
		r.Use(auth.Middleware)
		r.Get("/", h.List)
		r.Get("/{week}", h.Get)
		r.Put("/", h.Save)
	})
}
