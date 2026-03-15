package router

import (
	"net/http"
	"strings"
	"time"

	"llm-dashboard/internal/handler"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func New(h *handler.Handlers, corsOrigins string) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowOriginFunc: func(r *http.Request, origin string) bool {
			// Allow frontend, chrome extensions, and localhost
			return origin == corsOrigins ||
				strings.HasPrefix(origin, "chrome-extension://") ||
				strings.HasPrefix(origin, "http://localhost:")
		},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: false,
	}))

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", h.Health)
		r.Post("/capture", h.Capture)
		r.Post("/capture/raw", h.CaptureRaw)
		r.Post("/ingest/events", h.IngestEvents)

		r.Route("/conversations", func(r chi.Router) {
			r.Get("/", h.ListConversations)
			r.Get("/{id}", h.GetConversation)
		})

		r.Get("/search", h.Search)

		r.Route("/stats", func(r chi.Router) {
			r.Get("/overview", h.StatsOverview)
			r.Get("/usage", h.StatsUsage)
			r.Get("/models", h.StatsModels)
			r.Get("/platforms", h.StatsPlatforms)
			r.Get("/activity-hours", h.StatsActivityHours)
			r.Get("/keywords", h.StatsKeywords)
			r.Get("/highlights", h.StatsHighlights)
		})

		r.Route("/reports", func(r chi.Router) {
			r.Get("/", h.ListReports)
			r.Post("/generate", h.GenerateReport)
			r.Get("/{id}", h.GetReport)
			r.Get("/{id}/markdown", h.ExportReportMarkdown)
		})
	})

	return r
}
