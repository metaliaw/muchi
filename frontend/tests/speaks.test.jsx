import { describe, expect, it } from 'vitest'
import { renderToString } from 'react-dom/server'
import { createSpeaker, LOCALES } from '../src/shared/words.js'
import { Words } from '../src/useWords.jsx'
import AdSpot from '../src/components/AdSpot.jsx'
import CardArt from '../src/components/CardArt.jsx'
import CartPanel from '../src/components/CartPanel.jsx'
import CommunityPanel from '../src/components/CommunityPanel.jsx'
import LocaleToggle from '../src/components/LocaleToggle.jsx'
import MuchiPanel from '../src/components/MuchiPanel.jsx'
import OfferList from '../src/components/OfferList.jsx'
import SearchForm from '../src/components/SearchForm.jsx'
import SearchProgress from '../src/components/SearchProgress.jsx'
import SiteLinks from '../src/components/SiteLinks.jsx'
import SourcesPanel from '../src/components/SourcesPanel.jsx'
import SponsorSpot from '../src/components/SponsorSpot.jsx'
import StoreCardDetail from '../src/components/StoreCardDetail.jsx'

const offer = {
  offer_id: 'o-1', card_name: 'Sol Ring', store: 'La Cripta', amount: '1791', currency: 'CLP',
  url: 'https://example.test/sol-ring', stock_status: 'available', stock_quantity: 3,
  pills: [], best: true, locations: ['Providencia', 'Ñuñoa'], action: 'Ver', metadata: {},
}
const games = [{ reference_key: 'magic', name: 'Magic', languages: [
  { code: 'es', label: 'Español', example: 'Anillo Solar' },
  { code: 'en', label: 'Inglés', example: 'Sol Ring' },
] }]
const state = { id: 'search_1', status: 'running', processed: 1, total: 2, done: false, current_card: 'Sol Ring' }

function render(locale, node) {
  const value = { t: createSpeaker(locale), locale, setLocale() {} }
  return renderToString(<Words.Provider value={value}>{node}</Words.Provider>)
}

const page = (locale) => render(locale, (
  <>
    <LocaleToggle />
    <SiteLinks donationUrl="https://example.test/kofi" socials={[]} />
    <CommunityPanel repositoryUrl="https://example.test/repo" />
    <MuchiPanel book={null} />
    <CardArt card={null} />
    <SearchForm games={games} game="magic" text="Sol Ring" pending limits={{ max_cards: 100, max_quantity: 99 }} />
    <SearchProgress state={state} checked="12:00:00 UTC" />
    <OfferList items={[{ name: 'Sol Ring', quantity: 1, offers: 1, position: 0 }]} offers={[offer]}
               summary={{ lowest_clp: 1791, offers: 1, stores: 1 }} />
    <SourcesPanel />
    <CartPanel searchId="search_1" offers={[offer]} open />
    <AdSpot />
    <SponsorSpot searching />
    <StoreCardDetail offer={offer} game="magic" />
  </>
))

describe('el sitio habla el idioma elegido', () => {
  it('dibuja cada componente en cada idioma sin dejar una clave a la vista', () => {
    for (const locale of LOCALES) {
      const html = page(locale)
      expect(html).not.toMatch(/\b[a-z]+(\.[a-z_]+){1,3}\b(?=<)/)
      expect(html).not.toMatch(/\{\w+\}/)
    }
  })

  it('cambia las palabras y conserva los datos', () => {
    const spanish = page('es')
    const english = page('en')
    expect(spanish).toContain('Qué buscar')
    expect(english).toContain('What to search')
    expect(english).not.toContain('Qué buscar')
    expect(english).toContain('Pickup: Providencia')
    expect(english).toContain('español or inglés')
    for (const html of [spanish, english]) expect(html).toContain('La Cripta')
  })

  it('marca el idioma vigente en el selector', () => {
    expect(render('en', <LocaleToggle />)).toMatch(/class="activo"[^>]*aria-pressed="true"[^>]*>EN</)
  })
})
