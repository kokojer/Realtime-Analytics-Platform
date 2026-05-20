import { ApiKeyStatus, EventType, Period, type AnalyticsData, type ApiKey, type EventRecord } from '@/shared/types'

const sourceNames = ['web', 'mobile', 'billing', 'test']
const eventNames = ['page_view', 'add_to_cart', 'checkout', 'payment_failed', 'signup']
const eventTypes: EventType[] = [EventType.Accepted, EventType.Error]

const buildLargePayload = (index: number) => ({
  user_id: `user_${1000 + index}`,
  session_id: `sess_${2200 + index}`,
  cart: {
    id: `cart_${5000 + index}`,
    currency: 'RUB',
    total: 125_900 + index * 150,
    items: Array.from({ length: 8 }, (_, itemIndex) => ({
      sku: `SKU-${index}-${itemIndex}`,
      name: `Тестовый товар ${itemIndex + 1}`,
      quantity: itemIndex + 1,
      price: 1990 + itemIndex * 350,
      attributes: {
        category: itemIndex % 2 === 0 ? 'electronics' : 'accessories',
        campaign: `spring-${2026}`,
        tags: ['mock', 'large-payload', itemIndex % 2 === 0 ? 'priority' : 'regular'],
      },
    })),
  },
  delivery: {
    city: 'Москва',
    method: 'courier',
    estimated_days: 2,
    address: {
      street: 'Тестовая улица',
      house: `${10 + index}`,
      entrance: index % 4,
      comment: 'Длинный комментарий для проверки отображения большого JSON в таблице событий.',
    },
  },
  debug: {
    trace_id: crypto.randomUUID(),
    feature_flags: {
      new_checkout: true,
      antifraud_v2: index % 2 === 0,
      recommendations: true,
    },
    timings_ms: {
      validation: 12 + index,
      enrichment: 24 + index,
      publish: 8 + index,
    },
  },
})

const periodSettings: Record<Period, { points: number; stepMinutes: number; volume: number }> = {
  [Period.OneHour]: { points: 12, stepMinutes: 5, volume: 46 },
  [Period.Day]: { points: 24, stepMinutes: 60, volume: 820 },
  [Period.Week]: { points: 14, stepMinutes: 720, volume: 5200 },
}

const keyNameSamples = [
  'Production ingest',
  'Web checkout',
  'Mobile app',
  'Billing service',
  'Partner export',
  'Test sandbox',
  'Analytics QA',
  'Integration demo',
  'CRM events',
  'Support portal',
]

const initialKeys: ApiKey[] = Array.from({ length: 55 }, (_, index) => {
  const createdAt = new Date(Date.UTC(2026, 4, 19, 9, 30, 0) - index * 8 * 60 * 60_000)
  const suffix = (index + 1).toString(36).toUpperCase().padStart(2, '0')

  return {
    id: `key_${index + 1}`,
    name: `${keyNameSamples[index % keyNameSamples.length]} ${index + 1}`,
    prefix: `rap_live_${suffix}${(index * 17).toString(36).toUpperCase().padStart(2, '0')}`,
    createdAt: createdAt.toISOString(),
    status: ApiKeyStatus.Active,
  }
})

const pad = (value: number) => String(value).padStart(2, '0')

const formatPointLabel = (date: Date, period: Period) => {
  if (period === Period.Week) {
    return `${pad(date.getDate())}.${pad(date.getMonth() + 1)} ${pad(date.getHours())}:00`
  }

  return `${pad(date.getHours())}:${pad(date.getMinutes())}`
}

const buildEvents = (period: Period): EventRecord[] => {
  const total = period === Period.OneHour ? 36 : period === Period.Day ? 84 : 126
  const stepMinutes = period === Period.OneHour ? 2 : period === Period.Day ? 17 : 90
  const now = new Date('2026-05-19T12:00:00.000Z')

  return Array.from({ length: total }, (_, index) => {
    const eventName = eventNames[index % eventNames.length]
    const source = sourceNames[(index + 1) % sourceNames.length]
    const type = eventTypes[index % 9 === 0 || eventName === 'payment_failed' ? 1 : 0]
    const time = new Date(now.getTime() - index * stepMinutes * 60_000).toISOString()

    const payload =
      index % 11 === 0
        ? buildLargePayload(index)
        : {
            user_id: `user_${1000 + index}`,
            session_id: `sess_${2200 + index}`,
            value: eventName === 'checkout' ? 1290 + index * 7 : index % 5,
            retry: type === EventType.Error && index % 2 === 0,
          }

    return {
      id: `evt_${period}_${index}`,
      time,
      eventName,
      source,
      type,
      payload,
    }
  })
}

export const fetchAnalytics = async (period: Period): Promise<AnalyticsData> => {
  const settings = periodSettings[period]
  const now = new Date('2026-05-19T12:00:00.000Z')
  const events = buildEvents(period)

  const chart = Array.from({ length: settings.points }, (_, index) => {
    const reverseIndex = settings.points - index - 1
    const date = new Date(now.getTime() - reverseIndex * settings.stepMinutes * 60_000)
    const wave = Math.round(Math.sin(index / 1.8) * settings.volume * 0.12)
    const accepted = Math.max(8, Math.round(settings.volume / settings.points + wave + index * 3))
    const error = Math.max(1, Math.round(accepted * (index % 4 === 0 ? 0.13 : 0.05)))

    return {
      label: formatPointLabel(date, period),
      accepted,
      error,
    }
  })

  const totalEvents = chart.reduce((sum, point) => sum + point.accepted + point.error, 0)
  const errors = chart.reduce((sum, point) => sum + point.error, 0)
  const periodMinutes = period === Period.OneHour ? 60 : period === Period.Day ? 1440 : 10_080

  return {
    metrics: {
      totalEvents,
      eventsPerMinute: Number((totalEvents / periodMinutes).toFixed(1)),
      errors,
    },
    chart,
    events,
    sources: sourceNames,
    eventNames,
  }
}

export const fetchApiKeys = async (): Promise<ApiKey[]> => initialKeys

export const createMockApiKey = async (secret: string, name: string) => {
  if (secret.trim().length < 8) {
    throw new Error('Секретная строка должна быть не короче 8 символов')
  }

  const suffix = Math.random().toString(36).slice(2, 18).toUpperCase()
  const prefix = `rap_live_${suffix.slice(0, 4)}`
  const fullKey = `${prefix}_${crypto.randomUUID().replaceAll('-', '')}`

  return {
    apiKey: {
      id: `key_${Date.now()}`,
      name: name.trim() || 'Новый ключ',
      prefix,
      createdAt: new Date().toISOString(),
      status: ApiKeyStatus.Active,
    },
    fullKey,
  }
}
