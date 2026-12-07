export function accuracyColor(value: number): string {
  if (value >= 80) return '#15803d'
  if (value >= 50) return '#b45309'
  return '#c62828'
}

export function fmtTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n: number): string => String(n).padStart(2, '0')
  const today = new Date().toDateString() === d.toDateString()
  const prefix = today ? '' : `${d.getMonth() + 1}/${d.getDate()} `
  return `${prefix}${pad(d.getHours())}:${pad(d.getMinutes())}`
}
