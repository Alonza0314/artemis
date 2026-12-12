import { useRef, useState } from 'react'
import Button from '../../components/button/button'
import Badge from '../../components/badge/Badge'
import Modal from '../../components/modal/modal'
import PageHeader from '../../components/pageHeader/PageHeader'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { api, blobErrorKey, errorKey, filenameFromDisposition } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import { useI18n } from '../../i18n/useI18n'
import { formatDate } from '../../i18n/format'
import type { Locale } from '../../i18n/locales'
import type { TFunction } from '../../i18n/types'
import styles from './backup-page.module.css'

const fallbackFilename = 'artemis-backup.zip'

// formatSize shows a byte count as B / KB / MB in the current language
function formatSize(bytes: number, t: TFunction, locale: Locale): string {
  const number = new Intl.NumberFormat(locale, { maximumFractionDigits: 1 })
  if (bytes < 1024) return t('admin.backup.size.bytes', { size: number.format(bytes) })
  if (bytes < 1024 * 1024) return t('admin.backup.size.kb', { size: number.format(bytes / 1024) })
  return t('admin.backup.size.mb', { size: number.format(bytes / (1024 * 1024)) })
}

// saveBlob hands a downloaded file to the browser through a temporary link
function saveBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  // some browsers start reading the URL only after click() returns
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}

// platform area: download all data as a zip, or replace it with a backup
// (managers only)
export default function BackupPage() {
  const { t, locale } = useI18n()
  const { refresh } = useAuth()
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const fileInput = useRef<HTMLInputElement>(null)
  const [file, setFile] = useState<File | null>(null)
  const [downloading, setDownloading] = useState(false)
  const [restoring, setRestoring] = useState(false)
  const [confirmOpen, setConfirmOpen] = useState(false)
  // guards against a double click firing twice before the re-render
  const restoringRef = useRef(false)

  async function downloadBackup() {
    if (downloading) return
    setDownloading(true)
    try {
      // the generated client doesn't set it: without 'blob' the zip is
      // decoded as text and corrupted
      const response = await api.downloadBackup({ responseType: 'blob' })
      const filename = filenameFromDisposition(response.headers['content-disposition']) ?? fallbackFilename
      saveBlob(response.data, filename)
      addSuccess(t('admin.backup.download.done', { filename }))
    } catch (error: unknown) {
      addError(t(await blobErrorKey(error)))
    } finally {
      setDownloading(false)
    }
  }

  function clearFile() {
    setFile(null)
    if (fileInput.current) fileInput.current.value = ''
  }

  async function restoreBackup() {
    if (!file || restoringRef.current) return
    restoringRef.current = true
    setRestoring(true)
    try {
      const response = await api.restoreBackup(file)
      addSuccess(t('admin.backup.restore.done', {
        date: formatDate(response.data.createdAt, locale),
        users: response.data.counts.users,
      }))
      setConfirmOpen(false)
      clearFile()
      // if this account is gone now, getMe answers 401 and the interceptor
      // signs the user out
      refresh().catch(() => undefined)
    } catch (error: unknown) {
      addError(t(errorKey(error)))
    } finally {
      restoringRef.current = false
      setRestoring(false)
    }
  }

  return (
    <div className={styles.page}>
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

      <PageHeader kicker={t('admin.kicker')} title={t('admin.backup.title')} subtitle={t('admin.backup.subtitle')} />

      <div className={styles.cards}>
        <section className={styles.card} aria-labelledby="backup-download-title">
          <h3 id="backup-download-title" className={styles.cardTitle}>{t('admin.backup.download.title')}</h3>
          <ul className={styles.points}>
            <li>{t('admin.backup.download.body')}</li>
            <li>{t('admin.backup.download.portable')}</li>
            <li className={styles.pointStrong}>{t('admin.backup.download.safety')}</li>
          </ul>
          <div className={styles.actions}>
            <Button onClick={() => void downloadBackup()} disabled={downloading}>
              {t(downloading ? 'admin.backup.download.preparing' : 'admin.backup.download.submit')}
            </Button>
          </div>
        </section>

        <section className={`${styles.card} ${styles.danger}`} aria-labelledby="backup-restore-title">
          <div className={styles.cardHead}>
            <h3 id="backup-restore-title" className={styles.cardTitle}>{t('admin.backup.restore.title')}</h3>
            <Badge tone="danger">{t('admin.backup.restore.dangerBadge')}</Badge>
          </div>
          <p className={styles.text}>{t('admin.backup.restore.body')}</p>
          <p className={styles.dangerNote}>{t('admin.backup.restore.dangerNote')}</p>

          <div className={styles.field}>
            <span className={styles.label} id="backup-file-label">{t('admin.backup.restore.fileLabel')}</span>
            <div className={styles.picker}>
              {/* the real input stays focusable (Enter / Space opens it); the label is its face */}
              <input
                ref={fileInput}
                id="backup-file"
                type="file"
                accept=".zip,application/zip"
                className={styles.fileInput}
                aria-labelledby="backup-file-label"
                aria-describedby="backup-file-name"
                disabled={restoring}
                onChange={(event) => setFile(event.target.files?.[0] ?? null)}
              />
              <label htmlFor="backup-file" className={styles.pickerButton}>
                {t(file ? 'admin.backup.restore.change' : 'admin.backup.restore.choose')}
              </label>
              <span id="backup-file-name" className={file ? styles.fileName : styles.noFile}>
                {file ? (
                  <>
                    <span className={styles.fileNameText}>{file.name}</span>
                    <span className={styles.fileSize}>{formatSize(file.size, t, locale)}</span>
                  </>
                ) : t('admin.backup.restore.noFile')}
              </span>
            </div>
          </div>

          <div className={styles.actions}>
            <Button variant="danger" onClick={() => setConfirmOpen(true)} disabled={!file || restoring}>
              {t(restoring ? 'admin.backup.restore.restoring' : 'admin.backup.restore.submit')}
            </Button>
          </div>
        </section>
      </div>

      <Modal
        isOpen={confirmOpen}
        onClose={() => {
          if (!restoring) setConfirmOpen(false)
        }}
        title={t('admin.backup.restore.confirmTitle')}
        actions={(
          <>
            <Button variant="secondary" onClick={() => void downloadBackup()} disabled={downloading || restoring}>
              {t(downloading ? 'admin.backup.download.preparing' : 'admin.backup.restore.downloadFirst')}
            </Button>
            <Button variant="danger" onClick={() => void restoreBackup()} disabled={restoring || !file}>
              {t(restoring ? 'admin.backup.restore.restoring' : 'admin.backup.restore.confirmSubmit')}
            </Button>
          </>
        )}
      >
        <div className={styles.warning} role="alert">
          <p className={styles.warningLead}>{t('admin.backup.restore.confirmReplace')}</p>
          <p>{t('admin.backup.restore.confirmAccounts')}</p>
          <p>{t('admin.backup.restore.confirmUndo')}</p>
        </div>
        {file && (
          <p className={styles.confirmFile}>
            {t('admin.backup.restore.confirmFile', { name: file.name, size: formatSize(file.size, t, locale) })}
          </p>
        )}
      </Modal>
    </div>
  )
}
