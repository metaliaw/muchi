/** Presenta una Oferta cuyo Catálogo vive fuera del Sitio de la Tienda. */
import { useEffect, useState } from 'react'
import * as api from '@shared/api.js'
import { declaredStock } from '@shared/search.js'
import Scope from './Scope.jsx'
import { useWords } from '../useWords.jsx'
import '../styles/StoreCardDetail.css'

const HIDDEN_FIELDS = new Set([
  'functional_id', 'id', 'image', 'image_url', 'name', 'printed_name',
  'scryfall_uri', 'set_id', 'url',
])

// Los nombres de cada atributo viven en `locales/`, bajo `detail.field.*`.
const KNOWN_FIELDS = new Set([
  'artist', 'artist_ids', 'booster', 'border_color', 'card_back_id', 'collector_number',
  'color_identity', 'color_indicator', 'colors', 'condition', 'cmc', 'converted_mana_cost',
  'digital', 'edition', 'finish', 'finishes', 'flavor_name', 'flavor_text',
  'foil', 'frame', 'frame_effects', 'full_art', 'games', 'game',
  'hand_modifier', 'keywords', 'lang', 'language', 'layout', 'legalities',
  'life_modifier', 'loyalty', 'mana_cost', 'mana_value', 'oracle_text', 'oversized',
  'penny_rank', 'pokemon_type', 'power', 'printed_text', 'printed_type_line', 'produced_mana',
  'promo', 'promo_types', 'rarity', 'released_at', 'reprint', 'reserved',
  'security_stamp', 'set', 'set_code', 'set_name', 'story_spotlight', 'textless',
  'toughness', 'title', 'type', 'type_line', 'variant', 'variation',
  'watermark',
])

const nameField = (t, key) => (KNOWN_FIELDS.has(key) ? t(`detail.field.${key}`)
  : t('detail.field.other', { key: key.replaceAll('_', ' ') }))

export default function StoreCardDetail({ offer, game, onClose }) {
  const { t } = useWords()
  const [card, setCard] = useState(() => ({ ...offer.metadata }))
  const [busy, setBusy] = useState(true)
  const [failed, setFailed] = useState('')

  useEffect(() => {
    const closeWithKey = (event) => { if (event.key === 'Escape') onClose?.() }
    document.addEventListener('keydown', closeWithKey)
    return () => document.removeEventListener('keydown', closeWithKey)
  }, [onClose])

  useEffect(() => {
    let current = true
    api.readCardMetadata({
      game, name: offer.card_name,
      language: offer.language || '', edition: offer.edition || '',
      foil: Boolean(offer.finish?.toLowerCase().includes('foil')),
    })
      .then((found) => { if (current) setCard({ ...offer.metadata, ...found }) })
      .catch((error) => { if (current) setFailed(error.message) })
      .finally(() => { if (current) setBusy(false) })
    return () => { current = false }
  }, [offer, game])

  const image = offer.image || card.image || card.image_url || ''
  const name = card.printed_name || card.name || offer.card_name
  const quantity = declaredStock(offer)
  const stock = quantity !== null
    ? t('detail.units', { count: quantity })
    : offer.stock_label || t('detail.quantity_unknown')
  const traits = Object.entries({
    edition: offer.edition, language: offer.language, finish: offer.finish,
    condition: offer.metadata?.condition, ...card,
  })
    .filter(([key, value]) => !HIDDEN_FIELDS.has(key) && value !== '' && value != null)
    .map(([key, value]) => ({
      key, label: nameField(t, key),
      value: Array.isArray(value) ? value.join(', ') : String(value),
      wide: ['flavor_text', 'oracle_text'].includes(key),
    }))

  return (
    <Scope name="StoreCardDetail">
      <div className="mu-detalle-fondo" role="presentation"
           onClick={(event) => { if (event.target === event.currentTarget) onClose?.() }}>
        <article className="mu-detalle" role="dialog" aria-modal="true" aria-labelledby={`card-${offer.offer_id}`}>
          <button className="mu-detalle__cerrar mu-ghost" type="button" aria-label={t('detail.close')}
                  onClick={onClose}>×</button>
          <div className="mu-detalle__imagen">
            {image ? <img src={image} alt={name} /> : <div className="mu-detalle__sin-imagen">{t('detail.no_image')}</div>}
          </div>
          <div className="mu-detalle__contenido">
            <p className="mu-detalle__muchi"><span aria-hidden="true">🐱</span> {t('detail.inside')}</p>
            <p className="mu-detalle__tienda">{offer.store}</p>
            <h2 id={`card-${offer.offer_id}`}>{name}</h2>
            <div className="mu-detalle__compra">
              <div><span>{t('detail.price')}</span><strong>{api.formatAmount(offer.amount, offer.currency)}</strong></div>
              <div><span>{t('detail.quantity')}</span><strong>{stock}</strong></div>
            </div>
            {busy ? <p className="mu-caption">{t('detail.loading')}</p>
              : failed ? <p className="mu-aviso">{failed} {t('detail.fallback')}</p>
              : null}
            {traits.length > 0 && (
              <dl className="mu-detalle__atributos">
                {traits.map((trait) => (
                  <div key={trait.key} className={trait.wide ? 'ancho' : undefined}>
                    <dt>{trait.label}</dt><dd>{trait.value}</dd>
                  </div>
                ))}
              </dl>
            )}
            <div className="mu-detalle__acciones">
              {offer.url && <a className="mu-boton" href={offer.url} target="_blank" rel="noopener noreferrer">{t('detail.catalog')}</a>}
              <button className="mu-ghost" type="button" onClick={onClose}>{t('detail.back')}</button>
            </div>
          </div>
        </article>
      </div>
    </Scope>
  )
}
