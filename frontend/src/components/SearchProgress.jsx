/** El Avance de la Búsqueda y la hora del último Estado recibido. */
import { useEffect, useRef, useState } from 'react'
import Scope from './Scope.jsx'
import { useWords } from '../useWords.jsx'
import '../styles/SearchProgress.css'

const KNOWN_STATUSES = new Set([
  'queued', 'running', 'completed', 'completed_with_errors', 'failed', 'cancelled',
])

export default function SearchProgress({ state, checked = '', pollSeconds = 3, unavailable = '', onCancel, children }) {
  const { t } = useWords()
  const ratio = Math.min(Math.max(state.processed / Math.max(state.total, 1), 0), 1)
  const statusLabel = t(`progress.status.${KNOWN_STATUSES.has(state.status) ? state.status : 'unknown'}`)
  const [copied, setCopied] = useState(false)
  const forget = useRef(null)
  useEffect(() => () => clearTimeout(forget.current), [])

  // Copiar el Identificador es la Puerta para retomar la Búsqueda después.
  async function copyIdentifier() {
    try {
      await navigator.clipboard.writeText(state.id)
    } catch {
      return
    }
    setCopied(true)
    clearTimeout(forget.current)
    forget.current = setTimeout(() => setCopied(false), 2000)
  }

  return (
    <Scope name="SearchProgress">
      <section className="mu-panel">
        {children}
        <div className="mu-barra"><div className="mu-barra-int" style={{ width: `${ratio * 100}%` }}></div></div>
        <p>{t('progress.count', { status: statusLabel, processed: state.processed, total: state.total })}</p>
        <div className="mu-id">
          <label className="mu-caption" htmlFor={`id-${state.id}`}>{t('progress.label')}</label>
          <input id={`id-${state.id}`} className="mu-id-campo" value={state.id} readOnly
                 onFocus={(event) => event.target.select()} />
          <button className="mu-ghost" type="button" onClick={copyIdentifier}>
            {copied ? t('progress.copied') : t('progress.copy')}
          </button>
        </div>
        {checked && <p className="mu-caption">{t('progress.checked', { time: checked })}</p>}
        {!state.done && !unavailable && (
          <p className="mu-caption">{t('progress.polling', { seconds: pollSeconds })}</p>
        )}
        {state.current_card && !state.done && (
          <p className="mu-caption">{t('progress.current', { card: state.current_card })}</p>
        )}
        {state.status === 'failed' && (
          <p className="mu-aviso error">{t('progress.failed')}</p>
        )}
        {unavailable && (
          <p className="mu-aviso error">
            {unavailable}
            <span className="mu-caption">{t('progress.stopped')}</span>
          </p>
        )}
        {!state.done && !unavailable && (
          <button className="mu-ghost" onClick={onCancel}>{t('progress.cancel')}</button>
        )}
      </section>
    </Scope>
  )
}
