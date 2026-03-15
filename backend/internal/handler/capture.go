package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"llm-dashboard/internal/model"
)

func (h *Handlers) Capture(w http.ResponseWriter, r *http.Request) {
	var req model.CaptureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.ConversationID == "" {
		http.Error(w, "conversation_id is required", http.StatusBadRequest)
		return
	}

	result, err := h.ingest.IngestLegacyCapture(r.Context(), &req)
	if err != nil {
		log.Printf("capture compatibility error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, result)
}

func (h *Handlers) CaptureRaw(w http.ResponseWriter, r *http.Request) {
	var req model.RawCaptureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	result, err := h.ingest.IngestLegacyRawCapture(r.Context(), &req)
	if err != nil {
		log.Printf("raw capture compatibility error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, result)
}

func (h *Handlers) IngestEvents(w http.ResponseWriter, r *http.Request) {
	var events []model.CaptureEventEnvelope
	if err := json.NewDecoder(r.Body).Decode(&events); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if len(events) == 0 {
		http.Error(w, "at least one event is required", http.StatusBadRequest)
		return
	}

	result, err := h.ingest.IngestEvents(r.Context(), events)
	if err != nil {
		log.Printf("ingest error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, result)
}
