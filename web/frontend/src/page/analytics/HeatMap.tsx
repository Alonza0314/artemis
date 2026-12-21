import { useI18n } from '../../i18n/useI18n'
import styles from './charts.module.css'

interface HeatMapProps {
  title: string
  // values[weekday][hour], weekday 0 = Monday
  values: number[][]
  // the weekday names, Monday first
  weekdays: string[]
  format: (value: number) => string
  // tooltip of one cell
  tip: (weekday: string, hour: number, value: number) => string
  note?: string
}

// the sequential steps of the accent over the surface, light to dark
const steps = [0, 18, 36, 58, 82]

function stepOf(value: number, top: number): number {
  if (value <= 0 || top <= 0) return 0
  return Math.min(steps.length - 1, 1 + Math.floor((value / top) * (steps.length - 1) - 1e-9))
}

// HeatMap shows when the site is busy: weekdays down, hours across, one
// sequential hue (the accent) in five steps. Each cell has a tooltip; a
// visually hidden table carries every value.
export default function HeatMap({ title, values, weekdays, format, tip, note }: HeatMapProps) {
  const { t } = useI18n()
  const top = Math.max(0, ...values.flat())
  const hours = Array.from({ length: 24 }, (_, h) => h)
  return (
    <figure className={styles.figure} aria-label={title}>
      <figcaption className={styles.caption}>
        <span className={styles.title}>{title}</span>
        {note && <span className={styles.note}>{note}</span>}
      </figcaption>
      <div className={styles.heat} aria-hidden="true">
        <span />
        {hours.map((h) => (
          <span key={h} className={styles.heatHour}>{h % 3 === 0 ? h : ''}</span>
        ))}
        {values.map((row, d) => (
          <div key={d} className={styles.heatRow}>
            <span className={styles.heatDay}>{weekdays[d]}</span>
            {row.map((v, h) => {
              const step = stepOf(v, top)
              const text = tip(weekdays[d], h, v)
              return (
                <span
                  key={h}
                  className={`${styles.heatCell} ${h < 12 ? styles.tipStart : styles.tipEnd}`}
                  style={step > 0 ? { background: `color-mix(in srgb, var(--color-accent) ${steps[step]}%, var(--color-surface))` } : undefined}
                  title={text}
                  data-tip={text}
                />
              )
            })}
          </div>
        ))}
      </div>
      <div className={styles.heatLegend} aria-hidden="true">
        <span>{t('analytics.heat.less')}</span>
        {steps.map((s, i) => (
          <span key={i} className={styles.heatSwatch} style={i > 0 ? { background: `color-mix(in srgb, var(--color-accent) ${s}%, var(--color-surface))` } : undefined} />
        ))}
        <span>{t('analytics.heat.more')}</span>
      </div>
      <div className={styles.srOnly}>
        <table>
          <caption>{title}</caption>
          <thead>
            <tr>
              <th scope="col">{t('analytics.heat.weekday')}</th>
              {hours.map((h) => <th key={h} scope="col">{h}</th>)}
            </tr>
          </thead>
          <tbody>
            {values.map((row, d) => (
              <tr key={d}>
                <th scope="row">{weekdays[d]}</th>
                {row.map((v, h) => <td key={h}>{format(v)}</td>)}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </figure>
  )
}
