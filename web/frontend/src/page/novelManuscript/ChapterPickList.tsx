import type { ReactNode } from 'react'
import { formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import { chapterLabel, chapterStatusKey, volumeLabel, type ChapterPlace } from '../../novel/manuscript'
import styles from './publishing.module.css'

interface ChapterPickListProps {
  places: ChapterPlace[]
  // with `selected` the rows are checkboxes; without, a plain list
  selected?: ReadonlySet<string>
  onToggle?: (chapterId: string) => void
  // a row that cannot be picked, with the reason shown in it
  disabledReason?: (place: ChapterPlace) => string | null
  // a short note at the end of a row (e.g. "already approved")
  note?: (place: ChapterPlace) => ReactNode
  label: string
}

// ChapterPickList lists chapters in the submit / publish dialogs: title,
// volume, status and words, optionally with a checkbox each.
export default function ChapterPickList({ places, selected, onToggle, disabledReason, note, label }: ChapterPickListProps) {
  const { t, locale } = useI18n()
  return (
    <ol className={styles.pickList} aria-label={label}>
      {places.map((place) => {
        const { chapter } = place
        const title = chapterLabel(chapter.title, place.index, t)
        const reason = disabledReason?.(place) ?? null
        const body = (
          <>
            <span className={styles.pickMain}>
              <span className={styles.pickTitle}>{title}</span>
              <span className={styles.pickMeta}>
                {volumeLabel(place.volume.title, place.volumeIndex, t)}
                {' · '}
                {t('manuscript.toc.words', { count: formatNumber(chapter.wordCount, locale) })}
                {reason && <span className={styles.pickReason}>{` · ${reason}`}</span>}
              </span>
            </span>
            <span className={`${styles.pill} ${styles[`pill_${chapter.status}`] ?? ''}`}>{t(chapterStatusKey(chapter.status))}</span>
            {note?.(place)}
          </>
        )
        return (
          <li key={chapter.id} className={styles.pickRow}>
            {selected && onToggle ? (
              <label className={`${styles.pickLabel} ${reason ? styles.pickDisabled : ''}`}>
                <input
                  type="checkbox"
                  className={styles.checkbox}
                  checked={selected.has(chapter.id)}
                  onChange={() => onToggle(chapter.id)}
                  disabled={reason !== null}
                />
                {body}
              </label>
            ) : (
              <div className={styles.pickLabel}>{body}</div>
            )}
          </li>
        )
      })}
    </ol>
  )
}
