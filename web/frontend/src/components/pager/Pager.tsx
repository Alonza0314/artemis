import { ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight } from 'lucide-react'
import Button from '../button/button'
import type { Page } from './paging'
import { useI18n } from '../../i18n/useI18n'
import styles from './pager.module.css'

interface PagerProps {
  page: Page<unknown>
  total: number
  onChange: (page: number) => void
}

// Pager is the "1–10 of 57 · « ‹ Page 1 / 6 › »" row under a paged
// table; it renders nothing when everything fits on one page.
export default function Pager({ page, total, onChange }: PagerProps) {
  const { t } = useI18n()
  if (page.pages <= 1) return null
  return (
    <div className={styles.pager}>
      <span className={styles.range}>{t('pager.range', { from: page.from, to: page.to, total })}</span>
      <div className={styles.controls}>
        <Button variant="secondary" size="sm" icon={ChevronsLeft} onClick={() => onChange(1)} disabled={page.page === 1} ariaLabel={t('pager.first')} title={t('pager.first')} />
        <Button variant="secondary" size="sm" icon={ChevronLeft} onClick={() => onChange(page.page - 1)} disabled={page.page === 1}>{t('pager.prev')}</Button>
        <span className={styles.current}>{t('pager.page', { page: page.page, pages: page.pages })}</span>
        <Button variant="secondary" size="sm" onClick={() => onChange(page.page + 1)} disabled={page.page === page.pages}>
          {t('pager.next')}
          <ChevronRight size={14} strokeWidth={1.75} aria-hidden="true" />
        </Button>
        <Button variant="secondary" size="sm" icon={ChevronsRight} onClick={() => onChange(page.pages)} disabled={page.page === page.pages} ariaLabel={t('pager.last')} title={t('pager.last')} />
      </div>
    </div>
  )
}
