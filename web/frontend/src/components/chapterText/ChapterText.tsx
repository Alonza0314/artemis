import styles from './chapter-text.module.css'

interface ChapterTextProps {
  content: string
  className?: string
}

// ChapterText shows a chapter's plain text for reading: one paragraph per
// line (blank lines are kept as space), in the reading font.
export default function ChapterText({ content, className }: ChapterTextProps) {
  const lines = content.split(/\r?\n/)
  return (
    <div className={`${styles.text} ${className ?? ''}`}>
      {lines.map((line, i) => (
        line.trim() === ''
          ? <p key={i} className={styles.blank} aria-hidden="true" />
          : <p key={i} className={styles.paragraph}>{line}</p>
      ))}
    </div>
  )
}
