import type { RevisionSummary } from '../../api'
import { useI18n } from '../../i18n/useI18n'
import styles from './novel-history-page.module.css'

// ActorBadge: who made a change, 作者 or "AI · token name"
export default function ActorBadge({ revision }: { revision: RevisionSummary }) {
  const { t } = useI18n()
  if (revision.actor.kind === 'ai') {
    const name = revision.actor.tokenName?.trim()
    return (
      <span className={`${styles.actor} ${styles.actorAi}`}>
        {name ? t('history.actor.aiWithToken', { name }) : t('history.actor.ai')}
      </span>
    )
  }
  return <span className={styles.actor}>{t('history.actor.author')}</span>
}
