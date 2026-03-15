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
		if looksLikeConversationKey(segment) {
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
	switch typed := value.(type) {
	case string:
		trimmed := strings.TrimSpace(typed)
		return trimmed
	case []any:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			if text := findFirstStringByKeys(item, keys); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.TrimSpace(strings.Join(parts, "\n\n"))
	case map[string]any:
		for _, key := range keys {
			if nested, ok := typed[key]; ok {
				if text := findFirstStringByKeys(nested, keys); text != "" {
					return text
				}
			}
		}
		for _, nested := range typed {
			if text := findFirstStringByKeys(nested, keys); text != "" {
				return text
			}
		}
	}
	return ""
}
