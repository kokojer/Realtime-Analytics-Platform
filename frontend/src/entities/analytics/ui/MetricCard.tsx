import { Typography } from '@mui/material'
import { MetricCardPanel, MetricValue } from './Analytics.styles'

interface MetricCardProps {
  label: string
  value: string
  tone?: 'default' | 'danger'
}

export function MetricCard({ label, value, tone = 'default' }: MetricCardProps) {
  return (
    <MetricCardPanel tone={tone}>
      <Typography variant="body2" color="text.secondary">
        {label}
      </Typography>
      <MetricValue variant="h4">{value}</MetricValue>
    </MetricCardPanel>
  )
}
