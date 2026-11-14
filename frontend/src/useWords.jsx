import { createContext, useContext, useEffect, useMemo, useState } from 'react'
import { setLocale as tellApi } from '@shared/api.js'
import { chooseLocale, createSpeaker, DEFAULT_LOCALE, LOCALE_KEY, sayDefault } from '@shared/words.js'

export const Words = createContext({ t: sayDefault, locale: DEFAULT_LOCALE, setLocale() {} })

function readSaved() {
  try {
    return localStorage.getItem(LOCALE_KEY)
  } catch {
    return null
  }
}

/** Holds the site language and hands every component its `t(key, slots)`. */
export function WordsProvider({ children }) {
  const [locale, setLocale] = useState(() => chooseLocale(readSaved(), navigator.languages || []))
  // The API hears the locale before the first request leaves, not after a render.
  tellApi(locale)
  useEffect(() => {
    document.documentElement.lang = locale
    try {
      localStorage.setItem(LOCALE_KEY, locale)
    } catch {
      // Without storage the choice lasts this visit.
    }
  }, [locale])
  const value = useMemo(() => ({ t: createSpeaker(locale), locale, setLocale }), [locale])
  return <Words.Provider value={value}>{children}</Words.Provider>
}

export const useWords = () => useContext(Words)
