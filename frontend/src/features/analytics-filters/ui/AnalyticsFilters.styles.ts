import { Box, FormControl, Paper, Stack, styled } from '@mui/material'

export const FiltersPanel = styled(Paper)({
  padding: 18,
  marginBottom: 18,
  border: '1px solid #dce3ee',
  borderRadius: 8,
  boxShadow: 'none',
})

export const FiltersStack = styled(Stack)(({ theme }) => ({
  flexDirection: 'row',
  [theme.breakpoints.up('md')]: {
    alignItems: 'center',
  },
}))

export const MediumFilterControl = styled(FormControl)({
  minWidth: 160,
})

export const WideFilterControl = styled(FormControl)({
  minWidth: 180,
})

export const LiveBadge = styled(Box)(({ theme }) => ({
  display: 'inline-flex',
  alignItems: 'center',
  alignSelf: 'flex-start',
  gap: 8,
  minHeight: 32,
  padding: '0 10px',
  border: '1px solid #bbf7d0',
  borderRadius: 999,
  color: '#166534',
  background: '#f0fdf4',
  fontSize: '0.75rem',
  fontWeight: 800,
  letterSpacing: 0,
  lineHeight: 1,
  [theme.breakpoints.up('md')]: {
    marginLeft: 'auto',
  },
}))

export const LiveDot = styled('span')({
  width: 8,
  height: 8,
  borderRadius: '50%',
  background: '#16a34a',
  boxShadow: '0 0 0 0 rgba(22, 163, 74, 0.45)',
  animation: 'live-pulse 1.25s ease-out infinite',
  '@keyframes live-pulse': {
    '0%': {
      boxShadow: '0 0 0 0 rgba(22, 163, 74, 0.45)',
    },
    '70%': {
      boxShadow: '0 0 0 7px rgba(22, 163, 74, 0)',
    },
    '100%': {
      boxShadow: '0 0 0 0 rgba(22, 163, 74, 0)',
    },
  },
})
