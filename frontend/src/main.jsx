import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import '@shared/styles.css'
import App from './App.jsx'
import { WordsProvider } from './useWords.jsx'

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <WordsProvider>
      <App />
    </WordsProvider>
  </StrictMode>,
)
