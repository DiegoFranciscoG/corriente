// La forma de los archivos que publica el recolector (recolector/internal/publicar).

export interface Sector {
  nombre: string
  via?: boolean
}

export interface Aviso {
  id: string
  empresa: string
  inicio: string
  fin: string
  sectores: Sector[]
  /** Los sectores solo están dentro de una imagen. */
  en_imagen?: boolean
  motivo?: string
  /** Vacío: el aviso no dice de qué cantón es. */
  cantones: string[]
  url: string
  publicado?: string
  visto: string
  retirado?: string
}

/** Aviso oficial que no dice la hora en texto. */
export interface SinHora {
  empresa: string
  titulo?: string
  canton?: string
  url: string
  publicado?: string
  para?: string
  dudas?: string[]
}

export interface Empresa {
  codigo: string
  nombre: string
  corto: string
  telefono?: string
  pagina: string
  zona: string
  modo: 'texto' | 'hora' | 'titulo' | 'cnel' | 'cerrada'
  nota?: string
  lectura?: { en: string; bien: boolean; detalle?: string; ultima_buena?: string }
  ultimo_aviso?: string
  anticipacion_horas?: number
  avisos_leidos: number
}

export interface Datos {
  generado: string
  avisos: Aviso[]
  sin_hora: SinHora[]
  empresas: Empresa[]
}

export interface Canton {
  dpa: string
  nombre: string
  provincia: string
  empresas: string[]
  tambien?: string[]
  parroquias: string[]
}

interface Marco {
  oeste: number
  norte: number
  escala: number
}

export interface Mapa {
  ancho: number
  alto: number
  cantones: { dpa: string; d: string }[]
  continente: Marco
  galapagos: Marco
}
