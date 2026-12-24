import type { Aviso, Canton, Datos, Empresa, SinHora } from '../tipos'
import { DIA } from './tiempo'

// Lo más importante de esta página: no confundir "no hay cortes" con "no se
// sabe". Un cantón solo sale tranquilo si su empresa de verdad avisa en su página
// y esa página se pudo leer hace poco.

export type Estado = 'corte' | 'posible' | 'sin' | 'nose'

export type Voz = 'habla' | 'callada' | 'sinleer' | 'cerrada'

const LECTURA_FRESCA = DIA
const SILENCIO = 60 * DIA

/** Si se puede confiar en que la empresa habría avisado. */
export function voz(e: Empresa, ahora: number): Voz {
  if (e.modo === 'cerrada') return 'cerrada'
  const buena = e.lectura?.ultima_buena
  if (!buena || ahora - Date.parse(buena) > LECTURA_FRESCA) return 'sinleer'
  if (!e.ultimo_aviso || ahora - Date.parse(e.ultimo_aviso) > SILENCIO) return 'callada'
  return 'habla'
}

export const pendiente = (a: Aviso, ahora: number): boolean => !a.retirado && Date.parse(a.fin) > ahora

export interface Vista {
  estado: Estado
  /** Cortes que nombran este cantón, del más cercano al más lejano. */
  suyos: Aviso[]
  /** Cortes de su empresa que no dicen el cantón. */
  posibles: Aviso[]
  sinHora: SinHora[]
  retirados: Aviso[]
  empresas: Empresa[]
}

export function vistaDe(c: Canton, d: Datos, ahora: number): Vista {
  const empresas = c.empresas.flatMap((x) => d.empresas.find((e) => e.codigo === x) ?? [])
  const pendientes = d.avisos.filter((a) => pendiente(a, ahora))
  const suyos = pendientes.filter((a) => a.cantones.includes(c.dpa))
  const posibles = pendientes.filter((a) => a.cantones.length === 0 && c.empresas.includes(a.empresa))
  const sinHora = d.sin_hora.filter((s) => (s.canton ? s.canton === c.dpa : c.empresas.includes(s.empresa)))
  const retirados = d.avisos.filter(
    (a) => a.retirado && Date.parse(a.fin) > ahora && a.cantones.includes(c.dpa),
  )
  let estado: Estado = 'nose'
  if (suyos.length > 0) estado = 'corte'
  else if (posibles.length > 0 || sinHora.length > 0) estado = 'posible'
  else if (empresas.length > 0 && empresas.every((e) => voz(e, ahora) === 'habla')) estado = 'sin'
  return { estado, suyos, posibles, sinHora, retirados, empresas }
}

/** Estado de todos los cantones, para el mapa. */
export function estados(cantones: Canton[], d: Datos, ahora: number): Map<string, Estado> {
  return new Map(cantones.map((c) => [c.dpa, vistaDe(c, d, ahora).estado]))
}
