package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/britinogn/ctemzjournal/pkg/pagination"
	"github.com/britinogn/ctemzjournal/pkg/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (h *ForecastJournal) Edit(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, 401, "unauthenticated")
		return
	}
	var req createForecastRequest
	if response.Decode(r, &req) != nil {
		response.Error(w, 400, "invalid body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Pair = strings.ToUpper(strings.TrimSpace(req.Pair))
	req.Reasoning = strings.TrimSpace(req.Reasoning)
	req.Confirmation = strings.TrimSpace(req.Confirmation)
	req.Invalidation = strings.TrimSpace(req.Invalidation)
	if req.Title == "" || utf8.RuneCountInString(req.Title) > 120 || !forecastPairPattern.MatchString(req.Pair) ||
		(req.Direction != "bullish" && req.Direction != "bearish" && req.Direction != "uncertain") ||
		!validForecastTimeframe(req.Timeframe) || req.ExpiresAt.IsZero() ||
		!validForecastText(req.Reasoning, true) || !validForecastText(req.Confirmation, false) ||
		!validForecastText(req.Invalidation, false) {
		response.Error(w, 400, "invalid forecast")
		return
	}
	entry, err := scanForecast(h.pool.QueryRow(r.Context(), `
		update public.forecast_journal set title=$3, pair=$4, direction=$5, timeframe=$6,
		reasoning=$7, confirmation=$8, invalidation=$9, expires_at=$10
		where user_id=$1 and id::text=$2 and moderation_status <> 'deleted'
		returning `+forecastColumns, uid, chi.URLParam(r, "id"), req.Title, req.Pair,
		req.Direction, req.Timeframe, req.Reasoning, req.Confirmation, req.Invalidation, req.ExpiresAt))
	if errors.Is(err, pgx.ErrNoRows) {
		response.Error(w, 404, "forecast not found")
		return
	}
	if err != nil {
		response.Error(w, 500, "could not edit forecast")
		return
	}
	response.JSON(w, 200, entry)
}

func (h *ForecastJournal) Visibility(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, 401, "unauthenticated")
		return
	}
	var req struct {
		Public *bool `json:"is_public"`
	}
	if response.Decode(r, &req) != nil || req.Public == nil {
		response.Error(w, 400, "invalid body")
		return
	}
	entry, err := scanForecast(h.pool.QueryRow(r.Context(), `
		update public.forecast_journal set is_public=$3,
		published_at=case when $3 and not is_public then now() else published_at end,
		title=case when title='' then pair || ' forecast' else title end
		where user_id=$1 and id::text=$2 and moderation_status <> 'deleted'
		returning `+forecastColumns, uid, chi.URLParam(r, "id"), *req.Public))
	if errors.Is(err, pgx.ErrNoRows) {
		response.Error(w, 404, "forecast not found")
		return
	}
	if err != nil {
		response.Error(w, 500, "could not change visibility")
		return
	}
	response.JSON(w, 200, entry)
}

type publicForecast struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	Pair         string     `json:"pair"`
	Direction    string     `json:"direction"`
	Timeframe    string     `json:"timeframe"`
	Reasoning    string     `json:"reasoning"`
	Confirmation string     `json:"confirmation"`
	Invalidation string     `json:"invalidation"`
	ExpiresAt    time.Time  `json:"expires_at"`
	PublishedAt  *time.Time `json:"published_at"`
	Publisher    string     `json:"publisher"`
	Avatar       string     `json:"avatar"`
	Images       []string   `json:"images"`
	CommentCount int        `json:"comment_count"`
}

func (h *ForecastJournal) imageURLs(r *http.Request, id string) ([]string, error) {
	rows, err := h.pool.Query(r.Context(), `select public_id from public.forecast_images where forecast_id::text=$1 order by created_at,id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	urls := make([]string, 0)
	for rows.Next() {
		var publicID string
		if err := rows.Scan(&publicID); err != nil {
			return nil, err
		}
		url, err := h.images.DeliveryURL(publicID)
		if err != nil {
			return nil, err
		}
		urls = append(urls, url)
	}
	return urls, rows.Err()
}

func (h *ForecastJournal) PublicList(w http.ResponseWriter, r *http.Request) {
	page := pagination.FromRequest(r)
	rows, err := h.pool.Query(r.Context(), `select id from public.forecast_journal
		where is_public and moderation_status='visible'
		order by published_at desc nulls last,id desc limit $1 offset $2`, page.Limit, page.Offset)
	if err != nil {
		response.Error(w, 500, "could not load forecasts")
		return
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			response.Error(w, 500, "could not load forecasts")
			return
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		response.Error(w, 500, "could not load forecasts")
		return
	}
	items := make([]publicForecast, 0, len(ids))
	for _, id := range ids {
		item, err := h.publicForecast(r, id)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			response.Error(w, 500, "could not load forecasts")
			return
		}
		items = append(items, item)
	}
	response.JSON(w, 200, items)
}

func (h *ForecastJournal) publicForecast(r *http.Request, id string) (publicForecast, error) {
	var item publicForecast
	err := h.pool.QueryRow(r.Context(), `select f.id, coalesce(nullif(f.title,''),f.pair || ' forecast'),
		f.pair,f.direction,f.timeframe,f.reasoning,f.confirmation,f.invalidation,f.expires_at,f.published_at,
		coalesce(p.display_name,'Trader'),coalesce(p.avatar_path,''),
		(select count(*) from public.forecast_comments c where c.forecast_id=f.id)
		from public.forecast_journal f join public.profiles p on p.id=f.user_id
		where f.id::text=$1 and f.is_public and f.moderation_status='visible' and p.status='active'`, id).
		Scan(&item.ID, &item.Title, &item.Pair, &item.Direction, &item.Timeframe, &item.Reasoning,
			&item.Confirmation, &item.Invalidation, &item.ExpiresAt, &item.PublishedAt, &item.Publisher, &item.Avatar, &item.CommentCount)
	if err != nil {
		return item, err
	}
	item.Images, err = h.imageURLs(r, id)
	return item, err
}

func (h *ForecastJournal) PublicGet(w http.ResponseWriter, r *http.Request) {
	item, err := h.publicForecast(r, chi.URLParam(r, "id"))
	if errors.Is(err, pgx.ErrNoRows) {
		response.Error(w, 404, "forecast not found")
		return
	}
	if err != nil {
		response.Error(w, 500, "could not load forecast")
		return
	}
	response.JSON(w, 200, item)
}

func (h *ForecastJournal) OwnerImages(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, 401, "unauthenticated")
		return
	}
	id := chi.URLParam(r, "id")
	var exists bool
	err := h.pool.QueryRow(r.Context(), `select exists(select 1 from public.forecast_journal where user_id=$1 and id::text=$2)`, uid, id).Scan(&exists)
	if err != nil || !exists {
		response.Error(w, 404, "forecast not found")
		return
	}
	rows, err := h.pool.Query(r.Context(), `select public_id from public.forecast_images where forecast_id::text=$1 order by created_at,id`, id)
	if err != nil {
		response.Error(w, 500, "could not load images")
		return
	}
	defer rows.Close()
	type image struct {
		PublicID string `json:"public_id"`
		URL      string `json:"url"`
	}
	images := make([]image, 0)
	for rows.Next() {
		var img image
		if rows.Scan(&img.PublicID) != nil {
			response.Error(w, 500, "could not load images")
			return
		}
		img.URL, err = h.images.DeliveryURL(img.PublicID)
		if err != nil {
			response.Error(w, 500, "could not load images")
			return
		}
		images = append(images, img)
	}
	if rows.Err() != nil {
		response.Error(w, 500, "could not load images")
		return
	}
	response.JSON(w, 200, images)
}

func (h *ForecastJournal) ForecastUpload(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, 401, "unauthenticated")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, 400, "invalid id")
		return
	}
	var count int
	err = h.pool.QueryRow(r.Context(), `select (select count(*) from public.forecast_images i where i.forecast_id=f.id)
		from public.forecast_journal f where f.id=$1 and f.user_id=$2 and f.moderation_status <> 'deleted'`, id, uid).Scan(&count)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Error(w, 404, "forecast not found")
		return
	}
	if err != nil || count >= 5 {
		response.Error(w, 400, "cannot add more images")
		return
	}
	sig, err := h.images.SignForecastUpload(uid.String(), id.String())
	if err != nil {
		response.Error(w, 503, "image upload unavailable")
		return
	}
	response.JSON(w, 200, sig)
}

func (h *ForecastJournal) ConfirmForecastImage(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, 401, "unauthenticated")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, 400, "invalid id")
		return
	}
	var req struct {
		PublicID string `json:"public_id"`
	}
	if response.Decode(r, &req) != nil || !strings.HasPrefix(req.PublicID, "forecast-images/"+uid.String()+"/"+id.String()+"/") {
		response.Error(w, 400, "invalid image")
		return
	}
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		response.Error(w, 500, "could not save image")
		return
	}
	defer tx.Rollback(r.Context())
	var locked string
	err = tx.QueryRow(r.Context(), `select id from public.forecast_journal where id=$1 and user_id=$2 and moderation_status <> 'deleted' for update`, id, uid).Scan(&locked)
	if err != nil {
		response.Error(w, 404, "forecast not found")
		return
	}
	var count int
	if tx.QueryRow(r.Context(), `select count(*) from public.forecast_images where forecast_id=$1`, id).Scan(&count) != nil || count >= 5 {
		response.Error(w, 400, "maximum five images")
		return
	}
	if _, err = tx.Exec(r.Context(), `insert into public.forecast_images(forecast_id,public_id) values($1,$2)`, id, req.PublicID); err != nil {
		response.Error(w, 400, "could not save image")
		return
	}
	if tx.Commit(r.Context()) != nil {
		response.Error(w, 500, "could not save image")
		return
	}
	response.JSON(w, 201, true)
}

func (h *ForecastJournal) RemoveForecastImage(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, 401, "unauthenticated")
		return
	}
	var publicID string
	err := h.pool.QueryRow(r.Context(), `delete from public.forecast_images i using public.forecast_journal f
		where i.forecast_id=f.id and f.user_id=$1 and f.id::text=$2 and i.public_id=$3 returning i.public_id`,
		uid, chi.URLParam(r, "id"), r.URL.Query().Get("public_id")).Scan(&publicID)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Error(w, 404, "image not found")
		return
	}
	if err != nil {
		response.Error(w, 500, "could not remove image")
		return
	}
	_ = h.images.Destroy(r.Context(), publicID)
	response.JSON(w, 200, true)
}

type forecastComment struct {
	ID        string    `json:"id"`
	ParentID  *string   `json:"parent_id"`
	AuthorID  string    `json:"author_id"`
	Author    string    `json:"author"`
	Avatar    string    `json:"avatar"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *ForecastJournal) Comments(w http.ResponseWriter, r *http.Request) {
	rows, err := h.pool.Query(r.Context(), `with roots as (
		select c.id from public.forecast_comments c join public.forecast_journal f on f.id=c.forecast_id
		where f.id::text=$1 and f.is_public and f.moderation_status='visible' and c.parent_id is null
		order by c.created_at,c.id limit 100
	) select c.id,c.parent_id,c.user_id,coalesce(p.display_name,'Trader'),coalesce(p.avatar_path,''),
		c.body,c.created_at from public.forecast_comments c
		join public.profiles p on p.id=c.user_id
		where c.id in (select id from roots) or c.parent_id in (select id from roots)
		order by c.created_at,c.id`, chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, 500, "could not load comments")
		return
	}
	defer rows.Close()
	items := make([]forecastComment, 0)
	for rows.Next() {
		var c forecastComment
		if rows.Scan(&c.ID, &c.ParentID, &c.AuthorID, &c.Author, &c.Avatar, &c.Body, &c.CreatedAt) != nil {
			response.Error(w, 500, "could not load comments")
			return
		}
		items = append(items, c)
	}
	if rows.Err() != nil {
		response.Error(w, 500, "could not load comments")
		return
	}
	response.JSON(w, 200, items)
}

func (h *ForecastJournal) AddComment(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, 401, "unauthenticated")
		return
	}
	var req struct {
		Body     string  `json:"body"`
		ParentID *string `json:"parent_id"`
	}
	if response.Decode(r, &req) != nil {
		response.Error(w, 400, "invalid body")
		return
	}
	req.Body = strings.TrimSpace(req.Body)
	if req.Body == "" || utf8.RuneCountInString(req.Body) > 2000 {
		response.Error(w, 400, "invalid comment")
		return
	}
	var id string
	err := h.pool.QueryRow(r.Context(), `insert into public.forecast_comments(forecast_id,user_id,body,parent_id)
		select f.id,$2,$3,case when $4::text is null then null else
		  (select c.id from public.forecast_comments c where c.id::text=$4 and c.forecast_id=f.id and c.parent_id is null)
		end from public.forecast_journal f
		where f.id::text=$1 and f.is_public and f.moderation_status='visible'
		  and ($4::text is null or exists(select 1 from public.forecast_comments c
		    where c.id::text=$4 and c.forecast_id=f.id and c.parent_id is null))
		returning id`, chi.URLParam(r, "id"), uid, req.Body, req.ParentID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Error(w, 404, "forecast not found")
		return
	}
	if err != nil {
		response.Error(w, 500, "could not save comment")
		return
	}
	response.JSON(w, 201, id)
}

func (h *ForecastJournal) DeleteComment(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDOf(r)
	if !ok {
		response.Error(w, 401, "unauthenticated")
		return
	}
	tag, err := h.pool.Exec(r.Context(), `delete from public.forecast_comments where user_id=$1 and id::text=$2 and forecast_id::text=$3`,
		uid, chi.URLParam(r, "commentId"), chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, 500, "could not delete comment")
		return
	}
	if tag.RowsAffected() == 0 {
		response.Error(w, 404, "comment not found")
		return
	}
	response.JSON(w, 200, true)
}

func (h *ForecastJournal) AdminList(w http.ResponseWriter, r *http.Request) {
	page := pagination.FromRequest(r)
	rows, err := h.pool.Query(r.Context(), `select f.id,coalesce(nullif(f.title,''),f.pair || ' forecast'),
		coalesce(p.display_name,'Trader'),f.is_public,f.moderation_status,f.created_at,f.reasoning
		from public.forecast_journal f join public.profiles p on p.id=f.user_id
		where f.is_public or f.moderation_status <> 'visible'
		order by f.created_at desc,f.id desc limit $1 offset $2`, page.Limit, page.Offset)
	if err != nil {
		response.Error(w, 500, "could not load forecasts")
		return
	}
	defer rows.Close()
	type item struct {
		ID               string    `json:"id"`
		Title            string    `json:"title"`
		Publisher        string    `json:"publisher"`
		IsPublic         bool      `json:"is_public"`
		ModerationStatus string    `json:"moderation_status"`
		CreatedAt        time.Time `json:"created_at"`
		Reasoning        string    `json:"reasoning"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var v item
		if rows.Scan(&v.ID, &v.Title, &v.Publisher, &v.IsPublic, &v.ModerationStatus, &v.CreatedAt, &v.Reasoning) != nil {
			response.Error(w, 500, "could not load forecasts")
			return
		}
		items = append(items, v)
	}
	if rows.Err() != nil {
		response.Error(w, 500, "could not load forecasts")
		return
	}
	response.JSON(w, 200, items)
}

func (h *ForecastJournal) Moderate(w http.ResponseWriter, r *http.Request) {
	adminID, ok := adminIDOf(r)
	if !ok {
		response.Error(w, 401, "unauthenticated")
		return
	}
	var req struct {
		Action string `json:"action"`
	}
	if response.Decode(r, &req) != nil {
		response.Error(w, 400, "invalid body")
		return
	}
	var status string
	switch req.Action {
	case "hide":
		status = "hidden"
	case "delete":
		status = "deleted"
	case "restore":
		status = "visible"
	default:
		response.Error(w, 400, "invalid action")
		return
	}
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		response.Error(w, 500, "could not moderate forecast")
		return
	}
	defer tx.Rollback(r.Context())
	var id string
	err = tx.QueryRow(r.Context(), `update public.forecast_journal set moderation_status=$2
		where id::text=$1 and (is_public or moderation_status <> 'visible') returning id`, chi.URLParam(r, "id"), status).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		response.Error(w, 404, "forecast not found")
		return
	}
	if err != nil {
		response.Error(w, 500, "could not moderate forecast")
		return
	}
	_, err = tx.Exec(r.Context(), `insert into public.audit_log(admin_id,action,target_type,target_id,meta)
		values($1,'forecast.moderate','forecast',$2,jsonb_build_object('action',$3::text))`, adminID, id, req.Action)
	if err != nil || tx.Commit(r.Context()) != nil {
		response.Error(w, 500, "could not moderate forecast")
		return
	}
	response.JSON(w, 200, true)
}
