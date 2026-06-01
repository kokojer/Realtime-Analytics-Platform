import { MetricsGridContainer } from './Analytics.styles'
import { MetricCard } from './MetricCard'

interface MetricsGridProps {
  totalEvents: number
  eventsPerMinute: number
  errors: number
  loading?: boolean
}

export function MetricsGrid({ totalEvents, eventsPerMinute, errors, loading = false }: MetricsGridProps) {
  return (
    <MetricsGridContainer>
      <MetricCard label="Всего событий" value={totalEvents.toLocaleString('ru-RU')} loading={loading} />
      <MetricCard label="Событий в минуту" value={eventsPerMinute.toLocaleString('ru-RU')} loading={loading} />
      <MetricCard label="Сообщения об ошибках" value={errors.toLocaleString('ru-RU')} tone="danger" loading={loading} />
    </MetricsGridContainer>
  )
}
