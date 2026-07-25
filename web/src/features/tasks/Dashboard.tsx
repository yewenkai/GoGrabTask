import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  CheckCircle2,
  Clock3,
  Download,
  Inbox,
  Plus,
  Search,
  UserRound,
} from 'lucide-react'
import { api, apiErrorMessage } from '../../api'
import { useI18n } from '../../i18n'
import type { DashboardStats, Task, TaskPage, TaskStatus, User } from '../../types'
import { TaskDrawer } from './TaskDrawer'
import { TaskForm } from './TaskForm'
import { TaskTable } from './TaskTable'

type Scope = 'all' | 'mine' | 'review'

const statusOptions: TaskStatus[] = [
  'pending_review', 'revision_needed', 'scheduled', 'open', 'claimed',
  'waiting_review', 'submission_fix', 'completed', 'voided',
]

export function Dashboard({
  user,
  showStats,
  realtimeVersion,
  maxUploadMB,
}: {
  user: User
  showStats: boolean
  realtimeVersion: number
  maxUploadMB: number
}) {
  const { t, status: statusLabel } = useI18n()
  const [tasks, setTasks] = useState<Task[]>([])
  const [stats, setStats] = useState<DashboardStats>({ open: 0, claimed: 0, waiting_review: 0, completed_week: 0 })
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const [search, setSearch] = useState('')
  const [debouncedSearch, setDebouncedSearch] = useState('')
  const [status, setStatus] = useState('')
  const [week, setWeek] = useState('')
  const [scope, setScope] = useState<Scope>('all')
  const [weeks, setWeeks] = useState<string[]>([])
  const [selected, setSelected] = useState<Task | null>(null)
  const [editing, setEditing] = useState<Task | undefined>()
  const [showForm, setShowForm] = useState(false)
  const [toast, setToast] = useState('')
  const [loadError, setLoadError] = useState('')
  const pageSize = 20
  const canCreate = user.role === 'super' || user.role === 'admin' || user.role === 'reviewer'

  useEffect(() => {
    const timer = window.setTimeout(() => setDebouncedSearch(search), 250)
    return () => window.clearTimeout(timer)
  }, [search])

  const load = useCallback(async () => {
    setLoading(true)
    setLoadError('')
    const query = new URLSearchParams({
      page: String(page),
      page_size: String(pageSize),
      ...(debouncedSearch ? { search: debouncedSearch } : {}),
      ...(status ? { status } : {}),
      ...(week ? { week_key: week } : {}),
      ...(scope !== 'all' ? { scope } : {}),
    })
    try {
      const [pageResult, statsResult, weeksResult] = await Promise.all([
        api<TaskPage>(`/tasks?${query}`),
        api<DashboardStats>('/dashboard/stats'),
        api<{ items: string[] }>('/weeks'),
      ])
      setTasks(pageResult.items)
      setTotal(pageResult.total)
      setStats(statsResult)
      setWeeks(weeksResult.items)
      setSelected((current) => current ? pageResult.items.find((item) => item.id === current.id) ?? current : null)
    } catch (error) {
      setLoadError(apiErrorMessage(error, t))
    } finally {
      setLoading(false)
    }
  }, [page, debouncedSearch, status, week, scope, t])

  useEffect(() => {
    void load()
  }, [load, realtimeVersion])

  useEffect(() => setPage(1), [debouncedSearch, status, week, scope])

  const cards = useMemo(() => [
    { label: t('stats.open'), value: stats.open, icon: Inbox, color: 'blue' },
    { label: t('stats.claimed'), value: stats.claimed, icon: UserRound, color: 'green' },
    { label: t('stats.review'), value: stats.waiting_review, icon: Clock3, color: 'orange' },
    { label: t('stats.completed'), value: stats.completed_week, icon: CheckCircle2, color: 'purple' },
  ], [stats, t])

  async function claim(task: Task) {
    try {
      const result = await api<{ task: Task }>(`/tasks/${task.id}/claim`, { method: 'POST', body: {} })
      showToast(t('toast.claimed'))
      setSelected((current) => current?.id === result.task.id ? result.task : current)
      await load()
    } catch (error) {
      showToast(apiErrorMessage(error, t))
    }
  }

  function showToast(message: string) {
    setToast(message)
    window.setTimeout(() => setToast(''), 3200)
  }

  function exportTasks() {
    const query = new URLSearchParams({
      ...(debouncedSearch ? { search: debouncedSearch } : {}),
      ...(status ? { status } : {}),
      ...(week ? { week_key: week } : {}),
      ...(scope !== 'all' ? { scope } : {}),
    })
    window.location.href = `/api/v1/tasks/export?${query}`
  }

  return (
    <div className="dashboard">
      <header className="page-heading">
        <div>
          <h1>{showStats ? t('header.title') : t('nav.tasks')}</h1>
          <p>{t('header.subtitle')}</p>
        </div>
        <div className="page-heading__actions">
          {canCreate && (
            <button className="button button--primary" type="button" onClick={() => { setEditing(undefined); setShowForm(true) }}>
              <Plus size={18} /> {t('action.newTask')}
            </button>
          )}
          <button className="button button--secondary" type="button" onClick={exportTasks}>
            <Download size={17} /> {t('action.export')}
          </button>
        </div>
      </header>

      {showStats && (
        <section className="stats-strip" aria-label="Task statistics">
          {cards.map(({ label, value, icon: Icon, color }) => (
            <div className="stat" key={label}>
              <span><small>{label}</small><strong className={`text-${color}`}>{value}</strong></span>
              <i><Icon size={20} strokeWidth={1.8} /></i>
            </div>
          ))}
        </section>
      )}

      <section className="task-workspace">
        <div className="task-tabs" role="tablist">
          {([
            ['all', 'tabs.all'],
            ['mine', 'tabs.mine'],
            ['review', 'tabs.review'],
          ] as const).map(([id, label]) => (
            <button key={id} role="tab" aria-selected={scope === id} className={scope === id ? 'is-active' : ''} onClick={() => setScope(id)}>
              {t(label)}
            </button>
          ))}
        </div>
        <div className="task-filters">
          <label className="search-control">
            <Search size={18} aria-hidden="true" />
            <input value={search} onChange={(event) => setSearch(event.target.value)} placeholder={t('filter.search')} />
          </label>
          <select aria-label={t('filter.status')} value={status} onChange={(event) => setStatus(event.target.value)}>
            <option value="">{t('filter.status')}: {t('filter.all')}</option>
            {statusOptions.map((value) => <option value={value} key={value}>{statusLabel(value)}</option>)}
          </select>
          <select aria-label={t('filter.week')} value={week} onChange={(event) => setWeek(event.target.value)}>
            <option value="">{t('filter.week')}: {t('filter.all')}</option>
            {weeks.map((value) => <option value={value} key={value}>{value}</option>)}
          </select>
        </div>
        {loadError && tasks.length === 0 ? (
          <div className="workspace-error" role="alert">
            <span>{loadError}</span>
            <button className="button button--secondary button--small" type="button" onClick={() => void load()}>
              {t('common.retry')}
            </button>
          </div>
        ) : loading && tasks.length === 0 ? (
          <div className="workspace-loading">{t('common.loading')}</div>
        ) : (
          <TaskTable
            tasks={tasks}
            user={user}
            page={page}
            total={total}
            pageSize={pageSize}
            onPage={setPage}
            onSelect={setSelected}
            onClaim={claim}
          />
        )}
      </section>

      {selected && (
        <TaskDrawer
          task={selected}
          user={user}
          maxUploadMB={maxUploadMB}
          onClose={() => setSelected(null)}
          onEdit={(task) => { setEditing(task); setShowForm(true) }}
          onChanged={(task, message) => {
            setSelected(task)
            showToast(message)
            void load()
          }}
        />
      )}
      {showForm && (
        <TaskForm
          task={editing}
          department={user.department}
          onClose={() => setShowForm(false)}
          onSaved={(task) => {
            setShowForm(false)
            setSelected(task)
            showToast(t('toast.saved'))
            void load()
          }}
        />
      )}
      {toast && <div className="toast" role="status">{toast}</div>}
    </div>
  )
}
