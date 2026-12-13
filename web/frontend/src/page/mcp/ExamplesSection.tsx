import CopyButton from '../../components/codeBlock/CopyButton'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { prompts } from './tools'
import styles from './mcp-page.module.css'

const examples: TranslationKey[] = [
  'mcp.examples.items.outline',
  'mcp.examples.items.chapter',
  'mcp.examples.items.characters',
  'mcp.examples.items.consistency',
  'mcp.examples.items.info',
]

// ExamplesSection: things to ask the AI, and the ready-made prompts
export default function ExamplesSection() {
  const { t } = useI18n()
  return (
    <div className={styles.examples}>
      <ul className={styles.exampleList}>
        {examples.map((key) => (
          <li key={key} className={styles.example}>
            <p className={styles.exampleText}>{t(key)}</p>
            <CopyButton text={t(key)} ariaLabel={t('mcp.examples.copyLabel')} subtle />
          </li>
        ))}
      </ul>

      <div className={styles.promptsBox}>
        <h4 className={styles.subTitle}>{t('mcp.examples.promptsTitle')}</h4>
        <p className={styles.panelText}>{t('mcp.examples.promptsBody')}</p>
        <ul className={styles.promptList}>
          {prompts.map((prompt) => (
            <li key={prompt.name}>
              <code className={styles.inlineCode}>/{prompt.name}</code>
              <span>{t(prompt.description)}</span>
            </li>
          ))}
        </ul>
        <p className={styles.panelHint}>{t('mcp.examples.promptsHint')}</p>
      </div>
    </div>
  )
}
