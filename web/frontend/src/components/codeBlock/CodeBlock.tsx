import CopyButton from './CopyButton'
import styles from './code-block.module.css'

interface CodeBlockProps {
  code: string
  // a caption above the code, e.g. a file name (already translated)
  caption?: string
  // what the copy button copies, for screen readers
  copyLabel?: string
}

// CodeBlock shows a snippet in monospace with a copy button
export default function CodeBlock({ code, caption, copyLabel }: CodeBlockProps) {
  return (
    <figure className={styles.block}>
      <div className={styles.head}>
        <figcaption className={styles.caption}>{caption}</figcaption>
        <CopyButton text={code} ariaLabel={copyLabel} />
      </div>
      <pre className={styles.pre}><code>{code}</code></pre>
    </figure>
  )
}
