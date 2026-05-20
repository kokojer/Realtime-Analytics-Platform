import { AppBar, Box, Divider, Drawer, List, ListItemButton, Stack, Typography, styled } from '@mui/material'

export const DRAWER_WIDTH = 248

export const StyledDrawer = styled(Drawer)({
  width: DRAWER_WIDTH,
  flexShrink: 0,
  '& .MuiDrawer-paper': {
    width: DRAWER_WIDTH,
    boxSizing: 'border-box',
    borderRight: '1px solid #d7dee8',
    backgroundColor: '#0f172a',
    color: '#e5edf7',
  },
})

export const AppShellRoot = styled(Box)({
  display: 'flex',
  minHeight: '100vh',
  background: '#f3f6fb',
})

export const BrandStack = styled(Stack)({
  alignItems: 'center',
  justifyContent: 'center',
  minHeight: 72,
  padding: '0 18px',
})

export const BrandMark = styled(Box)({
  display: 'grid',
  width: 38,
  height: 38,
  placeItems: 'center',
  borderRadius: 8,
  color: '#ffffff',
  background: '#2563eb',
})

export const BrandTitle = styled(Typography)({
  fontWeight: 800,
})

export const NavigationDivider = styled(Divider)({
  borderColor: 'rgba(255,255,255,0.1)',
})

export const NavigationList = styled(List)({
  padding: '16px 12px',
})

export const NavigationItem = styled(ListItemButton)({
  marginBottom: 6,
  borderRadius: 8,
  color: '#b8c6dc',
  '& .MuiListItemIcon-root': {
    color: '#b8c6dc',
  },
  '&.Mui-selected': {
    background: 'rgba(37, 99, 235, 0.2)',
    color: '#ffffff',
  },
  '&.Mui-selected .MuiListItemIcon-root': {
    color: '#ffffff',
  },
})

export const MainContent = styled('main')({
  flex: 1,
  minWidth: 0,
})

export const TopBar = styled(AppBar)({
  borderBottom: '1px solid #dce3ee',
  '& .MuiToolbar-root': {
    minHeight: 72,
    paddingLeft: 32,
  },
  '@media (max-width: 900px)': {
    '& .MuiToolbar-root': {
      paddingLeft: 18,
    },
  },
})

export const HeaderTitle = styled(Typography)({
  fontWeight: 800,
})
