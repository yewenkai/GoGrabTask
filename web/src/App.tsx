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
import type { User } from './types'

export function App() {
  const { t } = useI18n()
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)
  const [view, setView] = useState<View>('overview')
  const [realtimeVersion, setRealtimeVersion] = useState(0)
  const isPublicBoard = window.location.pathname === '/public'

  const loadSession = useCallback(async () => {
    try {
      const result = await api<{ user: User }>('/auth/me')
      setUser(result.user)
    } catch (error) {
      if (!(error instanceof APIError) || error.status !== 401) {
        console.error(error)
      }
      setUser(null)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    if (isPublicBoard) {
      setLoading(false)
      return
    }
    void loadSession()
  }, [loadSession, isPublicBoard])

  useEffect(() => {
    if (!user) return
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const socket = new WebSocket(`${protocol}//${window.location.host}/api/v1/ws`)
    socket.onmessage = () => setRealtimeVersion((value) => value + 1)
    return () => socket.close()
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
    return <LoginPage onLogin={setUser} />
  }

  return (
    <AppShell user={user} view={view} setView={setView} onLogout={logout}>
      {(view === 'overview' || view === 'tasks') && (
        <Dashboard
          user={user}
          showStats={view === 'overview'}
          realtimeVersion={realtimeVersion}
        />
      )}
      {view === 'preferences' && <PreferencesPage user={user} realtimeVersion={realtimeVersion} />}
      {view === 'team' && <TeamPage user={user} />}
      {view === 'settings' && <SettingsPage user={user} onUserChanged={setUser} />}
    </AppShell>
  )
}
