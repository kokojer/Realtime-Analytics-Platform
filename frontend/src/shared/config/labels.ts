import { EventType, Period } from '@/shared/types'

export const periodLabels: Record<Period, string> = {
  [Period.OneHour]: '1 час',
  [Period.Day]: '24 часа',
  [Period.Week]: '7 дней',
}

export const eventTypeLabels: Record<EventType, string> = {
  [EventType.Accepted]: 'Успешное событие',
  [EventType.Error]: 'Ошибка',
}
