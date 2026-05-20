import { FormControl, Paper, Stack, styled } from '@mui/material'

export const FiltersPanel = styled(Paper)({
  padding: 18,
  marginBottom: 18,
  border: '1px solid #dce3ee',
  borderRadius: 8,
  boxShadow: 'none',
})

export const FiltersStack = styled(Stack)(({ theme }) => ({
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
