import { distanceKm, sortByDistance } from './nearby.js'

/** La Búsqueda que se está mirando: su Estado y lo que ya llegó de ella.
 *
 * El BFF manda cada Ciclo una Página, no el Total. Estas Funciones acumulan
 * las Páginas y rehacen el Resumen sobre lo acumulado, porque el `summary`
 * del BFF describe la Página que viaja y no las anteriores. Es el Gemelo de
 * `server/presenter.py` — la misma Decisión, del otro lado de la Frontera.
 */

/** Las Filas nuevas mandan: una Posición que vuelve reemplaza a la anterior. */
export function replacePositions(current, incoming) {
  const positions = new Set(incoming.map((row) => row.position ?? row.item_position))
  return [...current.filter((row) => !positions.has(row.position ?? row.item_position)),
          ...incoming]
}

/** El Tipo de Carta al que pertenece una Fila. El BFF ya lo nombró. */
const cardTypeOf = (row) => row.card_type || row.card_name || ''

/** Cuenta lo acumulado sin reemplazar la Ganadora validada por el BFF. */
export function summarizeOffers(rows) {
  const prices = rows.filter((row) => row.price_clp != null).map((row) => row.price_clp)
  return {
    lowest_clp: prices.length ? Math.min(...prices) : null,
    offers: rows.length,
    cards: new Set(rows.map(cardTypeOf)).size,
    stores: new Set(rows.map((row) => row.store)).size,
  }
}

/** Agrupa las Filas por Tipo de Carta conservando el Orden en que llegaron. */
export function groupByCardType(rows) {
  const groups = new Map()
  rows.forEach((row) => {
    const card = cardTypeOf(row)
    if (!groups.has(card)) {
      groups.set(card, { card, name: row.card_label || row.card_name, rows: [] })
    }
    groups.get(card).rows.push(row)
  })
  return [...groups.values()]
}

/** Los Tipos no se mezclan; adentro, cada Moneda en su Bloque y la barata primero. */
const byCardThenPrice = (left, right) =>
  cardTypeOf(left).localeCompare(cardTypeOf(right)) ||
  left.currency.localeCompare(right.currency) ||
  Number(left.amount) - Number(right.amount)

/** Si una Oferta se Puede comprar.
 *
 * Una Agotada no. Se Sigue Mostrando —su Precio Dice algo del Mercado— pero
 * sin Selector: Ofrecerla sería Ofrecer lo que la Tienda ya Negó.
 */
export function pickable(offer) {
  // Contar cero es Negar. Una Tienda que Cuenta sus Copias y Llega a cero ya
  // Dijo que no, Diga lo que Diga la Etiqueta.
  return offer.stock_status !== 'unavailable' && declaredStock(offer) !== 0
}

/** Llena la Cantidad pedida con estas Ofertas, de la barata a la cara.
 *
 * De cada Tienda se Toma hasta lo que Declara Tener, y una sola de la que no
 * Cuenta: el Reparto Reparte lo mismo que el Selector Deja Elegir, y llenar
 * cuatro Copias en un Casillero que Topa en una Dejaría el Carrito Mintiendo.
 * Devuelve también lo que Quedó sin cubrir y lo que Costaría, para Poder
 * Comparar dos Maneras de Llenar la misma Lista.
 */
function fillFrom(rows, asked) {
  const picks = {}
  let left = asked
  let cost = 0
  const sorted = [...rows].sort(
    (one, other) => (one.price_clp ?? Infinity) - (other.price_clp ?? Infinity))
  for (const offer of sorted) {
    if (left <= 0) break
    const take = Math.min(left, topOf(offer))
    if (take <= 0 || !offer.offer_id) continue
    picks[offer.offer_id] = take
    cost += take * (offer.price_clp ?? 0)
    left -= take
  }
  return { picks, left, cost }
}

/** Cuántas Copias Declara una Tienda, o cero cuando no lo Dice.
 *
 * Es un Número solo cuando la Tienda lo Dijo: la mayoría Contesta que sí Tiene
 * y no Cuánto, y Suponer una Cifra Convertiría un Silencio en una Promesa.
 */
export const declaredStock = (offer) =>
  typeof offer?.stock_quantity === 'number' && offer.stock_quantity >= 0
    ? offer.stock_quantity : null

/** Hasta dónde Alcanza una Oferta.
 *
 * Con Cuenta Declarada, hasta lo que la Tienda Dijo. Sin ella, una sola: la
 * Tienda Contestó que Queda, no Cuántas Quedan, y Ofrecer cuatro Copias de un
 * Stock que nadie Contó es Prometer tres que la Tienda no Prometió.
 */
export const topOf = (offer) => {
  const counted = declaredStock(offer)
  return counted === null ? UNCOUNTED_UNITS : counted
}

/** El segundo Número del Contador: hasta dónde se Puede llegar en esta Tienda. */
export const limitOf = (offer) => topOf(offer)

/** Lo que Vale una Tienda que no Cuenta lo suyo: una Copia, hasta que Cuente. */
export const UNCOUNTED_UNITS = 1

// -------------------------------------------- lo que se Escribe en la Lista
// La Lista se Escribe a mano, Línea por Línea, y cada Línea Puede Llevar su
// Cantidad adelante. Muchi Mira la Línea donde está el Cursor y Ofrece el
// Final del Nombre; Aceptar Cambia esa Línea y ninguna otra.

/** La Cantidad adelante, como la Lee el BFF: `4x Sol Ring`, `4 Sol Ring`. */
const ORDER_QUANTITY = /^(\s*\d{1,3}\s*[xX]?\s+)(.*)$/

/** El Nombre sin Acentos ni Espacios de más, como lo Compara la API. */
export const foldName = (value) => (value || '')
  .normalize('NFKD').replace(/[\u0300-\u036f]/g, '')
  .toLowerCase().split(/\s+/).filter(Boolean).join(' ')

/** La Fecha del Servidor evita consultar un Resultado ya vencido. */
export function isSearchExpired(saved, now = Date.now()) {
  const expiration = Date.parse(saved?.expires_at || '')
  return Number.isFinite(expiration) && expiration <= now
}

/** Una Línea Partida en lo que no es Nombre y el Nombre. */
export function splitOrder(line) {
  const found = ORDER_QUANTITY.exec(line)
  if (!found) return { prefix: '', name: line }
  return { prefix: found[1], name: found[2] }
}

/** Dónde Empieza y dónde Termina la Línea que Lleva el Cursor. */
export function lineAround(text, caret) {
  const at = Math.max(0, Math.min(caret, text.length))
  const start = text.lastIndexOf('\n', at - 1) + 1
  const after = text.indexOf('\n', at)
  return { start, end: after === -1 ? text.length : after }
}

/** El Nombre completo que Sigue a lo Escrito, o nada.
 *
 * Solo Vale la Sugerencia que Empieza por lo Escrito: completar el Final es
 * Terminar la Palabra de quien Escribe, no Cambiarle la Carta. Y solo si Agrega
 * algo, porque Ofrecer lo mismo que ya está escrito no es una Sugerencia.
 */
export function completionFor(typed, suggestions) {
  const written = foldName(typed)
  if (!written) return ''
  const found = (suggestions || []).find((name) => {
    const folded = foldName(name)
    return folded.startsWith(written) && folded !== written
  })
  return found || ''
}

/** Lo que el Campo Anuncia de los Idiomas que su Juego Declara.
 *
 * Los Idiomas, su Etiqueta y su Ejemplo los Dice la API: aquí solo se
 * Juntan en Frase. Sin Idiomas no hay Nada que Anunciar, y Vuelve nulo.
 */
export function describeLanguages(languages, or = 'o') {
  const declared = (languages || []).filter((row) => row.label && row.example)
  if (!declared.length) return null
  const join = (words) => (words.length > 1
    ? `${words.slice(0, -1).join(', ')} ${or} ${words.at(-1)}` : words[0])
  return {
    names: join(declared.map((row) => row.label.toLowerCase())),
    examples: join(declared.map((row) => `«${row.example}»`)),
  }
}

/** Cómo se Ordenan las Ofertas que se Ven. Distinto de cómo se Reparte la Cantidad. */
export const SORT_PRICE = 'precio'
export const SORT_STORE = 'tienda'
export const SORT_DOLLAR = 'dolar'
export const SORT_NEARBY = 'cerca'

const byStoreName = (left, right) =>
  String(left.store || '').localeCompare(String(right.store || ''), 'es', { sensitivity: 'base' })

/** Las Filas en el Orden pedido, en una Copia. Todos los Órdenes son estables:
 * lo que empata conserva el Orden de Precio con que el BFF las mandó. */
export function sortRows(rows, mode, origin = null) {
  if (mode === SORT_STORE) return [...rows].sort(byStoreName)
  if (mode === SORT_DOLLAR) {
    const dollarOf = (row) => (Number.isFinite(row.store_dollar) ? row.store_dollar : Infinity)
    return [...rows].sort((left, right) => {
      const one = dollarOf(left)
      const other = dollarOf(right)
      return one === other ? 0 : one < other ? -1 : 1
    })
  }
  if (mode === SORT_NEARBY) return sortByDistance(rows, origin)
  return [...rows]
}

/** Lo que la Interfaz dibuja del Dólar de la tienda, o nada si la Oferta no lo trae.
 * El Nivel lo decide el BFF contra el Muchi Dólar vigente; acá solo se Dibuja. */
const DOLLAR_CAVEATS = ['condition', 'language', 'both']
const DOLLAR_MARKS = { above: '▲', below: '▼', equal: '' }
export function storeDollarOf(offer) {
  if (!Number.isFinite(offer?.store_dollar)) return null
  const level = offer.store_dollar_level in DOLLAR_MARKS ? offer.store_dollar_level : 'equal'
  return {
    value: offer.store_dollar, level, mark: DOLLAR_MARKS[level],
    usd: offer.ck_usd || '', date: offer.ck_date || '',
    // Card Kingdom publica la Copia NM en Inglés: si esta no lo es, el Número sale mas Bajo.
    caveat: DOLLAR_CAVEATS.includes(offer.store_dollar_caveat) ? offer.store_dollar_caveat : '',
  }
}

/** Con qué Criterio se Reparte la Cantidad pedida. */
export const BY_PRICE = 'precio'
export const BY_STORE = 'tienda'
export const STORE_SHIPPING_GUESS = 4000

/** Reconoce una Tienda que Publica su Catálogo como Lista de Moxfield. */
export function hasStoreCatalog(offer) {
  const source = [offer?.source, offer?.metadata?.source, offer?.metadata?.catalog]
    .filter(Boolean).join(' ').toLowerCase()
  return source.includes('moxfield') || String(offer?.url || '').includes('moxfield.com/')
}
export const BY_EDITION = 'edicion'

/** Llena la lista priorizando una tienda y estima el costo de consolidarla. */
function fillByStore(groups, askedFor, store) {
  const picks = {}
  let cost = 0
  let anchored = 0
  let anchoredGroups = 0
  for (const group of groups) {
    const asked = askedFor(group) || 0
    const rows = group.rows.filter(pickable)
    const preferred = fillFrom(rows.filter((offer) => offer.store === store), asked)
    const remainder = fillFrom(rows.filter((offer) => offer.store !== store), preferred.left)
    Object.assign(picks, preferred.picks, remainder.picks)
    const covered = asked - preferred.left
    if (covered > 0) anchoredGroups += 1
    anchored += covered
    cost += preferred.cost + remainder.cost
  }
  const stores = new Set(groups.flatMap((group) => group.rows)
    .filter((offer) => picks[offer.offer_id] > 0).map((offer) => offer.store))
  return {
    picks, anchoredGroups, anchored,
    cost: cost + stores.size * STORE_SHIPPING_GUESS, stores: stores.size,
  }
}

/** Distancia de la tienda principal, o al final si no hay ubicación. */
function distanceToStore(groups, store, origin) {
  if (!origin) return Infinity
  const locations = groups.flatMap((group) => group.rows)
    .filter((offer) => offer.store === store && offer.location)
    .map((offer) => distanceKm(origin, offer.location))
  return locations.length ? Math.min(...locations) : Infinity
}

/** La más completa en una tienda, con envío y cercanía como desempate. */
function spreadByStore(groups, askedFor, origin) {
  const stores = [...new Set(groups.flatMap((group) => group.rows)
    .filter(pickable).map((offer) => offer.store))]
  const choices = stores.map((store) => ({
    ...fillByStore(groups, askedFor, store),
    distance: distanceToStore(groups, store, origin),
  }))
  choices.sort((one, other) =>
    (other.anchoredGroups - one.anchoredGroups) ||
    (other.anchored - one.anchored) || (one.cost - other.cost) ||
    (one.distance - other.distance) || (one.stores - other.stores))
  return choices[0]?.picks || {}
}

/** Reparte la Cantidad pedida de cada Carta entre las Ofertas que se Ven.
 *
 * Por Precio —lo normal— la Cantidad Baja sobre las más baratas, aunque eso
 * Signifique tres Ediciones distintas de la misma Carta. Por Edición se Busca
 * la Edición que Alcance a Cubrirla entera más barato: quien Arma un Mazo
 * para que Combine no Quiere una Carta de cada Set.
 *
 * Es el Gemelo de `take_units` en `muchi/mtg/optimizer.py`: la misma Regla de
 * los dos Lados, porque el Servidor no Sabe qué se Filtró en la Pantalla.
 */
export function spreadUnits(groups, askedFor, criterion = BY_PRICE, origin = null) {
  if (criterion === BY_STORE) return spreadByStore(groups, askedFor, origin)
  const filled = {}
  for (const group of groups) {
    const asked = askedFor(group) || 0
    const rows = group.rows.filter(pickable)
    let best = fillFrom(rows, asked)
    if (criterion === BY_EDITION) {
      const editions = new Map()
      for (const offer of rows) {
        const named = offer.edition || ''
        if (!editions.has(named)) editions.set(named, [])
        editions.get(named).push(offer)
      }
      // Cubrir Manda sobre Ahorrar: una Edición que Deja Copias afuera no
      // Sirve aunque Sea la más barata de todas.
      const [pick] = [...editions.values()].map((rows_) => fillFrom(rows_, asked))
        .sort((one, other) => (one.left - other.left) || (one.cost - other.cost))
      if (pick && pick.left <= best.left) best = pick
    }
    Object.assign(filled, best.picks)
  }
  return filled
}

// La Búsqueda como Dato: un Objeto plano y Funciones que Devuelven el
// siguiente. No Conocen ningún Framework; Vue y React las Envuelven a su modo.
export function emptySearch(id = '') {
  return {
    id, state: null, items: [], offers: [], summary: null, notices: [],
    cursor: 0, hasMore: false, checked: '', unavailable: '',
    // Si el Stock de esta Búsqueda ya se comprobó Oferta por Oferta.
    stocked: false,
    // Las Llaves del Estado que Cambiaron en el último Ciclo. La Vista las usa
    // para Reaccionar solo a lo Nuevo; vacío significa "nada se movió".
    stateChanges: [],
  }
}

export function startSearch(searchId, initialState = null, initialItems = []) {
  return { ...emptySearch(searchId), state: initialState, items: initialItems }
}

// Compara el Estado recibido con el que ya se muestra. El Servidor manda el
// Estado entero en cada Ciclo; el Delta se Siente aquí, no en la Red.
// Devuelve también el Juego que el Estado nombra, o vacío si no nombra ninguno.
export function withState(search, incoming) {
  const current = search.state
  const stateChanges = current
    ? Object.keys(incoming).filter((key) => incoming[key] !== current[key])
    : Object.keys(incoming)
  return { search: { ...search, state: incoming, stateChanges }, game: incoming.game || '' }
}

/** Acumula la Página recibida. Devuelve también el Juego que las Cartas nombran. */
export function withResults(search, reply) {
  const items = replacePositions(search.items, reply.items || [])
    .sort((left, right) => left.position - right.position)
  const offers = replacePositions(search.offers, reply.offers || [])
    .sort(byCardThenPrice)
  const notices = replacePositions(search.notices, reply.notices || [])
  return {
    search: { ...search, items, offers, notices, summary: summarizeOffers(offers),
              cursor: reply.cursor, hasMore: reply.has_more },
    game: items.find((item) => item.game)?.game || '',
  }
}

/** Escribe las Filas que el BFF comprobó, y mueve la Corona con ellas. */
export function withStock(search, answer) {
  const fresh = new Map((answer.offers || []).map((row) => [row.offer_id, row]))
  const crowned = new Map((answer.best || []).map((row) => [row.card_type, row.offer_id]))
  const asked = new Set([...crowned.keys(), ...(answer.uncrowned || [])])
  const offers = search.offers.map((row) => {
    // Un Tipo que nadie comprobó conserva la Corona que trajo el BFF.
    const best = asked.has(row.card_type)
      ? crowned.get(row.card_type) === row.offer_id
      : row.best
    return { ...row, ...(fresh.get(row.offer_id) || {}), best }
  })
  return { ...search, offers, stocked: asked.size > 0 }
}

export const searchFromLocation = () =>
  new URLSearchParams(location.search).get('search') || ''
