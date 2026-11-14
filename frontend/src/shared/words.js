/**
 * What the site says, read from catalogs outside the code.
 *
 * Each locale has one JSON file in `src/locales/`. A component names a key
 * and its slots; the catalog holds the words. Nothing here knows React.
 */
import es from '../locales/es.json'
import en from '../locales/en.json'

export const CATALOGS = { es, en }
export const LOCALES = Object.keys(CATALOGS)
export const DEFAULT_LOCALE = 'es'
export const LOCALE_KEY = 'muchi_idioma'

/** The saved locale, else the first one the browser prefers, else the default. */
export function chooseLocale(saved, preferred = []) {
  if (LOCALES.includes(saved)) return saved
  for (const tag of preferred) {
    const code = String(tag).slice(0, 2).toLowerCase()
    if (LOCALES.includes(code)) return code
  }
  return DEFAULT_LOCALE
}

const fill = (text, slots) =>
  text.replace(/\{(\w+)\}/g, (slot, name) => (name in slots ? String(slots[name]) : slot))

/**
 * Builds `say(key, slots)` for one locale.
 *
 * A `count` slot picks `key.one` or `key.other` when the bare key is absent.
 * A key the locale lacks falls back to the default locale; a key no catalog
 * has comes back as itself, so a missing word is visible instead of blank.
 * A list entry comes back as a list.
 */
export function createSpeaker(locale, catalogs = CATALOGS) {
  const chain = [catalogs[locale], catalogs[DEFAULT_LOCALE]].filter(Boolean)
  return function say(key, slots = {}) {
    for (const words of chain) {
      let named = key
      if (!(named in words) && 'count' in slots) {
        named = `${key}.${slots.count === 1 ? 'one' : 'other'}`
      }
      if (named in words) {
        const found = words[named]
        return Array.isArray(found) ? found : fill(found, slots)
      }
    }
    return key
  }
}

/** The speaker for code that runs before any locale was chosen. */
export const sayDefault = createSpeaker(DEFAULT_LOCALE)
