import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  BookOpen,
  Bookmark,
  Clock,
  Download,
  Eye,
  Layers,
  MousePointerClick,
  PenLine,
  Printer,
  Radio,
  RefreshCw,
  TrendingUp,
  UserPlus,
  Users,
} from 'lucide-react'
import type { AnalyticsLive, PlatformAnalytics } from '../../api'
import { api, errorKey } from '../../apiClient'
import Button from '../../components/button/button'
import PageHeader from '../../components/pageHeader/PageHeader'
import StatGrid from '../../components/statTile/StatGrid'
import StatTile from '../../components/statTile/StatTile'
import { formatCompact, formatDay, formatNumber } from '../../i18n/format'
import type { Locale } from '../../i18n/locales'
import type { TranslationKey } from '../../i18n/types'
import { useI18n } from '../../i18n/useI18n'
import { saveBlob } from '../../saveBlob'
import HeatMap from './HeatMap'
import LineChart, { type LinePoint } from './LineChart'
import form from '../../components/form/form.module.css'
import styles from './analytics-page.module.css'

const rangeOptions = [7, 30, 90, 365] as const
const liveRefreshMs = 30_000

type LiveRange = '1h' | '24h'

function formatPercent(value: number, locale: Locale): string {
  return new Intl.NumberFormat(locale, { style: 'percent', maximumFractionDigits: 1 }).format(value)
}

function formatClock(iso: string, locale: Locale): string {
  return new Intl.DateTimeFormat(locale, { hour: '2-digit', minute: '2-digit' }).format(new Date(iso))
}

// the weekday names, Monday first
function weekdayNames(locale: Locale): string[] {
  const monday = new Date(2024, 0, 1)
  return Array.from({ length: 7 }, (_, i) =>
    new Intl.DateTimeFormat(locale, { weekday: 'short' }).format(new Date(monday.getFullYear(), 0, 1 + i)))
}

// the daily series as CSV, for spreadsheets (a BOM so Excel reads UTF-8)
function dailyCsv(report: PlatformAnalytics): Blob {
  const header = ['date', 'pageViews', 'visitors', 'sessions', 'activeMinutes', 'readingMinutes', 'peakOnline',
    'newMembers', 'chaptersRead', 'wordsWritten', 'activeReaders', 'activeAuthors', 'shelfAdds', 'novelsCreated']
  const rows = report.daily.map((d) => [d.date, d.pageViews, d.visitors, d.sessions, Math.round(d.activeSeconds / 60),
    Math.round(d.readingSeconds / 60), d.peakOnline, d.newMembers, d.chaptersRead, d.wordsWritten, d.activeReaders,
    d.activeAuthors, d.shelfAdds, d.novelsCreated].join(','))
  return new Blob(['\uFEFF' + [header.join(','), ...rows].join('\n') + '\n'], { type: 'text/csv;charset=utf-8' })
}

// platform area: the analytics of the whole site (managers only), to follow
// the traffic and to show advertisers. Staff are never counted.
export default function AnalyticsPage() {
  const { t, locale } = useI18n()
  const [days, setDays] = useState<number>(30)
  const [report, setReport] = useState<PlatformAnalytics | null>(null)
  const [reportError, setReportError] = useState<TranslationKey | null>(null)
  const [loading, setLoading] = useState(true)
  const [live, setLive] = useState<AnalyticsLive | null>(null)
  const [liveRange, setLiveRange] = useState<LiveRange>('1h')

  const load = useCallback(async (range: number) => {
    setLoading(true)
    try {
      const { data } = await api.getPlatformAnalytics(range)
      setReport(data)
      setReportError(null)
    } catch (error) {
      setReportError(errorKey(error))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect -- loading is the point of the effect
    void load(days)
  }, [days, load])

  useEffect(() => {
    let stopped = false
    const refresh = () => {
      api.getAnalyticsLive().then(({ data }) => {
        if (!stopped) setLive(data)
      }).catch(() => {})
    }
    refresh()
    const timer = window.setInterval(refresh, liveRefreshMs)
    return () => {
      stopped = true
      window.clearInterval(timer)
    }
  }, [])

  const num = useCallback((v: number) => formatNumber(Math.round(v), locale), [locale])
  const compact = useCallback((v: number) => formatCompact(Math.round(v), locale), [locale])
  const hours = useCallback((seconds: number) => t('analytics.unit.hours', { value: formatNumber(Math.round(seconds / 360) / 10, locale) }), [t, locale])
  const duration = useCallback((seconds: number) => {
    const s = Math.round(seconds)
    return t('analytics.unit.duration', { minutes: Math.floor(s / 60), seconds: s % 60 })
  }, [t])

  const liveMinutes = useMemo(() => {
    if (!live) return []
    return liveRange === '1h' ? live.minutes.slice(-60) : live.minutes
  }, [live, liveRange])

  const weekdays = useMemo(() => weekdayNames(locale), [locale])
  const heat = useMemo(() => {
    const grid = Array.from({ length: 7 }, () => Array<number>(24).fill(0))
    for (const h of report?.hours ?? []) {
      const at = new Date(h.time)
      grid[(at.getDay() + 6) % 7][at.getHours()] += h.pageViews
    }
    return grid
  }, [report])

  const daily = useCallback((pick: (d: PlatformAnalytics['daily'][number]) => number): LinePoint[] =>
    (report?.daily ?? []).map((d) => ({ label: formatDay(d.date, locale), value: pick(d) })), [report, locale])

  const exportCsv = () => {
    if (report) saveBlob(dailyCsv(report), `artemis-analytics-${report.from}-${report.to}.csv`)
  }

  const tot = report?.totals
  const now = report?.now
  const retention = report?.retention ?? []
  const today = report?.daily[report.daily.length - 1]

  return (
    <div className={styles.page}>
      <PageHeader
        title={t('analytics.title')}
        description={t('analytics.description')}
        actions={(
          <div className={styles.actions}>
            <label className={styles.rangeLabel} htmlFor="analytics-range">{t('analytics.range.label')}</label>
            <select id="analytics-range" className={form.select} value={days} onChange={(e) => setDays(Number(e.target.value))}>
              {rangeOptions.map((d) => (
                <option key={d} value={d}>{t('analytics.range.days', { count: d })}</option>
              ))}
            </select>
            <Button variant="secondary" icon={RefreshCw} onClick={() => void load(days)} disabled={loading}>{t('analytics.refresh')}</Button>
            <Button variant="secondary" icon={Download} onClick={exportCsv} disabled={!report}>{t('analytics.exportCsv')}</Button>
            <Button variant="secondary" icon={Printer} onClick={() => window.print()} disabled={!report}>{t('analytics.print')}</Button>
          </div>
        )}
      />

      <section className={styles.section} aria-labelledby="analytics-live">
        <div className={styles.sectionHead}>
          <h2 id="analytics-live" className={styles.sectionTitle}>{t('analytics.live.title')}</h2>
          <div className={styles.segmented} role="group" aria-label={t('analytics.live.rangeLabel')}>
            {(['1h', '24h'] as const).map((r) => (
              <button key={r} type="button" aria-pressed={liveRange === r} onClick={() => setLiveRange(r)}>
                {r === '1h' ? t('analytics.live.lastHour') : t('analytics.live.lastDay')}
              </button>
            ))}
          </div>
        </div>
        <StatGrid label={t('analytics.live.title')}>
          <StatTile icon={Radio} label={t('analytics.live.online')} value={live ? num(live.online) : '–'} sub={t('analytics.live.onlineHint')} />
          <StatTile icon={BookOpen} label={t('analytics.live.reading')} value={live ? num(live.reading) : '–'} />
          <StatTile icon={Eye} label={t('analytics.live.viewsToday')} value={today ? compact(today.pageViews) : '–'} title={today ? num(today.pageViews) : undefined} />
          <StatTile icon={TrendingUp} label={t('analytics.totals.peakOnline')} value={tot ? num(tot.peakOnline) : '–'} sub={t('analytics.range.days', { count: days })} />
        </StatGrid>
        <div className={styles.charts}>
          <LineChart
            title={t('analytics.live.onlineChart')}
            points={liveMinutes.map((m) => ({ label: formatClock(m.time, locale), value: m.online }))}
            format={num}
            valueLabel={t('analytics.live.online')}
          />
          <LineChart
            title={t('analytics.live.viewsChart')}
            points={liveMinutes.map((m) => ({ label: formatClock(m.time, locale), value: m.pageViews }))}
            format={num}
            valueLabel={t('analytics.totals.pageViews')}
          />
        </div>
      </section>

      {reportError && <p className={styles.error} role="alert">{t(reportError)}</p>}

      {report && tot && now && (
        <>
          <section className={styles.section} aria-labelledby="analytics-traffic">
            <h2 id="analytics-traffic" className={styles.sectionTitle}>
              {t('analytics.traffic.title')}
              <span className={styles.sectionRange}>{t('analytics.range.span', { from: formatDay(report.from, locale), to: formatDay(report.to, locale) })}</span>
            </h2>
            <StatGrid label={t('analytics.traffic.title')}>
              <StatTile icon={Eye} label={t('analytics.totals.pageViews')} value={compact(tot.pageViews)} title={num(tot.pageViews)} />
              <StatTile icon={Users} label={t('analytics.totals.visitors')} value={compact(tot.visitors)} title={num(tot.visitors)}
                sub={t('analytics.totals.visitorsSplit', { new: num(tot.newVisitors), returning: num(tot.returningVisitors) })} />
              <StatTile icon={MousePointerClick} label={t('analytics.totals.sessions')} value={compact(tot.sessions)} title={num(tot.sessions)}
                sub={t('analytics.totals.pagesPerSession', { value: formatNumber(Math.round(tot.pagesPerSession * 10) / 10, locale) })} />
              <StatTile icon={Clock} label={t('analytics.totals.avgSession')} value={duration(tot.avgSessionSeconds)}
                sub={t('analytics.totals.timeOnSite', { value: hours(tot.activeSeconds) })} />
            </StatGrid>
            <StatGrid label={t('analytics.now.title')}>
              <StatTile label={t('analytics.now.daily')} value={num(now.dailyActive)} />
              <StatTile label={t('analytics.now.weekly')} value={num(now.weeklyActive)} />
              <StatTile label={t('analytics.now.monthly')} value={num(now.monthlyActive)} />
              <StatTile label={t('analytics.now.members')} value={num(now.members)}
                sub={t('analytics.now.stickiness', { value: formatPercent(now.monthlyActive > 0 ? now.dailyActive / now.monthlyActive : 0, locale) })} />
            </StatGrid>
            <div className={styles.charts}>
              <LineChart title={t('analytics.traffic.pageViewsChart')} points={daily((d) => d.pageViews)} format={num} valueLabel={t('analytics.totals.pageViews')}
                note={t('analytics.chart.total', { value: num(tot.pageViews) })} />
              <LineChart title={t('analytics.traffic.visitorsChart')} points={daily((d) => d.visitors)} format={num} valueLabel={t('analytics.totals.visitors')} />
            </div>
            <HeatMap
              title={t('analytics.heat.title')}
              note={t('analytics.heat.note', { days: Math.min(days, 90) })}
              values={heat}
              weekdays={weekdays}
              format={num}
              tip={(day, hour, value) => t('analytics.heat.tip', { day, hour: String(hour).padStart(2, '0'), value: num(value) })}
            />
          </section>

          <section className={styles.section} aria-labelledby="analytics-engagement">
            <h2 id="analytics-engagement" className={styles.sectionTitle}>{t('analytics.engagement.title')}</h2>
            <StatGrid label={t('analytics.engagement.title')}>
              <StatTile icon={Clock} label={t('analytics.totals.readingTime')} value={hours(tot.readingSeconds)} />
              <StatTile icon={BookOpen} label={t('analytics.totals.chaptersRead')} value={compact(tot.chaptersRead)} title={num(tot.chaptersRead)} />
              <StatTile icon={Layers} label={t('analytics.totals.completion')} value={formatPercent(tot.completionRate, locale)}
                sub={t('analytics.totals.completionSplit', { finished: num(tot.chaptersFinished), opened: num(tot.chaptersOpened) })} />
              <StatTile icon={Bookmark} label={t('analytics.totals.shelfAdds')} value={compact(tot.shelfAdds)} title={num(tot.shelfAdds)} />
            </StatGrid>
            <StatGrid label={t('analytics.retention.title')}>
              <StatTile icon={UserPlus} label={t('analytics.totals.newMembers')} value={num(tot.newMembers)} />
              {retention.map((r) => (
                <StatTile
                  key={r.day}
                  label={t('analytics.retention.day', { day: r.day })}
                  value={r.cohort > 0 ? formatPercent(r.returned / r.cohort, locale) : '–'}
                  sub={t('analytics.retention.split', { returned: num(r.returned), cohort: num(r.cohort) })}
                />
              ))}
            </StatGrid>
            <div className={styles.charts}>
              <LineChart title={t('analytics.engagement.readingChart')} points={daily((d) => d.readingSeconds / 3600)}
                format={(v) => formatNumber(Math.round(v * 10) / 10, locale)} valueLabel={t('analytics.engagement.readingHours')} minTop={1} />
              <LineChart title={t('analytics.engagement.membersChart')} points={daily((d) => d.newMembers)} format={num} valueLabel={t('analytics.totals.newMembers')} />
            </div>
          </section>

          <section className={styles.section} aria-labelledby="analytics-writing">
            <h2 id="analytics-writing" className={styles.sectionTitle}>{t('analytics.writing.title')}</h2>
            <StatGrid label={t('analytics.writing.title')}>
              <StatTile icon={PenLine} label={t('analytics.totals.wordsWritten')} value={compact(tot.wordsWritten)} title={num(tot.wordsWritten)} />
              <StatTile icon={BookOpen} label={t('analytics.totals.novelsCreated')} value={num(tot.novelsCreated)} />
              <StatTile icon={Layers} label={t('analytics.now.listedNovels')} value={num(now.listedNovels)} />
            </StatGrid>
            <div className={styles.charts}>
              <LineChart title={t('analytics.writing.wordsChart')} points={daily((d) => d.wordsWritten)} format={compact} valueLabel={t('analytics.totals.wordsWritten')} />
              <LineChart title={t('analytics.writing.authorsChart')} points={daily((d) => d.activeAuthors)} format={num} valueLabel={t('analytics.writing.activeAuthors')} />
            </div>
          </section>

          <p className={styles.footnote}>{t('analytics.footnote')}</p>
        </>
      )}
    </div>
  )
}
