import { ImageUp, Trash2 } from 'lucide-react'
import { useRef, useState, type DragEvent } from 'react'
import { ErrorCode } from '../../api'
import { api, errorCode, errorKey } from '../../apiClient'
import Button from '../../components/button/button'
import NovelCover from '../../components/cover/NovelCover'
import Modal from '../../components/modal/modal'
import { useI18n } from '../../i18n/useI18n'
import { checkCover, coverAccept, coverLimits, type CoverProblem } from '../../novel/cover'
import { primeCover } from '../../novel/coverCache'
import { useNovel } from '../../novel/useNovel'
import styles from './cover-card.module.css'

interface CoverCardProps {
  onSuccess: (message: string) => void
}

// CoverCard is the 資訊 tab's cover: a 2:3 preview that also takes a dropped
// image, upload / replace and remove. The file is checked here first (type,
// size, dimensions); the server checks again. Afterwards the shared novel is
// updated, so every place that shows the cover refreshes.
export default function CoverCard({ onSuccess }: CoverCardProps) {
  const { t } = useI18n()
  const { novel, setNovel } = useNovel()
  const inputRef = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState<'upload' | 'remove' | null>(null)
  const [problem, setProblem] = useState<CoverProblem | null>(null)
  const [dragOver, setDragOver] = useState(false)
  const [confirmRemove, setConfirmRemove] = useState(false)

  async function upload(file: File) {
    if (busy) return
    setProblem(null)
    setBusy('upload')
    try {
      const local = await checkCover(file)
      if (local) {
        setProblem(local)
        return
      }
      const response = await api.putCover(novel.id, file)
      primeCover(novel.id, response.data.coverUpdatedAt, file)
      setNovel(response.data)
      onSuccess(t('cover.uploaded'))
    } catch (error: unknown) {
      setProblem({ key: errorKey(error) })
    } finally {
      setBusy(null)
    }
  }

  async function remove() {
    setBusy('remove')
    setProblem(null)
    try {
      await api.deleteCover(novel.id)
    } catch (error: unknown) {
      if (errorCode(error) !== ErrorCode.CoverNotFound) {
        setProblem({ key: errorKey(error) })
        setBusy(null)
        setConfirmRemove(false)
        return
      }
    }
    setNovel((prev) => ({ ...prev, hasCover: false, coverUpdatedAt: undefined }))
    setBusy(null)
    setConfirmRemove(false)
    onSuccess(t('cover.removed'))
  }

  function onDrop(event: DragEvent<HTMLDivElement>) {
    event.preventDefault()
    setDragOver(false)
    const file = event.dataTransfer.files[0]
    if (file) void upload(file)
  }

  function onDragOver(event: DragEvent<HTMLDivElement>) {
    if (!event.dataTransfer.types.includes('Files')) return
    event.preventDefault()
    event.dataTransfer.dropEffect = 'copy'
    if (!dragOver) setDragOver(true)
  }

  return (
    <section className={styles.card} aria-labelledby="novel-cover-title">
      <div className={styles.head}>
        <h3 id="novel-cover-title" className={styles.title}>{t('cover.title')}</h3>
      </div>

      <div className={styles.stage}>
      <div
        className={`${styles.drop} ${dragOver ? styles.dropActive : ''}`}
        onDragOver={onDragOver}
        onDragLeave={() => setDragOver(false)}
        onDrop={onDrop}
      >
        <NovelCover
          novel={novel}
          size="lg"
          alt={novel.hasCover ? t('cover.alt', { title: novel.title }) : t('cover.placeholderAlt')}
        />
        {(dragOver || busy === 'upload') && (
          <span className={styles.dropHint} aria-hidden="true">
            {busy === 'upload' ? t('cover.uploading') : t('cover.dropHere')}
          </span>
        )}
      </div>
      </div>

      <div className={styles.body}>
      <p className={styles.hint} id="novel-cover-hint">
        {t('cover.hint', { size: 2, side: coverLimits.side })}
      </p>

      {problem && (
        <p className={styles.error} role="alert">{t(problem.key, problem.params)}</p>
      )}

      <div className={styles.actions}>
        <input
          ref={inputRef}
          type="file"
          accept={coverAccept}
          className={styles.fileInput}
          tabIndex={-1}
          aria-hidden="true"
          onChange={(event) => {
            const file = event.target.files?.[0]
            event.target.value = ''
            if (file) void upload(file)
          }}
        />
        <Button variant="secondary" size="sm" icon={ImageUp} onClick={() => inputRef.current?.click()} disabled={busy !== null}>
          {busy === 'upload' ? t('cover.uploading') : novel.hasCover ? t('cover.replace') : t('cover.upload')}
        </Button>
        {novel.hasCover && (
          <Button variant="ghost" size="sm" icon={Trash2} onClick={() => setConfirmRemove(true)} disabled={busy !== null}>
            {t('cover.remove')}
          </Button>
        )}
      </div>
      </div>

      <Modal
        isOpen={confirmRemove}
        onClose={() => {
          if (!busy) setConfirmRemove(false)
        }}
        title={t('cover.removeDialog.title')}
        actions={(
          <Button variant="danger" onClick={() => void remove()} disabled={busy !== null}>
            {busy === 'remove' ? t('cover.removing') : t('cover.removeDialog.confirm')}
          </Button>
        )}
      >
        <p className={styles.modalText}>{t('cover.removeDialog.body')}</p>
      </Modal>
    </section>
  )
}
