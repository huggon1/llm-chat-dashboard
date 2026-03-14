package model

import "time"

type Conversation struct {
	ID                  int64      `json:"id"`
	ExternalID          string     `json:"externalId"`
	Title               string     `json:"title"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
	MessageCount        int        `json:"messageCount"`
	ModelSlug           *string    `json:"modelSlug"`
	PlatformName        string     `json:"platformName"`
	PlatformDisplayName string     `json:"platformDisplayName"`
	Messages            []Message  `json:"messages,omitempty"`
}

type Message struct {
	ID            int64      `json:"id"`
	ExternalID    *string    `json:"externalId"`
	Role          string     `json:"role"`
	Content       string     `json:"content"`
	ModelSlug     *string    `json:"modelSlug"`
	CreatedAt     *time.Time `json:"createdAt"`
	SortOrder     int        `json:"sortOrder"`
	TokenEstimate *int       `json:"tokenEstimate"`
}
