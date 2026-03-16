package service

import (
	"encoding/json"
	"strings"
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

func TestCaptureFromClaudeNetworkSSE(t *testing.T) {
	rawPayload, err := json.Marshal(model.NetworkCapturePayload{
		URL:         "https://claude.ai/api/organizations/org/chat_conversations/claude-conv-2/completion",
		Method:      "POST",
		RequestBody: `{"prompt":"how do you know this","model":"claude-sonnet-4-6"}`,
		ResponseBody: strings.Join([]string{
			`event: message_start`,
			`data: {"message":{"id":"msg-claude-1","model":"claude-sonnet-4-6"}}`,
			`event: content_block_delta`,
			`data: {"delta":{"text":"Because "}}`,
			`event: content_block_delta`,
			`data: {"delta":{"text":"you asked."}}`,
			`event: message_stop`,
			`data: {}`,
		}, "\n"),
		MimeType: "text/event-stream; charset=utf-8",
	})
	if err != nil {
		t.Fatalf("marshal network payload: %v", err)
	}

	req, err := captureFromNetwork(model.StoredCaptureEvent{
		ID:              4,
		Platform:        "claude",
		CaptureMethod:   string(model.CaptureMethodBrowserNetwork),
		ConversationKey: "claude-conv-2",
		Title:           "Claude Stream Test",
		CapturedAt:      time.Unix(1710000004, 0),
		RawPayload:      rawPayload,
	})
	if err != nil {
		t.Fatalf("captureFromNetwork returned error: %v", err)
	}
	if req == nil {
		t.Fatal("expected capture request")
	}
	if got := req.Messages[1].Content; got != "Because you asked." {
		t.Fatalf("unexpected assistant content %q", got)
	}
	if req.Messages[1].Model == nil || *req.Messages[1].Model != "claude-sonnet-4-6" {
		t.Fatalf("unexpected assistant model %v", req.Messages[1].Model)
	}
}

func TestCaptureFromGeminiNetworkStreamGenerate(t *testing.T) {
	rawPayload, err := json.Marshal(model.NetworkCapturePayload{
		URL:         "https://gemini.google.com/_/BardChatUi/data/assistant.lamda.BardFrontendService/StreamGenerate",
		Method:      "POST",
		RequestBody: "f.req=%5Bnull%2C%22%5B%5B%5C%22you%20are%20good%5C%22%2C0%2Cnull%2Cnull%2Cnull%2Cnull%2C0%5D%2C%5B%5C%22zh-CN%5C%22%5D%2C%5B%5C%22c_ce214eaf2f2c04e0%5C%22%5D%5D%22%5D",
		ResponseBody: strings.Join([]string{
			`)]}'`,
			``,
			`332`,
			`[["wrb.fr",null,"[null,[\"c_ce214eaf2f2c04e0\",\"r_6129dce8e2e7d482\"],null,null,[[\"rc_c590fc86c310925f\",[\"I appreciate that! It鈥檚\"],null,null],[\"鏂板姞鍧",\"SWML_DESCRIPTION_FROM_YOUR_INTERNET_ADDRESS\"],null,[[[[null,[null,0,\"I appreciate that! It鈥檚\"]]]]]]]"]]`,
			`221`,
			`[["wrb.fr",null,"[null,[\"c_ce214eaf2f2c04e0\",\"r_6129dce8e2e7d482\"],null,null,[[\"rc_c590fc86c310925f\",[\"I appreciate that! It鈥檚 a kind thing to say.\"],null,null],null,null,[[[[null,[null,0,\"I appreciate that! It鈥檚 a kind thing to say.\"]]]]]]]"]]`,
		}, "\n"),
		MimeType: "application/json; charset=utf-8",
	})
	if err != nil {
		t.Fatalf("marshal network payload: %v", err)
	}

	req, err := captureFromNetwork(model.StoredCaptureEvent{
		ID:              5,
		Platform:        "gemini",
		CaptureMethod:   string(model.CaptureMethodBrowserNetwork),
		ConversationKey: "ce214eaf2f2c04e0",
		Title:           "Gemini Stream Test",
		CapturedAt:      time.Unix(1710000005, 0),
		RawPayload:      rawPayload,
	})
	if err != nil {
		t.Fatalf("captureFromNetwork returned error: %v", err)
	}
	if req == nil {
		t.Fatal("expected capture request")
	}
	if got := req.Messages[0].Content; got != "you are good" {
		t.Fatalf("unexpected user content %q", got)
	}
	if got := req.Messages[1].Content; got != "I appreciate that! It鈥檚 a kind thing to say." {
		t.Fatalf("unexpected assistant content %q", got)
	}
	if got := req.ConversationID; got != "ce214eaf2f2c04e0" {
		t.Fatalf("unexpected conversation id %q", got)
	}
}

func TestExtractGeminiModelCatalog(t *testing.T) {
	raw := `[[["fbb127bbb056c959","Fast","Quick answers"],["5bf011840784117a","Thinking","Solve harder problems"],["9d8ca3786ebdfbea","Pro","Uses 3.1 Pro for advanced math and code tasks"]]]`

	catalog := extractGeminiModelCatalog(raw)
	if got := catalog["fbb127bbb056c959"]; got != "gemini-fast" {
		t.Fatalf("unexpected fast model %q", got)
	}
	if got := catalog["5bf011840784117a"]; got != "gemini-thinking" {
		t.Fatalf("unexpected thinking model %q", got)
	}
	if got := catalog["9d8ca3786ebdfbea"]; got != "gemini-pro" {
		t.Fatalf("unexpected pro model %q", got)
	}
}

func TestExtractGeminiHistoryModelID(t *testing.T) {
	raw := `[[[["you are good"],1,null,0,"fbb127bbb056c959",0,null,null,false,null,[]]]]`

	if got := extractGeminiHistoryModelID(raw); got != "fbb127bbb056c959" {
		t.Fatalf("unexpected model id %q", got)
	}
}
