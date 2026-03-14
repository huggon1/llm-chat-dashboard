package service

import (
	"context"
	"fmt"
	"time"

	db "llm-dashboard/internal/database/generated"

	"github.com/jackc/pgx/v5/pgtype"
)

type StatsService struct {
	queries *db.Queries
}

func NewStatsService(q *db.Queries) *StatsService {
	return &StatsService{queries: q}
}

type Overview struct {
	TotalConversations int64      `json:"totalConversations"`
	TotalMessages      int64      `json:"totalMessages"`
	TotalPlatforms     int64      `json:"totalPlatforms"`
	Earliest           *time.Time `json:"earliest"`
	Latest             *time.Time `json:"latest"`
}

func (s *StatsService) GetOverview(ctx context.Context) (*Overview, error) {
	row, err := s.queries.StatsOverview(ctx)
	if err != nil {
		return nil, fmt.Errorf("stats overview: %w", err)
	}

	o := &Overview{
		TotalConversations: row.TotalConversations,
		TotalMessages:      row.TotalMessages,
		TotalPlatforms:     row.TotalPlatforms,
	}

	if t, ok := row.EarliestConversation.(time.Time); ok {
		o.Earliest = &t
	}
	if t, ok := row.LatestConversation.(time.Time); ok {
		o.Latest = &t
	}

	return o, nil
}

type UsagePoint struct {
	Date              string `json:"date"`
	ConversationCount int64  `json:"conversations"`
	MessageCount      int64  `json:"messages"`
}

func (s *StatsService) GetUsage(ctx context.Context, from, to time.Time) ([]UsagePoint, error) {
	rows, err := s.queries.StatsUsageByDay(ctx, db.StatsUsageByDayParams{
		FromDate: pgtype.Timestamptz{Time: from, Valid: true},
		ToDate:   pgtype.Timestamptz{Time: to, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("stats usage: %w", err)
	}

	points := make([]UsagePoint, len(rows))
	for i, r := range rows {
		points[i] = UsagePoint{
			Date:              r.Date.Time.Format("2006-01-02"),
			ConversationCount: r.ConversationCount,
			MessageCount:      r.MessageCount,
		}
	}

	return points, nil
}

type ModelStat struct {
	Model string `json:"model"`
	Count int64  `json:"count"`
}

func (s *StatsService) GetModelDistribution(ctx context.Context) ([]ModelStat, error) {
	rows, err := s.queries.StatsModelDistribution(ctx)
	if err != nil {
		return nil, fmt.Errorf("stats models: %w", err)
	}

	stats := make([]ModelStat, len(rows))
	for i, r := range rows {
		stats[i] = ModelStat{
			Model: r.Model,
			Count: r.Count,
		}
	}

	return stats, nil
}
