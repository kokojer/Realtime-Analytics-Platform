import { ApiKeyStatus, EventType, Period, type AnalyticsData, type ApiKey, type EventRecord, type JsonValue } from '@/shared/types'
import type { QueryFunctionContext } from '@tanstack/react-query'

export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? ''

interface ErrorResponse {
  error?: {
    message?: string
  }
  detail?: string
  title?: string
}

interface ApiKeyDto {
  id: string
  name: string
  prefix: string
  created_at: string
  status: ApiKeyStatus
}

interface ApiKeysResponse {
  items: ApiKeyDto[]
  limit: number
  offset: number
  total: number
}

export interface ApiKeysPageResult {
  items: ApiKey[]
  limit: number
  offset: number
  total: number
}

interface SummaryDto {
  total_events: number
  events_per_minute: number
  errors: number
}

interface SeriesDto {
  points: Array<{
    bucket_start: string
    bucket_end: string
    accepted: number
    error: number
  }>
}

interface LatestEventsDto {
  items: Array<{
    id: string
    event_time: string
    event_source: string
    event_name: string
    event_type: EventType
    payload: Record<string, JsonValue>
  }>
  limit: number
  next_cursor?: string
  has_next: boolean
  total: number
}

export interface LiveSnapshotDto {
  server_time: string
  from: string
  to: string
  counters: Array<{
    bucket_start: string
    bucket_end: string
    total_delta?: number
    series: Array<{
      event_source: string
      event_name: string
      accepted: number
      error: number
    }>
  }>
  dimensions: DimensionsDto['sources']
  latest_events: LatestEventsDto['items']
}

interface LatestEventsParams {
  period: Period
  limit: number
  cursor?: string
  eventSource?: string
  eventName?: string
  eventType?: EventType
}

interface AnalyticsParams {
  period: Period
  eventSource?: string
  eventName?: string
  eventType?: EventType
}

export interface LatestEventsResult {
  items: EventRecord[]
  limit: number
  nextCursor: string
  hasNext: boolean
  total: number
}

interface DimensionsDto {
  sources: Array<{
    event_source: string
    event_names: string[]
  }>
}

const periodDurationMs: Record<Period, number> = {
  [Period.OneHour]: 60 * 60_000,
  [Period.Day]: 24 * 60 * 60_000,
  [Period.Week]: 7 * 24 * 60 * 60_000,
}

const request = async <T>(path: string, init?: RequestInit): Promise<T> => {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...init?.headers,
    },
  })

  if (!response.ok) {
    let error: ErrorResponse | null = null
    try {
      error = (await response.json()) as ErrorResponse
    } catch {
      // Response body may be empty or non-JSON.
    }

    console.log(error)

    throw new Error(error?.error?.message ?? error?.detail ?? error?.title ?? 'API request failed')
  }

  if (response.status === 204) {
    return undefined as T
  }

  return response.json() as Promise<T>
}

const toApiKey = (apiKey: ApiKeyDto): ApiKey => ({
  id: apiKey.id,
  name: apiKey.name,
  prefix: apiKey.prefix,
  createdAt: apiKey.created_at,
  status: apiKey.status,
})

const toEventRecord = (event: LatestEventsDto['items'][number]): EventRecord => ({
  id: event.id,
  time: event.event_time,
  eventName: event.event_name,
  source: event.event_source,
  type: event.event_type,
  payload: event.payload,
})

const buildAnalyticsParams = (period: Period) => {
  const to = new Date()
  const from = new Date(to.getTime() - periodDurationMs[period])

  return new URLSearchParams({
    period,
    from: from.toISOString(),
    to: to.toISOString(),
  })
}

const applyAnalyticsFilters = (
  params: URLSearchParams,
  { eventSource, eventName, eventType }: Omit<AnalyticsParams, 'period'>,
) => {
  if (eventSource) {
    params.set('event_source', eventSource)
  }
  if (eventName) {
    params.set('event_name', eventName)
  }
  if (eventType) {
    params.set('event_type', eventType)
  }
}

const formatPointLabel = (value: string, period: Period) => {
  const date = new Date(value)
  const options: Intl.DateTimeFormatOptions =
    period === Period.Week
      ? { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' }
      : { hour: '2-digit', minute: '2-digit' }

  return new Intl.DateTimeFormat('ru-RU', options).format(date)
}

export const toLiveEventRecord = toEventRecord

export async function* streamLiveSnapshots({
  signal,
}: QueryFunctionContext): AsyncIterable<LiveSnapshotDto> {
  const eventSource = new EventSource(`${API_BASE_URL}/api/analytics/live`)
  const queue: LiveSnapshotDto[] = []
  let streamError: Error | null = null
  let wake: (() => void) | null = null

  const wakeReader = () => {
    wake?.()
    wake = null
  }

  const enqueueSnapshot = (event: MessageEvent<string>) => {
    try {
      queue.push(JSON.parse(event.data) as LiveSnapshotDto)
      wakeReader()
    } catch (error) {
      streamError = error instanceof Error ? error : new Error('Live analytics event parsing failed')
      eventSource.close()
      wakeReader()
    }
  }

  eventSource.addEventListener('analytics_live', (event) => enqueueSnapshot(event as MessageEvent<string>))
  eventSource.addEventListener('message', (event) => enqueueSnapshot(event as MessageEvent<string>))

  eventSource.addEventListener('error', () => {
    streamError = new Error('Live analytics SSE connection failed')
    eventSource.close()
    wakeReader()
  })

  signal.addEventListener('abort', () => {
    eventSource.close()
    wakeReader()
  })

  try {
    while (!signal.aborted) {
      if (streamError) {
        throw streamError
      }

      if (queue.length > 0) {
        yield queue.shift() as LiveSnapshotDto
        continue
      }

      await new Promise<void>((resolve) => {
        wake = resolve
      })
    }
  } finally {
    eventSource.close()
  }
}

export const fetchApiKeys = async (limit: number, offset: number): Promise<ApiKeysPageResult> => {
  const params = new URLSearchParams({
    limit: String(limit),
    offset: String(offset),
  })
  const data = await request<ApiKeysResponse>(`/api/api-keys?${params}`)

  return {
    items: data.items.map(toApiKey),
    limit: data.limit,
    offset: data.offset,
    total: data.total,
  }
}

export const createApiKey = async (secret: string, name: string) => {
  const data = await request<{ api_key: ApiKeyDto; full_key: string }>('/api/api-keys', {
    method: 'POST',
    body: JSON.stringify({ name: name.trim(), secret }),
  })

  return {
    apiKey: toApiKey(data.api_key),
    fullKey: data.full_key,
  }
}

export const deleteApiKey = async (id: string, secret: string): Promise<void> => {
  await request<void>(`/api/api-keys/${id}`, {
    method: 'DELETE',
    body: JSON.stringify({ secret }),
  })
}

export const fetchLatestEvents = async ({
  period,
  limit,
  cursor,
  eventSource,
  eventName,
  eventType,
}: LatestEventsParams): Promise<LatestEventsResult> => {
  const params = buildAnalyticsParams(period)
  params.set('limit', String(limit))
  if (cursor) {
    params.set('cursor', cursor)
  }
  applyAnalyticsFilters(params, { eventSource, eventName, eventType })

  const data = await request<LatestEventsDto>(`/api/analytics/latest-events?${params}`)

  return {
    items: data.items.map(toEventRecord),
    limit: data.limit,
    nextCursor: data.next_cursor ?? '',
    hasNext: data.has_next,
    total: data.total,
  }
}

export const fetchAnalytics = async ({
  period,
  eventSource,
  eventName,
  eventType,
}: AnalyticsParams): Promise<AnalyticsData> => {
  const params = buildAnalyticsParams(period)
  applyAnalyticsFilters(params, { eventSource, eventName, eventType })
  const dimensionsParams = buildAnalyticsParams(period)

  const [summary, series, dimensions] = await Promise.all([
    request<SummaryDto>(`/api/analytics/summary?${params}`),
    request<SeriesDto>(`/api/analytics/events-series?${params}`),
    request<DimensionsDto>(`/api/analytics/dimensions?${dimensionsParams}`),
  ])
  const eventNamesBySource = Object.fromEntries(
    dimensions.sources.map((source) => [source.event_source, Array.from(new Set(source.event_names))]),
  )

  return {
    metrics: {
      totalEvents: summary.total_events,
      eventsPerMinute: Number(summary.events_per_minute.toFixed(1)),
      errors: summary.errors,
    },
    chart: series.points.map((point) => ({
      label: formatPointLabel(point.bucket_end, period),
      bucketStart: point.bucket_start,
      bucketEnd: point.bucket_end,
      accepted: point.accepted,
      error: point.error,
    })),
    sources: dimensions.sources.map((source) => source.event_source),
    eventNamesBySource,
  }
}
