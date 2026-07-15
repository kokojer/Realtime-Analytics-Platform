# Архитектура Realtime Analytics Platform

## Цель системы

Realtime Analytics Platform принимает события от сторонних систем, сохраняет их в аналитическое хранилище и показывает статистику в web-интерфейсе через графики, диаграммы, таблицы и realtime-виджеты.

Система проектируется под нагрузку минимум 1000 входящих event-запросов в секунду.

## Общая идея

Основной принцип архитектуры: не выполнять тяжелую обработку события внутри HTTP-запроса.

Входящий запрос должен пройти быстрый путь:

```text
external system -> ingest service -> Kafka -> worker -> ClickHouse
```

`ingest service` быстро принимает событие, проверяет API-ключ и базовые условия, публикует сообщение в Kafka и возвращает ответ клиенту. `worker` асинхронно читает события из Kafka, собирает их в батчи и пишет в ClickHouse.

Это позволяет:

- выдерживать всплески входящего трафика;
- не терять события при временной недоступности ClickHouse;
- масштабировать прием событий и обработку независимо;
- писать в ClickHouse батчами, а не одиночными insert'ами.

Production-развертывание ориентировано на Kubernetes.

Перед всем приложением стоит Nginx Ingress Controller. Он принимает внешний HTTP/HTTPS-трафик и маршрутизирует его на разные Kubernetes Services: `frontend`, `api` и `ingest`.

Дальше Kubernetes Service балансирует трафик до pods нужного сервиса. Frontend собирается как статическое приложение и отдается через Nginx container внутри Kubernetes.

## Основные компоненты

### Frontend

Frontend пишется на React + TypeScript.

Технологический стек frontend:

- React последней стабильной версии;
- TypeScript последней стабильной версии;
- Vite как сборщик;
- pnpm для управления пакетами;
- Material UI как основной UI Kit;
- Material UI X Charts для базовых графиков;
- Nivo для графиков, которых не хватает в Material UI X Charts;
- TanStack Query для запросов и серверного состояния.

Задачи frontend:

- отображать дашборды;
- показывать графики, диаграммы и таблицы;
- давать пользователю фильтры по проектам, событиям и времени;
- отображать loading, empty и error-состояния;
- получать данные через `api service`;
- получать realtime-обновления через WebSocket или SSE, если они будут добавлены.

Frontend должен быть рабочим интерфейсом аналитической платформы, а не landing page.

В production frontend отдается через Nginx container. Nginx Ingress Controller принимает внешний пользовательский трафик, направляет его на Kubernetes Service `frontend`, а тот балансирует запросы до frontend pods.

Просмотр frontend и аналитики доступен без авторизации. Пользователь сразу попадает на дашборд с графиками и таблицами.

Через frontend также можно сгенерировать API-ключ для отправки событий. Для генерации нужно передать секретную строку, которая хранится в env backend'а.

### API Service

`api service` - Go-сервис для frontend.

Задачи:

- работа с проектами и настройками;
- генерация API-ключей по секретной строке из env;
- управление API-ключами;
- хранение и чтение конфигурации дашбордов;
- чтение метаданных из PostgreSQL;
- чтение аналитики из ClickHouse;
- выдача данных для графиков, диаграмм и таблиц.

API service не принимает высоконагруженный поток событий от внешних систем. Для этого есть отдельный `ingest service`.

API service не требует пользовательской авторизации для чтения дашбордов и аналитики.

Пользовательские API-запросы проходят через Nginx Ingress Controller, затем через Kubernetes Service `api` к pods `api service`.

API service публикует машинное описание своего HTTP-контракта через `GET /openapi.json`. OpenAPI-схема генерируется Huma из Go-типов и зарегистрированных endpoints сервиса. Схема должна описывать все пользовательские endpoints API service, health/readiness endpoints и формат ошибок. Frontend использует эту схему как источник типов для HTTP-запросов и ответов, чтобы контракт backend и frontend не расходился вручную. Для ручной проверки API service также отдает HTML-документацию, например через `GET /docs`.

### Ingest Service

`ingest service` - Go-сервис для приема событий от внешних систем.

Задачи:

- принимать `POST /events`;
- проверять API-ключ;
- проверять размер запроса;
- выполнять базовую валидацию payload'а;
- применять rate limiting через Redis;
- публиковать массив событий в Kafka;
- быстро возвращать клиенту `202 Accepted`.

Ingest service не должен писать события напрямую в ClickHouse. Его задача - принять событие и надежно передать его в Kafka.

Внешние event-запросы проходят через Nginx Ingress Controller, затем через Kubernetes Service `ingest` к pods ingest service.

Если API-ключ отсутствует или не найден в PostgreSQL, ingest service должен отклонить запрос и не публиковать событие в Kafka.

После проверки API-ключа ingest service должен проверить лимиты в Redis. Если лимит по ключу, проекту или tenant'у превышен, сервис должен вернуть `429 Too Many Requests` и не публиковать событие в Kafka.

### Kafka

Kafka используется как очередь и буфер между приемом событий и обработкой.

Backend-сервисы работают с Kafka через Go-библиотеку `franz-go` (`github.com/twmb/franz-go`). Ingest service использует ее для producer'а в topic `events.raw`, worker service - для чтения сообщений из Kafka.

Задачи Kafka:

- сглаживать всплески входящего трафика;
- хранить события до обработки worker'ами;
- давать возможность масштабировать worker'ы независимо от ingest service;
- обеспечивать повторное чтение сообщений при сбоях;
- отделять HTTP-прием событий от записи в ClickHouse.

Базовый topic:

```text
events.raw
```

Дополнительно могут появиться:

```text
events.invalid
events.dead_letter
events.enriched
```

Ключ партиционирования стоит выбирать так, чтобы сохранять нужный порядок обработки внутри клиента, проекта или tenant'а. В первой версии, пока во входящем событии нет `project_id` и `tenant_id`, ключ строится от `api_key_id`.

```text
api_key_id
```

Если позже у API-ключа появится связь с project или tenant, partition key можно будет заменить на `project_id` или `tenant_id` без изменения HTTP-контракта события.

### Worker Service

`worker service` - Go-сервис для обработки событий из Kafka.

Задачи:

- читать события из Kafka;
- валидировать payload глубже, чем ingest service;
- нормализовать поля;
- обогащать события служебными данными;
- собирать события в батчи;
- писать батчи в ClickHouse;
- повторять временно упавшие операции;
- отправлять невалидные события в dead-letter поток или таблицу.

Worker должен сбрасывать батч в ClickHouse по одному из условий:

- накопилось достаточно событий, например 1000;
- прошел интервал flush, например 1 секунда.

При 1000 RPS это позволяет превратить 1000 одиночных HTTP-запросов примерно в 1-несколько batch insert'ов в ClickHouse.

### PostgreSQL

PostgreSQL хранит операционные данные платформы.

В PostgreSQL хранятся:

- проекты;
- API-ключи;
- настройки дашбордов;
- сохраненные отчеты;
- метаданные схем событий;
- служебные данные для генерации и проверки API-ключей;
- лимиты и квоты по API-ключам, если появятся.

PostgreSQL не должен хранить основной поток аналитических событий.

Для работы с PostgreSQL используется `sqlc`. SQL-запросы пишутся вручную, а Go-код для них генерируется.

### ClickHouse

ClickHouse хранит аналитические данные.

В ClickHouse хранятся:

- сырые события;
- агрегированные события;
- materialized views;
- таблицы, оптимизированные под конкретные дашборды.

ClickHouse должен получать данные батчами через worker service.

Базовая таблица событий может выглядеть так:

```sql
CREATE TABLE events
(
    tenant_id UUID,
    project_id UUID,
    event_name LowCardinality(String),
    event_time DateTime64(3),
    received_at DateTime64(3),
    user_id String,
    session_id String,
    properties JSON,
    source String
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(event_time)
ORDER BY (tenant_id, project_id, event_name, event_time);
```

Точная схема может измениться после проектирования формата событий.

### Redis

Redis входит в состав системы и используется для быстрых временных данных, которые не должны храниться в PostgreSQL или ClickHouse.

Основные сценарии Redis:

- rate limiting для ingest-запросов;
- дедупликация событий по `event_id`;
- кэширование тяжелых запросов дашбордов;
- realtime-счетчики для live-виджетов;
- временное состояние WebSocket или SSE.

Rate limiting для ingest service является обязательным сценарием. Ingest service должен обращаться к Redis до публикации события в Kafka и отклонять запросы сверх лимита ответом `429 Too Many Requests`.

Redis не должен быть источником истины для аналитической истории.

## Схема взаимодействия

```mermaid
flowchart LR
    EXT["Сторонние системы"] --> ING["Nginx Ingress Controller"]
    USER["Пользователь"] --> ING

    ING --> KSI["Kubernetes Service: ingest"]
    ING --> KSF["Kubernetes Service: frontend"]
    ING --> KSA["Kubernetes Service: api"]

    KSI --> I1["Go Ingest API pod #1"]
    KSI --> I2["Go Ingest API pod #2"]
    KSI --> I3["Go Ingest API pod #3"]

    I1 --> K["Kafka"]
    I2 --> K
    I3 --> K

    I1 --> R["Redis"]
    I2 --> R
    I3 --> R

    K --> W1["Go Worker #1"]
    K --> W2["Go Worker #2"]
    K --> W3["Go Worker #3"]

    W1 --> CH["ClickHouse"]
    W2 --> CH
    W3 --> CH

    KSF --> FRONT["Nginx pod со статикой React"]

    KSA --> A1["Go API pod #1"]
    KSA --> A2["Go API pod #2"]

    A1 --> PG["PostgreSQL"]
    A2 --> PG

    A1 --> CH
    A2 --> CH

    A1 --> R
    A2 --> R
```

## Поток записи события

```mermaid
sequenceDiagram
    participant S as Сторонняя система
    participant I as Ingest Service
    participant R as Redis
    participant K as Kafka
    participant W as Worker Service
    participant C as ClickHouse

    S->>I: POST /events
    I->>I: Проверка API-ключа и базовая валидация
    I->>R: Проверка rate limit
    I->>K: Publish в events.raw
    I-->>S: 202 Accepted

    K->>W: Consume сообщений
    W->>W: Валидация, нормализация, батчинг
    W->>C: Batch insert
```

## Поток чтения данных для дашборда

```mermaid
sequenceDiagram
    participant F as Frontend
    participant A as API Service
    participant P as PostgreSQL
    participant C as ClickHouse
    participant R as Redis

    F->>A: GET /dashboards/{id}
    A->>P: Получить настройки дашборда
    A->>R: Проверить кэш результата
    alt cache hit
        R-->>A: Кэшированные данные
    else cache miss
        A->>C: Выполнить аналитический запрос
        C-->>A: Результат
        A->>R: Сохранить короткий кэш
    end
    A-->>F: Данные для графиков и таблиц
```

Redis в этом потоке используется для короткого кэша тяжелых аналитических запросов. Если кэш недоступен, API service может временно читать данные напрямую из PostgreSQL и ClickHouse, но это считается деградацией, а не штатным отсутствием Redis.

Чтение данных для дашборда не требует авторизации пользователя.

## Генерация API-ключа

API-ключ нужен для отправки событий в ingest service.

Пользователь может сгенерировать API-ключ через frontend. Для этого frontend отправляет в API service секретную строку. API service сравнивает ее со значением из env, например `API_KEY_ISSUER_SECRET`.

Если секрет совпал, API service создает новый API-ключ, сохраняет его метаданные в PostgreSQL и возвращает ключ пользователю. Если секрет не совпал, API service отклоняет запрос.

```mermaid
sequenceDiagram
    participant F as Frontend
    participant A as API Service
    participant P as PostgreSQL

    F->>A: POST /api-keys с секретной строкой
    A->>A: Сравнить секрет со значением из env
    alt секрет верный
        A->>P: Сохранить API-ключ
        A-->>F: Вернуть API-ключ
    else секрет неверный
        A-->>F: Отклонить запрос
    end
```

## Масштабирование

Для MVP достаточно:

```text
frontend: 1 статическая сборка
api: 1 инстанс
ingest: 1 инстанс
worker: 1 инстанс
kafka: 1 broker
postgres: 1 инстанс
clickhouse: 1 инстанс
redis: 1 инстанс
```

Для production под 1000 RPS:

```text
deployment: Kubernetes
ingress: Nginx Ingress Controller
internal balancing: Kubernetes Service
frontend: 1-2 Nginx pod'а со статикой React за Kubernetes Service
api: 2 pod'а за Kubernetes Service
ingest: 2-3 pod'а за Kubernetes Service
worker: 3-6 pod'ов
kafka: 3 broker'а
postgres: primary + backups, опционально read replica
clickhouse: 1 node на старте, кластер позже при росте объема данных
redis: 1-3 инстанса в зависимости от требований к отказоустойчивости
```

Первыми масштабируются `ingest service` и `worker service`, потому что именно они принимают и обрабатывают основной поток событий.

## Отказоустойчивость

Если ClickHouse временно недоступен, ingest service продолжает принимать события, пока Kafka способна их хранить.

Если worker падает, Kafka сохраняет непрочитанные сообщения, и другой worker может продолжить обработку.

Если API service падает, это не должно останавливать прием событий. Пользовательский интерфейс может быть недоступен, но ingestion должен продолжать работать.

Если ingest service получает больше трафика, чем worker'ы успевают обработать, растет consumer lag в Kafka. Это сигнал для масштабирования worker'ов или оптимизации записи в ClickHouse.

Если Redis временно недоступен, ingest service не должен обходить rate limiting молча. Для публичного ingest API безопаснее вернуть временную ошибку, например `503 Service Unavailable`, чем принять неограниченный поток событий без контроля лимитов.

## Наблюдаемость

Минимальные метрики:

- RPS ingest service;
- процент ошибок ingest service;
- количество rate-limit отказов ingest service;
- latency запросов ingest service к Redis;
- latency публикации в Kafka;
- Kafka consumer lag;
- размер batch'а worker'а;
- частота flush'ей worker'а;
- latency batch insert в ClickHouse;
- latency запросов API service;
- latency запросов PostgreSQL;
- latency запросов ClickHouse;
- latency запросов Redis;
- количество invalid и dead-letter событий.

Логи должны быть структурированными и содержать request ID или correlation ID, где это применимо.

## Ключевые архитектурные правила

- Не писать события напрямую в ClickHouse из HTTP-запроса.
- Всегда использовать путь `ingest -> Kafka -> worker -> ClickHouse`.
- Просмотр frontend и аналитики должен быть доступен без авторизации.
- Отправка событий в ingest должна требовать API-ключ.
- Генерация API-ключа должна требовать секретную строку из env backend'а.
- В production разворачивать систему в Kubernetes.
- Весь внешний HTTP/HTTPS-трафик принимать через Nginx Ingress Controller.
- Nginx Ingress Controller должен маршрутизировать трафик на Kubernetes Services.
- Для балансировки трафика до pod'ов использовать Kubernetes Service.
- Frontend-статику отдавать через Nginx container.
- Писать в ClickHouse батчами.
- Использовать PostgreSQL только для операционных данных.
- Использовать ClickHouse для аналитики и event history.
- Использовать `sqlc` для PostgreSQL-запросов.
- Использовать Redis для rate limiting ingest-запросов и временных быстрых данных.
- Масштабировать сервисы независимо, а не весь проект целиком.
