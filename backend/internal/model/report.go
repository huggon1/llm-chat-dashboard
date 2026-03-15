package model

import "time"

type ReportFilters struct {
	Query       string `json:"query"`
	Platform    string `json:"platform"`
	Model       string `json:"model"`
	Role        string `json:"role"`
	From        string `json:"from"`
	To          string `json:"to"`
	MinMessages int    `json:"minMessages"`
}

type ReportMetrics struct {
	TotalConversations             int64  `json:"totalConversations"`
	TotalMessages                  int64  `json:"totalMessages"`
	AverageMessagesPerConversation int64  `json:"averageMessagesPerConversation"`
	TotalPlatforms                 int64  `json:"totalPlatforms"`
	TopPlatform                    string `json:"topPlatform"`
	TopPlatformCount               int64  `json:"topPlatformCount"`
	TopModel                       string `json:"topModel"`
	TopModelCount                  int64  `json:"topModelCount"`
	TopKeyword                     string `json:"topKeyword"`
	TopKeywordCount                int    `json:"topKeywordCount"`
}

type ReportComparison struct {
	PreviousFromDate      time.Time `json:"previousFromDate"`
	PreviousToDate        time.Time `json:"previousToDate"`
	PreviousConversations int64     `json:"previousConversations"`
	PreviousMessages      int64     `json:"previousMessages"`
	ConversationDelta     int64     `json:"conversationDelta"`
	MessageDelta          int64     `json:"messageDelta"`
}

type ReportEvidence struct {
	ConversationID int64     `json:"conversationId"`
	Title          string    `json:"title"`
	Platform       string    `json:"platform"`
	Model          string    `json:"model"`
	MessageCount   int64     `json:"messageCount"`
	LastActivity   time.Time `json:"lastActivity"`
	Why            string    `json:"why"`
}

type AnalysisReport struct {
	ID                int64            `json:"id"`
	Title             string           `json:"title"`
	PeriodType        string           `json:"periodType"`
	FromDate          time.Time        `json:"fromDate"`
	ToDate            time.Time        `json:"toDate"`
	PlatformScope     string           `json:"platformScope"`
	Summary           string           `json:"summary"`
	Blockers          string           `json:"blockers"`
	Recommendations   string           `json:"recommendations"`
	PromptTemplates   string           `json:"promptTemplates"`
	BackgroundPresets string           `json:"backgroundPresets"`
	Markdown          string           `json:"markdown"`
	Filters           ReportFilters    `json:"filters"`
	Metrics           ReportMetrics    `json:"metrics"`
	Comparison        ReportComparison `json:"comparison"`
	Evidence          []ReportEvidence `json:"evidence"`
	Version           int              `json:"version"`
	CreatedAt         time.Time        `json:"createdAt"`
	UpdatedAt         time.Time        `json:"updatedAt"`
}

type GenerateReportRequest struct {
	PeriodType  string `json:"periodType"`
	From        string `json:"from"`
	To          string `json:"to"`
	Query       string `json:"query"`
	Platform    string `json:"platform"`
	Model       string `json:"model"`
	Role        string `json:"role"`
	MinMessages int    `json:"minMessages"`
}
