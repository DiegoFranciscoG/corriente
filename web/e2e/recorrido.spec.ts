import { readFileSync } from 'node:fs'
import AxeBuilder from '@axe-core/playwright'
import { expect, type Page, test } from '@playwright/test'

// Avisos oficiales del 24 de diciembre de 2026, tal como los publicó el recolector.
const muestra = (n: string) => readFileSync(new URL(`../pruebas/muestra/${n}`, import.meta.url), 'utf8')
const AHORA = new Date('2026-12-24T21:40:00Z')

async function abrir(page: Page, ruta = '/', avisos = muestra('avisos.json')) {
  await page.clock.setFixedTime(AHORA)
  await page.route('**/datos/*.json', (r) => {
    const archivo = r.request().url().split('/').at(-1) ?? ''
    return r.fulfill({ json: JSON.parse(archivo === 'avisos.json' ? avisos : muestra(archivo)) })
  })
  await page.goto(ruta)
}

const sinFallas = async (page: Page) => {
  const { violations } = await new AxeBuilder({ page }).analyze()
  expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target).join(' ')}`)).toEqual([])
}

const cabeTodo = async (page: Page) =>
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)

test('alguien en Ambato busca su calle, ve el corte y se lo manda al barrio', async ({ page }) => {
  await abrir(page)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('¿Te van a cortar la luz?')
  await sinFallas(page)
  await cabeTodo(page)

  await page.getByRole('combobox').fill('calle mera')
  await page.getByRole('option', { name: /aviso de Ambato/ }).click()

  await expect(page.getByRole('heading', { level: 1 })).toHaveText(
    'En Ambato cortan la luz el sábado 26 de diciembre, de 3:00 a 6:00',
  )
  await expect(page.locator('.edificio-corte')).toHaveCount(3)
  await expect(page.locator('.corte-buscado')).toContainText('Mera')
  await expect(
    page.locator('.corte-buscado').getByRole('link', { name: 'Mandar por WhatsApp' }),
  ).toHaveAttribute('href', /^https:\/\/wa\.me\/\?text=Corte%20de%20luz%20en%20Ambato/)
  await expect(page.getByRole('link', { name: 'iPhone, Mac u Outlook' })).toHaveAttribute(
    'href',
    /^webcal:.*1801\.ics$/,
  )
  await page.waitForTimeout(1200) // termina de apagarse el edificio
  await sinFallas(page)
  await cabeTodo(page)

  await page.goBack()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('¿Te van a cortar la luz?')
})

test('con la ubicación llega a su cantón sin escribir', async ({ page, context }) => {
  await context.grantPermissions(['geolocation'])
  await context.setGeolocation({ latitude: -2.9, longitude: -79.005 })
  await abrir(page)
  await page.getByRole('button', { name: 'Usar dónde estoy' }).click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('En Cuenca no se sabe')
  await expect(page.locator('.casa-nose')).toBeVisible()
  await sinFallas(page)
})

test('Galápagos se encuentra por ubicación en su propio recuadro', async ({ page, context }) => {
  await context.grantPermissions(['geolocation'])
  await context.setGeolocation({ latitude: -0.65, longitude: -90.35 })
  await abrir(page)
  await page.getByRole('button', { name: 'Usar dónde estoy' }).click()
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Santa Cruz')
})

test('fuera del Ecuador lo dice', async ({ page, context }) => {
  await context.grantPermissions(['geolocation'])
  await context.setGeolocation({ latitude: 40.4, longitude: -3.7 })
  await abrir(page)
  await page.getByRole('button', { name: 'Usar dónde estoy' }).click()
  await expect(page.getByText('no cae en ningún cantón')).toBeVisible()
})

test('se puede usar solo con el teclado', async ({ page, isMobile }) => {
  test.skip(isMobile, 'el teléfono no tiene teclado con flechas')
  await abrir(page)
  await page.getByRole('combobox').focus()
  await page.keyboard.type('ibar')
  await page.keyboard.press('ArrowDown')
  await page.keyboard.press('ArrowUp')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('En Ibarra nadie ha anunciado cortes')
})

test('si hoy no hay cortes publicados lo dice', async ({ page }) => {
  const d = JSON.parse(muestra('avisos.json'))
  await abrir(page, '/', JSON.stringify({ ...d, avisos: [], sin_hora: [] }))
  await expect(page.getByRole('heading', { name: 'Hoy no hay cortes publicados' })).toBeVisible()
  await sinFallas(page)
})

test('sin internet muestra lo último que se guardó', async ({ page, context }) => {
  await page.goto('/')
  await page.evaluate(() => navigator.serviceWorker.ready)
  await page.reload()
  await expect(page.getByRole('combobox')).toBeVisible()
  await context.setOffline(true)
  await page.reload()
  await expect(page.getByRole('combobox')).toBeVisible()
})
