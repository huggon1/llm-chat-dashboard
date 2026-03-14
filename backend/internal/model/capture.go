package model

// CaptureRequest is the payload sent by the Chrome extension.
type CaptureRequest struct {
	Platform       string           `json:"platform"`
	ConversationID string           `json:"conversation_id"`
	Title          string           `json:"title"`
	Messages       []CaptureMessage `json:"messages"`
}

type CaptureMessage struct {
	ID        string  `json:"id"`
	Role      string  `json:"role"`
	Content   string  `json:"content"`
	Model     *string `json:"model"`
	Timestamp float64 `json:"timestamp"`
}
