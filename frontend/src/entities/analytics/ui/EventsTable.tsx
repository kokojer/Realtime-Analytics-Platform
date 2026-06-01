import { useState } from 'react'
import TimelineIcon from '@mui/icons-material/Timeline'
import {
  Button,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableFooter,
  TableHead,
  TablePagination,
  TableRow,
  Skeleton,
  Tooltip,
  Typography,
} from '@mui/material'
import { eventTypeLabels } from '@/shared/config/labels'
import { formatDisplayedRows } from '@/shared/lib/formatters'
import { EventType, type EventRecord } from '@/shared/types'
import { AnalyticsPanel, PanelHeader, PanelHeaderTitle, PayloadButton, PayloadViewer, TableEmptyState } from './Analytics.styles'

interface PayloadDialogState {
  title: string
  payload: string
}

interface EventsTableProps {
  events: EventRecord[]
  page: number
  rowsPerPage: number
  total: number
  loading?: boolean
  pausedNewEventsCount?: number
  onPageChange: (page: number) => void
  onRowsPerPageChange: (rowsPerPage: number) => void
  onReturnToLive: () => void
}

export function EventsTable({
  events,
  page,
  rowsPerPage,
  total,
  loading = false,
  pausedNewEventsCount = 0,
  onPageChange,
  onRowsPerPageChange,
  onReturnToLive,
}: EventsTableProps) {
  const [payloadDialog, setPayloadDialog] = useState<PayloadDialogState | null>(null)
  const paginationCount = total

  const openPayloadDialog = (event: EventRecord) => {
    setPayloadDialog({
      title: `${event.eventName} · ${new Date(event.time).toLocaleString('ru-RU')}`,
      payload: JSON.stringify(event.payload, null, 2),
    })
  }

  return (
    <>
      <AnalyticsPanel>
        <PanelHeader>
          <PanelHeaderTitle variant="h6">Последние события</PanelHeaderTitle>
          {pausedNewEventsCount > 0 ? (
            <Stack direction="row" spacing={1} sx={{ alignItems: 'center' }}>
              <Chip size="small" color="primary" label={`Новых событий: ${pausedNewEventsCount.toLocaleString('ru-RU')}`} />
              <Button size="small" variant="outlined" onClick={onReturnToLive}>
                Вернуться к live-обновлению
              </Button>
            </Stack>
          ) : null}
        </PanelHeader>
        {loading ? (
          <TableContainer sx={{ width: '100%' }}>
            <Table size="small" sx={{ width: '100%', tableLayout: 'fixed' }}>
              <TableBody>
                {Array.from({ length: rowsPerPage }).map((_, rowIndex) => (
                  <TableRow key={rowIndex}>
                    {Array.from({ length: 5 }).map((__, cellIndex) => (
                      <TableCell key={cellIndex}>
                        <Skeleton />
                      </TableCell>
                    ))}
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        ) : events.length === 0 ? (
          <TableEmptyState>
            <TimelineIcon />
            <Typography variant="h6">Событий не найдено</Typography>
            <Typography color="text.secondary">
              Измените фильтры или выберите другой период.
            </Typography>
          </TableEmptyState>
        ) : (
          <TableContainer sx={{ width: '100%' }}>
            <Table
              size="small"
              sx={{
                width: '100%',
                tableLayout: 'fixed',
                '& .MuiTableHead-root .MuiTableCell-root, & .MuiTableBody-root .MuiTableCell-root': {
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                },
              }}
            >
              <colgroup>
                <col style={{ width: '18%' }} />
                <col style={{ width: '22%' }} />
                <col style={{ width: '20%' }} />
                <col style={{ width: '16%' }} />
                <col style={{ width: '24%' }} />
              </colgroup>
              <TableHead>
                <TableRow>
                  <TableCell>Время</TableCell>
                  <TableCell>Событие</TableCell>
                  <TableCell>Источник события</TableCell>
                  <TableCell>Тип события</TableCell>
                  <TableCell>Payload</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {events.map((event) => (
                  <TableRow key={event.id} hover>
                    <TableCell>{new Date(event.time).toLocaleString('ru-RU')}</TableCell>
                    <TableCell>{event.eventName}</TableCell>
                    <TableCell>{event.source}</TableCell>
                    <TableCell>
                      <Chip
                        size="small"
                        label={eventTypeLabels[event.type]}
                        color={event.type === EventType.Error ? 'error' : 'success'}
                        variant="outlined"
                      />
                    </TableCell>
                    <TableCell>
                      <Tooltip title="Нажмите, чтобы посмотреть payload в читаемом виде" arrow>
                        <PayloadButton variant="text" onClick={() => openPayloadDialog(event)}>
                          {JSON.stringify(event.payload)}
                        </PayloadButton>
                      </Tooltip>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
              <TableFooter>
                <TableRow>
                  <TablePagination
                    count={paginationCount}
                    page={page}
                    rowsPerPage={rowsPerPage}
                    onPageChange={(_, nextPage) => onPageChange(nextPage)}
                    onRowsPerPageChange={(event) => onRowsPerPageChange(Number(event.target.value))}
                    rowsPerPageOptions={[50, 100, 200]}
                    labelRowsPerPage="Строк на странице"
                    labelDisplayedRows={formatDisplayedRows}
                  />
                </TableRow>
              </TableFooter>
            </Table>
          </TableContainer>
        )}
      </AnalyticsPanel>

      <Dialog open={Boolean(payloadDialog)} onClose={() => setPayloadDialog(null)} fullWidth maxWidth="md">
        <DialogTitle>{payloadDialog?.title}</DialogTitle>
        <DialogContent>
          <PayloadViewer>{payloadDialog?.payload}</PayloadViewer>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setPayloadDialog(null)}>Закрыть</Button>
        </DialogActions>
      </Dialog>
    </>
  )
}
