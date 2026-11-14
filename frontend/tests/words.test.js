import { describe, expect, it } from 'vitest'
import { CATALOGS, chooseLocale, createSpeaker, DEFAULT_LOCALE, LOCALES } from '../src/shared/words.js'
import { describeLanguages } from '../src/shared/search.js'
import { sayAge } from '../src/shared/stock.js'
import { pickSleep } from '../src/shared/sleepClock.js'

const slotsOf = (text) => [...String(text).matchAll(/\{(\w+)\}/g)].map((found) => found[1]).sort()

describe('los catálogos de palabras', () => {
  it('declaran las mismas claves en cada idioma', () => {
    const expected = Object.keys(CATALOGS[DEFAULT_LOCALE]).sort()
    for (const locale of LOCALES) expect(Object.keys(CATALOGS[locale]).sort()).toEqual(expected)
  })

  it('llenan las mismas ranuras en cada idioma', () => {
    for (const locale of LOCALES) {
      for (const [key, text] of Object.entries(CATALOGS[locale])) {
        expect([locale, key, slotsOf(text)]).toEqual([locale, key, slotsOf(CATALOGS[DEFAULT_LOCALE][key])])
      }
    }
  })

  it('no dejan ninguna palabra vacía', () => {
    for (const locale of LOCALES) {
      for (const text of Object.values(CATALOGS[locale])) expect(text.length).toBeGreaterThan(0)
    }
  })
})

describe('createSpeaker', () => {
  it('llena las ranuras del idioma pedido', () => {
    expect(createSpeaker('es')('muchi.gone', { store: 'La Cripta' })).toBe('En La Cripta ya no queda')
    expect(createSpeaker('en')('muchi.gone', { store: 'La Cripta' })).toBe('La Cripta has none left')
  })

  it('elige singular o plural por la cantidad', () => {
    const say = createSpeaker('en')
    expect(say('offers.count', { count: 1 })).toBe('1 offer')
    expect(say('offers.count', { count: 0 })).toBe('0 offers')
    expect(say('offers.count', { count: 7 })).toBe('7 offers')
  })

  it('cae al idioma por defecto cuando falta una clave, y a la clave si no existe', () => {
    const catalogs = { es: { solo: 'solo en español' }, en: {} }
    expect(createSpeaker('en', catalogs)('solo')).toBe('solo en español')
    expect(createSpeaker('en', catalogs)('no.such.key')).toBe('no.such.key')
    expect(createSpeaker('fr', catalogs)('solo')).toBe('solo en español')
  })

  it('deja a la vista una ranura sin valor y devuelve las listas enteras', () => {
    expect(createSpeaker('es')('muchi.gone')).toBe('En {store} ya no queda')
    expect(createSpeaker('en')('muchi.sleep')).toHaveLength(CATALOGS.es['muchi.sleep'].length)
  })
})

describe('chooseLocale', () => {
  it('respeta lo guardado, después al navegador, después el idioma por defecto', () => {
    expect(chooseLocale('en', ['es-CL'])).toBe('en')
    expect(chooseLocale(null, ['fr-FR', 'en-US'])).toBe('en')
    expect(chooseLocale('fr', ['es-CL'])).toBe('es')
    expect(chooseLocale(null, ['de'])).toBe('es')
    expect(chooseLocale(null)).toBe('es')
  })
})

describe('lo que la lógica compartida dice sigue al idioma', () => {
  it('dice la edad en inglés cuando se le pasa ese hablante', () => {
    const say = createSpeaker('en')
    expect(sayAge(20, say)).toBe('just now')
    expect(sayAge(65, say)).toBe('a minute ago')
    expect(sayAge(400, say)).toBe('7 minutes ago')
  })

  it('une los idiomas con la conjunción que recibe', () => {
    const rows = [{ label: 'Español', example: 'Anillo Solar' }, { label: 'Inglés', example: 'Sol Ring' }]
    expect(describeLanguages(rows, 'or').names).toBe('español or inglés')
  })

  it('duerme con las frases que recibe', () => {
    expect(pickSleep(['zzz'])).toEqual({ text: 'zzz', state: 'sleep' })
  })
})
