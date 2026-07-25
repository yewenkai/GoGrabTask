import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { LockKeyhole, Search } from 'lucide-react'
import { api, apiErrorMessage } from '../../api'
import { Brand } from '../../components/Brand'
import { LanguageToggle } from '../../components/LanguageToggle'
import { useI18n } from '../../i18n'
import type { PublicSettings, Task, TaskPage } from '../../types'
import { StatusBadge } from '../tasks/StatusBadge'

export function PublicBoard() {
  const { t, locale } = useI18n()
  const [settings, setSettings] = useState<PublicSettings | null>(null)
  const [tasks, setTasks] = useState<Task[]>([])
  const [password, setPassword] = useState('')
  const [authorizedPassword, setAuthorizedPassword] = useState('')
  const [search, setSearch] = useState('')
  const [error, setError] = useState('')

  const load = useCallback(async (publicPassword: string, query: string) => {
    try {
      const result = await api<TaskPage>(`/public/tasks?page_size=50&search=${encodeURIComponent(query)}`, {
        headers: publicPassword ? { 'X-Public-Password': publicPassword } : undefined,
      })
      setTasks(result.items)
      setAuthorizedPassword(publicPassword)
      setError('')
    } catch (requestError) {
      setError(apiErrorMessage(requestError, t))
    }
  }, [t])

  const loadSettings = useCallback(async () => {
    setError('')
    try {
      const result = await api<PublicSettings>('/public/settings')
      setSettings(result)
      if (result.enabled) await load('', '')
    } catch (requestError) {
      setError(apiErrorMessage(requestError, t))
    }
  }, [load, t])

  useEffect(() => {
    void loadSettings()
  }, [loadSettings])

  function unlock(event: FormEvent) {
    event.preventDefault()
    void load(password, search)
  }

  if (!settings) {
    if (!error) return <div className="app-loading">{t('common.loading')}</div>
    return (
      <main className="service-unavailable">
        <h1>{t('error.serviceUnavailable')}</h1>
        <p>{error}</p>
        <button className="button button--primary" type="button" onClick={() => void loadSettings()}>
          {t('common.retry')}
        </button>
      </main>
    )
  }
  const needsPassword = !settings.enabled && settings.password_required && !authorizedPassword
  const unavailable = !settings.enabled && !settings.password_required

  return (
    <main className="public-board">
      <header className="public-header">
        <Brand />
        <div><span>{t('public.readOnly')}</span><LanguageToggle /></div>
      </header>
      {needsPassword ? (
        <section className="public-gate">
          <LockKeyhole size={30} />
          <h1>{t('public.protected')}</h1>
          <p>{t('public.protectedHelp')}</p>
          <form onSubmit={unlock}>
            <input type="password" value={password} onChange={(event) => setPassword(event.target.value)} placeholder={t('settings.password')} autoFocus />
            <button className="button button--primary">{t('public.open')}</button>
          </form>
          {error && <p className="form-error">{error}</p>}
        </section>
      ) : unavailable ? (
        <section className="public-gate">
          <LockKeyhole size={30} /><h1>{t('public.unavailable')}</h1><p>{t('public.unavailableHelp')}</p>
        </section>
      ) : (
        <section className="public-content">
          <div className="public-heading">
            <div><h1>{t('public.title')}</h1><p>{t('public.subtitle')}</p></div>
            <form className="search-control" onSubmit={(event) => { event.preventDefault(); void load(authorizedPassword, search) }}>
              <Search size={18} /><input value={search} onChange={(event) => setSearch(event.target.value)} placeholder={t('filter.search')} />
            </form>
          </div>
          <div className="public-task-list">
            {tasks.map((task) => (
              <article key={task.id}>
                <div><strong>{task.title}</strong><small>{task.code} · {task.department}</small></div>
                <p>{task.description}</p>
                <span>{task.points} {t('table.points')}</span>
                <span>{task.claim_deadline ? new Intl.DateTimeFormat(locale, { month: 'short', day: 'numeric' }).format(new Date(task.claim_deadline)) : task.week_key}</span>
                <StatusBadge status={task.status} />
              </article>
            ))}
            {tasks.length === 0 && <div className="empty-state">{t('table.empty')}</div>}
          </div>
        </section>
      )}
    </main>
  )
}
