import { useI18n } from '../../../i18n/useI18n'
import styles from '../revision-diff.module.css'

export interface FieldChange {
  key: string
  label: string
  before: string
  after: string
  // long free text: shown as two blocks instead of one line
  long?: boolean
}

interface FieldsDiffProps {
  fields: FieldChange[]
  // create / delete: show only the one side that exists
  mode: 'change' | 'created' | 'deleted'
}

// FieldsDiff lists changed fields as "before → after" (or, for a created or
// deleted item, its non-empty fields)
export default function FieldsDiff({ fields, mode }: FieldsDiffProps) {
  const { t } = useI18n()
  const shown = fields.filter((f) => (mode === 'change' ? f.before !== f.after : (mode === 'created' ? f.after : f.before) !== ''))

  if (shown.length === 0) return <p className={styles.muted}>{t('history.diff.noChanges')}</p>

  const empty = <span className={styles.empty}>{t('history.diff.emptyValue')}</span>

  return (
    <dl className={styles.fields}>
      {shown.map((f) => (
        <div key={f.key} className={styles.field}>
          <dt className={styles.fieldLabel}>{f.label}</dt>
          {mode === 'change' ? (
            <dd className={`${styles.fieldValue} ${f.long ? styles.fieldLong : ''}`}>
              <span className={styles.before}>
                <span className={styles.srOnly}>{t('history.diff.before')}</span>
                {f.before || empty}
              </span>
              <span className={styles.arrow} aria-hidden="true">→</span>
              <span className={styles.after}>
                <span className={styles.srOnly}>{t('history.diff.after')}</span>
                {f.after || empty}
              </span>
            </dd>
          ) : (
            <dd className={`${styles.fieldValue} ${styles.fieldLong}`}>
              <span className={mode === 'created' ? styles.after : styles.before}>
                {mode === 'created' ? f.after : f.before}
              </span>
            </dd>
          )}
        </div>
      ))}
    </dl>
  )
}
