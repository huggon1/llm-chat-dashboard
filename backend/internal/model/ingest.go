package model

import (
	"encoding/json"
	"time"
)

const CurrentCaptureSchemaVersion = "v1"

type CaptureMethod string

const (
	CaptureMethodBrowserNetwork CaptureMethod = "browser_network"
	CaptureMethodDOMReconcile   CaptureMethod = "dom_reconcile"
	CaptureMethodLegacyCapture  CaptureMethod = "legacy_capture"
)

type BrowserMetadata struct {
	Name     string `json:"name,omitempty"`
	Version  string `json:"version,omitempty"`
	TargetID string `json:"target_id,omitempty"`
}

type DOMSnapshot struct {
	Title    string           `json:"title,omitempty"`
	Messages []CaptureMessage `json:"messages,omitempty"`
}

type NetworkCapturePayload struct {
	URL             string            `json:"url"`
	Method          string            `json:"method"`
	RequestHeaders  map[string]string `json:"request_headers,omitempty"`
	RequestBody     string            `json:"request_body,omitempty"`
	ResponseStatus  int               `json:"response_status,omitempty"`
	ResponseHeaders map[string]string `json:"response_headers,omitempty"`
	ResponseBody    string            `json:"response_body,omitempty"`
	MimeType        string            `json:"mime_type,omitempty"`
	ResourceType    string            `json:"resource_type,omitempty"`
}

type CaptureEventEnvelope struct {
	SchemaVersion   string          `json:"schema_version"`
	AgentID         string          `json:"agent_id"`
	Platform        string          `json:"platform"`
	CaptureMethod   string          `json:"capture_method"`
	SessionID       string          `json:"session_id"`
	ConversationKey string          `json:"conversation_key"`
	PageURL         string          `json:"page_url"`
	Title           string          `json:"title,omitempty"`
	CapturedAt      int64           `json:"captured_at"`
	Browser         BrowserMetadata `json:"browser,omitempty"`
	RawPayload      json.RawMessage `json:"raw_payload"`
	DOMSnapshot     *DOMSnapshot    `json:"dom_snapshot,omitempty"`
	ContentHash     string          `json:"content_hash"`
}

type IngestEventsResponse struct {
	Results []IngestEventResult `json:"results"`
}

type IngestEventResult struct {
	Status  string `json:"status"`
	EventID int64  `json:"event_id,omitempty"`
	Error   string `json:"error,omitempty"`
}

type StoredCaptureEvent struct {
	ID              int64
	Platform        string
	CaptureMethod   string
	ConversationKey string
	PageURL         string
	Title           string
	CapturedAt      time.Time
	RawPayload      []byte
	DOMSnapshotJSON []byte
}
