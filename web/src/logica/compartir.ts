import type { Aviso, Canton, Empresa } from '../tipos'
import { desfase, diaDe, diaLargo, rango } from './tiempo'

export const SITIO = 'https://diegofranciscog.github.io/corriente/'

/** El mensaje que alguien pega en el grupo del barrio: entero, sin abrir enlaces. */
export function mensaje(a: Aviso, c: Canton, e: Empresa | undefined): string {
  const h = desfase(c.dpa)
  const inicio = Date.parse(a.inicio)
  const quien = e?.nombre ?? a.empresa
  const suyo = a.cantones.includes(c.dpa)
  const donde = a.sectores.map((s) => s.nombre).join(', ')
  return [
    `Corte de luz ${suyo ? `en ${c.nombre}` : `de la ${quien}`}: ${diaLargo(diaDe(inicio, h))}, ${rango(inicio, Date.parse(a.fin), h)}.`,
    donde ? `Lugares: ${donde}.` : 'El aviso no escribe los lugares: están en la imagen oficial.',
    ...(suyo ? [] : ['El aviso no dice en qué cantón es.']),
    `Lo anunció ${quien}: ${a.url}`,
  ].join('\n')
}

const sello = (iso: string): string => new Date(iso).toISOString().replace(/[-:]/g, '').replace(/\.\d+/, '')

/** Un solo corte a Google Calendar: es lo que funciona en un Android sin pasar por la computadora. */
export function anotar(a: Aviso, c: Canton, e: Empresa | undefined): string {
  const q = new URLSearchParams({
    action: 'TEMPLATE',
    text: a.cantones.includes(c.dpa) ? `Corte de luz en ${c.nombre}` : 'Posible corte de luz',
    dates: `${sello(a.inicio)}/${sello(a.fin)}`,
    details: mensaje(a, c, e),
  })
  return `https://calendar.google.com/calendar/render?${q}`
}

export const calendario = (dpa: string): string => `${SITIO}datos/calendarios/${dpa}.ics`

/** iPhone, Mac y Outlook abren webcal: directo en su calendario. */
export const suscribir = (dpa: string): string => calendario(dpa).replace('https:', 'webcal:')

export const suscribirGoogle = (dpa: string): string =>
  `https://calendar.google.com/calendar/r?cid=${encodeURIComponent(suscribir(dpa))}`
