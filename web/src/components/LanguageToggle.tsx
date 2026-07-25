import { Languages } from 'lucide-react'
import { useI18n } from '../i18n'

export function LanguageToggle({ inverse = false }: { inverse?: boolean }) {
  const { locale, setLocale } = useI18n()
  return (
    <button
      className={`language-toggle${inverse ? ' language-toggle--inverse' : ''}`}
      type="button"
      onClick={() => setLocale(locale === 'en' ? 'zh-CN' : 'en')}
      aria-label={locale === 'en' ? '切换到中文' : 'Switch to English'}
    >
      <Languages size={18} aria-hidden="true" />
      <span>{locale === 'en' ? 'English' : '中文'}</span>
    </button>
  )
}
