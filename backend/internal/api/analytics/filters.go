package analytics

import "time"

type Filter struct {
	From        time.Time
	To          time.Time
	EventSource string
	EventName   string
	EventType   string
	Limit       int
	Cursor      string
	CursorTime  time.Time
	CursorID    string
}
