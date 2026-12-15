package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/britinogn/ctemzjournal/pkg/response"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxImportRows = 500

type TradeImportCheck struct {
	pool *pgxpool.Pool
}

func NewTradeImportCheck(pool *pgxpool.Pool) *TradeImportCheck {
	return &TradeImportCheck{pool: pool}
}

type tradeImportCheckRequest struct {
	AccountID string                `json:"account_id"`
	Rows      []tradeImportCheckRow `json:"rows"`
}

type tradeImportCheckRow struct {
	Line      int      `json:"line"`
	Pair      string   `json:"pair"`
	Direction string   `json:"direction"`
	OpenedAt  string   `json:"opened_at"`
	Entry     *float64 `json:"entry"`
}

type tradeImportMatch struct {
	Line  int  `json:"line"`
	Match bool `json:"match"`
}

func (h *TradeImportCheck) Check(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	var req tradeImportCheckRequest
	if err := response.Decode(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	accountID, err := uuid.Parse(req.AccountID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid account_id")
		return
	}
	if len(req.Rows) == 0 || len(req.Rows) > maxImportRows {
		response.Error(w, http.StatusBadRequest, "rows must contain between 1 and 500 trades")
		return
	}
	var ownsAccount bool
	if err := h.pool.QueryRow(r.Context(), `
		select exists(select 1 from public.accounts where id = $1 and user_id = $2)`, accountID, uid,
	).Scan(&ownsAccount); err != nil {
		response.Error(w, http.StatusInternalServerError, "could not check import duplicates")
		return
	}
	if !ownsAccount {
		response.Error(w, http.StatusNotFound, "account not found")
		return
	}
	for _, row := range req.Rows {
		if row.Line < 1 || strings.TrimSpace(row.Pair) == "" || (row.Direction != "long" && row.Direction != "short") {
			response.Error(w, http.StatusBadRequest, "invalid trade row")
			return
		}
		if _, err := time.Parse(time.RFC3339, row.OpenedAt); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid opened_at in trade row")
			return
		}
	}
	rowsJSON, err := json.Marshal(req.Rows)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid trade rows")
		return
	}
	rows, err := h.pool.Query(r.Context(), `
		select i.line,
		       exists (
		         select 1 from public.trades t
		         where t.user_id = $1 and t.account_id = $2
		           and upper(replace(t.pair, ' ', '')) = upper(replace(i.pair, ' ', ''))
		           and t.direction = i.direction
		           and t.opened_at = i.opened_at
		           and t.entry is not distinct from i.entry
	       ) as match
		from jsonb_to_recordset($3::jsonb) as i(
		  line integer, pair text, direction text, opened_at timestamptz, entry numeric
	)`, uid, accountID, string(rowsJSON))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not check import duplicates")
		return
	}
	defer rows.Close()
	matches := make([]tradeImportMatch, 0)
	for rows.Next() {
		var item tradeImportMatch
		if err := rows.Scan(&item.Line, &item.Match); err != nil {
			response.Error(w, http.StatusInternalServerError, "could not check import duplicates")
			return
		}
		matches = append(matches, item)
	}
	if err := rows.Err(); err != nil {
		response.Error(w, http.StatusInternalServerError, "could not check import duplicates")
		return
	}
	response.JSON(w, http.StatusOK, matches)
}
