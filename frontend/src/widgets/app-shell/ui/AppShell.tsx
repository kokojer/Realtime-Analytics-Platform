import type { ReactNode } from 'react'
import type { SvgIconComponent } from '@mui/icons-material'
import TimelineIcon from '@mui/icons-material/Timeline'
import { Box, ListItemIcon, ListItemText, Toolbar, Typography } from '@mui/material'
import { AppSection } from '../model/appSection'
import {
  AppShellRoot,
  BrandMark,
  BrandStack,
  BrandTitle,
  HeaderTitle,
  MainContent,
  NavigationItem,
  NavigationDivider,
  NavigationList,
  StyledDrawer,
  TopBar,
} from './AppShell.styles'

export interface AppSectionConfig {
  id: AppSection
  label: string
  path: string
  title: string
  icon: SvgIconComponent
  render: () => ReactNode
  subtitle?: string
}

interface AppShellProps {
  activeSection: AppSectionConfig
  children: ReactNode
  sections: AppSectionConfig[]
  onSectionChange: (section: AppSectionConfig) => void
}

export function AppShell({ activeSection, children, sections, onSectionChange }: AppShellProps) {
  return (
    <AppShellRoot>
      <StyledDrawer variant="permanent">
        <BrandStack direction="row" spacing={1.5}>
          <BrandMark>
            <TimelineIcon fontSize="small" />
          </BrandMark>
          <BrandTitle variant="subtitle1">Realtime Analytics</BrandTitle>
        </BrandStack>
        <NavigationDivider />
        <NavigationList>
          {sections.map((item) => {
            const Icon = item.icon

            return (
              <NavigationItem
                key={item.id}
                selected={activeSection.id === item.id}
                onClick={() => onSectionChange(item)}
              >
                <ListItemIcon>
                  <Icon />
                </ListItemIcon>
                <ListItemText primary={item.label} />
              </NavigationItem>
            )
          })}
        </NavigationList>
      </StyledDrawer>

      <MainContent>
        <TopBar position="sticky" color="inherit" elevation={0}>
          <Toolbar>
            <Box>
              <HeaderTitle variant="h5">{activeSection.title}</HeaderTitle>
              {activeSection.subtitle ? (
                <Typography variant="body2" color="text.secondary">
                  {activeSection.subtitle}
                </Typography>
              ) : null}
            </Box>
          </Toolbar>
        </TopBar>
        {children}
      </MainContent>
    </AppShellRoot>
  )
}
