import { useEffect, useMemo, useRef, useState } from 'react'
import { useAhora, useCanton, useDatos, useMapa } from './datos'
import { estados, pendiente, vistaDe } from './logica/estado'
import { cuando, desfase, diaDe, diaLargo, hace, rango, sumarDias } from './logica/tiempo'
import { lecturaDe, leidas, razon, titular } from './logica/titular'
import { Buscador } from './partes/Buscador'
import { Corte } from './partes/Corte'
import { Dias } from './partes/Dias'
import { Edificio } from './partes/Edificio'
import { Empresas } from './partes/Empresas'
import { Mapa } from './partes/Mapa'
import { Preparar } from './partes/Preparar'
import { Seguir } from './partes/Seguir'
import type { Aviso, Canton, Datos, Empresa } from './tipos'

export function App() {
  const { datos, cantones, fallo, reintentar } = useDatos()
  const mapa = useMapa()
  const ahora = useAhora()
  const [dpa, elegirCanton] = useCanton()
  const [buscado, setBuscado] = useState<string>()

  if (!datos || !cantones)
    return (
      <div className="portada portada-vacia">
        <div className="portada-texto">
          <p className="marca">corriente</p>
          <h1>¿Te van a cortar la luz?</h1>
          {fallo ? (
            <>
              <p className="bajada" role="alert">
                No se pudieron traer los avisos. Revisa tu conexión y vuelve a intentar.
              </p>
              <button type="button" className="boton" onClick={reintentar}>
                Intentar otra vez
              </button>
            </>
          ) : (
            <p className="bajada" role="status">
              Trayendo los avisos…
            </p>
          )}
        </div>
      </div>
    )

  return (
    <Pagina
      key={dpa ?? 'pais'}
      datos={datos}
      cantones={cantones}
      mapa={mapa}
      ahora={ahora}
      canton={cantones.find((c) => c.dpa === dpa)}
      buscado={buscado}
      sinRed={fallo}
      elegir={(nuevo, aviso) => {
        setBuscado(aviso)
        elegirCanton(nuevo)
        scrollTo({ top: 0 })
      }}
    />
  )
}

interface Props {
  datos: Datos
  cantones: Canton[]
  mapa: ReturnType<typeof useMapa>
  ahora: number
  canton?: Canton
  buscado?: string
  sinRed: boolean
  elegir: (dpa: string | undefined, aviso?: string) => void
}

const tramo = (a: Aviso) => ({ inicio: Date.parse(a.inicio), fin: Date.parse(a.fin) })

function Pagina({ datos, cantones, mapa, ahora, canton, buscado, sinRed, elegir }: Props) {
  const h = desfase(canton?.dpa)
  const hoy = diaDe(ahora, h)
  const vista = useMemo(() => (canton ? vistaDe(canton, datos, ahora) : undefined), [canton, datos, ahora])
  const pais = useMemo(() => datos.avisos.filter((a) => pendiente(a, ahora)), [datos, ahora])
  const colores = useMemo(() => estados(cantones, datos, ahora), [cantones, datos, ahora])
  const porDpa = useMemo(() => new Map(cantones.map((c) => [c.dpa, c])), [cantones])
  const empresa = (codigo: string) => datos.empresas.find((e) => e.codigo === codigo)

  const cortes = vista ? vista.suyos : pais
  const dudosos = vista ? vista.posibles : []
  const diaCorte = (a: Aviso) => diaDe(Math.max(Date.parse(a.inicio), ahora), h)
  const conCorte = new Set([...cortes, ...dudosos].map(diaCorte))
  const ultimo = [...conCorte].sort().at(-1) ?? hoy
  const dias = [hoy]
  while (dias.length < 7 || ((dias.at(-1) ?? hoy) < ultimo && dias.length < 14))
    dias.push(sumarDias(dias.at(-1) ?? hoy, 1))

  const deBusqueda = cortes.find((a) => a.id === buscado)
  const inicial = deBusqueda ?? cortes[0] ?? dudosos[0]
  const [dia, setDia] = useState(() => (inicial ? diaCorte(inicial) : hoy))
  const elegido = dias.includes(dia) ? dia : hoy
  const delDia = cortes.filter((a) => diaCorte(a) === elegido)
  const titulo = useRef<HTMLHeadingElement>(null)

  useEffect(() => {
    document.title = canton
      ? `Cortes de luz en ${canton.nombre} | corriente`
      : 'corriente: cortes de luz anunciados en Ecuador'
    if (canton) titulo.current?.focus({ preventScroll: true })
  }, [canton])

  const cabeza =
    canton && vista
      ? titular(canton, vista, elegido, ahora)
      : { titulo: '¿Te van a cortar la luz?', bajada: resumen(pais, porDpa, ahora, datos.empresas) }
  const generado = Date.parse(datos.generado)
  const lectura = lecturaDe(datos.empresas, generado, ahora)
  const aCiegas = leidas(datos.empresas, ahora).length === 0
  const conAnuncio = cantones.filter((c) => colores.get(c.dpa) === 'corte')

  return (
    <>
      <header className="portada">
        <div className="portada-texto">
          <p className="marca">
            {canton ? (
              <button
                type="button"
                onClick={() => elegir(undefined)}
                aria-label="corriente, ver todo el país"
              >
                corriente
              </button>
            ) : (
              'corriente'
            )}
          </p>
          <h1 ref={titulo} tabIndex={-1} className={canton ? 'respuesta' : ''}>
            {cabeza.titulo}
          </h1>
          <p className="bajada">{cabeza.bajada}</p>
          <Buscador cantones={cantones} avisos={pais} mapa={mapa} elegir={elegir} />
          <p className={`leido${lectura.vieja || sinRed ? ' leido-viejo' : ''}`}>
            {sinRed
              ? `Sin conexión: estos son los avisos que quedaron guardados ${hace(generado, ahora)}.`
              : lectura.texto}
          </p>
        </div>
        <div
          className={`portada-casa${vista && vista.estado !== 'corte' && vista.estado !== 'sin' ? ` casa-${vista.estado}` : ''}`}
        >
          <Edificio
            dia={elegido}
            desfase={h}
            cortes={delDia.map(tramo)}
            dudosos={dudosos.filter((a) => diaCorte(a) === elegido).map(tramo)}
            ahora={elegido === hoy ? ahora : undefined}
          />
          <Dias dias={dias} elegido={elegido} hoy={hoy} conCorte={conCorte} elegir={setDia} />
        </div>
      </header>

      <main>
        {canton && vista ? (
          <div className="pared">
            <section className="avisos" aria-labelledby="avisos-titulo">
              <h2 id="avisos-titulo">
                {vista.suyos.length + vista.posibles.length + vista.sinHora.length > 0
                  ? `Lo que dicen los avisos de ${canton.nombre}`
                  : 'Dónde preguntar'}
              </h2>
              {vista.suyos.map((a) => (
                <Corte
                  key={a.id}
                  aviso={a}
                  canton={canton}
                  empresa={empresa(a.empresa)}
                  ahora={ahora}
                  buscado={buscado}
                />
              ))}
              {vista.posibles.map((a) => (
                <Corte key={a.id} aviso={a} canton={canton} empresa={empresa(a.empresa)} ahora={ahora} />
              ))}
              {vista.sinHora.length > 0 && (
                <div className="sin-hora">
                  <h3>Avisos con la hora dentro de una imagen</h3>
                  <ul>
                    {vista.sinHora.map((s) => (
                      <li key={s.url}>
                        <a href={s.url}>{s.titulo ?? 'Aviso sin título'}</a>
                        {s.publicado &&
                          `, ${empresa(s.empresa)?.corto} lo publicó ${cuando(diaDe(Date.parse(s.publicado), h), hoy)}`}
                        {s.para && `, para el ${diaLargo(s.para)}`}
                      </li>
                    ))}
                  </ul>
                </div>
              )}
              {vista.retirados.map((a) => (
                <Corte key={a.id} aviso={a} canton={canton} empresa={empresa(a.empresa)} ahora={ahora} />
              ))}
              <ul className="preguntar">
                {vista.empresas.map((e) => (
                  <li key={e.codigo}>
                    <strong>{e.nombre}.</strong> {razon(e, ahora)}{' '}
                    {e.telefono && (
                      <>
                        Teléfono <a href={`tel:${e.telefono.replace(/\s/g, '')}`}>{e.telefono}</a>.{' '}
                      </>
                    )}
                    <a href={e.pagina}>Abrir su página</a>
                  </li>
                ))}
                {canton.tambien?.map((codigo) => (
                  <li key={codigo}>A una parte del cantón también llega {empresa(codigo)?.corto}.</li>
                ))}
              </ul>
            </section>
            <div className="al-lado">
              {delDia[0] && <Preparar aviso={delDia[0]} canton={canton} />}
              <Seguir
                canton={canton}
                callada={vista.estado === 'nose' ? vista.empresas[0]?.corto : undefined}
              />
            </div>
          </div>
        ) : (
          <div className="pared">
            <section className="avisos" aria-labelledby="avisos-titulo">
              <h2 id="avisos-titulo">
                {pais.length > 0
                  ? 'Lo que viene en el país'
                  : aCiegas
                    ? 'No se sabe si hay cortes'
                    : 'Hoy no hay cortes publicados'}
              </h2>
              {pais.length === 0 && aCiegas && (
                <p>
                  Las páginas de las empresas no abrieron en la última lectura. Se vuelve a intentar cada tres
                  horas; mientras tanto, llama a tu empresa.
                </p>
              )}
              {pais.length === 0 && !aCiegas && (
                <p>
                  Ninguna de las páginas que leemos anuncia cortes desde ahora en adelante. En las empresas
                  que no avisan puede haberlos.
                </p>
              )}
              <div className="avisos-pais">
                {pais.map((a) => (
                  <Corte
                    key={a.id}
                    aviso={a}
                    canton={porDpa.get(a.cantones[0] ?? '')}
                    empresa={empresa(a.empresa)}
                    ahora={ahora}
                    elegir={elegir}
                  />
                ))}
              </div>
            </section>
          </div>
        )}

        <section className="noche" aria-labelledby="mapa-titulo">
          <div className="noche-texto">
            <h2 id="mapa-titulo">
              {conAnuncio.length === 0
                ? 'Ningún cantón con cortes anunciados'
                : conAnuncio.length === 1
                  ? 'Un cantón tiene cortes anunciados'
                  : `${conAnuncio.length} cantones tienen cortes anunciados`}
            </h2>
            <ul className="leyenda">
              <li className="corte">Corte anunciado</li>
              <li className="posible">Puede haber: el aviso no dice el cantón</li>
              <li className="sin">Sin cortes, y su empresa sí avisa</li>
              <li className="nose">No se sabe: su empresa no avisa en su página</li>
            </ul>
            <ul className="cantones-corte">
              {conAnuncio.map((c) => (
                <li key={c.dpa}>
                  <button type="button" onClick={() => elegir(c.dpa)}>
                    {c.nombre}
                  </button>
                </li>
              ))}
            </ul>
          </div>
          {mapa && (
            <Mapa mapa={mapa} cantones={cantones} estados={colores} elegido={canton?.dpa} elegir={elegir} />
          )}
        </section>

        <Empresas empresas={datos.empresas} ahora={ahora} />
      </main>

      <footer className="zocalo">
        <div>
          <h2>Los datos son de todos</h2>
          <p>
            Cada tres horas un programa lee las páginas oficiales y publica lo que encuentra:{' '}
            <a href="./datos/avisos.csv">todos los avisos en CSV</a>,{' '}
            <a href="./datos/avisos.geojson">los cortes que vienen en GeoJSON</a> y{' '}
            <a href="./datos/avisos.json">lo mismo que usa esta página en JSON</a>.
          </p>
        </div>
        <div>
          <h2>Lo que esta página no hace</h2>
          <p>
            No sabe de daños imprevistos ni predice apagones. Si un aviso se lee con dudas, no lo publica:
            enlaza el original. Tampoco guarda tu ubicación ni lo que buscas. No es una página del gobierno ni
            de ninguna empresa eléctrica.
          </p>
        </div>
        <p className="creditos">
          Hecha por <a href="https://github.com/DiegoFranciscoG">Diego Francisco Granda</a> en Cuenca.{' '}
          <a href="https://github.com/DiegoFranciscoG/corriente">Código abierto</a>. División política del
          INEC; barrios de <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>.
        </p>
      </footer>
    </>
  )
}

/** Lo que se dice en la portada antes de elegir un cantón. */
function resumen(pais: Aviso[], porDpa: Map<string, Canton>, ahora: number, empresas: Empresa[]): string {
  const primero = pais.find((a) => a.cantones.length > 0) ?? pais[0]
  if (!primero && leidas(empresas, ahora).length === 0)
    return 'Ahora mismo no se sabe: ninguna página oficial se pudo leer.'
  if (!primero)
    return 'Hoy las páginas oficiales no anuncian ningún corte. Busca tu cantón para saber si su empresa avisa.'
  const c = porDpa.get(primero.cantones[0] ?? '')
  const h = desfase(c?.dpa)
  const inicio = Date.parse(primero.inicio)
  const cual = `${c ? `${c.nombre}, ` : ''}${cuando(diaDe(inicio, h), diaDe(ahora, h))} ${rango(inicio, Date.parse(primero.fin), h)}`
  return pais.length === 1
    ? `Hay un corte anunciado: ${cual}.`
    : `Hay ${pais.length} cortes anunciados. El primero, en ${cual}.`
}
