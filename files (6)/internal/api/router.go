package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"example.com/crm/internal/auth"
	"example.com/crm/internal/repository"
)

type RouterDeps struct {
	DB     *pgxpool.Pool
	Repos  repository.Repositories
	Auth   auth.Service
	Logger *zap.Logger
}

func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	// middlewares
	r.Use(JSONMiddleware)
	r.Use(LoggingMiddleware(deps.Logger))

	// public
	r.Post("/api/v1/auth/login", LoginHandler(deps))
	r.Post("/api/v1/auth/refresh", RefreshHandler(deps))

	// webhook receive (public endpoint)
	r.Post("/api/v1/webhooks/receive", WebhookReceiveHandler(deps))

	// protected routes
	r.Group(func(r chi.Router) {
		r.Use(auth.JWTAuthMiddleware(deps.Auth))
		r.Mount("/api/v1", protectedRoutes(deps))
	})

	return r
}

func protectedRoutes(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	// users & teams
	r.Get("/users", ListUsersHandler(deps))
	r.Post("/users", CreateUserHandler(deps))
	r.Route("/users/{userID}", func(r chi.Router) {
		r.Get("/", GetUserHandler(deps))
		r.Put("/", UpdateUserHandler(deps))
		r.Delete("/", DeleteUserHandler(deps))
	})

	// leads
	r.Get("/leads", ListLeadsHandler(deps))
	r.Post("/leads", CreateLeadHandler(deps))
	r.Route("/leads/{leadID}", func(r chi.Router) {
		r.Get("/", GetLeadHandler(deps))
		r.Put("/", UpdateLeadHandler(deps))
		r.Delete("/", DeleteLeadHandler(deps))
		r.Get("/activities", ListLeadActivitiesHandler(deps))
		r.Post("/followups", CreateFollowupHandler(deps))
	})

	// followups, scoring, analytics, webhooks, etc - placeholders
	r.Get("/analytics/overview", AnalyticsOverviewHandler(deps))
	r.Get("/lead-scores/{leadID}", GetLeadScoreHandler(deps))

	return r
}

// JSONMiddleware, LoggingMiddleware, and handler skeletons should be implemented in handlers package.