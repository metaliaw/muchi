/** El Reloj del Sueño de MUCHI, sin Framework: Vue y React lo Envuelven. */
import { sayDefault } from './words.js'

export const SLEEP_DELAY = 10_000
export const SLEEP_PHRASES = sayDefault('muchi.sleep')
export const ACTIVITY_EVENTS = ['pointerdown', 'pointermove', 'keydown', 'scroll', 'input']

export function createSleepClock(onSleep, isBusy) {
  let timer
  function wake() {
    clearTimeout(timer)
    if (!isBusy()) timer = setTimeout(onSleep, SLEEP_DELAY)
  }
  function stop() { clearTimeout(timer) }
  return { wake, stop }
}


/** Una Frase de Sueño al azar, con el Estado que la Hoja Dibuja. */
export const pickSleep = (phrases = SLEEP_PHRASES) => ({
  text: phrases[Math.floor(Math.random() * phrases.length)],
  state: 'sleep',
})
