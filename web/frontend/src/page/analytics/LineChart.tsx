import { useId, useState, type PointerEvent } from 'react'
import { useI18n } from '../../i18n/useI18n'
import styles from './charts.module.css'

export interface LinePoint {
  // the x label of the point: tooltip, table and axis ends
  label: string
  value: number
}

interface LineChartProps {
  title: string
  points: LinePoint[]
  // the value as text (numbers, hours, ...)
  format: (value: number) => string
  // the header of the value column of the table view
  valueLabel: string
  // a short line next to the title, e.g. the total
  note?: string
  height?: number
  // the smallest top of the scale: 2 by default, so whole counts keep
  // whole gridline labels; 1 for fractional values
  minTop?: number
}

// niceMax rounds up to 1, 2 or 5 times a power of ten, so the gridline
// labels are round numbers
function niceMax(value: number): number {
  if (value <= 0) return 1
  const power = 10 ** Math.floor(Math.log10(value))
  for (const step of [1, 2, 5, 10]) {
    if (value <= step * power) return step * power
  }
  return 10 * power
}

const viewWidth = 1000
const viewHeight = 100

// LineChart is one series over time: a 2px line over a faint area on a
// recessive grid (zero, half and the top), oldest on the left. Hovering
// shows a crosshair, a marker and a tooltip of the nearest point; a
// visually hidden table carries every value. Plain SVG, no chart library.
export default function LineChart({ title, points, format, valueLabel, note, height = 140, minTop = 2 }: LineChartProps) {
  const { t } = useI18n()
  const id = useId()
  const [active, setActive] = useState<number | null>(null)
  const top = Math.max(minTop, niceMax(Math.max(0, ...points.map((p) => p.value))))
  const n = points.length
  const x = (i: number) => (n <= 1 ? viewWidth / 2 : (i / (n - 1)) * viewWidth)
  const y = (v: number) => viewHeight - (v / top) * viewHeight
  const line = points.map((p, i) => `${i === 0 ? 'M' : 'L'}${x(i).toFixed(2)},${y(p.value).toFixed(2)}`).join('')
  const area = n > 0 ? `${line}L${x(n - 1).toFixed(2)},${viewHeight}L${x(0).toFixed(2)},${viewHeight}Z` : ''

  const track = (event: PointerEvent<HTMLDivElement>) => {
    if (n === 0) return
    const box = event.currentTarget.getBoundingClientRect()
    const ratio = Math.min(1, Math.max(0, (event.clientX - box.left) / box.width))
    setActive(Math.round(ratio * (n - 1)))
  }
  const point = active !== null ? points[active] : null
  const left = active !== null ? (n <= 1 ? 50 : (active / (n - 1)) * 100) : 0

  return (
    <figure className={styles.figure} aria-labelledby={`${id}-title`}>
      <figcaption className={styles.caption}>
        <span id={`${id}-title`} className={styles.title}>{title}</span>
        {note && <span className={styles.note}>{note}</span>}
      </figcaption>
      <div className={styles.lineFrame} aria-hidden="true">
        <div className={styles.yAxis}>
          <span>{format(top)}</span>
          <span>{format(top / 2)}</span>
          <span>{format(0)}</span>
        </div>
        <div
          className={styles.linePlot}
          style={{ height }}
          onPointerMove={track}
          onPointerDown={track}
          onPointerLeave={() => setActive(null)}
        >
          <svg viewBox={`0 0 ${viewWidth} ${viewHeight}`} preserveAspectRatio="none" className={styles.svg}>
            <line x1="0" x2={viewWidth} y1={viewHeight / 2} y2={viewHeight / 2} className={styles.grid} />
            <line x1="0" x2={viewWidth} y1="0.5" y2="0.5" className={styles.grid} />
            <path d={area} className={styles.area} />
            <path d={line} className={styles.line} />
          </svg>
          {point && (
            <>
              <span className={styles.crosshair} style={{ left: `${left}%` }} />
              <span className={styles.marker} style={{ left: `${left}%`, top: `${(y(point.value) / viewHeight) * 100}%` }} />
              <span className={`${styles.tip} ${left < 50 ? styles.tipStart : styles.tipEnd}`} style={{ left: `${left}%` }}>
                <span className={styles.tipLabel}>{point.label}</span>
                <span className={styles.tipValue}>{format(point.value)}</span>
              </span>
            </>
          )}
        </div>
      </div>
      {n > 0 && (
        <div className={styles.xAxis} aria-hidden="true">
          <span>{points[0].label}</span>
          <span>{points[n - 1].label}</span>
        </div>
      )}
      <div className={styles.srOnly}>
        <table>
          <caption>{title}</caption>
          <thead>
            <tr>
              <th scope="col">{t('analytics.chart.time')}</th>
              <th scope="col">{valueLabel}</th>
            </tr>
          </thead>
          <tbody>
            {points.map((p, i) => (
              <tr key={i}>
                <th scope="row">{p.label}</th>
                <td>{format(p.value)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </figure>
  )
}
