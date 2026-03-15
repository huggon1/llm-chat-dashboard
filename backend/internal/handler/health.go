package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	summary, err := h.ingest.HealthSummary(r.Context())
	if err != nil {
		log.Printf("health summary error: %v", err)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"status":  "ok",
		"capture": summary,
	})
}
