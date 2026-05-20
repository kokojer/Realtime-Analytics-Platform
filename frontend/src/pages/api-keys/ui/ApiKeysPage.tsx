import { useState } from 'react'
import AddIcon from '@mui/icons-material/Add'
import { Box, Button, Typography } from '@mui/material'
import { useQuery } from '@tanstack/react-query'
import { ApiKeysTable } from '@/entities/api-key'
import { ApiKeyActionsMenu } from '@/features/api-key-actions'
import { CreateApiKeyDialog } from '@/features/create-api-key'
import { DeleteApiKeyDialog } from '@/features/delete-api-key'
import { fetchApiKeys } from '@/shared/api/mockApi'
import { QueryKey, type ApiKey } from '@/shared/types'
import { ApiKeysHeader, ApiKeysPanel, ApiKeysTitle } from './ApiKeysPage.styles'

export function ApiKeysPage() {
  const [keyPage, setKeyPage] = useState(0)
  const [keyRowsPerPage, setKeyRowsPerPage] = useState(5)
  const [apiKeyOverrides, setApiKeyOverrides] = useState<ApiKey[] | null>(null)
  const [createOpen, setCreateOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<ApiKey | null>(null)
  const [menuAnchor, setMenuAnchor] = useState<HTMLElement | null>(null)
  const [menuKey, setMenuKey] = useState<ApiKey | null>(null)

  const apiKeysQuery = useQuery({
    queryKey: [QueryKey.ApiKeys],
    queryFn: fetchApiKeys,
    staleTime: Infinity,
    gcTime: Infinity,
  })

  const apiKeys = apiKeyOverrides ?? apiKeysQuery.data ?? []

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
        onCreated={(apiKey) => setApiKeyOverrides([apiKey, ...apiKeys])}
      />
      <DeleteApiKeyDialog
        apiKey={deleteTarget}
        onClose={() => setDeleteTarget(null)}
        onDeleted={(apiKey) => setApiKeyOverrides(apiKeys.filter((key) => key.id !== apiKey.id))}
      />
    </Box>
  )
}
