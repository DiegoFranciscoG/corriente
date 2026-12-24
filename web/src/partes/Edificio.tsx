import type { CSSProperties } from 'react'
import arte from '../arte/ventanas.json'
import { apagadas, diaLargo, rango } from '../logica/tiempo'

interface Props {
  dia: string
  cortes: { inicio: number; fin: number }[]
  /** Cortes que quizá no son de este cantón: la ventana queda a media luz. */
  dudosos?: { inicio: number; fin: number }[]
  desfase: number
  /** La hora actual, si el día que se mira es hoy. */
  ahora?: number
}

const [anchoModulo = 0, altoModulo = 0] = arte.modulo
const [anchoVentana = 0, altoVentana = 0] = arte.ventana
const margenX = (anchoModulo - anchoVentana) / 2

const FOTOS = (nombre: string) => ({
  src: `./${nombre}-1200.webp`,
  srcSet: `./${nombre}-1200.webp 1200w, ./${nombre}-2400.webp 2400w`,
  sizes: '(max-width: 900px) 185vw, 100vw',
})

/**
 * Un edificio con una ventana por cada hora del día. Son dos fotos del mismo
 * edificio: encima de la que tiene la luz prendida se recorta, hora por hora, la
 * que la tiene cortada. Un corte de 6:30 apaga media ventana.
 */
export function Edificio({ dia, cortes, dudosos = [], desfase, ahora }: Props) {
  const seguros = apagadas(cortes, dia, desfase)
  const tramos = [
    ...seguros.map((t) => ({ ...t, duda: false })),
    ...apagadas(dudosos, dia, desfase)
      .filter((t) => !seguros.some((s) => s.hora === t.hora))
      .map((t) => ({ ...t, duda: true })),
  ]
  const horarios = [...new Set(cortes.map((c) => rango(c.inicio, c.fin, desfase).replace(/^de /, '')))]
  const texto =
    cortes.length === 0
      ? `Edificio con ${dudosos.length > 0 ? 'algunas ventanas a media luz' : 'las 24 ventanas prendidas'}: ningún corte seguro para el ${diaLargo(dia)}.`
      : `Edificio de 24 ventanas, una por hora. El ${diaLargo(dia)} se apagan las de ${horarios.join(' y de ')}.`

  return (
    <div className="edificio" role="img" aria-label={texto}>
      <img className="edificio-foto" alt="" {...FOTOS('prendida')} width={2400} height={1213} />
      {tramos.map((t, i) => {
        const v = arte.ventanas[t.hora]
        if (!v) return null
        const izquierda = v.x - (t.desde === 0 ? margenX : 0) + anchoVentana * t.desde
        const derecha = v.x + (t.hasta === 1 ? margenX : 0) + anchoVentana * t.hasta
        const arriba = v.y - (altoModulo - altoVentana) / 2
        const estilo = {
          clipPath: `inset(${arriba}% ${100 - derecha}% ${100 - arriba - altoModulo}% ${izquierda}%)`,
          '--turno': i,
        } as CSSProperties
        return (
          <img
            key={`${dia}-${t.hora}`}
            className={t.duda ? 'edificio-corte edificio-duda' : 'edificio-corte'}
            alt=""
            {...FOTOS('cortada')}
            style={estilo}
          />
        )
      })}
      {arte.ventanas.map((v) => {
        const apagada = tramos.some((t) => t.hora === v.hora)
        const actual = ahora !== undefined && new Date(ahora + desfase * 3_600_000).getUTCHours() === v.hora
        return (
          <span
            key={v.hora}
            className={`hora${apagada ? ' hora-corte' : ''}${actual ? ' hora-actual' : ''}`}
            style={{ left: `${v.x + anchoVentana / 2}%`, top: `${v.y + altoVentana}%` }}
          >
            {v.hora}:00
          </span>
        )
      })}
    </div>
  )
}
