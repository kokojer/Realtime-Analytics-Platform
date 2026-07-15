package eventshttp

import "realtime-analytics-platform/backend/internal/ingest/events"

type AcceptEventsInput struct {
	Authorization string              `header:"Authorization" doc:"API-ключ в формате Bearer."`
	CorrelationID string              `header:"X-Correlation-ID" doc:"Correlation ID запроса. Если не передан, будет сгенерирован."`
	Body          []events.EventInput `doc:"Массив событий."`
}

type AcceptEventsOutput struct {
	CorrelationID string `header:"X-Correlation-ID"`
	Status        int    `status:"202"`
	Body          AcceptEventsBody
}

type AcceptEventsBody struct {
	Status        string `json:"status" enum:"accepted" example:"accepted"`
	Accepted      int    `json:"accepted" example:"1"`
	CorrelationID string `json:"correlation_id" example:"550e8400-e29b-41d4-a716-446655440000"`
}
