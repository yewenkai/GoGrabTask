import { useState, type FormEvent } from 'react'
import { X } from 'lucide-react'
import { api } from '../../api'
import { useI18n } from '../../i18n'
import type { Task } from '../../types'

function currentWeek() {
  const now = new Date()
  const date = new Date(Date.UTC(now.getFullYear(), now.getMonth(), now.getDate()))
  const day = date.getUTCDay() || 7
  date.setUTCDate(date.getUTCDate() + 4 - day)
  const yearStart = new Date(Date.UTC(date.getUTCFullYear(), 0, 1))
  const week = Math.ceil(((date.getTime() - yearStart.getTime()) / 86400000 + 1) / 7)
  return `${date.getUTCFullYear()}W${String(week).padStart(2, '0')}`
}

function localInput(value?: string) {
  if (!value) return ''
  const date = new Date(value)
  const offset = date.getTimezoneOffset() * 60000
  return new Date(date.getTime() - offset).toISOString().slice(0, 16)
}

export function TaskForm({
  task,
  department,
  onClose,
  onSaved,
}: {
  task?: Task
  department: string
  onClose: () => void
  onSaved: (task: Task) => void
}) {
  const { t } = useI18n()
  const [title, setTitle] = useState(task?.title ?? '')
  const [description, setDescription] = useState(task?.description ?? '')
  const [points, setPoints] = useState(task?.points ?? 3)
  const [weekKey, setWeekKey] = useState(task?.week_key ?? currentWeek())
  const [scheduledAt, setScheduledAt] = useState(localInput(task?.scheduled_at))
  const [deadline, setDeadline] = useState(localInput(task?.claim_deadline))
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  async function submit(event: FormEvent) {
    event.preventDefault()
    setSubmitting(true)
    setError('')
    const payload = {
      title,
      description,
      points: Number(points),
      department,
      week_key: weekKey,
      scheduled_at: scheduledAt ? new Date(scheduledAt).toISOString() : null,
      claim_deadline: deadline ? new Date(deadline).toISOString() : null,
      submit_for_review: task?.status === 'revision_needed',
    }
    try {
      const result = await api<{ task: Task }>(task ? `/tasks/${task.id}` : '/tasks', {
        method: task ? 'PATCH' : 'POST',
        body: payload,
      })
      onSaved(result.task)
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : t('toast.error'))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="modal-backdrop" role="presentation" onMouseDown={onClose}>
      <section
        className="modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="task-form-title"
        onMouseDown={(event) => event.stopPropagation()}
      >
        <header className="modal__header">
          <div>
            <h2 id="task-form-title">{t(task ? 'taskForm.editTitle' : 'taskForm.title')}</h2>
            <p>{department}</p>
          </div>
          <button className="icon-button" type="button" onClick={onClose} aria-label={t('action.close')}>
            <X size={20} />
          </button>
        </header>
        <form className="form-grid" onSubmit={submit}>
          <label className="form-field form-field--wide">
            <span>{t('taskForm.name')}</span>
            <input value={title} onChange={(event) => setTitle(event.target.value)} maxLength={200} required autoFocus />
          </label>
          <label className="form-field form-field--wide">
            <span>{t('taskForm.description')}</span>
            <textarea value={description} onChange={(event) => setDescription(event.target.value)} rows={5} />
          </label>
          <label className="form-field">
            <span>{t('taskForm.points')}</span>
            <input type="number" min="0" max="100000" value={points} onChange={(event) => setPoints(Number(event.target.value))} required />
          </label>
          <label className="form-field">
            <span>{t('taskForm.week')}</span>
            <input value={weekKey} onChange={(event) => setWeekKey(event.target.value)} pattern="\d{4}W\d{2}" required />
          </label>
          <label className="form-field">
            <span>{t('taskForm.start')}</span>
            <input type="datetime-local" value={scheduledAt} onChange={(event) => setScheduledAt(event.target.value)} />
          </label>
          <label className="form-field">
            <span>{t('taskForm.deadline')}</span>
            <input type="datetime-local" value={deadline} onChange={(event) => setDeadline(event.target.value)} />
          </label>
          {error && <p className="form-error form-field--wide" role="alert">{error}</p>}
          <footer className="modal__footer form-field--wide">
            <button className="button button--secondary" type="button" onClick={onClose}>{t('action.cancel')}</button>
            <button className="button button--primary" disabled={submitting}>
              {submitting ? t('common.loading') : t(task ? 'action.save' : 'taskForm.create')}
            </button>
          </footer>
        </form>
      </section>
    </div>
  )
}
