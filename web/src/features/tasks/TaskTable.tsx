import { ChevronLeft, ChevronRight, Eye } from 'lucide-react'
import { useI18n } from '../../i18n'
import type { Task, User } from '../../types'
import { StatusBadge } from './StatusBadge'

function formatWindow(task: Task, locale: string) {
  if (!task.scheduled_at && !task.claim_deadline) return task.week_key
  const format = new Intl.DateTimeFormat(locale, { month: 'short', day: 'numeric' })
  const start = task.scheduled_at ? format.format(new Date(task.scheduled_at)) : '—'
  const end = task.claim_deadline ? format.format(new Date(task.claim_deadline)) : '—'
  return `${start} – ${end}`
}

export function TaskTable({
  tasks,
  user,
  page,
  total,
  pageSize,
  onPage,
  onSelect,
  onClaim,
}: {
  tasks: Task[]
  user: User
  page: number
  total: number
  pageSize: number
  onPage: (page: number) => void
  onSelect: (task: Task) => void
  onClaim: (task: Task) => void
}) {
  const { t, locale } = useI18n()
  const canClaim = user.role === 'super' || user.role === 'admin' || user.role === 'member'
  const from = total === 0 ? 0 : (page - 1) * pageSize + 1
  const to = Math.min(page * pageSize, total)
  return (
    <div className="task-table-wrap">
      <table className="task-table">
        <thead>
          <tr>
            <th>{t('table.task')}</th>
            <th>{t('table.team')}</th>
            <th>{t('table.window')}</th>
            <th>{t('table.owner')}</th>
            <th>{t('table.status')}</th>
            <th>{t('table.points')}</th>
            <th><span className="sr-only">{t('table.actions')}</span></th>
          </tr>
        </thead>
        <tbody>
          {tasks.map((task) => (
            <tr key={task.id} onDoubleClick={() => onSelect(task)}>
              <td>
                <button className="task-title-button" type="button" onClick={() => onSelect(task)}>
                  <strong>{task.title}</strong>
                  <span>{task.description || task.code}</span>
                </button>
              </td>
              <td>{task.department}</td>
              <td>{formatWindow(task, locale)}</td>
              <td>{task.assignee_name || t('common.unassigned')}</td>
              <td><StatusBadge status={task.status} /></td>
              <td className="points-cell">{task.points}</td>
              <td className="action-cell">
                {task.status === 'open' && canClaim ? (
                  <button className="button button--claim button--small" type="button" onClick={() => onClaim(task)}>
                    {t('action.claim')}
                  </button>
                ) : (
                  <button className="button button--secondary button--small" type="button" onClick={() => onSelect(task)}>
                    <Eye size={15} aria-hidden="true" /> {t('action.view')}
                  </button>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <div className="mobile-task-list">
        {tasks.map((task) => (
          <article className="mobile-task-row" key={task.id}>
            <button className="mobile-task-row__body" type="button" onClick={() => onSelect(task)}>
              <span className="mobile-task-row__heading">
                <strong>{task.title}</strong><StatusBadge status={task.status} />
              </span>
              <span>{task.description}</span>
              <span className="mobile-task-row__meta">
                <b>{task.department}</b><i>{task.points} {t('table.points')}</i><i>{formatWindow(task, locale)}</i>
              </span>
            </button>
            {task.status === 'open' && canClaim && (
              <button className="button button--claim" type="button" onClick={() => onClaim(task)}>
                {t('action.claim')}
              </button>
            )}
          </article>
        ))}
      </div>
      {tasks.length === 0 && <div className="empty-state">{t('table.empty')}</div>}
      <footer className="table-footer">
        <span>{t('pagination.showing', { from, to, total })}</span>
        <div>
          <button className="icon-button" disabled={page <= 1} onClick={() => onPage(page - 1)} aria-label="Previous page">
            <ChevronLeft size={18} />
          </button>
          <span>{page}</span>
          <button className="icon-button" disabled={to >= total} onClick={() => onPage(page + 1)} aria-label="Next page">
            <ChevronRight size={18} />
          </button>
        </div>
      </footer>
    </div>
  )
}
