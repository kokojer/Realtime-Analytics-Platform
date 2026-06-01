import { useState } from 'react'
import AddIcon from '@mui/icons-material/Add'
import { Box, Button, Typography } from '@mui/material'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiKeysTable } from '@/entities/api-key'
import { ApiKeyActionsMenu } from '@/features/api-key-actions'
import { CreateApiKeyDialog } from '@/features/create-api-key'
import { DeleteApiKeyDialog } from '@/features/delete-api-key'
import { fetchApiKeys } from '@/shared/api/httpApi'
import { QueryKey, type ApiKey } from '@/shared/types'
import { ApiKeysHeader, ApiKeysPanel, ApiKeysTitle } from './ApiKeysPage.styles'

export function ApiKeysPage() {
  const queryClient = useQueryClient()
  const [keyPage, setKeyPage] = useState(0)
  const [keyRowsPerPage, setKeyRowsPerPage] = useState(5)
  const [createOpen, setCreateOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<ApiKey | null>(null)
  const [menuAnchor, setMenuAnchor] = useState<HTMLElement | null>(null)
  const [menuKey, setMenuKey] = useState<ApiKey | null>(null)

  const apiKeysQuery = useQuery({
    queryKey: [QueryKey.ApiKeys, keyPage, keyRowsPerPage],
    queryFn: () => fetchApiKeys(keyRowsPerPage, keyPage * keyRowsPerPage),
    placeholderData: (previousData) => previousData,
  })

  const apiKeys = apiKeysQuery.data?.items ?? []
  const apiKeysTotal = apiKeysQuery.data?.total ?? 0

  return (
    <Box className="page">
      <ApiKeysPanel>
        <ApiKeysHeader direction={{ xs: 'column', sm: 'row' }} spacing={2}>
          <Box>
            <ApiKeysTitle variant="h6">
              Созданные API-ключи
            </ApiKeysTitle>
            <Typography variant="body2" color="text.secondary">
              Ключ показывается полностью единожды после создания.
            </Typography>
          </Box>
          <Button variant="contained" startIcon={<AddIcon />} onClick={() => setCreateOpen(true)}>
            Создать ключ
          </Button>
        </ApiKeysHeader>

        <ApiKeysTable
          apiKeys={apiKeys}
          total={apiKeysTotal}
          page={keyPage}
          rowsPerPage={keyRowsPerPage}
          onPageChange={setKeyPage}
          onRowsPerPageChange={(rowsPerPage) => {
            setKeyRowsPerPage(rowsPerPage)
            setKeyPage(0)
          }}
          onOpenActions={(anchor, apiKey) => {
            setMenuAnchor(anchor)
            setMenuKey(apiKey)
          }}
        />
      </ApiKeysPanel>

      <ApiKeyActionsMenu
        anchorEl={menuAnchor}
        apiKey={menuKey}
        onClose={() => setMenuAnchor(null)}
        onDelete={setDeleteTarget}
      />
      <CreateApiKeyDialog
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onCreated={() => {
          setKeyPage(0)
          void queryClient.invalidateQueries({ queryKey: [QueryKey.ApiKeys] })
        }}
      />
      <DeleteApiKeyDialog
        apiKey={deleteTarget}
        onClose={() => setDeleteTarget(null)}
        onDeleted={() => {
          if (apiKeys.length === 1 && keyPage > 0) {
            setKeyPage(keyPage - 1)
          }
          void queryClient.invalidateQueries({ queryKey: [QueryKey.ApiKeys] })
        }}
      />
    </Box>
  )
}
