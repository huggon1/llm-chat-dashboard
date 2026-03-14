package handler

import "llm-dashboard/internal/service"

type Handlers struct {
	capture      *service.CaptureService
	conversation *service.ConversationService
	stats        *service.StatsService
}

func New(capture *service.CaptureService, conversation *service.ConversationService, stats *service.StatsService) *Handlers {
	return &Handlers{
		capture:      capture,
		conversation: conversation,
		stats:        stats,
	}
}
