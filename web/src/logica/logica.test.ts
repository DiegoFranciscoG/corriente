import { expect, test } from 'vitest'
import { AHORA, canton, cantones, corteDe, datos, empresa } from '../pruebas/muestra'
import type { Datos } from '../tipos'
import { buscar, indice } from './buscar'
import { anotar, calendario, mensaje, suscribir, suscribirGoogle } from './compartir'
import { estados, vistaDe, voz } from './estado'
import { preparar } from './preparar'
import { DIA } from './tiempo'
import { razon, titular } from './titular'

const vista = (dpa: string, d: Datos = datos, ahora = AHORA) => vistaDe(canton(dpa), d, ahora)

test('Ambato tiene cortes anunciados', () => {
  const v = vista('1801')
  expect(v.estado).toBe('corte')
  expect(titular(canton('1801'), v, '2026-12-26', AHORA).titulo).toBe(
    'En Ambato cortan la luz el sábado 26 de diciembre, de 3:00 a 6:00',
  )
  const hoy = titular(canton('1801'), v, '2026-12-24', AHORA)
  expect(hoy.titulo).toBe('En Ambato no hay nada anunciado para hoy')
  expect(hoy.bajada).toContain('el sábado 26 de diciembre')
})

test('durante el corte dice hasta qué hora', () => {
  const ahora = Date.parse('2026-12-26T09:00:00Z')
  expect(titular(canton('1801'), vista('1801', datos, ahora), '2026-12-26', ahora).titulo).toBe(
    'En Ambato hay un corte ahora, hasta las 6:00',
  )
})

test('Ibarra sale sin cortes porque Emelnorte sí avisa', () => {
  const v = vista('1001')
  expect(v.estado).toBe('sin')
  expect(titular(canton('1001'), v, '2026-12-24', AHORA).titulo).toBe('En Ibarra nadie ha anunciado cortes')
})

test('en Cuenca no se sabe: su empresa no publica nada que se pueda leer', () => {
  const v = vista('0101')
  expect(v.estado).toBe('nose')
  const { titulo, bajada } = titular(canton('0101'), v, '2026-12-24', AHORA)
  expect(titulo).toBe('En Cuenca no se sabe')
  expect(bajada).toContain('Lo último que Centrosur publicó en su página es del miércoles 8 de julio')
  expect(bajada).toContain('136')
})

test('en Azogues puede haber un corte: la hora está en una imagen', () => {
  const v = vista('0301')
  expect(v.estado).toBe('posible')
  expect(v.sinHora.length).toBeGreaterThan(0)
  expect(titular(canton('0301'), v, '2026-12-24', AHORA).bajada).toContain('dentro de una imagen')
})

test('si la página no se pudo leer en un día, deja de decir que no hay cortes', () => {
  const tarde = AHORA + 2 * DIA
  expect(vista('1001', datos, tarde).estado).toBe('nose')
  expect(voz(empresa('EMELNORTE'), tarde)).toBe('sinleer')
  expect(razon(empresa('EMELNORTE'), tarde)).toContain('no se pudo leer')
})

test('una empresa que dejó de publicar hace meses ya no cuenta como que avisa', () => {
  const e = { ...empresa('EMELNORTE'), ultimo_aviso: '2026-08-01T15:00:00Z' }
  expect(voz(e, AHORA)).toBe('callada')
  expect(razon(e, AHORA)).toBe(
    'Lo último que Emelnorte publicó en su página es del sábado 1 de agosto. Desde entonces no se sabe.',
  )
  expect(razon({ ...e, ultimo_aviso: '2025-08-01T15:00:00Z' }, AHORA)).toContain('1 de agosto de 2025')
  const { ultimo_aviso: _, ...nunca } = empresa('CNEL-MAN')
  expect(razon(nunca, AHORA)).toContain('todavía no le hemos visto publicar ninguno')
})

test('un aviso retirado no cuenta como corte, pero se muestra', () => {
  const quitados = {
    ...datos,
    avisos: datos.avisos.map((a) => ({ ...a, retirado: '2026-12-24T20:00:00Z' })),
  }
  const v = vista('1801', quitados)
  expect(v.estado).not.toBe('corte')
  expect(v.retirados.length).toBeGreaterThan(0)
})

test('cada cantón del país tiene un color', () => {
  const m = estados(cantones, datos, AHORA)
  expect(m.size).toBe(cantones.length)
  expect([...m.values()].filter((e) => e === 'corte').length).toBe(3)
})

test('se encuentra una calle escrita en un aviso, aunque falte la tilde', () => {
  const entradas = indice(cantones, datos.avisos)
  const [mera] = buscar(entradas, 'calle Mera')
  expect(mera).toMatchObject({ dpa: '1801', texto: 'Mera' })
  expect(mera?.aviso).toBeDefined()
  expect(buscar(entradas, 'mera ambato')[0]?.aviso).toBe(mera?.aviso)
  expect(buscar(entradas, 'mera')[0]).toMatchObject({ dpa: '1602', detalle: 'cantón de Pastaza' })
  expect(buscar(entradas, 'canar')[0]).toMatchObject({ dpa: '0303' })
  expect(buscar(entradas, 'cuenca')[0]).toMatchObject({ dpa: '0101', detalle: 'cantón de Azuay' })
  expect(buscar(entradas, 'tarqui').some((h) => h.detalle.startsWith('parroquia de Cuenca'))).toBe(true)
  expect(buscar(entradas, 'a')).toEqual([])
  expect(buscar(entradas, 'xyzw')).toEqual([])
})

test('el mensaje del barrio se entiende sin abrir el enlace', () => {
  const texto = mensaje(corteDe('1801'), canton('1801'), empresa('EEASA'))
  expect(texto).toContain('Corte de luz en Ambato: sábado 26 de diciembre, de 3:00 a 6:00.')
  expect(texto).toContain('Lugares: ')
  expect(texto).toContain('https://www.eeasa.com.ec/')
})

test('si el aviso no dice el cantón, el mensaje tampoco lo afirma', () => {
  const suelto = vista('1801').posibles[0]
  if (!suelto) throw new Error('no hay aviso sin cantón')
  const texto = mensaje(suelto, canton('1801'), empresa('EEASA'))
  expect(texto).not.toContain('Corte de luz en Ambato')
  expect(texto).toContain('El aviso no dice en qué cantón es.')
  expect(new URL(anotar(suelto, canton('1801'), empresa('EEASA'))).searchParams.get('text')).toBe(
    'Posible corte de luz',
  )
})

test('los calendarios usan la dirección publicada y la hora en UTC', () => {
  expect(calendario('1801')).toBe('https://diegofranciscog.github.io/corriente/datos/calendarios/1801.ics')
  expect(suscribir('1801')).toMatch(/^webcal:\/\//)
  expect(suscribirGoogle('1801')).toContain('cid=webcal%3A%2F%2F')
  const url = new URL(anotar(corteDe('1801'), canton('1801'), empresa('EEASA')))
  expect(url.searchParams.get('dates')).toBe('20261226T080000Z/20261226T110000Z')
})

test('los consejos cambian con lo que dura el corte', () => {
  const h = 3_600_000
  const texto = (ms: number, madrugada = false) =>
    preparar(ms, madrugada)
      .map((c) => c.texto)
      .join(' ')
  expect(texto(3 * h)).toContain('No la abras')
  expect(texto(8 * h)).toContain('hielera')
  expect(texto(30 * h)).toContain('botellas de agua')
  expect(texto(3 * h, true)).toContain('antes de dormir')
})
