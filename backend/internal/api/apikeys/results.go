package apikeys

import "realtime-analytics-platform/backend/internal/domain"

type ListResult struct {
	Items  []domain.APIKey
	Limit  int
	Offset int
	Total  int
}

type CreatedKey struct {
	APIKey  domain.APIKey
	FullKey string
}
