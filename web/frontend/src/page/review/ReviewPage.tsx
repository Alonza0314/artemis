import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import type { ReviewItem } from '../../api'
import Badge from '../../components/badge/Badge'
import PageHeader from '../../components/pageHeader/PageHeader'
import { api, errorKey } from '../../apiClient'
import { useI18n } from '../../i18n/useI18n'
import { formatDate } from '../../i18n/format'
import type { TranslationKey } from '../../i18n/types'
import styles from './review-page.module.css'

// platform area: chapter submissions waiting for review, oldest first
// (reviewers and managers); each opens its detail page
export default function ReviewPage() {
  const { t, locale } = useI18n()
  const [items, setItems] = useState<ReviewItem[] | null>(null)
  const [failure, setFailure] = useState<TranslationKey | null>(null)

  useEffect(() => {
    let cancelled = false
    api.getReviewQueue()
      .then((response) => {
        if (!cancelled) setItems(response.data.items ?? [])
      })
      .catch((error: unknown) => {
        if (!cancelled) setFailure(errorKey(error))
      })
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <div className={styles.page}>
      <PageHeader kicker={t('admin.kicker')} title={t('admin.review.title')} subtitle={t('admin.review.note')} />

      {items === null && !failure && <p className={styles.loading} role="status">{t('common.loading')}</p>}

      {failure && (
        <div className={styles.empty}>
          <p className={styles.emptyTitle}>{t('admin.review.loadFailed')}</p>
          <p className={styles.emptyBody}>{t(failure)}</p>
        </div>
      )}

      {items && items.length === 0 && (
        <div className={styles.empty}>
          <p className={styles.emptyTitle}>{t('admin.review.emptyTitle')}</p>
          <p className={styles.emptyBody}>{t('admin.review.emptyBody')}</p>
        </div>
      )}

      {items && items.length > 0 && (
        <ul className={styles.list}>
          {items.map((item) => (
            <li key={item.id}>
              <Link to={`/admin/review/${encodeURIComponent(item.id)}`} className={styles.item}>
                <span className={styles.itemMain}>
                  <span className={styles.itemTitle}>{item.title}</span>
                  <span className={styles.itemMeta}>
                    {t('admin.review.byAuthor', { name: item.authorName })}
                    {' · '}
                    {t('admin.review.chapters', { count: item.chapterCount })}
                  </span>
                </span>
                {item.ownNovel && <Badge tone="muted">{t('admin.review.ownNovel')}</Badge>}
                <time className={styles.date} dateTime={item.createdAt} title={t('admin.review.createdAt')}>
                  {formatDate(item.createdAt, locale)}
                </time>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
