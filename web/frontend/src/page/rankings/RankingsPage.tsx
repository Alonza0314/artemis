import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Medal, Trophy } from 'lucide-react'
import type { LevelTrack, RankingPage } from '../../api'
import { api, errorKey } from '../../apiClient'
import EmptyState from '../../components/emptyState/EmptyState'
import LevelBadge from '../../components/moonLevel/LevelBadge'
import PageHeader from '../../components/pageHeader/PageHeader'
import Pager from '../../components/pager/Pager'
import { formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import styles from './rankings-page.module.css'

const pageSize = 50

type Result =
  | { key: string, status: 'ready', data: RankingPage }
  | { key: string, status: 'failed', error: TranslationKey }

interface RankingsPageProps {
  track: LevelTrack
}

// 排行區: the author ranking (pen names, linked to the author page) and the
// reader ranking (display names), by level points. A row is the rank, the
// name and the level, nothing else: never a username. The page lives in
// the URL, so going back keeps it.
export default function RankingsPage({ track }: RankingsPageProps) {
  const { t, locale } = useI18n()
  const [params, setParams] = useSearchParams()
  const page = Math.max(1, Number.parseInt(params.get('page') ?? '1', 10) || 1)
  const [result, setResult] = useState<Result | null>(null)
  const key = `${track}|${page}`
  const area = track === 'author' ? 'authors' : 'readers'

  useEffect(() => {
    let cancelled = false
    const load = track === 'author' ? api.getAuthorRanking(page, pageSize) : api.getReaderRanking(page, pageSize)
    load
      .then((response) => {
        if (!cancelled) setResult({ key, status: 'ready', data: response.data })
      })
      .catch((error: unknown) => {
        if (!cancelled) setResult({ key, status: 'failed', error: errorKey(error) })
      })
    return () => {
      cancelled = true
    }
  }, [key, track, page])

  const current = result?.key === key ? result : null
  const data = current?.status === 'ready' ? current.data : null

  return (
    <div className={styles.page}>
      <PageHeader title={t(`rankings.${area}.title`)} description={t(`rankings.${area}.body`)} />

      {!current && <p className={styles.message} role="status">{t('common.loading')}</p>}
      {current?.status === 'failed' && <p className={styles.error} role="alert">{t(current.error)}</p>}

      {data && (
        <div className={styles.me}>
          <span className={styles.meText}>
            {data.me.rank !== undefined
              ? t('rankings.myRank', { rank: formatNumber(data.me.rank, locale) })
              : t('rankings.notRanked')}
          </span>
          {/* the own level, unless there is nothing on this track yet */}
          {(data.me.rank !== undefined || data.me.level.points > 0) && <LevelBadge level={data.me.level} track={track} />}
        </div>
      )}

      {data && data.items.length === 0 && (
        <EmptyState
          icon={track === 'author' ? Trophy : Medal}
          title={t(`rankings.${area}.emptyTitle`)}
          description={t(`rankings.${area}.emptyBody`)}
        />
      )}

      {data && data.items.length > 0 && (
        <>
          <ol className={styles.list} aria-label={t(`rankings.${area}.title`)}>
            {data.items.map((entry, index) => {
              const name = entry.name || t('common.unnamedMember')
              return (
                <li
                  key={`${entry.rank}-${index}`}
                  className={`${styles.row} ${entry.authorId ? styles.linked : ''} ${entry.isMe ? styles.mine : ''} ${entry.rank <= 3 ? styles.top : ''}`}
                  aria-current={entry.isMe ? 'true' : undefined}
                >
                  <span className={styles.rank}>
                    <span className={styles.srOnly}>{t('rankings.rank')} </span>
                    {formatNumber(entry.rank, locale)}
                  </span>
                  <span className={`${styles.name} ${entry.name ? '' : styles.unnamed}`}>
                    {entry.authorId
                      ? <Link to={`/authors/${encodeURIComponent(entry.authorId)}`}>{name}</Link>
                      : name}
                    {entry.isMe && <span className={styles.srOnly}> ({t('rankings.me')})</span>}
                  </span>
                  <LevelBadge level={entry.level} track={track} className={styles.level} />
                </li>
              )
            })}
          </ol>
          <Pager
            page={{
              items: [],
              page: data.page,
              pages: Math.max(1, Math.ceil(data.total / data.pageSize)),
              from: (data.page - 1) * data.pageSize + 1,
              to: (data.page - 1) * data.pageSize + data.items.length,
            }}
            total={data.total}
            onChange={(next) => {
              const nextParams = new URLSearchParams(params)
              if (next > 1) nextParams.set('page', String(next))
              else nextParams.delete('page')
              setParams(nextParams)
              window.scrollTo({ top: 0 })
            }}
          />
        </>
      )}
    </div>
  )
}
