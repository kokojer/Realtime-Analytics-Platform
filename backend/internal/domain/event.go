package domain

import (
	"encoding/json"
	"time"
)

type Event struct {
	TenantID   string          `json:"tenant_id" doc:"ID tenant, к которому относится событие."`
	ProjectID  string          `json:"project_id" doc:"ID проекта внутри tenant."`
	EventName  string          `json:"event_name" doc:"Название события."`
	EventTime  time.Time       `json:"event_time" doc:"Время события в UTC."`
	UserID     string          `json:"user_id,omitempty" doc:"ID пользователя, если он известен."`
	SessionID  string          `json:"session_id,omitempty" doc:"ID пользовательской сессии, если он известен."`
	Properties json.RawMessage `json:"properties,omitempty" doc:"Произвольные свойства события."`
	Source     string          `json:"source,omitempty" doc:"Источник события."`
}
