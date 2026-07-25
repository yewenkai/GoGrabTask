import { useEffect, useState, type FormEvent } from 'react'
import {
  CalendarDays,
  Check,
  Download,
  FileUp,
  Pencil,
  RotateCcw,
  Send,
  UserRound,
  Users,
  X,
} from 'lucide-react'
import { api } from '../../api'
import { useI18n } from '../../i18n'
import type { Task, TaskEvent, User } from '../../types'
import { StatusBadge } from './StatusBadge'

function formatDate(value: string | undefined, locale: string, withTime = false) {
  if (!value) return '—'
  return new Intl.DateTimeFormat(locale, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    ...(withTime ? { hour: '2-digit', minute: '2-digit' } : {}),
  }).format(new Date(value))
}

export function TaskDrawer({
  task,
  user,
  onClose,
  onChanged,
  onEdit,
}: {
  task: Task
  user: User
  onClose: () => void
  onChanged: (task: Task, message: string) => void
  onEdit: (task: Task) => void
}) {
  const { t, locale } = useI18n()
  const [events, setEvents] = useState<TaskEvent[]>([])
  const [users, setUsers] = useState<User[]>([])
  const [comment, setComment] = useState('')
  const [feedback, setFeedback] = useState(task.feedback ?? '')
  const [file, setFile] = useState<File | null>(null)
  const [assigneeID, setAssigneeID] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const elevated = user.role === 'super' || user.role === 'admin'
  const canReviewTask = user.role === 'super' || user.role === 'admin' || user.role === 'reviewer'
  const isAssignee = task.assignee_id === user.id
  const canEdit = user.role === 'super' ||
    (user.role === 'admin' && task.department === user.department) ||
    (task.created_by_id === user.id && ['pending_review', 'revision_needed'].includes(task.status))

  useEffect(() => {
    void api<{ items: TaskEvent[] }>(`/tasks/${task.id}/events`)
      .then((result) => setEvents(result.items))
      .catch(() => setEvents([]))
    if (task.status === 'claimed' || task.status === 'submission_fix') {
      void api<{ items: User[] }>('/users')
        .then((result) => setUsers(result.items.filter((item) => item.active)))
        .catch(() => setUsers([]))
    }
  }, [task.id, task.status])

  async function action(path: string, body?: unknown) {
    setBusy(true)
    setError('')
    try {
      const result = await api<{ task: Task }>(`/tasks/${task.id}${path}`, {
        method: 'POST',
        body: body ?? {},
      })
      onChanged(result.task, t('toast.updated'))
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : t('toast.error'))
    } finally {
      setBusy(false)
    }
  }

  async function submitWork(event: FormEvent) {
    event.preventDefault()
    const form = new FormData()
    form.set('feedback', feedback)
    if (file) form.set('material', file)
    setBusy(true)
    setError('')
    try {
      const result = await api<{ task: Task }>(`/tasks/${task.id}/submission`, {
        method: 'POST',
        body: form,
      })
      onChanged(result.task, t('toast.updated'))
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : t('toast.error'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="drawer-backdrop" role="presentation" onMouseDown={onClose}>
      <aside
        className="task-drawer"
        role="dialog"
        aria-modal="true"
        aria-labelledby="drawer-title"
        onMouseDown={(event) => event.stopPropagation()}
      >
        <header className="drawer__header">
          <div>
            <h2 id="drawer-title">{task.title}</h2>
            <p>{task.code}</p>
          </div>
          <button className="icon-button" type="button" onClick={onClose} aria-label={t('action.close')}>
            <X size={21} />
          </button>
        </header>
        <div className="drawer__scroll">
          <div className="drawer__status-line">
            <StatusBadge status={task.status} />
            <span>{task.points} {t('table.points')}</span>
            {canEdit && (
              <button className="text-button" type="button" onClick={() => onEdit(task)}>
                <Pencil size={15} /> {t('action.edit')}
              </button>
            )}
          </div>
          <dl className="metadata-list">
            <div><dt><Users size={17} /> {t('table.team')}</dt><dd>{task.department}</dd></div>
            <div>
              <dt><CalendarDays size={17} /> {t('detail.schedule')}</dt>
              <dd>{formatDate(task.scheduled_at, locale)} – {formatDate(task.claim_deadline, locale)}</dd>
            </div>
            <div><dt><UserRound size={17} /> {t('detail.createdBy')}</dt><dd>{task.created_by_name}</dd></div>
            <div><dt><CalendarDays size={17} /> {t('detail.createdOn')}</dt><dd>{formatDate(task.created_at, locale, true)}</dd></div>
          </dl>

          <section className="drawer-section">
            <h3>{t('detail.description')}</h3>
            <p className="description-text">{task.description || '—'}</p>
          </section>

          {(task.feedback || task.has_material) && (
            <section className="drawer-section submission-summary">
              <h3>{t('detail.feedback')}</h3>
              {task.feedback && <p>{task.feedback}</p>}
              {task.has_material && (
                <a className="button button--secondary button--small" href={`/api/v1/tasks/${task.id}/material`}>
                  <Download size={16} /> {task.material_name || t('detail.material')}
                </a>
              )}
            </section>
          )}

          {task.audit_comment && (
            <section className="drawer-section audit-note">
              <h3>{t('detail.comment')}</h3>
              <p>{task.audit_comment}</p>
            </section>
          )}

          <section className="drawer-section">
            <h3>{t('detail.activity')}</h3>
            <ol className="timeline">
              {events.map((event, index) => (
                <li key={event.id}>
                  <span className={index === events.length - 1 ? 'timeline__dot timeline__dot--current' : 'timeline__dot'}>
                    {index !== events.length - 1 && <Check size={13} />}
                  </span>
                  <div>
                    <strong>{t(`event.${event.event_type}`)}</strong>
                    <small>{event.actor_name || 'GoGrabTask'} · {formatDate(event.created_at, locale, true)}</small>
                    {event.comment && <p>{event.comment}</p>}
                  </div>
                </li>
              ))}
              {events.length === 0 && <li className="timeline__empty">{t('detail.noActivity')}</li>}
            </ol>
          </section>

          {(task.status === 'claimed' || task.status === 'submission_fix') && isAssignee && (
            <form className="drawer-section submission-form" onSubmit={submitWork}>
              <h3>{t('action.submit')}</h3>
              <label className="form-field">
                <span>{t('submission.feedback')}</span>
                <textarea rows={4} value={feedback} onChange={(event) => setFeedback(event.target.value)} />
              </label>
              <label className="upload-control">
                <FileUp size={20} />
                <span>{file?.name ?? t('submission.file')}</span>
                <input type="file" accept=".pdf,.docx,.xlsx,.png,.jpg,.jpeg,.zip" onChange={(event) => setFile(event.target.files?.[0] ?? null)} />
              </label>
              <button className="button button--primary" disabled={busy || (!feedback.trim() && !file)}>
                <Send size={17} /> {t('action.submit')}
              </button>
            </form>
          )}

          {(task.status === 'pending_review' && canReviewTask) ||
          (task.status === 'waiting_review' && elevated) ? (
            <section className="drawer-section review-controls">
              <label className="form-field">
                <span>{t('detail.comment')}</span>
                <textarea rows={3} value={comment} onChange={(event) => setComment(event.target.value)} />
              </label>
            </section>
          ) : null}

          {(task.status === 'claimed' || task.status === 'submission_fix') && (isAssignee || elevated) && users.length > 0 && (
            <section className="drawer-section transfer-controls">
              <h3>{t('action.transfer')}</h3>
              <div className="inline-control">
                <select value={assigneeID} onChange={(event) => setAssigneeID(event.target.value)}>
                  <option value="">{t('action.chooseAssignee')}</option>
                  {users.filter((item) => item.id !== task.assignee_id).map((item) => (
                    <option value={item.id} key={item.id}>{item.display_name} · {item.department}</option>
                  ))}
                </select>
                <button className="button button--secondary" type="button" disabled={!assigneeID || busy} onClick={() => action('/transfer', { assignee_id: assigneeID })}>
                  {t('action.transfer')}
                </button>
              </div>
            </section>
          )}
          {error && <p className="form-error drawer-error" role="alert">{error}</p>}
        </div>

        <footer className="drawer__footer">
          <button className="button button--secondary" type="button" onClick={onClose}>{t('action.close')}</button>
          <div className="drawer__actions">
            {task.status === 'open' && (user.role === 'member' || elevated) && (
              <button className="button button--claim" disabled={busy} onClick={() => action('/claim')}>
                {t('action.claimTask')}
              </button>
            )}
            {task.status === 'scheduled' && elevated && (
              <button className="button button--primary" disabled={busy} onClick={() => action('/window', { open: true })}>
                {t('action.open')}
              </button>
            )}
            {task.status === 'open' && elevated && (
              <button className="button button--secondary" disabled={busy} onClick={() => action('/window', { open: false })}>
                {t('action.closeWindow')}
              </button>
            )}
            {task.status === 'pending_review' && canReviewTask && (
              <>
                <button className="button button--secondary" disabled={busy || !comment.trim()} onClick={() => action('/review', { action: 'reject', comment })}>
                  {t('action.reject')}
                </button>
                <button className="button button--primary" disabled={busy} onClick={() => action('/review', { action: 'approve', comment })}>
                  {t('action.approve')}
                </button>
              </>
            )}
            {(task.status === 'claimed' || task.status === 'submission_fix') && (isAssignee || elevated) && (
              <button className="button button--secondary" disabled={busy} onClick={() => action('/return')}>
                <RotateCcw size={16} /> {t('action.return')}
              </button>
            )}
            {task.status === 'waiting_review' && elevated && (
              <>
                <button className="button button--secondary" disabled={busy || !comment.trim()} onClick={() => action('/submission-review', { action: 'request_changes', comment })}>
                  {t('action.requestChanges')}
                </button>
                <button className="button button--primary" disabled={busy} onClick={() => action('/submission-review', { action: 'approve', comment })}>
                  {t('action.approve')}
                </button>
              </>
            )}
          </div>
        </footer>
      </aside>
    </div>
  )
}
