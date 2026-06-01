package domain

import (
	"encoding/json"
	"time"
)

type AnalyticsSummary struct {
	TotalEvents     uint64  `json:"total_events" minimum:"0" example:"15420" doc:"Общее количество событий за выбранный период."`
	EventsPerMinute float64 `json:"events_per_minute" minimum:"0" example:"10.7" doc:"Среднее количество событий в минуту за выбранный период."`
	Errors          uint64  `json:"errors" minimum:"0" example:"42" doc:"Количество событий с типом error за выбранный период."`
}

type SeriesPoint struct {
	BucketStart time.Time `json:"bucket_start" example:"2026-05-26T10:00:00Z" doc:"Начало временного бакета."`
	BucketEnd   time.Time `json:"bucket_end" example:"2026-05-26T11:00:00Z" doc:"Конец временного бакета."`
	Accepted    uint64    `json:"accepted" minimum:"0" example:"1280" doc:"Количество принятых событий в бакете."`
	Error       uint64    `json:"error" minimum:"0" example:"8" doc:"Количество ошибочных событий в бакете."`
}

type EventRecord struct {
	ID          string          `json:"id" example:"018f9b2c-7b41-7cc2-a9fd-6e4f0d8c95c2" doc:"ID события в ClickHouse."`
	EventTime   time.Time       `json:"event_time" example:"2026-05-26T10:31:12Z" doc:"Время события."`
	EventSource string          `json:"event_source" minLength:"1" example:"billing-service" doc:"Источник события."`
	EventName   string          `json:"event_name" minLength:"1" example:"invoice.created" doc:"Название события."`
	EventType   string          `json:"event_type" enum:"accepted,error" example:"accepted" doc:"Тип результата обработки события."`
	Payload     json.RawMessage `json:"payload" doc:"Исходная полезная нагрузка события."`
}

type DimensionSource struct {
	EventSource string   `json:"event_source" minLength:"1" example:"billing-service" doc:"Источник событий."`
	EventNames  []string `json:"event_names" doc:"Названия событий, найденные для источника."`
}

type LiveSnapshot struct {
	ServerTime   time.Time         `json:"server_time" example:"2026-05-29T08:20:31Z" doc:"Время формирования live-снимка на стороне API service."`
	From         time.Time         `json:"from" example:"2026-05-29T08:20:30Z" doc:"Начало интервала live-данных, включительно."`
	To           time.Time         `json:"to" example:"2026-05-29T08:20:31Z" doc:"Конец интервала live-данных, не включительно."`
	Counters     []LiveCounter     `json:"counters" doc:"Счетчики событий, сгруппированные по секундным бакетам."`
	Dimensions   []DimensionSource `json:"dimensions" doc:"Новые источники и названия событий, найденные в live-интервале."`
	LatestEvents []EventRecord     `json:"latest_events" doc:"Последние события из live-интервала для обновления таблицы."`
}

type LiveCounter struct {
	BucketStart time.Time          `json:"bucket_start" example:"2026-05-29T08:20:30Z" doc:"Начало секундного live-бакета."`
	BucketEnd   time.Time          `json:"bucket_end" example:"2026-05-29T08:20:31Z" doc:"Конец секундного live-бакета."`
	TotalDelta  uint64             `json:"total_delta,omitempty" minimum:"0" example:"25" doc:"Общее количество событий за бакет, включая события, не попавшие в список latest_events."`
	Series      []LiveCounterPoint `json:"series" doc:"Счетчики accepted и error по источнику и названию события."`
}

type LiveCounterPoint struct {
	EventSource string `json:"event_source" minLength:"1" example:"website" doc:"Источник событий внутри live-бакета."`
	EventName   string `json:"event_name" minLength:"1" example:"page_view" doc:"Название события внутри live-бакета."`
	Accepted    uint64 `json:"accepted" minimum:"0" example:"12" doc:"Количество принятых событий за live-бакет."`
	Error       uint64 `json:"error" minimum:"0" example:"2" doc:"Количество ошибочных событий за live-бакет."`
}
