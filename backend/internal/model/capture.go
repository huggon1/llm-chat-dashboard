package model

import "encoding/json"

type CaptureRequest struct {
	Platform       string           `json:"platform"`
	ConversationID string           `json:"conversation_id"`
	Title          string           `json:"title"`
	Messages       []CaptureMessage `json:"messages"`
	Snapshot       bool             `json:"-"`
}

type CaptureMessage struct {
	ID        string  `json:"id"`
	Role      string  `json:"role"`
	Content   string  `json:"content"`
	Model     *string `json:"model"`
	Timestamp float64 `json:"timestamp"`
}

type RawCaptureRequest struct {
	Platform       string              `json:"platform"`
	Source         string              `json:"source"`
	ConversationID string              `json:"conversation_id"`
	Title          string              `json:"title"`
	PageURL        string              `json:"page_url"`
	CapturedAt     int64               `json:"captured_at"`
	RequestURL     string              `json:"request_url,omitempty"`
	Method         string              `json:"method,omitempty"`
	Status         int                 `json:"status,omitempty"`
	RequestBody    string              `json:"request_body,omitempty"`
	ResponseBody   string              `json:"response_body,omitempty"`
	ContentType    string              `json:"content_type,omitempty"`
	ContentHash    string              `json:"content_hash,omitempty"`
	DOMSnapshot    *DOMSnapshotPayload `json:"dom_snapshot,omitempty"`
	Payload        json.RawMessage     `json:"payload"`
}

type DOMSnapshotPayload struct {
	Messages []CaptureMessage `json:"messages"`
}

type ChatGPTNetworkPayload struct {
	RequestBody   string `json:"requestBody"`
	UserMessageID string `json:"userMessageId"`
	UserContent   string `json:"userContent"`
	Response      struct {
		MessageID      string  `json:"messageId"`
		Content        string  `json:"content"`
		Model          *string `json:"model"`
		ConversationID string  `json:"conversationId"`
	} `json:"response"`
	ChunkCount int `json:"chunkCount"`
}

type RawCaptureResult struct {
	ID         int64  `json:"id"`
	Stored     bool   `json:"stored"`
	Normalized bool   `json:"normalized"`
	Warning    string `json:"warning,omitempty"`
}
