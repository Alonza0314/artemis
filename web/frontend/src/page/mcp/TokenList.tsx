import type { AiToken } from '../../api'
import Badge from '../../components/badge/Badge'
import { formatDate } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import { formatDateTime } from './tokens'
import styles from './mcp-page.module.css'

interface TokenListProps {
  tokens: AiToken[]
  // novel titles by id (novels that no longer exist are missing)
  novelTitles: Map<string, string>
  // when the list was loaded, to tell expired tokens
  now: number
  onRevoke: (token: AiToken) => void
}

// TokenList shows my AI tokens as cards: name, prefix, scope, dates, revoke
export default function TokenList({ tokens, novelTitles, now, onRevoke }: TokenListProps) {
  const { t, locale } = useI18n()

  if (tokens.length === 0) {
    return <p className={styles.noTokens}>{t('mcp.tokens.empty')}</p>
  }

  function scopeText(token: AiToken): string {
    if (token.allNovels) return t('mcp.tokens.allNovels')
    const names = token.novelIds
      .map((id) => novelTitles.get(id))
      .filter((title): title is string => title !== undefined)
      .map((title) => t('mcp.tokens.novelName', { title }))
    const missing = token.novelIds.length - names.length
    const parts = [...names]
    if (missing > 0) parts.push(t('mcp.tokens.missingNovels', { count: missing }))
    return parts.join(t('mcp.tokens.separator'))
  }

  return (
    <ul className={styles.tokenList}>
      {tokens.map((token) => {
        const expired = token.expiresAt !== undefined && Date.parse(token.expiresAt) <= now
        return (
          <li key={token.id} className={`${styles.token} ${expired ? styles.tokenExpired : ''}`}>
            <div className={styles.tokenHead}>
              <div className={styles.tokenName}>
                <span className={styles.tokenTitle}>{token.name}</span>
                <code className={styles.prefix}>{t('mcp.tokens.prefix', { prefix: token.prefix })}</code>
                {expired && <Badge tone="danger">{t('mcp.tokens.expired')}</Badge>}
              </div>
              <button
                type="button"
                className={styles.revokeButton}
                onClick={() => onRevoke(token)}
                aria-label={t('mcp.tokens.revokeLabel', { name: token.name })}
              >
                {t('mcp.tokens.revoke')}
              </button>
            </div>
            <dl className={styles.tokenFacts}>
              <div>
                <dt>{t('mcp.tokens.scope')}</dt>
                <dd>{scopeText(token)}</dd>
              </div>
              <div>
                <dt>{t('mcp.tokens.created')}</dt>
                <dd>{formatDate(token.createdAt, locale)}</dd>
              </div>
              <div>
                <dt>{t('mcp.tokens.expires')}</dt>
                <dd>{token.expiresAt ? formatDate(token.expiresAt, locale) : t('mcp.tokens.never')}</dd>
              </div>
              <div>
                <dt>{t('mcp.tokens.lastUsed')}</dt>
                <dd>{token.lastUsedAt ? formatDateTime(token.lastUsedAt, locale) : t('mcp.tokens.neverUsed')}</dd>
              </div>
            </dl>
          </li>
        )
      })}
    </ul>
  )
}
