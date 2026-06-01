package readiness

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	postgres   *pgxpool.Pool
	clickHouse *sql.DB
}

func NewService(postgres *pgxpool.Pool, clickHouse *sql.DB) *Service {
	return &Service{
		postgres:   postgres,
		clickHouse: clickHouse,
	}
}

func (service *Service) Check(ctx context.Context) error {
	if err := service.postgres.Ping(ctx); err != nil {
		return fmt.Errorf("postgres is not ready: %w", err)
	}
	if err := service.clickHouse.PingContext(ctx); err != nil {
		return fmt.Errorf("clickhouse is not ready: %w", err)
	}

	return nil
}
