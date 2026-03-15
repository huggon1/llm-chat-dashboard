package service

import (
	"encoding/json"
	"testing"
	"time"

	"llm-dashboard/internal/model"
)

func TestNormalizeStoredEventFromDOMSnapshot(t *testing.T) {
	snapshotJSON, err := json.Marshal(model.DOMSnapshot{
		Title: "Snapshot Title",
		Messages: []model.CaptureMessage{
			{ID: "u1", Role: "user", Content: "hello", Timestamp: 1710000000},
			{ID: "a1", Role: "assistant", Content: "world", Timestamp: 1710000001},
		},
	})
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}

	req, status, detail, err := normalizeStoredEvent(model.StoredCaptureEvent{
		ID:              1,
		Platform:        "claude",
		CaptureMethod:   string(model.CaptureMethodDOMReconcile),
		ConversationKey: "conv-1",
		Title:           "Ignored Title",
		CapturedAt:      time.Unix(1710000001, 0),
		DOMSnapshotJSON: snapshotJSON,
	})
	if err != nil {
		t.Fatalf("normalizeStoredEvent returned error: %v", err)
	}
	if status != parseStatusProcessed {
		t.Fatalf("expected status %q, got %q", parseStatusProcessed, status)
	}
	if detail != "" {
		t.Fatalf("expected empty detail, got %q", detail)
	}
	if req == nil {
		t.Fatal("expected capture request")
	}
	if !req.Snapshot {
		t.Fatal("expected snapshot capture request")
	}
	if req.ConversationID != "conv-1" {
		t.Fatalf("expected conversation id conv-1, got %q", req.ConversationID)
	}
	if req.Title != "Snapshot Title" {
		t.Fatalf("expected snapshot title, got %q", req.Title)
	}
	if len(req.Messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(req.Messages))
	}
}

func TestCaptureFromChatGPTNetwork(t *testing.T) {
	rawPayload, err := json.Marshal(model.NetworkCapturePayload{
		URL:         "https://chatgpt.com/backend-api/conversation",
		Method:      "POST",
		RequestBody: `{"conversation_id":"conv-2","messages":[{"id":"u1","author":{"role":"user"},"content":{"parts":["What is 2+2?"]}}]}`,
		ResponseBody: "data: {\"message\":{\"id\":\"a1\",\"author\":{\"role\":\"assistant\",\"metadata\":{\"model_slug\":\"gpt-4o-mini\"}},\"content\":{\"parts\":[\"4\"]}},\"conversation_id\":\"conv-2\"}\n\n" +
			"data: [DONE]",
	})
	if err != nil {
		t.Fatalf("marshal network payload: %v", err)
	}

	req, err := captureFromChatGPTNetwork(model.StoredCaptureEvent{
		ID:              2,
		Platform:        "chatgpt",
		CaptureMethod:   string(model.CaptureMethodBrowserNetwork),
		ConversationKey: "conv-2",
		Title:           "Math",
		CapturedAt:      time.Unix(1710000002, 0),
		RawPayload:      rawPayload,
	})
	if err != nil {
		t.Fatalf("captureFromChatGPTNetwork returned error: %v", err)
	}
	if req == nil {
		t.Fatal("expected capture request")
	}
	if req.ConversationID != "conv-2" {
		t.Fatalf("expected conversation id conv-2, got %q", req.ConversationID)
	}
	if len(req.Messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(req.Messages))
	}
	if req.Messages[0].Content != "What is 2+2?" {
		t.Fatalf("unexpected user content %q", req.Messages[0].Content)
	}
	if req.Messages[1].Content != "4" {
		t.Fatalf("unexpected assistant content %q", req.Messages[1].Content)
	}
	if req.Messages[1].Model == nil || *req.Messages[1].Model != "gpt-4o-mini" {
		t.Fatalf("unexpected assistant model %v", req.Messages[1].Model)
	}
}
