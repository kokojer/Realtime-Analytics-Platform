package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"realtime-analytics-platform/backend/internal/domain"
	"realtime-analytics-platform/backend/internal/platform/postgres/sqlc"
)

type APIKeyRepository struct {
	queries *sqlc.Queries
}

func NewAPIKeyRepository(db *pgxpool.Pool) *APIKeyRepository {
	return &APIKeyRepository{queries: sqlc.New(db)}
}

type APIKeyListResult struct {
	Items []domain.APIKey
	Total int
}

func (repository *APIKeyRepository) List(ctx context.Context, limit int, offset int) (APIKeyListResult, error) {
	total, err := repository.queries.CountAPIKeys(ctx)
	if err != nil {
		return APIKeyListResult{}, err
	}

	rows, err := repository.queries.ListAPIKeys(ctx, sqlc.ListAPIKeysParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return APIKeyListResult{}, err
	}

	apiKeys := make([]domain.APIKey, 0, len(rows))
	for _, row := range rows {
		apiKeys = append(apiKeys, domain.APIKey{
			ID:        row.ID,
			Name:      row.Name,
			Prefix:    row.Prefix,
			CreatedAt: row.CreatedAt,
		})
	}

	return APIKeyListResult{
		Items: apiKeys,
		Total: int(total),
	}, nil
}

func (repository *APIKeyRepository) Create(ctx context.Context, name string, prefix string, hash string) (domain.APIKey, error) {
	row, err := repository.queries.CreateAPIKey(ctx, sqlc.CreateAPIKeyParams{
		Name:      name,
		KeyPrefix: prefix,
		KeyHash:   hash,
	})
	if err != nil {
		return domain.APIKey{}, err
	}

	return domain.APIKey{
		ID:        row.ID,
		Name:      row.Name,
		Prefix:    row.Prefix,
		CreatedAt: row.CreatedAt,
	}, nil
}

func (repository *APIKeyRepository) Delete(ctx context.Context, id string) (bool, error) {
	uuid := pgtype.UUID{}
	if err := uuid.Scan(id); err != nil {
		return false, err
	}

	rowsAffected, err := repository.queries.DeleteAPIKey(ctx, uuid)
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}

func (repository *APIKeyRepository) GetActiveByHash(ctx context.Context, hash string) (domain.APIKey, bool, error) {
	row, err := repository.queries.GetActiveAPIKeyByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.APIKey{}, false, nil
		}
		return domain.APIKey{}, false, err
	}

	return domain.APIKey{
		ID:        row.ID,
		Name:      row.Name,
		Prefix:    row.Prefix,
		CreatedAt: row.CreatedAt,
	}, true, nil
}
