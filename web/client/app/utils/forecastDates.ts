export function forecastDayLabel(value: string | null): string {
  if (!value) return 'Unpublished'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const now = new Date()
  const day = (d: Date) => Date.UTC(d.getFullYear(), d.getMonth(), d.getDate())
  const days = Math.round((day(now) - day(date)) / 86_400_000)
  if (days <= 0) return 'Today'
  if (days === 1) return 'Yesterday'
  return `${days}d ago`
}

export function forecastCountdown(value: string): string {
  const remaining = new Date(value).getTime() - Date.now()
  if (remaining <= 0) return 'Review time reached'
  const hours = Math.ceil(remaining / 3_600_000)
  return hours < 24 ? `Review in ${hours}h` : `Review in ${Math.ceil(hours / 24)}d`
}
