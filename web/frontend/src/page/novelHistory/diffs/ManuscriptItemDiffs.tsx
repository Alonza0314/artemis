import { useI18n } from '../../../i18n/useI18n'
import { chapterStatusKey, isChapterStatus } from '../../../novel/manuscript'
import styles from '../revision-diff.module.css'
import FieldsDiff from './FieldsDiff'
import TextDiff from './TextDiff'
import { str, type Snapshot } from './snapshot'

interface SidesProps {
  before?: Snapshot
  after?: Snapshot
}

interface ModeProps extends SidesProps {
  mode: 'change' | 'created' | 'deleted'
}

// VolumeDiff: a volume only has a title
export function VolumeDiff({ before, after, mode }: ModeProps) {
  const { t } = useI18n()
  return (
    <FieldsDiff
      mode={mode}
      fields={[{ key: 'title', label: t('history.diff.title'), before: str(before, 'title'), after: str(after, 'title') }]}
    />
  )
}

// ChapterDiff: title and status changes, then the line diff of the text
export function ChapterDiff({ before, after }: SidesProps) {
  const { t } = useI18n()
  const oldTitle = str(before, 'title')
  const newTitle = str(after, 'title')
  const both = before !== undefined && after !== undefined
  const titleChanged = both && oldTitle !== newTitle
  const shownTitle = (after ? newTitle : oldTitle).trim() || t('history.untitled')
  const status = (s?: Snapshot) => {
    const value = str(s, 'status')
    return value === 'done' || isChapterStatus(value) ? t(chapterStatusKey(value)) : value
  }
  const statusChanged = both && str(before, 'status') !== str(after, 'status')

  return (
    <div className={styles.note}>
      {titleChanged ? (
        <p className={styles.noteTitle}>
          <span className={styles.fieldLabel}>{t('history.diff.title')}</span>
          <span className={styles.before}>{oldTitle || t('history.untitled')}</span>
          <span className={styles.arrow} aria-hidden="true">→</span>
          <span className={styles.after}>{newTitle || t('history.untitled')}</span>
        </p>
      ) : (
        <p className={styles.noteTitle}>
          <span className={styles.fieldLabel}>{t('history.diff.title')}</span>
          <span>{shownTitle}</span>
        </p>
      )}
      {statusChanged && (
        <p className={styles.noteTitle}>
          <span className={styles.fieldLabel}>{t('history.diff.status')}</span>
          <span className={styles.before}>{status(before)}</span>
          <span className={styles.arrow} aria-hidden="true">→</span>
          <span className={styles.after}>{status(after)}</span>
        </p>
      )}
      <TextDiff before={str(before, 'content')} after={str(after, 'content')} />
    </div>
  )
}
