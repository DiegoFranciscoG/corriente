import { diaCorto, mesDe } from '../logica/tiempo'

interface Props {
  dias: string[]
  elegido: string
  hoy: string
  conCorte: Set<string>
  elegir: (dia: string) => void
}

export function Dias({ dias, elegido, hoy, conCorte, elegir }: Props) {
  return (
    <fieldset className="dias">
      <legend className="oculto">Elige el día</legend>
      {dias.map((d) => {
        const { nombre, numero } = diaCorto(d)
        return (
          <button
            key={d}
            type="button"
            className={conCorte.has(d) ? 'con-corte' : ''}
            aria-pressed={d === elegido}
            onClick={() => elegir(d)}
          >
            <span>{d === hoy ? 'hoy' : nombre}</span>
            <strong>{numero}</strong>
            <span className="oculto">
              {mesDe(d)}
              {conCorte.has(d) && ', con corte anunciado'}
            </span>
          </button>
        )
      })}
    </fieldset>
  )
}
