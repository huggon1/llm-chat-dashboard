package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	"llm-dashboard/internal/config"
	db "llm-dashboard/internal/database/generated"
	"llm-dashboard/internal/model"
	"llm-dashboard/internal/service"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	demoConversationPrefix = "demo-"
	demoReportTitlePrefix  = "[Demo] "
	demoScopeKeyword       = "signaldeck"
)

type demoConversation struct {
	Platform      string
	ExternalID    string
	Title         string
	Model         string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	MessageSeed   []demoMessage
	MessageCount  int
	KeywordBucket string
}

type demoMessage struct {
	Role      string
	Content   string
	Model     string
	CreatedAt time.Time
	Tokens    int32
}

func main() {
	var withReports bool
	flag.BoolVar(&withReports, "with-reports", true, "generate demo reports after seeding conversations")
	flag.Parse()

	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	queries := db.New(pool)
	statsSvc := service.NewStatsService(pool, queries)
	reportSvc := service.NewReportService(pool, statsSvc)

	if err := seedDemoData(ctx, pool, queries); err != nil {
		log.Fatalf("seed demo data: %v", err)
	}

	if withReports {
		if err := generateDemoReports(ctx, pool, reportSvc); err != nil {
			log.Fatalf("generate demo reports: %v", err)
		}
	}

	log.Println("demo data ready")
}

func seedDemoData(ctx context.Context, pool *pgxpool.Pool, queries *db.Queries) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(context.Background())
		}
	}()

	qtx := queries.WithTx(tx)

	if _, err = tx.Exec(ctx, `DELETE FROM analysis_reports WHERE title LIKE $1`, demoReportTitlePrefix+"%"); err != nil {
		return fmt.Errorf("clear demo reports: %w", err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM conversations WHERE external_id LIKE $1`, demoConversationPrefix+"%"); err != nil {
		return fmt.Errorf("clear demo conversations: %w", err)
	}

	platformIDs, err := loadPlatformIDs(ctx, tx)
	if err != nil {
		return err
	}

	for _, convo := range buildDemoConversations(time.Now().UTC()) {
		platformID, ok := platformIDs[convo.Platform]
		if !ok {
			return fmt.Errorf("platform %q not found; run migrations first", convo.Platform)
		}

		conversationID, err := qtx.UpsertConversation(ctx, db.UpsertConversationParams{
			PlatformID:   platformID,
			ExternalID:   convo.ExternalID,
			Title:        convo.Title,
			CreatedAt:    pgtype.Timestamptz{Time: convo.CreatedAt, Valid: true},
			UpdatedAt:    pgtype.Timestamptz{Time: convo.UpdatedAt, Valid: true},
			MessageCount: int32(len(convo.MessageSeed)),
			ModelSlug:    textValue(convo.Model),
		})
		if err != nil {
			return fmt.Errorf("upsert conversation %q: %w", convo.ExternalID, err)
		}

		for idx, message := range convo.MessageSeed {
			messageExternalID := fmt.Sprintf("%s-msg-%02d", convo.ExternalID, idx+1)
			if err := upsertDemoMessage(ctx, tx, conversationID, messageExternalID, message, int32(idx)); err != nil {
				return fmt.Errorf("upsert message %q[%d]: %w", convo.ExternalID, idx, err)
			}
		}

		if err := qtx.UpdateConversationMessageCount(ctx, conversationID); err != nil {
			return fmt.Errorf("update message count for %q: %w", convo.ExternalID, err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit demo seed: %w", err)
	}

	return nil
}

func loadPlatformIDs(ctx context.Context, tx pgx.Tx) (map[string]int32, error) {
	rows, err := tx.Query(ctx, `SELECT id, name FROM platforms`)
	if err != nil {
		return nil, fmt.Errorf("load platforms: %w", err)
	}
	defer rows.Close()

	platforms := make(map[string]int32, 3)
	for rows.Next() {
		var id int32
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, fmt.Errorf("scan platform: %w", err)
		}
		platforms[name] = id
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate platforms: %w", err)
	}

	return platforms, nil
}

func generateDemoReports(ctx context.Context, pool *pgxpool.Pool, reportSvc *service.ReportService) error {
	if _, err := pool.Exec(ctx, `DELETE FROM analysis_reports WHERE title LIKE $1`, demoReportTitlePrefix+"%"); err != nil {
		return fmt.Errorf("reset demo reports: %w", err)
	}

	requests := []model.GenerateReportRequest{
		{PeriodType: "weekly", Query: demoScopeKeyword, MinMessages: 8},
		{PeriodType: "monthly", Query: demoScopeKeyword, Platform: "claude", MinMessages: 8},
	}

	for _, request := range requests {
		report, err := reportSvc.Generate(ctx, request)
		if err != nil {
			return fmt.Errorf("generate %s report: %w", request.PeriodType, err)
		}

		newTitle := demoReportTitlePrefix + report.Title
		if _, err := pool.Exec(ctx, `UPDATE analysis_reports SET title = $1, updated_at = NOW() WHERE id = $2`, newTitle, report.ID); err != nil {
			return fmt.Errorf("tag demo report %d: %w", report.ID, err)
		}
	}

	return nil
}

func buildDemoConversations(now time.Time) []demoConversation {
	specs := []struct {
		Platform string
		Suffix   string
		Title    string
		Model    string
		DaysAgo  int
		Hour     int
		Keyword  string
		Topic    string
		Rounds   int
	}{
		{"chatgpt", "pricing-audit", "Pricing experiments for self-serve launch", "gpt-5.4", 1, 9, "pricing", "pricing experiments", 7},
		{"chatgpt", "api-rollout", "API onboarding handoff for support automation", "gpt-5.4", 3, 14, "api", "API handoff", 6},
		{"chatgpt", "migration-brief", "Migration checklist for event pipeline cleanup", "gpt-5.2", 5, 18, "migration", "pipeline migration", 6},
		{"chatgpt", "forecast-pack", "Demand forecast pack for April planning", "gpt-5.4", 8, 11, "forecast", "demand forecast", 5},
		{"chatgpt", "retention-review", "Retention review for churn-risk segments", "gpt-5.2", 12, 20, "retention", "churn recovery", 5},
		{"chatgpt", "qa-automation", "QA automation brief for release checks", "gpt-5.4", 16, 7, "qa", "release QA", 4},
		{"claude", "docs-brief", "Documentation brief for platform narrative", "claude-sonnet-4.6", 2, 10, "docs", "platform narrative", 7},
		{"claude", "release-war-room", "Release war-room notes for launch week", "claude-opus-4.6", 4, 16, "launch", "release war room", 6},
		{"claude", "support-playbook", "Support escalation playbook refresh", "claude-sonnet-4.6", 6, 21, "support", "support playbook", 6},
		{"claude", "attribution-recap", "Attribution recap for paid channel mix", "claude-opus-4.6", 9, 13, "attribution", "channel attribution", 5},
		{"claude", "enterprise-objections", "Enterprise objections summary for pricing calls", "claude-sonnet-4.6", 13, 17, "pricing", "enterprise objections", 5},
		{"claude", "roadmap-synthesis", "Roadmap synthesis for next-quarter bets", "claude-opus-4.6", 18, 8, "roadmap", "roadmap synthesis", 4},
		{"gemini", "campaign-map", "Campaign map for April launch sequence", "gemini-3-pro", 1, 15, "campaign", "launch campaign", 7},
		{"gemini", "search-quality", "Search quality investigation for docs portal", "gemini-3-pro", 4, 22, "search", "docs search quality", 6},
		{"gemini", "reporting-sync", "Reporting sync for KPI scorecard", "gemini-2.5-pro", 7, 12, "reporting", "KPI scorecard", 6},
		{"gemini", "migration-retro", "Migration retrospective for billing events", "gemini-3-pro", 10, 19, "migration", "billing migration", 5},
		{"gemini", "experimentation-brief", "Experimentation brief for growth loops", "gemini-2.5-pro", 14, 9, "experiments", "growth experiments", 5},
		{"gemini", "summary-board", "Weekly summary board for analytics leads", "gemini-3-pro", 17, 6, "analytics", "summary board", 4},
	}

	conversations := make([]demoConversation, 0, len(specs))
	for _, spec := range specs {
		baseTime := now.AddDate(0, 0, -spec.DaysAgo).Truncate(24 * time.Hour).Add(time.Duration(spec.Hour) * time.Hour)
		messages := makeConversationMessages(spec.Platform, spec.Model, spec.Keyword, spec.Topic, spec.Rounds, baseTime)
		conversations = append(conversations, demoConversation{
			Platform:     spec.Platform,
			ExternalID:   demoConversationPrefix + spec.Platform + "-" + spec.Suffix,
			Title:        spec.Title,
			Model:        spec.Model,
			CreatedAt:    messages[0].CreatedAt,
			UpdatedAt:    messages[len(messages)-1].CreatedAt,
			MessageSeed:  messages,
			MessageCount: len(messages),
		})
	}

	return conversations
}

func makeConversationMessages(platform, model, keyword, topic string, rounds int, start time.Time) []demoMessage {
	userTemplates := []string{
		"Prepare a concise brief for %s and keep the %s decision measurable.",
		"Compare two directions for %s and call out the highest-risk %s assumption.",
		"Turn this %s thread into owners, deadlines, and one %s KPI.",
		"Rewrite the %s notes into a cleaner plan and keep %s easy to search later.",
	}
	assistantTemplates := []string{
		"Brief ready for %s: scope, key moments, and the %s metric to review next.",
		"For %s, I would keep one control, one experiment, and one %s checkpoint.",
		"Next steps for %s: lock an owner, verify the evidence, and review the %s signal in seven days.",
		"Draft updated for %s. The narrative is tighter, decision-ready, and keeps %s visible in reports.",
	}

	messages := make([]demoMessage, 0, rounds*2)
	for i := 0; i < rounds; i++ {
		userContent := fmt.Sprintf(userTemplates[i%len(userTemplates)], topic, keyword) +
			fmt.Sprintf(" %s scope.", demoScopeKeyword)
		assistantContent := fmt.Sprintf(assistantTemplates[i%len(assistantTemplates)], topic, keyword) +
			fmt.Sprintf(" %s scope.", demoScopeKeyword)
		userTime := start.Add(time.Duration(i*42) * time.Minute)
		assistantTime := userTime.Add(12 * time.Minute)
		messages = append(messages,
			demoMessage{
				Role:      "user",
				Content:   userContent,
				Model:     "",
				CreatedAt: userTime,
				Tokens:    int32(90 + i*12),
			},
			demoMessage{
				Role:      "assistant",
				Content:   assistantContent,
				Model:     model,
				CreatedAt: assistantTime,
				Tokens:    int32(160 + i*18),
			},
		)
	}

	return messages
}

func textValue(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func upsertDemoMessage(
	ctx context.Context,
	tx pgx.Tx,
	conversationID int64,
	externalID string,
	message demoMessage,
	sortOrder int32,
) error {
	contentHash := hashText(strings.TrimSpace(message.Content))
	dedupeKey := "ext:" + externalID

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
			external_id = EXCLUDED.external_id,
			role = EXCLUDED.role,
			content = EXCLUDED.content,
			model_slug = EXCLUDED.model_slug,
			created_at = EXCLUDED.created_at,
			sort_order = EXCLUDED.sort_order,
			token_estimate = EXCLUDED.token_estimate,
			content_hash = EXCLUDED.content_hash`,
		conversationID,
		textValue(externalID),
		message.Role,
		message.Content,
		textValue(message.Model),
		pgtype.Timestamptz{Time: message.CreatedAt, Valid: true},
		sortOrder,
		pgtype.Int4{Int32: message.Tokens, Valid: message.Tokens > 0},
		contentHash,
		dedupeKey,
	)
	return err
}

func hashText(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}
