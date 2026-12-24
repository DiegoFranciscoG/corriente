import { FUENTE_ALIMENTOS, preparar } from '../logica/preparar'
import { desfase, duracion } from '../logica/tiempo'
import type { Aviso, Canton } from '../tipos'

export function Preparar({ aviso, canton }: { aviso: Aviso; canton: Canton }) {
  const inicio = Date.parse(aviso.inicio)
  const ms = Date.parse(aviso.fin) - inicio
  const h = new Date(inicio + desfase(canton.dpa) * 3_600_000).getUTCHours()
  return (
    <section className="preparar" aria-labelledby="preparar-titulo">
      <h2 id="preparar-titulo">Para un corte de {duracion(ms)}</h2>
      <dl>
        {preparar(ms, h < 7).map((c) => (
          <div key={c.tema}>
            <dt>{c.tema}</dt>
            <dd>{c.texto}</dd>
          </div>
        ))}
      </dl>
      <p className="letra-chica">
        Los tiempos de la comida son de los <a href={FUENTE_ALIMENTOS}>CDC de Estados Unidos</a>.
      </p>
    </section>
  )
}
