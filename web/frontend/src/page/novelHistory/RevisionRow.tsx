import { useId, useState } from 'react'
import { ChevronRight, RotateCcw } from 'lucide-react'
import type { Revision, RevisionSummary } from '../../api'
import { api, errorKey } from '../../apiClient'
import Icon from '../../components/icon/Icon'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import ActorBadge from './ActorBadge'
import { canRestore, describeRevision, timeLabel } from './describe'
import RevisionDiff from './diffs/RevisionDiff'
import styles from './novel-history-page.module.css'

type DetailState =
  | { kind: 'closed' }
  | { kind: 'loading' }
  | { kind: 'error', key: TranslationKey }
  | { kind: 'ready', revision: Revision }

interface RevisionRowProps {
  revision: RevisionSummary
  // inside an AI session group the token is already in the group's header
  inSession: boolean
  characterNames: Map<string, string>
  // volume and chapter titles of the current manuscript, by id
  tocNames: Map<string, string>
  onRestore: (revision: RevisionSummary) => void
}

// RevisionRow is one change in the history: who, what, when; it expands
// to the diff (fetched on first open) and offers "restore to before this".
export default function RevisionRow({ revision, inSession, characterNames, tocNames, onRestore }: RevisionRowProps) {
  const { t, locale } = useI18n()
  const detailsId = useId()
  const [detail, setDetail] = useState<DetailState>({ kind: 'closed' })
  // the fetched revision stays cached while the row is collapsed
  const [cached, setCached] = useState<Revision | null>(null)
  const open = detail.kind !== 'closed'

  async function fetchDetail() {
    setDetail({ kind: 'loading' })
    try {
      const response = await api.getRevision(revision.novelId, revision.id)
      setCached(response.data)
      setDetail({ kind: 'ready', revision: response.data })
    } catch (error: unknown) {
      setDetail({ kind: 'error', key: errorKey(error) })
    }
  }

  function toggle() {
    if (open) setDetail({ kind: 'closed' })
    else if (cached && cached.updatedAt === revision.updatedAt) setDetail({ kind: 'ready', revision: cached })
    else void fetchDetail()
  }

  const sentence = describeRevision(revision, t)

  return (
    <li className={`${styles.row} ${open ? styles.rowOpen : ''}`}>
      <div className={styles.rowMain}>
        {!inSession && <ActorBadge revision={revision} />}
        <button
          type="button"
          className={styles.rowToggle}
          onClick={toggle}
          aria-expanded={open}
          aria-controls={detailsId}
        >
          <Icon icon={ChevronRight} size={14} className={`${styles.chevron} ${open ? styles.chevronOpen : ''}`} />
          <span className={styles.sentence}>{sentence}</span>
        </button>
        <time className={styles.time} dateTime={revision.updatedAt}>{timeLabel(revision, locale, t)}</time>
        {canRestore(revision) && (
          <button
            type="button"
            className={styles.restoreButton}
            onClick={() => onRestore(revision)}
            aria-label={t('history.restore.buttonLabel', { what: sentence })}
          >
            <Icon icon={RotateCcw} size={14} />
            {t('history.restore.button')}
          </button>
        )}
        {!canRestore(revision) && (
          // keeps the times of all rows in one column
          <span className={`${styles.restoreButton} ${styles.restoreSpacer}`} aria-hidden="true">
            <Icon icon={RotateCcw} size={14} />
            {t('history.restore.button')}
          </span>
        )}
      </div>

      <div id={detailsId} className={styles.details} hidden={!open}>
        {detail.kind === 'loading' && <p className={styles.detailMessage} role="status">{t('common.loading')}</p>}
        {detail.kind === 'error' && (
          <p className={styles.detailError} role="alert">
            {t(detail.key)}{' '}
            <button type="button" className={styles.linkButton} onClick={() => void fetchDetail()}>
              {t('history.retry')}
            </button>
          </p>
        )}
        {detail.kind === 'ready' && <RevisionDiff revision={detail.revision} characterNames={characterNames} tocNames={tocNames} />}
      </div>
    </li>
  )
}
