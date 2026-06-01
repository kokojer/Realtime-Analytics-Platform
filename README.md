# Realtime Analytics Platform

Realtime Analytics Platform - платформа для приема событий от сторонних систем и отображения аналитики в web-интерфейсе.

## Статус проекта

Проект находится на стадии активной разработки. Сейчас это не готовый production-продукт, а постепенно собираемая система, в которой последовательно проектируются и реализуются frontend, backend, инфраструктура, хранение аналитики и наблюдаемость.

Проект используется как учебно-практическая работа для постепенной сборки системы с frontend, backend, PostgreSQL, ClickHouse, Kafka, Kubernetes и наблюдаемостью.

Разработка ведется полностью при помощи ChatGPT и Codex. Автор проекта выступает как архитектор: проектирует систему, принимает технические решения, направляет реализацию и контролирует итоговую сборку.

## Цель проекта

Главная цель проекта - на практике потрогать архитектуру аналитической платформы, которая умеет принимать поток событий, обрабатывать его асинхронно и показывать данные пользователю.

Через этот проект хочется отдельно поработать с:

- высокой нагрузкой и потоком событий;
- Go на backend;
- Kubernetes как production-средой развертывания;
- Grafana для визуализации метрик;
- Prometheus для сбора метрик;
- ClickHouse как аналитическим хранилищем;
- Kafka как очередью и буфером между приемом и обработкой событий;
- развертыванием проекта на хостинге, чтобы система была доступна из интернета.

## Общая идея

Realtime Analytics Platform должна принимать события от внешних систем, сохранять их в аналитическое хранилище и показывать пользователю понятную картину происходящего в web-интерфейсе.

Внешняя система отправляет события в `ingest service`. Он проверяет API-ключ, валидирует базовые данные и передает события дальше в обработку. Отдельные worker'ы читают поток событий, нормализуют данные, собирают записи в батчи и пишут их в ClickHouse.

Frontend показывает аналитику по событиям: метрики, графики, таблицы последних событий, фильтры по источникам, названиям событий и периоду времени. Идея интерфейса - не админка инфраструктуры, а рабочий аналитический экран, где можно смотреть, что происходит с входящими событиями почти в реальном времени.

Realtime-часть должна обновлять данные без ручного перезагрузки страницы. Планируемая модель - live-обновления примерно раз в секунду поверх обычных аналитических запросов, чтобы пользователь видел свежие события и изменение графиков сразу после поступления данных.

## Схема взаимодействия

```mermaid
flowchart LR
    subgraph Clients[Внешний контур]
        direction TB
        EXT["Сторонние системы<br>event producers"]
        USER["Пользователь"]
        BROWSER["Browser<br>React app"]
    end

    subgraph K8S[Kubernetes cluster]
        direction LR
        subgraph IngressLayer[Ingress layer]
            ING["Nginx Ingress Controller<br>HTTP/HTTPS routing"]
        end

        subgraph Services[Kubernetes Services]
            direction TB
            KSI["Service: ingest"]
            KSF["Service: frontend"]
            KSA["Service: api"]
        end

        subgraph FrontendLayer[Frontend layer]
            direction TB
            F1["Nginx pod<br>React static #1"]
            F2["Nginx pod<br>React static #2"]
        end

        subgraph ApiLayer[Analytics API layer]
            direction TB
            A1["Go API pod #1"]
            A2["Go API pod #2"]
            ABUS(("API data"))
        end

        subgraph IngestLayer[Ingest layer]
            direction TB
            I1["Go Ingest API pod #1"]
            I2["Go Ingest API pod #2"]
            I3["Go Ingest API pod #3"]
            IBUS(("events"))
        end

        subgraph WorkerLayer[Processing layer]
            direction TB
            WBUS(("consume"))
            W1["Go Worker #1"]
            W2["Go Worker #2"]
            W3["Go Worker #3"]
            WBATCH(("batch"))
            WLIVE(("live"))
        end
    end

    subgraph Data[Data layer]
        direction LR
        subgraph Streaming[Event streaming]
            K["Kafka<br>events.raw"]
        end

        subgraph AnalyticsStorage[Analytics storage]
            CH["ClickHouse<br>analytics storage"]
        end

        subgraph OperationalStorage[Operational storage]
            PG["PostgreSQL<br>operational data"]
        end

        subgraph RealtimeCache[Realtime cache]
            R["Redis<br>live analytics cache"]
        end
    end

    EXT -->|"POST /events, /events/batch"| ING
    USER -->|"opens web UI"| ING

    ING -->|"events ingest"| KSI
    ING -->|"static frontend"| KSF
    ING -->|"analytics API"| KSA

    KSF --> F1
    KSF --> F2
    F1 -->|"static assets"| BROWSER
    F2 -->|"static assets"| BROWSER
    BROWSER -->|"HTTP API / SSE"| ING

    KSI --> I1
    KSI --> I2
    KSI --> I3
    I1 --> IBUS
    I2 --> IBUS
    I3 --> IBUS
    IBUS -->|"publish raw events"| K

    K -->|"consume"| WBUS
    WBUS --> W1
    WBUS --> W2
    WBUS --> W3
    W1 --> WBATCH
    W2 --> WBATCH
    W3 --> WBATCH
    W1 --> WLIVE
    W2 --> WLIVE
    W3 --> WLIVE
    WBATCH -->|"write batches"| CH
    WLIVE -->|"write live counters"| R

    KSA --> A1
    KSA --> A2
    A1 --> ABUS
    A2 --> ABUS
    ABUS -->|"read API keys"| PG
    ABUS -->|"read analytics"| CH
    ABUS -->|"read live updates"| R

    classDef client fill:#f8fafc,stroke:#64748b,color:#0f172a
    classDef edge fill:#ecfeff,stroke:#0891b2,color:#164e63
    classDef service fill:#eef2ff,stroke:#4f46e5,color:#312e81
    classDef app fill:#f0fdf4,stroke:#16a34a,color:#14532d
    classDef data fill:#fff7ed,stroke:#ea580c,color:#7c2d12
    classDef bus fill:#ffffff,stroke:#94a3b8,color:#334155

    class EXT,USER,BROWSER client
    class ING edge
    class KSI,KSF,KSA service
    class F1,F2,A1,A2,I1,I2,I3,W1,W2,W3 app
    class K,CH,PG,R data
    class ABUS,IBUS,WBUS,WBATCH,WLIVE bus
```

## Основные компоненты

- `frontend` - web-интерфейс аналитической платформы на React и TypeScript.
- `api service` - Go-сервис для frontend: API-ключи, настройки, чтение аналитики и данных для дашбордов.
- `ingest service` - Go-сервис для приема событий от внешних систем.
- `worker service` - Go-сервис для обработки событий из Kafka и записи батчей в ClickHouse.
- `Kafka` - очередь и буфер между приемом событий и обработкой.
- `ClickHouse` - хранилище аналитических событий.
- `PostgreSQL` - операционные данные платформы: API-ключи и настройки.
- `Prometheus` и `Grafana` - наблюдаемость, метрики и дашборды.
- `Kubernetes` - целевая production-среда развертывания.

## Документация

- [AGENTS.md](AGENTS.md) - служебные правила для AI-агентов, которые работают с репозиторием.
- [docs/architecture.md](docs/architecture.md) - архитектура системы и ключевые технические решения.
- [docs/plans.md](docs/plans.md) - общий план разработки проекта, который постепенно дополняется по мере проектирования и реализации.
- [docs/api.md](docs/api.md) - описание HTTP API.
- [docs/events.md](docs/events.md) - формат событий.
