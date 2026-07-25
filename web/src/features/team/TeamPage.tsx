import { useEffect, useState, type FormEvent } from 'react'
import { KeyRound, Plus, UserRoundCheck, X } from 'lucide-react'
import { api } from '../../api'
import { useI18n } from '../../i18n'
import type { Role, User } from '../../types'

const roles: Role[] = ['member', 'reviewer', 'admin', 'super']

export function TeamPage({ user }: { user: User }) {
  const { t, role: roleLabel } = useI18n()
  const [users, setUsers] = useState<User[]>([])
  const [showForm, setShowForm] = useState(false)
  const [message, setMessage] = useState('')
  const canManage = user.role === 'super' || user.role === 'admin'

  async function load() {
    try {
      const result = await api<{ items: User[] }>('/users')
      setUsers(result.items)
    } catch (error) {
      setMessage(error instanceof Error ? error.message : t('toast.error'))
    }
  }

  useEffect(() => {
    void load()
  }, [])

  async function resetPassword(id: string) {
    try {
      const result = await api<{ temporary_password: string }>(`/users/${id}/reset-password`, {
        method: 'POST',
        body: {},
      })
      setMessage(t('team.tempPassword', { password: result.temporary_password }))
    } catch (error) {
      setMessage(error instanceof Error ? error.message : t('toast.error'))
    }
  }

  async function toggleActive(target: User) {
    try {
      await api(`/users/${target.id}`, {
        method: 'PATCH',
        body: {
          display_name: target.display_name,
          email: target.email,
          department: target.department,
          role: target.role,
          active: !target.active,
        },
      })
      await load()
    } catch (error) {
      setMessage(error instanceof Error ? error.message : t('toast.error'))
    }
  }

  return (
    <div className="page team-page">
      <header className="page-heading">
        <div><h1>{t('team.title')}</h1><p>{t('team.subtitle')}</p></div>
        {canManage && (
          <button className="button button--primary" type="button" onClick={() => setShowForm(true)}>
            <Plus size={18} /> {t('team.add')}
          </button>
        )}
      </header>
      {message && <p className="inline-message" role="status">{message}</p>}
      <div className="team-list">
        <div className="team-list__header">
          <span>{t('team.name')}</span><span>{t('team.department')}</span>
          <span>{t('team.role')}</span><span>{t('team.active')}</span><span />
        </div>
        {users.map((item) => (
          <article className="team-row" key={item.id}>
            <span className="team-row__person">
              <i className="avatar">{item.display_name.split(/\s+/).map((part) => part[0]).join('').slice(0, 2)}</i>
              <span><strong>{item.display_name}</strong><small>@{item.username}{item.email ? ` · ${item.email}` : ''}</small></span>
            </span>
            <span>{item.department}</span>
            <span>{roleLabel(item.role)}</span>
            <button
              className={`account-state ${item.active ? 'is-active' : ''}`}
              type="button"
              disabled={!canManage || item.id === user.id}
              onClick={() => toggleActive(item)}
            >
              {item.active ? t('team.active') : t('team.inactive')}
            </button>
            <span>
              {canManage && item.id !== user.id && (
                <button className="icon-button" type="button" onClick={() => resetPassword(item.id)} title={t('action.resetPassword')}>
                  <KeyRound size={17} />
                </button>
              )}
            </span>
          </article>
        ))}
      </div>
      {showForm && (
        <UserForm
          currentUser={user}
          onClose={() => setShowForm(false)}
          onSaved={() => { setShowForm(false); void load(); setMessage(t('toast.saved')) }}
        />
      )}
    </div>
  )
}

function UserForm({
  currentUser,
  onClose,
  onSaved,
}: {
  currentUser: User
  onClose: () => void
  onSaved: () => void
}) {
  const { t, role: roleLabel } = useI18n()
  const [username, setUsername] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [email, setEmail] = useState('')
  const [department, setDepartment] = useState(currentUser.department)
  const [role, setRole] = useState<Role>('member')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')

  async function submit(event: FormEvent) {
    event.preventDefault()
    try {
      await api('/users', {
        method: 'POST',
        body: {
          username, display_name: displayName, email, department, role, password,
        },
      })
      onSaved()
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : t('toast.error'))
    }
  }

  return (
    <div className="modal-backdrop" role="presentation" onMouseDown={onClose}>
      <section className="modal modal--compact" role="dialog" aria-modal="true" onMouseDown={(event) => event.stopPropagation()}>
        <header className="modal__header">
          <div><h2>{t('team.add')}</h2><p>{currentUser.department}</p></div>
          <button className="icon-button" type="button" onClick={onClose}><X size={20} /></button>
        </header>
        <form className="form-grid" onSubmit={submit}>
          <label className="form-field"><span>{t('team.username')}</span><input value={username} onChange={(event) => setUsername(event.target.value)} required /></label>
          <label className="form-field"><span>{t('team.name')}</span><input value={displayName} onChange={(event) => setDisplayName(event.target.value)} required /></label>
          <label className="form-field"><span>{t('team.email')}</span><input type="email" value={email} onChange={(event) => setEmail(event.target.value)} /></label>
          <label className="form-field"><span>{t('team.department')}</span><input value={department} onChange={(event) => setDepartment(event.target.value)} disabled={currentUser.role !== 'super'} required /></label>
          <label className="form-field"><span>{t('team.role')}</span>
            <select value={role} onChange={(event) => setRole(event.target.value as Role)}>
              {roles.filter((item) => currentUser.role === 'super' || item !== 'super').map((item) => <option key={item} value={item}>{roleLabel(item)}</option>)}
            </select>
          </label>
          <label className="form-field"><span>{t('team.password')}</span><input type="password" value={password} onChange={(event) => setPassword(event.target.value)} minLength={8} required /></label>
          {error && <p className="form-error form-field--wide">{error}</p>}
          <footer className="modal__footer form-field--wide">
            <button className="button button--secondary" type="button" onClick={onClose}>{t('action.cancel')}</button>
            <button className="button button--primary"><UserRoundCheck size={17} /> {t('team.add')}</button>
          </footer>
        </form>
      </section>
    </div>
  )
}
