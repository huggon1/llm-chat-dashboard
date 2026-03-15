package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"llm-dashboard/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}

type ReportService struct {
	pool  *pgxpool.Pool
	stats *StatsService
}

func NewReportService(pool *pgxpool.Pool, stats *StatsService) *ReportService {
	return &ReportService{pool: pool, stats: stats}
}

func (s *ReportService) List(ctx context.Context) ([]model.AnalysisReport, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, title, period_type, from_date, to_date, platform_scope,
		       summary, blockers, recommendations, prompt_templates, background_presets,
		       markdown, filters_json, metrics_json, comparison_json, evidence_json,
		       version, created_at, updated_at
		FROM analysis_reports
		ORDER BY created_at DESC
		LIMIT 20`)
	if err != nil {
		return nil, fmt.Errorf("list reports: %w", err)
	}
	defer rows.Close()

	reports := make([]model.AnalysisReport, 0)
	for rows.Next() {
		report, err := scanReport(rows)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}

	return reports, rows.Err()
}

func (s *ReportService) Get(ctx context.Context, id int64) (*model.AnalysisReport, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, title, period_type, from_date, to_date, platform_scope,
		       summary, blockers, recommendations, prompt_templates, background_presets,
		       markdown, filters_json, metrics_json, comparison_json, evidence_json,
		       version, created_at, updated_at
		FROM analysis_reports
		WHERE id = $1`, id)

	report, err := scanReportRow(row)
	if err != nil {
		return nil, fmt.Errorf("get report: %w", err)
	}
	return report, nil
}

func (s *ReportService) Generate(ctx context.Context, req model.GenerateReportRequest) (*model.AnalysisReport, error) {
	if req.MinMessages < 0 {
		return nil, ValidationError{Message: "minMessages must be >= 0"}
	}

	periodType, fromDate, toDate, filterStart, filterEnd, prevFromDate, prevToDate, prevStart, prevEnd, err := resolveReportWindow(req, time.Now())
	if err != nil {
		return nil, err
	}

	reportFilters := model.ReportFilters{
		Query:       strings.TrimSpace(req.Query),
		Platform:    strings.TrimSpace(req.Platform),
		Model:       strings.TrimSpace(req.Model),
		Role:        strings.TrimSpace(req.Role),
		From:        fromDate.Format("2006-01-02"),
		To:          toDate.Format("2006-01-02"),
		MinMessages: req.MinMessages,
	}

	currentFilters := model.ConversationFilters{
		Query:       reportFilters.Query,
		Platform:    reportFilters.Platform,
		Model:       reportFilters.Model,
		Role:        reportFilters.Role,
		From:        &filterStart,
		To:          &filterEnd,
		MinMessages: reportFilters.MinMessages,
	}
	previousFilters := currentFilters
	previousFilters.From = &prevStart
	previousFilters.To = &prevEnd

	overview, err := s.stats.GetOverview(ctx, currentFilters)
	if err != nil {
		return nil, err
	}
	platforms, err := s.stats.GetPlatformDistribution(ctx, currentFilters)
	if err != nil {
		return nil, err
	}
	models, err := s.stats.GetModelDistribution(ctx, currentFilters)
	if err != nil {
		return nil, err
	}
	keywords, err := s.stats.GetKeywords(ctx, currentFilters, "user", 8)
	if err != nil {
		return nil, err
	}
	highlights, err := s.stats.GetHighlights(ctx, currentFilters)
	if err != nil {
		return nil, err
	}
	previousOverview, err := s.stats.GetOverview(ctx, previousFilters)
	if err != nil {
		return nil, err
	}
	evidence, err := s.listEvidence(ctx, currentFilters, 3)
	if err != nil {
		return nil, err
	}

	metrics := buildReportMetrics(overview, platforms, models, keywords)
	comparison := model.ReportComparison{
		PreviousFromDate:      prevFromDate,
		PreviousToDate:        prevToDate,
		PreviousConversations: previousOverview.TotalConversations,
		PreviousMessages:      previousOverview.TotalMessages,
		ConversationDelta:     metrics.TotalConversations - previousOverview.TotalConversations,
		MessageDelta:          metrics.TotalMessages - previousOverview.TotalMessages,
	}

	summary := buildSummary(periodType, reportFilters, metrics, comparison)
	blockers := buildBlockers(metrics, comparison, highlights, evidence)
	recommendations := buildRecommendations(reportFilters, platforms, metrics)
	promptTemplates := buildPromptTemplates(metrics.TopKeyword)
	backgroundPresets := buildBackgroundPresets(reportFilters)

	title := fmt.Sprintf("%s Activity Report", strings.Title(periodType))
	platformScope := reportFilters.Platform
	if platformScope == "" {
		platformScope = "all"
	}

	report := model.AnalysisReport{
		Title:             title,
		PeriodType:        periodType,
		FromDate:          fromDate,
		ToDate:            toDate,
		PlatformScope:     platformScope,
		Summary:           summary,
		Blockers:          strings.Join(blockers, "\n"),
		Recommendations:   strings.Join(recommendations, "\n"),
		PromptTemplates:   strings.Join(promptTemplates, "\n"),
		BackgroundPresets: strings.Join(backgroundPresets, "\n"),
		Filters:           reportFilters,
		Metrics:           metrics,
		Comparison:        comparison,
		Evidence:          evidence,
	}
	report.Markdown = buildMarkdownReport(report)

	filtersJSON, err := marshalReportJSON(report.Filters)
	if err != nil {
		return nil, fmt.Errorf("marshal report filters: %w", err)
	}
	metricsJSON, err := marshalReportJSON(report.Metrics)
	if err != nil {
		return nil, fmt.Errorf("marshal report metrics: %w", err)
	}
	comparisonJSON, err := marshalReportJSON(report.Comparison)
	if err != nil {
		return nil, fmt.Errorf("marshal report comparison: %w", err)
	}
	evidenceJSON, err := marshalReportJSON(report.Evidence)
	if err != nil {
		return nil, fmt.Errorf("marshal report evidence: %w", err)
	}

	row := s.pool.QueryRow(ctx, `
		INSERT INTO analysis_reports (
			title, period_type, from_date, to_date, platform_scope,
			summary, blockers, recommendations, prompt_templates, background_presets,
			markdown, filters_json, metrics_json, comparison_json, evidence_json,
			version, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, 1, NOW(), NOW())
		RETURNING id, title, period_type, from_date, to_date, platform_scope,
		          summary, blockers, recommendations, prompt_templates, background_presets,
		          markdown, filters_json, metrics_json, comparison_json, evidence_json,
		          version, created_at, updated_at`,
		report.Title,
		report.PeriodType,
		report.FromDate,
		report.ToDate,
		report.PlatformScope,
		report.Summary,
		report.Blockers,
		report.Recommendations,
		report.PromptTemplates,
		report.BackgroundPresets,
		report.Markdown,
		string(filtersJSON),
		string(metricsJSON),
		string(comparisonJSON),
		string(evidenceJSON),
	)

	return scanReportRow(row)
}

func (s *ReportService) listEvidence(ctx context.Context, filters model.ConversationFilters, limit int) ([]model.ReportEvidence, error) {
	whereClause, args, next := buildMessageWhere(filters, 1)
	query := fmt.Sprintf(`
		SELECT c.id, c.title, p.display_name, COALESCE(c.model_slug, 'unknown'),
		       COUNT(*) AS active_message_count,
		       MAX(COALESCE(m.created_at, c.updated_at)) AS last_activity
		FROM messages m
		JOIN conversations c ON m.conversation_id = c.id
		JOIN platforms p ON c.platform_id = p.id
		WHERE %s
		GROUP BY c.id, c.title, p.display_name, COALESCE(c.model_slug, 'unknown')
		ORDER BY active_message_count DESC, last_activity DESC
		LIMIT $%d`, whereClause, next)
	args = append(args, limit)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list report evidence: %w", err)
	}
	defer rows.Close()

	evidence := make([]model.ReportEvidence, 0, limit)
	for rows.Next() {
		item := model.ReportEvidence{}
		if err := rows.Scan(
			&item.ConversationID,
			&item.Title,
			&item.Platform,
			&item.Model,
			&item.MessageCount,
			&item.LastActivity,
		); err != nil {
			return nil, fmt.Errorf("scan report evidence: %w", err)
		}
		item.Why = "High-activity conversation inside the selected report window."
		if len(evidence) == 0 {
			item.Why = "Most active conversation inside the selected report window."
		}
		evidence = append(evidence, item)
	}

	return evidence, rows.Err()
}

func resolveReportWindow(
	req model.GenerateReportRequest,
	now time.Time,
) (string, time.Time, time.Time, time.Time, time.Time, time.Time, time.Time, time.Time, time.Time, error) {
	periodType := defaultPeriodType(req.PeriodType)

	fromDate, err := ParseDatePtr(req.From)
	if err != nil {
		return "", time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, ValidationError{Message: "invalid from date"}
	}
	toDate, err := ParseDatePtr(req.To)
	if err != nil {
		return "", time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, ValidationError{Message: "invalid to date"}
	}

	nowDate := startOfDay(now)
	if toDate == nil {
		value := nowDate
		toDate = &value
	}
	if fromDate == nil {
		windowDays := defaultWindowDays(periodType)
		value := toDate.AddDate(0, 0, -windowDays+1)
		fromDate = &value
	}
	if fromDate.After(*toDate) {
		return "", time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, time.Time{}, ValidationError{Message: "from must be before or equal to to"}
	}

	filterStart := *fromDate
	filterEnd := toDate.AddDate(0, 0, 1)
	windowDays := int(toDate.Sub(*fromDate).Hours()/24) + 1

	previousToDate := fromDate.AddDate(0, 0, -1)
	previousFromDate := previousToDate.AddDate(0, 0, -windowDays+1)
	previousStart := previousFromDate
	previousEnd := previousToDate.AddDate(0, 0, 1)

	return periodType, *fromDate, *toDate, filterStart, filterEnd, previousFromDate, previousToDate, previousStart, previousEnd, nil
}

func buildReportMetrics(
	overview *Overview,
	platforms []model.PlatformStat,
	models []ModelStat,
	keywords []model.KeywordStat,
) model.ReportMetrics {
	metrics := model.ReportMetrics{}
	if overview == nil {
		return metrics
	}

	metrics.TotalConversations = overview.TotalConversations
	metrics.TotalMessages = overview.TotalMessages
	metrics.TotalPlatforms = overview.TotalPlatforms
	if overview.TotalConversations > 0 {
		metrics.AverageMessagesPerConversation = overview.TotalMessages / overview.TotalConversations
	}
	if len(platforms) > 0 {
		metrics.TopPlatform = platforms[0].Platform
		metrics.TopPlatformCount = platforms[0].Count
	}
	if len(models) > 0 {
		metrics.TopModel = models[0].Model
		metrics.TopModelCount = models[0].Count
	}
	if len(keywords) > 0 {
		metrics.TopKeyword = keywords[0].Keyword
		metrics.TopKeywordCount = keywords[0].Count
	}

	return metrics
}

func buildSummary(periodType string, filters model.ReportFilters, metrics model.ReportMetrics, comparison model.ReportComparison) string {
	scope := buildScopeSummary(filters)
	comparisonLine := buildComparisonLine(comparison)

	return fmt.Sprintf(
		"%s report for %s to %s%s. Active conversations: %d. Messages captured in-window: %d. Average depth: %d messages per conversation. Top platform: %s. Top model: %s. %s",
		strings.Title(periodType),
		filters.From,
		filters.To,
		scope,
		metrics.TotalConversations,
		metrics.TotalMessages,
		metrics.AverageMessagesPerConversation,
		defaultLabel(metrics.TopPlatform, "n/a"),
		defaultLabel(metrics.TopModel, "n/a"),
		comparisonLine,
	)
}

func buildBlockers(
	metrics model.ReportMetrics,
	comparison model.ReportComparison,
	highlights *model.StatHighlights,
	evidence []model.ReportEvidence,
) []string {
	blockers := make([]string, 0, 4)

	if metrics.TotalConversations == 0 || metrics.TotalMessages == 0 {
		blockers = append(blockers, "- The selected window has little or no captured activity, so recommendations will be low-confidence.")
	}
	if metrics.AverageMessagesPerConversation > 0 && metrics.AverageMessagesPerConversation < 4 {
		blockers = append(blockers, "- Conversations are shallow on average, which usually means goals, constraints, or acceptance criteria are under-specified.")
	}
	if comparison.MessageDelta < 0 {
		blockers = append(blockers, "- Message volume is down versus the previous window, so some drops may come from reduced usage rather than cleaner workflows.")
	}
	if highlights != nil && highlights.MostActiveConversationCount >= 10 {
		blockers = append(blockers, "- One thread dominates the window, which often signals repeated rework, clarification loops, or prompt iteration churn.")
	}
	if len(evidence) > 1 {
		blockers = append(blockers, "- Activity is concentrated in a small set of threads, so broad process conclusions should be validated against the linked evidence conversations.")
	}
	if len(blockers) == 0 {
		blockers = append(blockers, "- No major structural blocker stands out in this window; focus on improving repeatability and reuse.")
	}

	return blockers
}

func buildRecommendations(filters model.ReportFilters, platforms []model.PlatformStat, metrics model.ReportMetrics) []string {
	recommendations := []string{
		"- Start each prompt with goal, context, constraints, and expected output format to reduce clarification loops.",
		"- Turn recurring tasks into reusable prompt templates and keep the best examples linked to the evidence threads.",
	}

	if metrics.TopKeyword != "" {
		recommendations = append(recommendations, fmt.Sprintf("- Create a short reusable playbook for `%s` so similar work starts from a known-good prompt scaffold.", metrics.TopKeyword))
	}
	if len(platforms) > 1 {
		recommendations = append(recommendations, "- Split platform usage by task type instead of retrying the same task across multiple platforms without a selection rule.")
	}
	if filters.Query != "" || filters.Model != "" || filters.Role != "" {
		recommendations = append(recommendations, "- Save this filter set as a repeatable report scope so future runs are directly comparable.")
	}

	return recommendations
}

func buildPromptTemplates(topKeyword string) []string {
	keyword := topKeyword
	if keyword == "" {
		keyword = "this task"
	}

	return []string{
		fmt.Sprintf("- Task brief: I am working on `%s`. Goal: ___. Context: ___. Constraints: ___. Please outline the plan before drafting the final output.", keyword),
		"- Revision request: Keep the current structure, but only change these points: 1) ___ 2) ___ 3) ___. Do not rewrite unaffected sections.",
		"- Structured output: Return a table with columns Goal / Approach / Risks / Next step.",
	}
}

func buildBackgroundPresets(filters model.ReportFilters) []string {
	scope := buildScopeSummary(filters)
	if scope == "" {
		scope = " for the current workspace"
	}

	return []string{
		"- Default behavior: ask clarifying questions before answering whenever the prompt misses goal, audience, constraints, or output format.",
		fmt.Sprintf("- Reporting preset: stay scoped%s and explain tradeoffs before giving the final recommendation.", scope),
	}
}

func buildMarkdownReport(report model.AnalysisReport) string {
	sections := []string{
		fmt.Sprintf("# %s", report.Title),
		"",
		fmt.Sprintf("- Period: %s to %s", report.Filters.From, report.Filters.To),
		fmt.Sprintf("- Platform scope: %s", report.PlatformScope),
		fmt.Sprintf("- Query scope: %s", defaultLabel(report.Filters.Query, "all conversations")),
		fmt.Sprintf("- Model scope: %s", defaultLabel(report.Filters.Model, "all models")),
		fmt.Sprintf("- Role scope: %s", defaultLabel(report.Filters.Role, "all roles")),
		fmt.Sprintf("- Min messages: %d", report.Filters.MinMessages),
		"",
		"## Summary",
		report.Summary,
		"",
		"## Coverage",
		fmt.Sprintf("- Active conversations: %d", report.Metrics.TotalConversations),
		fmt.Sprintf("- Messages in window: %d", report.Metrics.TotalMessages),
		fmt.Sprintf("- Average messages per conversation: %d", report.Metrics.AverageMessagesPerConversation),
		fmt.Sprintf("- Top platform: %s", defaultLabel(report.Metrics.TopPlatform, "n/a")),
		fmt.Sprintf("- Top model: %s", defaultLabel(report.Metrics.TopModel, "n/a")),
		fmt.Sprintf("- Top keyword: %s", defaultLabel(report.Metrics.TopKeyword, "n/a")),
		"",
		"## Previous Window Comparison",
		fmt.Sprintf("- Previous window: %s to %s", report.Comparison.PreviousFromDate.Format("2006-01-02"), report.Comparison.PreviousToDate.Format("2006-01-02")),
		fmt.Sprintf("- Conversation delta: %+d", report.Comparison.ConversationDelta),
		fmt.Sprintf("- Message delta: %+d", report.Comparison.MessageDelta),
		"",
		"## Likely blockers",
		report.Blockers,
		"",
		"## Recommendations",
		report.Recommendations,
		"",
		"## Prompt templates",
		report.PromptTemplates,
		"",
		"## Evidence",
		strings.Join(formatEvidence(report.Evidence), "\n"),
		"",
		"## Background preset ideas",
		report.BackgroundPresets,
		"",
	}

	return strings.Join(sections, "\n")
}

func formatEvidence(evidence []model.ReportEvidence) []string {
	if len(evidence) == 0 {
		return []string{"- No evidence conversations were found for this window."}
	}

	lines := make([]string, 0, len(evidence))
	for _, item := range evidence {
		lines = append(lines, fmt.Sprintf(
			"- #%d %s (%s, %s, %d messages, last activity %s): %s",
			item.ConversationID,
			item.Title,
			item.Platform,
			defaultLabel(item.Model, "unknown"),
			item.MessageCount,
			item.LastActivity.Format(time.RFC3339),
			item.Why,
		))
	}
	return lines
}

func marshalReportJSON(value any) ([]byte, error) {
	return json.Marshal(value)
}

func defaultPeriodType(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "weekly":
		return "weekly"
	case "monthly":
		return "monthly"
	default:
		return "weekly"
	}
}

func defaultWindowDays(periodType string) int {
	if periodType == "monthly" {
		return 30
	}
	return 7
}

func startOfDay(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, value.Location())
}

func buildScopeSummary(filters model.ReportFilters) string {
	parts := make([]string, 0, 4)
	if filters.Query != "" {
		parts = append(parts, fmt.Sprintf("query `%s`", filters.Query))
	}
	if filters.Platform != "" {
		parts = append(parts, fmt.Sprintf("platform `%s`", filters.Platform))
	}
	if filters.Model != "" {
		parts = append(parts, fmt.Sprintf("model `%s`", filters.Model))
	}
	if filters.Role != "" {
		parts = append(parts, fmt.Sprintf("role `%s`", filters.Role))
	}
	if filters.MinMessages > 0 {
		parts = append(parts, fmt.Sprintf("threads with at least %d messages", filters.MinMessages))
	}
	if len(parts) == 0 {
		return ""
	}

	return " scoped to " + strings.Join(parts, ", ")
}

func buildComparisonLine(comparison model.ReportComparison) string {
	if comparison.PreviousConversations == 0 && comparison.PreviousMessages == 0 {
		return "No captured activity was found in the previous comparison window."
	}

	return fmt.Sprintf(
		"Compared with %s to %s, conversation count changed by %+d and message volume changed by %+d.",
		comparison.PreviousFromDate.Format("2006-01-02"),
		comparison.PreviousToDate.Format("2006-01-02"),
		comparison.ConversationDelta,
		comparison.MessageDelta,
	)
}

func defaultLabel(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

type reportScanner interface {
	Scan(dest ...any) error
}

func scanReportRow(row reportScanner) (*model.AnalysisReport, error) {
	report := &model.AnalysisReport{}
	var filtersJSON []byte
	var metricsJSON []byte
	var comparisonJSON []byte
	var evidenceJSON []byte

	err := row.Scan(
		&report.ID,
		&report.Title,
		&report.PeriodType,
		&report.FromDate,
		&report.ToDate,
		&report.PlatformScope,
		&report.Summary,
		&report.Blockers,
		&report.Recommendations,
		&report.PromptTemplates,
		&report.BackgroundPresets,
		&report.Markdown,
		&filtersJSON,
		&metricsJSON,
		&comparisonJSON,
		&evidenceJSON,
		&report.Version,
		&report.CreatedAt,
		&report.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := unmarshalReportJSON(filtersJSON, &report.Filters); err != nil {
		return nil, fmt.Errorf("unmarshal report filters: %w", err)
	}
	if err := unmarshalReportJSON(metricsJSON, &report.Metrics); err != nil {
		return nil, fmt.Errorf("unmarshal report metrics: %w", err)
	}
	if err := unmarshalReportJSON(comparisonJSON, &report.Comparison); err != nil {
		return nil, fmt.Errorf("unmarshal report comparison: %w", err)
	}
	if err := unmarshalReportJSON(evidenceJSON, &report.Evidence); err != nil {
		return nil, fmt.Errorf("unmarshal report evidence: %w", err)
	}

	return report, nil
}

func unmarshalReportJSON(raw []byte, target any) error {
	if len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, target)
}

func scanReport(row reportScanner) (model.AnalysisReport, error) {
	report, err := scanReportRow(row)
	if err != nil {
		return model.AnalysisReport{}, err
	}
	return *report, nil
}
