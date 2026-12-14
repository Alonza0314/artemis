import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { BookOpenText, Pencil, UserX } from 'lucide-react'
import { ErrorCode, type PublicAuthorProfile, type PublicNovel } from '../../api'
import { buttonClassName } from '../../components/button/buttonClass'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
import PageHeader from '../../components/pageHeader/PageHeader'
import AuthorCard from '../../components/authorCard/AuthorCard'
import PublicNovelCard from '../../components/novelCard/PublicNovelCard'
import { api, errorCode, errorKey } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import styles from './author-page.module.css'

// the outcome of loading one author; `userId` tells which one it belongs
// to, so navigating to another author shows "loading" again
type Result =
  | { userId: string, status: 'ready', author: PublicAuthorProfile }
  | { userId: string, status: 'notFound' }
  | { userId: string, status: 'failed', error: TranslationKey }

// the novels of an author listed in Explore (at most this many are shown)
const novelsShown = 50

type Novels = { userId: string, items: PublicNovel[] | null }

// the public author page: any signed-in member can see it; it lists the
// author's novels that are listed in Explore
export default function AuthorPage() {
  const { t } = useI18n()
  const { user, isAuthor } = useAuth()
  const { userId = '' } = useParams()
  const [result, setResult] = useState<Result | null>(null)
  const [novels, setNovels] = useState<Novels | null>(null)

  useEffect(() => {
    let cancelled = false
    api.getAuthor(userId)
      .then((response) => {
        if (!cancelled) setResult({ userId, status: 'ready', author: response.data })
      })
      .catch((error: unknown) => {
        if (cancelled) return
        if (errorCode(error) === ErrorCode.AuthorNotFound) {
          setResult({ userId, status: 'notFound' })
        } else {
          setResult({ userId, status: 'failed', error: errorKey(error) })
        }
      })
    api.listPublicNovels(1, novelsShown, undefined, undefined, userId)
      .then((response) => {
        if (!cancelled) setNovels({ userId, items: response.data.items })
      })
      .catch(() => {
        // the profile still shows; the works section stays out
        if (!cancelled) setNovels({ userId, items: null })
      })
    return () => {
      cancelled = true
    }
  }, [userId])

  const shownNovels = novels?.userId === userId ? novels.items : null

  const current = result?.userId === userId ? result : null
  const isMe = !!user && user.id === userId

  if (current?.status === 'notFound') {
    return (
      <div className={styles.page}>
        <EmptyState
          icon={UserX}
          title={t('authorPage.notFound.title')}
          description={t('authorPage.notFound.body')}
          action={(
            <div className={styles.actions}>
              <Link className={buttonClassName({ variant: isMe && isAuthor ? 'secondary' : 'primary' })} to="/">{t('authorPage.notFound.home')}</Link>
              {isMe && isAuthor && (
                <Link className={buttonClassName()} to="/author/profile">
                  <Icon icon={Pencil} />
                  {t('authorPage.setUp')}
                </Link>
              )}
            </div>
          )}
        />
      </div>
    )
  }

  const own = current?.status === 'ready' && isMe && isAuthor

  return (
    <div className={styles.page}>
      <PageHeader
        title={t('authorPage.title')}
        description={own ? t('authorPage.ownNote') : undefined}
        actions={own ? (
          <Link className={buttonClassName({ variant: 'secondary' })} to="/author/profile">
            <Icon icon={Pencil} />
            {t('authorPage.edit')}
          </Link>
        ) : undefined}
      />

      {!current && <p className={styles.message} role="status">{t('common.loading')}</p>}
      {current?.status === 'failed' && <p className={styles.error} role="alert">{t(current.error)}</p>}
      {current?.status === 'ready' && (
        <>
          <AuthorCard author={current.author} />
          {shownNovels && (
            <section className={styles.works} aria-labelledby="author-works">
              <h2 id="author-works" className={styles.worksTitle}>{t('authorPage.works.title')}</h2>
              {shownNovels.length === 0 ? (
                <EmptyState icon={BookOpenText} title={t('authorPage.works.empty')} size="sm" />
              ) : (
                <ul className={styles.worksList}>
                  {shownNovels.map((novel) => (
                    <li key={novel.id} className={styles.worksItem}>
                      <PublicNovelCard novel={novel} hideAuthor />
                    </li>
                  ))}
                </ul>
              )}
            </section>
          )}
        </>
      )}
    </div>
  )
}
