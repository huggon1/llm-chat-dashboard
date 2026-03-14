package handler

import (
	"net/http"
	"time"
)

func (h *Handlers) StatsOverview(w http.ResponseWriter, r *http.Request) {
	overview, err := h.stats.GetOverview(r.Context())
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, overview)
}

func (h *Handlers) StatsUsage(w http.ResponseWriter, r *http.Request) {
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	to := time.Now()
	from := to.AddDate(0, -3, 0) // default: last 3 months

	if fromStr != "" {
		if t, err := time.Parse("2006-01-02", fromStr); err == nil {
			from = t
		}
	}
	if toStr != "" {
		if t, err := time.Parse("2006-01-02", toStr); err == nil {
			to = t
		}
	}

	points, err := h.stats.GetUsage(r.Context(), from, to)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, points)
}

func (h *Handlers) StatsModels(w http.ResponseWriter, r *http.Request) {
	models, err := h.stats.GetModelDistribution(r.Context())
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, models)
}
