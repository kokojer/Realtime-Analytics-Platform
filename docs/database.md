# Архитектура баз данных

## Общая идея

PostgreSQL хранит операционные данные платформы. На текущем этапе это только API-ключи.

ClickHouse хранит аналитические события и производные структуры для быстрых чтений в интерфейсе аналитики.

Основной поток аналитических событий в PostgreSQL не пишется. События сохраняются в ClickHouse через backend pipeline.

## PostgreSQL

### Назначение

PostgreSQL используется для хранения API-ключей и их служебных данных.

### Таблица `api_keys`

Таблица хранит API-ключи, которые используются для отправки событий в платформу.

```sql
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    key_prefix VARCHAR(255) NOT NULL,
    key_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT api_keys_name_not_empty CHECK (length(trim(name)) > 0),
    CONSTRAINT api_keys_key_prefix_not_empty CHECK (length(trim(key_prefix)) > 0),
    CONSTRAINT api_keys_key_hash_not_empty CHECK (length(trim(key_hash)) > 0)
);

CREATE UNIQUE INDEX api_keys_key_hash_unique_idx ON api_keys (key_hash);
CREATE UNIQUE INDEX api_keys_key_prefix_unique_idx ON api_keys (key_prefix);
CREATE INDEX api_keys_created_at_idx ON api_keys (created_at DESC);
CREATE INDEX api_keys_not_deleted_hash_idx
    ON api_keys (key_hash)
    WHERE deleted_at IS NULL;
```

Поля:

- `id` - внутренний идентификатор API-ключа. Используется как `api_key_id` в событиях ClickHouse.
- `name` - человекочитаемое название ключа для интерфейса.
- `key_prefix` - короткий публичный префикс ключа для отображения в интерфейсе.
- `key_hash` - хэш полного API-ключа. Полный ключ в базе не хранится.
- `created_at` - дата создания ключа.
- `deleted_at` - дата мягкого удаления ключа. Если поле заполнено, ключ считается удаленным.

### Функция `soft_delete_api_key`

Функция нужна для мягкого удаления API-ключей через `deleted_at`.

```sql
CREATE FUNCTION soft_delete_api_key()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE api_keys
    SET deleted_at = now()
    WHERE id = OLD.id
      AND deleted_at IS NULL;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
```

### Триггер `api_keys_soft_delete`

Триггер перехватывает физическое удаление строки из `api_keys` и заменяет его заполнением `deleted_at`.

```sql
CREATE TRIGGER api_keys_soft_delete
BEFORE DELETE ON api_keys
FOR EACH ROW
EXECUTE FUNCTION soft_delete_api_key();
```

## ClickHouse

### Назначение

ClickHouse используется для хранения истории событий и агрегированных структур для аналитики.

В минимальной схеме ClickHouse есть:

- сырая таблица событий;
- агрегированная таблица событий по минутам;
- materialized view для наполнения минутной агрегации;
- справочник пар `event_source` и `event_name`;
- materialized view для наполнения справочника событий.

### Таблица `events_raw`

Основная таблица сырых событий. В нее worker записывает нормализованные события.

```sql
CREATE TABLE events_raw
(
    id UUID DEFAULT generateUUIDv4(),
    event_time DateTime64(3, 'UTC'),
    received_at DateTime64(3, 'UTC') DEFAULT now64(3),
    event_name LowCardinality(String),
    event_source LowCardinality(String),
    event_type LowCardinality(String),
    payload String,
    api_key_id UUID
)
ENGINE = MergeTree
PARTITION BY toYYYYMMDD(event_time)
ORDER BY (event_time, event_source, event_name, event_type, api_key_id, id)
TTL toDateTime(event_time) + INTERVAL 180 DAY;
```

Поля:

- `id` - внутренний идентификатор события в платформе.
- `event_time` - время события, переданное внешней системой. Хранится в UTC с точностью до миллисекунд.
- `received_at` - время приема или записи события платформой. Хранится в UTC с точностью до миллисекунд.
- `event_name` - название события, например `add_to_cart`, `payment_created`, `login`.
- `event_source` - источник события, например `website`, `mobile_app`, `crm`, `test`.
- `event_type` - тип события. Значения задаются платформой, например `accepted`, `error`, `info`, `warning`.
- `payload` - сырой JSON события в виде строки.
- `api_key_id` - идентификатор API-ключа из PostgreSQL, через который пришло событие.

Особенности:

- `DateTime64(3, 'UTC')` хранит время в UTC с точностью до миллисекунд.
- `LowCardinality(String)` используется для строковых полей с повторяющимися значениями.
- `payload` хранится как `String`, чтобы поддерживать произвольный JSON без миграций схемы.
- `PARTITION BY toYYYYMMDD(event_time)` разделяет данные по дням события.
- `TTL toDateTime(event_time) + INTERVAL 180 DAY` удаляет события старше 180 дней.

### Таблица `events_by_minute`

Агрегированная таблица для аналитики по минутам. Используется для графиков, счетчиков и сводок за выбранный период.

```sql
CREATE TABLE events_by_minute
(
    minute DateTime('UTC'),
    event_source LowCardinality(String),
    event_name LowCardinality(String),
    event_type LowCardinality(String),
    events_count UInt64
)
ENGINE = SummingMergeTree
PARTITION BY toYYYYMMDD(minute)
ORDER BY (minute, event_source, event_name, event_type)
TTL minute + INTERVAL 180 DAY;
```

Поля:

- `minute` - начало минуты, к которой относится агрегат.
- `event_source` - источник события.
- `event_name` - название события.
- `event_type` - тип события.
- `events_count` - количество событий для комбинации `minute`, `event_source`, `event_name`, `event_type`.

Особенности:

- `SummingMergeTree` суммирует `events_count` для строк с одинаковым ключом сортировки.
- Таблица хранит не сырые события, а готовые минутные счетчики.
- TTL совпадает с горизонтом хранения сырых событий.

### Materialized View `events_by_minute_mv`

Materialized view наполняет таблицу `events_by_minute` при вставке событий в `events_raw`.

```sql
CREATE MATERIALIZED VIEW events_by_minute_mv
TO events_by_minute
AS
SELECT
    toStartOfMinute(event_time) AS minute,
    event_source,
    event_name,
    event_type,
    count() AS events_count
FROM events_raw
GROUP BY
    minute,
    event_source,
    event_name,
    event_type;
```

Назначение:

- группировать новые события по минутам;
- сохранять количество событий по источнику, названию события и типу;
- разгружать аналитические запросы от постоянного чтения `events_raw`.

### Таблица `events_by_source_name`

Справочная таблица для списка доступных источников и названий событий. Используется для фильтров в интерфейсе.

```sql
CREATE TABLE events_by_source_name
(
    event_source LowCardinality(String),
    event_name LowCardinality(String),
    first_seen SimpleAggregateFunction(min, DateTime64(3, 'UTC')),
    last_seen SimpleAggregateFunction(max, DateTime64(3, 'UTC'))
)
ENGINE = AggregatingMergeTree
ORDER BY (event_source, event_name)
TTL toDateTime(last_seen) + INTERVAL 180 DAY;
```

Поля:

- `event_source` - источник события.
- `event_name` - название события.
- `first_seen` - первое время, когда такая пара `event_source` и `event_name` встретилась.
- `last_seen` - последнее время, когда такая пара `event_source` и `event_name` встретилась.

Особенности:

- Таблица хранит справочник встречавшихся пар, а не количество событий.
- `AggregatingMergeTree` объединяет повторяющиеся пары `event_source` и `event_name`.
- `first_seen` хранит минимальное время события для пары.
- `last_seen` хранит максимальное время события для пары.
- TTL удаляет пары, которые не встречались дольше 180 дней.

### Materialized View `events_by_source_name_mv`

Materialized view наполняет справочник `events_by_source_name` при вставке событий в `events_raw`.

```sql
CREATE MATERIALIZED VIEW events_by_source_name_mv
TO events_by_source_name
AS
SELECT
    event_source,
    event_name,
    min(event_time) AS first_seen,
    max(event_time) AS last_seen
FROM events_raw
GROUP BY
    event_source,
    event_name;
```

Назначение:

- фиксировать новые пары `event_source` и `event_name`;
- обновлять временные границы `first_seen` и `last_seen`;
- давать интерфейсу легкий источник данных для фильтров.

## Redis

### Назначение

Redis используется как временное хранилище для live-данных и быстрых счетчиков.

Redis не хранит аналитическую историю и не является источником истины. История событий хранится в ClickHouse, API-ключи хранятся в PostgreSQL.

В минимальной схеме Redis нужен для:

- live-счетчиков, которые отдаются во frontend через SSE;
- rate limiting для входящих запросов в `ingest service`.

### Live-счетчики `live:sec:{second}:series`

Hash со счетчиками событий за одну секунду. Используется для формирования live-delta в SSE.

Ключ:

```text
live:sec:{second}:series
```

Пример:

```text
live:sec:2026-05-21T12:30:15Z:series
```

Поля hash:

```text
{event_source}|{event_name}|{event_type}
```

Примеры полей:

```text
website|add_to_cart|accepted
website|payment_failed|error
crm|lead_created|accepted
```

Значение:

- количество событий для комбинации `event_source`, `event_name`, `event_type` за указанную секунду.

TTL:

- 5 секунд. Ключ нужен только как короткая live-delta для ближайшего SSE-tick.

### Live-справочник `live:sec:{second}:dimensions`

Set с парами источника и названия события, которые встретились за одну секунду. Используется для обновления фильтров в интерфейсе без обращения к ClickHouse на каждый live-tick.

Ключ:

```text
live:sec:{second}:dimensions
```

Пример:

```text
live:sec:2026-05-21T12:30:15Z:dimensions
```

Значения set:

```text
{event_source}|{event_name}
```

Примеры значений:

```text
website|add_to_cart
website|payment_failed
crm|lead_created
```

TTL:

- 5 секунд. Ключ нужен только как короткая live-delta для ближайшего SSE-tick.

### Последние события за секунду `live:sec:{second}:latest_events`

List с последними событиями за одну секунду. Используется для live-обновления первой страницы таблицы во frontend через SSE.

Ключ:

```text
live:sec:{second}:latest_events
```

Пример:

```text
live:sec:2026-05-21T12:30:15Z:latest_events
```

Значение элемента списка:

```json
{
  "id": "00000000-0000-0000-0000-000000000000",
  "event_time": "2026-05-21T12:30:15.123Z",
  "event_source": "website",
  "event_name": "add_to_cart",
  "event_type": "accepted",
  "payload": {}
}
```

Ограничение размера:

- хранить максимум 200 событий за секунду;
- если за секунду пришло больше 200 событий, в списке остаются только последние 200 событий для live-отображения.

Особенности:

- список хранит только live-delta для конкретной секунды;
- frontend использует эти события только для обновления первой страницы таблицы;
- если пользователь находится не на первой странице, новые события не вставляются в текущую таблицу, чтобы не ломать просмотр исторических данных;
- полная история последних событий читается из ClickHouse;
- при большом потоке событий frontend может получить максимум 200 новых строк за один SSE-tick.

TTL:

- 5 секунд. Ключ нужен только как короткая live-delta для ближайшего SSE-tick. После отправки данных во frontend он больше не используется.

### Общее количество событий за секунду `live:sec:{second}:total_events`

String-счетчик с общим количеством событий, полученных за одну секунду. Используется для обновления общего `total` в live-таблице через SSE.

Ключ:

```text
live:sec:{second}:total_events
```

Пример:

```text
live:sec:2026-05-21T12:30:15Z:total_events
```

Значение:

- целое число событий, полученных за указанную секунду.

Особенности:

- счетчик отражает все события за секунду, а не только события из `live:sec:{second}:latest_events`;
- если за секунду пришло 1000 событий, значение счетчика равно `1000`, даже если в live-списке хранится максимум 200 событий;
- frontend может использовать значение как `total_delta` и прибавлять его к текущему `total`;
- точный исторический `total` по фильтрам остается в ClickHouse и читается обычными analytics endpoint-ами.

TTL:

- 5 секунд. Счетчик нужен только для ближайшего SSE-tick, чтобы обновить live-total на frontend.

### Rate limiting по API-ключу

Счетчик запросов или событий по API-ключу за короткое окно времени. Минимальный лимит платформы - не больше 5000 входящих запросов в секунду на один API-ключ.

Ключ:

```text
rate:api_key:{api_key_id}:sec:{second}
```

Пример:

```text
rate:api_key:00000000-0000-0000-0000-000000000000:sec:2026-05-21T12:30:15Z
```

Значение:

- количество входящих запросов или событий от API-ключа за указанную секунду.

Лимит:

- максимум 5000 запросов в секунду на один API-ключ;
- если счетчик превышает `5000`, ingest service должен отклонять новые запросы по этому API-ключу до следующей секунды.

TTL:

- 5 секунд. Ключ нужен только для проверки короткого секундного окна.

Назначение:

- ограничивать поток событий от конкретного API-ключа;
- защищать Kafka, worker и ClickHouse от чрезмерного или ошибочного входящего трафика.

## Итоговая минимальная схема

PostgreSQL:

- таблица `api_keys`;
- функция `soft_delete_api_key`;
- триггер `api_keys_soft_delete`.

ClickHouse:

- таблица `events_raw`;
- таблица `events_by_minute`;
- materialized view `events_by_minute_mv`;
- таблица `events_by_source_name`;
- materialized view `events_by_source_name_mv`.

Redis:

- hash `live:sec:{second}:series`;
- set `live:sec:{second}:dimensions`;
- list `live:sec:{second}:latest_events`;
- счетчики `live:sec:{second}:total_events`;
- счетчики `rate:api_key:{api_key_id}:sec:{second}`.
