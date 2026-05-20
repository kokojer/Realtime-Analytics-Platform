import { Box, styled } from '@mui/material'

export const ApiKeysEmptyState = styled(Box)({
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

export const MaskedPrefix = styled('span')({
  fontFamily: '"Segoe UI Variable", "Segoe UI", Arial, sans-serif',
  letterSpacing: 0,
  whiteSpace: 'nowrap',
})
