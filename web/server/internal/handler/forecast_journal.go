package handler

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	infra "github.com/britinogn/ctemzjournal/internal/cloudinary"
	"github.com/britinogn/ctemzjournal/pkg/pagination"
	"github.com/britinogn/ctemzjournal/pkg/response"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ForecastJournal struct {
	pool   *pgxpool.Pool
	images *infra.Client
}

func NewForecastJournal(pool *pgxpool.Pool, images *infra.Client) *ForecastJournal {
	return &ForecastJournal{pool: pool, images: images}
}

type forecastEntry struct {
	Title            string     `json:"title"`
	IsPublic         bool       `json:"is_public"`
	ModerationStatus string     `json:"moderation_status"`
	PublishedAt      *time.Time `json:"published_at"`
	ID               string     `json:"id"`
	Pair             string     `json:"pair"`
	Direction        string     `json:"direction"`
	Timeframe        string     `json:"timeframe"`
	Reasoning        string     `json:"reasoning"`
	Confirmation     string     `json:"confirmation"`
	Invalidation     string     `json:"invalidation"`
	ExpiresAt        time.Time  `json:"expires_at"`
	Outcome          *string    `json:"outcome"`
	ReviewNotes      string     `json:"review_notes"`
	ReviewedAt       *time.Time `json:"reviewed_at"`
	CreatedAt        time.Time  `json:"created_at"`
	Status           string     `json:"status"`
}

const forecastColumns = `title, is_public, moderation_status, published_at, id, pair, direction, timeframe, reasoning, confirmation,
	invalidation, expires_at, outcome, review_notes, reviewed_at, created_at,
	case when reviewed_at is not null then 'reviewed'
	     when expires_at <= now() then 'awaiting_review' else 'active' end`

func scanForecast(row pgx.Row) (forecastEntry, error) {
	var entry forecastEntry
	err := row.Scan(&entry.Title, &entry.IsPublic, &entry.ModerationStatus, &entry.PublishedAt,
		&entry.ID, &entry.Pair, &entry.Direction, &entry.Timeframe,
		&entry.Reasoning, &entry.Confirmation, &entry.Invalidation, &entry.ExpiresAt,
		&entry.Outcome, &entry.ReviewNotes, &entry.ReviewedAt, &entry.CreatedAt, &entry.Status)
	return entry, err
}

var forecastPairPattern = regexp.MustCompile(`^[A-Z0-9]{2,10}/[A-Z0-9]{2,10}$`)

func validForecastTimeframe(value string) bool {
	switch value {
	case "M15", "H1", "H4", "D1", "W1":
		return true
	}
	return false
}

func validForecastText(value string, required bool) bool {
	return (!required || value != "") && utf8.RuneCountInString(value) <= 5000
}

func (h *ForecastJournal) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	status := r.URL.Query().Get("status")
	switch status {
	case "", "active", "awaiting_review", "reviewed":
	default:
		response.Error(w, http.StatusBadRequest, "invalid status")
		return
	}
	pair := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("pair")))
	if pair != "" && !forecastPairPattern.MatchString(pair) {
		response.Error(w, http.StatusBadRequest, "invalid market pair")
		return
	}
	timeframe := r.URL.Query().Get("timeframe")
	if timeframe != "" && !validForecastTimeframe(timeframe) {
		response.Error(w, http.StatusBadRequest, "invalid timeframe")
		return
	}
	page := pagination.FromRequest(r)
	rows, err := h.pool.Query(r.Context(), `
		select `+forecastColumns+` from public.forecast_journal
		where user_id = $1 and ($2 = '' or pair = $2)
		  and ($3 = '' or timeframe = $3)
		  and ($4 = '' or
		    ($4 = 'reviewed' and reviewed_at is not null) or
		    ($4 = 'awaiting_review' and reviewed_at is null and expires_at <= now()) or
		    ($4 = 'active' and reviewed_at is null and expires_at > now()))
		order by created_at desc, id desc limit $5 offset $6`,
		uid, pair, timeframe, status, page.Limit, page.Offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load forecasts")
		return
	}
	defer rows.Close()
	entries := make([]forecastEntry, 0)
	for rows.Next() {
		entry, err := scanForecast(rows)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "could not load forecasts")
			return
		}
		entries = append(entries, entry)
	}
	if rows.Err() != nil {
		response.Error(w, http.StatusInternalServerError, "could not load forecasts")
		return
	}
	response.JSON(w, http.StatusOK, entries)
}

type createForecastRequest struct {
	Title        string    `json:"title"`
	Pair         string    `json:"pair"`
	Direction    string    `json:"direction"`
	Timeframe    string    `json:"timeframe"`
	Reasoning    string    `json:"reasoning"`
	Confirmation string    `json:"confirmation"`
	Invalidation string    `json:"invalidation"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func (h *ForecastJournal) Create(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	var req createForecastRequest
	if response.Decode(r, &req) != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	req.Pair = strings.ToUpper(strings.TrimSpace(req.Pair))
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		req.Title = req.Pair + " forecast"
	}
	req.Reasoning = strings.TrimSpace(req.Reasoning)
	req.Confirmation = strings.TrimSpace(req.Confirmation)
	req.Invalidation = strings.TrimSpace(req.Invalidation)
	if utf8.RuneCountInString(req.Title) > 120 || !forecastPairPattern.MatchString(req.Pair) ||
		(req.Direction != "bullish" && req.Direction != "bearish" && req.Direction != "uncertain") ||
		!validForecastTimeframe(req.Timeframe) || !req.ExpiresAt.After(time.Now()) ||
		!validForecastText(req.Reasoning, true) || !validForecastText(req.Confirmation, false) ||
		!validForecastText(req.Invalidation, false) {
		response.Error(w, http.StatusBadRequest, "check the market, direction, timeframe, expiry and notes")
		return
	}
	entry, err := scanForecast(h.pool.QueryRow(r.Context(), `
		insert into public.forecast_journal
		  (user_id, pair, direction, timeframe, reasoning, confirmation, invalidation, expires_at, title)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9) returning `+forecastColumns,
		uid, req.Pair, req.Direction, req.Timeframe, req.Reasoning, req.Confirmation,
		req.Invalidation, req.ExpiresAt, req.Title))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not save forecast")
		return
	}
	response.JSON(w, http.StatusCreated, entry)
}

func (h *ForecastJournal) Review(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	var req struct {
		Outcome string `json:"outcome"`
		Notes   string `json:"notes"`
	}
	if response.Decode(r, &req) != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	req.Notes = strings.TrimSpace(req.Notes)
	if (req.Outcome != "matched" && req.Outcome != "invalidated" && req.Outcome != "mixed") ||
		!validForecastText(req.Notes, true) {
		response.Error(w, http.StatusBadRequest, "choose an outcome and write review notes")
		return
	}
	entry, err := scanForecast(h.pool.QueryRow(r.Context(), `
		update public.forecast_journal set outcome = $3, review_notes = $4, reviewed_at = now()
		where user_id = $1 and id::text = $2 and expires_at <= now() and reviewed_at is null
		returning `+forecastColumns, uid, chi.URLParam(r, "id"), req.Outcome, req.Notes))
	if errors.Is(err, pgx.ErrNoRows) {
		response.Error(w, http.StatusConflict, "forecast is unavailable or cannot be reviewed yet")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not save forecast review")
		return
	}
	response.JSON(w, http.StatusOK, entry)
}
