import { cleanup, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { App } from './App'
import { AHORA, cantones, datos, mapa } from './pruebas/muestra'
import type { Datos } from './tipos'

const servir = (d: Datos | undefined) =>
  vi.stubGlobal('fetch', async (ruta: string) => {
    if (!d) return new Response('', { status: 503 })
    const cuerpo = ruta.endsWith('avisos.json') ? d : ruta.endsWith('cantones.json') ? cantones : mapa
    return Response.json(cuerpo)
  })

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['Date'], now: AHORA })
  vi.stubGlobal('scrollTo', () => {})
  localStorage.clear()
  history.replaceState(null, '', '/')
  servir(datos)
})

afterEach(() => {
  cleanup()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

const titulo = () => screen.getByRole('heading', { level: 1 }).textContent

test('de una calle al corte: se busca, sale el cantón y se resalta el aviso', async () => {
  const u = userEvent.setup()
  render(<App />)
  await u.type(await screen.findByRole('combobox'), 'calle mera')
  expect(screen.getAllByRole('option')[0]?.textContent).toContain('lo nombra un aviso de Ambato')
  await u.keyboard('{Enter}')
  expect(titulo()).toBe('En Ambato cortan la luz el sábado 26 de diciembre, de 3:00 a 6:00')
  expect(document.querySelector('.corte-buscado')?.textContent).toContain('Mera')
  expect(location.hash).toBe('#/canton/1801')
  expect(document.querySelectorAll('.edificio-corte')).toHaveLength(3)
  const casa = screen.getByRole('img', { name: /se apagan las de 3:00 a 6:00/ })
  expect(casa).toBeDefined()
  const wa = screen.getAllByRole('link', { name: 'Mandar por WhatsApp' })[0]
  expect(decodeURIComponent(wa?.getAttribute('href') ?? '')).toContain('Corte de luz en Ambato')
})

test('al tocar otro día, el edificio se vuelve a prender', async () => {
  const u = userEvent.setup()
  history.replaceState(null, '', '#/canton/1801')
  render(<App />)
  const dias = await screen.findByRole('group', { name: 'Elige el día' })
  await u.click(within(dias).getByRole('button', { name: /24/ }))
  expect(titulo()).toBe('En Ambato no hay nada anunciado para hoy')
  expect(document.querySelectorAll('.edificio-corte')).toHaveLength(0)
})

test('recuerda el cantón y deja volver a todo el país', async () => {
  const u = userEvent.setup()
  localStorage.setItem('corriente.canton', '0101')
  render(<App />)
  await waitFor(() => expect(titulo()).toBe('En Cuenca no se sabe'))
  expect(screen.getByText('Hoy llegaría vacío:')).toBeDefined()
  await u.click(screen.getByRole('button', { name: 'corriente, ver todo el país' }))
  expect(titulo()).toBe('¿Te van a cortar la luz?')
  expect(localStorage.getItem('corriente.canton')).toBeNull()
})

test('si hoy no hay cortes publicados lo dice y no rellena', async () => {
  servir({ ...datos, avisos: [], sin_hora: [] })
  render(<App />)
  expect(await screen.findByRole('heading', { name: 'Hoy no hay cortes publicados' })).toBeDefined()
  expect(screen.getByRole('heading', { name: 'Ningún cantón con cortes anunciados' })).toBeDefined()
  expect(document.querySelectorAll('.corte article, article.corte')).toHaveLength(0)
})

test('si ninguna página abrió, no dice que no hay cortes', async () => {
  servir({
    ...datos,
    avisos: [],
    sin_hora: [],
    empresas: datos.empresas.map(({ ultimo_aviso: _, ...e }) => ({
      ...e,
      lectura: { en: datos.generado, bien: false, detalle: 'No se pudo abrir la página.' },
    })),
  })
  render(<App />)
  expect(await screen.findByRole('heading', { name: 'No se sabe si hay cortes' })).toBeDefined()
  expect(screen.getByText(/Ninguna página oficial se pudo leer/)).toBeDefined()
  expect(screen.queryByText(/Hoy no hay cortes/)).toBeNull()
})

test('si la lectura es vieja avisa que puede faltar algo', async () => {
  servir({ ...datos, generado: '2026-12-23T21:00:00Z' })
  render(<App />)
  expect(await screen.findByText(/Puede faltar algún aviso/)).toBeDefined()
})

test('si no llegan los datos explica qué hacer y reintenta', async () => {
  const u = userEvent.setup()
  servir(undefined)
  render(<App />)
  expect((await screen.findByRole('alert')).textContent).toContain('No se pudieron traer los avisos')
  servir(datos)
  await u.click(screen.getByRole('button', { name: 'Intentar otra vez' }))
  expect(await screen.findByRole('combobox')).toBeDefined()
})

test('un aviso retirado sale tachado y dice que lo quitaron', async () => {
  history.replaceState(null, '', '#/canton/1801')
  servir({
    ...datos,
    avisos: datos.avisos.map((a) => ({ ...a, retirado: '2026-12-24T20:40:00Z' })),
  })
  render(<App />)
  expect((await screen.findAllByText(/quitó este aviso de su página hace 1 hora/)).length).toBeGreaterThan(0)
  expect(screen.queryByRole('link', { name: 'Mandar por WhatsApp' })).toBeNull()
})

test('una empresa cuya página falló lo dice en la lista', async () => {
  servir({
    ...datos,
    empresas: datos.empresas.map((e) =>
      e.codigo === 'EEASA' && e.lectura
        ? { ...e, lectura: { ...e.lectura, bien: false, detalle: 'La página tardó demasiado.' } }
        : e,
    ),
  })
  render(<App />)
  const fila = (await screen.findByRole('link', { name: 'Eléctrica Ambato' })).closest('tr')
  expect(fila?.textContent).toContain('La página tardó demasiado.')
  expect(fila?.textContent).toContain('falló hace')
  expect(screen.getByText(/No abrió la de Eléctrica Ambato/)).toBeDefined()
})

test('copiar el mensaje confirma, y si el navegador no deja lo explica', async () => {
  const u = userEvent.setup()
  history.replaceState(null, '', '#/canton/1801')
  render(<App />)
  const [boton] = await screen.findAllByRole('button', { name: 'Copiar el mensaje' })
  if (!boton) throw new Error('sin botón')
  await u.click(boton)
  expect(await screen.findByText(/Pégalo en el grupo/)).toBeDefined()
  expect(await navigator.clipboard.readText()).toContain('Corte de luz en Ambato')
  vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('no'))
  await u.click(boton)
  expect(await screen.findByText(/no dejó copiar/)).toBeDefined()
})
