import { useEffect, useState, type FormEvent } from 'react'
import { ExternalLink, Globe2, KeyRound, Languages, Scale } from 'lucide-react'
import { api, apiErrorMessage } from '../../api'
import { useI18n } from '../../i18n'
import type { AppMeta, PublicSettings, User } from '../../types'

export function SettingsPage({
  user,
  meta,
  onUserChanged,
}: {
  user: User
  meta: AppMeta
  onUserChanged: (user: User) => void
}) {
  const { t, locale, setLocale } = useI18n()
  const [settings, setSettings] = useState<PublicSettings | null>(null)
  const [publicOpen, setPublicOpen] = useState(false)
  const [publicPassword, setPublicPassword] = useState('')
  const [clearPassword, setClearPassword] = useState(false)
  const [oldPassword, setOldPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [message, setMessage] = useState('')

  useEffect(() => {
    void api<PublicSettings>('/public/settings')
      .then((result) => {
        setSettings(result)
        setPublicOpen(result.enabled)
      })
      .catch((error) => setMessage(apiErrorMessage(error, t)))
  }, [t])

  async function savePublic(event: FormEvent) {
    event.preventDefault()
    try {
      const result = await api<PublicSettings>('/settings/public', {
        method: 'PUT',
        body: {
          enabled: publicOpen,
          password: publicPassword,
          clear_password: clearPassword,
        },
      })
      setSettings(result)
      setPublicPassword('')
      setClearPassword(false)
      setMessage(t('toast.saved'))
    } catch (error) {
      setMessage(apiErrorMessage(error, t))
    }
  }

  async function changePassword(event: FormEvent) {
    event.preventDefault()
    try {
      await api('/auth/change-password', {
        method: 'POST',
        body: { old_password: oldPassword, new_password: newPassword },
      })
      const result = await api<{ user: User }>('/auth/me')
      onUserChanged(result.user)
      setOldPassword('')
      setNewPassword('')
      setMessage(t('toast.saved'))
    } catch (error) {
      setMessage(apiErrorMessage(error, t))
    }
  }

  return (
    <div className="page settings-page">
      <header className="page-heading">
        <div><h1>{t('settings.title')}</h1><p>{user.display_name} · {user.department}</p></div>
      </header>
      {user.must_change_password && (
        <p className="inline-message inline-message--warning" role="alert">
          {t('settings.passwordRequired')}
        </p>
      )}
      {message && <p className="inline-message" role="status">{message}</p>}
      <div className="settings-sections">
        <section className="settings-section">
          <div className="settings-section__intro">
            <Languages size={22} /><div><h2>{t('settings.language')}</h2><p>English / 简体中文</p></div>
          </div>
          <select value={locale} onChange={(event) => setLocale(event.target.value as 'en' | 'zh-CN')}>
            <option value="en">English</option>
            <option value="zh-CN">简体中文</option>
          </select>
        </section>

        {user.role === 'super' && settings && (
          <section className="settings-section settings-section--form">
            <div className="settings-section__intro">
              <Globe2 size={22} />
              <div><h2>{t('settings.public')}</h2><p>{t('settings.publicHelp')}</p></div>
              <a className="text-button" href="/public" target="_blank">
                <ExternalLink size={15} /> /public
              </a>
            </div>
            <form className="settings-form" onSubmit={savePublic}>
              <label className="toggle-row">
                <input type="checkbox" checked={publicOpen} onChange={(event) => setPublicOpen(event.target.checked)} />
                <span>{t('settings.enabled')}</span>
              </label>
              {!publicOpen && (
                <>
                  <label className="form-field">
                    <span>{t('settings.password')} {settings.password_required ? '••••••••' : ''}</span>
                    <input type="password" value={publicPassword} onChange={(event) => setPublicPassword(event.target.value)} minLength={8} />
                  </label>
                  <label className="toggle-row">
                    <input type="checkbox" checked={clearPassword} onChange={(event) => setClearPassword(event.target.checked)} />
                    <span>{t('settings.clearPassword')}</span>
                  </label>
                </>
              )}
              <button className="button button--primary">{t('action.save')}</button>
            </form>
          </section>
        )}

        <section className="settings-section settings-section--form">
          <div className="settings-section__intro">
            <KeyRound size={22} /><div><h2>{t('settings.security')}</h2><p>@{user.username}</p></div>
          </div>
          <form className="settings-form settings-form--inline" onSubmit={changePassword}>
            <label className="form-field"><span>{t('settings.currentPassword')}</span><input type="password" value={oldPassword} onChange={(event) => setOldPassword(event.target.value)} required /></label>
            <label className="form-field"><span>{t('settings.newPassword')}</span><input type="password" value={newPassword} onChange={(event) => setNewPassword(event.target.value)} minLength={8} required /></label>
            <button className="button button--primary">{t('action.save')}</button>
          </form>
        </section>

        <section className="settings-section settings-section--about">
          <div className="settings-section__intro">
            <Scale size={22} />
            <div>
              <h2>{t('settings.about')}</h2>
              <p>{t('settings.aboutText')}</p>
              <small className="build-version">{meta.version} · {meta.commit}</small>
            </div>
          </div>
          <a className="button button--secondary button--small" href="https://www.apache.org/licenses/LICENSE-2.0" target="_blank" rel="noreferrer">
            Apache License 2.0 <ExternalLink size={14} />
          </a>
        </section>
      </div>
    </div>
  )
}
