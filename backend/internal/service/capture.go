package service

import (
	"context"
	"fmt"
	"time"

	db "llm-dashboard/internal/database/generated"
	"llm-dashboard/internal/model"

	"github.com/jackc/pgx/v5/pgtype"
)

type CaptureService struct {
	queries *db.Queries
}

func NewCaptureService(q *db.Queries) *CaptureService {
	return &CaptureService{queries: q}
}

func (s *CaptureService) ProcessCapture(ctx context.Context, req *model.CaptureRequest) error {
	// Get platform
	platform, err := s.queries.GetPlatformByName(ctx, req.Platform)
	if err != nil {
		return fmt.Errorf("unknown platform %q: %w", req.Platform, err)
	}

	if len(req.Messages) == 0 {
		return nil
	}

	// Determine conversation timestamps
	var earliest, latest float64
	var primaryModel *string
	modelCounts := make(map[string]int)

	for _, m := range req.Messages {
		if earliest == 0 || (m.Timestamp > 0 && m.Timestamp < earliest) {
			earliest = m.Timestamp
		}
		if m.Timestamp > latest {
			latest = m.Timestamp
		}
		if m.Model != nil && *m.Model != "" {
			modelCounts[*m.Model]++
		}
	}

	// Find most common model
	maxCount := 0
	for m, c := range modelCounts {
		if c > maxCount {
			maxCount = c
			model := m
			primaryModel = &model
		}
	}

	createdAt := time.Unix(int64(earliest), 0)
	updatedAt := time.Unix(int64(latest), 0)
	if earliest == 0 {
		createdAt = time.Now()
	}
	if latest == 0 {
		updatedAt = time.Now()
	}

	var modelSlug pgtype.Text
	if primaryModel != nil {
		modelSlug = pgtype.Text{String: *primaryModel, Valid: true}
	}

	// Upsert conversation
	convID, err := s.queries.UpsertConversation(ctx, db.UpsertConversationParams{
		PlatformID:   int32(platform.ID),
		ExternalID:   req.ConversationID,
		Title:        req.Title,
		CreatedAt:    pgtype.Timestamptz{Time: createdAt, Valid: true},
		UpdatedAt:    pgtype.Timestamptz{Time: updatedAt, Valid: true},
		MessageCount: int32(len(req.Messages)),
		ModelSlug:    modelSlug,
	})
	if err != nil {
		return fmt.Errorf("upsert conversation: %w", err)
	}

	// Upsert messages
	for i, m := range req.Messages {
		var msgModel pgtype.Text
		if m.Model != nil && *m.Model != "" {
			msgModel = pgtype.Text{String: *m.Model, Valid: true}
		}

		var msgCreatedAt pgtype.Timestamptz
		if m.Timestamp > 0 {
			msgCreatedAt = pgtype.Timestamptz{Time: time.Unix(int64(m.Timestamp), 0), Valid: true}
		}

		var tokenEst pgtype.Int4
		if len(m.Content) > 0 {
			tokenEst = pgtype.Int4{Int32: int32(len(m.Content) / 4), Valid: true}
		}

		var extID pgtype.Text
		if m.ID != "" {
			extID = pgtype.Text{String: m.ID, Valid: true}
		}

		err := s.queries.UpsertMessage(ctx, db.UpsertMessageParams{
			ConversationID: convID,
			ExternalID:     extID,
			Role:           m.Role,
			Content:        m.Content,
			ModelSlug:      msgModel,
			CreatedAt:      msgCreatedAt,
			SortOrder:      int32(i),
			TokenEstimate:  tokenEst,
		})
		if err != nil {
			return fmt.Errorf("upsert message %d: %w", i, err)
		}
	}

	return nil
}
