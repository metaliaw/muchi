import GoogleAd from './GoogleAd.jsx'
import Scope from './Scope.jsx'
import { useWords } from '../useWords.jsx'
import '../styles/AdSpot.css'

// La Publicidad de Google solo Vive en Producción: en Develop y local el
// Espacio se Marca con un Placeholder para no ensuciar las Métricas.
export default function AdSpot({ environment = '', client = '', slot = '' }) {
  const { t } = useWords()
  if (environment === 'production' && client && slot) return <GoogleAd client={client} slot={slot} />
  return (
    <Scope name="AdSpot">
      <aside className="mu-aviso" aria-label={t('ads.label')}>
        <span className="mu-aviso__marca">{t('ads.label')}</span>
        <p className="mu-caption">{t('ads.placeholder')}</p>
      </aside>
    </Scope>
  )
}
