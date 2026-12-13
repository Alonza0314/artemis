import { useMemo } from 'react'
import { useI18n } from '../../../i18n/useI18n'
import styles from '../revision-diff.module.css'
import { readToc, tocChanges, type TocVolume } from './manuscriptOrder'
import type { Snapshot } from './snapshot'

interface ManuscriptDiffProps {
  before?: Snapshot
  after?: Snapshot
  // volume and chapter titles of the current manuscript, for snapshots
  // that only carry ids
  tocNames: Map<string, string>
}

const maxShown = 20

// ManuscriptDiff shows a change of the table of contents: the new volume
// order, and which chapters moved where (by title when known, otherwise as
// a count)
export default function ManuscriptDiff({ before, after, tocNames }: ManuscriptDiffProps) {
  const { t } = useI18n()
  const changes = useMemo(() => tocChanges(readToc(before), readToc(after)), [before, after])

  const volumeName = (volumes: TocVolume[], id: string): string => {
    const index = volumes.findIndex((v) => v.id === id)
    const title = (index >= 0 ? volumes[index].title : '').trim()
    return title || tocNames.get(id) || t('manuscript.fallback.volume', { n: index + 1 })
  }

  const named = changes.moves
    .map((m) => ({ ...m, name: m.title.trim() || tocNames.get(m.id) || '' }))
    .filter((m) => m.name !== '')
  const unnamed = changes.moves.length - named.length
  const shown = named.slice(0, maxShown)
  const more = named.length - shown.length

  if (!changes.volumeOrderChanged && changes.moves.length === 0) {
    return <p className={styles.muted}>{t('history.diff.noChanges')}</p>
  }

  const order = (volumes: TocVolume[]) => volumes.map((v) => volumeName(volumes, v.id)).join(t('history.manuscript.orderSeparator'))

  return (
    <div className={styles.note}>
      {changes.volumeOrderChanged && (
        <dl className={styles.fields}>
          <div className={styles.field}>
            <dt className={styles.fieldLabel}>{t('history.manuscript.volumeOrder')}</dt>
            <dd className={`${styles.fieldValue} ${styles.fieldLong}`}>
              <span className={styles.before}>
                <span className={styles.srOnly}>{t('history.diff.before')}</span>
                {order(changes.beforeVolumes)}
              </span>
              <span className={styles.arrow} aria-hidden="true">→</span>
              <span className={styles.after}>
                <span className={styles.srOnly}>{t('history.diff.after')}</span>
                {order(changes.afterVolumes)}
              </span>
            </dd>
          </div>
        </dl>
      )}
      {shown.length > 0 && (
        <>
          <p className={styles.fieldLabel}>{t('history.manuscript.movedChapters', { count: changes.moves.length })}</p>
          <ul className={styles.moveList}>
            {shown.map((m) => (
              <li key={m.id}>
                {m.fromVolume === m.toVolume
                  ? t('history.manuscript.movedWithin', { title: m.name, volume: volumeName(changes.afterVolumes, m.toVolume) })
                  : t('history.manuscript.movedTo', {
                    title: m.name,
                    from: volumeName(changes.beforeVolumes, m.fromVolume),
                    to: volumeName(changes.afterVolumes, m.toVolume),
                  })}
              </li>
            ))}
          </ul>
        </>
      )}
      {more > 0 && <p className={styles.muted}>{t('history.manuscript.more', { count: more })}</p>}
      {unnamed > 0 && (
        <p className={styles.muted}>
          {shown.length > 0
            ? t('history.manuscript.otherMoved', { count: unnamed })
            : t('history.manuscript.movedCount', { count: unnamed })}
        </p>
      )}
    </div>
  )
}
