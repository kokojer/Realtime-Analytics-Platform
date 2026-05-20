import type { ReactNode } from 'react'
import { useMemo, useState } from 'react'
import { Snackbar } from '@mui/material'
import { ToastContext, type ToastContextValue, type ToastState } from '../model/toastContext'
import { ToastAlert } from './ToastProvider.styles'

interface ToastProviderProps {
  children: ReactNode
}

export function ToastProvider({ children }: ToastProviderProps) {
  const [toast, setToast] = useState<ToastState | null>(null)

  const value = useMemo<ToastContextValue>(
    () => ({
      showErrorToast: (message) => setToast({ message, severity: 'error' }),
      showSuccessToast: (message) => setToast({ message, severity: 'success' }),
    }),
    [],
  )

  return (
    <ToastContext.Provider value={value}>
      {children}
      <Snackbar
        open={Boolean(toast)}
        autoHideDuration={2200}
        onClose={() => setToast(null)}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'right' }}
      >
        <ToastAlert
          severity={toast?.severity ?? 'success'}
          variant="filled"
          onClose={() => setToast(null)}
        >
          {toast?.message}
        </ToastAlert>
      </Snackbar>
    </ToastContext.Provider>
  )
}
