# Формат событий

## Raw event

Raw event - событие, которое внешняя система отправляет в платформу.

```json
{
  "event_time": "2026-05-22T12:00:04.123Z",
  "event_source": "website",
  "event_name": "add_to_cart",
  "event_type": "accepted",
  "payload": {}
}
```

Поля:

| Поле | Тип | Описание |
| --- | --- | --- |
| `event_time` | `string` | Время события в ISO 8601. |
| `event_source` | `string` | Источник события, например `website`, `mobile_app`, `crm`, `billing-service`. |
| `event_name` | `string` | Название события, например `page_view`, `add_to_cart`, `payment_created`. |
| `event_type` | `string` | Тип события. В первой версии используются значения `accepted` и `error`. |
| `payload` | `object` | Произвольная JSON-нагрузка события. |

## Kafka event

Kafka event - событие, которое публикуется во внутренний Kafka topic `events.raw`.

```json
{
  "event_time": "2026-05-22T12:00:04.123Z",
  "received_at": "2026-05-22T12:00:04.200Z",
  "event_source": "website",
  "event_name": "add_to_cart",
  "event_type": "accepted",
  "payload": {},
  "api_key_id": "00000000-0000-0000-0000-000000000000",
  "correlation_id": "11111111-1111-1111-1111-111111111111"
}
```

Поля:

| Поле | Тип | Описание |
| --- | --- | --- |
| `event_time` | `string` | Время события в ISO 8601. |
| `received_at` | `string` | Время приема события платформой в ISO 8601. |
| `event_source` | `string` | Источник события. |
| `event_name` | `string` | Название события. |
| `event_type` | `string` | Тип события. |
| `payload` | `object` | Произвольная JSON-нагрузка события. |
| `api_key_id` | `string` | Идентификатор API-ключа, через который пришло событие. |
| `correlation_id` | `string` | Идентификатор трассировки события внутри pipeline. |
