import { describe, expect, it } from 'vitest'
import { DEFAULT_GAME, pickGame } from '../src/shared/games.js'

const served = (...keys) => keys.map((reference_key) => ({ reference_key }))

describe('el Juego con el que Abre MUCHI', () => {
  it('Sin Sesión Abre en Magic, aunque el Servidor Liste otro Juego primero', () => {
    expect(pickGame(served('pokemon', 'magic', 'yugioh'), null)).toBe('magic')
    expect(pickGame(served('pokemon', 'magic'), '')).toBe('magic')
  })

  it('Recuerda el Juego de la Sesión mientras el Servidor lo Sirva', () => {
    expect(pickGame(served('magic', 'pokemon'), 'pokemon')).toBe('pokemon')
  })

  it('Un Juego Recordado que el Servidor ya no Sirve vuelve a Magic', () => {
    expect(pickGame(served('magic', 'pokemon'), 'digimon')).toBe('magic')
  })

  it('Sin Magic entre los Juegos Toma el primero del Servidor', () => {
    expect(pickGame(served('pokemon', 'yugioh'), null)).toBe('pokemon')
  })

  it('Sin Juegos no Elige nada', () => {
    expect(pickGame([], 'magic')).toBe('')
    expect(pickGame(undefined, null)).toBe('')
  })

  it('Magic es el Juego por Defecto', () => {
    expect(DEFAULT_GAME).toBe('magic')
  })
})
