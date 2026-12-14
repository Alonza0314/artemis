import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { Compass, Search, SearchX } from 'lucide-react'
import type { Genre, PublicNovelPage } from '../../api'
import { api, errorKey } from '../../apiClient'
import { allGenres, genreKey } from '../../author/genres'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
import PublicNovelCard from '../../components/novelCard/PublicNovelCard'
import PageHeader from '../../components/pageHeader/PageHeader'
import Pager from '../../components/pager/Pager'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import form from '../../components/form/form.module.css'
import styles from './explore-page.module.css'

const pageSize = 12
const searchDelay = 300

type Result =
  | { key: string, status: 'ready', data: PublicNovelPage }
  | { key: string, status: 'failed', error: TranslationKey }

function isGenre(value: string | null): value is Genre {
  return value !== null && (allGenres as string[]).includes(value)
}

// reader area: 探索, the novels listed by their authors (first 10 chapters
// published). Search, genre and page live in the URL, so going back keeps
// them.
export default function ExplorePage() {
  const { t } = useI18n()
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const rawGenre = params.get('genre')
  const genre = isGenre(rawGenre) ? rawGenre : undefined
  const page = Math.max(1, Number.parseInt(params.get('page') ?? '1', 10) || 1)
  const [search, setSearch] = useState(q)
  const [result, setResult] = useState<Result | null>(null)
  const key = `${q}|${genre ?? ''}|${page}`

  const update = (patch: { q?: string, genre?: string, page?: number }) => {
    const next = new URLSearchParams(params)
    const set = (name: string, value: string | undefined) => {
      if (value) next.set(name, value)
      else next.delete(name)
    }
    if ('q' in patch) set('q', patch.q?.trim())
    if ('genre' in patch) set('genre', patch.genre)
    set('page', patch.page && patch.page > 1 ? String(patch.page) : undefined)
    setParams(next, { replace: 'q' in patch })
  }

  // typing searches after a short pause
  useEffect(() => {
    if (search.trim() === q) return
    const timer = window.setTimeout(() => update({ q: search }), searchDelay)
    return () => window.clearTimeout(timer)
    // update reads the current params; only the typed text matters here
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [search])

  useEffect(() => {
    let cancelled = false
    api.listPublicNovels(page, pageSize, q || undefined, genre)
      .then((response) => {
        if (!cancelled) setResult({ key, status: 'ready', data: response.data })
      })
      .catch((error: unknown) => {
        if (!cancelled) setResult({ key, status: 'failed', error: errorKey(error) })
      })
    return () => {
      cancelled = true
    }
  }, [key, page, q, genre])

  const current = result?.key === key ? result : null
  const filtered = q !== '' || genre !== undefined

  return (
    <div className={styles.page}>
      <PageHeader title={t('explore.title')} description={t('explore.body')} />

      <div className={styles.toolbar}>
        <div className={styles.filters} role="search">
          <label className={styles.srOnly} htmlFor="explore-search">{t('explore.search')}</label>
          <div className={styles.search}>
            <Icon icon={Search} className={styles.searchIcon} />
            <input
              id="explore-search"
              type="search"
              className={`${form.input} ${styles.searchInput}`}
              placeholder={t('explore.searchPlaceholder')}
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              autoComplete="off"
            />
          </div>
          <label className={styles.srOnly} htmlFor="explore-genre">{t('explore.genre')}</label>
          <select
            id="explore-genre"
            className={`${form.select} ${styles.genre}`}
            value={genre ?? ''}
            onChange={(event) => update({ genre: event.target.value || undefined })}
          >
            <option value="">{t('explore.allGenres')}</option>
            {allGenres.map((g) => (
              <option key={g} value={g}>{t(genreKey(g))}</option>
            ))}
          </select>
        </div>
        {current?.status === 'ready' && current.data.items.length > 0 && (
          <p className={styles.count}>{t('explore.count', { count: current.data.total })}</p>
        )}
      </div>

      {!current && <p className={styles.message} role="status">{t('common.loading')}</p>}
      {current?.status === 'failed' && <p className={styles.error} role="alert">{t(current.error)}</p>}

      {current?.status === 'ready' && current.data.items.length === 0 && (
        <EmptyState
          icon={filtered ? SearchX : Compass}
          title={filtered ? t('explore.noMatchTitle') : t('explore.emptyTitle')}
          description={filtered ? t('explore.noMatchBody') : t('explore.emptyBody')}
        />
      )}

      {current?.status === 'ready' && current.data.items.length > 0 && (
        <>
          <ul className={styles.grid}>
            {current.data.items.map((novel) => (
              <li key={novel.id} className={styles.item}>
                <PublicNovelCard novel={novel} />
              </li>
            ))}
          </ul>
          <Pager
            page={{
              items: [],
              page: current.data.page,
              pages: Math.max(1, Math.ceil(current.data.total / current.data.pageSize)),
              from: (current.data.page - 1) * current.data.pageSize + 1,
              to: (current.data.page - 1) * current.data.pageSize + current.data.items.length,
            }}
            total={current.data.total}
            onChange={(next) => {
              update({ page: next })
              window.scrollTo({ top: 0 })
            }}
          />
        </>
      )}
    </div>
  )
}
