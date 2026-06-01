import { Skeleton, Typography } from '@mui/material'
import { MetricCardPanel, MetricValue } from './Analytics.styles'

interface MetricCardProps {
  label: string
  value: string
  tone?: 'default' | 'danger'
  loading?: boolean
}

export function MetricCard({ label, value, tone = 'default', loading = false }: MetricCardProps) {
  return (
    <MetricCardPanel tone={tone}>
      <Typography variant="body2" color="text.secondary">
        {label}
      </Typography>
      {loading ? <Skeleton width="60%" height={46} /> : <MetricValue variant="h4">{value}</MetricValue>}
    </MetricCardPanel>
  )
}
