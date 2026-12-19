package routes

import (
	"github.com/britinogn/ctemzjournal/internal/handler"
	"github.com/britinogn/ctemzjournal/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func MountForecastJournal(r chi.Router, h *handler.ForecastJournal, auth *middleware.Auth) {
	r.Get("/public/forecasts", h.PublicList)
	r.Get("/public/forecasts/{id}", h.PublicGet)
	r.Get("/public/forecasts/{id}/comments", h.Comments)
	r.With(auth.Middleware).Post("/forecasts/{id}/comments", h.AddComment)
	r.With(auth.Middleware).Delete("/forecasts/{id}/comments/{commentId}", h.DeleteComment)
	r.With(auth.Middleware, middleware.RequireRole("admin")).Get("/admin/forecasts", h.AdminList)
	r.With(auth.Middleware, middleware.RequireRole("admin")).Patch("/admin/forecasts/{id}", h.Moderate)
	r.Route("/forecast-journal", func(r chi.Router) {
		r.Use(auth.Middleware)
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Patch("/{id}/review", h.Review)
		r.Put("/{id}", h.Edit)
		r.Patch("/{id}/visibility", h.Visibility)
		r.Get("/{id}/images", h.OwnerImages)
		r.Post("/{id}/images/upload-signature", h.ForecastUpload)
		r.Post("/{id}/images", h.ConfirmForecastImage)
		r.Delete("/{id}/images", h.RemoveForecastImage)
	})
}
