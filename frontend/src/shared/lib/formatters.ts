export const formatDisplayedRows = ({ from, to, count }: { from: number; to: number; count: number }) =>
  `${from}-${to} из ${count === -1 ? `больше ${to}` : count}`

export const maskApiKeyPrefix = (prefix: string) => `${prefix}_************`
