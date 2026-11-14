import { useEffect, useState } from 'react'
import { loadAds } from '@shared/adsense.js'
import Scope from './Scope.jsx'
import { useWords } from '../useWords.jsx'
import '../styles/GoogleAd.css'

export default function GoogleAd({ client, slot }) {
  const { t } = useWords()
  const [failed, setFailed] = useState(false)
  useEffect(() => {
    loadAds(client)
      .then(() => { (window.adsbygoogle = window.adsbygoogle || []).push({}) })
      .catch(() => setFailed(true))
  }, [client])
  return (
    <Scope name="GoogleAd">
      <aside className="mu-google" aria-label={t('ads.label')}>
        <span className="mu-google__marca">{t('ads.label')}</span>
        {failed
          ? <p className="mu-caption">{t('ads.fallback')}</p>
          : <ins className="adsbygoogle" data-ad-client={client} data-ad-slot={slot}
                 data-ad-format="auto" data-full-width-responsive="true"></ins>}
      </aside>
    </Scope>
  )
}
