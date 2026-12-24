import { useState } from 'react'
import { anotar, mensaje } from '../logica/compartir'
import { cuando, desfase, diaDe, duracion, hace, hora } from '../logica/tiempo'
import type { Aviso, Canton, Empresa } from '../tipos'

interface Props {
  aviso: Aviso
  canton?: Canton
  empresa?: Empresa
  ahora: number
  /** Id del aviso que se encontró al buscar una calle. */
  buscado?: string
  elegir?: (dpa: string) => void
}

export function Corte({ aviso: a, canton, empresa, ahora, buscado, elegir }: Props) {
  const h = desfase(canton?.dpa ?? (empresa?.zona === 'Pacific/Galapagos' ? '20' : ''))
  const inicio = Date.parse(a.inicio)
  const fin = Date.parse(a.fin)
  const dia = cuando(diaDe(inicio, h), diaDe(ahora, h))
  const final = hora(fin, h)

  return (
    <article
      className={`corte${buscado === a.id ? ' corte-buscado' : ''}${a.retirado ? ' corte-retirado' : ''}`}
    >
      <h3>
        <span className="corte-dia">
          {elegir && canton ? (
            <button type="button" className="enlace" onClick={() => elegir(canton.dpa)}>
              {canton.nombre}
            </button>
          ) : null}
          {elegir && canton ? ', ' : ''}
          {dia}
        </span>
        <span className="corte-horas">
          {hora(inicio, h)} <small>a</small> {final === '0:00' ? '24:00' : final}
        </span>
        <span className="corte-dura">{duracion(fin - inicio)}</span>
      </h3>
      {a.retirado && (
        <p className="corte-nota">
          {empresa?.corto} quitó este aviso de su página {hace(Date.parse(a.retirado), ahora)}. Puede que ya
          no haya corte.
        </p>
      )}
      {a.cantones.length === 0 && !a.en_imagen && (
        <p className="corte-nota">El aviso no dice el cantón. Mira si reconoces el lugar.</p>
      )}
      {a.en_imagen ? (
        <p>
          {empresa?.corto} escribió la hora, pero puso los sectores dentro de una imagen.{' '}
          <a href={a.url}>Abre el aviso</a> para saber si es tu barrio.
        </p>
      ) : (
        <ul className="lugares">
          {a.sectores.map((s) => (
            <li key={s.nombre}>{s.nombre}</li>
          ))}
        </ul>
      )}
      <p className="corte-pie">
        {a.motivo ? `${a.motivo}. ` : ''}
        <a href={a.url}>Aviso de {empresa?.corto ?? a.empresa}</a>
        {a.publicado ? `, publicado ${cuando(diaDe(Date.parse(a.publicado), h), diaDe(ahora, h))}` : ''}.
      </p>
      {canton && !elegir && !a.retirado && (
        <Compartir texto={mensaje(a, canton, empresa)} nota={anotar(a, canton, empresa)} />
      )}
    </article>
  )
}

function Compartir({ texto, nota }: { texto: string; nota: string }) {
  const [copiado, setCopiado] = useState<'no' | 'si' | 'fallo'>('no')
  const copiar = async () => {
    try {
      await navigator.clipboard.writeText(texto)
      setCopiado('si')
    } catch {
      setCopiado('fallo')
    }
  }
  return (
    <div className="compartir">
      <a
        className="boton"
        href={`https://wa.me/?text=${encodeURIComponent(texto)}`}
        target="_blank"
        rel="noreferrer"
      >
        Mandar por WhatsApp
      </a>
      <button type="button" className="boton boton-claro" onClick={copiar}>
        Copiar el mensaje
      </button>
      <a className="boton boton-claro" href={nota} target="_blank" rel="noreferrer">
        Anotar en Google Calendar
      </a>
      <span role="status">
        {copiado === 'si' && 'Copiado. Pégalo en el grupo del barrio.'}
        {copiado === 'fallo' && 'El navegador no dejó copiar. Usa el botón de WhatsApp.'}
      </span>
    </div>
  )
}
