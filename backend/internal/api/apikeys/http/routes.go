package apikeyshttp

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"realtime-analytics-platform/backend/internal/api/apikeys"
)

func Register(api huma.API, service *apikeys.Service, logger *slog.Logger) {
	huma.Register(api, huma.Operation{
		OperationID: "list-api-keys",
		Method:      http.MethodGet,
		Path:        "/api/api-keys",
		Summary:     "Получить список API-ключей",
		Tags:        []string{"API-ключи"},
	}, func(ctx context.Context, input *ListAPIKeysInput) (*ListAPIKeysOutput, error) {
		result, err := service.List(ctx, input.Limit, input.Offset)

		if err != nil {
			logger.Error("list api keys failed", slog.Any("error", err))
			return nil, huma.Error500InternalServerError("internal server error")
		}

		return &ListAPIKeysOutput{
			Body: ListAPIKeysResponse{
				Items:  result.Items,
				Limit:  result.Limit,
				Offset: result.Offset,
				Total:  result.Total,
			},
		}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "create-api-key",
		Method:        http.MethodPost,
		Path:          "/api/api-keys",
		Summary:       "Создать API-ключ",
		Tags:          []string{"API-ключи"},
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, input *CreateAPIKeyInput) (*CreateAPIKeyOutput, error) {
		created, err := service.Create(ctx, input.Body.Name, input.Body.Secret)
		if err != nil {
			if errors.Is(err, apikeys.ErrForbidden) {
				return nil, huma.Error403Forbidden("Передан невалидный секрет!")
			}
			if errors.Is(err, apikeys.ErrInvalidRequest) {
				return nil, huma.Error400BadRequest(err.Error())
			}

			logger.Error("create api key failed", slog.Any("error", err))
			return nil, huma.Error500InternalServerError("internal server error")
		}

		return &CreateAPIKeyOutput{
			Status: http.StatusCreated,
			Body: CreateAPIKeyResponse{
				APIKey:  created.APIKey,
				FullKey: created.FullKey,
			},
		}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-api-key",
		Method:        http.MethodDelete,
		Path:          "/api/api-keys/{id}",
		Summary:       "Удалить API-ключ",
		Tags:          []string{"API-ключи"},
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, input *DeleteAPIKeyInput) (*DeleteAPIKeyOutput, error) {
		deleted, err := service.Delete(ctx, input.ID, input.Body.Secret)
		if err != nil {
			if errors.Is(err, apikeys.ErrForbidden) {
				return nil, huma.Error403Forbidden("Передан невалидный секрет!")
			}
			if errors.Is(err, apikeys.ErrInvalidRequest) {
				return nil, huma.Error400BadRequest(err.Error())
			}

			logger.Error("delete api key failed", slog.String("id", input.ID), slog.Any("error", err))
			return nil, huma.Error500InternalServerError("internal server error")
		}
		if !deleted {
			return nil, huma.Error404NotFound("api key not found")
		}

		return &DeleteAPIKeyOutput{Status: http.StatusNoContent}, nil
	})
}
