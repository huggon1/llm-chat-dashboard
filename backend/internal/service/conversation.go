package service

import (
	"context"
	"fmt"
	"time"

	db "llm-dashboard/internal/database/generated"
	"llm-dashboard/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ConversationService struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewConversationService(pool *pgxpool.Pool, q *db.Queries) *ConversationService {
	return &ConversationService{queries: q, pool: pool}
}

func (s *ConversationService) List(ctx context.Context, filters model.ConversationFilters, page, perPage int) ([]model.Conversation, int64, error) {
	offset := (page - 1) * perPage
	whereClause, args, next := buildConversationWhere(filters, 1, true)

	listArgs := append(append([]any{}, args...), perPage, offset)
	query := fmt.Sprintf(`
		SELECT c.id, c.external_id, c.title, c.created_at, c.updated_at,
		       c.message_count, c.model_slug,
		       p.name AS platform_name, p.display_name AS platform_display_name
		FROM conversations c
		JOIN platforms p ON c.platform_id = p.id
		WHERE %s
		ORDER BY c.updated_at DESC
		LIMIT $%d OFFSET $%d`, whereClause, next, next+1)

	rows, err := s.pool.Query(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list conversations: %w", err)
	}
	defer rows.Close()

	convos := make([]model.Conversation, 0)
	for rows.Next() {
		var conv model.Conversation
		var createdAt, updatedAt time.Time
		if err := rows.Scan(
			&conv.ID,
			&conv.ExternalID,
			&conv.Title,
			&createdAt,
			&updatedAt,
			&conv.MessageCount,
			&conv.ModelSlug,
			&conv.PlatformName,
			&conv.PlatformDisplayName,
		); err != nil {
			return nil, 0, fmt.Errorf("scan conversation: %w", err)
		}
		conv.CreatedAt = createdAt
		conv.UpdatedAt = updatedAt
		convos = append(convos, conv)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate conversations: %w", err)
	}

	var total int64
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM conversations c
		JOIN platforms p ON c.platform_id = p.id
		WHERE %s`, whereClause)
	if err := s.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count conversations: %w", err)
	}

	return convos, total, nil
}

func (s *ConversationService) GetDetail(ctx context.Context, id int64) (*model.Conversation, error) {
	row, err := s.queries.GetConversation(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get conversation: %w", err)
	}

	msgs, err := s.queries.GetMessagesByConversation(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get messages: %w", err)
	}

	messages := make([]model.Message, len(msgs))
	for i, m := range msgs {
		messages[i] = model.Message{
			ID:            m.ID,
			ExternalID:    ptrIfValid(m.ExternalID.String, m.ExternalID.Valid),
			Role:          m.Role,
			Content:       m.Content,
			ModelSlug:     ptrIfValid(m.ModelSlug.String, m.ModelSlug.Valid),
			SortOrder:     int(m.SortOrder),
			TokenEstimate: ptrIntIfValid(m.TokenEstimate.Int32, m.TokenEstimate.Valid),
		}
		if m.CreatedAt.Valid {
			t := m.CreatedAt.Time
			messages[i].CreatedAt = &t
		}
	}

	conv := &model.Conversation{
		ID:                  row.ID,
		ExternalID:          row.ExternalID,
		Title:               row.Title,
		CreatedAt:           row.CreatedAt.Time,
		UpdatedAt:           row.UpdatedAt.Time,
		MessageCount:        int(row.MessageCount),
		ModelSlug:           ptrIfValid(row.ModelSlug.String, row.ModelSlug.Valid),
		PlatformName:        row.PlatformName,
		PlatformDisplayName: row.PlatformDisplayName,
		Messages:            messages,
	}

	return conv, nil
}

func (s *ConversationService) Search(ctx context.Context, query string, page, perPage int, filters model.ConversationFilters) ([]model.Conversation, int64, error) {
	filters.Query = query
	return s.List(ctx, filters, page, perPage)
}

func ptrIfValid(s string, valid bool) *string {
	if !valid {
		return nil
	}
	return &s
}

func ptrIntIfValid(i int32, valid bool) *int {
	if !valid {
		return nil
	}
	v := int(i)
	return &v
}
