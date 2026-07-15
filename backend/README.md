# Backend

Базовый Go-модуль для сервисов Realtime Analytics Platform.

## Сервисы

- `cmd/api` - HTTP API для frontend, чтения метаданных из PostgreSQL и аналитики из ClickHouse.
- `cmd/ingest` - прием внешних событий через `POST /events` и `POST /events/batch`, будущая проверка API-ключа и публикация в Kafka.
- `cmd/worker` - будущий consumer Kafka, батчинг и запись событий в ClickHouse.

## Структура

- `internal/api` - код HTTP API для frontend.
- `internal/ingest` - код приема внешних событий и будущей публикации в Kafka.
- `internal/worker` - код будущего consumer Kafka и записи событий в ClickHouse.
- `internal/domain` - общие доменные типы.
- `internal/platform/config` - общие helpers для env-конфигурации.
- `internal/platform/httpserver` - общий запуск HTTP-серверов.
- `internal/platform/kafka` - будущие Kafka producer/consumer.
- `internal/platform/postgres` - будущие PostgreSQL-адаптеры и код `sqlc`.
- `internal/platform/clickhouse` - будущие ClickHouse-адаптеры.
- `internal/platform/logger` - будущая общая настройка логгера.
- `sql/postgres/queries` - SQL-запросы PostgreSQL для `sqlc`.
- `sql/clickhouse/queries` - SQL-запросы ClickHouse.
- `db/migrations/postgres` - миграции PostgreSQL.
- `db/migrations/clickhouse` - миграции ClickHouse.

## Команды

```bash
go test ./...
go run ./cmd/api
go run ./cmd/ingest
go run ./cmd/worker
sqlc generate
```

Пока внешние зависимости не подключены: каркас использует только стандартную библиотеку Go.

## Env для Ingest service

- `INGEST_ADDR` - HTTP-адрес сервиса.
- `POSTGRES_DSN` - PostgreSQL DSN для проверки API-ключей.
- `API_KEY_HASH_SECRET` - секрет HMAC-SHA256 для проверки полного API-ключа.
- `REDIS_ADDR` - Redis URL для rate limiting.
- `KAFKA_BROKERS` - список Kafka broker'ов через запятую.
- `KAFKA_TOPIC` - topic для сырых событий, по умолчанию `events.raw`.
- `INGEST_MAX_REQUEST_BODY_BYTES` - максимальный размер HTTP body.
- `INGEST_MAX_BATCH_EVENTS` - максимальное количество событий в массиве.
- `INGEST_MAX_EVENT_BYTES` - максимальный размер одного события.
- `INGEST_RATE_LIMIT_PER_MINUTE` - лимит событий на API-ключ в минуту.
- `INGEST_READINESS_TIMEOUT_SECONDS` - timeout readiness-проверок.
