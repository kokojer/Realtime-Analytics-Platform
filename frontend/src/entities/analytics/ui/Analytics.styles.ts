import { Box, Button, Paper, Typography, styled } from '@mui/material'

export const AnalyticsPanel = styled(Paper)({
  padding: 20,
  marginBottom: 18,
  border: '1px solid #dce3ee',
  borderRadius: 8,
  boxShadow: 'none',
  '& .MuiTableFooter-root .MuiTableCell-root': {
    borderBottom: 0,
  },
})

export const MetricsGridContainer = styled(Box)(({ theme }) => ({
  display: 'grid',
  gridTemplateColumns: 'repeat(3, minmax(0, 1fr))',
  gap: 16,
  marginBottom: 18,
  [theme.breakpoints.down('md')]: {
    gridTemplateColumns: '1fr',
  },
}))

export const MetricCardPanel = styled(Paper, {
  shouldForwardProp: (prop) => prop !== 'tone',
})<{ tone: 'default' | 'danger' }>(({ tone }) => ({
  minHeight: 116,
  padding: 20,
  border: `1px solid ${tone === 'danger' ? '#fecaca' : '#dce3ee'}`,
  borderRadius: 8,
  background: tone === 'danger' ? '#fff7f7' : undefined,
  boxShadow: 'none',
}))

export const EmptyState = styled(Box)({
  display: 'grid',
  minHeight: 280,
  placeItems: 'center',
  alignContent: 'center',
  gap: 8,
  color: '#64748b',
  border: '1px dashed #cbd5e1',
  borderRadius: 8,
  background: '#f8fafc',
  '& .MuiSvgIcon-root': {
    width: 44,
    height: 44,
  },
})

export const ChartEmptyState = styled(EmptyState)({
  minHeight: 320,
})

export const TableEmptyState = styled(EmptyState)({
  minHeight: 220,
})

export const PayloadButton = styled(Button)({
  maxWidth: 420,
  overflow: 'hidden',
  fontFamily: '"Roboto Mono", Consolas, monospace',
  justifyContent: 'flex-start',
  padding: 0,
  color: '#1f2937',
  fontSize: '0.8125rem',
  fontWeight: 400,
  letterSpacing: 0,
  textOverflow: 'ellipsis',
  textTransform: 'none',
  whiteSpace: 'nowrap',
})

export const PayloadViewer = styled('pre')({
  maxHeight: '62vh',
  margin: 0,
  padding: 16,
  overflow: 'auto',
  border: '1px solid #dce3ee',
  borderRadius: 8,
  color: '#111827',
  background: '#f8fafc',
  fontFamily: '"Roboto Mono", Consolas, monospace',
  fontSize: '0.875rem',
  lineHeight: 1.55,
  whiteSpace: 'pre-wrap',
})

export const PanelTitle = styled(Typography)({
  fontWeight: 800,
  marginBottom: 16,
})

export const PanelHeader = styled(Box)({
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'space-between',
  gap: 12,
  marginBottom: 16,
})

export const PanelHeaderTitle = styled(Typography)({
  fontWeight: 800,
})

export const ChartTitle = styled(Typography)({
  fontWeight: 800,
  marginBottom: 8,
})

export const MetricValue = styled(Typography)({
  fontWeight: 800,
})
