import KeyIcon from '@mui/icons-material/Key'
import MoreHorizIcon from '@mui/icons-material/MoreHoriz'
import {
  IconButton,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableFooter,
  TableHead,
  TablePagination,
  TableRow,
  Typography,
} from '@mui/material'
import { formatDisplayedRows, maskApiKeyPrefix } from '@/shared/lib/formatters'
import type { ApiKey } from '@/shared/types'
import { ApiKeysEmptyState, MaskedPrefix } from './ApiKeysTable.styles'

interface ApiKeysTableProps {
  apiKeys: ApiKey[]
  total: number
  page: number
  rowsPerPage: number
  onPageChange: (page: number) => void
  onRowsPerPageChange: (rowsPerPage: number) => void
  onOpenActions: (anchor: HTMLElement, apiKey: ApiKey) => void
}

export function ApiKeysTable({
  apiKeys,
  total,
  page,
  rowsPerPage,
  onPageChange,
  onRowsPerPageChange,
  onOpenActions,
}: ApiKeysTableProps) {
  if (total === 0) {
    return (
      <ApiKeysEmptyState>
        <KeyIcon />
        <Typography variant="h6">Ключей пока нет</Typography>
        <Typography color="text.secondary">
          Создайте первый ключ для отправки событий в ingest.
        </Typography>
      </ApiKeysEmptyState>
    )
  }

  return (
    <TableContainer sx={{ width: '100%' }}>
      <Table
        size="small"
        sx={{
          width: '100%',
          tableLayout: 'fixed',
          '& .MuiTableHead-root .MuiTableCell-root:not(:last-child), & .MuiTableBody-root .MuiTableCell-root:not(:last-child)': {
            overflow: 'hidden',
            textOverflow: 'ellipsis',
            whiteSpace: 'nowrap',
          },
          '& .MuiTableCell-root:last-child': {
            paddingLeft: 1,
            paddingRight: 1,
          },
        }}
      >
        <colgroup>
          <col style={{ width: '40%' }} />
          <col style={{ width: '30%' }} />
          <col style={{ width: '22%' }} />
          <col style={{ width: '8%' }} />
        </colgroup>
        <TableHead>
          <TableRow>
            <TableCell>Название ключа</TableCell>
            <TableCell>Префикс ключа</TableCell>
            <TableCell>Дата создания</TableCell>
            <TableCell align="right" />
          </TableRow>
        </TableHead>
        <TableBody>
          {apiKeys.map((key) => (
            <TableRow key={key.id} hover>
              <TableCell>{key.name}</TableCell>
              <TableCell>
                <MaskedPrefix>{maskApiKeyPrefix(key.prefix)}</MaskedPrefix>
              </TableCell>
              <TableCell>{new Date(key.createdAt).toLocaleString('ru-RU')}</TableCell>
              <TableCell align="right">
                <IconButton
                  aria-label="Открыть меню ключа"
                  onClick={(event) => onOpenActions(event.currentTarget, key)}
                >
                  <MoreHorizIcon />
                </IconButton>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
        <TableFooter>
          <TableRow>
            <TablePagination
              count={total}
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
  )
}
