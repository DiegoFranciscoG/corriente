# corriente

Cortes de luz del Ecuador en un solo lugar: lee los avisos oficiales que las distribuidoras publican
en PDF, los convierte en datos con fecha, hora y sector, y ubica cada sector en su parroquia y su
barrio. Cada aviso conserva el enlace y la huella del PDF oficial del que salió.

[![CI](https://github.com/DiegoFranciscoG/corriente/actions/workflows/ci.yml/badge.svg)](https://github.com/DiegoFranciscoG/corriente/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-18-4169E1)
![PostGIS](https://img.shields.io/badge/PostGIS-3.6-5A9E3A)
![Docker](https://img.shields.io/badge/Docker-compose-2496ED)
![Licencia](https://img.shields.io/badge/licencia-MIT-blue)

**Estado:** semana 1 de 3 (recolector, lector de PDF y base PostGIS). El mapa web, los reportes
ciudadanos y las alertas llegan en las semanas 2 y 3 (ver [Roadmap](#roadmap)). **Demo en vivo:**
todavía no; se prueba con Docker (ver [Ejecutar en local](#ejecutar-en-local)).

![Salida del recolector: cada fila del PDF convertida en un aviso con provincia, zona, sectores, tipo de trabajo y horario](docs/img/cli-leer.png)

## Problema que resuelve

- La noche del 23 de noviembre de 2026 se fue la luz en Quito, Guayaquil y Cuenca, y la gente se
  enteró por X (Vistazo, 23 nov 2026).
- No hay un cronograma nacional completo de cortes residenciales: cada distribuidora publica en sus
  propios canales (El Comercio, oct 2026).
- El Ministerio de Ambiente y Energía publica los mantenimientos como **un PDF por distribuidora**
  (CNEL tiene ocho, uno por unidad de negocio), con los sectores en texto libre y sin mapa.
- Una app que mostraba horarios los quitó porque CNEL dejó de publicarlos.

Detalle y fuentes en [docs/investigacion.md](docs/investigacion.md).

## Funcionalidades

**Hechas (semana 1)**
- Descubre los PDF de cada distribuidora en la página del MAE, incluida la página intermedia de CNEL,
  y reconoce la distribuidora por el nombre del archivo o por el logo que lo precede.
- Lee la plantilla `ZONA / SECTORES / TIPO DE TRABAJO / HORARIO` aunque las celdas tengan varias
  líneas centradas en vertical, que en texto plano quedan mezcladas.
- Convierte "SÁBADO 17 DE OCTUBRE DE 2026" + "03:00 a 06:00" en un intervalo UTC; si el fin es antes
  que el inicio, el corte cruza la medianoche.
- Separa los sectores ("TUMBACO, EL CHICHE - AV. OSWALDO GUAYASAMÍN" → 3 sectores) y los ubica en
  parroquias del INEC y barrios de OpenStreetMap con similitud de trigramas. Si la similitud es menor
  a 0,6, el sector queda solo como texto: nunca se inventa una ubicación.
- No duplica avisos republicados (huella por distribuidora, horario y sectores) ni vuelve a leer un
  PDF que no cambió (SHA-256).
- Las filas dudosas (sin horario, sin fecha, dos horarios en una celda) no se publican: quedan
  pendientes de revisión con el motivo.
- Cliente HTTP respetuoso: `robots.txt` (RFC 9309), 2 s entre peticiones al mismo sitio, solo
  `https` y límite de 20 MB.

**Próximas:** mapa web, calendario ICS por parroquia, reportes anónimos "me quedé sin luz" y alertas.

## Arquitectura

```
página del MAE ──► mae.Descubrir ──► red.Cliente (robots.txt, espera, límite)
                                            │ PDF
                                            ▼
                     pdf.Extraer (pdftotext -bbox-layout) ──► bloques con posición
                                            │
                                            ▼
            plantilla.Leer: agrupa celdas por solape vertical, asigna columna por posición
                                            │ filas + pendientes
                                            ▼
     almacen (PostgreSQL 18 + PostGIS 3.6): documento → aviso → aviso_sector → ubicar_aviso()
                                            ▲
               geo: parroquias del INEC (GeoJSON) y lugares de OpenStreetMap (Overpass)
```

![PDF de prueba con la plantilla del MAE: fecha como título, provincia como separador y celdas de varias líneas](docs/img/pdf-centrosur.png)

## Stack y por qué

| Pieza | Por qué |
|---|---|
| Go 1.26 | Binario único y pequeño para GitHub Actions y Docker; concurrencia y `context` para cortar descargas lentas. |
| pdftotext `-bbox-layout` | Da la caja de cada bloque; con eso se reconstruyen filas que el texto plano mezcla. |
| PostgreSQL 18 + PostGIS 3.6 | `ST_Covers` para saber en qué parroquia cae un barrio y `ST_Union` para armar cantones y provincias. |
| pg_trgm + unaccent | Los PDF escriben "SUCÚA", "Sucua" o "sucúa"; la similitud de trigramas tolera eso sin un diccionario manual. |
| pgx | Driver nativo, consultas parametrizadas y transacciones con `BeginFunc`. |

## Modelo de datos

Resumen; el detalle está en [docs/modelo-datos.md](docs/modelo-datos.md).

```mermaid
erDiagram
    distribuidora ||--o{ fuente : publica
    fuente ||--o{ documento : produce
    documento ||--o{ aviso : contiene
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
docker compose up -d db
docker compose run --rm recolector migrar
docker compose run --rm recolector recolectar --solo CENTROSUR
```

### Sin Docker

Necesitas Go 1.26, `pdftotext` (paquete `poppler-utils`) y una base con PostGIS.

```bash
go build -o recolector ./recolector/cmd/recolector
export CORRIENTE_DB_URL="postgres://corriente:cambiar_esta_clave@localhost:5432/corriente?sslmode=disable"
./recolector migrar
```

### Comandos

```bash
recolector leer --pdf aviso.pdf                     # lee un PDF y muestra filas y pendientes (sin base)
recolector descubrir                                # lista los PDF publicados por el MAE
recolector recolectar [--solo CENTROSUR,EEQ]        # descarga, lee, guarda y ubica
recolector descargar-parroquias --provincias 01,03,14 --salida datos/parroquias.geojson
recolector cargar-parroquias --archivo datos/parroquias.geojson
recolector descargar-lugares --iso EC-A,EC-F,EC-S --salida datos/lugares.json
recolector cargar-lugares --archivo datos/lugares.json
```

## Variables de entorno

| Variable | Uso |
|---|---|
| `POSTGRES_PASSWORD` | Clave de la base en Docker Compose (en `.env`, nunca en el repositorio). |
| `CORRIENTE_DB_URL` | Conexión del recolector a PostgreSQL. |

## Tests y cobertura

```bash
go test -race -cover ./...                                   # unitarias
docker compose up -d db
CORRIENTE_DB_URL=... go test -tags integracion -cover ./...  # con PostGIS real
```

- **Plantilla:** filas simples, celdas de varias líneas centradas, fila sin horario, dos horarios en
  una celda, documento sin fecha, cruce de medianoche y fechas imposibles.
- **Red:** `robots.txt` con grupos, `Allow`/`Disallow` y `$`; robots 404 permite y 503 bloquea;
  límite de tamaño y solo `https`.
- **Integración:** migraciones idempotentes, unión de geometrías, barrio dentro de su parroquia,
  ubicación de sectores, avisos republicados y la restricción `fin > inicio`.
- **De extremo a extremo:** página índice → PDF → pdftotext → plantilla → PostGIS, con un enlace roto
  que no detiene el resto y una segunda corrida que no vuelve a procesar el mismo PDF.

Cobertura actual: plantilla 90 %, red 88 %, mae 91 %, geo 90 %, almacen 81 %, sectores 94 %, pdf 96 %.

Los PDF de `recolector/testdata` se generan con `herramientas/generar_pdf_prueba.py` y copian el texto
publicado para el 17 de octubre de 2026; no son los documentos oficiales.

## Despliegue

Semana 2: GitHub Actions corre el recolector cada 3 horas y publica los datos en GitHub Pages.
Semana 3: reportes y alertas en Cloudflare (plan gratuito) con Terraform. Nada de esto tiene costo.

## Seguridad aplicada

Ver [SECURITY.md](SECURITY.md). En resumen: solo `https` del mismo sitio, firma `%PDF-` antes de
abrir, tiempo máximo para `pdftotext`, consultas parametrizadas, gitleaks y Trivy en CI, contenedor
sin privilegios y base expuesta solo en `127.0.0.1`.

## Decisiones técnicas

- **Bloques con posición en vez de texto plano.** Las celdas centradas dejan la zona y la hora en la
  línea del medio; una lectura línea por línea pegaría la última línea de una fila con la siguiente. Agrupar
  por solape vertical lo resuelve sin heurísticas frágiles.
- **Pendientes en vez de adivinar.** Una fila con dos horarios o sin fecha no se publica; mostrar un
  corte equivocado es peor que no mostrarlo.
- **Huella del aviso, no del archivo.** El MAE republica los mismos cortes en PDF nuevos; la huella
  por distribuidora, horario y sectores evita duplicados.
- **Umbral 0,6 de similitud.** Por debajo, los nombres cortos coinciden por accidente
  ("San Juan" en varias provincias); por eso la búsqueda se acota a la provincia del aviso.

## Roadmap

- [x] Semana 1: recolector, lector de PDF, esquema PostGIS y ubicación de sectores.
- [ ] Semana 2: GitHub Actions cada 3 horas, GeoJSON, JSON e ICS por parroquia, web React con mapa.
- [ ] Semana 3: reportes anónimos con Cloudflare Workers + D1 y Turnstile, alertas, Terraform.
- [ ] Después: resto de provincias, archivo histórico en Parquet, extracción asistida para PDF
      escaneados.

## Fuentes de datos y licencias

- Avisos: Ministerio de Ambiente y Energía y empresas eléctricas de distribución (información pública).
- Parroquias: capa "Parroquias del Ecuador" con datos del INEC.
- Barrios y comunidades: © colaboradores de OpenStreetMap, licencia ODbL.
- Código: MIT.

## Autor

**Diego Francisco Granda Zhingre** · [GitHub](https://github.com/DiegoFranciscoG) · [LinkedIn](https://www.linkedin.com/in/diego-francisco-g-61b793254/)
