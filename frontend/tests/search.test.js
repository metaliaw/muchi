/** Las Páginas que el BFF manda de a una, acumuladas de este Lado. */
import { describe, expect, it } from 'vitest'
import {
  BY_EDITION, BY_PRICE, SORT_DOLLAR, SORT_NEARBY, SORT_PRICE, SORT_STORE, groupByCardType, hasStoreCatalog, isSearchExpired, limitOf,
  pickable, replacePositions, startSearch, withResults, withState, withStock,
  spreadUnits, sortRows, storeDollarOf, summarizeOffers, topOf, UNCOUNTED_UNITS, describeLanguages } from '../src/shared/search.js'

const offer = (position, card, price, store, amount = price) =>
  ({ position, card_name: card, price_clp: price, store, currency: 'CLP', amount })

describe('las Páginas acumuladas', () => {
  it('La Fila nueva Reemplaza a la de su misma Posición', () => {
    const current = [offer(1, 'sol ring', 1000, 'una'), offer(2, 'sol ring', 2000, 'otra')]

    const mixed = replacePositions(current, [offer(2, 'sol ring', 1500, 'otra')])

    expect(mixed.map((row) => row.price_clp)).toEqual([1000, 1500])
  })
})

describe('el Vencimiento de una Búsqueda guardada', () => {
  it('Evita consultar la que ya venció según la Fecha del Servidor', () => {
    const saved = { expires_at: '2026-10-25T12:00:00Z' }

    expect(isSearchExpired(saved, Date.parse('2026-10-25T12:00:00Z'))).toBe(true)
    expect(isSearchExpired(saved, Date.parse('2026-10-25T11:59:59Z'))).toBe(false)
    expect(isSearchExpired({}, Date.parse('2026-10-25T12:00:00Z'))).toBe(false)
  })
})

describe('el Resumen de lo acumulado', () => {
  it('Cuenta sobre todo lo que llegó, no sobre la última Página', () => {
    const rows = [offer(1, 'sol ring', 1000, 'una'), offer(2, 'sol ring', 500, 'otra'),
                  offer(3, 'mox', 9000, 'una')]

    expect(summarizeOffers(rows)).toEqual({
      lowest_clp: 500, offers: 3, cards: 2, stores: 2,
    })
  })

  it('Sin Precio en Pesos no hay barata que Nombrar', () => {
    expect(summarizeOffers([{ ...offer(1, 'sol ring', 0, 'una'), price_clp: null }])
      .lowest_clp).toBeNull()
  })
})

describe('los Grupos por Tipo de Carta', () => {
  it('Conservan el Orden en que las Filas llegaron', () => {
    const rows = [offer(1, 'sol ring', 1000, 'una'), offer(2, 'mox', 9000, 'otra'),
                  offer(3, 'sol ring', 1200, 'otra')]

    expect(groupByCardType(rows).map((group) => [group.card, group.rows.length]))
      .toEqual([['sol ring', 2], ['mox', 1]])
  })
})

describe('la Oferta que se Puede comprar', () => {
  it('Una Agotada no se Compra; una en Duda sí', () => {
    expect(pickable({ stock_status: 'unavailable' })).toBe(false)
    expect(pickable({ stock_status: 'unknown' })).toBe(true)
    expect(pickable({ stock_status: 'available' })).toBe(true)
  })
})

describe('la Tienda cuyo Catálogo vive en Moxfield', () => {
  it('Abre la Vista propia desde el Origen o el Enlace', () => {
    expect(hasStoreCatalog({ source: 'moxfield' })).toBe(true)
    expect(hasStoreCatalog({ metadata: { catalog: 'Moxfield deck' } })).toBe(true)
    expect(hasStoreCatalog({ url: 'https://www.moxfield.com/decks/abc' })).toBe(true)
    expect(hasStoreCatalog({ source: 'shopify', url: 'https://tienda.cl/carta' })).toBe(false)
  })
})

describe('la Cantidad repartida sobre lo que se Ve', () => {
  const offer = (id, price, stock = null) =>
    ({ offer_id: id, price_clp: price, stock_status: 'unknown', stock_quantity: stock })
  const group = (card, rows) => ({ card, rows })
  const four = () => 4

  it('Toma una sola de la Tienda que no Cuenta lo suyo', () => {
    // Cuatro Copias de un Stock que nadie Contó Prometerían tres que ninguna
    // Tienda Prometió. Lo que no Alcanza se Queda sin repartir, a la vista.
    const groups = [group('sol ring', [offer('of-2', 200), offer('of-1', 100)])]

    expect(spreadUnits(groups, four)).toEqual({ 'of-1': 1, 'of-2': 1 })
  })

  it('Reparte hasta lo que cada Tienda Declara', () => {
    const groups = [group('sol ring', [
      offer('of-1', 100, 1), offer('of-2', 200, 2), offer('of-3', 300)])]

    expect(spreadUnits(groups, four)).toEqual({ 'of-1': 1, 'of-2': 2, 'of-3': 1 })
  })

  it('Se Salta la Agotada y la que Declara cero', () => {
    const groups = [group('sol ring', [
      { ...offer('of-1', 100), stock_status: 'unavailable' },
      offer('of-2', 200, 0),
      offer('of-3', 300)])]

    expect(spreadUnits(groups, four)).toEqual({ 'of-3': 1 })
  })

  it('Cada Carta Lleva su propia Cuenta', () => {
    const groups = [group('sol ring', [offer('of-1', 100)]),
                    group('mox', [offer('of-9', 900)])]

    expect(spreadUnits(groups, (row) => (row.card === 'mox' ? 1 : 3)))
      .toEqual({ 'of-1': 1, 'of-9': 1 })
  })
})

describe('el Criterio del Reparto', () => {
  const offer = (id, price, edition, stock = null) =>
    ({ offer_id: id, price_clp: price, edition, stock_quantity: stock,
       stock_status: 'unknown' })
  const groups = [{ card: 'sol ring', rows: [
    offer('of-otc-1', 100, 'otc', 1),
    offer('of-cmm', 200, 'cmm', 4),
    offer('of-otc-2', 300, 'otc', 3),
  ] }]
  const four = () => 4

  it('Por Precio, la Cantidad Baja sobre las más baratas', () => {
    expect(spreadUnits(groups, four, BY_PRICE)).toEqual({ 'of-otc-1': 1, 'of-cmm': 3 })
  })

  it('Por Edición, Sale entera de la que Alcance más barato', () => {
    // otc también Cubre las cuatro, pero Sale 1.000 contra 800.
    expect(spreadUnits(groups, four, BY_EDITION)).toEqual({ 'of-cmm': 4 })
  })

  it('Cubrir Manda sobre Ahorrar', () => {
    // La Edición barata Deja dos Copias afuera: no Sirve, aunque Sea la barata.
    const short = [{ card: 'sol ring', rows: [
      offer('of-barata', 100, 'otc', 2), offer('of-cara', 500, 'cmm', 4)] }]

    expect(spreadUnits(short, four, BY_EDITION)).toEqual({ 'of-cara': 4 })
  })

  it('Sin Edición que Cubra, Vuelve al Precio', () => {
    const scattered = [{ card: 'sol ring', rows: [
      offer('of-a', 100, 'otc', 1), offer('of-b', 200, 'cmm', 1)] }]

    expect(spreadUnits(scattered, four, BY_EDITION)).toEqual({ 'of-a': 1, 'of-b': 1 })
  })
})


describe('el Tope de una Oferta', () => {
  it('es lo que la Tienda Declara tener', () => {
    expect(topOf({ stock_quantity: 2 })).toBe(2)
    expect(limitOf({ stock_quantity: 2 })).toBe(2)
  })

  it('sin Cuenta Declarada Vale una Copia', () => {
    // La Tienda Contestó que Queda, no Cuántas Quedan: Ofrecer cuatro Copias
    // de un Stock que nadie Contó Prometería tres que la Tienda no Prometió.
    expect(topOf({ stock_status: 'available' })).toBe(UNCOUNTED_UNITS)
    expect(limitOf({ stock_status: 'available' })).toBe(1)
  })

  it('un Cero Declarado no Deja poner ninguna', () => {
    // Contar cero es Negar: esa Oferta ya no Lleva Selector.
    expect(topOf({ stock_quantity: 0 })).toBe(0)
    expect(pickable({ stock_status: 'available', stock_quantity: 0 })).toBe(false)
  })
})

describe('el Campo anuncia los Idiomas del Juego', () => {
  const spanish = { code: 'es', label: 'Español', example: 'Anillo solar' }
  const english = { code: 'en', label: 'Inglés', example: 'Sol Ring' }
  const german = { code: 'de', label: 'Alemán', example: 'Sonnenring' }

  it('Junta Etiquetas y Ejemplos tal como el Juego los Declara', () => {
    expect(describeLanguages([spanish, english])).toEqual({
      names: 'español o inglés', examples: '«Anillo solar» o «Sol Ring»',
    })
  })

  it('Separa con comas hasta la última', () => {
    expect(describeLanguages([spanish, english, german]).names)
      .toBe('español, inglés o alemán')
  })

  it('Un solo Idioma no lleva conjunción', () => {
    expect(describeLanguages([english]).names).toBe('inglés')
  })

  it('Sin Idiomas no hay nada que Anunciar', () => {
    expect(describeLanguages(undefined)).toBeNull()
    expect(describeLanguages([])).toBeNull()
  })
})

describe('Búsqueda como Dato', () => {
  it('Siente solo las Llaves que Cambiaron', () => {
    const first = withState(startSearch('s1'), { status: 'queued', game: 'magic' })
    expect(first.game).toBe('magic')
    const second = withState(first.search, { status: 'running', game: 'magic' })
    expect(second.search.stateChanges).toEqual(['status'])
  })

  it('Acumula Páginas sin Mutar la anterior', () => {
    const before = startSearch('s1')
    const { search, game } = withResults(before, {
      items: [{ position: 0, name: 'Sol Ring', game: 'magic' }],
      offers: [], cursor: 3, has_more: true,
    })
    expect(before.items).toEqual([])
    expect(search.items).toHaveLength(1)
    expect([search.cursor, search.hasMore, game]).toEqual([3, true, 'magic'])
  })

  it('Mueve la Corona solo en los Tipos comprobados', () => {
    const search = { ...startSearch('s1'), offers: [
      { offer_id: 'a', card_type: 'x', best: true },
      { offer_id: 'b', card_type: 'x', best: false },
      { offer_id: 'c', card_type: 'y', best: true },
    ] }
    const next = withStock(search, { offers: [], best: [{ card_type: 'x', offer_id: 'b' }] })
    expect(next.offers.map((row) => row.best)).toEqual([false, true, true])
    expect(next.stocked).toBe(true)
  })
})

describe('el Orden de las Ofertas', () => {
  const row = (store, price, dollar = null) => ({ store, price_clp: price, store_dollar: dollar })

  it('Por Precio Conserva el Orden del BFF, en una Copia', () => {
    const rows = [row('Zeta', 1), row('Alfa', 2)]
    const sorted = sortRows(rows, SORT_PRICE)
    expect(sorted).toEqual(rows)
    expect(sorted).not.toBe(rows)
  })

  it('Por Tienda va Alfabético y deja el Orden de Precio dentro de cada Tienda', () => {
    const sorted = sortRows([row('Zeta', 1), row('Alfa', 3), row('Alfa', 2)], SORT_STORE)
    expect(sorted.map((one) => [one.store, one.price_clp])).toEqual([['Alfa', 3], ['Alfa', 2], ['Zeta', 1]])
  })

  it('Por Tienda ignora Tildes y Mayúsculas, y no se Cae sin Nombre', () => {
    const sorted = sortRows([row('Zeta', 1), row('álamo', 2), row('Alamo', 3), row(undefined, 4)], SORT_STORE)
    expect(sorted.map((one) => one.price_clp)).toEqual([4, 2, 3, 1])
  })

  it('Por Dólar de la tienda va de menor a mayor y las Ofertas sin Dato van al Final', () => {
    const sorted = sortRows([row('a', 1, 1300), row('b', 2), row('c', 3, 900), row('d', 4, null)], SORT_DOLLAR)
    expect(sorted.map((one) => one.store)).toEqual(['c', 'a', 'b', 'd'])
  })

  it('Por Dólar acepta Filas que no traen el Campo', () => {
    expect(() => sortRows([{ store: 'a' }, row('b', 1, 900)], SORT_DOLLAR)).not.toThrow()
  })

  it('Por Cercanía sin Origen no mueve nada', () => {
    const rows = [row('Zeta', 1), row('Alfa', 2)]
    expect(sortRows(rows, SORT_NEARBY, null)).toEqual(rows)
  })

  it('Por Cercanía pone la Tienda más cercana primero', () => {
    const near = { store: 'Cerca', location: { lat: -33.45, lng: -70.66 } }
    const far = { store: 'Lejos', location: { lat: -41.47, lng: -72.94 } }
    expect(sortRows([far, near], SORT_NEARBY, { lat: -33.4, lng: -70.6 }).map((one) => one.store))
      .toEqual(['Cerca', 'Lejos'])
  })
})

describe('el Dólar de la tienda de una Oferta', () => {
  it('Trae el Valor, el Nivel y la Marca que no depende del Color', () => {
    expect(storeDollarOf({ store_dollar: 1250, store_dollar_level: 'above', ck_usd: '4.00', ck_date: '2026-12-23' }))
      .toEqual({ value: 1250, level: 'above', mark: '▲', usd: '4.00', date: '2026-12-23', caveat: '' })
    expect(storeDollarOf({ store_dollar: 900, store_dollar_level: 'below' }).mark).toBe('▼')
    expect(storeDollarOf({ store_dollar: 1000, store_dollar_level: 'equal' }).mark).toBe('')
  })

  it('No dice nada sin Dato', () => {
    expect(storeDollarOf({ store_dollar: null })).toBeNull()
    expect(storeDollarOf({})).toBeNull()
    expect(storeDollarOf(null)).toBeNull()
  })

  it('Trae la Salvedad cuando la Oferta no compara lo mismo que Card Kingdom', () => {
    const base = { store_dollar: 900, store_dollar_level: 'below' }
    expect(storeDollarOf({ ...base, store_dollar_caveat: 'condition' }).caveat).toBe('condition')
    expect(storeDollarOf({ ...base, store_dollar_caveat: 'language' }).caveat).toBe('language')
    expect(storeDollarOf({ ...base, store_dollar_caveat: 'both' }).caveat).toBe('both')
    expect(storeDollarOf({ ...base, store_dollar_caveat: null }).caveat).toBe('')
    expect(storeDollarOf({ ...base, store_dollar_caveat: 'rara' }).caveat).toBe('')
  })

  it('Un Nivel que no Conoce se Lee como Igual', () => {
    expect(storeDollarOf({ store_dollar: 1000, store_dollar_level: 'raro' }).level).toBe('equal')
  })
})
