package handler

import "net/http"

func (h *Handlers) StatsOverview(w http.ResponseWriter, r *http.Request) {
	filters, err := parseConversationFilters(r)
	if err != nil {
		http.Error(w, "invalid filters", http.StatusBadRequest)
		return
	}

	overview, err := h.stats.GetOverview(r.Context(), filters)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, overview)
}

func (h *Handlers) StatsUsage(w http.ResponseWriter, r *http.Request) {
	filters, err := parseConversationFilters(r)
	if err != nil {
		http.Error(w, "invalid filters", http.StatusBadRequest)
		return
	}

	points, err := h.stats.GetUsage(r.Context(), filters, r.URL.Query().Get("granularity"))
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, points)
}

func (h *Handlers) StatsModels(w http.ResponseWriter, r *http.Request) {
	filters, err := parseConversationFilters(r)
	if err != nil {
		http.Error(w, "invalid filters", http.StatusBadRequest)
		return
	}

	models, err := h.stats.GetModelDistribution(r.Context(), filters)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, models)
}

func (h *Handlers) StatsPlatforms(w http.ResponseWriter, r *http.Request) {
	filters, err := parseConversationFilters(r)
	if err != nil {
		http.Error(w, "invalid filters", http.StatusBadRequest)
		return
	}

	platforms, err := h.stats.GetPlatformDistribution(r.Context(), filters)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, platforms)
}

func (h *Handlers) StatsActivityHours(w http.ResponseWriter, r *http.Request) {
	filters, err := parseConversationFilters(r)
	if err != nil {
		http.Error(w, "invalid filters", http.StatusBadRequest)
		return
	}

	hours, err := h.stats.GetActivityHours(r.Context(), filters)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, hours)
}

func (h *Handlers) StatsKeywords(w http.ResponseWriter, r *http.Request) {
	filters, err := parseConversationFilters(r)
	if err != nil {
		http.Error(w, "invalid filters", http.StatusBadRequest)
		return
	}

	keywords, err := h.stats.GetKeywords(r.Context(), filters, r.URL.Query().Get("role"), queryInt(r, "limit", 12))
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, keywords)
}

func (h *Handlers) StatsHighlights(w http.ResponseWriter, r *http.Request) {
	filters, err := parseConversationFilters(r)
	if err != nil {
		http.Error(w, "invalid filters", http.StatusBadRequest)
		return
	}

	highlights, err := h.stats.GetHighlights(r.Context(), filters)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, highlights)
}
