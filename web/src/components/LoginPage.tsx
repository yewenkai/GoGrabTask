import { useState, type FormEvent } from 'react'
import { ArrowRight, CheckCircle2, GitBranch, ShieldCheck } from 'lucide-react'
import { api, apiErrorMessage } from '../api'
import { useI18n } from '../i18n'
import type { User } from '../types'
import { Brand } from './Brand'
import { LanguageToggle } from './LanguageToggle'

export function LoginPage({
  onLogin,
  showDemo,
}: {
  onLogin: (user: User) => void
  showDemo: boolean
}) {
  const { t } = useI18n()
  const [username, setUsername] = useState(showDemo ? 'admin' : '')
  const [password, setPassword] = useState(showDemo ? 'admin123' : '')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  async function submit(event: FormEvent) {
    event.preventDefault()
    setSubmitting(true)
    setError('')
    try {
      const result = await api<{ user: User }>('/auth/login', {
        method: 'POST',
        body: { username, password },
      })
      onLogin(result.user)
    } catch (requestError) {
      setError(apiErrorMessage(requestError, t))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <main className="login-page">
      <section className="login-story">
        <Brand />
        <div className="login-story__content">
          <h1>{t('header.title')}</h1>
          <p>{t('header.subtitle')}</p>
          <ul>
            <li><CheckCircle2 aria-hidden="true" /> {t('stats.open')} → {t('stats.claimed')}</li>
            <li><GitBranch aria-hidden="true" /> {t('detail.activity')}</li>
            <li><ShieldCheck aria-hidden="true" /> Apache-2.0 · 100% open source</li>
          </ul>
        </div>
        <p className="login-story__footer">Go · PostgreSQL · Redis · React</p>
      </section>
      <section className="login-panel">
        <div className="login-panel__top"><LanguageToggle /></div>
        <form className="login-form" onSubmit={submit}>
          <h2>{t('login.title')}</h2>
          <p>{t('login.subtitle')}</p>
          <label>
            <span>{t('login.username')}</span>
            <input
              autoComplete="username"
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              required
            />
          </label>
          <label>
            <span>{t('login.password')}</span>
            <input
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              required
            />
          </label>
          {error && <p className="form-error" role="alert">{error}</p>}
          <button className="button button--primary button--large" disabled={submitting}>
            {submitting ? t('common.loading') : t('login.submit')}
            {!submitting && <ArrowRight size={18} aria-hidden="true" />}
          </button>
          {showDemo && <p className="login-form__demo">{t('login.demo')}</p>}
        </form>
      </section>
    </main>
  )
}
