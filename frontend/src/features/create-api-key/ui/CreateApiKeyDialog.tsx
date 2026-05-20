import { useState } from 'react'
import ContentCopyIcon from '@mui/icons-material/ContentCopy'
import {
  Alert,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  IconButton,
  TextField,
  Tooltip,
} from '@mui/material'
import { useMutation } from '@tanstack/react-query'
import { createMockApiKey } from '@/shared/api/mockApi'
import type { ApiKey } from '@/shared/types'
import { useToast } from '@/shared/ui/toast'
import { DialogFieldsStack } from './CreateApiKeyDialog.styles'

interface CreateApiKeyDialogProps {
  open: boolean
  onClose: () => void
  onCreated: (apiKey: ApiKey) => void
}

export function CreateApiKeyDialog({ open, onClose, onCreated }: CreateApiKeyDialogProps) {
  const { showErrorToast, showSuccessToast } = useToast()
  const [keyName, setKeyName] = useState('')
  const [secret, setSecret] = useState('')
  const [createdKey, setCreatedKey] = useState('')
  const [formError, setFormError] = useState('')

  const createKeyMutation = useMutation({
    mutationFn: () => createMockApiKey(secret, keyName),
    onSuccess: ({ apiKey, fullKey }) => {
      onCreated(apiKey)
      setCreatedKey(fullKey)
      setFormError('')
    },
    onError: (error) => {
      const message = error instanceof Error ? error.message : 'Не удалось создать ключ'
      setFormError(message)
      showErrorToast(message)
    },
  })

  const closeDialog = () => {
    onClose()
    setKeyName('')
    setSecret('')
    setCreatedKey('')
    setFormError('')
    createKeyMutation.reset()
  }

  const copyKey = async () => {
    try {
      await navigator.clipboard.writeText(createdKey)
      showSuccessToast('API-ключ скопирован')
    } catch {
      showErrorToast('Не удалось скопировать API-ключ')
    }
  }

  return (
    <Dialog open={open} onClose={closeDialog} fullWidth maxWidth="sm">
      <DialogTitle>Создать API-ключ</DialogTitle>
      <DialogContent>
        <DialogFieldsStack spacing={2}>
          {formError && <Alert severity="error">{formError}</Alert>}
          {createdKey ? (
            <Alert severity="success">
              Ключ создан. Скопируйте его сейчас: после закрытия окна полный ключ больше не будет показан.
            </Alert>
          ) : null}
          <TextField
            label="Название ключа"
            value={keyName}
            onChange={(event) => setKeyName(event.target.value)}
            disabled={Boolean(createdKey)}
            fullWidth
          />
          <Tooltip title="Указывается администратором системы" arrow placement="top">
            <TextField
              label="Секретная строка"
              type="password"
              value={secret}
              onChange={(event) => setSecret(event.target.value)}
              disabled={Boolean(createdKey)}
              fullWidth
            />
          </Tooltip>
          {createdKey ? (
            <TextField
              label="Новый API-ключ"
              value={createdKey}
              fullWidth
              slotProps={{
                input: {
                  readOnly: true,
                  endAdornment: (
                    <IconButton aria-label="Скопировать ключ" onClick={copyKey}>
                      <ContentCopyIcon />
                    </IconButton>
                  ),
                },
              }}
            />
          ) : null}
        </DialogFieldsStack>
      </DialogContent>
      <DialogActions>
        <Button onClick={closeDialog}>Закрыть</Button>
        {!createdKey ? (
          <Button variant="contained" onClick={() => createKeyMutation.mutate()} disabled={createKeyMutation.isPending}>
            {createKeyMutation.isPending ? 'Проверка...' : 'Создать'}
          </Button>
        ) : null}
      </DialogActions>
    </Dialog>
  )
}
