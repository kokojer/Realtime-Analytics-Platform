import { InputLabel, MenuItem, Select } from '@mui/material'
import { periodLabels } from '@/shared/config/labels'
import { EventType, FilterOption, type Period } from '@/shared/types'
import { FiltersPanel, FiltersStack, MediumFilterControl, WideFilterControl } from './AnalyticsFilters.styles'

interface AnalyticsFiltersProps {
  period: Period
  source: string
  eventName: string
  type: FilterOption.All | EventType
  sources: string[]
  eventNames: string[]
  onPeriodChange: (period: Period) => void
  onSourceChange: (source: string) => void
  onEventNameChange: (eventName: string) => void
  onTypeChange: (type: FilterOption.All | EventType) => void
}

export function AnalyticsFilters({
  period,
  source,
  eventName,
  type,
  sources,
  eventNames,
  onPeriodChange,
  onSourceChange,
  onEventNameChange,
  onTypeChange,
}: AnalyticsFiltersProps) {
  return (
    <FiltersPanel>
      <FiltersStack direction={{ xs: 'column', md: 'row' }} spacing={2}>
        <MediumFilterControl size="small">
          <InputLabel>Период</InputLabel>
          <Select label="Период" value={period} onChange={(event) => onPeriodChange(event.target.value as Period)}>
            {Object.entries(periodLabels).map(([value, label]) => (
              <MenuItem key={value} value={value}>
                {label}
              </MenuItem>
            ))}
          </Select>
        </MediumFilterControl>
        <MediumFilterControl size="small">
          <InputLabel>Источник</InputLabel>
          <Select label="Источник" value={source} onChange={(event) => onSourceChange(event.target.value)}>
            <MenuItem value={FilterOption.All}>Все</MenuItem>
            {sources.map((sourceName) => (
              <MenuItem key={sourceName} value={sourceName}>
                {sourceName}
              </MenuItem>
            ))}
          </Select>
        </MediumFilterControl>
        <WideFilterControl size="small">
          <InputLabel>Событие</InputLabel>
          <Select label="Событие" value={eventName} onChange={(event) => onEventNameChange(event.target.value)}>
            <MenuItem value={FilterOption.All}>Все</MenuItem>
            {eventNames.map((name) => (
              <MenuItem key={name} value={name}>
                {name}
              </MenuItem>
            ))}
          </Select>
        </WideFilterControl>
        <MediumFilterControl size="small">
          <InputLabel>Тип</InputLabel>
          <Select
            label="Тип"
            value={type}
            onChange={(event) => onTypeChange(event.target.value as FilterOption.All | EventType)}
          >
            <MenuItem value={FilterOption.All}>Все</MenuItem>
            <MenuItem value={EventType.Accepted}>Успешное событие</MenuItem>
            <MenuItem value={EventType.Error}>Ошибка</MenuItem>
          </Select>
        </MediumFilterControl>
      </FiltersStack>
    </FiltersPanel>
  )
}
