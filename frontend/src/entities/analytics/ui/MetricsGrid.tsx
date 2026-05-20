import { MetricsGridContainer } from './Analytics.styles'
import { MetricCard } from './MetricCard'

interface MetricsGridProps {
  totalEvents: number
  eventsPerMinute: number
  errors: number
}

export function MetricsGrid({ totalEvents, eventsPerMinute, errors }: MetricsGridProps) {
  return (
    <MetricsGridContainer>
      <MetricCard label="Всего событий" value={totalEvents.toLocaleString('ru-RU')} />
      <MetricCard label="Событий в минуту" value={eventsPerMinute.toLocaleString('ru-RU')} />
      <MetricCard label="Сообщения об ошибках" value={errors.toLocaleString('ru-RU')} tone="danger" />
    </MetricsGridContainer>
  )
}
