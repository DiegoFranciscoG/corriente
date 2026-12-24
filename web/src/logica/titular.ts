import type { Aviso, Canton, Empresa } from '../tipos'
import { type Vista, voz } from './estado'
import { cuando, desfase, diaDe, diaLargo, hace, hora, rango } from './tiempo'

export interface Titular {
  titulo: string
  bajada: string
}

const frases = (partes: string[]): string =>
  partes.length < 2 ? (partes[0] ?? '') : `${partes.slice(0, -1).join(', ')} y ${partes.at(-1)}`

/** Los horarios de un día sin repetir: "de 3:00 a 6:00 y de 7:00 a 9:00". */
export function horarios(avisos: Aviso[], horas: number): string {
  return frases([...new Set(avisos.map((a) => rango(Date.parse(a.inicio), Date.parse(a.fin), horas)))])
}

const telefono = (e: Empresa | undefined): string =>
  e?.telefono ? ` Para un daño que nadie anunció, llama al ${e.telefono}.` : ''

const conAnio = (fecha: string, ahora: number): string => {
  const dia = diaDe(Date.parse(fecha), -5)
  const anio = dia.slice(0, 4)
  return diaLargo(dia) + (anio === diaDe(ahora, -5).slice(0, 4) ? '' : ` de ${anio}`)
}

/** Por qué no se sabe, dicho de cada empresa. */
export function razon(e: Empresa, ahora: number): string {
  switch (voz(e, ahora)) {
    case 'cerrada':
      return `La página de ${e.corto} no deja entrar a programas como este.`
    case 'sinleer':
      return e.lectura
        ? `La página de ${e.corto} no se pudo leer. ${e.lectura.detalle ?? ''}`.trim()
        : `La página de ${e.corto} todavía no se ha leído.`
    case 'callada':
      if (e.ultimo_aviso)
        return `Lo último que ${e.corto} publicó en su página es del ${conAnio(e.ultimo_aviso, ahora)}. Desde entonces no se sabe.`
      return e.modo === 'cnel'
        ? `La página de ${e.corto} dice que no hay trabajos programados, pero todavía no le hemos visto publicar ninguno.`
        : `En la página de ${e.corto} no hay ningún corte que se pueda leer. Eso no quiere decir que no los haya.`
    default:
      return `${e.corto} avisa en su página; la leímos ${hace(Date.parse(e.lectura?.ultima_buena ?? ''), ahora)}.`
  }
}

/** Empresas cuya página se pudo leer en el último día, avisen o no. */
export const leidas = (empresas: Empresa[], ahora: number): Empresa[] =>
  empresas.filter((e) => ['habla', 'callada'].includes(voz(e, ahora)))

/** Cuándo se leyó y qué páginas fallaron. "vieja" pide que se note. */
export function lecturaDe(
  empresas: Empresa[],
  generado: number,
  ahora: number,
): { texto: string; vieja: boolean } {
  const cuando = hace(generado, ahora)
  if (ahora - generado > 9 * 3_600_000)
    return { texto: `La última lectura es de ${cuando}. Puede faltar algún aviso.`, vieja: true }
  if (leidas(empresas, ahora).length === 0)
    return { texto: `Ninguna página oficial se pudo leer ${cuando}. Llama a tu empresa.`, vieja: true }
  const fallaron = empresas.filter((e) => e.lectura && !e.lectura.bien).map((e) => e.corto)
  if (fallaron.length === 0) return { texto: `Páginas oficiales leídas ${cuando}.`, vieja: false }
  return {
    texto: `Páginas oficiales leídas ${cuando}. ${fallaron.length > 3 ? `${fallaron.length} no abrieron; están en la lista de abajo` : `No abrió la de ${frases(fallaron)}`}.`,
    vieja: false,
  }
}

/** La respuesta a "¿me van a cortar la luz?", en una frase. */
export function titular(c: Canton, v: Vista, dia: string, ahora: number): Titular {
  const h = desfase(c.dpa)
  const hoy = diaDe(ahora, h)
  const enCurso = v.suyos.find((a) => Date.parse(a.inicio) <= ahora)
  if (enCurso && dia === hoy)
    return {
      titulo: `En ${c.nombre} hay un corte ahora, hasta las ${hora(Date.parse(enCurso.fin), h)}`,
      bajada:
        'Es el horario que anunció la empresa. No es en todo el cantón: mira qué calles y barrios nombra.',
    }

  const delDia = v.suyos.filter((a) => diaDe(Date.parse(a.inicio), h) === dia)
  if (delDia.length > 0)
    return {
      titulo: `En ${c.nombre} cortan la luz ${cuando(dia, hoy)}, ${horarios(delDia, h)}`,
      bajada: 'No es en todo el cantón. Mira abajo si tu calle o tu barrio está en el aviso.',
    }

  const proximo = v.suyos[0]
  if (proximo)
    return {
      titulo: `En ${c.nombre} no hay nada anunciado para ${cuando(dia, hoy)}`,
      bajada: `El próximo corte es ${cuando(diaDe(Date.parse(proximo.inicio), h), hoy)}, ${horarios([proximo], h)}.`,
    }

  if (v.estado === 'posible')
    return {
      titulo: `En ${c.nombre} puede haber un corte`,
      bajada: v.posibles[0]
        ? 'Tu empresa anunció un corte y no escribió en qué cantón. Abajo está lo que dice.'
        : 'Tu empresa avisó de un corte, pero puso la hora dentro de una imagen. Abajo está el enlace.',
    }

  if (v.estado === 'sin')
    return {
      titulo: `En ${c.nombre} nadie ha anunciado cortes`,
      bajada: v.empresas.map((e) => razon(e, ahora)).join(' ') + telefono(v.empresas[0]),
    }

  // Basta la primera, que es la que más parte del cantón atiende; abajo están todas.
  const calladas = v.empresas.filter((e) => voz(e, ahora) !== 'habla')
  return {
    titulo: `En ${c.nombre} no se sabe`,
    bajada:
      calladas.length > 0
        ? razon(calladas[0] as Empresa, ahora) + telefono(calladas.find((e) => e.telefono))
        : 'No encontramos qué empresa eléctrica le da el servicio.',
  }
}
