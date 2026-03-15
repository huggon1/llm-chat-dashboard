package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"llm-dashboard/internal/model"
	"llm-dashboard/internal/service"

	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListReports(w http.ResponseWriter, r *http.Request) {
	reports, err := h.report.List(r.Context())
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, reports)
}

func (h *Handlers) GetReport(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	report, err := h.report.Get(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	writeJSON(w, report)
}

func (h *Handlers) GenerateReport(w http.ResponseWriter, r *http.Request) {
	var req model.GenerateReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	report, err := h.report.Generate(r.Context(), req)
	if err != nil {
		var validationErr service.ValidationError
		if errors.As(err, &validationErr) {
			http.Error(w, validationErr.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "failed to generate report", http.StatusInternalServerError)
		return
	}
	writeJSON(w, report)
}

func (h *Handlers) ExportReportMarkdown(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	report, err := h.report.Get(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=report-"+strconv.FormatInt(report.ID, 10)+".md")
	_, _ = w.Write([]byte(report.Markdown))
}
