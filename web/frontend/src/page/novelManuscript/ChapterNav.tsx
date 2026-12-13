import { useI18n } from '../../i18n/useI18n'
import Icon from './icons'
import styles from './chapter-editor.module.css'

export interface NavTarget {
  id: string
  label: string
}

interface ChapterNavProps {
  prev?: NavTarget
  next?: NavTarget
  onNavigate: (chapterId: string) => void
  className?: string
}

// ChapterNav: previous / next chapter in reading order, across volumes
export default function ChapterNav({ prev, next, onNavigate, className }: ChapterNavProps) {
  const { t } = useI18n()
  if (!prev && !next) return null
  return (
    <nav className={`${styles.nav} ${className ?? ''}`} aria-label={t('manuscript.nav.label')}>
      {prev ? (
        <button
          type="button"
          className={styles.navButton}
          onClick={() => onNavigate(prev.id)}
          aria-label={t('manuscript.nav.prevLabel', { title: prev.label })}
          title={prev.label}
        >
          <Icon name="prev" size={15} />
          <span className={styles.navText}>{t('manuscript.nav.prev')}</span>
        </button>
      ) : <span />}
      {next && (
        <button
          type="button"
          className={styles.navButton}
          onClick={() => onNavigate(next.id)}
          aria-label={t('manuscript.nav.nextLabel', { title: next.label })}
          title={next.label}
        >
          <span className={styles.navText}>{t('manuscript.nav.next')}</span>
          <Icon name="next" size={15} />
        </button>
      )}
    </nav>
  )
}
