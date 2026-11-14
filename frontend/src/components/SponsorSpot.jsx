import Scope from './Scope.jsx'
import { useWords } from '../useWords.jsx'
import '../styles/SponsorSpot.css'

export default function SponsorSpot({ searching = false, sponsorName = '', sponsorText = '', sponsorUrl = '' }) {
  const { t } = useWords()
  const genericText = t(searching ? 'sponsor.searching' : 'sponsor.done')
  return (
    <Scope name="SponsorSpot">
      <aside className="mu-patrocinio" aria-label={t('ads.label')}>
        <span className="mu-patrocinio__marca">{sponsorName ? t('sponsor.promoted') : t('sponsor.free')}</span>
        {sponsorName
          ? <p><strong>{sponsorName}</strong>{sponsorText && <span>{sponsorText}</span>}</p>
          : <p><strong>{t('sponsor.title')}</strong><span>{genericText}</span></p>}
        {sponsorUrl && (
          <a href={sponsorUrl} target="_blank" rel="sponsored noopener noreferrer">{t('sponsor.meet')}</a>
        )}
      </aside>
    </Scope>
  )
}
