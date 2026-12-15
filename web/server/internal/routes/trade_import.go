package routes

import (
	"github.com/britinogn/ctemzjournal/internal/handler"
	"github.com/britinogn/ctemzjournal/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func MountTradeImportCheck(r chi.Router, h *handler.TradeImportCheck, auth *middleware.Auth) {
	r.With(auth.Middleware).Post("/trades/import-check", h.Check)
}
