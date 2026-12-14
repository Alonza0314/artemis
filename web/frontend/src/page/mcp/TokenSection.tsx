import { useCallback, useEffect, useMemo, useState } from 'react'
import { ErrorCode, type AiToken, type CreatedAiToken, type Novel } from '../../api'
import { api, errorCode, errorKey } from '../../apiClient'
import { TriangleAlert } from 'lucide-react'
import Icon from '../../components/icon/Icon'
import Button from '../../components/button/button'
import CopyButton from '../../components/codeBlock/CopyButton'
import Modal from '../../components/modal/modal'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import CreateTokenForm from './CreateTokenForm'
import TokenList from './TokenList'
import { tokenLimits } from './tokens'
import styles from './mcp-page.module.css'

type ListState =
  | { status: 'loading' }
  | { status: 'failed', error: TranslationKey }
  | { status: 'ready', tokens: AiToken[], loadedAt: number }

interface TokenSectionProps {
  // a token was just created: its secret, for the connection snippets
  onSecret: (secret: string) => void
  addError: (message: string) => void
  addSuccess: (message: string) => void
}

// TokenSection: create AI tokens (the secret is shown once), list and revoke
export default function TokenSection({ onSecret, addError, addSuccess }: TokenSectionProps) {
  const { t } = useI18n()
  const [list, setList] = useState<ListState>({ status: 'loading' })
  const [novels, setNovels] = useState<Novel[] | null>(null)
  const [created, setCreated] = useState<CreatedAiToken | null>(null)
  const [revoking, setRevoking] = useState<AiToken | null>(null)
  const [revokeBusy, setRevokeBusy] = useState(false)

  const fetchTokens = useCallback(async () => {
    try {
      const response = await api.listAiTokens()
      setList({ status: 'ready', tokens: response.data, loadedAt: Date.now() })
    } catch (error: unknown) {
      setList({ status: 'failed', error: errorKey(error) })
    }
  }, [])

  useEffect(() => {
    let cancelled = false
    api.listAiTokens()
      .then((response) => {
        if (!cancelled) setList({ status: 'ready', tokens: response.data, loadedAt: Date.now() })
      })
      .catch((error: unknown) => {
        if (!cancelled) setList({ status: 'failed', error: errorKey(error) })
      })
    api.listMyNovels()
      .then((response) => {
        if (!cancelled) setNovels(response.data)
      })
      .catch(() => {
        // the scope shows counts instead of names; the picker stays empty
        if (!cancelled) setNovels([])
      })
    return () => {
      cancelled = true
    }
  }, [])

  const novelTitles = useMemo(() => new Map((novels ?? []).map((n) => [n.id, n.title])), [novels])
  const tokens = list.status === 'ready' ? list.tokens : []

  function handleCreated(result: CreatedAiToken) {
    setCreated(result)
    onSecret(result.secret)
    setList((prev) => (prev.status === 'ready'
      ? { ...prev, tokens: [...prev.tokens, result.token], loadedAt: Date.now() }
      : prev))
  }

  async function revoke() {
    if (!revoking || revokeBusy) return
    setRevokeBusy(true)
    try {
      await api.deleteAiToken(revoking.id)
    } catch (error: unknown) {
      if (errorCode(error) !== ErrorCode.AiTokenNotFound) {
        addError(t(errorKey(error)))
        setRevokeBusy(false)
        return
      }
    }
    const name = revoking.name
    setList((prev) => (prev.status === 'ready'
      ? { ...prev, tokens: prev.tokens.filter((x) => x.id !== revoking.id) }
      : prev))
    setRevoking(null)
    setRevokeBusy(false)
    addSuccess(t('mcp.tokens.revoked', { name }))
  }

  return (
    <div className={styles.tokenArea}>
      <CreateTokenForm
        novels={novels}
        tokenCount={tokens.length}
        onCreated={handleCreated}
        addError={addError}
      />

      <div className={styles.tokenListArea}>
        <div className={styles.labelRow}>
          <h4 className={styles.subTitle}>{t('mcp.tokens.title')}</h4>
          {list.status === 'ready' && (
            <span className={styles.counter}>
              {t('mcp.create.counter', { count: tokens.length, max: tokenLimits.tokens })}
            </span>
          )}
        </div>
        {list.status === 'loading' && <p className={styles.noTokens} role="status">{t('common.loading')}</p>}
        {list.status === 'failed' && (
          <div className={styles.inlineError} role="alert">
            <span>{t(list.error)}</span>
            <Button variant="secondary" size="sm" onClick={() => {
              setList({ status: 'loading' })
              void fetchTokens()
            }}
            >
              {t('mcp.tokens.retry')}
            </Button>
          </div>
        )}
        {list.status === 'ready' && (
          <TokenList tokens={list.tokens} novelTitles={novelTitles} now={list.loadedAt} onRevoke={setRevoking} />
        )}
      </div>

      <Modal
        isOpen={created !== null}
        onClose={() => setCreated(null)}
        title={t('mcp.secret.title')}
        cancelLabel={t('mcp.secret.done')}
      >
        {created && (
          <div className={styles.secretBody}>
            <div className={styles.secretWarning} role="alert">
              <Icon icon={TriangleAlert} className={styles.secretWarningIcon} />
              <p>
                <strong>{t('mcp.secret.warningTitle')}</strong>
                <span>{t('mcp.secret.warning')}</span>
              </p>
            </div>
            <p className={styles.secretName}>{t('mcp.secret.for', { name: created.token.name })}</p>
            <div className={styles.secretBox}>
              <code className={styles.secretValue}>{created.secret}</code>
              <CopyButton text={created.secret} ariaLabel={t('mcp.secret.copyLabel')} />
            </div>
            <p className={styles.secretHint}>{t('mcp.secret.next')}</p>
          </div>
        )}
      </Modal>

      <Modal
        isOpen={revoking !== null}
        onClose={() => {
          if (!revokeBusy) setRevoking(null)
        }}
        title={t('mcp.revoke.title')}
        size="sm"
        actions={(
          <Button variant="danger" onClick={() => void revoke()} disabled={revokeBusy}>
            {revokeBusy ? t('mcp.revoke.revoking') : t('mcp.revoke.confirm')}
          </Button>
        )}
      >
        <p className={styles.modalText}>{t('mcp.revoke.body', { name: revoking?.name ?? '' })}</p>
      </Modal>
    </div>
  )
}
