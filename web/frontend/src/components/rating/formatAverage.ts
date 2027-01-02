// formatAverage shows an average star rating with one decimal (4.3), the
// same on the novel page, the cards and 書月榜.
export function formatAverage(average: number, locale: string): string {
  return new Intl.NumberFormat(locale, { minimumFractionDigits: 1, maximumFractionDigits: 1 }).format(average)
}
