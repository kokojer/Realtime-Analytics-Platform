package apikeys

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	platformpostgres "realtime-analytics-platform/backend/internal/platform/postgres"
)

var (
	ErrForbidden      = errors.New("forbidden")
	ErrInvalidRequest = errors.New("invalid request")
)

type Service struct {
	repo         *platformpostgres.APIKeyRepository
	issuerSecret string
	hashSecret   string
	keyPrefix    string
}

func NewService(repo *platformpostgres.APIKeyRepository, issuerSecret string, hashSecret string, keyPrefix string) *Service {
	return &Service{
		repo:         repo,
		issuerSecret: issuerSecret,
		hashSecret:   hashSecret,
		keyPrefix:    keyPrefix,
	}
}

func (service *Service) List(ctx context.Context, limit int, offset int) (ListResult, error) {
	normalizedLimit, normalizedOffset := normalizePagination(limit, offset, MaxApiKeysLimit)
	result, err := service.repo.List(ctx, normalizedLimit, normalizedOffset)
	if err != nil {
		return ListResult{}, err
	}

	return ListResult{
		Items:  result.Items,
		Limit:  normalizedLimit,
		Offset: normalizedOffset,
		Total:  result.Total,
	}, nil
}

func (service *Service) Create(ctx context.Context, name string, secret string) (CreatedKey, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return CreatedKey{}, fmt.Errorf("%w: name is required", ErrInvalidRequest)
	}
	if service.issuerSecret == "" || service.hashSecret == "" {
		return CreatedKey{}, errors.New("api key secrets are not configured")
	}
	if err := service.validateIssuerSecret(secret); err != nil {
		return CreatedKey{}, err
	}

	publicID, err := randomToken(9)
	if err != nil {
		return CreatedKey{}, err
	}
	secretPart, err := randomToken(32)
	if err != nil {
		return CreatedKey{}, err
	}

	keyPrefix := fmt.Sprintf("%s_%s", service.keyPrefix, publicID)
	fullKey := fmt.Sprintf("%s_%s", keyPrefix, secretPart)
	keyHash := hashAPIKey(fullKey, service.hashSecret)

	apiKey, err := service.repo.Create(ctx, name, keyPrefix, keyHash)
	if err != nil {
		return CreatedKey{}, err
	}

	return CreatedKey{APIKey: apiKey, FullKey: fullKey}, nil
}

func (service *Service) Delete(ctx context.Context, id string, secret string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, fmt.Errorf("%w: id is required", ErrInvalidRequest)
	}
	if err := service.validateIssuerSecret(secret); err != nil {
		return false, err
	}

	return service.repo.Delete(ctx, id)
}

func (service *Service) validateIssuerSecret(secret string) error {
	if service.issuerSecret == "" {
		return errors.New("api key issuer secret is not configured")
	}
	if subtle.ConstantTimeCompare([]byte(secret), []byte(service.issuerSecret)) != 1 {
		return ErrForbidden
	}

	return nil
}

func normalizePagination(limit int, offset int, maxLimit int) (int, int) {
	normalizedLimit := limit
	if normalizedLimit <= 0 {
		normalizedLimit = DefaultApiKeysLimit
	}
	if normalizedLimit > maxLimit {
		normalizedLimit = maxLimit
	}

	normalizedOffset := offset
	if normalizedOffset < 0 {
		normalizedOffset = 0
	}
	if normalizedOffset > MaxApiKeysOffset {
		normalizedOffset = MaxApiKeysOffset
	}

	return normalizedLimit, normalizedOffset
}

func randomToken(byteCount int) (string, error) {
	bytes := make([]byte, byteCount)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func hashAPIKey(apiKey string, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(apiKey))
	return hex.EncodeToString(mac.Sum(nil))
}
