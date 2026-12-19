// "2022-02-25" → "25 February 2022". In UTC, or the date would be a day off in
// time zones west of London.
export function formatDate(date: string): string {
  return new Date(date).toLocaleDateString('en-GB', { dateStyle: 'long', timeZone: 'UTC' })
}
