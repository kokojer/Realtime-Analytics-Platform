package redis

import (
	"context"
	"fmt"
	"time"
)

type RateLimiter struct {
	client         *Client
	limitPerMinute int
}

func NewRateLimiter(client *Client, limitPerMinute int) *RateLimiter {
	return &RateLimiter{
		client:         client,
		limitPerMinute: limitPerMinute,
	}
}

func (limiter *RateLimiter) Allow(ctx context.Context, apiKeyID string, eventCount int) (bool, error) {
	if limiter.limitPerMinute <= 0 {
		return true, nil
	}

	window := time.Now().UTC().Format("200601021504")
	key := fmt.Sprintf("ingest:rate_limit:%s:%s", apiKeyID, window)
	current, err := limiter.client.IncrByWithExpire(ctx, key, int64(eventCount), 2*time.Minute)
	if err != nil {
		return false, err
	}

	return current <= int64(limiter.limitPerMinute), nil
}
