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
