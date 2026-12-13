import { useEffect, useState, type ReactNode } from 'react'
import { Link } from 'react-router-dom'
import type { AuthorStats, ContinueReadingItem, ReaderStats, UserStats } from '../../api'
import { api, errorKey } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import NovelCover from '../../components/cover/NovelCover'
import { formatCompact, formatDay, formatNumber } from '../../i18n/format'
import type { TranslationKey } from '../../i18n/types'
import { useI18n } from '../../i18n/useI18n'
import DailyBarChart from './DailyBarChart'
import styles from './home-page.module.css'

// the length of the daily charts
const statsDays = 30

type Result =
  | { status: 'ready', stats: UserStats }
  | { status: 'failed', error: TranslationKey }

export default function HomePage() {
  const { t } = useI18n()
  const { user, isAuthor } = useAuth()
  const [result, setResult] = useState<{ author: boolean, value: Result } | null>(null)

  // reload when the author area is turned on or off, so the author block
  // follows it
  useEffect(() => {
    let cancelled = false
    api.getMyStats(statsDays)
      .then((response) => {
        if (!cancelled) setResult({ author: isAuthor, value: { status: 'ready', stats: response.data } })
      })
      .catch((error: unknown) => {
        if (!cancelled) setResult({ author: isAuthor, value: { status: 'failed', error: errorKey(error) } })
      })
    return () => {
      cancelled = true
    }
  }, [isAuthor])

  const current = result?.author === isAuthor ? result.value : null

  return (
    <div className={styles.page}>
      <header className={styles.banner}>
        <p className={styles.kicker}>{t('home.kicker')}</p>
        {user && <p className={styles.greeting}>{t('home.greeting', { name: user.displayName })}</p>}
        <h2 className={styles.title}>{t('home.title')}</h2>
        <p className={styles.subtitle}>{t('home.subtitle')}</p>
      </header>

      {!current && <p className={styles.message} role="status">{t('common.loading')}</p>}
      {current?.status === 'failed' && <p className={styles.error} role="alert">{t(current.error)}</p>}
      {current?.status === 'ready' && (
        <>
          {current.stats.reader.continueReading.length > 0 && <ContinueReading items={current.stats.reader.continueReading} />}
          <ReaderSection stats={current.stats.reader} />
          {isAuthor && current.stats.author && <AuthorSection stats={current.stats.author} />}
        </>
      )}

      {/* a reader is invited to open the author area */}
      {!isAuthor && (
        <Link to="/settings" className={styles.invite}>
          <span className={styles.inviteKicker}>{t('home.authorKicker')}</span>
          <span className={styles.inviteTitle}>{t('home.authorInviteTitle')}</span>
          <span className={styles.inviteBody}>{t('home.authorInviteBody')}</span>
        </Link>
      )}
    </div>
  )
}

function ContinueReading({ items }: { items: ContinueReadingItem[] }) {
  const { t } = useI18n()
  return (
    <section className={styles.section} aria-labelledby="home-continue">
      <h3 id="home-continue" className={styles.sectionTitle}>{t('home.continue.title')}</h3>
      <ul className={styles.continueGrid}>
        {items.map((item) => <ContinueCard key={item.novelId} item={item} />)}
      </ul>
    </section>
  )
}

function ContinueCard({ item }: { item: ContinueReadingItem }) {
  const { t, locale } = useI18n()
  const novelPath = `/read/${encodeURIComponent(item.novelId)}`
  const target = item.nextChapterId ?? item.lastChapterId
  const percent = item.publishedChapterCount > 0 ? Math.min(100, Math.round((item.chaptersRead / item.publishedChapterCount) * 100)) : 0
  return (
    <li className={styles.continueCard}>
      <Link to={novelPath} className={styles.continueCover} tabIndex={-1} aria-hidden="true">
        <NovelCover
          novel={{ id: item.novelId, title: item.title, hasCover: item.hasCover, coverUpdatedAt: item.coverUpdatedAt }}
          size="xs"
          source="public"
        />
      </Link>
      <div className={styles.continueBody}>
        <Link to={novelPath} className={styles.continueTitle}>{item.title}</Link>
        <p className={styles.continueAuthor}>{t('home.continue.author', { name: item.authorName })}</p>
        {item.lastChapterTitle && (
          <p className={styles.continueLast}>{t('home.continue.lastRead', { title: item.lastChapterTitle })}</p>
        )}
        <div
          className={styles.progress}
          role="progressbar"
          aria-label={t('home.continue.progressLabel', { title: item.title })}
          aria-valuemin={0}
          aria-valuemax={item.publishedChapterCount}
          aria-valuenow={Math.min(item.chaptersRead, item.publishedChapterCount)}
        >
          <span className={styles.progressFill} style={{ width: `${percent}%` }} />
        </div>
        <div className={styles.continueFooter}>
          <span className={styles.continueCount}>
            {t('home.continue.progress', {
              read: formatNumber(item.chaptersRead, locale),
              total: formatNumber(item.publishedChapterCount, locale),
            })}
          </span>
          <Link to={`${novelPath}/${encodeURIComponent(target)}`} className={styles.continueAction}>
            {item.nextChapterId ? t('home.continue.next') : t('home.continue.again')}
          </Link>
        </div>
      </div>
    </li>
  )
}

interface TileProps {
  label: string
  value: string
  // the full number when value is shortened
  title?: string
  sub?: ReactNode
  to?: string
  linkLabel?: string
}

function Tile({ label, value, title, sub, to, linkLabel }: TileProps) {
  const body = (
    <>
      <span className={styles.tileLabel}>{label}</span>
      <span className={styles.tileValue} title={title}>{value}</span>
      {sub && <span className={styles.tileSub}>{sub}</span>}
    </>
  )
  if (to) {
    return <li><Link to={to} className={`${styles.tile} ${styles.tileLink}`} aria-label={linkLabel}>{body}</Link></li>
  }
  return <li className={styles.tile}>{body}</li>
}

function ReaderSection({ stats }: { stats: ReaderStats }) {
  const { t, locale } = useI18n()
  const n = (v: number) => formatNumber(v, locale)
  return (
    <section className={styles.section} aria-labelledby="home-reader">
      <h3 id="home-reader" className={styles.sectionTitle}>{t('home.reader.title')}</h3>
      {stats.chaptersRead === 0 && (
        <p className={styles.empty}>
          {t('home.reader.empty')} <Link to="/explore" className={styles.emptyLink}>{t('home.reader.emptyAction')}</Link>
        </p>
      )}
      <ul className={styles.tiles}>
        <Tile label={t('home.reader.novels')} value={n(stats.novelsRead)} />
        <Tile label={t('home.reader.chapters')} value={n(stats.chaptersRead)} />
        <Tile label={t('home.reader.words')} value={formatCompact(stats.wordsRead, locale)} title={n(stats.wordsRead)} />
        <Tile
          label={t('home.reader.streak')}
          value={t('home.streakDays', { count: n(stats.currentStreak) })}
          sub={t('home.reader.streakSub', { longest: n(stats.longestStreak), days: n(stats.readingDays) })}
        />
      </ul>
      <DailyBarChart
        id="home-reading-chart"
        title={t('home.reader.chart', { days: stats.daily.length })}
        bars={stats.daily.map((d) => ({ date: d.date, value: d.wordsRead, extra: d.chaptersRead }))}
        tip={(bar) => t('home.chart.tipRead', { date: formatDay(bar.date, locale), count: n(bar.value), chapters: n(bar.extra ?? 0) })}
        extraLabel={t('home.chart.tableChapters')}
      />
    </section>
  )
}

function AuthorSection({ stats }: { stats: AuthorStats }) {
  const { t, locale } = useI18n()
  const n = (v: number) => formatNumber(v, locale)
  const c = (v: number) => formatCompact(v, locale)
  return (
    <section className={styles.section} aria-labelledby="home-author">
      <h3 id="home-author" className={styles.sectionTitle}>{t('home.author.title')}</h3>
      {stats.novelCount === 0 && (
        <p className={styles.empty}>
          {t('home.author.empty')} <Link to="/works" className={styles.emptyLink}>{t('home.author.emptyAction')}</Link>
        </p>
      )}
      <ul className={styles.tiles}>
        <Tile label={t('home.author.totalWords')} value={c(stats.totalWords)} title={n(stats.totalWords)}
          sub={t('home.author.totalWordsSub', { count: c(stats.publishedWords) })} />
        <Tile label={t('home.author.today')} value={n(stats.wordsWrittenToday)}
          sub={t('home.author.todaySub', { week: c(stats.wordsWrittenThisWeek), month: c(stats.wordsWrittenThisMonth) })} />
        <Tile label={t('home.author.streak')} value={t('home.streakDays', { count: n(stats.currentStreak) })}
          sub={t('home.longest', { count: n(stats.longestStreak) })} />
        <Tile label={t('home.author.works')} value={n(stats.novelCount)}
          sub={t('home.author.worksSub', { count: n(stats.listedNovelCount) })} />
        <Tile label={t('home.author.chapters')} value={n(stats.chapterCount)}
          sub={t('home.author.chaptersSub', { count: n(stats.publishedChapterCount) })} />
        <Tile label={t('home.author.readers')} value={n(stats.readers.uniqueReaders)}
          sub={t('home.author.readersSub', { count: n(stats.readers.chapterReads) })} />
        <Tile label={t('home.author.review')} value={n(stats.review.pending)}
          sub={t('home.author.reviewSub', { rejected: n(stats.review.rejected), approved: n(stats.review.approved) })}
          to="/works"
          linkLabel={t('home.author.reviewLink', { pending: n(stats.review.pending), rejected: n(stats.review.rejected), approved: n(stats.review.approved) })} />
      </ul>
      <div className={styles.authorGrid}>
        <DailyBarChart
          id="home-writing-chart"
          title={t('home.author.chart', { days: stats.daily.length })}
          bars={stats.daily.map((d) => ({ date: d.date, value: d.wordsWritten }))}
          tip={(bar) => t('home.chart.tipWritten', { date: formatDay(bar.date, locale), count: n(bar.value) })}
        />
        <div className={styles.topCard}>
          <h4 className={styles.topTitle}>{t('home.author.top')}</h4>
          {stats.topNovels.length === 0 ? (
            <p className={styles.topEmpty}>{t('home.author.topEmpty')}</p>
          ) : (
            <ol className={styles.topList}>
              {stats.topNovels.map((novel) => (
                <li key={novel.novelId} className={styles.topItem}>
                  <Link to={`/read/${encodeURIComponent(novel.novelId)}`} className={styles.topName}>{novel.title}</Link>
                  <span className={styles.topMeta}>
                    {t('home.author.topMeta', { readers: n(novel.readers), reads: n(novel.chapterReads) })}
                  </span>
                </li>
              ))}
            </ol>
          )}
        </div>
      </div>
      <p className={styles.note}>{t('home.author.aiNote')}</p>
    </section>
  )
}
