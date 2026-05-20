import { Button, Dialog, DialogActions, DialogContent, DialogTitle, Typography } from '@mui/material'
import type { ApiKey } from '@/shared/types'
import { useToast } from '@/shared/ui/toast'

interface DeleteApiKeyDialogProps {
  apiKey: ApiKey | null
  onClose: () => void
  onDeleted: (apiKey: ApiKey) => void
}

export function DeleteApiKeyDialog({ apiKey, onClose, onDeleted }: DeleteApiKeyDialogProps) {
  const { showSuccessToast } = useToast()

  const confirmDelete = () => {
    if (!apiKey) {
      return
    }

    onDeleted(apiKey)
    onClose()
    showSuccessToast('API-ключ удален')
  }

  return (
    <Dialog open={Boolean(apiKey)} onClose={onClose} fullWidth maxWidth="xs">
      <DialogTitle>Удалить ключ?</DialogTitle>
      <DialogContent>
        <Typography>
          Ключ {apiKey?.name} исчезнет из таблицы моковых данных.
        </Typography>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>Отмена</Button>
        <Button color="error" variant="contained" onClick={confirmDelete}>
          Удалить
        </Button>
      </DialogActions>
    </Dialog>
  )
}
