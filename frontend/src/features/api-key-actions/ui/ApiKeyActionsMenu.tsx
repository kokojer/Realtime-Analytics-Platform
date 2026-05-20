import DeleteIcon from '@mui/icons-material/Delete'
import { ListItemIcon, Menu, MenuItem } from '@mui/material'
import type { ApiKey } from '@/shared/types'

interface ApiKeyActionsMenuProps {
  anchorEl: HTMLElement | null
  apiKey: ApiKey | null
  onClose: () => void
  onDelete: (apiKey: ApiKey) => void
}

export function ApiKeyActionsMenu({ anchorEl, apiKey, onClose, onDelete }: ApiKeyActionsMenuProps) {
  return (
    <Menu anchorEl={anchorEl} open={Boolean(anchorEl)} onClose={onClose}>
      <MenuItem
        onClick={() => {
          if (apiKey) {
            onDelete(apiKey)
          }
          onClose()
        }}
      >
        <ListItemIcon>
          <DeleteIcon fontSize="small" />
        </ListItemIcon>
        Удалить
      </MenuItem>
    </Menu>
  )
}
