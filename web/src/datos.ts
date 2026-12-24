import { useCallback, useEffect, useState } from 'react'
import type { Canton, Datos, Mapa } from './tipos'

const MEDIA_HORA = 30 * 60_000

async function pedir<T>(archivo: string): Promise<T> {
  const r = await fetch(`./datos/${archivo}`, { cache: 'no-cache' })
  if (!r.ok) throw new Error(`${archivo}: ${r.status}`)
  return (await r.json()) as T
}

export interface Carga {
  datos?: Datos
  cantones?: Canton[]
  fallo: boolean
  reintentar: () => void
}

/** Trae los avisos y los vuelve a pedir mientras la página siga abierta. */
export function useDatos(): Carga {
  const [datos, setDatos] = useState<Datos>()
  const [cantones, setCantones] = useState<Canton[]>()
  const [fallo, setFallo] = useState(false)

  const traer = useCallback(async () => {
    try {
      const [d, c] = await Promise.all([pedir<Datos>('avisos.json'), pedir<Canton[]>('cantones.json')])
      setDatos(d)
      setCantones(c)
      setFallo(false)
    } catch {
      setFallo(true)
    }
  }, [])

  useEffect(() => {
    void traer()
    const reloj = setInterval(() => void traer(), MEDIA_HORA)
    const alVolver = () => {
      if (document.visibilityState === 'visible') void traer()
    }
    document.addEventListener('visibilitychange', alVolver)
    return () => {
      clearInterval(reloj)
      document.removeEventListener('visibilitychange', alVolver)
    }
  }, [traer])

  return { datos, cantones, fallo, reintentar: () => void traer() }
}

export function useMapa(): Mapa | undefined {
  const [mapa, setMapa] = useState<Mapa>()
  useEffect(() => {
    pedir<Mapa>('mapa.json').then(setMapa, () => undefined) // sin mapa, queda la lista
  }, [])
  return mapa
}

/** La hora, que avanza cada minuto para que un corte termine solo en pantalla. */
export function useAhora(): number {
  const [ahora, setAhora] = useState(() => Date.now())
  useEffect(() => {
    const reloj = setInterval(() => setAhora(Date.now()), 60_000)
    return () => clearInterval(reloj)
  }, [])
  return ahora
}

const RUTA = /^#\/canton\/(\d{4})$/
const GUARDADO = 'corriente.canton'

const enDireccion = (): string | undefined => RUTA.exec(location.hash)?.[1]

/** El cantón elegido vive en la dirección, para poder mandarla a alguien. */
export function useCanton(): [string | undefined, (dpa: string | undefined) => void] {
  const [dpa, setDpa] = useState<string | undefined>(() => {
    try {
      return enDireccion() ?? localStorage.getItem(GUARDADO) ?? undefined
    } catch {
      return enDireccion()
    }
  })
  useEffect(() => {
    const cambio = () => setDpa(enDireccion())
    addEventListener('hashchange', cambio)
    return () => removeEventListener('hashchange', cambio)
  }, [])
  const elegir = (nuevo: string | undefined) => {
    try {
      if (nuevo) localStorage.setItem(GUARDADO, nuevo)
      else localStorage.removeItem(GUARDADO)
    } catch {
      // modo privado: se pierde al cerrar, y no pasa nada
    }
    history.pushState(null, '', nuevo ? `#/canton/${nuevo}` : location.pathname + location.search)
    setDpa(nuevo)
  }
  return [dpa, elegir]
}
