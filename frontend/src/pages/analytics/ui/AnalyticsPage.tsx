import { useMemo, useState } from 'react'
import { Box, CircularProgress } from '@mui/material'
import { useQuery } from '@tanstack/react-query'
import { EventsChart, EventsTable, MetricsGrid } from '@/entities/analytics'
import { AnalyticsFilters } from '@/features/analytics-filters'
import { fetchAnalytics } from '@/shared/api/mockApi'
import { EventType, FilterOption, Period, QueryKey } from '@/shared/types'
import { LoadingState } from './AnalyticsPage.styles'

const DEFAULT_EVENT_ROWS_PER_PAGE = 5

const periodMinutes: Record<Period, number> = {
  [Period.OneHour]: 60,
  [Period.Day]: 1440,
  [Period.Week]: 10080,
}

export function AnalyticsPage() {
  const [period, setPeriod] = useState<Period>(Period.Day)
  const [sourceFilter, setSourceFilter] = useState<string>(FilterOption.All)
  const [eventFilter, setEventFilter] = useState<string>(FilterOption.All)
  const [typeFilter, setTypeFilter] = useState<FilterOption.All | EventType>(FilterOption.All)
  const [eventPage, setEventPage] = useState(0)
  const [eventRowsPerPage, setEventRowsPerPage] = useState(DEFAULT_EVENT_ROWS_PER_PAGE)

  const analyticsQuery = useQuery({
    queryKey: [QueryKey.Analytics, period],
    queryFn: () => fetchAnalytics(period),
  })

  const analytics = analyticsQuery.data

  const resetEventPage = () => setEventPage(0)

  const filteredEvents = useMemo(() => {
    if (!analytics) {
      return []
    }

    return analytics.events.filter((event) => {
      const sourceMatches = sourceFilter === FilterOption.All || event.source === sourceFilter
      const eventMatches = eventFilter === FilterOption.All || event.eventName === eventFilter
      const typeMatches = typeFilter === FilterOption.All || event.type === typeFilter

      return sourceMatches && eventMatches && typeMatches
    })
  }, [analytics, eventFilter, sourceFilter, typeFilter])

  const filteredMetrics = useMemo(() => {
    const errors = filteredEvents.filter((event) => event.type === EventType.Error).length

    return {
      totalEvents: filteredEvents.length,
      eventsPerMinute: Number((filteredEvents.length / periodMinutes[period]).toFixed(1)),
      errors,
    }
  }, [filteredEvents, period])

  const filteredChart = useMemo(() => {
    if (!analytics) {
      return []
    }

    const ratio = analytics.events.length === 0 ? 0 : filteredEvents.length / analytics.events.length

    return analytics.chart.map((point) => ({
      label: point.label,
      accepted: typeFilter === EventType.Error ? 0 : Math.round(point.accepted * ratio),
      error: typeFilter === EventType.Accepted ? 0 : Math.round(point.error * ratio),
    }))
  }, [analytics, filteredEvents.length, typeFilter])

  if (analyticsQuery.isLoading || !analytics) {
    return (
      <Box className="page">
        <LoadingState>
          <CircularProgress />
        </LoadingState>
      </Box>
    )
  }

  return (
    <Box className="page">
      <AnalyticsFilters
        period={period}
        source={sourceFilter}
        eventName={eventFilter}
        type={typeFilter}
        sources={analytics.sources}
        eventNames={analytics.eventNames}
        onPeriodChange={(nextPeriod) => {
          setPeriod(nextPeriod)
          resetEventPage()
        }}
        onSourceChange={(source) => {
          setSourceFilter(source)
          resetEventPage()
        }}
        onEventNameChange={(eventName) => {
          setEventFilter(eventName)
          resetEventPage()
        }}
        onTypeChange={(type) => {
          setTypeFilter(type)
          resetEventPage()
        }}
      />
      <MetricsGrid {...filteredMetrics} />
      <EventsChart chart={filteredChart} hasEvents={filteredEvents.length > 0} />
      <EventsTable
        events={filteredEvents}
        page={eventPage}
        rowsPerPage={eventRowsPerPage}
        onPageChange={setEventPage}
        onRowsPerPageChange={(rowsPerPage) => {
          setEventRowsPerPage(rowsPerPage)
          resetEventPage()
        }}
      />
    </Box>
  )
}
