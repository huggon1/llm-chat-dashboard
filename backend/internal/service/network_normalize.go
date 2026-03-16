package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"llm-dashboard/internal/model"
)

type networkParserConfig struct {
	Platform       string
	UserRoles      []string
	AssistantRoles []string
	UserTextKeys   []string
	ReplyTextKeys  []string
	ModelKeys      []string
	IDKeys         []string
}

type networkMessageCandidate struct {
	ID      string
	Content string
	Model   *string
}

var conversationKeyPatterns = []*regexp.Regexp{
	regexp.MustCompile(`"conversation_id"\s*:\s*"([^"]+)"`),
	regexp.MustCompile(`"conversationId"\s*:\s*"([^"]+)"`),
	regexp.MustCompile(`"conversation_uuid"\s*:\s*"([^"]+)"`),
	regexp.MustCompile(`"conversationUuid"\s*:\s*"([^"]+)"`),
	regexp.MustCompile(`"chat_conversation_uuid"\s*:\s*"([^"]+)"`),
	regexp.MustCompile(`"chatConversationUuid"\s*:\s*"([^"]+)"`),
}

func buildLegacyRawCapturePayload(
	req *model.RawCaptureRequest,
) (json.RawMessage, *model.DOMSnapshot, error) {
	if req == nil {
		return json.RawMessage(`{}`), nil, nil
	}

	if req.DOMSnapshot != nil {
		raw, err := json.Marshal(req.DOMSnapshot)
		if err != nil {
			return nil, nil, fmt.Errorf("marshal dom snapshot payload: %w", err)
		}
		return raw, &model.DOMSnapshot{
			Title:    req.Title,
			Messages: req.DOMSnapshot.Messages,
		}, nil
	}

	if len(bytes.TrimSpace(req.Payload)) > 0 {
		if strings.TrimSpace(req.Source) == "dom_snapshot" {
			var snapshot model.DOMSnapshotPayload
			if err := json.Unmarshal(req.Payload, &snapshot); err == nil {
				return req.Payload, &model.DOMSnapshot{
					Title:    req.Title,
					Messages: snapshot.Messages,
				}, nil
			}
		}
		return req.Payload, nil, nil
	}

	raw, err := json.Marshal(model.NetworkCapturePayload{
		URL:            strings.TrimSpace(req.RequestURL),
		Method:         strings.ToUpper(strings.TrimSpace(req.Method)),
		RequestBody:    req.RequestBody,
		ResponseStatus: req.Status,
		ResponseBody:   req.ResponseBody,
		MimeType:       req.ContentType,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("marshal network payload: %w", err)
	}

	return raw, nil, nil
}

func shouldFilterRawCapture(req *model.RawCaptureRequest) bool {
	source := strings.TrimSpace(req.Source)
	if source != "network_capture" && source != "chatgpt_network" {
		return false
	}

	target := strings.ToLower(strings.TrimSpace(req.RequestURL))
	if target == "" {
		return false
	}

	noiseTerms := []string{
		"telemetry",
		"analytics",
		"feature",
		"bootstrap",
		"config",
		"settings",
		"oauth",
		"login",
		"log_event",
	}
	for _, term := range noiseTerms {
		if strings.Contains(target, term) {
			return true
		}
	}

	return req.Status >= 400 && strings.TrimSpace(req.ResponseBody) == ""
}

func deriveConversationKeyFromRawCapture(req *model.RawCaptureRequest) string {
	if req == nil {
		return ""
	}

	platform := defaultPlatform(req.Platform)
	if key := strings.TrimSpace(req.ConversationID); key != "" {
		return key
	}

	if key := deriveConversationKeyFromNetworkFields(platform, req.RequestURL, req.RequestBody, req.ResponseBody); key != "" {
		return key
	}

	if len(bytes.TrimSpace(req.Payload)) > 0 {
		if key := deriveConversationKeyFromPayload(platform, req.Payload); key != "" {
			return key
		}
	}

	return deriveConversationKeyFromPageURL(platform, req.PageURL)
}

func deriveConversationKeyFromPayload(platform string, raw []byte) string {
	if len(bytes.TrimSpace(raw)) == 0 {
		return ""
	}

	var payload model.NetworkCapturePayload
	if err := json.Unmarshal(raw, &payload); err == nil && hasNetworkPayload(payload) {
		return extractConversationKeyFromNetworkPayload(platform, payload)
	}

	if platform == "chatgpt" {
		var legacy model.ChatGPTNetworkPayload
		if err := json.Unmarshal(raw, &legacy); err == nil {
			return firstNonEmpty(legacy.Response.ConversationID)
		}
	}

	return findConversationKeyInString(string(raw))
}

func deriveConversationKeyFromNetworkFields(platform, requestURL, requestBody, responseBody string) string {
	payload := model.NetworkCapturePayload{
		URL:          requestURL,
		RequestBody:  requestBody,
		ResponseBody: responseBody,
	}
	return extractConversationKeyFromNetworkPayload(platform, payload)
}

func extractConversationKeyFromNetworkPayload(platform string, payload model.NetworkCapturePayload) string {
	if platform == "chatgpt" {
		if info, err := decodeChatGPTRequest(payload.RequestBody); err == nil && info.ConversationID != "" {
			return info.ConversationID
		}
		if info := decodeChatGPTResponse(payload.ResponseBody); info.ConversationID != "" {
			return info.ConversationID
		}
	}

	for _, candidate := range []string{
		findConversationKeyInString(payload.RequestBody),
		findConversationKeyInString(payload.ResponseBody),
		deriveConversationKeyFromRequestURL(payload.URL),
	} {
		if candidate != "" {
			return candidate
		}
	}

	return ""
}

func deriveConversationKeyFromPageURL(platform, pageURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(pageURL))
	if err != nil {
		return ""
	}

	switch platform {
	case "chatgpt":
		if match := regexp.MustCompile(`/c/([a-zA-Z0-9-]+)`).FindStringSubmatch(parsed.Path); len(match) == 2 {
			return match[1]
		}
	case "claude":
		if match := regexp.MustCompile(`/chat/([a-zA-Z0-9-]+)`).FindStringSubmatch(parsed.Path); len(match) == 2 {
			return match[1]
		}
	case "gemini":
		if value := parsed.Query().Get("conversation"); looksLikeConversationKey(value) {
			return value
		}
	}

	for _, key := range []string{"conversation_id", "conversationId", "conversation", "id"} {
		if value := parsed.Query().Get(key); looksLikeConversationKey(value) {
			return value
		}
	}

	segments := strings.FieldsFunc(parsed.Path, func(r rune) bool { return r == '/' })
	if len(segments) == 0 {
		return ""
	}
	last := segments[len(segments)-1]
	if looksLikeConversationKey(last) {
		return last
	}
	return ""
}

func deriveConversationKeyFromRequestURL(requestURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(requestURL))
	if err != nil {
		return ""
	}

	if matches := regexp.MustCompile(`/chat_conversations/([a-zA-Z0-9-]+)`).FindStringSubmatch(parsed.Path); len(matches) == 2 && looksLikeConversationKey(matches[1]) {
		return matches[1]
	}
	if matches := regexp.MustCompile(`/app/([a-zA-Z0-9_-]+)`).FindStringSubmatch(parsed.Path); len(matches) == 2 && looksLikeConversationKey(matches[1]) {
		return matches[1]
	}

	for _, key := range []string{
		"conversation_id",
		"conversationId",
		"conversation",
		"conversation_uuid",
		"conversationUuid",
		"chat_conversation_uuid",
		"chatConversationUuid",
	} {
		if value := parsed.Query().Get(key); looksLikeConversationKey(value) {
			return value
		}
	}

	segments := strings.FieldsFunc(parsed.Path, func(r rune) bool { return r == '/' })
	for _, segment := range segments {
		if !looksLikeConversationKey(segment) {
			continue
		}
		switch strings.ToLower(segment) {
		case "api", "organizations", "organization", "chat_conversations", "completion", "data", "assistant.lamda.bardfrontendservice", "_", "bardchatui":
			continue
		default:
			return segment
		}
	}

	return ""
}

func findConversationKeyInString(raw string) string {
	for _, pattern := range conversationKeyPatterns {
		if matches := pattern.FindStringSubmatch(raw); len(matches) == 2 && looksLikeConversationKey(matches[1]) {
			return matches[1]
		}
	}

	parsed, ok := parseJSONDocument(raw)
	if !ok {
		return ""
	}
	return findConversationKeyInValue(parsed)
}

func findConversationKeyInValue(value any) string {
	switch typed := value.(type) {
	case map[string]any:
		for _, key := range []string{
			"conversation_id",
			"conversationId",
			"conversation_uuid",
			"conversationUuid",
			"chat_conversation_uuid",
			"chatConversationUuid",
		} {
			if candidate, ok := typed[key].(string); ok && looksLikeConversationKey(candidate) {
				return candidate
			}
		}
		for _, nested := range typed {
			if candidate := findConversationKeyInValue(nested); candidate != "" {
				return candidate
			}
		}
	case []any:
		for _, nested := range typed {
			if candidate := findConversationKeyInValue(nested); candidate != "" {
				return candidate
			}
		}
	}

	return ""
}

func looksLikeConversationKey(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) < 8 {
		return false
	}

	disallowed := map[string]struct{}{
		"app":          {},
		"new":          {},
		"chat":         {},
		"history":      {},
		"conversation": {},
	}
	_, blocked := disallowed[strings.ToLower(value)]
	return !blocked
}

func captureFromGenericNetwork(
	event model.StoredCaptureEvent,
	config networkParserConfig,
) (*model.CaptureRequest, error) {
	var payload model.NetworkCapturePayload
	if err := json.Unmarshal(event.RawPayload, &payload); err != nil || !hasNetworkPayload(payload) {
		return nil, fmt.Errorf("%s network payload missing generic request/response body", config.Platform)
	}

	user := extractNetworkMessageCandidate(payload.RequestBody, config.UserRoles, config.UserTextKeys, config.ModelKeys, config.IDKeys)
	assistant := extractNetworkMessageCandidate(payload.ResponseBody, config.AssistantRoles, config.ReplyTextKeys, config.ModelKeys, config.IDKeys)
	conversationID := firstNonEmpty(
		extractConversationKeyFromNetworkPayload(config.Platform, payload),
		event.ConversationKey,
	)

	if conversationID == "" {
		return nil, fmt.Errorf("%s network payload missing conversation id", config.Platform)
	}
	if user.Content == "" || assistant.Content == "" {
		return nil, fmt.Errorf("%s network payload missing user or assistant message content", config.Platform)
	}

	return &model.CaptureRequest{
		Platform:       config.Platform,
		ConversationID: conversationID,
		Title:          event.Title,
		Messages: []model.CaptureMessage{
			{
				ID:        firstNonEmpty(user.ID, fmt.Sprintf("%s-user-%d", config.Platform, event.CapturedAt.Unix())),
				Role:      "user",
				Content:   user.Content,
				Timestamp: float64(event.CapturedAt.Unix()),
			},
			{
				ID:        firstNonEmpty(assistant.ID, fmt.Sprintf("%s-assistant-%d", config.Platform, event.CapturedAt.Unix())),
				Role:      "assistant",
				Content:   assistant.Content,
				Model:     assistant.Model,
				Timestamp: float64(event.CapturedAt.Unix()),
			},
		},
	}, nil
}

func captureFromClaudeNetwork(event model.StoredCaptureEvent) (*model.CaptureRequest, error) {
	var payload model.NetworkCapturePayload
	if err := json.Unmarshal(event.RawPayload, &payload); err != nil || !hasNetworkPayload(payload) {
		return nil, fmt.Errorf("claude network payload missing request/response body")
	}

	userContent, requestedModel := extractClaudeRequestPrompt(payload.RequestBody)
	if userContent == "" {
		user := extractNetworkMessageCandidate(
			payload.RequestBody,
			[]string{"user", "human"},
			[]string{"prompt", "text", "content", "message"},
			[]string{"model", "model_slug", "modelSlug"},
			[]string{"uuid", "message_id", "messageId", "id"},
		)
		userContent = user.Content
		if requestedModel == nil {
			requestedModel = user.Model
		}
	}

	assistantContent, assistantID, assistantModel := extractClaudeResponseText(payload.ResponseBody)
	if assistantContent == "" {
		assistant := extractNetworkMessageCandidate(
			payload.ResponseBody,
			[]string{"assistant", "claude"},
			[]string{"completion", "text", "content", "output", "response"},
			[]string{"model", "model_slug", "modelSlug"},
			[]string{"uuid", "message_id", "messageId", "id"},
		)
		assistantContent = assistant.Content
		if assistantID == "" {
			assistantID = assistant.ID
		}
		if assistantModel == nil {
			assistantModel = assistant.Model
		}
	}

	conversationID := firstNonEmpty(
		extractConversationKeyFromNetworkPayload("claude", payload),
		event.ConversationKey,
	)
	if conversationID == "" {
		return nil, fmt.Errorf("claude network payload missing conversation id")
	}
	if userContent == "" || assistantContent == "" {
		return nil, fmt.Errorf("claude network payload missing user or assistant message content")
	}

	if assistantModel == nil {
		assistantModel = requestedModel
	}

	return &model.CaptureRequest{
		Platform:       "claude",
		ConversationID: conversationID,
		Title:          event.Title,
		Messages: []model.CaptureMessage{
			{
				ID:        fmt.Sprintf("claude-user-%d", event.CapturedAt.Unix()),
				Role:      "user",
				Content:   userContent,
				Timestamp: float64(event.CapturedAt.Unix()),
			},
			{
				ID:        firstNonEmpty(assistantID, fmt.Sprintf("claude-assistant-%d", event.CapturedAt.Unix())),
				Role:      "assistant",
				Content:   assistantContent,
				Model:     assistantModel,
				Timestamp: float64(event.CapturedAt.Unix()),
			},
		},
	}, nil
}

func captureFromGeminiNetwork(event model.StoredCaptureEvent) (*model.CaptureRequest, error) {
	var payload model.NetworkCapturePayload
	if err := json.Unmarshal(event.RawPayload, &payload); err != nil || !hasNetworkPayload(payload) {
		return nil, fmt.Errorf("gemini network payload missing request/response body")
	}

	userContent, conversationIDFromRequest := extractGeminiRequestPrompt(payload.RequestBody)
	assistantContent := extractGeminiResponseText(payload.ResponseBody)
	conversationID := firstNonEmpty(
		conversationIDFromRequest,
		extractConversationKeyFromNetworkPayload("gemini", payload),
		event.ConversationKey,
	)

	if conversationID == "" {
		return nil, fmt.Errorf("gemini network payload missing conversation id")
	}
	if userContent == "" || assistantContent == "" {
		return nil, fmt.Errorf("gemini network payload missing user or assistant message content")
	}

	return &model.CaptureRequest{
		Platform:       "gemini",
		ConversationID: conversationID,
		Title:          event.Title,
		Messages: []model.CaptureMessage{
			{
				ID:        fmt.Sprintf("gemini-user-%d", event.CapturedAt.Unix()),
				Role:      "user",
				Content:   userContent,
				Timestamp: float64(event.CapturedAt.Unix()),
			},
			{
				ID:        fmt.Sprintf("gemini-assistant-%d", event.CapturedAt.Unix()),
				Role:      "assistant",
				Content:   assistantContent,
				Timestamp: float64(event.CapturedAt.Unix()),
			},
		},
	}, nil
}

func extractGeminiHistoryModelID(raw string) string {
	values := parseStructuredPayload(raw)
	for _, value := range values {
		if id := findGeminiHistoryModelID(value); id != "" {
			return id
		}
	}
	return ""
}

func findGeminiHistoryModelID(value any) string {
	switch typed := value.(type) {
	case string:
		trimmed := strings.TrimSpace(typed)
		if (strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{")) && len(trimmed) > 1 {
			if parsed, ok := parseJSONDocument(trimmed); ok {
				return findGeminiHistoryModelID(parsed)
			}
		}
	case []any:
		if len(typed) >= 5 {
			if prompt, ok := typed[0].([]any); ok && len(prompt) > 0 {
				if id, ok := typed[4].(string); ok && looksLikeGeminiModelOptionID(id) {
					return id
				}
			}
		}
		for _, nested := range typed {
			if id := findGeminiHistoryModelID(nested); id != "" {
				return id
			}
		}
	case map[string]any:
		for _, nested := range typed {
			if id := findGeminiHistoryModelID(nested); id != "" {
				return id
			}
		}
	}
	return ""
}

func extractGeminiModelCatalog(raw string) map[string]string {
	values := parseStructuredPayload(raw)
	catalog := make(map[string]string)
	for _, value := range values {
		collectGeminiModelCatalog(value, catalog)
	}
	return catalog
}

func collectGeminiModelCatalog(value any, catalog map[string]string) {
	switch typed := value.(type) {
	case string:
		trimmed := strings.TrimSpace(typed)
		if (strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{")) && len(trimmed) > 1 {
			if parsed, ok := parseJSONDocument(trimmed); ok {
				collectGeminiModelCatalog(parsed, catalog)
			}
		}
	case []any:
		if len(typed) >= 3 {
			if id, ok := typed[0].(string); ok && looksLikeGeminiModelOptionID(id) {
				title, _ := typed[1].(string)
				description, _ := typed[2].(string)
				if modelSlug := normalizeGeminiModelCatalogEntry(title, description); modelSlug != "" {
					catalog[id] = modelSlug
				}
			}
		}
		for _, nested := range typed {
			collectGeminiModelCatalog(nested, catalog)
		}
	case map[string]any:
		for _, nested := range typed {
			collectGeminiModelCatalog(nested, catalog)
		}
	}
}

func looksLikeGeminiModelOptionID(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) != 16 {
		return false
	}
	for _, ch := range value {
		if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') {
			return false
		}
	}
	return true
}

func normalizeGeminiModelCatalogEntry(title, description string) string {
	title = strings.ToLower(strings.TrimSpace(title))
	description = strings.ToLower(strings.TrimSpace(description))
	switch {
	case title == "pro" || strings.Contains(description, " 3.1 pro") || strings.Contains(description, "gemini pro"):
		return "gemini-pro"
	case strings.Contains(title, "思考") || title == "thinking" || strings.Contains(description, "复杂") || strings.Contains(description, "harder problems"):
		return "gemini-thinking"
	case strings.Contains(title, "快速") || title == "fast" || strings.Contains(description, "flash") || strings.Contains(description, "quick answers"):
		return "gemini-fast"
	default:
		if title == "" {
			return ""
		}
		return title
	}
}

func extractClaudeRequestPrompt(raw string) (string, *string) {
	parsed, ok := parseJSONDocument(raw)
	if !ok {
		return "", nil
	}

	prompt := findFirstStringByKeys(parsed, []string{"prompt", "text", "content", "message"})
	modelValue := findFirstStringByKeys(parsed, []string{"model", "model_slug", "modelSlug"})
	if modelValue != "" {
		modelValue = strings.ToLower(strings.TrimSpace(modelValue))
		return prompt, &modelValue
	}
	return prompt, nil
}

func extractClaudeResponseText(raw string) (string, string, *string) {
	if strings.TrimSpace(raw) == "" {
		return "", "", nil
	}

	assistantID := ""
	var assistantModel *string
	assistantText := ""

	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data:") {
			continue
		}

		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}

		parsed, ok := parseJSONDocument(payload)
		if !ok {
			continue
		}

		if payloadMap, ok := parsed.(map[string]any); ok {
			if msg, ok := payloadMap["message"].(map[string]any); ok {
				if assistantID == "" {
					assistantID = firstNonEmpty(
						findFirstStringByKeys(msg, []string{"uuid"}),
						findFirstStringByKeys(msg, []string{"id"}),
						findFirstStringByKeys(msg, []string{"message_id", "messageId"}),
					)
				}
				if assistantModel == nil {
					if modelValue := findFirstStringByKeys(msg, []string{"model", "model_slug", "modelSlug"}); modelValue != "" {
						modelValue = strings.ToLower(strings.TrimSpace(modelValue))
						assistantModel = &modelValue
					}
				}
			}
		}

		if deltaText, ok := extractClaudeDeltaText(parsed); ok {
			assistantText += deltaText
			continue
		}

		assistantText = mergeTextContent(assistantText, findClaudeTextValue(parsed))
	}

	return normalizeWhitespace(assistantText), assistantID, assistantModel
}

func findClaudeTextValue(value any) string {
	switch typed := value.(type) {
	case map[string]any:
		if delta, ok := typed["delta"]; ok {
			if text := findClaudeTextValue(delta); text != "" {
				return text
			}
		}
		for _, key := range []string{"completion", "text", "content"} {
			if nested, ok := typed[key]; ok {
				if text := findFirstStringByKeys(nested, []string{"text", "content", "completion"}); text != "" {
					return text
				}
			}
		}
		for _, nested := range typed {
			if text := findClaudeTextValue(nested); text != "" {
				return text
			}
		}
	case []any:
		for _, nested := range typed {
			if text := findClaudeTextValue(nested); text != "" {
				return text
			}
		}
	}
	return ""
}

func extractClaudeDeltaText(value any) (string, bool) {
	typed, ok := value.(map[string]any)
	if !ok {
		return "", false
	}
	delta, ok := typed["delta"].(map[string]any)
	if !ok {
		return "", false
	}
	text, ok := delta["text"].(string)
	return text, ok && text != ""
}

func extractGeminiRequestPrompt(raw string) (string, string) {
	decoded := decodeFormValue(raw, "f.req")
	if decoded == "" {
		decoded = raw
	}

	var conversationID string
	if parsed, ok := parseJSONDocument(decoded); ok {
		if prompt := findGeminiPrompt(parsed); prompt != "" {
			conversationID = normalizeGeminiConversationID(findGeminiConversationID(parsed))
			return prompt, conversationID
		}
		conversationID = normalizeGeminiConversationID(findGeminiConversationID(parsed))
	}

	conversationID = firstNonEmpty(conversationID, normalizeGeminiConversationID(findFirstConversationIDInText(decoded)))
	return findGeminiPromptInText(decoded), conversationID
}

func extractGeminiResponseText(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}

	bestByBlock := make(map[string]string)
	fallbackParts := make([]string, 0, 4)
	values := parseStructuredPayload(raw)
	if len(values) == 0 {
		updateGeminiBestParts(raw, bestByBlock, &fallbackParts)
	} else {
		for _, value := range values {
			updateGeminiBestParts(value, bestByBlock, &fallbackParts)
		}
	}

	ordered := make([]string, 0, len(bestByBlock))
	for _, value := range bestByBlock {
		ordered = append(ordered, value)
	}
	if len(ordered) == 0 {
		ordered = fallbackParts
	}

	text := ""
	for _, part := range ordered {
		text = mergeTextContent(text, part)
	}
	return cleanGeminiText(text)
}

func updateGeminiBestParts(value any, bestByBlock map[string]string, fallbackParts *[]string) {
	switch typed := value.(type) {
	case string:
		trimmed := strings.TrimSpace(typed)
		if trimmed == "" {
			return
		}
		if (strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{")) && len(trimmed) > 1 {
			if parsed, ok := parseJSONDocument(trimmed); ok {
				updateGeminiBestParts(parsed, bestByBlock, fallbackParts)
			}
		}
	case []any:
		if len(typed) >= 2 {
			if id, ok := typed[0].(string); ok && strings.HasPrefix(id, "rc_") {
				if candidate := collectGeminiCandidateText(typed[1]); candidate != "" {
					updateBestGeminiPart(bestByBlock, id, candidate)
				}
			}
			if nested, ok := typed[1].([]any); ok && len(nested) >= 3 {
				if index, ok := nested[1].(float64); ok && index == 0 {
					if text, ok := nested[2].(string); ok {
						appendFallbackGeminiPart(fallbackParts, text)
					}
				}
			}
		}
		for _, nested := range typed {
			updateGeminiBestParts(nested, bestByBlock, fallbackParts)
		}
	case map[string]any:
		for _, nested := range typed {
			updateGeminiBestParts(nested, bestByBlock, fallbackParts)
		}
	}
}

func collectGeminiCandidateText(value any) string {
	parts := make([]string, 0, 4)
	collectGeminiStringParts(value, &parts)
	text := ""
	for _, part := range parts {
		text = mergeTextContent(text, part)
	}
	return cleanGeminiText(text)
}

func collectGeminiStringParts(value any, parts *[]string) {
	switch typed := value.(type) {
	case string:
		appendFallbackGeminiPart(parts, typed)
	case []any:
		for _, nested := range typed {
			collectGeminiStringParts(nested, parts)
		}
	}
}

func appendFallbackGeminiPart(parts *[]string, value string) {
	value = strings.TrimSpace(value)
	if !isLikelyAssistantText(value) {
		return
	}
	if len(*parts) == 0 || (*parts)[len(*parts)-1] != value {
		*parts = append(*parts, value)
	}
}

func updateBestGeminiPart(bestByBlock map[string]string, blockID, value string) {
	value = strings.TrimSpace(value)
	if !isLikelyAssistantText(value) {
		return
	}
	current := bestByBlock[blockID]
	switch {
	case current == "":
		bestByBlock[blockID] = value
	case strings.HasPrefix(value, current) && len(value) >= len(current):
		bestByBlock[blockID] = value
	case len(value) > len(current) && !strings.Contains(current, value):
		bestByBlock[blockID] = value
	}
}

func isLikelyAssistantText(value string) bool {
	if value == "" {
		return false
	}
	lower := strings.ToLower(value)
	if strings.HasPrefix(lower, "http") || strings.HasPrefix(lower, "r_") || strings.HasPrefix(lower, "c_") || strings.HasPrefix(lower, "rc_") {
		return false
	}
	if strings.Contains(lower, "fonts.gstatic.com") || strings.Contains(lower, "bardfrontendservice") {
		return false
	}
	return true
}

func mergeTextContent(existing, next string) string {
	existing = strings.TrimSpace(existing)
	next = strings.TrimSpace(next)
	if next == "" {
		return existing
	}
	if existing == "" {
		return next
	}
	if existing == next {
		return existing
	}
	if strings.HasPrefix(next, existing) {
		return next
	}
	if strings.HasPrefix(existing, next) {
		return existing
	}
	if strings.HasSuffix(existing, next) {
		return existing
	}
	if startsWithPunctuation(next) {
		return existing + next
	}
	if strings.HasSuffix(existing, "-") || strings.HasSuffix(existing, " ") {
		return existing + next
	}
	return existing + " " + next
}

func startsWithPunctuation(value string) bool {
	if value == "" {
		return false
	}
	switch value[0] {
	case '.', ',', '!', '?', ';', ':', '\'', '"', ')', ']', '}':
		return true
	default:
		return false
	}
}

func normalizeWhitespace(value string) string {
	replacer := strings.NewReplacer(
		" '", "'",
		" .", ".",
		" ,", ",",
		" !", "!",
		" ?", "?",
		" ;", ";",
		" :", ":",
		"\u00a0", " ",
	)
	value = replacer.Replace(value)
	return strings.TrimSpace(value)
}

func decodeFormValue(raw string, key string) string {
	values, err := url.ParseQuery(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return values.Get(key)
}

func findGeminiPrompt(value any) string {
	switch typed := value.(type) {
	case []any:
		if len(typed) >= 2 {
			if prompt, ok := typed[0].(string); ok {
				if _, ok := typed[1].(float64); ok && isLikelyAssistantText(prompt) {
					return prompt
				}
			}
		}
		for _, nested := range typed {
			if prompt := findGeminiPrompt(nested); prompt != "" {
				return prompt
			}
		}
	case map[string]any:
		for _, nested := range typed {
			if prompt := findGeminiPrompt(nested); prompt != "" {
				return prompt
			}
		}
	case string:
		trimmed := strings.TrimSpace(typed)
		if (strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{")) && len(trimmed) > 1 {
			if parsed, ok := parseJSONDocument(trimmed); ok {
				return findGeminiPrompt(parsed)
			}
		}
	}
	return ""
}

func findGeminiConversationID(value any) string {
	switch typed := value.(type) {
	case []any:
		for _, nested := range typed {
			if id := findGeminiConversationID(nested); id != "" {
				return id
			}
		}
	case map[string]any:
		for _, nested := range typed {
			if id := findGeminiConversationID(nested); id != "" {
				return id
			}
		}
	case string:
		trimmed := strings.TrimSpace(typed)
		if strings.HasPrefix(trimmed, "c_") {
			return trimmed
		}
		if (strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{")) && len(trimmed) > 1 {
			if parsed, ok := parseJSONDocument(trimmed); ok {
				return findGeminiConversationID(parsed)
			}
		}
	}
	return ""
}

func normalizeGeminiConversationID(value string) string {
	value = strings.TrimSpace(value)
	return strings.TrimPrefix(value, "c_")
}

func findFirstConversationIDInText(raw string) string {
	matcher := regexp.MustCompile(`c_([a-zA-Z0-9_-]{8,})`)
	if matches := matcher.FindStringSubmatch(raw); len(matches) == 2 {
		return matches[1]
	}
	return ""
}

func findGeminiPromptInText(raw string) string {
	decoded := strings.TrimSpace(raw)
	regexes := []*regexp.Regexp{
		regexp.MustCompile(`\\\"([^\\\"]+)\\\",0,null,null,null,null,0\\]`),
		regexp.MustCompile(`\[\[\"([^\"]+)\",0,null,null,null,null,0\]`),
	}
	for _, matcher := range regexes {
		if matches := matcher.FindStringSubmatch(decoded); len(matches) == 2 {
			return matches[1]
		}
	}
	return ""
}

func cleanGeminiText(value string) string {
	replacer := strings.NewReplacer(
		"显示思路", "",
		"Gemini 说", "",
		`Gemini says`, "",
		"你已让系统停止这条回答", "",
	)
	value = replacer.Replace(value)
	return normalizeWhitespace(value)
}

func extractNetworkMessageCandidate(
	raw string,
	roleHints []string,
	textKeys []string,
	modelKeys []string,
	idKeys []string,
) networkMessageCandidate {
	values := parseStructuredPayload(raw)
	if len(values) == 0 {
		return networkMessageCandidate{}
	}

	candidate := networkMessageCandidate{}
	for _, value := range values {
		if match, ok := findRoleMessageCandidate(value, roleHints, textKeys, modelKeys, idKeys); ok {
			candidate = match
		}
	}
	if candidate.Content != "" {
		return candidate
	}

	for _, value := range values {
		if match, ok := findGenericMessageCandidate(value, textKeys, modelKeys, idKeys); ok {
			candidate = match
		}
	}

	return candidate
}

func parseStructuredPayload(raw string) []any {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}

	values := make([]any, 0, 4)
	if strings.Contains(trimmed, "data:") {
		for _, line := range strings.Split(trimmed, "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if payload == "" || payload == "[DONE]" {
				continue
			}
			if parsed, ok := parseJSONDocument(payload); ok {
				values = append(values, parsed)
			}
		}
	}

	if parsed, ok := parseJSONDocument(trimmed); ok {
		values = append(values, parsed)
	}

	if len(values) > 0 {
		return values
	}

	for _, line := range strings.Split(trimmed, "\n") {
		if parsed, ok := parseJSONDocument(line); ok {
			values = append(values, parsed)
		}
	}
	return values
}

func parseJSONDocument(raw string) (any, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, false
	}

	trimmed = strings.TrimPrefix(trimmed, ")]}'")
	trimmed = strings.TrimSpace(trimmed)

	var parsed any
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return nil, false
	}
	return parsed, true
}

func findRoleMessageCandidate(
	value any,
	roleHints []string,
	textKeys []string,
	modelKeys []string,
	idKeys []string,
) (networkMessageCandidate, bool) {
	switch typed := value.(type) {
	case map[string]any:
		if roleMatches(typed, roleHints) {
			candidate := networkMessageCandidate{
				ID:      findFirstStringByKeys(typed, idKeys),
				Content: findFirstText(typed, textKeys),
			}
			if modelValue := findFirstStringByKeys(typed, modelKeys); modelValue != "" {
				modelValue = strings.ToLower(strings.TrimSpace(modelValue))
				candidate.Model = &modelValue
			}
			if candidate.Content != "" {
				return candidate, true
			}
		}

		for _, nested := range typed {
			if candidate, ok := findRoleMessageCandidate(nested, roleHints, textKeys, modelKeys, idKeys); ok {
				return candidate, true
			}
		}
	case []any:
		for idx := len(typed) - 1; idx >= 0; idx-- {
			if candidate, ok := findRoleMessageCandidate(typed[idx], roleHints, textKeys, modelKeys, idKeys); ok {
				return candidate, true
			}
		}
	}
	return networkMessageCandidate{}, false
}

func findGenericMessageCandidate(
	value any,
	textKeys []string,
	modelKeys []string,
	idKeys []string,
) (networkMessageCandidate, bool) {
	content := findFirstText(value, textKeys)
	if content == "" {
		return networkMessageCandidate{}, false
	}

	candidate := networkMessageCandidate{
		ID:      findFirstStringByKeys(value, idKeys),
		Content: content,
	}
	if modelValue := findFirstStringByKeys(value, modelKeys); modelValue != "" {
		modelValue = strings.ToLower(strings.TrimSpace(modelValue))
		candidate.Model = &modelValue
	}
	return candidate, true
}

func roleMatches(value map[string]any, roleHints []string) bool {
	for _, key := range []string{"role", "author", "sender", "type"} {
		switch raw := value[key].(type) {
		case string:
			for _, hint := range roleHints {
				if strings.EqualFold(strings.TrimSpace(raw), hint) {
					return true
				}
			}
		case map[string]any:
			if roleMatches(raw, roleHints) {
				return true
			}
		}
	}
	return false
}

func findFirstText(value any, keys []string) string {
	if len(keys) == 0 {
		return ""
	}
	if candidate := findFirstStringByKeys(value, keys); candidate != "" {
		return candidate
	}
	return ""
}

func findFirstStringByKeys(value any, keys []string) string {
	return findFirstStringByKeysRecursive(value, keys, false)
}

func findFirstStringByKeysRecursive(value any, keys []string, matchedKey bool) string {
	switch typed := value.(type) {
	case string:
		if !matchedKey {
			return ""
		}
		return strings.TrimSpace(typed)
	case []any:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			if text := findFirstStringByKeysRecursive(item, keys, matchedKey); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.TrimSpace(strings.Join(parts, "\n\n"))
	case map[string]any:
		for _, key := range keys {
			if nested, ok := typed[key]; ok {
				if text := findFirstStringByKeysRecursive(nested, keys, true); text != "" {
					return text
				}
			}
		}
		for _, nested := range typed {
			if text := findFirstStringByKeysRecursive(nested, keys, false); text != "" {
				return text
			}
		}
	}
	return ""
}
