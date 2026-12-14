import { Undo2 } from 'lucide-react'
import type { RevisionSummary } from '../../api'
import AiBadge from '../../components/aiBadge/AiBadge'
import Icon from '../../components/icon/Icon'
import { useI18n } from '../../i18n/useI18n'
import { timeLabel } from './describe'
import RevisionRow from './RevisionRow'
import styles from './novel-history-page.module.css'

interface SessionGroupProps {
  sessionId: string
  tokenName: string
  // newest first
  revisions: RevisionSummary[]
  characterNames: Map<string, string>
  // volume and chapter titles of the current manuscript, by id
  tocNames: Map<string, string>
  onRestore: (revision: RevisionSummary) => void
  onUndoSession: (sessionId: string, tokenName: string, count: number) => void
}

// SessionGroup is one AI session: its consecutive revisions under a header
// with the token, the time range and "undo this AI session"
export default function SessionGroup({
  sessionId,
  tokenName,
  revisions,
  characterNames,
  tocNames,
  onRestore,
  onUndoSession,
}: SessionGroupProps) {
  const { t, locale } = useI18n()
  const oldest = revisions[revisions.length - 1]
  const newest = revisions[0]
  const range = timeLabel({ createdAt: oldest.createdAt, updatedAt: newest.updatedAt }, locale, t)
  const name = tokenName.trim() || t('history.session.unnamed')

  return (
    <li className={styles.session}>
      <div className={styles.sessionHead}>
        <AiBadge />
        <div className={styles.sessionText}>
          <p className={styles.sessionTitle}>{t('history.session.title', { name })}</p>
          <p className={styles.sessionMeta}>
            {t('history.session.meta', { time: range, count: revisions.length })}
          </p>
        </div>
        <button
          type="button"
          className={styles.undoButton}
          onClick={() => onUndoSession(sessionId, name, revisions.length)}
        >
          <Icon icon={Undo2} size={14} />
          {t('history.session.undo')}
        </button>
      </div>
      <ul className={styles.sessionRows}>
        {revisions.map((revision) => (
          <RevisionRow
            key={revision.id}
            revision={revision}
            inSession
            characterNames={characterNames}
            tocNames={tocNames}
            onRestore={onRestore}
          />
        ))}
      </ul>
    </li>
  )
}
