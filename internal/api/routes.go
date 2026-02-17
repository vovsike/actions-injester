package api

import (
	"actions-injester/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// NewRouter creates a chi router with all middleware and routes wired up.
func NewRouter(s store.Store, authToken string) *chi.Mux {
	h := &Handler{Store: s}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Route("/api/v1", func(r chi.Router) {
		// Authenticated endpoint
		r.With(BearerAuth(authToken)).Post("/workflow-status", h.PostWorkflowStatus)

		// Public endpoints
		r.Get("/dashboard", h.GetDashboard)
		r.Get("/runs", h.GetRuns)
		r.Get("/healthz", h.GetHealthz)
	})

	return r
}
