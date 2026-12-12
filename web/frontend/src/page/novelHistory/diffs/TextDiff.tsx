import { useMemo } from 'react'
import { useI18n } from '../../../i18n/useI18n'
import { collapse, lineDiff } from '../lineDiff'
import styles from '../revision-diff.module.css'

interface TextDiffProps {
  before: string
  after: string
}

// TextDiff shows a line diff of two texts: removed lines tinted red, added
// lines green, long unchanged stretches folded away
export default function TextDiff({ before, after }: TextDiffProps) {
  const { t } = useI18n()
  const rows = useMemo(() => collapse(lineDiff(before, after)), [before, after])

  if (rows.length === 0) return <p className={styles.muted}>{t('history.diff.emptyText')}</p>
  if (before === after) return <p className={styles.muted}>{t('history.diff.textUnchanged')}</p>

  return (
    <div className={styles.lines} role="table" aria-label={t('history.diff.contentLabel')}>
      {rows.map((row, index) => {
        if (row.type === 'gap') {
          return (
            <div key={index} className={styles.gap} role="row">
              <span role="cell">{t('history.diff.unchangedLines', { count: row.count })}</span>
            </div>
          )
        }
        const className = row.type === 'add' ? styles.lineAdd : row.type === 'del' ? styles.lineDel : styles.lineSame
        const sign = row.type === 'add' ? '+' : row.type === 'del' ? '−' : ' '
        const label = row.type === 'add' ? t('history.diff.added') : row.type === 'del' ? t('history.diff.removed') : undefined
        return (
          <div key={index} className={`${styles.line} ${className}`} role="row">
            <span className={styles.sign} role="cell" aria-label={label}>{sign}</span>
            <span className={styles.lineText} role="cell">{row.text || ' '}</span>
          </div>
        )
      })}
    </div>
  )
}
