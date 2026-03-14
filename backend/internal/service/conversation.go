package service

import (
	"context"
	"fmt"

	db "llm-dashboard/internal/database/generated"
	"llm-dashboard/internal/model"
)

type ConversationService struct {
	queries *db.Queries
}

func NewConversationService(q *db.Queries) *ConversationService {
	return &ConversationService{queries: q}
}

func (s *ConversationService) List(ctx context.Context, page, perPage int) ([]model.Conversation, int64, error) {
	offset := (page - 1) * perPage

	rows, err := s.queries.ListConversations(ctx, db.ListConversationsParams{
		Limit:  int32(perPage),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list conversations: %w", err)
	}

	total, err := s.queries.CountConversations(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count conversations: %w", err)
	}

	convos := make([]model.Conversation, len(rows))
	for i, r := range rows {
		convos[i] = model.Conversation{
			ID:                  r.ID,
			ExternalID:          r.ExternalID,
			Title:               r.Title,
			CreatedAt:           r.CreatedAt.Time,
			UpdatedAt:           r.UpdatedAt.Time,
			MessageCount:        int(r.MessageCount),
			ModelSlug:           ptrIfValid(r.ModelSlug.String, r.ModelSlug.Valid),
			PlatformName:        r.PlatformName,
			PlatformDisplayName: r.PlatformDisplayName,
		}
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

func (s *ConversationService) Search(ctx context.Context, query string, page, perPage int) ([]model.Conversation, int64, error) {
	offset := (page - 1) * perPage

	rows, err := s.queries.SearchConversations(ctx, db.SearchConversationsParams{
		Query:  query,
		Limit:  int32(perPage),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("search conversations: %w", err)
	}

	total, err := s.queries.CountSearchConversations(ctx, query)
	if err != nil {
		return nil, 0, fmt.Errorf("count search: %w", err)
	}

	convos := make([]model.Conversation, len(rows))
	for i, r := range rows {
		convos[i] = model.Conversation{
			ID:                  r.ID,
			ExternalID:          r.ExternalID,
			Title:               r.Title,
			CreatedAt:           r.CreatedAt.Time,
			UpdatedAt:           r.UpdatedAt.Time,
			MessageCount:        int(r.MessageCount),
			ModelSlug:           ptrIfValid(r.ModelSlug.String, r.ModelSlug.Valid),
			PlatformName:        r.PlatformName,
			PlatformDisplayName: r.PlatformDisplayName,
		}
	}

	return convos, total, nil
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
