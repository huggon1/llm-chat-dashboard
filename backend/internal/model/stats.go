package model

type PlatformStat struct {
	Platform string `json:"platform"`
	Count    int64  `json:"count"`
}

type ActivityHour struct {
	Hour  int   `json:"hour"`
	Count int64 `json:"count"`
}

type KeywordStat struct {
	Keyword string `json:"keyword"`
	Count   int    `json:"count"`
}

type StatHighlights struct {
	MostActiveConversationTitle string `json:"mostActiveConversationTitle"`
	MostActiveConversationID    int64  `json:"mostActiveConversationId"`
	MostActiveConversationCount int    `json:"mostActiveConversationCount"`
	TopPlatform                 string `json:"topPlatform"`
	TopModel                    string `json:"topModel"`
}
