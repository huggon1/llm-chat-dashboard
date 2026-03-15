package service

import (
	"encoding/json"
	"testing"
	"time"

	"llm-dashboard/internal/model"
)

func TestDeriveConversationKeyFromRawCaptureNetwork(t *testing.T) {
	req := &model.RawCaptureRequest{
		Platform:    "chatgpt",
		Source:      "network_capture",
		PageURL:     "https://chatgpt.com/",
		RequestURL:  "https://chatgpt.com/backend-api/conversation",
		RequestBody: `{"conversation_id":"conv-123","messages":[{"id":"u1"}]}`,
	}

	if got := deriveConversationKeyFromRawCapture(req); got != "conv-123" {
		t.Fatalf("expected conv-123, got %q", got)
	}
}

func TestCaptureFromGenericNetworkClaude(t *testing.T) {
	rawPayload, err := json.Marshal(model.NetworkCapturePayload{
		URL:          "https://claude.ai/api/chat_conversations/claude-conv-1/completion",
		Method:       "POST",
		RequestBody:  `{"message":{"id":"u1","role":"user","content":"hello claude"},"conversation_uuid":"claude-conv-1"}`,
		ResponseBody: `{"completion":{"id":"a1","role":"assistant","text":"hello human","model":"claude-3-7-sonnet"},"conversation_uuid":"claude-conv-1"}`,
	})
	if err != nil {
		t.Fatalf("marshal network payload: %v", err)
	}

	req, err := captureFromNetwork(model.StoredCaptureEvent{
		ID:              3,
		Platform:        "claude",
		CaptureMethod:   string(model.CaptureMethodBrowserNetwork),
		ConversationKey: "claude-conv-1",
		Title:           "Claude Test",
		CapturedAt:      time.Unix(1710000003, 0),
		RawPayload:      rawPayload,
	})
	if err != nil {
		t.Fatalf("captureFromNetwork returned error: %v", err)
	}
	if req == nil {
		t.Fatal("expected capture request")
	}
	if req.ConversationID != "claude-conv-1" {
		t.Fatalf("expected conversation id claude-conv-1, got %q", req.ConversationID)
	}
	if len(req.Messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(req.Messages))
	}
	if req.Messages[0].Content != "hello claude" {
		t.Fatalf("unexpected user content %q", req.Messages[0].Content)
	}
	if req.Messages[1].Content != "hello human" {
		t.Fatalf("unexpected assistant content %q", req.Messages[1].Content)
	}
	if req.Messages[1].Model == nil || *req.Messages[1].Model != "claude-3-7-sonnet" {
		t.Fatalf("unexpected assistant model %v", req.Messages[1].Model)
	}
}
