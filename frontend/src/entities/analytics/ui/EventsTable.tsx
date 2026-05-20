import { useState } from 'react'
import TimelineIcon from '@mui/icons-material/Timeline'
import {
  Button,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableFooter,
  TableHead,
  TablePagination,
  TableRow,
  Tooltip,
  Typography,
} from '@mui/material'
import { eventTypeLabels } from '@/shared/config/labels'
import { formatDisplayedRows } from '@/shared/lib/formatters'
import { EventType, type EventRecord } from '@/shared/types'
import { AnalyticsPanel, PanelTitle, PayloadButton, PayloadViewer, TableEmptyState } from './Analytics.styles'

interface PayloadDialogState {
  title: string
  payload: string
}

interface EventsTableProps {
  events: EventRecord[]
  page: number
  rowsPerPage: number
  onPageChange: (page: number) => void
  onRowsPerPageChange: (rowsPerPage: number) => void
}

export function EventsTable({
  events,
  page,
  rowsPerPage,
  onPageChange,
  onRowsPerPageChange,
}: EventsTableProps) {
  const [payloadDialog, setPayloadDialog] = useState<PayloadDialogState | null>(null)
  const visibleEvents = events.slice(page * rowsPerPage, page * rowsPerPage + rowsPerPage)

  const openPayloadDialog = (event: EventRecord) => {
    setPayloadDialog({
      title: `${event.eventName} · ${new Date(event.time).toLocaleString('ru-RU')}`,
      payload: JSON.stringify(event.payload, null, 2),
    })
  }

  return (
    <>
      <AnalyticsPanel>
        <PanelTitle variant="h6">Последние события</PanelTitle>
        {events.length === 0 ? (
          <TableEmptyState>
            <TimelineIcon />
            <Typography variant="h6">Событий не найдено</Typography>
            <Typography color="text.secondary">
              Измените фильтры или выберите другой период.
            </Typography>
          </TableEmptyState>
        ) : (
          <TableContainer>
            <Table size="small">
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
                {visibleEvents.map((event) => (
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
                    count={events.length}
                    page={page}
                    rowsPerPage={rowsPerPage}
                    onPageChange={(_, nextPage) => onPageChange(nextPage)}
                    onRowsPerPageChange={(event) => onRowsPerPageChange(Number(event.target.value))}
                    rowsPerPageOptions={[5, 10, 20]}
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
