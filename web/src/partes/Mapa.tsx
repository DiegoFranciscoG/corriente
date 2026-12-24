import { memo, useMemo } from 'react'
import type { Estado } from '../logica/estado'
import type { Canton, Mapa as Dibujo } from '../tipos'

const DICE: Record<Estado, string> = {
  corte: 'corte anunciado',
  posible: 'puede haber corte, el aviso no dice dónde',
  sin: 'sin corte anunciado',
  nose: 'no se sabe',
}

/** El cantón que contiene un punto, usando los mismos trazos del mapa. */
export function cantonEn(m: Dibujo, lon: number, lat: number): string | undefined {
  const lienzo = document.createElement('canvas').getContext('2d')
  if (!lienzo) return undefined
  const marco = lon < -85 ? m.galapagos : m.continente
  const x = (lon - marco.oeste) * marco.escala
  const y = (marco.norte - lat) * marco.escala
  return m.cantones.find(
    (c) => c.dpa.startsWith('20') === lon < -85 && lienzo.isPointInPath(new Path2D(c.d), x, y, 'evenodd'),
  )?.dpa
}

interface Props {
  mapa: Dibujo
  cantones: Canton[]
  estados: Map<string, Estado>
  elegido?: string
  elegir: (dpa: string) => void
}

export const Mapa = memo(function Mapa({ mapa, cantones, estados, elegido, elegir }: Props) {
  const nombres = useMemo(() => new Map(cantones.map((c) => [c.dpa, c])), [cantones])
  // El elegido y los que tienen corte van al final para que su borde quede encima.
  const orden = useMemo(() => {
    const peso = (dpa: string) => (dpa === elegido ? 2 : estados.get(dpa) === 'corte' ? 1 : 0)
    return [...mapa.cantones].sort((a, b) => peso(a.dpa) - peso(b.dpa))
  }, [mapa, estados, elegido])

  return (
    // El teclado y los lectores de pantalla usan el buscador y la lista de al lado.
    <svg className="mapa" viewBox={`0 0 ${mapa.ancho} ${mapa.alto}`} aria-hidden="true">
      <defs>
        <pattern id="rayado" width="9" height="9" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
          <rect width="9" height="9" className="rayado-fondo" />
          <line x1="0" y1="0" x2="0" y2="9" className="rayado-linea" />
        </pattern>
      </defs>
      <rect className="marco-islas" x="4" y="4" width="284" height="246" />
      {orden.map((c) => {
        const estado = estados.get(c.dpa) ?? 'nose'
        const n = nombres.get(c.dpa)
        return (
          // biome-ignore lint/a11y/noStaticElementInteractions: atajo de ratón; hay otro camino con teclado
          <path
            key={c.dpa}
            d={c.d}
            className={`canton ${estado}${c.dpa === elegido ? ' elegido' : ''}`}
            onClick={() => elegir(c.dpa)}
          >
            <title>{`${n?.nombre}, ${n?.provincia}: ${DICE[estado]}`}</title>
          </path>
        )
      })}
    </svg>
  )
})
