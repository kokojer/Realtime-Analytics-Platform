package events

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"realtime-analytics-platform/backend/internal/domain"
	platformkafka "realtime-analytics-platform/backend/internal/platform/kafka"
	platformpostgres "realtime-analytics-platform/backend/internal/platform/postgres"
)

var (
	ErrUnauthorized     = errors.New("unauthorized")
	ErrInvalidRequest   = errors.New("invalid request")
	ErrRateLimited      = errors.New("rate limited")
	ErrDependencyFailed = errors.New("dependency failed")
)

type APIKeyVerifier struct {
	repo       *platformpostgres.APIKeyRepository
	hashSecret string
}

func NewAPIKeyVerifier(repo *platformpostgres.APIKeyRepository, hashSecret string) *APIKeyVerifier {
	return &APIKeyVerifier{repo: repo, hashSecret: hashSecret}
}

func (verifier *APIKeyVerifier) Verify(ctx context.Context, fullKey string) (domain.APIKey, error) {
	fullKey = strings.TrimSpace(fullKey)
	if fullKey == "" || verifier.hashSecret == "" {
		return domain.APIKey{}, ErrUnauthorized
	}

	hash := hashAPIKey(fullKey, verifier.hashSecret)
	apiKey, ok, err := verifier.repo.GetActiveByHash(ctx, hash)
	if err != nil {
		return domain.APIKey{}, err
	}
	if !ok {
		return domain.APIKey{}, ErrUnauthorized
	}

	return apiKey, nil
}

type RateLimiter interface {
	Allow(ctx context.Context, apiKeyID string, eventCount int) (bool, error)
}

type Producer interface {
	Publish(ctx context.Context, messages []platformkafka.Message) error
}

type KeyVerifier interface {
	Verify(ctx context.Context, fullKey string) (domain.APIKey, error)
}

type Limits struct {
	MaxBatchEvents int
	MaxEventBytes  int
}

type Service struct {
	apiKeyVerifier KeyVerifier
	limiter        RateLimiter
	producer       Producer
	limits         Limits
}

func NewService(apiKeyVerifier KeyVerifier, limiter RateLimiter, producer Producer, limits Limits) *Service {
	return &Service{
		apiKeyVerifier: apiKeyVerifier,
		limiter:        limiter,
		producer:       producer,
		limits:         limits,
	}
}

type EventInput struct {
	EventTime   time.Time      `json:"event_time" required:"true" doc:"Время события в ISO 8601."`
	EventSource string         `json:"event_source" required:"true" minLength:"1" doc:"Источник события."`
	EventName   string         `json:"event_name" required:"true" minLength:"1" doc:"Название события."`
	EventType   string         `json:"event_type" required:"true" enum:"accepted,error" doc:"Тип события."`
	Payload     map[string]any `json:"payload" required:"true" doc:"Сырой JSON payload события."`
}

type AcceptedEvent struct {
	APIKeyID      string         `json:"api_key_id"`
	ReceivedAt    time.Time      `json:"received_at"`
	CorrelationID string         `json:"correlation_id"`
	EventTime     time.Time      `json:"event_time"`
	EventSource   string         `json:"event_source"`
	EventName     string         `json:"event_name"`
	EventType     string         `json:"event_type"`
	Payload       map[string]any `json:"payload"`
}

type AcceptResult struct {
	Accepted      int
	CorrelationID string
}

func (service *Service) Accept(ctx context.Context, fullKey string, correlationID string, input []EventInput) (AcceptResult, error) {
	correlationID = normalizeCorrelationID(correlationID)

	if err := service.validateBatch(input); err != nil {
		return AcceptResult{}, err
	}

	apiKey, err := service.apiKeyVerifier.Verify(ctx, fullKey)
	if err != nil {
		return AcceptResult{}, err
	}

	allowed, err := service.limiter.Allow(ctx, apiKey.ID, len(input))
	if err != nil {
		return AcceptResult{}, fmt.Errorf("%w: rate limit check failed: %v", ErrDependencyFailed, err)
	}
	if !allowed {
		return AcceptResult{}, ErrRateLimited
	}

	receivedAt := time.Now().UTC()
	messages := make([]platformkafka.Message, 0, len(input))
	for _, item := range input {
		event := AcceptedEvent{
			APIKeyID:      apiKey.ID,
			ReceivedAt:    receivedAt,
			CorrelationID: correlationID,
			EventTime:     item.EventTime,
			EventSource:   strings.TrimSpace(item.EventSource),
			EventName:     strings.TrimSpace(item.EventName),
			EventType:     strings.TrimSpace(item.EventType),
			Payload:       item.Payload,
		}
		messages = append(messages, platformkafka.Message{
			Key:           []byte(apiKey.ID),
			Value:         event,
			CorrelationID: correlationID,
		})
	}

	if err := service.producer.Publish(ctx, messages); err != nil {
		return AcceptResult{}, fmt.Errorf("%w: kafka publish failed: %v", ErrDependencyFailed, err)
	}

	return AcceptResult{Accepted: len(input), CorrelationID: correlationID}, nil
}

func (service *Service) validateBatch(input []EventInput) error {
	if len(input) == 0 {
		return fmt.Errorf("%w: events array is required", ErrInvalidRequest)
	}
	if service.limits.MaxBatchEvents > 0 && len(input) > service.limits.MaxBatchEvents {
		return fmt.Errorf("%w: events array is too large", ErrInvalidRequest)
	}

	for index, item := range input {
		if service.limits.MaxEventBytes > 0 {
			size, err := json.Marshal(item)
			if err != nil {
				return fmt.Errorf("%w: event is not valid JSON at index %d", ErrInvalidRequest, index)
			}
			if len(size) > service.limits.MaxEventBytes {
				return fmt.Errorf("%w: event is too large at index %d", ErrInvalidRequest, index)
			}
		}
	}

	return nil
}

func normalizeCorrelationID(value string) string {
	value = strings.TrimSpace(value)
	if value != "" {
		return value
	}

	return uuid.NewString()
}

func hashAPIKey(apiKey string, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(apiKey))
	return hex.EncodeToString(mac.Sum(nil))
}
