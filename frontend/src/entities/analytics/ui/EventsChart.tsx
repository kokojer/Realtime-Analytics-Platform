import AnalyticsIcon from '@mui/icons-material/Analytics'
import { Skeleton, Typography } from '@mui/material'
import { LineChart } from '@mui/x-charts/LineChart'
import type { ChartPoint } from '@/shared/types'
import { AnalyticsPanel, ChartEmptyState, ChartTitle } from './Analytics.styles'

interface EventsChartProps {
  chart: ChartPoint[]
  loading?: boolean
}

export function EventsChart({ chart, loading = false }: EventsChartProps) {
  const hasChartData = chart.some((point) => point.accepted > 0 || point.error > 0)

  return (
    <AnalyticsPanel>
      <ChartTitle variant="h6">События во времени</ChartTitle>
      {loading ? (
        <Skeleton variant="rounded" height={320} />
      ) : !hasChartData ? (
        <ChartEmptyState>
          <AnalyticsIcon />
          <Typography variant="h6">Нет данных для графика</Typography>
          <Typography color="text.secondary">
            Измените период или фильтры, чтобы увидеть события.
          </Typography>
        </ChartEmptyState>
      ) : (
        <LineChart
          height={320}
          margin={{ left: 44, right: 24, top: 24, bottom: 48 }}
          xAxis={[{ scaleType: 'point', data: chart.map((point) => point.label) }]}
          series={[
            {
              data: chart.map((point) => point.accepted),
              label: 'Успешное событие',
              color: '#2563eb',
            },
            {
              data: chart.map((point) => point.error),
              label: 'Ошибка',
              color: '#dc2626',
            },
          ]}
          grid={{ vertical: false, horizontal: true }}
        />
      )}
    </AnalyticsPanel>
  )
}
