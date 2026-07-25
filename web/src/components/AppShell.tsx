import type { ReactNode } from 'react'
import {
  ClipboardList,
  Gauge,
  Heart,
  LogOut,
  Settings,
  Users,
} from 'lucide-react'
import { useI18n } from '../i18n'
import type { User } from '../types'
import { Brand } from './Brand'
import { LanguageToggle } from './LanguageToggle'

export type View = 'overview' | 'tasks' | 'preferences' | 'team' | 'settings'

const nav = [
  { id: 'overview' as const, label: 'nav.overview', icon: Gauge },
  { id: 'tasks' as const, label: 'nav.tasks', icon: ClipboardList },
  { id: 'preferences' as const, label: 'nav.preferences', icon: Heart },
  { id: 'team' as const, label: 'nav.team', icon: Users },
  { id: 'settings' as const, label: 'nav.settings', icon: Settings },
]

export function AppShell({
  user,
  view,
  setView,
  onLogout,
  navigationLocked = false,
  children,
}: {
  user: User
  view: View
  setView: (view: View) => void
  onLogout: () => void
  navigationLocked?: boolean
  children: ReactNode
}) {
  const { t, role } = useI18n()
  const initials = user.display_name
    .split(/\s+/)
    .map((part) => part[0])
    .join('')
    .slice(0, 2)
    .toUpperCase()
  return (
    <div className="app-shell">
      <aside className="sidebar">
        <Brand />
        <nav className="sidebar__nav" aria-label="Primary">
          {nav.map(({ id, label, icon: Icon }) => (
            <button
              key={id}
              className={view === id ? 'is-active' : ''}
              onClick={() => setView(id)}
              disabled={navigationLocked && id !== 'settings'}
              type="button"
            >
              <Icon size={20} strokeWidth={1.8} aria-hidden="true" />
              <span>{t(label)}</span>
            </button>
          ))}
        </nav>
        <div className="sidebar__account">
          <div className="team-switcher">
            <Users size={18} aria-hidden="true" />
            <span><strong>{user.department}</strong><small>{t('common.currentTeam')}</small></span>
          </div>
          <button className="account-row" type="button" onClick={() => setView('settings')}>
            <span className="avatar">{initials}</span>
            <span><strong>{user.display_name}</strong><small>{role(user.role)}</small></span>
          </button>
          <div className="sidebar__utilities">
            <LanguageToggle inverse />
            <button type="button" onClick={onLogout}>
              <LogOut size={17} aria-hidden="true" /><span>{t('common.signOut')}</span>
            </button>
          </div>
        </div>
      </aside>
      <header className="mobile-header">
        <Brand />
        <div className="mobile-header__actions">
          <LanguageToggle />
          <button className="avatar" type="button" onClick={() => setView('settings')}>
            {initials}
          </button>
        </div>
      </header>
      <section className="app-main">{children}</section>
      <nav className="bottom-nav" aria-label="Mobile navigation">
        {nav.slice(0, 4).map(({ id, label, icon: Icon }) => (
          <button
            key={id}
            type="button"
            className={view === id ? 'is-active' : ''}
            onClick={() => setView(id)}
            disabled={navigationLocked}
          >
            <Icon size={23} strokeWidth={1.8} aria-hidden="true" />
            <span>{t(label)}</span>
          </button>
        ))}
      </nav>
    </div>
  )
}
