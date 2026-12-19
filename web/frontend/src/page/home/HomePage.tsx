import { useEffect, useState, type ReactNode } from 'react'
import { Link } from 'react-router-dom'
import {
  BookOpen,
  BookOpenText,
  CalendarCheck,
  ClipboardCheck,
  Compass,
  FileText,
  Library,
  PenLine,
  Plus,
  Type,
  Users,
} from 'lucide-react'
import type { AuthorStats, ContinueReadingItem, ReaderStats, UserStats } from '../../api'
import { api, errorKey } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import { buttonClassName } from '../../components/button/buttonClass'
import Card from '../../components/card/Card'
import NovelCover from '../../components/cover/NovelCover'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
import PageHeader from '../../components/pageHeader/PageHeader'
import StatGrid from '../../components/statTile/StatGrid'
import StatTile from '../../components/statTile/StatTile'
import { formatCompact, formatDay, formatLongDate, formatNumber } from '../../i18n/format'
import type { TranslationKey } from '../../i18n/types'
import { useI18n } from '../../i18n/useI18n'
import { chapterPath, positionSettled } from '../../reader/position'
import type { WorksLocationState } from '../works/WorksPage'
import DailyBarChart from './DailyBarChart'
import styles from './home-page.module.css'

// the length of the daily charts
const statsDays = 30

type Result =
  | { status: 'ready', stats: UserStats }
  | { status: 'failed', error: TranslationKey }

function greetingKey(hour: number): TranslationKey {
  if (hour >= 5 && hour < 12) return 'home.greetingMorning'
  if (hour >= 12 && hour < 18) return 'home.greetingAfternoon'
  return 'home.greetingEvening'
}

// HomePage is the signed-in dashboard: a greeting with the main action,
// continue reading, and the reading (and, for authors, writing) statistics.
export default function HomePage() {
  const { t, locale } = useI18n()
  const { user, isAuthor } = useAuth()
  const [result, setResult] = useState<{ author: boolean, value: Result } | null>(null)
  const [now] = useState(() => new Date())

  // reload when the author area is turned on or off, so the author block
  // follows it
  useEffect(() => {
    let cancelled = false
    // after the save of a chapter just left, so 繼續閱讀 points there
    positionSettled()
      .then(() => api.getMyStats(statsDays))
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
  const createState: WorksLocationState = { create: true }

  return (
    <div className={styles.page}>
      <PageHeader
        title={t(greetingKey(now.getHours()), { name: user?.displayName ?? '' })}
        description={formatLongDate(now, locale)}
        actions={isAuthor ? (
          <Link to="/works" state={createState} className={buttonClassName()}>
            <Icon icon={Plus} />
            {t('home.newNovel')}
          </Link>
        ) : (
          <Link to="/explore" className={buttonClassName()}>
            <Icon icon={Compass} />
            {t('sidebar.nav.explore')}
          </Link>
        )}
      />

      {!current && <p className={styles.message} role="status">{t('common.loading')}</p>}
      {current?.status === 'failed' && <p className={styles.error} role="alert">{t(current.error)}</p>}
      {current?.status === 'ready' && (
        <>
          {current.stats.reader.continueReading.length > 0 && <ContinueReading items={current.stats.reader.continueReading} />}
          {isAuthor && current.stats.author && <AuthorSection stats={current.stats.author} />}
          <ReaderSection stats={current.stats.reader} />
        </>
      )}

      {/* a reader is invited to open the author area */}
      {!isAuthor && (
        <section className={styles.invite} aria-labelledby="home-invite">
          <span className={styles.inviteIcon}><Icon icon={PenLine} /></span>
          <div className={styles.inviteText}>
            <h2 id="home-invite" className={styles.inviteTitle}>{t('home.authorInviteTitle')}</h2>
            <p className={styles.inviteBody}>{t('home.authorInviteBody')}</p>
          </div>
          <Link to="/settings" className={buttonClassName({ variant: 'secondary', size: 'sm' })}>{t('home.authorInviteAction')}</Link>
        </section>
      )}
    </div>
  )
}

function SectionHeader({ id, title, action }: { id: string, title: string, action?: ReactNode }) {
  return (
    <div className={styles.sectionHeader}>
      <h2 id={id} className={styles.sectionTitle}>{title}</h2>
      {action}
    </div>
  )
}

function ContinueReading({ items }: { items: ContinueReadingItem[] }) {
  const { t } = useI18n()
  return (
    <section className={styles.section} aria-labelledby="home-continue">
      <SectionHeader id="home-continue" title={t('home.continue.title')} />
      <ul className={styles.continueGrid}>
        {items.map((item) => <ContinueCard key={item.novelId} item={item} />)}
      </ul>
    </section>
  )
}

function ContinueCard({ item }: { item: ContinueReadingItem }) {
  const { t, locale } = useI18n()
  const novelPath = `/read/${encodeURIComponent(item.novelId)}`
  // 繼續閱讀 opens where the reader left off; with nowhere left to go, the
  // last read chapter
  const target = item.resumeChapterId
    ? chapterPath(item.novelId, item.resumeChapterId, item.resumeProgress)
    : chapterPath(item.novelId, item.lastChapterId)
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
        <p className={styles.continueMeta}>{t('home.continue.author', { name: item.authorName || t('common.unnamedMember') })}</p>
        {item.lastChapterTitle && (
          <p className={styles.continueMeta}>{t('home.continue.lastRead', { title: item.lastChapterTitle })}</p>
        )}
        <div className={styles.progressRow}>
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
          <span className={styles.continueCount}>
            {t('home.continue.progress', {
              read: formatNumber(item.chaptersRead, locale),
              total: formatNumber(item.publishedChapterCount, locale),
            })}
          </span>
        </div>
        <Link to={target} className={`${buttonClassName({ variant: 'secondary', size: 'sm' })} ${styles.continueAction}`}>
          {item.resumeChapterId ? t('home.continue.resume') : t('home.continue.again')}
        </Link>
      </div>
    </li>
  )
}

function ReaderSection({ stats }: { stats: ReaderStats }) {
  const { t, locale } = useI18n()
  const n = (v: number) => formatNumber(v, locale)
  return (
    <section className={styles.section} aria-labelledby="home-reader">
      <SectionHeader id="home-reader" title={t('home.reader.title')} />
      {stats.chaptersRead === 0 && (
        <p className={styles.notice}>
          {t('home.reader.empty')} <Link to="/explore" className={styles.noticeLink}>{t('home.reader.emptyAction')}</Link>
        </p>
      )}
      <StatGrid>
        <StatTile icon={BookOpen} label={t('home.reader.novels')} value={n(stats.novelsRead)} />
        <StatTile icon={FileText} label={t('home.reader.chapters')} value={n(stats.chaptersRead)} />
        <StatTile icon={Type} label={t('home.reader.words')} value={formatCompact(stats.wordsRead, locale)} title={n(stats.wordsRead)} />
        <StatTile
          icon={CalendarCheck}
          label={t('home.reader.streak')}
          value={t('home.streakDays', { count: n(stats.currentStreak) })}
          sub={t('home.reader.streakSub', { longest: n(stats.longestStreak), days: n(stats.readingDays) })}
        />
      </StatGrid>
      <div className={styles.chartRow}>
        <DailyBarChart
          id="home-reading-chart"
          title={t('home.reader.chart', { days: stats.daily.length })}
          bars={stats.daily.map((d) => ({ date: d.date, value: d.wordsRead, extra: d.chaptersRead }))}
          tip={(bar) => t('home.chart.tipRead', { date: formatDay(bar.date, locale), count: n(bar.value), chapters: n(bar.extra ?? 0) })}
          extraLabel={t('home.chart.tableChapters')}
        />
      </div>
    </section>
  )
}

function AuthorSection({ stats }: { stats: AuthorStats }) {
  const { t, locale } = useI18n()
  const n = (v: number) => formatNumber(v, locale)
  const c = (v: number) => formatCompact(v, locale)
  return (
    <section className={styles.section} aria-labelledby="home-author">
      <SectionHeader id="home-author" title={t('home.author.title')} />
      {stats.novelCount === 0 && (
        <p className={styles.notice}>
          {t('home.author.empty')} <Link to="/works" className={styles.noticeLink}>{t('home.author.emptyAction')}</Link>
        </p>
      )}
      <StatGrid minTileWidth={140}>
        <StatTile icon={Type} label={t('home.author.totalWords')} value={c(stats.totalWords)} title={n(stats.totalWords)}
          sub={t('home.author.totalWordsSub', { count: c(stats.publishedWords) })} />
        <StatTile icon={PenLine} label={t('home.author.today')} value={n(stats.wordsWrittenToday)}
          sub={t('home.author.todaySub', { week: c(stats.wordsWrittenThisWeek), month: c(stats.wordsWrittenThisMonth) })} />
        <StatTile icon={CalendarCheck} label={t('home.author.streak')} value={t('home.streakDays', { count: n(stats.currentStreak) })}
          sub={t('home.longest', { count: n(stats.longestStreak) })} />
        <StatTile icon={Library} label={t('home.author.works')} value={n(stats.novelCount)}
          sub={t('home.author.worksSub', { count: n(stats.listedNovelCount) })} />
        <StatTile icon={FileText} label={t('home.author.chapters')} value={n(stats.chapterCount)}
          sub={t('home.author.chaptersSub', { count: n(stats.publishedChapterCount) })} />
        <StatTile icon={Users} label={t('home.author.readers')} value={n(stats.readers.uniqueReaders)}
          sub={t('home.author.readersSub', { count: n(stats.readers.chapterReads), shelved: n(stats.shelvedBy) })} />
        <StatTile icon={ClipboardCheck} label={t('home.author.review')} value={n(stats.review.pending)}
          sub={t('home.author.reviewSub', { rejected: n(stats.review.rejected), approved: n(stats.review.approved) })}
          to="/works"
          linkLabel={t('home.author.reviewLink', { pending: n(stats.review.pending), rejected: n(stats.review.rejected), approved: n(stats.review.approved) })} />
      </StatGrid>
      <div className={styles.authorGrid}>
        <DailyBarChart
          id="home-writing-chart"
          title={t('home.author.chart', { days: stats.daily.length })}
          bars={stats.daily.map((d) => ({ date: d.date, value: d.wordsWritten }))}
          tip={(bar) => t('home.chart.tipWritten', { date: formatDay(bar.date, locale), count: n(bar.value) })}
        />
        <Card title={t('home.author.top')} titleId="home-top" headingLevel={3} flush>
          {stats.topNovels.length === 0 ? (
            <EmptyState variant="plain" size="sm" icon={BookOpenText} title={t('home.author.topEmptyTitle')} description={t('home.author.topEmpty')} />
          ) : (
            <ol className={styles.topList}>
              {stats.topNovels.map((novel, index) => (
                <li key={novel.novelId} className={styles.topItem}>
                  <span className={styles.topRank} aria-hidden="true">{index + 1}</span>
                  <div className={styles.topText}>
                    <Link to={`/read/${encodeURIComponent(novel.novelId)}`} className={styles.topName}>{novel.title}</Link>
                    <span className={styles.topMeta}>
                      {t('home.author.topMeta', { readers: n(novel.readers), reads: n(novel.chapterReads), shelves: n(novel.shelfCount) })}
                    </span>
                  </div>
                </li>
              ))}
            </ol>
          )}
        </Card>
      </div>
      <p className={styles.note}>{t('home.author.aiNote')}</p>
    </section>
  )
}
