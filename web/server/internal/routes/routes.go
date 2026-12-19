package routes

import (
	"log"

	"github.com/britinogn/ctemzjournal/config"
	infra "github.com/britinogn/ctemzjournal/internal/cloudinary"
	sqlc "github.com/britinogn/ctemzjournal/internal/db/sqlc"
	"github.com/britinogn/ctemzjournal/internal/handler"
	"github.com/britinogn/ctemzjournal/internal/middleware"
	"github.com/britinogn/ctemzjournal/internal/rates"
	"github.com/britinogn/ctemzjournal/internal/repository"
	"github.com/britinogn/ctemzjournal/internal/service"
	"github.com/go-chi/chi/v5"
	chiMW "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Deps wires everything the router needs.
type Deps struct {
	Config  *config.Config
	Pool    *pgxpool.Pool
	Queries *sqlc.Queries
	Auth    *middleware.Auth // nil when SUPABASE_JWKS_URL is unset (local boot)
	Rates   *rates.Service   // may be nil in tests; /public/rates then serves empty+stale
}

// New builds the chi router: CORS, logging, health, public home-page routes,
// then (with DB + JWKS) the authenticated dashboard group and admin routes.
func New(d Deps) chi.Router {
	r := chi.NewRouter()
	r.Use(chiMW.RequestID)
	r.Use(chiMW.RealIP)
	r.Use(chiMW.Logger)
	r.Use(chiMW.Recoverer)
	r.Use(middleware.CORS(d.Config.AllowedOrigins()))

	if d.Auth != nil && d.Queries != nil {
		r.Use(middleware.NewMaintenance(d.Queries, d.Auth.Keyfunc()).RequireAvailable)
	}

	MountHealth(r)

	cld, err := infra.New(d.Config.CloudinaryCloudName, d.Config.CloudinaryAPIKey, d.Config.CloudinaryAPISecret)
	if err != nil {
		log.Printf("cloudinary disabled: %v", err)
		cld = &infra.Client{}
	}

	if d.Queries != nil {
		MountPublic(r, handler.NewPublic(service.NewPublic(
			repository.NewSiteSettings(d.Queries),
			d.Queries,
			repository.NewTradeImages(d.Queries),
			cld,
			d.Rates,
			d.Config.SupabaseURL,
		)))
	}

	if d.Auth == nil {
		return r
	}

	profiles := repository.NewProfiles(d.Queries)
	authRepo := repository.NewAuth(d.Pool)

	meHandler := handler.NewMe(service.NewMe(profiles))
	authHandler := handler.NewAuth(service.NewAuth(authRepo, profiles))
	accountsSvc := service.NewAccounts(repository.NewAccounts(d.Queries))
	accountsHandler := handler.NewAccounts(accountsSvc)
	setupsHandler := handler.NewSetups(service.NewSetups(repository.NewSetups(d.Queries)))
	tagsHandler := handler.NewTags(service.NewTags(repository.NewTags(d.Queries)))
	tradesRepo := repository.NewTrades(d.Queries)
	imagesRepo := repository.NewTradeImages(d.Queries)
	imagesSvc := service.NewImages(tradesRepo, imagesRepo, cld)
	tradesSvc := service.NewTrades(
		tradesRepo,
		repository.NewTradeTags(d.Queries),
		repository.NewAccounts(d.Queries),
		repository.NewSetups(d.Queries),
		repository.NewTags(d.Queries),
		d.Queries,
	)
	tradesHandler := handler.NewTrades(tradesSvc, imagesSvc)
	imagesHandler := handler.NewImages(imagesSvc)
	exportHandler := handler.NewExport(tradesSvc, service.NewPDFExporter(
		tradesSvc,
		repository.NewTradeTags(d.Queries),
		repository.NewSetups(d.Queries),
		repository.NewSiteSettings(d.Queries),
		d.Config.SupabaseURL,
	))
	statsSvc := service.NewStats(
		repository.NewStats(d.Queries),
		profiles,
		repository.NewSetups(d.Queries),
		tradesRepo,
	)
	statsHandler := handler.NewStats(statsSvc)
	dashboardHandler := handler.NewDashboard(service.NewDashboard(
		profiles,
		accountsSvc,
		statsSvc,
		tradesRepo,
	))
	adminHandler := handler.NewAdmin(service.NewAdmin(
		profiles,
		tradesRepo,
		repository.NewSiteSettings(d.Queries),
		repository.NewAuditLog(d.Queries),
		d.Queries,
	))

	MountDashboard(r, DashboardDeps{
		Me:        meHandler,
		Dashboard: dashboardHandler,
		Accounts:  accountsHandler,
		Setups:    setupsHandler,
		Tags:      tagsHandler,
		Trades:    tradesHandler,
		Export:    exportHandler,
		Images:    imagesHandler,
		Stats:     statsHandler,
		Auth:      d.Auth,
	}, authHandler)
	MountAdmin(r, adminHandler, d.Auth)
	if d.Pool != nil {
		MountWeeklyReviews(r, handler.NewWeeklyReviews(d.Pool), d.Auth)
		MountForecastJournal(r, handler.NewForecastJournal(d.Pool, cld), d.Auth)
		MountTradeImportCheck(r, handler.NewTradeImportCheck(d.Pool), d.Auth)
	}

	return r
}
