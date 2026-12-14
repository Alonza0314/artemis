import styles from '../statTile/stat-tile.module.css'

interface StatsCardProps {
  title: string
  value: number | string
  description?: string
  valueColor?: string
}

// StatsCard is a standalone figure outside a list; in a grid of figures use
// StatGrid + StatTile instead.
export default function StatsCard({ title, value, description, valueColor }: StatsCardProps) {
  return (
    <div className={styles.tile}>
      <span className={styles.label}>{title}</span>
      <span className={styles.value} style={valueColor ? { color: valueColor } : undefined}>{value}</span>
      {description && <span className={styles.sub}>{description}</span>}
    </div>
  )
}
