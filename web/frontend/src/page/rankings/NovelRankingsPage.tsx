import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { BookHeart, Star } from 'lucide-react'
import type { NovelRankingBoard, NovelRankingPage } from '../../api'
import { api, errorKey } from '../../apiClient'
import NovelCover from '../../components/cover/NovelCover'
import EmptyState from '../../components/emptyState/EmptyState'
import PageHeader from '../../components/pageHeader/PageHeader'
import Pager from '../../components/pager/Pager'
import Icon from '../../components/icon/Icon'
import { formatAverage } from '../../components/rating/formatAverage'
import { formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import styles from './novel-rankings-page.module.css'

const pageSize = 50

// the boards of 書月榜 in tab order; a new board gets its tab here, its
// texts under rankings.novels.<board> and a case in the API
const boards: NovelRankingBoard[] = ['readers', 'rating']

function boardOf(value: string | null): NovelRankingBoard {
  return boards.find((board) => board === value) ?? boards[0]
}

type Result =
  | { key: string, status: 'ready', data: NovelRankingPage }
  | { key: string, status: 'failed', error: TranslationKey }

// 書月榜 (the novel ranking): one tab per board, 最多人讀 (most readers) and
// 評分最高 (highest rated). A row is the rank, the cover, the title, the author's
// public name (never a username) and the board's value; the whole row opens
// the novel. The board and the page live in the URL, so going back keeps
// them.
export default function NovelRankingsPage() {
  const { t, locale } = useI18n()
  const [params, setParams] = useSearchParams()
  const board = boardOf(params.get('board'))
  const page = Math.max(1, Number.parseInt(params.get('page') ?? '1', 10) || 1)
  const [result, setResult] = useState<Result | null>(null)
  const key = `${board}|${page}`

  useEffect(() => {
    let cancelled = false
    api.getNovelRanking(board, page, pageSize)
      .then((response) => {
        if (!cancelled) setResult({ key, status: 'ready', data: response.data })
      })
      .catch((error: unknown) => {
        if (!cancelled) setResult({ key, status: 'failed', error: errorKey(error) })
      })
    return () => {
      cancelled = true
    }
  }, [key, board, page])

  const current = result?.key === key ? result : null
  const data = current?.status === 'ready' ? current.data : null

  return (
    <div className={styles.page}>
      <PageHeader title={t('rankings.novels.title')} description={t('rankings.novels.body')} />

      <nav className={styles.tabs} aria-label={t('rankings.novels.boards')}>
        {boards.map((b) => (
          <Link
            key={b}
            to={`/rankings/novels?board=${b}`}
            className={`${styles.tab} ${b === board ? styles.tabActive : ''}`}
            aria-current={b === board ? 'page' : undefined}
          >
            {t(`rankings.novels.${b}.tab`)}
          </Link>
        ))}
      </nav>
      <p className={styles.boardBody}>{t(`rankings.novels.${board}.body`)}</p>

      {!current && <p className={styles.message} role="status">{t('common.loading')}</p>}
      {current?.status === 'failed' && <p className={styles.error} role="alert">{t(current.error)}</p>}

      {data && data.items.length === 0 && (
        <EmptyState
          icon={BookHeart}
          title={t(`rankings.novels.${board}.emptyTitle`)}
          description={t(`rankings.novels.${board}.emptyBody`)}
        />
      )}

      {data && data.items.length > 0 && (
        <>
          <ol className={styles.list} aria-label={t(`rankings.novels.${board}.tab`)}>
            {data.items.map((entry) => (
              <li key={entry.novelId} className={`${styles.row} ${entry.rank <= 3 ? styles.top : ''}`}>
                <span className={styles.rank}>
                  <span className={styles.srOnly}>{t('rankings.rank')} </span>
                  {formatNumber(entry.rank, locale)}
                </span>
                <NovelCover
                  novel={{ id: entry.novelId, title: entry.title, hasCover: entry.hasCover, coverUpdatedAt: entry.coverUpdatedAt }}
                  size="xs"
                  className={styles.cover}
                  source="public"
                />
                <Link to={`/read/${encodeURIComponent(entry.novelId)}`} className={styles.title}>{entry.title}</Link>
                <span className={`${styles.author} ${entry.authorName ? '' : styles.unnamed}`}>
                  {t('rankings.novels.author', { name: entry.authorName || t('common.unnamedMember') })}
                </span>
                <span className={styles.value}>
                  {board === 'rating'
                    ? (
                        <>
                          <Icon icon={Star} size={14} className={styles.star} />
                          {t('rankings.novels.rating.value', { average: formatAverage(entry.ratingAverage, locale), count: formatNumber(entry.ratingCount, locale) })}
                        </>
                      )
                    : t('rankings.novels.readers.value', { count: formatNumber(entry.readerCount, locale) })}
                </span>
              </li>
            ))}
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
