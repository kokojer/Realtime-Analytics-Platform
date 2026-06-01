export enum Period {
  OneHour = '1h',
  Day = '24h',
  Week = '7d',
}

export enum EventType {
  Accepted = 'accepted',
  Error = 'error',
}

export enum FilterOption {
  All = 'all',
}

export enum ApiKeyStatus {
  Active = 'active',
  Inactive = 'inactive',
}

export enum QueryKey {
  Analytics = 'analytics',
  ApiKeys = 'api-keys',
  LatestEvents = 'latest-events',
  AnalyticsLive = 'analytics-live',
}

export type JsonValue = string | number | boolean | null | JsonValue[] | { [key: string]: JsonValue }

export interface EventRecord {
  id: string
  time: string
  eventName: string
  source: string
  type: EventType
  payload: Record<string, JsonValue>
}

export interface ChartPoint {
  label: string
  bucketStart: string
  bucketEnd: string
  accepted: number
  error: number
}

export interface AnalyticsData {
  metrics: {
    totalEvents: number
    eventsPerMinute: number
    errors: number
  }
  chart: ChartPoint[]
  sources: string[]
  eventNamesBySource: Record<string, string[]>
}

export interface ApiKey {
  id: string
  name: string
  prefix: string
  createdAt: string
  status: ApiKeyStatus
}
