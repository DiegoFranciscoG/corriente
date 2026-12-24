# corriente

¿Te van a cortar la luz? corriente lee cada tres horas las páginas donde las empresas eléctricas del
Ecuador anuncian sus cortes, y contesta por cantón o por calle: qué día, a qué hora y cuánto dura. Si
tu empresa no avisa en su página, dice «no se sabe» en vez de decir que no hay cortes.

[![CI](https://github.com/DiegoFranciscoG/corriente/actions/workflows/ci.yml/badge.svg)](https://github.com/DiegoFranciscoG/corriente/actions/workflows/ci.yml)
[![Lectura](https://github.com/DiegoFranciscoG/corriente/actions/workflows/recolectar.yml/badge.svg)](https://github.com/DiegoFranciscoG/corriente/actions/workflows/recolectar.yml)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8)
![React](https://img.shields.io/badge/React-19-149ECA)
![TypeScript](https://img.shields.io/badge/TypeScript-7-3178C6)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-18-4169E1)
![PostGIS](https://img.shields.io/badge/PostGIS-3.6-5A9E3A)
![Docker](https://img.shields.io/badge/Docker-compose-2496ED)
![Licencia](https://img.shields.io/badge/licencia-MIT-blue)

**Demo en vivo:** https://diegofranciscog.github.io/corriente/ · **Datos:**
[CSV](https://diegofranciscog.github.io/corriente/datos/avisos.csv) ·
[GeoJSON](https://diegofranciscog.github.io/corriente/datos/avisos.geojson) ·
[JSON](https://diegofranciscog.github.io/corriente/datos/avisos.json)

![Página de Ambato: un edificio con una ventana por cada hora del día; las de 3:00, 4:00 y 5:00 están apagadas porque la empresa anunció un corte](docs/img/ambato.webp)

*La página con los avisos oficiales que estaban publicados el 24 de diciembre de 2026.*

## Problema que resuelve

- Cada empresa avisa a su manera: Ambato escribe todos sus cortes en una sola página, Emelnorte abre
  una entrada por corte, Cotopaxi pone los sectores dentro de una imagen y Centrosur sube PDF. No hay un
  lugar donde buscar tu calle.
- El aviso sale con poco tiempo. El de San Cristóbal, en Galápagos, se publicó el lunes 14 de diciembre de
  2026 a las 16:31 para un corte de las 2:00 de esa misma madrugada. Hay que estar mirando.
- Que una página diga «no hay trabajos programados» no siempre es cierto: el 24 de diciembre de 2026 eso
  decía la de CNEL Sucumbíos, mientras su cuenta de X anunciaba un corte en Shushufindi para el 28.

**A quién ayuda:** a la familia que tiene comida en el congelador, a la tienda de barrio, a quien usa un
aparato médico en casa. **Qué decide con la página:** si guarda la comida o no abre la refrigeradora, si
carga el teléfono antes de dormir, a qué hora abre, y a quién le avisa.

Detalle y fuentes en [docs/investigacion.md](docs/investigacion.md).

## Funcionalidades

- **Buscar por cantón, parroquia o calle.** «calle Mera» lleva al corte de Ambato que la nombra. También
  con la ubicación del teléfono, que no sale del teléfono.
- **Un edificio que se apaga.** Una ventana por cada hora del día; las horas del corte se quedan a
  oscuras. Un corte de 6:30 apaga media ventana.
- **Cuatro respuestas, no dos.** Hay corte; puede haber (el aviso no dice el cantón, o puso la hora en una
  imagen); no hay, y su empresa sí avisa; no se sabe.
- **Calendario que se actualiza solo.** Uno por cada uno de los 222 cantones, con alarma a las 20:00 de la
  noche anterior. Si la empresa retira el aviso, el evento queda cancelado.
- **Aviso para el grupo del barrio.** Un mensaje completo para WhatsApp, con lugares, horario y enlace
  oficial.
- **Qué hacer según lo que dura el corte.** Con los tiempos de comida refrigerada de los CDC.
- **Quién avisa y quién no.** Las 20 empresas, cuándo se leyó su página, su último aviso y con cuánta
  anticipación suelen avisar.
- **Sin conexión** enseña lo último que se guardó y dice de cuándo es.

![Mapa del Ecuador de noche: en negro los cantones con corte anunciado, en ámbar los que no tienen y cuya empresa sí avisa, y rayado donde no se sabe](docs/img/mapa.webp)

![Tres pantallas de teléfono: el corte de Ambato, el aviso con sus calles y el botón de WhatsApp, y Cuenca, donde no se sabe](docs/img/telefono.webp)

### Qué se lee

| Empresa | Dónde trabaja | Cómo avisa (visto el 24 de diciembre de 2026) |
|---|---|---|
| Eléctrica Ambato | Tungurahua, Pastaza, Napo | Texto con fecha, hora, sectores y motivo |
| Emelnorte | Imbabura, Carchi, Cayambe, Pedro Moncayo | Una página por aviso, en texto |
| Elecgalápagos | Galápagos | Una página por aviso, en texto, con la hora de las islas |
| Elepco | Cotopaxi | Fecha y hora en texto; sectores en una imagen |
| Eléctrica Azogues | Azogues | Sector en el título; hora en una imagen |
| Centrosur | Azuay, Cañar, Morona Santiago | PDF por día; el último es del 8 de julio de 2026 |
| Eléctrica Quito | Quito y alrededores | Un PDF, del 17 de octubre de 2026 |
| CNEL EP (11 unidades) | Costa, Bolívar, Sucumbíos y Orellana | Una pestaña por unidad; las que se abrieron decían que no hay trabajos |
| Eléctrica Riobamba, Eléctrica del Sur | Chimborazo; Loja y Zamora | Su sitio no deja entrar a un programa. No se intenta rodearlo |

También se lee la página donde el Ministerio de Ambiente y Energía reúne los PDF de cada empresa.

## Arquitectura

```
GitHub Actions, cada 3 horas
  │
  ├─ rama `datos` ──► restaurar: lo leído en corridas anteriores (JSONL)
  │
  ├─ recolector (Go)
  │    sitios ──► red (robots.txt, 2 s entre peticiones, https, 20 MB)
  │      ├─ pagina: HTML a líneas de texto y enlaces
  │      ├─ ficha: fecha, hora, sectores y motivo escritos de muchas formas
  │      ├─ pdf + plantilla: tablas en PDF, celda por celda
  │      └─ privacidad: borra nombres de clientes antes de guardar
  │    almacen ──► PostgreSQL 18 + PostGIS: ubica cada sector, detecta retiros
  │    publicar ──► avisos.json, .csv, .geojson, mapa.json y 222 calendarios .ics
  │
  ├─ rama `datos` ◄── historia de cada lectura
  └─ web (React + Vite) + datos ──► GitHub Pages
```

## Stack y por qué

| Pieza | Por qué |
|---|---|
| Go 1.26 | Un solo programa, rápido de compilar en cada corrida; `context` para cortar descargas lentas. |
| pdftotext `-bbox-layout` | Da la posición de cada palabra; con eso se arman filas que el texto plano mezcla. |
| PostgreSQL 18 + PostGIS 3.6 | Similitud de nombres (`pg_trgm`), cantón de cada barrio (`ST_Covers`) y mapa simplificado sin huecos (`ST_CoverageSimplify`). |
| React 19 + TypeScript 7 + Vite 8 | La página es estática: no hay servidor que mantener ni que pagar. |
| SVG propio en vez de un mapa con teselas | 222 cantones en 167 KB, sin depender de otro servicio ni mandar la ubicación a nadie. |
| Blender | El edificio es un modelo propio, dibujado por [`arte/edificio.py`](arte/edificio.py): dos fotos iguales, con luz y sin luz. |

## Modelo de datos

Resumen; el detalle está en [docs/modelo-datos.md](docs/modelo-datos.md).

```mermaid
erDiagram
    distribuidora ||--o{ fuente : publica
    fuente ||--o{ documento : produce
    documento ||--o{ aviso : contiene
    aviso ||--o{ publicacion : "aparece en"
    distribuidora ||--o{ area_servicio : atiende
    distribuidora ||--o{ lectura : "se visita"
    aviso ||--o{ aviso_sector : afecta
    division ||--o{ division : contiene
    division ||--o{ lugar : contiene
    division ||--o{ aviso_sector : ubica
    lugar ||--o{ aviso_sector : ubica
```

Reglas en la base: `fin > inicio`, cortes de máximo 72 horas, códigos DPA validados por nivel,
huella única por aviso e índice GiST sobre `tstzrange(inicio, fin)` para "cortes vigentes ahora".

## Ejecutar en local

### Con Docker

```bash
cp .env.example .env        # cambia POSTGRES_PASSWORD
docker compose up --build
```

Abre http://localhost:8080. El recolector lee las páginas oficiales de ese momento; la primera vez tarda
un par de minutos. Para volver a leer: `docker compose run --rm recolector`.

### Sin Docker

Necesitas Go 1.26, Node 22 o más, `pdftotext` (paquete `poppler-utils`) y una base con PostGIS.

```bash
go build -o recolector-local ./recolector/cmd/recolector
export CORRIENTE_DB_URL="postgres://corriente:cambiar_esta_clave@localhost:5432/corriente?sslmode=disable"
./recolector-local actualizar --estado historia/estado --salida web/public/datos
cd web && npm ci && npm run dev
```

### Comandos del recolector

```bash
fuentes                                             # páginas que se visitan
actualizar --estado carpeta --salida carpeta        # una corrida completa
actualizar --solo ambato,emelnorte --salida carpeta # solo algunas fuentes
leer --pdf aviso.pdf                                # un PDF, sin base de datos
descargar-lugares --salida lugares.json             # barrios de OpenStreetMap
```

## Variables de entorno

| Variable | Uso |
|---|---|
| `POSTGRES_PASSWORD` | Clave de la base en Docker Compose (en `.env`, nunca en el repositorio). |
| `CORRIENTE_DB_URL` | Conexión del recolector a PostgreSQL. |

## Tests y cobertura

```bash
go test -race ./...                                                    # unitarias
CORRIENTE_DB_URL=... go test -tags integracion ./...                   # con PostGIS real
cd web && npm run lint && npm test                                     # página
npm run build && cp -r pruebas/muestra dist/datos && npm run e2e       # en el navegador
```

- **Avisos reales.** Las pruebas usan el texto de los avisos publicados el 24 de diciembre de 2026
  ([`testdata/oficial`](recolector/testdata/oficial)); los nombres de clientes se quitaron.
  Los PDF de prueba copian el texto del 17 de octubre de 2026 y se arman con
  [`generar_pdf_prueba.py`](herramientas/generar_pdf_prueba.py): no son los documentos oficiales.
- **De extremo a extremo.** Páginas → PostGIS → archivos publicados → otra corrida en una base vacía que
  parte de la historia guardada, con un aviso retirado y una empresa que dejó de responder.
- **Recorrido completo en computadora y teléfono:** buscar la calle, ver el edificio apagarse, encontrar el
  aviso resaltado y mandarlo al barrio. Además: con ubicación, solo con teclado, sin conexión, sin cortes
  publicados, y accesibilidad con axe.

Cobertura: 86 % del recolector (unitarias e integración juntas) y 92 % de las líneas de la web.

## Despliegue

[`recolectar.yml`](.github/workflows/recolectar.yml) corre a los 17 minutos de cada tercera hora: lee,
guarda la historia en la rama `datos` y publica en GitHub Pages. No usa ningún servicio de pago. En un
repositorio nuevo hay que elegir **Settings → Pages → Source: GitHub Actions** una vez.

- Si una página falla, el resto sigue y la web dice cuál no abrió.
- Si fallan todas, la web se publica igual, lo dice, y la corrida queda en rojo.
- GitHub apaga las tareas programadas de un repositorio público que pasa 60 días sin actividad. Si ocurre,
  se vuelven a encender en la pestaña **Actions**.

## Seguridad aplicada

Ver [SECURITY.md](SECURITY.md). En resumen: solo `https` del mismo sitio, tiempo máximo para `pdftotext`,
consultas parametrizadas, política de contenido estricta en la web, permisos mínimos en cada trabajo de
Actions, gitleaks y Trivy en CI, contenedores sin privilegios y de solo lectura.

**Datos personales.** Algunas empresas publican nombres y números de cuenta de sus clientes. El recolector
no abre esas páginas y borra los nombres que aparecen en títulos y motivos antes de guardar.

## Decisiones técnicas

- **«No se sabe» es una respuesta.** Un cantón sale sin cortes solo si su empresa publicó algún aviso
  legible en los últimos 60 días y su página se leyó en las últimas 24 horas.
- **Nada se adivina.** Una hora dentro de una imagen, dos horarios en una celda o un sector que calza en
  dos cantones se quedan sin dato, con el enlace oficial al lado.
- **Un aviso es su horario y sus sectores, no su archivo.** Si la empresa lo publica dos veces, cuenta una;
  si lo quita de todas sus páginas antes de la fecha, aparece como retirado.
- **La historia vive en git.** Cada lectura es un cambio en la rama `datos`: se puede ver qué decía cada
  empresa y cuándo, sin una base encendida todo el día.
- **La hora es la del cantón.** Galápagos va una hora atrás del continente, y quien mira puede estar en
  Madrid o en Nueva York.
- **Se pide permiso al sitio.** `robots.txt`, dos segundos entre peticiones y nada de rodear un bloqueo.

## Roadmap

- [x] Lector de PDF, esquema PostGIS y ubicación de sectores.
- [x] Lectura cada tres horas de las páginas oficiales, datos abiertos, calendarios y web.
- [ ] Avisos que solo salen en redes sociales, si las empresas abren una vía para leerlos.
- [ ] Reportes de vecinos («me quedé sin luz», «ya volvió») y alertas al teléfono.
- [ ] Medir qué tan puntuales son los avisos con la historia acumulada.

## Fuentes de datos y licencias

- **Avisos:** páginas públicas de las empresas eléctricas y del Ministerio de Ambiente y Energía. Cada
  aviso enlaza a su original, que es el que vale.
- **Cantones y parroquias:** Clasificador Geográfico Estadístico 2026 del INEC, a través de
  [ecuador-utils](https://www.npmjs.com/package/ecuador-utils) (MIT); límites de
  [Ecuador-geoJSON](https://github.com/pabl-o-ce/Ecuador-geoJSON) (MIT), simplificados.
- **Barrios:** © colaboradores de [OpenStreetMap](https://www.openstreetmap.org/copyright), licencia ODbL.
- **Tiempos de la comida:** [CDC](https://www.cdc.gov/food-safety/foods/keep-food-safe-after-emergency.html),
  24 de noviembre de 2025.
- **Letras:** Truculenta y Chivo, de Omnibus-Type (OFL 1.1).
- **Código e ilustración:** MIT.

## Autor

**Diego Francisco Granda Zhingre** · [GitHub](https://github.com/DiegoFranciscoG) · [LinkedIn](https://www.linkedin.com/in/diego-francisco-g-61b793254/)
