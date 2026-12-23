import { describe, expect, it } from 'vitest'
import { renderToString } from 'react-dom/server'
import { createSpeaker } from '../src/shared/words.js'
import { Words } from '../src/useWords.jsx'
import OfferList from '../src/components/OfferList.jsx'

const row = (id, store, changes = {}) => ({
  offer_id: id, card_name: 'Sol Ring', card_type: 'sol ring', store, amount: '5000', currency: 'CLP',
  price_clp: 5000, url: `https://example.test/${id}`, stock_status: 'available', pills: [],
  locations: [], action: 'Ver', metadata: {}, ...changes,
})

function render(locale, offers) {
  const value = { t: createSpeaker(locale), locale, setLocale() {} }
  return renderToString(<Words.Provider value={value}><OfferList offers={offers} /></Words.Provider>)
}

const dollar = { ck_usd: '4.00', ck_date: '2026-12-23', store_dollar: 1250, store_dollar_level: 'above' }

describe('el Dólar de la tienda en la lista de Ofertas', () => {
  it('Se Dibuja junto al Precio con su Flecha, su Color y su Ayuda', () => {
    const html = render('es', [row('a', 'Cara', dollar)])
    expect(html).toContain('class="mu-dolar above"')
    expect(html).toContain('▲')
    expect(html).toContain('≈ $1.250 / USD CK')
    expect(html).toContain('Card Kingdom cobra US$ 4.00 por esta carta')
    expect(html).toContain('Es más que el MUCHI Dólar.')
    expect(html).toContain('Precios de Card Kingdom del 2026-12-23.')
  })

  it('Dice el Nivel como Texto dentro de la Insignia, no solo en un Atributo', () => {
    // Un aria-label en un span sin rol no lo lee un lector de pantalla, y el title no
    // se ve al tocar: el Texto Escondido a la Vista es lo que llega a todos.
    const html = render('es', [row('a', 'Cara', dollar)])
    expect(html).toMatch(/<span class="mu-solo-lector">Card Kingdom cobra US\$ 4\.00[^<]*Es más que el MUCHI Dólar\./)
    expect(html).not.toMatch(/class="mu-dolar [^>]*aria-label=/)
  })

  it('Marca con Asterisco y Explica cuando la Copia no es NM en Inglés', () => {
    const played = render('es', [row('a', 'Jugada', { ...dollar, store_dollar_caveat: 'condition' })])
    expect(played).toContain('class="mu-dolar above con-salvedad"')
    expect(played).toContain('≈ $1.250 / USD CK*')
    expect(played).toContain('está más jugada')
    const foreign = render('es', [row('a', 'Español', { ...dollar, store_dollar_caveat: 'language' })])
    expect(foreign).toContain('no está en inglés')
    const both = render('es', [row('a', 'Ambas', { ...dollar, store_dollar_caveat: 'both' })])
    expect(both).toContain('más jugada y no está en inglés')
    const english = render('en', [row('a', 'Played', { ...dollar, store_dollar_caveat: 'condition' })])
    expect(english).toContain('≈ $1,250 / CK USD*')
    expect(english).toContain('more played')
  })

  it('Sin Salvedad no lleva Asterisco ni Nota', () => {
    const html = render('es', [row('a', 'Limpia', { ...dollar, store_dollar_caveat: null })])
    expect(html).not.toContain('con-salvedad')
    expect(html).not.toContain('USD CK*')
    expect(html).not.toContain('más jugada')
  })

  it('Lleva la Flecha hacia Abajo y el Verde cuando la Tienda cobra menos', () => {
    const html = render('es', [row('a', 'Barata', { ...dollar, store_dollar: 900, store_dollar_level: 'below' })])
    expect(html).toContain('class="mu-dolar below"')
    expect(html).toContain('▼')
    expect(html).toContain('Es menos que el MUCHI Dólar.')
  })

  it('Igual al MUCHI Dólar no lleva Flecha', () => {
    const html = render('es', [row('a', 'Justa', { ...dollar, store_dollar: 1000, store_dollar_level: 'equal' })])
    expect(html).toContain('class="mu-dolar equal"')
    expect(html).not.toContain('▲')
    expect(html).not.toContain('▼')
  })

  it('Habla en inglés con el Formato del Idioma', () => {
    const html = render('en', [row('a', 'Cara', dollar)])
    expect(html).toContain('≈ $1,250 / CK USD')
    expect(html).toContain('Card Kingdom charges US$ 4.00')
  })

  it('Sin Dato no Dibuja nada ni Ofrece ese Orden', () => {
    const html = render('es', [row('a', 'Sin dato')])
    expect(html).not.toContain('mu-dolar')
    expect(html).not.toContain('Dólar de la tienda')
  })

  it('Ofrece Ordenar por Precio, Tienda, Dólar de la tienda y Cerca mío', () => {
    const html = render('es', [row('a', 'Cara', dollar)])
    for (const word of ['Ordenar por', 'Precio', 'Tienda', 'Dólar de la tienda', 'Cerca mío']) {
      expect(html).toContain(word)
    }
  })

  it('Separa lo que se Ve de lo que se Compra: Ordenar es una Cosa y Marcar Copias otra', () => {
    const html = render('es', [row('a', 'Cara', dollar)])
    // "Repartir por" parecía un segundo Orden. Ahora cada Selector dice qué Hace.
    expect(html).not.toContain('Repartir por')
    expect(html).toContain('Marcar copias')
    expect(html).toContain('MUCHI marca las copias que pides según esta regla; puedes cambiarlas a mano.')
    expect(html.indexOf('Ordenar por')).toBeLessThan(html.indexOf('Marcar copias'))
    expect(html).toContain('Las más baratas')
    expect(html).toContain('Todas en una tienda')
  })

  it('Pone Ordenar y los Filtros de la Lista en un Solo Renglón y la Compra en Otro', () => {
    const html = render('es', [row('a', 'Cara', dollar)])
    expect(html.match(/class="mu-filtros mu-filtros--lista"/g)).toHaveLength(1)
    expect(html.match(/class="mu-filtros mu-filtros--compra"/g)).toHaveLength(1)
    const list = html.slice(html.indexOf('mu-filtros--lista'), html.indexOf('mu-filtros--compra'))
    expect(list).toContain('Ordenar por')
    expect(list).not.toContain('Marcar copias')
  })

  it('Lo Dice en Inglés con las mismas Palabras de la Interfaz', () => {
    const html = render('en', [row('a', 'Cara', dollar)])
    expect(html).not.toContain('Allocate by')
    expect(html).toContain('Mark copies')
    expect(html).toContain('Cheapest')
    expect(html).toContain('All from one store')
  })
})
