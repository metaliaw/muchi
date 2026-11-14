/** Único punto de contacto con el BFF. El Navegador jamás ve el Token. */

import { createSpeaker, DEFAULT_LOCALE } from './words.js'

// El idioma del sitio viaja en cada pedido: el servidor responde en él.
let spoken = DEFAULT_LOCALE
let say = createSpeaker(spoken)
export function setLocale(locale) {
  if (locale === spoken) return
  spoken = locale
  say = createSpeaker(locale)
}

async function request(path, options = {}) {
  let response
  try {
    response = await fetch(path, {
      headers: { 'Content-Type': 'application/json', 'Accept-Language': spoken },
      ...options,
    })
  } catch {
    // Sin Respuesta no hay Status: la Red se cortó antes de llegar al BFF.
    const error = new Error(say('api.unreachable'))
    error.retriable = true
    // Sin Status, la Culpa igual es de este Lado: quien pidió no hizo nada mal.
    error.status = 0
    throw error
  }
  let body = null
  try {
    body = await response.json()
  } catch {
    body = null
  }
  if (!response.ok) {
    const detail = body?.detail
    const validation = Array.isArray(detail)
      ? detail.map((row) => `${row.loc?.at(-1) || say('api.field')}: ${row.msg}`).join('; ')
      : ''
    const error = new Error(
      (typeof detail === 'string' ? detail : detail?.detail || validation) ||
        say('api.failed', { status: response.status })
    )
    // Un 410 nombra Resultados vencidos; un 502 sí se reintenta.
    error.retriable = body?.retriable ?? response.status >= 500
    error.payload = body
    error.code = body?.code || ''
    error.status = response.status
    throw error
  }
  return body
}

const post = (path, payload) =>
  request(path, { method: 'POST', body: JSON.stringify(payload ?? {}) })

export const readConfig = () => request('/api/config')
export const readMuchi = () => request('/api/muchi')
export const readSupportedGames = () => request('/api/supported-games')
export const readDecklist = (text, key) => post('/api/decklist', { text, key })
export const createSearch = (text, game, key, match = 'exact', kind = 'single') =>
  post('/api/searches', { text, game, key, match, kind })
export const readSearch = (id, after = 0, match = 'exact') =>
  request(`/api/searches/${encodeURIComponent(id)}?after=${after}&match=${match}`)
export const checkStock = (id, match = 'exact') =>
  request(`/api/searches/${encodeURIComponent(id)}/stock?match=${match}`)
// Lo que el Navegador ya Confirmó viaja en el Cuerpo: esas Tiendas no reciben
// una segunda Visita nuestra.
// `ask` apagado Corona con lo que el Navegador Trajo y no Visita a nadie: es
// para el Toque suelto sobre una Oferta que el Navegador sí Alcanzó.
// `asking` Nombra las Ofertas por las que Preguntamos nosotros. Es el Toque
// sobre una Tienda que el Navegador no Alcanza: el Servicio Pregunta por esa
// y por nadie más.
export const confirmStock = (id, checks, match = 'exact', ask = true, asking = []) =>
  post(`/api/searches/${encodeURIComponent(id)}/stock?match=${match}&ask=${ask}`,
       { checks, asking })
export const cancelSearch = (id, key) =>
  post(`/api/searches/${encodeURIComponent(id)}/cancel`, { key })
export const readCart = (id, shipping, match = 'exact') =>
  request(`/api/searches/${encodeURIComponent(id)}/cart?shipping=${shipping}&match=${match}`)
// Lo Elegido viaja en el Cuerpo: son muchas Ofertas, y una URL no es lugar
// para una Lista. Sin Elecciones, el `GET` Devuelve la Recomendación.
export const readCartWithUnits = (id, shipping, picks, match = 'exact') =>
  post(`/api/searches/${encodeURIComponent(id)}/cart?shipping=${shipping}&match=${match}`,
       { picks })
// La Salida hacia el Carrito de una Tienda, y el Número que la Persona Trae
// de vuelta. Muchi Compra solo donde Puede; en el Resto Recuerda y Pregunta.
export const linkStoreOrder = (id, items, key) =>
  post(`/api/searches/${encodeURIComponent(id)}/orders/links`, { items, key })
export const reportStoreOrder = (id, orderId, storeOrder) =>
  post(`/api/searches/${encodeURIComponent(id)}/orders/${encodeURIComponent(orderId)}/report`,
       { store_order: storeOrder })
export const readSources = () => request('/api/sources')
// El Nombre Canónico de lo que se Escribió en cualquier Idioma. Un 404 Dice que
// el Catálogo no Conoce la Carta, y quien Pregunta decide qué Hacer con eso.
export const readCard = (name, game = 'magic', language = '') =>
  request(`/api/card?name=${encodeURIComponent(name)}&game=${encodeURIComponent(game)}` +
          `&language=${encodeURIComponent(language)}`)
export const readCardMetadata = ({ game, name, language = '', edition = '', foil = false }) =>
  request(`/api/card/metadata?game=${encodeURIComponent(game)}` +
          `&name=${encodeURIComponent(name)}&language=${encodeURIComponent(language)}` +
          `&edition=${encodeURIComponent(edition)}&foil=${foil}`)
export const readCardAutocomplete = (game, name, language = '') =>
  request(`/api/card/autocomplete?game=${encodeURIComponent(game)}` +
          `&name=${encodeURIComponent(name)}&language=${encodeURIComponent(language)}`)

export const newKey = () =>
  crypto.randomUUID ? crypto.randomUUID() : `${Date.now()}-${Math.random()}`

const CLP = new Intl.NumberFormat('es-CL')

export function formatClp(value) {
  if (value === null || value === undefined) return '—'
  return `CLP ${CLP.format(Math.round(value))}`
}

/** El Precio se escribe a la Chilena y solo muestra Decimales si los trae. */
export function formatAmount(amount, currency) {
  const number = Number(amount)
  const decimals = Number.isInteger(number) ? 0 : 2
  return `${currency} ${number.toLocaleString('es-CL', {
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  })}`
}
