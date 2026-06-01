package analyticshttp

import (
	"time"

	"realtime-analytics-platform/backend/internal/api/analytics"
	"realtime-analytics-platform/backend/internal/domain"
)

type AnalyticsInput struct {
	Period      string    `query:"period" enum:"1h,24h,7d" default:"24h" doc:"Период аналитического окна. Используется frontend для синхронизации analytics-запросов."`
	From        time.Time `query:"from" doc:"Начало периода в ISO 8601. Должно быть раньше to."`
	To          time.Time `query:"to" doc:"Конец периода в ISO 8601. Должно быть позже from."`
	EventSource string    `query:"event_source" doc:"Фильтр по источнику события."`
	EventName   string    `query:"event_name" doc:"Фильтр по названию события."`
	EventType   string    `query:"event_type" enum:"accepted,error" doc:"Фильтр по типу события."`
}

type EventsSeriesInput struct {
	AnalyticsInput
}

type LatestEventsInput struct {
	AnalyticsInput
	Limit  int    `query:"limit" minimum:"1" maximum:"500" default:"50" doc:"Количество записей."`
	Cursor string `query:"cursor" pattern:"^eyJldmVudF90aW1l[A-Za-z0-9_-]+$" doc:"Opaque-курсор следующей страницы, полученный из next_cursor предыдущего ответа."`
}

type SummaryOutput struct {
	Body domain.AnalyticsSummary
}

type EventsSeriesOutput struct {
	Body EventsSeriesResponse
}

type EventsSeriesResponse struct {
	Period     string               `json:"period" enum:"1h,24h,7d" example:"24h" doc:"Запрошенный период графика."`
	From       time.Time            `json:"from" example:"2026-05-25T10:00:00Z" doc:"Нормализованное начало периода."`
	To         time.Time            `json:"to" example:"2026-05-26T10:00:00Z" doc:"Нормализованный конец периода."`
	BucketSize string               `json:"bucket_size" enum:"5m,1h,12h" example:"1h" doc:"Размер временного бакета."`
	Points     []domain.SeriesPoint `json:"points" doc:"Точки временного ряда."`
}

type LatestEventsOutput struct {
	Body LatestEventsResponse
}

type LatestEventsResponse struct {
	Items      []domain.EventRecord `json:"items" doc:"Последние события на текущей странице."`
	Limit      int                  `json:"limit" minimum:"1" maximum:"500" example:"50" doc:"Фактически примененный размер страницы."`
	NextCursor string               `json:"next_cursor,omitempty" doc:"Курсор следующей страницы."`
	HasNext    bool                 `json:"has_next" doc:"Есть ли следующая страница."`
	Total      uint64               `json:"total" minimum:"0" example:"8000000" doc:"Общее количество событий по текущим фильтрам."`
}

type DimensionsOutput struct {
	Body DimensionsResponse
}

type DimensionsResponse struct {
	Sources []domain.DimensionSource `json:"sources" doc:"Источники и названия событий для построения фильтров."`
}

func (input *AnalyticsInput) analyticsFilter() analytics.Filter {
	return analytics.Filter{
		From:        input.From,
		To:          input.To,
		EventSource: input.EventSource,
		EventName:   input.EventName,
		EventType:   input.EventType,
	}
}

func (input *LatestEventsInput) analyticsFilter() analytics.Filter {
	filter := input.AnalyticsInput.analyticsFilter()
	filter.Limit = input.Limit
	filter.Cursor = input.Cursor

	return filter
}
