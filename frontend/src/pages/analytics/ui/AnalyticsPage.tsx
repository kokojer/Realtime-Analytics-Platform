import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Box } from '@mui/material'
import { experimental_streamedQuery as streamedQuery, useQuery, useQueryClient } from '@tanstack/react-query'
import { EventsChart, EventsTable, MetricsGrid } from '@/entities/analytics'
import { AnalyticsFilters } from '@/features/analytics-filters'
import {
  fetchAnalytics,
  fetchLatestEvents,
  streamLiveSnapshots,
  toLiveEventRecord,
  type LatestEventsResult,
  type LiveSnapshotDto,
} from '@/shared/api/httpApi'
import { EventType, FilterOption, Period, QueryKey, type AnalyticsData, type EventRecord } from '@/shared/types'

const DEFAULT_EVENT_ROWS_PER_PAGE = 50
const REFETCH_INTERVAL_MS = 60_000
const PERIOD_MINUTES: Record<Period, number> = {
  [Period.OneHour]: 60,
  [Period.Day]: 1440,
  [Period.Week]: 10080,
}

export function AnalyticsPage() {
  const queryClient = useQueryClient()
  const [period, setPeriod] = useState<Period>(Period.Day)
  const [sourceFilter, setSourceFilter] = useState<string>(FilterOption.All)
  const [eventFilter, setEventFilter] = useState<string>(FilterOption.All)
  const [typeFilter, setTypeFilter] = useState<FilterOption.All | EventType>(FilterOption.All)
  const [eventPage, setEventPage] = useState(0)
  const [eventRowsPerPage, setEventRowsPerPage] = useState(DEFAULT_EVENT_ROWS_PER_PAGE)
  const [eventCursors, setEventCursors] = useState<string[]>([''])
  const [pausedNewEventsCount, setPausedNewEventsCount] = useState(0)
  const processedLiveSnapshots = useRef<number | null>(null)

  const analyticsQueryKey = useMemo(
    () => [QueryKey.Analytics, period, sourceFilter, eventFilter, typeFilter],
    [eventFilter, period, sourceFilter, typeFilter],
  )

  const analyticsQuery = useQuery({
    queryKey: analyticsQueryKey,
    queryFn: () =>
      fetchAnalytics({
        period,
        eventSource: sourceFilter === FilterOption.All ? undefined : sourceFilter,
        eventName: eventFilter === FilterOption.All ? undefined : eventFilter,
        eventType: typeFilter === FilterOption.All ? undefined : typeFilter,
    }),
    placeholderData: (previousData) => previousData,
    refetchInterval: REFETCH_INTERVAL_MS,
    refetchIntervalInBackground: true,
  })

  const analytics = analyticsQuery.data
  const isAnalyticsLoading = analyticsQuery.isFetching
  const metrics = analytics?.metrics ?? { totalEvents: 0, eventsPerMinute: 0, errors: 0 }
  const chart = analytics?.chart ?? []
  const sources = analytics?.sources ?? []
  const selectedSource = sourceFilter === FilterOption.All || sources.includes(sourceFilter) ? sourceFilter : FilterOption.All
  const eventCursor = eventCursors[eventPage] ?? ''
  const availableEventNames = useMemo(() => {
    if (!analytics || selectedSource === FilterOption.All) {
      return []
    }

    return analytics.eventNamesBySource[selectedSource] ?? []
  }, [analytics, selectedSource])
  const selectedEventName =
    selectedSource !== FilterOption.All && (eventFilter === FilterOption.All || availableEventNames.includes(eventFilter))
      ? eventFilter
      : FilterOption.All
  const latestEventsQueryKey = useMemo(
    () => [QueryKey.LatestEvents, period, selectedSource, selectedEventName, typeFilter, eventRowsPerPage, eventCursor],
    [eventCursor, eventRowsPerPage, period, selectedEventName, selectedSource, typeFilter],
  )

  const latestEventsQuery = useQuery({
    queryKey: latestEventsQueryKey,
    queryFn: () =>
      fetchLatestEvents({
        period,
        limit: eventRowsPerPage,
        cursor: eventCursor,
        eventSource: selectedSource === FilterOption.All ? undefined : selectedSource,
        eventName: selectedEventName === FilterOption.All ? undefined : selectedEventName,
        eventType: typeFilter === FilterOption.All ? undefined : typeFilter,
    }),
    placeholderData: (previousData) => previousData,
    refetchInterval: REFETCH_INTERVAL_MS,
    refetchIntervalInBackground: true,
  })

  const liveQuery = useQuery({
    queryKey: [QueryKey.AnalyticsLive],
    queryFn: streamedQuery({
      streamFn: streamLiveSnapshots,
    }),
    retry: false,
    refetchOnMount: 'always',
    refetchInterval: (query) => (query.state.status === 'error' ? REFETCH_INTERVAL_MS : false),
    refetchIntervalInBackground: true,
  })

  const resetEventPage = () => {
    setEventPage(0)
    setEventCursors([''])
    setPausedNewEventsCount(0)
  }

  const changeEventPage = (nextPage: number) => {
    if (nextPage > eventPage) {
      const nextCursor = latestEventsQuery.data?.nextCursor
      if (!nextCursor) {
        return
      }

      setEventCursors((cursors) => {
        const nextCursors = cursors.slice(0, nextPage + 1)
        nextCursors[nextPage] = nextCursor
        return nextCursors
      })
    }

    setEventPage(nextPage)
  }

  const eventMatchesFilters = useCallback((event: EventRecord) => {
    if (selectedSource !== FilterOption.All && event.source !== selectedSource) {
      return false
    }
    if (selectedEventName !== FilterOption.All && event.eventName !== selectedEventName) {
      return false
    }
    if (typeFilter !== FilterOption.All && event.type !== typeFilter) {
      return false
    }

    return true
  }, [selectedEventName, selectedSource, typeFilter])

  const liveCounterDelta = useCallback((snapshot: LiveSnapshotDto) => {
    let accepted = 0
    let error = 0

    for (const counter of snapshot.counters) {
      for (const point of counter.series) {
        if (selectedSource !== FilterOption.All && point.event_source !== selectedSource) {
          continue
        }
        if (selectedEventName !== FilterOption.All && point.event_name !== selectedEventName) {
          continue
        }

        if (typeFilter !== EventType.Error) {
          accepted += point.accepted
        }
        if (typeFilter !== EventType.Accepted) {
          error += point.error
        }
      }
    }

    return { accepted, error, total: accepted + error }
  }, [selectedEventName, selectedSource, typeFilter])

  const applyLiveSnapshotToAnalytics = useCallback((snapshot: LiveSnapshotDto) => {
    const delta = liveCounterDelta(snapshot)
    if (delta.total === 0 && snapshot.dimensions.length === 0) {
      return
    }

    queryClient.setQueryData<AnalyticsData>(analyticsQueryKey, (current) => {
      if (!current) {
        return current
      }

      const chart = current.chart.map((point) => ({ ...point }))
      for (const counter of snapshot.counters) {
        const bucketStartMs = new Date(counter.bucket_start).getTime()
        const rangePoint = chart.find(
          (point) => new Date(point.bucketStart).getTime() <= bucketStartMs && bucketStartMs < new Date(point.bucketEnd).getTime(),
        )
        const lastPoint = chart.at(-1)
        const targetPoint =
          rangePoint ?? (lastPoint && bucketStartMs >= new Date(lastPoint.bucketEnd).getTime() ? lastPoint : undefined)
        if (!targetPoint) {
          continue
        }
        if (new Date(targetPoint.bucketEnd).getTime() < new Date(counter.bucket_end).getTime()) {
          targetPoint.bucketEnd = counter.bucket_end
        }

        for (const seriesPoint of counter.series) {
          if (selectedSource !== FilterOption.All && seriesPoint.event_source !== selectedSource) {
            continue
          }
          if (selectedEventName !== FilterOption.All && seriesPoint.event_name !== selectedEventName) {
            continue
          }
          if (typeFilter !== EventType.Error) {
            targetPoint.accepted += seriesPoint.accepted
          }
          if (typeFilter !== EventType.Accepted) {
            targetPoint.error += seriesPoint.error
          }
        }
      }

      const eventNamesBySource = { ...current.eventNamesBySource }
      const sources = new Set(current.sources)
      for (const dimension of snapshot.dimensions) {
        sources.add(dimension.event_source)
        eventNamesBySource[dimension.event_source] = Array.from(
          new Set([...(eventNamesBySource[dimension.event_source] ?? []), ...dimension.event_names]),
        )
      }

      return {
        ...current,
        metrics: {
          totalEvents: current.metrics.totalEvents + delta.total,
          eventsPerMinute: Number(((current.metrics.totalEvents + delta.total) / PERIOD_MINUTES[period]).toFixed(1)),
          errors: current.metrics.errors + delta.error,
        },
        chart,
        sources: Array.from(sources),
        eventNamesBySource,
      }
    })
  }, [analyticsQueryKey, liveCounterDelta, period, queryClient, selectedEventName, selectedSource, typeFilter])

  const applyLiveSnapshotToLatestEvents = useCallback((snapshot: LiveSnapshotDto) => {
    const newEvents = snapshot.latest_events.map(toLiveEventRecord).filter(eventMatchesFilters)
    if (newEvents.length === 0) {
      return
    }

    if (eventPage !== 0) {
      setPausedNewEventsCount((count) => count + newEvents.length)
      return
    }

    queryClient.setQueryData<LatestEventsResult>(latestEventsQueryKey, (current) => {
      if (!current) {
        return current
      }

      const currentEventIDs = new Set(current.items.map((event) => event.id))
      const uniqueNewEvents = newEvents.filter((event) => !currentEventIDs.has(event.id))
      const eventsByID = new Map<string, EventRecord>()
      for (const event of [...uniqueNewEvents, ...current.items]) {
        eventsByID.set(event.id, event)
      }

      return {
        ...current,
        items: Array.from(eventsByID.values()).slice(0, eventRowsPerPage),
        total: current.total + uniqueNewEvents.length,
      }
    })
  }, [eventMatchesFilters, eventPage, eventRowsPerPage, latestEventsQueryKey, queryClient])

  useEffect(() => {
    const snapshots = (liveQuery.data ?? []) as LiveSnapshotDto[]

    if (processedLiveSnapshots.current === null) {
      processedLiveSnapshots.current = snapshots.length
      return
    }

    const firstUnprocessedSnapshot = Math.min(processedLiveSnapshots.current, snapshots.length)
    for (const snapshot of snapshots.slice(firstUnprocessedSnapshot)) {
      applyLiveSnapshotToAnalytics(snapshot)
      applyLiveSnapshotToLatestEvents(snapshot)
    }
    processedLiveSnapshots.current = snapshots.length
  }, [applyLiveSnapshotToAnalytics, applyLiveSnapshotToLatestEvents, liveQuery.data])

  const returnToLive = () => {
    setEventPage(0)
    setEventCursors([''])
    setPausedNewEventsCount(0)
    void queryClient.invalidateQueries({ queryKey: [QueryKey.LatestEvents] })
  }

  return (
    <Box className="page">
      <AnalyticsFilters
        period={period}
        source={selectedSource}
        eventName={selectedEventName}
        type={typeFilter}
        sources={sources}
        eventNames={availableEventNames}
        onPeriodChange={(nextPeriod) => {
          setPeriod(nextPeriod)
          setSourceFilter(FilterOption.All)
          setEventFilter(FilterOption.All)
          resetEventPage()
        }}
        onSourceChange={(source) => {
          setSourceFilter(source)
          setEventFilter(FilterOption.All)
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
      <MetricsGrid {...metrics} loading={isAnalyticsLoading} />
      <EventsChart chart={chart} loading={isAnalyticsLoading} />
      <EventsTable
        events={latestEventsQuery.data?.items ?? []}
        page={eventPage}
        rowsPerPage={eventRowsPerPage}
        total={latestEventsQuery.data?.total ?? 0}
        loading={latestEventsQuery.isFetching}
        pausedNewEventsCount={pausedNewEventsCount}
        onPageChange={changeEventPage}
        onRowsPerPageChange={(rowsPerPage) => {
          setEventRowsPerPage(rowsPerPage)
          resetEventPage()
        }}
        onReturnToLive={returnToLive}
      />
    </Box>
  )
}
