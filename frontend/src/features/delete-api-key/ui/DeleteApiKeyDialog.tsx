import { useState } from 'react'
import { Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, TextField, Typography } from '@mui/material'
import { useMutation } from '@tanstack/react-query'
import { deleteApiKey } from '@/shared/api/httpApi'
import type { ApiKey } from '@/shared/types'
import { useToast } from '@/shared/ui/toast'

interface DeleteApiKeyDialogProps {
  apiKey: ApiKey | null
  onClose: () => void
  onDeleted: (apiKey: ApiKey) => void
}

export function DeleteApiKeyDialog({ apiKey, onClose, onDeleted }: DeleteApiKeyDialogProps) {
  const { showErrorToast, showSuccessToast } = useToast()
  const [secret, setSecret] = useState('')
  const [formError, setFormError] = useState('')

  const deleteMutation = useMutation({
    mutationFn: (id: string) => deleteApiKey(id, secret),
    onSuccess: () => {
      if (!apiKey) {
        return
      }

      onDeleted(apiKey)
      closeDialog()
      showSuccessToast('API-ключ удален')
    },
    onError: (error) => {
      const message = error instanceof Error ? error.message : 'Не удалось удалить API-ключ'
      setFormError(message)
      showErrorToast(message)
    },
  })

  const closeDialog = () => {
    onClose()
    setSecret('')
    setFormError('')
    deleteMutation.reset()
  }

  const confirmDelete = () => {
    if (!apiKey) {
      return
    }
    if (!secret.trim()) {
      setFormError('Укажите секретную строку')
      return
    }

    deleteMutation.mutate(apiKey.id)
  }

  return (
    <Dialog open={Boolean(apiKey)} onClose={closeDialog} fullWidth maxWidth="xs">
      <DialogTitle>Удалить ключ?</DialogTitle>
      <DialogContent>
        <Typography>Ключ {apiKey?.name} исчезнет из таблицы.</Typography>
        {formError ? <Alert severity="error">{formError}</Alert> : null}
        <TextField
          label="Секретная строка"
          type="password"
          value={secret}
          onChange={(event) => setSecret(event.target.value)}
          fullWidth
          margin="normal"
        />
      </DialogContent>
      <DialogActions>
        <Button onClick={closeDialog}>Отмена</Button>
        <Button color="error" variant="contained" onClick={confirmDelete} disabled={deleteMutation.isPending}>
          {deleteMutation.isPending ? 'Удаление...' : 'Удалить'}
        </Button>
      </DialogActions>
    </Dialog>
  )
}
