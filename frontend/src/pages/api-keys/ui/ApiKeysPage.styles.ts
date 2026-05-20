import { Paper, Stack, Typography, styled } from '@mui/material'

export const ApiKeysPanel = styled(Paper)({
  padding: 20,
  marginBottom: 18,
  border: '1px solid #dce3ee',
  borderRadius: 8,
  boxShadow: 'none',
  '& .MuiTableFooter-root .MuiTableCell-root': {
    borderBottom: 0,
  },
})

export const ApiKeysHeader = styled(Stack)({
  justifyContent: 'space-between',
  marginBottom: 16,
})

export const ApiKeysTitle = styled(Typography)({
  fontWeight: 800,
})
