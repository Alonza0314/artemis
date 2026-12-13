import { useState } from 'react'
import type { OutlineEdgeKind } from '../../../api'
import { useI18n } from '../../../i18n/useI18n'
import { edgeKindKey, edgeKinds } from '../model'
import LineSwatch from './LineSwatch'
import styles from './outline-panels.module.css'

interface LegendProps {
  visible: Record<OutlineEdgeKind, boolean>
  counts: Record<OutlineEdgeKind, number>
  onToggle: (kind: OutlineEdgeKind) => void
}

// the four line styles, each a toggle that shows/hides that kind on the
// canvas (hidden lines are still saved)
export default function Legend({ visible, counts, onToggle }: LegendProps) {
  const { t } = useI18n()
  // open on wide screens; on a phone it would cover most of the canvas
  const [open, setOpen] = useState(() => {
    try {
      return window.matchMedia('(min-width: 861px)').matches
    } catch {
      return true
    }
  })

  return (
    <div className={styles.legend}>
      <button
        type="button"
        className={styles.legendHeader}
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
      >
        {t('outline.legend.title')}
        <span className={`${styles.chevron} ${open ? styles.chevronOpen : ''}`} aria-hidden="true">
          ▾
        </span>
      </button>
      {open && (
        <ul className={styles.legendList}>
          {edgeKinds.map((kind) => (
            <li key={kind}>
              <label className={`${styles.legendItem} ${visible[kind] ? '' : styles.legendOff}`}>
                <input
                  type="checkbox"
                  checked={visible[kind]}
                  onChange={() => onToggle(kind)}
                  aria-label={t('outline.legend.toggle', { kind: t(edgeKindKey[kind]) })}
                />
                <LineSwatch kind={kind} />
                <span className={styles.legendName}>{t(edgeKindKey[kind])}</span>
                <span className={styles.legendCount}>{counts[kind]}</span>
              </label>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
