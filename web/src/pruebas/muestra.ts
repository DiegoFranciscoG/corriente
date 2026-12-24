import avisos from '../../pruebas/muestra/avisos.json'
import listaCantones from '../../pruebas/muestra/cantones.json'
import dibujo from '../../pruebas/muestra/mapa.json'
import type { Aviso, Canton, Datos, Empresa, Mapa } from '../tipos'

// Lo que se publicó con los avisos oficiales del 24 de diciembre de 2026.
export const datos = avisos as unknown as Datos
export const cantones = listaCantones as unknown as Canton[]
export const mapa = dibujo as unknown as Mapa

/** Jueves 24 de diciembre de 2026, 16:40 en el continente. */
export const AHORA = Date.parse('2026-12-24T21:40:00Z')

export const canton = (dpa: string): Canton => {
  const c = cantones.find((x) => x.dpa === dpa)
  if (!c) throw new Error(`no está el cantón ${dpa}`)
  return c
}

export const empresa = (codigo: string): Empresa => {
  const e = datos.empresas.find((x) => x.codigo === codigo)
  if (!e) throw new Error(`no está la empresa ${codigo}`)
  return e
}

export const corteDe = (dpa: string): Aviso => {
  const a = datos.avisos.find((x) => x.cantones.includes(dpa))
  if (!a) throw new Error(`no hay cortes en ${dpa}`)
  return a
}
