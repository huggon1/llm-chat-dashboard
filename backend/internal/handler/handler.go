package handler

import "llm-dashboard/internal/service"

type Handlers struct {
	capture      *service.CaptureService
	ingest       *service.IngestService
	conversation *service.ConversationService
	stats        *service.StatsService
	report       *service.ReportService
}

func New(capture *service.CaptureService, ingest *service.IngestService, conversation *service.ConversationService, stats *service.StatsService, report *service.ReportService) *Handlers {
	return &Handlers{
		capture:      capture,
		ingest:       ingest,
		conversation: conversation,
		stats:        stats,
		report:       report,
	}
}
