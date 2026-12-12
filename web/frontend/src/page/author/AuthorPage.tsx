import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { ErrorCode, type PublicAuthorProfile } from '../../api'
import PageHeader from '../../components/pageHeader/PageHeader'
import AuthorCard from '../../components/authorCard/AuthorCard'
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

// the public author page: any signed-in member can see it
export default function AuthorPage() {
  const { t } = useI18n()
  const { user, isAuthor } = useAuth()
  const { userId = '' } = useParams()
  const [result, setResult] = useState<Result | null>(null)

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
    return () => {
      cancelled = true
    }
  }, [userId])

  const current = result?.userId === userId ? result : null
  const isMe = !!user && user.id === userId

  if (current?.status === 'notFound') {
    return (
      <div className={styles.page}>
        <section className={styles.notFound} aria-labelledby="author-not-found">
          <h2 id="author-not-found" className={styles.notFoundTitle}>{t('authorPage.notFound.title')}</h2>
          <p className={styles.notFoundBody}>{t('authorPage.notFound.body')}</p>
          <div className={styles.actions}>
            <Link className={styles.homeLink} to="/">{t('authorPage.notFound.home')}</Link>
            {isMe && isAuthor && (
              <Link className={styles.secondaryLink} to="/author/profile">{t('authorPage.setUp')}</Link>
            )}
          </div>
        </section>
      </div>
    )
  }

  return (
    <div className={styles.page}>
      <PageHeader kicker={t('authorPage.kicker')} title={t('authorPage.title')} />

      {!current && <p className={styles.message} role="status">{t('common.loading')}</p>}
      {current?.status === 'failed' && <p className={styles.error} role="alert">{t(current.error)}</p>}
      {current?.status === 'ready' && (
        <>
          <AuthorCard author={current.author} />
          {isMe && isAuthor && (
            <p className={styles.ownNote}>
              {t('authorPage.ownNote')}{' '}
              <Link to="/author/profile">{t('authorPage.edit')}</Link>
            </p>
          )}
        </>
      )}
    </div>
  )
}
