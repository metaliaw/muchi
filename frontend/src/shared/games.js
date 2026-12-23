/** El Juego con el que Abre MUCHI cuando nadie ha elegido otro. */
export const DEFAULT_GAME = 'magic'

/** Qué Juego Queda Seleccionado al Cargar la Lista que Sirve el Servidor.
 * El Recordado de la Sesión Gana mientras el Servidor lo Siga Sirviendo; sin él,
 * Magic; y si el Servidor no lo Sirve, el primero que Sirva. */
export function pickGame(served, remembered) {
  const keys = (served || []).map((row) => row.reference_key)
  if (remembered && keys.includes(remembered)) return remembered
  if (keys.includes(DEFAULT_GAME)) return DEFAULT_GAME
  return keys[0] || ''
}
