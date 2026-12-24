import { expect, test } from 'vitest'
import { apagadas, cuando, desfase, diaDe, duracion, hace, hora, rango, sumarDias } from './tiempo'

const t = Date.parse

test('Galápagos va una hora detrás del continente', () => {
  expect(desfase('2001')).toBe(-6)
  expect(desfase('1801')).toBe(-5)
  expect(desfase(undefined)).toBe(-5)
  expect(hora(t('2026-12-26T08:00:00Z'), -5)).toBe('3:00')
  expect(hora(t('2026-12-26T08:00:00Z'), -6)).toBe('2:00')
})

test('el día es el del cantón, no el de Greenwich', () => {
  expect(diaDe(t('2026-12-25T04:59:00Z'), -5)).toBe('2026-12-24')
  expect(diaDe(t('2026-12-25T05:00:00Z'), -5)).toBe('2026-12-25')
  expect(diaDe(t('2026-12-25T05:00:00Z'), -6)).toBe('2026-12-24')
  expect(sumarDias('2026-12-31', 1)).toBe('2027-01-01')
})

test('un corte que termina a medianoche dice 24:00', () => {
  expect(rango(t('2026-12-26T23:00:00Z'), t('2026-12-27T05:00:00Z'), -5)).toBe('de 18:00 a 24:00')
})

test('los días cercanos se dicen con palabras', () => {
  expect(cuando('2026-12-24', '2026-12-24')).toBe('hoy')
  expect(cuando('2026-12-25', '2026-12-24')).toBe('mañana')
  expect(cuando('2026-12-23', '2026-12-24')).toBe('ayer')
  expect(cuando('2026-12-26', '2026-12-24')).toBe('el sábado 26 de diciembre')
})

test('las duraciones se leen como se hablan', () => {
  const min = 60_000
  expect([45, 60, 90, 150, 190].map((m) => duracion(m * min))).toEqual([
    '45 minutos',
    '1 hora',
    '1 hora y media',
    '2 horas y media',
    '3 horas y 10 minutos',
  ])
  expect(hace(0, min)).toBe('hace un momento')
  expect(hace(0, 23 * min)).toBe('hace 23 minutos')
  expect(hace(0, 60 * min)).toBe('hace 1 hora')
  expect(hace(0, 72 * 60 * min)).toBe('hace 3 días')
  expect(hace(10 * min, 0)).toBe('hace un momento')
})

test('un corte de 6:30 a 8:30 apaga media ventana de las 6 y media de las 8', () => {
  const corte = { inicio: t('2026-12-27T11:30:00Z'), fin: t('2026-12-27T13:30:00Z') }
  expect(apagadas([corte], '2026-12-27', -5)).toEqual([
    { hora: 6, desde: 0.5, hasta: 1 },
    { hora: 7, desde: 0, hasta: 1 },
    { hora: 8, desde: 0, hasta: 0.5 },
  ])
  expect(apagadas([corte], '2026-12-28', -5)).toEqual([])
})

test('un corte que cruza la medianoche apaga ventanas en los dos días', () => {
  const corte = { inicio: t('2026-12-27T04:00:00Z'), fin: t('2026-12-27T07:00:00Z') }
  expect(apagadas([corte], '2026-12-26', -5).map((x) => x.hora)).toEqual([23])
  expect(apagadas([corte], '2026-12-27', -5).map((x) => x.hora)).toEqual([0, 1])
})
