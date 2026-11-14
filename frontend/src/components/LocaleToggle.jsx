/** The site language, one button per catalog. */
import { LOCALES } from '@shared/words.js'
import { useWords } from '../useWords.jsx'
import Scope from './Scope.jsx'
import '../styles/LocaleToggle.css'

export default function LocaleToggle() {
  const { t, locale, setLocale } = useWords()
  return (
    <Scope name="LocaleToggle">
      <div className="mu-idioma" role="group" aria-label={t('locale.label')}>
        {LOCALES.map((code) => (
          <button key={code} type="button" lang={code} title={t(`locale.${code}`)}
                  className={code === locale ? 'activo' : undefined}
                  aria-pressed={code === locale} onClick={() => setLocale(code)}>
            {code.toUpperCase()}
          </button>
        ))}
      </div>
    </Scope>
  )
}
