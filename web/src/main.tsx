import '@fontsource-variable/truculenta/wght.css'
import '@fontsource-variable/chivo/wght.css'
import './estilo.css'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App } from './App'

const raiz = document.getElementById('raiz')
if (raiz)
  createRoot(raiz).render(
    <StrictMode>
      <App />
    </StrictMode>,
  )

// Guarda la página y los últimos avisos en el teléfono: durante un corte puede no
// haber internet.
if (import.meta.env.PROD && 'serviceWorker' in navigator) {
  addEventListener('load', () => void navigator.serviceWorker.register('./sw.js'))
}
