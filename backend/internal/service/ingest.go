package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"log"
	"strings"
	"time"

	"llm-dashboard/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	parseStatusPending   = "pending"
	parseStatusProcessed = "processed"
	parseStatusRawOnly   = "raw_only"
	parseStatusFailed    = "failed"
)

type IngestService struct {
	pool    *pgxpool.Pool
	capture *CaptureService
}

type conversationMetadata struct {
	ConversationID string
	Title          string
	Model          *string
}

type IngestHealthSummary struct {
	Pending   int64 `json:"pending"`
	Processed int64 `json:"processed"`
	RawOnly   int64 `json:"rawOnly"`
	Failed    int64 `json:"failed"`
}

func NewIngestService(pool *pgxpool.Pool, capture *CaptureService) *IngestService {
	return &IngestService{
		pool:    pool,
		capture: capture,
	}
}

func (s *IngestService) HealthSummary(ctx context.Context) (IngestHealthSummary, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT parse_status, COUNT(*)
		FROM capture_events
		GROUP BY parse_status`)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.SQLState() == "42P01" {
			return IngestHealthSummary{}, nil
		}
		return IngestHealthSummary{}, fmt.Errorf("query ingest health summary: %w", err)
	}
	defer rows.Close()

	summary := IngestHealthSummary{}
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return IngestHealthSummary{}, fmt.Errorf("scan ingest health summary: %w", err)
		}
		switch status {
		case parseStatusPending:
			summary.Pending = count
		case parseStatusProcessed:
			summary.Processed = count
		case parseStatusRawOnly:
			summary.RawOnly = count
		case parseStatusFailed:
			summary.Failed = count
		}
	}
	if err := rows.Err(); err != nil {
		return IngestHealthSummary{}, fmt.Errorf("iterate ingest health summary: %w", err)
	}

	return summary, nil
}

func (s *IngestService) IngestEvents(
	ctx context.Context,
	events []model.CaptureEventEnvelope,
) (*model.IngestEventsResponse, error) {
	results := make([]model.IngestEventResult, 0, len(events))

	for _, event := range events {
		envelope, err := normalizeEnvelope(event)
		if err != nil {
			results = append(results, model.IngestEventResult{
				Status: "rejected",
				Error:  err.Error(),
			})
			continue
		}

		result, err := s.storeAndNormalize(ctx, envelope)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}

	return &model.IngestEventsResponse{Results: results}, nil
}

func (s *IngestService) IngestLegacyCapture(
	ctx context.Context,
	req *model.CaptureRequest,
) (*model.IngestEventsResponse, error) {
	rawPayload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal legacy capture: %w", err)
	}

	envelope := model.CaptureEventEnvelope{
		SchemaVersion:   model.CurrentCaptureSchemaVersion,
		AgentID:         "legacy-api",
		Platform:        defaultPlatform(req.Platform),
		CaptureMethod:   string(model.CaptureMethodLegacyCapture),
		SessionID:       fmt.Sprintf("legacy:%s:%s", defaultPlatform(req.Platform), req.ConversationID),
		ConversationKey: req.ConversationID,
		PageURL:         "",
		Title:           req.Title,
		CapturedAt:      time.Now().UnixMilli(),
		RawPayload:      rawPayload,
		DOMSnapshot: &model.DOMSnapshot{
			Title:    req.Title,
			Messages: req.Messages,
		},
	}

	return s.IngestEvents(ctx, []model.CaptureEventEnvelope{envelope})
}

func (s *IngestService) IngestLegacyRawCapture(
	ctx context.Context,
	req *model.RawCaptureRequest,
) (*model.IngestEventsResponse, error) {
	if shouldFilterRawCapture(req) {
		return &model.IngestEventsResponse{
			Results: []model.IngestEventResult{{
				Status: "rejected",
				Error:  "filtered non-conversation request",
			}},
		}, nil
	}

	rawPayload, domSnapshot, err := buildLegacyRawCapturePayload(req)
	if err != nil {
		return nil, err
	}

	envelope := model.CaptureEventEnvelope{
		SchemaVersion:   model.CurrentCaptureSchemaVersion,
		AgentID:         "legacy-extension",
		Platform:        defaultPlatform(req.Platform),
		CaptureMethod:   legacySourceToMethod(req.Source),
		SessionID:       fmt.Sprintf("legacy:%s:%s", defaultPlatform(req.Platform), req.ConversationID),
		ConversationKey: deriveConversationKeyFromRawCapture(req),
		PageURL:         req.PageURL,
		Title:           req.Title,
		CapturedAt:      req.CapturedAt,
		RawPayload:      rawPayload,
		DOMSnapshot:     domSnapshot,
		ContentHash:     strings.TrimSpace(req.ContentHash),
	}

	if envelope.SessionID == fmt.Sprintf("legacy:%s:", defaultPlatform(req.Platform)) {
		envelope.SessionID = fmt.Sprintf("legacy:%s:%s", defaultPlatform(req.Platform), firstNonEmpty(envelope.ConversationKey, deriveConversationKeyFromPageURL(defaultPlatform(req.Platform), req.PageURL), "unknown"))
	}

	return s.IngestEvents(ctx, []model.CaptureEventEnvelope{envelope})
}

func normalizeEnvelope(event model.CaptureEventEnvelope) (model.CaptureEventEnvelope, error) {
	event.Platform = defaultPlatform(event.Platform)
	event.SchemaVersion = strings.TrimSpace(event.SchemaVersion)
	if event.SchemaVersion == "" {
		event.SchemaVersion = model.CurrentCaptureSchemaVersion
	}
	if event.SchemaVersion != model.CurrentCaptureSchemaVersion {
		return event, fmt.Errorf("unsupported schema_version %q", event.SchemaVersion)
	}

	event.AgentID = strings.TrimSpace(event.AgentID)
	if event.AgentID == "" {
		event.AgentID = "unknown-agent"
	}

	event.CaptureMethod = strings.TrimSpace(event.CaptureMethod)
	if event.CaptureMethod == "" {
		return event, fmt.Errorf("capture_method is required")
	}

	event.ConversationKey = strings.TrimSpace(event.ConversationKey)
	if event.ConversationKey == "" {
		event.ConversationKey = firstNonEmpty(
			deriveConversationKeyFromPayload(event.Platform, event.RawPayload),
			deriveConversationKeyFromPageURL(event.Platform, event.PageURL),
		)
	}
	if event.ConversationKey == "" {
		return event, fmt.Errorf("conversation_key is required")
	}

	event.SessionID = strings.TrimSpace(event.SessionID)
	if event.SessionID == "" {
		event.SessionID = fmt.Sprintf("%s:%s", event.Platform, event.ConversationKey)
	}

	if event.CapturedAt <= 0 {
		event.CapturedAt = time.Now().UnixMilli()
	}

	event.Title = strings.TrimSpace(event.Title)
	if event.DOMSnapshot != nil && event.Title == "" {
		event.Title = strings.TrimSpace(event.DOMSnapshot.Title)
	}

	if len(bytes.TrimSpace(event.RawPayload)) == 0 {
		event.RawPayload = json.RawMessage(`{}`)
	}

	if strings.TrimSpace(event.ContentHash) == "" {
		event.ContentHash = computeEventHash(event)
	}

	return event, nil
}

func (s *IngestService) storeAndNormalize(
	ctx context.Context,
	event model.CaptureEventEnvelope,
) (model.IngestEventResult, error) {
	capturedAt := timestampFromUnixGuess(event.CapturedAt)
	sessionRef, err := s.upsertSession(ctx, event, capturedAt)
	if err != nil {
		return model.IngestEventResult{}, err
	}

	domSnapshotJSON, err := marshalOptional(event.DOMSnapshot)
	if err != nil {
		return model.IngestEventResult{}, fmt.Errorf("marshal dom snapshot: %w", err)
	}

	var eventID int64
	insertErr := s.pool.QueryRow(ctx, `
		INSERT INTO capture_events (
			capture_session_id,
			platform,
			capture_method,
			conversation_key,
			page_url,
			schema_version,
			title,
			raw_payload,
			dom_snapshot_json,
			content_hash,
			captured_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9::jsonb, $10, $11)
		ON CONFLICT (capture_session_id, content_hash) DO NOTHING
		RETURNING id`,
		sessionRef,
		event.Platform,
		event.CaptureMethod,
		event.ConversationKey,
		event.PageURL,
		event.SchemaVersion,
		nullableText(event.Title),
		string(event.RawPayload),
		nullableJSON(domSnapshotJSON),
		event.ContentHash,
		pgtype.Timestamptz{Time: capturedAt, Valid: true},
	).Scan(&eventID)
	if insertErr != nil {
		if insertErr == pgx.ErrNoRows {
			return model.IngestEventResult{Status: "duplicate"}, nil
		}
		return model.IngestEventResult{}, fmt.Errorf("insert capture event: %w", insertErr)
	}

	stored := model.StoredCaptureEvent{
		ID:              eventID,
		Platform:        event.Platform,
		CaptureMethod:   event.CaptureMethod,
		ConversationKey: event.ConversationKey,
		PageURL:         event.PageURL,
		Title:           event.Title,
		CapturedAt:      capturedAt,
		RawPayload:      append([]byte(nil), event.RawPayload...),
		DOMSnapshotJSON: domSnapshotJSON,
	}

	if err := s.normalizeStoredEvent(ctx, stored); err != nil {
		log.Printf("normalize capture event %d failed: %v", eventID, err)
	}

	return model.IngestEventResult{
		Status:  "accepted",
		EventID: eventID,
	}, nil
}

func (s *IngestService) upsertSession(
	ctx context.Context,
	event model.CaptureEventEnvelope,
	capturedAt time.Time,
) (int64, error) {
	var sessionRef int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO capture_sessions (
			agent_id,
			session_key,
			platform,
			browser_name,
			browser_version,
			target_id,
			page_url,
			conversation_key,
			last_seen_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (agent_id, session_key) DO UPDATE SET
			platform = EXCLUDED.platform,
			browser_name = EXCLUDED.browser_name,
			browser_version = EXCLUDED.browser_version,
			target_id = EXCLUDED.target_id,
			page_url = EXCLUDED.page_url,
			conversation_key = EXCLUDED.conversation_key,
			last_seen_at = EXCLUDED.last_seen_at
		RETURNING id`,
		event.AgentID,
		event.SessionID,
		event.Platform,
		nullableText(event.Browser.Name),
		nullableText(event.Browser.Version),
		nullableText(event.Browser.TargetID),
		event.PageURL,
		event.ConversationKey,
		pgtype.Timestamptz{Time: capturedAt, Valid: true},
	).Scan(&sessionRef)
	if err != nil {
		return 0, fmt.Errorf("upsert capture session: %w", err)
	}
	return sessionRef, nil
}

func (s *IngestService) normalizeStoredEvent(ctx context.Context, event model.StoredCaptureEvent) error {
	if event.CaptureMethod == string(model.CaptureMethodDOMReconcile) {
		skip, err := s.shouldSkipDOMReconcile(ctx, event)
		if err != nil {
			return err
		}
		if skip {
			return s.updateParseState(ctx, event.ID, parseStatusRawOnly, "network capture already processed")
		}
	}

	metadataApplied, err := s.applyConversationMetadataIfPresent(ctx, event)
	if err != nil {
		return err
	}

	req, status, detail, err := normalizeStoredEvent(event)
	if err != nil {
		if metadataApplied {
			return s.updateParseState(ctx, event.ID, parseStatusProcessed, "")
		}
		if updateErr := s.updateParseState(ctx, event.ID, status, detail); updateErr != nil {
			return updateErr
		}
		return err
	}

	if req == nil {
		if metadataApplied {
			return s.updateParseState(ctx, event.ID, parseStatusProcessed, "")
		}
		return s.updateParseState(ctx, event.ID, parseStatusRawOnly, detail)
	}

	if err := s.capture.ProcessCapture(ctx, req); err != nil {
		if updateErr := s.updateParseState(ctx, event.ID, parseStatusFailed, err.Error()); updateErr != nil {
			return updateErr
		}
		return err
	}

	return s.updateParseState(ctx, event.ID, parseStatusProcessed, "")
}

func (s *IngestService) applyConversationMetadataIfPresent(ctx context.Context, event model.StoredCaptureEvent) (bool, error) {
	metadata, err := s.extractConversationMetadata(ctx, event)
	if err != nil || metadata == nil {
		return false, err
	}

	conversationID := firstNonEmpty(metadata.ConversationID, event.ConversationKey)
	if conversationID == "" {
		return false, nil
	}
	if metadata.Model == nil && strings.TrimSpace(metadata.Title) == "" {
		return false, nil
	}

	if err := s.capture.UpsertConversationMetadata(
		ctx,
		event.Platform,
		conversationID,
		firstNonEmpty(metadata.Title, event.Title),
		metadata.Model,
		event.CapturedAt,
	); err != nil {
		return false, err
	}
	return true, nil
}

func (s *IngestService) extractConversationMetadata(ctx context.Context, event model.StoredCaptureEvent) (*conversationMetadata, error) {
	if event.CaptureMethod != string(model.CaptureMethodBrowserNetwork) {
		return nil, nil
	}

	switch event.Platform {
	case "gemini":
		return s.extractGeminiConversationMetadata(ctx, event)
	default:
		return nil, nil
	}
}

func (s *IngestService) extractGeminiConversationMetadata(ctx context.Context, event model.StoredCaptureEvent) (*conversationMetadata, error) {
	var payload model.NetworkCapturePayload
	if err := json.Unmarshal(event.RawPayload, &payload); err != nil || !hasNetworkPayload(payload) {
		return nil, nil
	}

	target := strings.ToLower(payload.URL)
	if !strings.Contains(target, "rpcids=hnvqhb") {
		return nil, nil
	}

	modelID := extractGeminiHistoryModelID(payload.ResponseBody)
	if modelID == "" {
		return nil, nil
	}

	catalog, err := s.lookupGeminiModelCatalog(ctx, event)
	if err != nil {
		return nil, err
	}

	modelSlug, ok := catalog[modelID]
	if !ok || strings.TrimSpace(modelSlug) == "" {
		return nil, nil
	}

	return &conversationMetadata{
		ConversationID: firstNonEmpty(
			extractConversationKeyFromNetworkPayload("gemini", payload),
			event.ConversationKey,
		),
		Title: event.Title,
		Model: &modelSlug,
	}, nil
}

func (s *IngestService) lookupGeminiModelCatalog(ctx context.Context, event model.StoredCaptureEvent) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT raw_payload::text
		FROM capture_events
		WHERE platform = 'gemini'
		  AND conversation_key = $1
		  AND raw_payload::text ILIKE '%otAQ7b%'
		ORDER BY ABS(EXTRACT(EPOCH FROM (captured_at - $2::timestamptz))) ASC
		LIMIT 5`,
		event.ConversationKey,
		pgtype.Timestamptz{Time: event.CapturedAt, Valid: true},
	)
	if err != nil {
		return nil, fmt.Errorf("query gemini model catalog: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var rawPayload string
		if err := rows.Scan(&rawPayload); err != nil {
			return nil, fmt.Errorf("scan gemini model catalog: %w", err)
		}

		var payload model.NetworkCapturePayload
		if err := json.Unmarshal([]byte(rawPayload), &payload); err != nil {
			continue
		}
		catalog := extractGeminiModelCatalog(payload.ResponseBody)
		if len(catalog) > 0 {
			return catalog, nil
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate gemini model catalog: %w", err)
	}

	return nil, nil
}

func (s *IngestService) updateParseState(
	ctx context.Context,
	eventID int64,
	status string,
	parseError string,
) error {
	var normalizedAt pgtype.Timestamptz
	if status == parseStatusProcessed || status == parseStatusRawOnly {
		normalizedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	}

	_, err := s.pool.Exec(ctx, `
		UPDATE capture_events
		SET parse_attempts = parse_attempts + 1,
			parse_status = $2,
			parse_error = NULLIF($3, ''),
			normalized_at = $4
		WHERE id = $1`,
		eventID,
		status,
		parseError,
		normalizedAt,
	)
	if err != nil {
		return fmt.Errorf("update parse state for event %d: %w", eventID, err)
	}
	return nil
}

func (s *IngestService) shouldSkipDOMReconcile(ctx context.Context, event model.StoredCaptureEvent) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM capture_events
			WHERE platform = $1
			  AND conversation_key = $2
			  AND capture_method = $3
			  AND parse_status = $4
			  AND id <> $5
		)`,
		event.Platform,
		event.ConversationKey,
		string(model.CaptureMethodBrowserNetwork),
		parseStatusProcessed,
		event.ID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check existing network capture for event %d: %w", event.ID, err)
	}
	return exists, nil
}

func normalizeStoredEvent(
	event model.StoredCaptureEvent,
) (*model.CaptureRequest, string, string, error) {
	snapshot, err := decodeSnapshot(event.DOMSnapshotJSON)
	if err != nil {
		return nil, parseStatusFailed, err.Error(), err
	}

	switch event.CaptureMethod {
	case string(model.CaptureMethodLegacyCapture), string(model.CaptureMethodDOMReconcile):
		if req, ok := captureFromSnapshot(event, snapshot); ok {
			return req, parseStatusProcessed, "", nil
		}
		return nil, parseStatusRawOnly, "dom snapshot contained no messages", nil
	case string(model.CaptureMethodBrowserNetwork):
		req, parseErr := captureFromNetwork(event)
		if parseErr == nil {
			return req, parseStatusProcessed, "", nil
		}
		if req, ok := captureFromSnapshot(event, snapshot); ok {
			return req, parseStatusProcessed, "", nil
		}
		return nil, parseStatusRawOnly, parseErr.Error(), parseErr
	default:
		if req, ok := captureFromSnapshot(event, snapshot); ok {
			return req, parseStatusProcessed, "", nil
		}
		return nil, parseStatusRawOnly, fmt.Sprintf("no normalizer for capture method %q", event.CaptureMethod), nil
	}
}

func captureFromNetwork(event model.StoredCaptureEvent) (*model.CaptureRequest, error) {
	switch event.Platform {
	case "chatgpt":
		return captureFromChatGPTNetwork(event)
	case "claude":
		return captureFromClaudeNetwork(event)
	case "gemini":
		return captureFromGeminiNetwork(event)
	default:
		return captureFromGenericNetwork(event, networkParserConfig{
			Platform:       event.Platform,
			UserRoles:      []string{"user"},
			AssistantRoles: []string{"assistant"},
			UserTextKeys:   []string{"parts", "text", "content", "prompt", "message"},
			ReplyTextKeys:  []string{"text", "content", "output", "completion", "response"},
			ModelKeys:      []string{"model", "model_slug", "modelSlug"},
			IDKeys:         []string{"message_id", "messageId", "id"},
		})
	}
}

func captureFromSnapshot(event model.StoredCaptureEvent, snapshot *model.DOMSnapshot) (*model.CaptureRequest, bool) {
	if snapshot == nil {
		return nil, false
	}

	messages := make([]model.CaptureMessage, 0, len(snapshot.Messages))
	hasUser := false
	hasAssistant := false
	for _, message := range snapshot.Messages {
		if strings.TrimSpace(message.Content) == "" {
			continue
		}
		switch message.Role {
		case "user":
			hasUser = true
		case "assistant":
			hasAssistant = true
		}
		messages = append(messages, message)
	}
	if len(messages) == 0 || !hasUser || !hasAssistant {
		return nil, false
	}

	return &model.CaptureRequest{
		Platform:       event.Platform,
		ConversationID: event.ConversationKey,
		Title:          firstNonEmpty(snapshot.Title, event.Title),
		Messages:       messages,
		Snapshot:       true,
	}, true
}

func captureFromChatGPTNetwork(event model.StoredCaptureEvent) (*model.CaptureRequest, error) {
	var payload model.NetworkCapturePayload
	if err := json.Unmarshal(event.RawPayload, &payload); err == nil && hasNetworkPayload(payload) {
		return buildChatGPTCaptureFromNetwork(event, payload)
	}

	var legacy model.ChatGPTNetworkPayload
	if err := json.Unmarshal(event.RawPayload, &legacy); err == nil && legacy.Response.Content != "" {
		return buildChatGPTCaptureFromLegacy(event, legacy), nil
	}

	return nil, fmt.Errorf("unsupported chatgpt network payload")
}

func buildChatGPTCaptureFromNetwork(
	event model.StoredCaptureEvent,
	payload model.NetworkCapturePayload,
) (*model.CaptureRequest, error) {
	requestInfo, err := decodeChatGPTRequest(payload.RequestBody)
	if err != nil {
		return nil, err
	}

	assistant := decodeChatGPTResponse(payload.ResponseBody)
	conversationID := firstNonEmpty(assistant.ConversationID, requestInfo.ConversationID, event.ConversationKey)
	if conversationID == "" {
		return nil, fmt.Errorf("missing chatgpt conversation id")
	}
	if requestInfo.UserContent == "" || assistant.Content == "" {
		return nil, fmt.Errorf("chatgpt network payload missing message content")
	}

	return &model.CaptureRequest{
		Platform:       "chatgpt",
		ConversationID: conversationID,
		Title:          event.Title,
		Messages: []model.CaptureMessage{
			{
				ID:        requestInfo.UserMessageID,
				Role:      "user",
				Content:   requestInfo.UserContent,
				Timestamp: float64(event.CapturedAt.Unix()),
			},
			{
				ID:        assistant.MessageID,
				Role:      "assistant",
				Content:   assistant.Content,
				Model:     assistant.Model,
				Timestamp: float64(event.CapturedAt.Unix()),
			},
		},
	}, nil
}

func buildChatGPTCaptureFromLegacy(
	event model.StoredCaptureEvent,
	payload model.ChatGPTNetworkPayload,
) *model.CaptureRequest {
	conversationID := firstNonEmpty(payload.Response.ConversationID, event.ConversationKey)
	return &model.CaptureRequest{
		Platform:       "chatgpt",
		ConversationID: conversationID,
		Title:          event.Title,
		Messages: []model.CaptureMessage{
			{
				ID:        payload.UserMessageID,
				Role:      "user",
				Content:   payload.UserContent,
				Timestamp: float64(event.CapturedAt.Unix()),
			},
			{
				ID:        payload.Response.MessageID,
				Role:      "assistant",
				Content:   payload.Response.Content,
				Model:     payload.Response.Model,
				Timestamp: float64(event.CapturedAt.Unix()),
			},
		},
	}
}

type chatGPTRequestInfo struct {
	ConversationID string
	UserMessageID  string
	UserContent    string
}

func decodeChatGPTRequest(body string) (chatGPTRequestInfo, error) {
	type requestBody struct {
		ConversationID string `json:"conversation_id"`
		Messages       []struct {
			ID     string `json:"id"`
			Author struct {
				Role string `json:"role"`
			} `json:"author"`
			Content struct {
				Parts []string `json:"parts"`
			} `json:"content"`
		} `json:"messages"`
	}

	var parsed requestBody
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		return chatGPTRequestInfo{}, fmt.Errorf("invalid chatgpt request body: %w", err)
	}

	for _, message := range parsed.Messages {
		if message.Author.Role != "" && message.Author.Role != "user" {
			continue
		}
		content := strings.TrimSpace(strings.Join(message.Content.Parts, ""))
		if content == "" {
			continue
		}
		return chatGPTRequestInfo{
			ConversationID: parsed.ConversationID,
			UserMessageID:  message.ID,
			UserContent:    content,
		}, nil
	}

	return chatGPTRequestInfo{ConversationID: parsed.ConversationID}, fmt.Errorf("chatgpt request body contained no user message")
}

type chatGPTAssistantInfo struct {
	ConversationID string
	MessageID      string
	Content        string
	Model          *string
}

func decodeChatGPTResponse(body string) chatGPTAssistantInfo {
	body = strings.TrimSpace(body)
	if body == "" {
		return chatGPTAssistantInfo{}
	}

	if strings.Contains(body, "data:") {
		result := chatGPTAssistantInfo{}
		for _, line := range strings.Split(body, "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			chunk := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if chunk == "" || chunk == "[DONE]" {
				continue
			}
			if info, ok := decodeChatGPTResponseChunk([]byte(chunk)); ok {
				if info.ConversationID != "" {
					result.ConversationID = info.ConversationID
				}
				if info.MessageID != "" {
					result.MessageID = info.MessageID
				}
				if info.Model != nil {
					result.Model = info.Model
				}
				if info.Content != "" {
					result.Content = info.Content
				}
			}
		}
		return result
	}

	info, _ := decodeChatGPTResponseChunk([]byte(body))
	return info
}

func decodeChatGPTResponseChunk(body []byte) (chatGPTAssistantInfo, bool) {
	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		return chatGPTAssistantInfo{}, false
	}

	info := chatGPTAssistantInfo{}
	if conversationID, ok := parsed["conversation_id"].(string); ok {
		info.ConversationID = conversationID
	}

	message, ok := parsed["message"].(map[string]any)
	if !ok {
		return info, info.Content != "" || info.ConversationID != ""
	}

	if messageID, ok := message["id"].(string); ok {
		info.MessageID = messageID
	}

	if author, ok := message["author"].(map[string]any); ok {
		if metadata, ok := author["metadata"].(map[string]any); ok {
			if modelValue, ok := metadata["model_slug"].(string); ok && strings.TrimSpace(modelValue) != "" {
				modelValue = strings.ToLower(strings.TrimSpace(modelValue))
				info.Model = &modelValue
			}
		}
	}

	if metadata, ok := message["metadata"].(map[string]any); ok && info.Model == nil {
		if modelValue, ok := metadata["model_slug"].(string); ok && strings.TrimSpace(modelValue) != "" {
			modelValue = strings.ToLower(strings.TrimSpace(modelValue))
			info.Model = &modelValue
		}
	}

	if content, ok := message["content"].(map[string]any); ok {
		if parts, ok := content["parts"].([]any); ok {
			textParts := make([]string, 0, len(parts))
			for _, part := range parts {
				if value, ok := part.(string); ok {
					value = strings.TrimSpace(value)
					if value != "" {
						textParts = append(textParts, value)
					}
				}
			}
			info.Content = strings.TrimSpace(strings.Join(textParts, "\n\n"))
		}
	}

	return info, info.Content != "" || info.ConversationID != "" || info.MessageID != ""
}

func decodeSnapshot(raw []byte) (*model.DOMSnapshot, error) {
	if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, nil
	}

	var snapshot model.DOMSnapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return nil, fmt.Errorf("invalid dom snapshot json: %w", err)
	}
	return &snapshot, nil
}

func hasNetworkPayload(payload model.NetworkCapturePayload) bool {
	return payload.URL != "" || payload.RequestBody != "" || payload.ResponseBody != ""
}

func marshalOptional(value any) ([]byte, error) {
	if value == nil {
		return nil, nil
	}
	return json.Marshal(value)
}

func nullableText(value string) pgtype.Text {
	value = strings.TrimSpace(value)
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func nullableJSON(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return string(value)
}

func computeEventHash(event model.CaptureEventEnvelope) string {
	hasher := sha256.New()
	writeHashPart(hasher, event.Platform)
	writeHashPart(hasher, event.CaptureMethod)
	writeHashPart(hasher, event.SessionID)
	writeHashPart(hasher, event.ConversationKey)
	writeHashPart(hasher, event.PageURL)
	writeHashPart(hasher, fmt.Sprintf("%d", event.CapturedAt))
	writeHashPart(hasher, string(event.RawPayload))
	if event.DOMSnapshot != nil {
		if encoded, err := json.Marshal(event.DOMSnapshot); err == nil {
			writeHashPart(hasher, string(encoded))
		}
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func writeHashPart(hasher hash.Hash, value string) {
	_, _ = hasher.Write([]byte(value))
	_, _ = hasher.Write([]byte{0})
}

func legacySourceToMethod(source string) string {
	switch strings.TrimSpace(source) {
	case "dom_snapshot", "dom_fallback":
		return string(model.CaptureMethodDOMReconcile)
	case "chatgpt_network", "network_capture":
		return string(model.CaptureMethodBrowserNetwork)
	default:
		return string(model.CaptureMethodLegacyCapture)
	}
}

func timestampFromUnixGuess(value int64) time.Time {
	if value <= 0 {
		return time.Now()
	}
	if value > 1e12 {
		return time.UnixMilli(value)
	}
	return time.Unix(value, 0)
}

func defaultPlatform(platform string) string {
	platform = strings.TrimSpace(strings.ToLower(platform))
	if platform == "" {
		return "chatgpt"
	}
	return platform
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
