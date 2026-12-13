import { formatCompact, formatDay, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import styles from './daily-bar-chart.module.css'

export interface DailyBar {
  date: string
  value: number
  // a second count shown in the tooltip and table (chapters read)
  extra?: number
}

interface DailyBarChartProps {
  id: string
  title: string
  bars: DailyBar[]
  // tooltip text of one bar
  tip: (bar: DailyBar) => string
  // the header of the extra column of the table view, when bars have one
  extraLabel?: string
}

// DailyBarChart is one series of daily counts as thin bars on a baseline,
// oldest on the left; plain CSS, no chart library. Each bar has a hover
// tooltip (and a title), the figure a text summary, and a visually hidden
// table carries every value for screen readers.
export default function DailyBarChart({ id, title, bars, tip, extraLabel }: DailyBarChartProps) {
  const { t, locale } = useI18n()
  const max = Math.max(0, ...bars.map((b) => b.value))
  const total = bars.reduce((sum, b) => sum + b.value, 0)
  const peak = bars.find((b) => b.value === max && max > 0)
  const summary = peak
    ? t('home.chart.summary', {
      total: formatNumber(total, locale),
      days: bars.length,
      date: formatDay(peak.date, locale),
      max: formatNumber(max, locale),
    })
    : t('home.chart.summaryEmpty', { days: bars.length })
  const titleId = `${id}-title`
  const summaryId = `${id}-summary`

  return (
    <figure className={styles.figure} aria-labelledby={titleId} aria-describedby={summaryId}>
      <figcaption className={styles.caption}>
        <span id={titleId} className={styles.title}>{title}</span>
        {max > 0 && <span className={styles.peak}>{t('home.chart.max', { count: formatCompact(max, locale) })}</span>}
      </figcaption>
      <div className={styles.plot} aria-hidden="true">
        {bars.map((bar, i) => {
          const text = tip(bar)
          const height = max > 0 ? (bar.value / max) * 100 : 0
          return (
            <div key={bar.date} className={styles.column} title={text}>
              <span
                className={bar.value > 0 ? styles.bar : `${styles.bar} ${styles.zero}`}
                style={bar.value > 0 ? { height: `max(${height}%, 3px)` } : undefined}
              />
              <span className={`${styles.tip} ${i < bars.length / 2 ? styles.tipStart : styles.tipEnd}`}>{text}</span>
            </div>
          )
        })}
      </div>
      {bars.length > 0 && (
        <div className={styles.axis} aria-hidden="true">
          <span>{formatDay(bars[0].date, locale)}</span>
          <span>{formatDay(bars[bars.length - 1].date, locale)}</span>
        </div>
      )}
      <p id={summaryId} className={styles.summary}>{summary}</p>
      {/* hidden through a wrapper: a table ignores overflow and height, so
          on its own it would still stretch the page (and unstick the sidebar) */}
      <div className={styles.srOnly}>
        <table>
          <caption>{title}</caption>
          <thead>
            <tr>
              <th scope="col">{t('home.chart.tableDate')}</th>
              <th scope="col">{t('home.chart.tableWords')}</th>
              {extraLabel && <th scope="col">{extraLabel}</th>}
            </tr>
          </thead>
          <tbody>
            {bars.map((bar) => (
              <tr key={bar.date}>
                <th scope="row">{formatDay(bar.date, locale)}</th>
                <td>{formatNumber(bar.value, locale)}</td>
                {extraLabel && <td>{formatNumber(bar.extra ?? 0, locale)}</td>}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </figure>
  )
}
