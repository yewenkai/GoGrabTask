import { useI18n } from '../../i18n'
import type { TaskStatus } from '../../types'

export function StatusBadge({ status }: { status: TaskStatus }) {
  const { status: label } = useI18n()
  return <span className={`status status--${status}`}>{label(status)}</span>
}
