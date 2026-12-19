import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import type { ReviewItem } from '../../api'
import { ChevronRight, CircleAlert, Inbox } from 'lucide-react'
import Card from '../../components/card/Card'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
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
      <PageHeader title={t('admin.review.title')} description={t('admin.review.note')} />

      {items === null && !failure && <p className={styles.loading} role="status">{t('common.loading')}</p>}

      {failure && (
        <EmptyState icon={CircleAlert} title={t('admin.review.loadFailed')} description={t(failure)} />
      )}

      {items && items.length === 0 && (
        <EmptyState icon={Inbox} title={t('admin.review.emptyTitle')} description={t('admin.review.emptyBody')} />
      )}

      {items && items.length > 0 && (
        <Card
          title={t('admin.review.queueTitle')}
          titleId="review-queue-title"
          actions={<Badge tone="warning">{t('admin.review.queueCount', { count: items.length })}</Badge>}
          flush
        >
          <table className={styles.table} aria-labelledby="review-queue-title">
            <thead>
              <tr>
                <th scope="col">{t('admin.review.itemTitle')}</th>
                <th scope="col">{t('admin.review.author')}</th>
                <th scope="col" className={styles.num}>{t('admin.review.chapterCol')}</th>
                <th scope="col">{t('admin.review.createdAt')}</th>
                <th scope="col" className={styles.go}><span className={styles.srOnly}>{t('admin.review.openCol')}</span></th>
              </tr>
            </thead>
            <tbody>
              {items.map((item) => (
                <tr key={item.id} className={styles.row}>
                  <td className={styles.titleCell}>
                    <Link to={`/admin/review/${encodeURIComponent(item.id)}`} className={styles.itemLink}>
                      {item.title}
                    </Link>
                    {item.ownNovel && <Badge tone="muted">{t('admin.review.ownNovel')}</Badge>}
                  </td>
                  <td className={styles.author} data-label={t('admin.review.author')}>{item.authorName || t('common.unnamedMember')}</td>
                  <td className={styles.num} data-label={t('admin.review.chapterCol')}>
                    <span className={styles.mobileOnly}>{t('admin.review.chapters', { count: item.chapterCount })}</span>
                    <span className={styles.desktopOnly}>{item.chapterCount}</span>
                  </td>
                  <td className={styles.date}>
                    <time dateTime={item.createdAt}>{formatDate(item.createdAt, locale)}</time>
                  </td>
                  <td className={styles.go} aria-hidden="true"><Icon icon={ChevronRight} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </Card>
      )}
    </div>
  )
}
