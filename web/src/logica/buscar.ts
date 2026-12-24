import type { Aviso, Canton } from '../tipos'

export interface Hallazgo {
  clave: string
  dpa: string
  texto: string
  detalle: string
  /** Si el lugar está escrito en un aviso vigente. */
  aviso?: string
}

export const llano = (s: string): string =>
  s
    .normalize('NFD')
    .replace(/\p{M}/gu, '')
    .toLowerCase()
    .replace(/[^a-z0-9ñ]+/g, ' ')
    .trim()

// "calle Mera" y "Mera" son la misma búsqueda, pero quien escribe "calle" no busca
// el cantón Mera.
const GENERICO =
  /^(?:(calles?|av|avda|avenidas?|pasaje|via|barrios?|sector(?:es)?|cdla|ciudadela|urb|urbanizacion)|canton|parroquia) (?=.)/

interface Entrada extends Hallazgo {
  llano: string
  /** El nombre y el cantón juntos, para "mera ambato". */
  todo: string
  peso: number
}

/** Cantones, parroquias y los lugares que nombran los avisos vigentes. */
export function indice(cantones: Canton[], avisos: Aviso[]): Entrada[] {
  const porDpa = new Map(cantones.map((c) => [c.dpa, c]))
  const out: Entrada[] = []
  for (const a of avisos) {
    for (const dpa of a.cantones) {
      const c = porDpa.get(dpa)
      if (!c) continue
      for (const s of a.sectores) {
        out.push({
          clave: `${a.id}/${s.nombre}`,
          dpa,
          texto: s.nombre,
          detalle: `lo nombra un aviso de ${c.nombre}`,
          aviso: a.id,
          llano: llano(s.nombre).replace(GENERICO, ''),
          todo: llano(`${s.nombre} ${c.nombre}`),
          peso: 1,
        })
      }
    }
  }
  for (const c of cantones) {
    out.push({
      clave: c.dpa,
      dpa: c.dpa,
      texto: c.nombre,
      detalle: `cantón de ${c.provincia}`,
      llano: llano(c.nombre),
      todo: llano(`${c.nombre} ${c.provincia}`),
      peso: 0,
    })
    for (const p of c.parroquias) {
      if (llano(p) === llano(c.nombre)) continue
      out.push({
        clave: `${c.dpa}/${p}`,
        dpa: c.dpa,
        texto: p,
        detalle: `parroquia de ${c.nombre}, ${c.provincia}`,
        llano: llano(p),
        todo: llano(`${p} ${c.nombre} ${c.provincia}`),
        peso: 2,
      })
    }
  }
  return out
}

/** Primero lo que es igual, después lo que empieza así y al final lo que contiene las palabras. */
export function buscar(entradas: Entrada[], consulta: string, maximo = 7): Hallazgo[] {
  const escrito = llano(consulta)
  const deCalle = GENERICO.exec(escrito)?.[1] !== undefined
  const q = escrito.replace(GENERICO, '')
  if (q.length < 2) return []
  const puntos = (e: Entrada): number => {
    if (e.llano === q) return 0
    if (e.llano.startsWith(q)) return 1
    if (e.llano.includes(` ${q}`)) return 2
    if (q.split(' ').every((p) => ` ${e.todo}`.includes(` ${p}`))) return 3
    return -1
  }
  return entradas
    .map((e) => ({ e, p: puntos(e) }))
    .filter((x) => x.p >= 0)
    .sort(
      (a, b) =>
        (deCalle ? Number(!a.e.aviso) - Number(!b.e.aviso) : 0) ||
        a.p - b.p ||
        a.e.peso - b.e.peso ||
        a.e.texto.length - b.e.texto.length,
    )
    .slice(0, maximo)
    .map(({ e }) => ({ clave: e.clave, dpa: e.dpa, texto: e.texto, detalle: e.detalle, aviso: e.aviso }))
}
