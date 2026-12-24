import { duracion } from './tiempo'

// Tiempos de los CDC de Estados Unidos (24 nov 2025): refrigeradora cerrada, 4
// horas; congelador lleno, 48; a medias, 24. No se encontró una guía ecuatoriana
// con esos números.
export const FUENTE_ALIMENTOS = 'https://www.cdc.gov/food-safety/foods/keep-food-safe-after-emergency.html'

const HORA = 3_600_000

export interface Consejo {
  tema: string
  texto: string
}

export function preparar(ms: number, empiezaDeMadrugada: boolean): Consejo[] {
  const cuanto = duracion(ms)
  const h = ms / HORA
  const comida =
    h <= 4
      ? `No la abras. Cerrada conserva el frío 4 horas y este corte es de ${cuanto}.`
      : `Cerrada aguanta 4 horas y este corte es de ${cuanto}. Pasa la carne, la leche y las sobras a una hielera.`
  const congelador =
    h <= 24
      ? 'Lleno aguanta 48 horas; a medio llenar, 24. Con este corte no debería descongelarse si no lo abres.'
      : `Lleno aguanta 48 horas; a medio llenar, 24. Este corte es de ${cuanto}: llénalo con botellas de agua.`
  return [
    { tema: 'Refrigeradora', texto: comida },
    { tema: 'Congelador', texto: congelador },
    {
      tema: 'Teléfono',
      texto: empiezaDeMadrugada
        ? 'Déjalo cargado antes de dormir. Si usas alarma, que no dependa de un reloj enchufado.'
        : 'Cárgalo antes de que empiece. Sin luz tampoco hay wifi en la casa.',
    },
    {
      tema: 'Agua',
      texto: 'Si en tu casa sube con bomba, junta un balde: sin luz la bomba no trabaja.',
    },
    {
      tema: 'Equipos médicos',
      texto: 'Si alguien usa oxígeno u otro aparato enchufado, llama a la empresa antes del corte.',
    },
  ]
}
