package readiness

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	platformkafka "realtime-analytics-platform/backend/internal/platform/kafka"
	platformredis "realtime-analytics-platform/backend/internal/platform/redis"
)

type Service struct {
	postgres *pgxpool.Pool
	redis    *platformredis.Client
	producer *platformkafka.Producer
	timeout  time.Duration
}

func NewService(postgres *pgxpool.Pool, redis *platformredis.Client, producer *platformkafka.Producer, timeout time.Duration) *Service {
	return &Service{
		postgres: postgres,
		redis:    redis,
		producer: producer,
		timeout:  timeout,
	}
}

func (service *Service) Check(ctx context.Context) error {
	if service.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, service.timeout)
		defer cancel()
	}

	if err := service.postgres.Ping(ctx); err != nil {
		return err
	}
	if err := service.redis.Ping(ctx); err != nil {
		return err
	}
	if err := service.producer.Ping(ctx); err != nil {
		return err
	}

	return nil
}
