// Ecuador no cambia la hora: el continente va cinco horas detrás de UTC y
// Galápagos, seis. Los días se cuentan en la hora del cantón, no en la del
// teléfono de quien mira.

const HORA = 3_600_000
export const DIA = 24 * HORA

export const desfase = (dpa: string | undefined): number => (dpa?.startsWith('20') ? -6 : -5)

/** El instante corrido a la hora local, para leerlo con los métodos UTC. */
const local = (instante: number, horas: number) => new Date(instante + horas * HORA)

/** "2026-12-26", el día local de un instante. */
export const diaDe = (instante: number, horas: number): string =>
  local(instante, horas).toISOString().slice(0, 10)

/** El instante en que empieza un día local. */
export const empieza = (dia: string, horas: number): number => Date.parse(`${dia}T00:00:00Z`) - horas * HORA

export const sumarDias = (dia: string, n: number): string =>
  new Date(Date.parse(`${dia}T00:00:00Z`) + n * DIA).toISOString().slice(0, 10)

const DIAS = ['domingo', 'lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado']
const MESES = [
  'enero',
  'febrero',
  'marzo',
  'abril',
  'mayo',
  'junio',
  'julio',
  'agosto',
  'septiembre',
  'octubre',
  'noviembre',
  'diciembre',
]

/** "sábado 26 de diciembre" */
export function diaLargo(dia: string): string {
  const d = new Date(`${dia}T00:00:00Z`)
  return `${DIAS[d.getUTCDay()]} ${d.getUTCDate()} de ${MESES[d.getUTCMonth()]}`
}

/** " de diciembre", para completar en voz el número que se ve. */
export const mesDe = (dia: string): string => ` de ${MESES[Number(dia.slice(5, 7)) - 1]}`

export function diaCorto(dia: string): { nombre: string; numero: number } {
  const d = new Date(`${dia}T00:00:00Z`)
  return { nombre: (DIAS[d.getUTCDay()] ?? '').slice(0, 3), numero: d.getUTCDate() }
}

/** "hoy", "mañana" o "el sábado 26 de diciembre". */
export function cuando(dia: string, hoy: string): string {
  if (dia === hoy) return 'hoy'
  if (dia === sumarDias(hoy, 1)) return 'mañana'
  if (dia === sumarDias(hoy, -1)) return 'ayer'
  return `el ${diaLargo(dia)}`
}

/** "3:00", "13:30" */
export function hora(instante: number, horas: number): string {
  const d = local(instante, horas)
  return `${d.getUTCHours()}:${String(d.getUTCMinutes()).padStart(2, '0')}`
}

/** "de 3:00 a 6:00"; si termina a medianoche dice "a 24:00". */
export function rango(inicio: number, fin: number, horas: number): string {
  const f = hora(fin, horas)
  return `de ${hora(inicio, horas)} a ${f === '0:00' ? '24:00' : f}`
}

/** "3 horas", "2 horas y media", "45 minutos" */
export function duracion(ms: number): string {
  const minutos = Math.round(ms / 60_000)
  const h = Math.floor(minutos / 60)
  const m = minutos % 60
  if (h === 0) return `${m} minutos`
  const horas = h === 1 ? '1 hora' : `${h} horas`
  if (m === 0) return horas
  return m === 30 ? `${horas} y media` : `${horas} y ${m} minutos`
}

/** "hace 5 minutos", "hace 3 horas", "hace 2 días" */
export function hace(instante: number, ahora: number): string {
  const min = Math.max(0, Math.round((ahora - instante) / 60_000))
  if (min < 2) return 'hace un momento'
  if (min < 60) return `hace ${min} minutos`
  const h = Math.round(min / 60)
  if (h < 48) return h === 1 ? 'hace 1 hora' : `hace ${h} horas`
  return `hace ${Math.round(h / 24)} días`
}

export interface Tramo {
  hora: number
  /** Parte de la hora que queda sin luz, de 0 a 1. */
  desde: number
  hasta: number
}

/** Qué ventanas del edificio se apagan en un día, y qué parte de cada una. */
export function apagadas(cortes: { inicio: number; fin: number }[], dia: string, horas: number): Tramo[] {
  const base = empieza(dia, horas)
  const tramos: Tramo[] = []
  for (let h = 0; h < 24; h++) {
    const a = base + h * HORA
    let desde = 1
    let hasta = 0
    for (const c of cortes) {
      const i = Math.max(c.inicio, a)
      const f = Math.min(c.fin, a + HORA)
      if (f > i) {
        desde = Math.min(desde, (i - a) / HORA)
        hasta = Math.max(hasta, (f - a) / HORA)
      }
    }
    if (hasta > desde) tramos.push({ hora: h, desde, hasta })
  }
  return tramos
}
