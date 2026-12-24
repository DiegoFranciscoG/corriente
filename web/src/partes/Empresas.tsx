import { voz } from '../logica/estado'
import { cuando, diaDe, hace } from '../logica/tiempo'
import type { Empresa } from '../tipos'

function anticipacion(horas: number | undefined): string {
  if (horas === undefined) return 'aún no se puede medir'
  if (horas < 36) return `unas ${Math.round(horas)} horas antes`
  return `unos ${Math.round(horas / 24)} días antes`
}

function lectura(e: Empresa, ahora: number): string {
  if (e.modo === 'cerrada') return 'no deja entrar'
  if (!e.lectura) return 'todavía no'
  if (e.lectura.bien) return hace(Date.parse(e.lectura.en), ahora)
  return `falló ${hace(Date.parse(e.lectura.en), ahora)}`
}

const ORDEN = { habla: 0, callada: 1, sinleer: 2, cerrada: 3 }

export function Empresas({ empresas, ahora }: { empresas: Empresa[]; ahora: number }) {
  const filas = empresas
    .map((e) => ({ e, v: voz(e, ahora) }))
    .sort((a, b) => ORDEN[a.v] - ORDEN[b.v] || a.e.corto.localeCompare(b.e.corto, 'es'))
  const hablan = filas.filter((f) => f.v === 'habla').length
  return (
    <section className="empresas" aria-labelledby="empresas-titulo">
      <h2 id="empresas-titulo">
        {hablan} de {filas.length} empresas avisan donde cualquiera lo puede leer
      </h2>
      <p className="empresas-bajada">
        Las demás publican una imagen, un PDF viejo, solo en redes o nada. Por eso en gran parte del mapa la
        respuesta es «no se sabe».
      </p>
      <div className="tabla">
        <table>
          <thead>
            <tr>
              <th scope="col">Empresa</th>
              <th scope="col">Su página se leyó</th>
              <th scope="col">Último aviso</th>
              <th scope="col">Suele avisar</th>
              <th scope="col">Teléfono</th>
            </tr>
          </thead>
          <tbody>
            {filas.map(({ e, v }) => (
              <tr key={e.codigo} className={v}>
                <th scope="row">
                  <a href={e.pagina}>{e.corto}</a>
                  {(e.nota || (e.lectura && !e.lectura.bien && e.lectura.detalle)) && (
                    <small>{e.lectura && !e.lectura.bien ? e.lectura.detalle : e.nota}</small>
                  )}
                </th>
                <td data-columna="Su página se leyó">{lectura(e, ahora)}</td>
                <td data-columna="Último aviso" className={e.ultimo_aviso ? '' : 'ninguno'}>
                  {e.ultimo_aviso
                    ? cuando(diaDe(Date.parse(e.ultimo_aviso), -5), diaDe(ahora, -5))
                    : 'ninguno que se pueda leer'}
                </td>
                <td data-columna="Suele avisar">{v === 'habla' ? anticipacion(e.anticipacion_horas) : ''}</td>
                <td data-columna="Teléfono">
                  {e.telefono && <a href={`tel:${e.telefono.replace(/\s/g, '')}`}>{e.telefono}</a>}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  )
}
