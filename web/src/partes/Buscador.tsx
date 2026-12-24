import { useId, useMemo, useRef, useState } from 'react'
import { buscar, indice } from '../logica/buscar'
import type { Aviso, Canton, Mapa } from '../tipos'
import { cantonEn } from './Mapa'

interface Props {
  cantones: Canton[]
  avisos: Aviso[]
  mapa?: Mapa
  elegir: (dpa: string, aviso?: string) => void
}

export function Buscador({ cantones, avisos, mapa, elegir }: Props) {
  const id = useId()
  const [texto, setTexto] = useState('')
  const [abierto, setAbierto] = useState(false)
  const [activo, setActivo] = useState(0)
  const [ubicacion, setUbicacion] = useState('')
  const caja = useRef<HTMLInputElement>(null)
  const entradas = useMemo(() => indice(cantones, avisos), [cantones, avisos])
  const hallados = useMemo(() => buscar(entradas, texto), [entradas, texto])
  const muestra = abierto && texto.trim().length > 1

  const tomar = (i: number) => {
    const h = hallados[i]
    if (!h) return
    setTexto('')
    setAbierto(false)
    caja.current?.blur()
    elegir(h.dpa, h.aviso)
  }

  const ubicar = () => {
    if (!mapa || !navigator.geolocation) return
    setUbicacion('Buscando dónde estás…')
    navigator.geolocation.getCurrentPosition(
      (p) => {
        const dpa = cantonEn(mapa, p.coords.longitude, p.coords.latitude)
        setUbicacion(dpa ? '' : 'Ese punto no cae en ningún cantón del Ecuador. Escribe el tuyo.')
        if (dpa) elegir(dpa)
      },
      () => setUbicacion('El teléfono no dio la ubicación. Escribe tu cantón.'),
      { timeout: 10_000, maximumAge: 600_000 },
    )
  }

  return (
    <div className="buscador">
      <label htmlFor={id}>Tu cantón, tu parroquia o tu calle</label>
      <input
        ref={caja}
        id={id}
        type="text"
        role="combobox"
        autoComplete="off"
        spellCheck={false}
        placeholder="Ambato, Cayambe, calle Mera…"
        aria-expanded={muestra}
        aria-controls={`${id}-lista`}
        aria-autocomplete="list"
        aria-activedescendant={muestra && hallados[activo] ? `${id}-${activo}` : undefined}
        value={texto}
        onChange={(e) => {
          setTexto(e.target.value)
          setActivo(0)
          setAbierto(true)
        }}
        onFocus={() => setAbierto(true)}
        onBlur={() => setAbierto(false)}
        onKeyDown={(e) => {
          if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
            e.preventDefault()
            const paso = e.key === 'ArrowDown' ? 1 : -1
            setActivo((n) => (n + paso + hallados.length) % Math.max(1, hallados.length))
          } else if (e.key === 'Enter') {
            e.preventDefault()
            tomar(activo)
          } else if (e.key === 'Escape') setAbierto(false)
        }}
      />
      {muestra && (
        <div className="hallados" id={`${id}-lista`} role="listbox" aria-label="Lugares encontrados">
          {hallados.map((h, i) => (
            // El foco se queda en la caja: las flechas y Enter eligen desde ahí.
            <div
              key={h.clave}
              id={`${id}-${i}`}
              role="option"
              tabIndex={-1}
              aria-selected={i === activo}
              onPointerDown={(e) => {
                e.preventDefault()
                tomar(i)
              }}
            >
              <strong>{h.texto}</strong> <span>{h.detalle}</span>
            </div>
          ))}
        </div>
      )}
      <p className="nada" role="status">
        {muestra && hallados.length === 0
          ? 'No está escrito en ningún aviso ni es un cantón o parroquia. Prueba con el nombre de tu cantón.'
          : ubicacion}
      </p>
      {mapa && (
        <button type="button" className="enlace" onClick={ubicar}>
          Usar dónde estoy
        </button>
      )}
    </div>
  )
}
