import { useCallback, useEffect, useState } from 'react'
import { Check, GripVertical, ListOrdered, Sparkles } from 'lucide-react'
import { api, apiErrorMessage } from '../../api'
import { useI18n } from '../../i18n'
import type { Preference, PublicSettings, Task, TaskPage, User } from '../../types'
import { StatusBadge } from '../tasks/StatusBadge'

export function PreferencesPage({
  user,
  realtimeVersion,
}: {
  user: User
  realtimeVersion: number
}) {
  const { t } = useI18n()
  const [weeks, setWeeks] = useState<string[]>([])
  const [week, setWeek] = useState('')
  const [tasks, setTasks] = useState<Task[]>([])
  const [selected, setSelected] = useState<string[]>([])
  const [maxChoices, setMaxChoices] = useState(3)
  const [message, setMessage] = useState('')
  const [loading, setLoading] = useState(true)
  const canAssign = user.role === 'super' || user.role === 'admin'

  useEffect(() => {
    void Promise.all([
      api<{ items: string[] }>('/weeks'),
      api<PublicSettings>('/public/settings'),
    ]).then(([weekResult, settings]) => {
      setWeeks(weekResult.items)
      setWeek((current) => current || weekResult.items[0] || '')
      setMaxChoices(settings.max_preferences)
    }).catch((error) => {
      setMessage(apiErrorMessage(error, t))
      setLoading(false)
    })
  }, [t])

  const load = useCallback(async () => {
    if (!week) {
      setLoading(false)
      return
    }
    setLoading(true)
    try {
      const [taskResult, preferenceResult] = await Promise.all([
        api<TaskPage>(`/tasks?week_key=${encodeURIComponent(week)}&page_size=100`),
        api<{ items: Preference[] }>(`/preferences?week_key=${encodeURIComponent(week)}&user_id=${user.id}`),
      ])
      setTasks(taskResult.items.filter((task) =>
        (task.status === 'scheduled' || task.status === 'open') && !task.assignee_id,
      ))
      setSelected(
        preferenceResult.items
          .filter((item) => item.user_id === user.id)
          .sort((a, b) => a.rank - b.rank)
          .map((item) => item.task_id),
      )
    } catch (error) {
      setMessage(apiErrorMessage(error, t))
    } finally {
      setLoading(false)
    }
  }, [week, user.id, t])

  useEffect(() => {
    void load()
  }, [load, realtimeVersion])

  function toggle(taskID: string) {
    setMessage('')
    setSelected((current) => {
      if (current.includes(taskID)) return current.filter((id) => id !== taskID)
      if (current.length >= maxChoices) return current
      return [...current, taskID]
    })
  }

  async function save() {
    try {
      await api('/preferences/me', {
        method: 'PUT',
        body: { week_key: week, task_ids: selected },
      })
      setMessage(t('preferences.saved'))
    } catch (error) {
      setMessage(apiErrorMessage(error, t))
    }
  }

  async function assign() {
    try {
      const result = await api<{ count: number }>('/preferences/assign', {
        method: 'POST',
        body: { week_key: week },
      })
      setMessage(t('preferences.assigned', { count: result.count }))
      await load()
    } catch (error) {
      setMessage(apiErrorMessage(error, t))
    }
  }

  return (
    <div className="page preferences-page">
      <header className="page-heading">
        <div>
          <h1>{t('preferences.title')}</h1>
          <p>{t('preferences.subtitle')}</p>
        </div>
        <div className="page-heading__actions">
          <select value={week} onChange={(event) => setWeek(event.target.value)} aria-label={t('filter.week')}>
            {weeks.map((item) => <option value={item} key={item}>{item}</option>)}
          </select>
          {canAssign && (
            <button className="button button--secondary" type="button" onClick={assign} disabled={!week}>
              <Sparkles size={17} /> {t('action.assign')}
            </button>
          )}
          <button className="button button--primary" type="button" onClick={save} disabled={!week}>
            <Check size={17} /> {t('action.save')}
          </button>
        </div>
      </header>
      <div className="preference-guide">
        <ListOrdered size={22} />
        <span>{t('preferences.help', { count: maxChoices })}</span>
        <strong>{selected.length}/{maxChoices}</strong>
      </div>
      {message && <p className="inline-message" role="status">{message}</p>}
      {loading ? (
        <div className="workspace-loading">{t('common.loading')}</div>
      ) : tasks.length === 0 ? (
        <div className="empty-state empty-state--large">{t('preferences.none')}</div>
      ) : (
        <div className="preference-list">
          {tasks.map((task) => {
            const rank = selected.indexOf(task.id)
            return (
              <button
                className={`preference-row${rank >= 0 ? ' is-selected' : ''}`}
                type="button"
                key={task.id}
                onClick={() => toggle(task.id)}
              >
                <GripVertical size={18} aria-hidden="true" />
                <span className="preference-row__rank">
                  {rank >= 0 ? t('preferences.rank', { rank: rank + 1 }) : '—'}
                </span>
                <span className="preference-row__task">
                  <strong>{task.title}</strong>
                  <small>{task.code} · {task.department}</small>
                </span>
                <StatusBadge status={task.status} />
                <span>{task.points} {t('table.points')}</span>
                <span>{task.preference_count} {t('nav.preferences')}</span>
              </button>
            )
          })}
        </div>
      )}
    </div>
  )
}
