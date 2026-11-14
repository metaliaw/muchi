/** Estado de las Fuentes que consulta la API. */
import { useState } from 'react'
import { readSources } from '@shared/api.js'
import Scope from './Scope.jsx'
import { useWords } from '../useWords.jsx'
import '../styles/SourcesPanel.css'

const STATUSES = new Set(['ok', 'available', 'unavailable', 'unknown', 'failed'])
const COLUMNS = new Set(['source', 'status', 'last_success', 'last_failure',
                         'consecutive_failures', 'latency_ms', 'circuit_open_until'])
const showColumn = (t, key) => (COLUMNS.has(key) ? t(`sources.column.${key}`) : key)
function showValue(t, key, value) {
  if (key === 'status') return t(`sources.status.${STATUSES.has(value) ? value : 'other'}`)
  if (key === 'latency_ms') return value === null ? '—' : `${value} ms`
  if (key.startsWith('last_') || key === 'circuit_open_until') {
    return value ? new Date(value).toLocaleString(t('format.date')) : '—'
  }
  return value === null || value === '' ? '—' : String(value)
}

export default function SourcesPanel({ onNerd }) {
  const { t } = useWords()
  const [rows, setRows] = useState(null)
  const [error, setError] = useState('')
  const [open, setOpen] = useState(false)

  // Cerrar no borra lo consultado: volver a abrir lo muestra y lo actualiza.
  async function toggle() {
    const next = !open
    setOpen(next)
    if (!next) return
    onNerd?.()
    setError('')
    try {
      setRows((await readSources()).sources)
    } catch (failure) {
      setError(failure.message)
    }
  }

  const columns = rows?.length ? Object.keys(rows[0]) : []
  return (
    <Scope name="SourcesPanel">
      <section className="mu-panel">
        <button className="mu-ghost" aria-expanded={open} onClick={toggle}>
          {open ? '▾' : '▸'} {t('sources.toggle')}
        </button>
        {open && error && <p className="mu-aviso error">{error}</p>}
        {open && rows?.length > 0 && (
          <table>
            <thead><tr>{columns.map((key) => <th key={key}>{showColumn(t, key)}</th>)}</tr></thead>
            <tbody>
              {rows.map((row, index) => (
                <tr key={index}>{columns.map((key) => <td key={key}>{showValue(t, key, row[key])}</td>)}</tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </Scope>
  )
}
