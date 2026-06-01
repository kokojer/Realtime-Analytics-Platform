import AnalyticsIcon from '@mui/icons-material/Analytics'
import KeyIcon from '@mui/icons-material/Key'
import type { SvgIconComponent } from '@mui/icons-material'
import { ApiKeysPage } from '@/pages/api-keys'
import { AnalyticsPage } from '@/pages/analytics'
import { AppSection, type AppSectionConfig } from '@/widgets/app-shell'

export const appSections: AppSectionConfig[] = [
  {
    id: AppSection.Analytics,
    path: '/analytics',
    label: 'Аналитика',
    title: 'Аналитика событий',
    icon: AnalyticsIcon as SvgIconComponent,
    render: () => <AnalyticsPage />,
  },
  {
    id: AppSection.Keys,
    path: '/api-keys',
    label: 'API-ключи',
    title: 'API-ключи',
    subtitle: 'Основной сценарий выпуска и удаления ключей',
    icon: KeyIcon as SvgIconComponent,
    render: () => <ApiKeysPage />,
  },
]
