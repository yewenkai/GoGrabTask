import { useCallback, useEffect, useState } from 'react'
import { APIError, api } from './api'
import { AppShell, type View } from './components/AppShell'
import { LoginPage } from './components/LoginPage'
import { Dashboard } from './features/tasks/Dashboard'
import { PreferencesPage } from './features/preferences/PreferencesPage'
import { TeamPage } from './features/team/TeamPage'
import { SettingsPage } from './features/settings/SettingsPage'
import { PublicBoard } from './features/public/PublicBoard'
import { useI18n } from './i18n'
import type { AppMeta, User } from './types'

const defaultMeta: AppMeta = {
  name: 'GoGrabTask',
  version: 'dev',
  commit: 'unknown',
  build_time: 'unknown',
  license: 'Apache-2.0',
  open_source: true,
  locales: ['en', 'zh-CN'],
  demo_mode: false,
  max_upload_mb: 25,
}

export function App() {
  const { t } = useI18n()
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)
  const [view, setView] = useState<View>('overview')
  const [realtimeVersion, setRealtimeVersion] = useState(0)
  const [meta, setMeta] = useState<AppMeta>(defaultMeta)
  const [sessionUnavailable, setSessionUnavailable] = useState(false)
  const isPublicBoard = window.location.pathname === '/public'

  const loadSession = useCallback(async () => {
    setLoading(true)
    setSessionUnavailable(false)
    const [metaResult, sessionResult] = await Promise.allSettled([
      api<AppMeta>('/meta'),
      api<{ user: User }>('/auth/me'),
    ])
    if (metaResult.status === 'fulfilled') {
      setMeta(metaResult.value)
    }
    if (sessionResult.status === 'fulfilled') {
      setUser(sessionResult.value.user)
    } else {
      const error = sessionResult.reason
      if (!(error instanceof APIError) || error.status !== 401) {
        setSessionUnavailable(true)
      }
      setUser(null)
    }
    setLoading(false)
  }, [])

  useEffect(() => {
    if (isPublicBoard) {
      setLoading(false)
      return
    }
    void loadSession()
  }, [loadSession, isPublicBoard])

  useEffect(() => {
    const unauthorized = () => setUser(null)
    window.addEventListener('gograbtask:unauthorized', unauthorized)
    return () => window.removeEventListener('gograbtask:unauthorized', unauthorized)
  }, [])

  useEffect(() => {
    if (!user || user.must_change_password) return
    let stopped = false
    let retryTimer = 0
    let attempt = 0
    let socket: WebSocket | null = null
    const connect = () => {
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      socket = new WebSocket(`${protocol}//${window.location.host}/api/v1/ws`)
      socket.onopen = () => { attempt = 0 }
      socket.onmessage = () => setRealtimeVersion((value) => value + 1)
      socket.onclose = () => {
        if (stopped) return
        const delay = Math.min(1000 * 2 ** attempt, 15000)
        attempt += 1
        retryTimer = window.setTimeout(connect, delay)
      }
    }
    connect()
    return () => {
      stopped = true
      window.clearTimeout(retryTimer)
      socket?.close()
    }
  }, [user])

  async function logout() {
    await api('/auth/logout', { method: 'POST' }).catch(() => undefined)
    setUser(null)
  }

  if (loading) {
    return <div className="app-loading">{t('common.loading')}</div>
  }
  if (isPublicBoard) {
    return <PublicBoard />
  }
  if (!user) {
    if (sessionUnavailable) {
      return (
        <main className="service-unavailable">
          <h1>{t('error.serviceUnavailable')}</h1>
          <p>{t('error.serviceUnavailableHelp')}</p>
          <button className="button button--primary" type="button" onClick={() => void loadSession()}>
            {t('common.retry')}
          </button>
        </main>
      )
    }
    return <LoginPage onLogin={setUser} showDemo={meta.demo_mode} />
  }

  const navigationLocked = user.must_change_password
  const activeView = navigationLocked ? 'settings' : view
  return (
    <AppShell
      user={user}
      view={activeView}
      setView={setView}
      onLogout={logout}
      navigationLocked={navigationLocked}
    >
      {(activeView === 'overview' || activeView === 'tasks') && (
        <Dashboard
          user={user}
          showStats={activeView === 'overview'}
          realtimeVersion={realtimeVersion}
          maxUploadMB={meta.max_upload_mb}
        />
      )}
      {activeView === 'preferences' && <PreferencesPage user={user} realtimeVersion={realtimeVersion} />}
      {activeView === 'team' && <TeamPage user={user} />}
      {activeView === 'settings' && <SettingsPage user={user} meta={meta} onUserChanged={setUser} />}
    </AppShell>
  )
}
