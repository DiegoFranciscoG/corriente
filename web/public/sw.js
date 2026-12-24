// Los archivos con huella en el nombre no cambian: se sirven de la copia. Los
// datos y la página se piden siempre primero a la red, y si no hay, la copia.
const COPIA = 'corriente-1'

self.addEventListener('install', (e) => {
  e.waitUntil(
    caches.open(COPIA).then((c) => c.addAll(['./', './datos/avisos.json', './datos/cantones.json'])),
  )
  self.skipWaiting()
})

self.addEventListener('activate', (e) => {
  e.waitUntil(
    caches
      .keys()
      .then((ks) => Promise.all(ks.filter((k) => k !== COPIA).map((k) => caches.delete(k))))
      .then(() => self.clients.claim()),
  )
})

self.addEventListener('fetch', (e) => {
  const url = new URL(e.request.url)
  if (e.request.method !== 'GET' || url.origin !== location.origin) return
  const fijo = url.pathname.includes('/assets/')
  e.respondWith(
    caches.open(COPIA).then(async (c) => {
      const guardada = await c.match(e.request)
      if (fijo && guardada) return guardada
      try {
        const r = await fetch(e.request)
        if (r.ok) await c.put(e.request, r.clone())
        return r
      } catch (error) {
        if (guardada) return guardada
        throw error
      }
    }),
  )
})
