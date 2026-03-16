package service

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	db "llm-dashboard/internal/database/generated"
	"llm-dashboard/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StatsService struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewStatsService(pool *pgxpool.Pool, q *db.Queries) *StatsService {
	return &StatsService{queries: q, pool: pool}
}

type Overview struct {
	TotalConversations int64      `json:"totalConversations"`
	TotalMessages      int64      `json:"totalMessages"`
	TotalPlatforms     int64      `json:"totalPlatforms"`
	Earliest           *time.Time `json:"earliest"`
	Latest             *time.Time `json:"latest"`
}

type UsagePoint struct {
	Date              string `json:"date"`
	ConversationCount int64  `json:"conversations"`
	MessageCount      int64  `json:"messages"`
}

type ModelStat struct {
	Model string `json:"model"`
	Count int64  `json:"count"`
}

func (s *StatsService) GetOverview(ctx context.Context, filters model.ConversationFilters) (*Overview, error) {
	whereClause, args, _ := buildMessageWhere(filters, 1)
	query := fmt.Sprintf(`
		SELECT COUNT(DISTINCT c.id),
		       COUNT(*) AS message_count,
		       COUNT(DISTINCT c.platform_id),
		       MIN(COALESCE(m.created_at, c.updated_at)),
		       MAX(COALESCE(m.created_at, c.updated_at))
		FROM messages m
		JOIN conversations c ON m.conversation_id = c.id
		JOIN platforms p ON c.platform_id = p.id
		WHERE %s`, whereClause)

	var overview Overview
	if err := s.pool.QueryRow(ctx, query, args...).Scan(
		&overview.TotalConversations,
		&overview.TotalMessages,
		&overview.TotalPlatforms,
		&overview.Earliest,
		&overview.Latest,
	); err != nil {
		return nil, fmt.Errorf("stats overview: %w", err)
	}

	return &overview, nil
}

func (s *StatsService) GetUsage(ctx context.Context, filters model.ConversationFilters, granularity string) ([]UsagePoint, error) {
	switch granularity {
	case "", "day":
		granularity = "day"
	case "week", "month":
	default:
		return nil, fmt.Errorf("unsupported granularity %q", granularity)
	}

	whereClause, args, _ := buildMessageWhere(filters, 1)
	query := fmt.Sprintf(`
		SELECT DATE_TRUNC('%s', COALESCE(m.created_at, c.updated_at)) AS bucket,
		       COUNT(DISTINCT c.id) AS conversation_count,
		       COUNT(*) AS message_count
		FROM messages m
		JOIN conversations c ON m.conversation_id = c.id
		JOIN platforms p ON c.platform_id = p.id
		WHERE %s
		GROUP BY bucket
		ORDER BY bucket`, granularity, whereClause)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("stats usage: %w", err)
	}
	defer rows.Close()

	points := make([]UsagePoint, 0)
	for rows.Next() {
		var bucket time.Time
		var point UsagePoint
		if err := rows.Scan(&bucket, &point.ConversationCount, &point.MessageCount); err != nil {
			return nil, fmt.Errorf("scan usage: %w", err)
		}
		point.Date = bucket.Format("2006-01-02")
		points = append(points, point)
	}
	return points, rows.Err()
}

func (s *StatsService) GetModelDistribution(ctx context.Context, filters model.ConversationFilters) ([]ModelStat, error) {
	whereClause, args, _ := buildMessageWhere(filters, 1)
	query := fmt.Sprintf(`
		SELECT COALESCE(c.model_slug, 'unknown') AS model, COUNT(DISTINCT c.id) AS count
		FROM messages m
		JOIN conversations c ON m.conversation_id = c.id
		JOIN platforms p ON c.platform_id = p.id
		WHERE %s
		GROUP BY COALESCE(c.model_slug, 'unknown')
		ORDER BY count DESC`, whereClause)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("stats models: %w", err)
	}
	defer rows.Close()

	stats := make([]ModelStat, 0)
	for rows.Next() {
		var item ModelStat
		if err := rows.Scan(&item.Model, &item.Count); err != nil {
			return nil, fmt.Errorf("scan model stat: %w", err)
		}
		stats = append(stats, item)
	}
	return stats, rows.Err()
}

func (s *StatsService) GetPlatformDistribution(ctx context.Context, filters model.ConversationFilters) ([]model.PlatformStat, error) {
	whereClause, args, _ := buildMessageWhere(filters, 1)
	query := fmt.Sprintf(`
		SELECT p.display_name, COUNT(DISTINCT c.id)
		FROM messages m
		JOIN conversations c ON m.conversation_id = c.id
		JOIN platforms p ON c.platform_id = p.id
		WHERE %s
		GROUP BY p.display_name
		ORDER BY COUNT(DISTINCT c.id) DESC`, whereClause)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("platform distribution: %w", err)
	}
	defer rows.Close()

	stats := make([]model.PlatformStat, 0)
	for rows.Next() {
		var item model.PlatformStat
		if err := rows.Scan(&item.Platform, &item.Count); err != nil {
			return nil, fmt.Errorf("scan platform stat: %w", err)
		}
		stats = append(stats, item)
	}
	return stats, rows.Err()
}

func (s *StatsService) GetActivityHours(ctx context.Context, filters model.ConversationFilters) ([]model.ActivityHour, error) {
	whereClause, args, _ := buildMessageWhere(filters, 1)
	query := fmt.Sprintf(`
		SELECT EXTRACT(HOUR FROM COALESCE(m.created_at, c.updated_at))::INT AS hour_bucket,
		       COUNT(*) AS message_count
		FROM messages m
		JOIN conversations c ON m.conversation_id = c.id
		JOIN platforms p ON c.platform_id = p.id
		WHERE %s
		GROUP BY hour_bucket
		ORDER BY hour_bucket`, whereClause)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("activity hours: %w", err)
	}
	defer rows.Close()

	counts := make(map[int]int64)
	for rows.Next() {
		var hour int
		var count int64
		if err := rows.Scan(&hour, &count); err != nil {
			return nil, fmt.Errorf("scan activity hour: %w", err)
		}
		counts[hour] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]model.ActivityHour, 24)
	for hour := 0; hour < 24; hour++ {
		result[hour] = model.ActivityHour{Hour: hour, Count: counts[hour]}
	}
	return result, nil
}

func (s *StatsService) GetKeywords(ctx context.Context, filters model.ConversationFilters, role string, limit int) ([]model.KeywordStat, error) {
	messageFilters := filters
	if strings.TrimSpace(role) != "" && strings.TrimSpace(role) != "all" {
		messageFilters.Role = role
	}

	whereClause, args, _ := buildMessageWhere(messageFilters, 1)
	query := fmt.Sprintf(`
		SELECT m.content
		FROM messages m
		JOIN conversations c ON m.conversation_id = c.id
		JOIN platforms p ON c.platform_id = p.id
		WHERE %s`, whereClause)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("keywords: %w", err)
	}
	defer rows.Close()

	wordCounts := map[string]int{}
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err != nil {
			return nil, fmt.Errorf("scan keyword source: %w", err)
		}
		for _, token := range tokenize(content) {
			wordCounts[token]++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	keywords := make([]model.KeywordStat, 0, len(wordCounts))
	for keyword, count := range wordCounts {
		keywords = append(keywords, model.KeywordStat{Keyword: keyword, Count: count})
	}
	sort.Slice(keywords, func(i, j int) bool {
		if keywords[i].Count == keywords[j].Count {
			return keywords[i].Keyword < keywords[j].Keyword
		}
		return keywords[i].Count > keywords[j].Count
	})
	if limit > 0 && len(keywords) > limit {
		keywords = keywords[:limit]
	}
	return keywords, nil
}

func (s *StatsService) GetHighlights(ctx context.Context, filters model.ConversationFilters) (*model.StatHighlights, error) {
	whereClause, args, _ := buildMessageWhere(filters, 1)
	query := fmt.Sprintf(`
		SELECT c.id, c.title, COUNT(*) AS active_message_count, p.display_name, COALESCE(c.model_slug, '')
		FROM messages m
		JOIN conversations c ON m.conversation_id = c.id
		JOIN platforms p ON c.platform_id = p.id
		WHERE %s
		GROUP BY c.id, c.title, p.display_name, COALESCE(c.model_slug, '')
		ORDER BY active_message_count DESC, MAX(COALESCE(m.created_at, c.updated_at)) DESC
		LIMIT 1`, whereClause)

	highlights := &model.StatHighlights{}
	var modelSlug string
	err := s.pool.QueryRow(ctx, query, args...).Scan(
		&highlights.MostActiveConversationID,
		&highlights.MostActiveConversationTitle,
		&highlights.MostActiveConversationCount,
		&highlights.TopPlatform,
		&modelSlug,
	)
	if err == nil {
		highlights.TopModel = modelSlug
		return highlights, nil
	}
	if strings.Contains(err.Error(), "no rows") {
		return highlights, nil
	}
	return nil, fmt.Errorf("highlights: %w", err)
}

var latinTokenRegexp = regexp.MustCompile(`[\p{L}][\p{L}\p{N}_-]{1,}`)
var hanSequenceRegexp = regexp.MustCompile(`\p{Han}+`)

var stopwords = map[string]struct{}{
	"the": {}, "and": {}, "for": {}, "that": {}, "with": {}, "this": {}, "you": {},
	"your": {}, "from": {}, "have": {}, "not": {}, "are": {}, "was": {}, "but": {},
	"please": {}, "about": {}, "http": {}, "https": {}, "chatgpt": {}, "claude": {},
	"gemini": {}, "into": {}, "only": {}, "just": {}, "make": {}, "need": {},
	"signaldeck": {}, "scope": {}, "demo": {}, "program": {}, "tag": {},
	"keep": {}, "next": {}, "review": {}, "one": {}, "can": {}, "plan": {},
	"read": {}, "ready": {}, "later": {}, "days": {}, "seven": {}, "updated": {},
	"draft": {}, "lock": {}, "owner": {}, "owners": {}, "turn": {}, "cleaner": {},
}

func tokenize(content string) []string {
	lower := strings.ToLower(content)
	result := make([]string, 0, 16)

	for _, token := range latinTokenRegexp.FindAllString(lower, -1) {
		if len(token) < 2 {
			continue
		}
		if _, found := stopwords[token]; found {
			continue
		}
		result = append(result, token)
	}

	for _, sequence := range hanSequenceRegexp.FindAllString(content, -1) {
		runes := []rune(sequence)
		switch {
		case len(runes) < 2:
			continue
		case len(runes) <= 4:
			result = append(result, sequence)
			if len(runes) > 2 {
				for i := 0; i < len(runes)-1; i++ {
					result = append(result, string(runes[i:i+2]))
				}
			}
		default:
			for i := 0; i < len(runes)-1; i++ {
				result = append(result, string(runes[i:i+2]))
			}
		}
	}

	return result
}
