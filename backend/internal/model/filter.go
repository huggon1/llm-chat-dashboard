package model

import "time"

type ConversationFilters struct {
	Query       string
	Platform    string
	Model       string
	Role        string
	From        *time.Time
	To          *time.Time
	MinMessages int
}
