import { createContext } from 'react'

export type ToastSeverity = 'success' | 'error'

export interface ToastState {
  message: string
  severity: ToastSeverity
}

export interface ToastContextValue {
  showErrorToast: (message: string) => void
  showSuccessToast: (message: string) => void
}

export const ToastContext = createContext<ToastContextValue | null>(null)
