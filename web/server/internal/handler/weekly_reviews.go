package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/britinogn/ctemzjournal/pkg/response"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxReviewFieldLength = 5000

type WeeklyReviews struct {
	pool *pgxpool.Pool
}

func NewWeeklyReviews(pool *pgxpool.Pool) *WeeklyReviews {
	return &WeeklyReviews{pool: pool}
}

type weeklyReview struct {
	WeekStart    string    `json:"week_start"`
	Wins         string    `json:"wins"`
	Improvements string    `json:"improvements"`
	Focus        string    `json:"focus"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (h *WeeklyReviews) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	rows, err := h.pool.Query(r.Context(), `
		select week_start, wins, improvements, focus, created_at, updated_at
		from public.weekly_reviews where user_id = $1
		order by week_start desc limit 52`, uid)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load weekly reviews")
		return
	}
	defer rows.Close()
	reviews := make([]weeklyReview, 0)
	for rows.Next() {
		var item weeklyReview
		var start time.Time
		if err := rows.Scan(&start, &item.Wins, &item.Improvements, &item.Focus, &item.CreatedAt, &item.UpdatedAt); err != nil {
			response.Error(w, http.StatusInternalServerError, "could not load weekly reviews")
			return
		}
		item.WeekStart = start.Format("2006-01-02")
		reviews = append(reviews, item)
	}
	if err := rows.Err(); err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load weekly reviews")
		return
	}
	response.JSON(w, http.StatusOK, reviews)
}

type saveWeeklyReviewRequest struct {
	WeekStart    string `json:"week_start"`
	Wins         string `json:"wins"`
	Improvements string `json:"improvements"`
	Focus        string `json:"focus"`
}

func (h *WeeklyReviews) Save(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	var req saveWeeklyReviewRequest
	if err := response.Decode(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	week, err := time.Parse("2006-01-02", req.WeekStart)
	if err != nil || week.Weekday() != time.Monday {
		response.Error(w, http.StatusBadRequest, "week_start must be a Monday date")
		return
	}
	req.Wins = strings.TrimSpace(req.Wins)
	req.Improvements = strings.TrimSpace(req.Improvements)
	req.Focus = strings.TrimSpace(req.Focus)
	if req.Wins == "" && req.Improvements == "" && req.Focus == "" {
		response.Error(w, http.StatusBadRequest, "write something before saving")
		return
	}
	if utf8.RuneCountInString(req.Wins) > maxReviewFieldLength || utf8.RuneCountInString(req.Improvements) > maxReviewFieldLength || utf8.RuneCountInString(req.Focus) > maxReviewFieldLength {
		response.Error(w, http.StatusBadRequest, "each answer must be 5000 characters or fewer")
		return
	}
	var item weeklyReview
	var start time.Time
	err = h.pool.QueryRow(r.Context(), `
		insert into public.weekly_reviews (user_id, week_start, wins, improvements, focus)
		values ($1, $2, $3, $4, $5)
		on conflict (user_id, week_start) do update set
		wins = excluded.wins, improvements = excluded.improvements, focus = excluded.focus
		returning week_start, wins, improvements, focus, created_at, updated_at`,
		uid, week, req.Wins, req.Improvements, req.Focus,
	).Scan(&start, &item.Wins, &item.Improvements, &item.Focus, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not save weekly review")
		return
	}
	item.WeekStart = start.Format("2006-01-02")
	response.JSON(w, http.StatusOK, item)
}

func (h *WeeklyReviews) Get(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	week, err := time.Parse("2006-01-02", chi.URLParam(r, "week"))
	if err != nil || week.Weekday() != time.Monday {
		response.Error(w, http.StatusBadRequest, "week must be a Monday date")
		return
	}
	var item weeklyReview
	var start time.Time
	err = h.pool.QueryRow(r.Context(), `
		select week_start, wins, improvements, focus, created_at, updated_at
		from public.weekly_reviews where user_id = $1 and week_start = $2`, uid, week,
	).Scan(&start, &item.Wins, &item.Improvements, &item.Focus, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(w, http.StatusNotFound, "weekly review not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "could not load weekly review")
		return
	}
	item.WeekStart = start.Format("2006-01-02")
	response.JSON(w, http.StatusOK, item)
}
