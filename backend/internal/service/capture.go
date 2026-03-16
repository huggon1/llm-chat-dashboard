package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	db "llm-dashboard/internal/database/generated"
	"llm-dashboard/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CaptureService struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewCaptureService(pool *pgxpool.Pool, q *db.Queries) *CaptureService {
	return &CaptureService{queries: q, pool: pool}
}

func (s *CaptureService) ProcessCapture(ctx context.Context, req *model.CaptureRequest) error {
	if len(req.Messages) == 0 {
		return nil
	}

	platformID, err := s.ensurePlatform(ctx, req.Platform)
	if err != nil {
		return err
	}

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin capture tx: %w", err)
	}
	defer tx.Rollback(ctx)

	queries := s.queries.WithTx(tx)
	createdAt, updatedAt, primaryModel := captureTiming(req.Messages)

	var modelSlug pgtype.Text
	if primaryModel != nil {
		modelSlug = pgtype.Text{String: *primaryModel, Valid: true}
	}

	convID, err := queries.UpsertConversation(ctx, db.UpsertConversationParams{
		PlatformID:   platformID,
		ExternalID:   req.ConversationID,
		Title:        fallbackTitle(req.Title),
		CreatedAt:    pgtype.Timestamptz{Time: createdAt, Valid: true},
		UpdatedAt:    pgtype.Timestamptz{Time: updatedAt, Valid: true},
		MessageCount: int32(len(req.Messages)),
		ModelSlug:    modelSlug,
	})
	if err != nil {
		return fmt.Errorf("upsert conversation: %w", err)
	}

	if primaryModel == nil {
		if existingModel, err := s.loadConversationModel(ctx, tx, convID); err == nil && existingModel != nil {
			primaryModel = existingModel
		} else if err != nil {
			return err
		}
	}
	if primaryModel != nil {
		for i := range req.Messages {
			if req.Messages[i].Role != "assistant" || req.Messages[i].Model != nil {
				continue
			}
			modelValue := *primaryModel
			req.Messages[i].Model = &modelValue
		}
	}

	existingSortOrders, nextSortOrder, err := s.loadSortOrderState(ctx, tx, convID)
	if err != nil {
		return err
	}

	for i, msg := range req.Messages {
		sortOrder := int32(i)
		if !req.Snapshot {
			sortOrder = nextSortOrder
			if msg.ID != "" {
				if existing, ok := existingSortOrders[msg.ID]; ok {
					sortOrder = existing
				} else {
					nextSortOrder++
				}
			} else {
				nextSortOrder++
			}
		}

		if err := s.upsertMessage(ctx, tx, convID, sortOrder, msg); err != nil {
			return fmt.Errorf("upsert message %d: %w", i, err)
		}
	}

	if err := queries.UpdateConversationMessageCount(ctx, convID); err != nil {
		return fmt.Errorf("update message count: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit capture tx: %w", err)
	}

	return nil
}

func (s *CaptureService) UpsertConversationMetadata(
	ctx context.Context,
	platform string,
	conversationID string,
	title string,
	model *string,
	updatedAt time.Time,
) error {
	if strings.TrimSpace(conversationID) == "" {
		return nil
	}

	platformID, err := s.ensurePlatform(ctx, platform)
	if err != nil {
		return err
	}
	if updatedAt.IsZero() {
		updatedAt = time.Now()
	}

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin metadata tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var conversationRowID int64
	err = tx.QueryRow(ctx, `
		SELECT id
		FROM conversations
		WHERE platform_id = $1 AND external_id = $2`,
		platformID,
		conversationID,
	).Scan(&conversationRowID)

	var modelSlug pgtype.Text
	if model != nil && strings.TrimSpace(*model) != "" {
		modelValue := strings.TrimSpace(*model)
		modelSlug = pgtype.Text{String: modelValue, Valid: true}
	}

	switch err {
	case nil:
		_, err = tx.Exec(ctx, `
			UPDATE conversations
			SET title = CASE
					WHEN COALESCE(title, '') IN ('', 'New chat') AND NULLIF($2, '') IS NOT NULL THEN $2
					ELSE title
				END,
				updated_at = GREATEST(updated_at, $3),
				model_slug = COALESCE($4, model_slug)
			WHERE id = $1`,
			conversationRowID,
			strings.TrimSpace(title),
			pgtype.Timestamptz{Time: updatedAt, Valid: true},
			modelSlug,
		)
		if err != nil {
			return fmt.Errorf("update conversation metadata: %w", err)
		}
	case pgx.ErrNoRows:
		err = tx.QueryRow(ctx, `
			INSERT INTO conversations (
				platform_id,
				external_id,
				title,
				created_at,
				updated_at,
				message_count,
				model_slug
			)
			VALUES ($1, $2, $3, $4, $4, 0, $5)
			RETURNING id`,
			platformID,
			conversationID,
			fallbackTitle(title),
			pgtype.Timestamptz{Time: updatedAt, Valid: true},
			modelSlug,
		).Scan(&conversationRowID)
		if err != nil {
			return fmt.Errorf("insert conversation metadata: %w", err)
		}
	default:
		return fmt.Errorf("load conversation for metadata: %w", err)
	}

	if modelSlug.Valid {
		_, err = tx.Exec(ctx, `
			UPDATE messages
			SET model_slug = $2
			WHERE conversation_id = $1
			  AND role = 'assistant'
			  AND COALESCE(model_slug, '') = ''`,
			conversationRowID,
			modelSlug,
		)
		if err != nil {
			return fmt.Errorf("backfill assistant model metadata: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit metadata tx: %w", err)
	}
	return nil
}

func captureTiming(messages []model.CaptureMessage) (time.Time, time.Time, *string) {
	var createdAt time.Time
	var updatedAt time.Time
	modelCounts := make(map[string]int)

	for _, msg := range messages {
		ts := timestampToTime(msg.Timestamp)
		if !ts.IsZero() && (createdAt.IsZero() || ts.Before(createdAt)) {
			createdAt = ts
		}
		if !ts.IsZero() && ts.After(updatedAt) {
			updatedAt = ts
		}
		if msg.Model != nil && *msg.Model != "" {
			modelCounts[*msg.Model]++
		}
	}

	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}

	var primaryModel *string
	maxCount := 0
	for modelName, count := range modelCounts {
		if count > maxCount {
			maxCount = count
			modelValue := modelName
			primaryModel = &modelValue
		}
	}

	return createdAt, updatedAt, primaryModel
}

func (s *CaptureService) loadSortOrderState(ctx context.Context, tx pgx.Tx, conversationID int64) (map[string]int32, int32, error) {
	rows, err := tx.Query(ctx, `
		SELECT external_id, sort_order
		FROM messages
		WHERE conversation_id = $1`, conversationID)
	if err != nil {
		return nil, 0, fmt.Errorf("load message sort orders: %w", err)
	}
	defer rows.Close()

	sortOrders := make(map[string]int32)
	var maxSortOrder int32 = -1
	for rows.Next() {
		var externalID pgtype.Text
		var sortOrder int32
		if err := rows.Scan(&externalID, &sortOrder); err != nil {
			return nil, 0, fmt.Errorf("scan sort order: %w", err)
		}
		if externalID.Valid && externalID.String != "" {
			sortOrders[externalID.String] = sortOrder
		}
		if sortOrder > maxSortOrder {
			maxSortOrder = sortOrder
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate sort orders: %w", err)
	}

	return sortOrders, maxSortOrder + 1, nil
}

func (s *CaptureService) loadConversationModel(ctx context.Context, tx pgx.Tx, conversationID int64) (*string, error) {
	var modelSlug pgtype.Text
	if err := tx.QueryRow(ctx, `
		SELECT model_slug
		FROM conversations
		WHERE id = $1`,
		conversationID,
	).Scan(&modelSlug); err != nil {
		return nil, fmt.Errorf("load conversation model: %w", err)
	}
	if !modelSlug.Valid || strings.TrimSpace(modelSlug.String) == "" {
		return nil, nil
	}
	value := strings.TrimSpace(modelSlug.String)
	return &value, nil
}

func (s *CaptureService) upsertMessage(
	ctx context.Context,
	tx pgx.Tx,
	conversationID int64,
	sortOrder int32,
	msg model.CaptureMessage,
) error {
	var msgModel pgtype.Text
	if msg.Model != nil && *msg.Model != "" {
		msgModel = pgtype.Text{String: *msg.Model, Valid: true}
	}

	var msgCreatedAt pgtype.Timestamptz
	if ts := timestampToTime(msg.Timestamp); !ts.IsZero() {
		msgCreatedAt = pgtype.Timestamptz{Time: ts, Valid: true}
	}

	var tokenEstimate pgtype.Int4
	if len(msg.Content) > 0 {
		tokenEstimate = pgtype.Int4{Int32: int32(len(msg.Content) / 4), Valid: true}
	}

	var externalID pgtype.Text
	if msg.ID != "" {
		externalID = pgtype.Text{String: msg.ID, Valid: true}
	}

	contentHash := hashText(strings.TrimSpace(msg.Content))
	dedupeKey := buildDedupeKey(msg, sortOrder, contentHash)

	_, err := tx.Exec(ctx, `
		INSERT INTO messages (
			conversation_id,
			external_id,
			role,
			content,
			model_slug,
			created_at,
			sort_order,
			token_estimate,
			content_hash,
			dedupe_key
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (conversation_id, dedupe_key) DO UPDATE SET
			external_id = COALESCE(EXCLUDED.external_id, messages.external_id),
			role = EXCLUDED.role,
			content = EXCLUDED.content,
			model_slug = EXCLUDED.model_slug,
			created_at = COALESCE(EXCLUDED.created_at, messages.created_at),
			sort_order = EXCLUDED.sort_order,
			token_estimate = EXCLUDED.token_estimate,
			content_hash = EXCLUDED.content_hash`,
		conversationID,
		externalID,
		msg.Role,
		msg.Content,
		msgModel,
		msgCreatedAt,
		sortOrder,
		tokenEstimate,
		contentHash,
		dedupeKey,
	)
	if err != nil {
		return err
	}

	return nil
}

func buildDedupeKey(msg model.CaptureMessage, sortOrder int32, contentHash string) string {
	if msg.ID != "" {
		return "ext:" + msg.ID
	}
	return fmt.Sprintf("fallback:%s:%06d:%s", msg.Role, sortOrder, contentHash[:16])
}

func hashText(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func timestampToTime(value float64) time.Time {
	if value <= 0 {
		return time.Time{}
	}
	if value > 1e12 {
		return time.UnixMilli(int64(value))
	}
	return time.Unix(int64(value), 0)
}

func fallbackTitle(title string) string {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return "New chat"
	}
	return trimmed
}

func (s *CaptureService) ensurePlatform(ctx context.Context, name string) (int32, error) {
	displayName := map[string]string{
		"chatgpt": "ChatGPT",
		"claude":  "Claude",
		"gemini":  "Gemini",
	}[name]
	if displayName == "" {
		displayName = strings.Title(name)
	}

	var id int32
	err := s.pool.QueryRow(ctx, `
		INSERT INTO platforms (name, display_name)
		VALUES ($1, $2)
		ON CONFLICT (name) DO UPDATE SET display_name = EXCLUDED.display_name
		RETURNING id`, name, displayName).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("ensure platform %q: %w", name, err)
	}
	return id, nil
}
