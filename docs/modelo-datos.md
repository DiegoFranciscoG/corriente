# Modelo de datos

Derivado de `docs/investigacion.md`. Dos almacenes:

- **PostgreSQL 18 + PostGIS** (Docker): avisos oficiales, geografía y publicación. Lo usa el recolector en GitHub Actions y en local.
- **Cloudflare D1** (SQLite): reportes ciudadanos y suscripciones, porque reciben escrituras públicas y deben correr gratis en el borde.

Todas las horas se guardan en UTC (`timestamptz`) y se muestran en `America/Guayaquil`.

## Diagrama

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

## PostgreSQL + PostGIS

### `distribuidora`
| Campo | Tipo | Nota |
|---|---|---|
| codigo | text PK | `CENTROSUR`, `EEQ`, `CNEL-GYE`, `CNEL-MNB`, `EERSSA`, `EEASA`, `ELEPCO`, … |
| nombre | text | Nombre oficial |
| sitio | text | Web oficial |

### `fuente`
Dónde se busca cada aviso.
| Campo | Tipo | Nota |
|---|---|---|
| id | bigint PK | |
| distribuidora | text FK | |
| url | text unique | Página o PDF |
| tipo | enum(`pagina_mae`, `pdf`, `html`, `imagen`) | |
| activa | boolean | Se apaga si deja de existir |

### `documento`
Cada archivo descargado, para poder probar de dónde salió cada aviso.
| Campo | Tipo | Nota |
|---|---|---|
| id | bigint PK | |
| fuente_id | bigint FK | |
| url | text | URL exacta descargada |
| sha256 | char(64) unique | Si el hash no cambia, no se vuelve a procesar |
| obtenido_en | timestamptz | |
| bytes | integer | |
| texto | text | Texto extraído (`pdftotext -layout`) |
| estado | enum(`nuevo`, `leido`, `revisar`, `error`) | `revisar` si no se pudo asignar alguna fila con confianza |

### `aviso`
Un corte anunciado: una fila de la plantilla `ZONA / SECTORES / TIPO DE TRABAJO / HORARIO`.
| Campo | Tipo | Nota |
|---|---|---|
| id | bigint PK | |
| documento_id | bigint FK | |
| distribuidora | text FK | |
| provincia_texto | text | Tal como viene en el PDF |
| zona_texto | text | |
| sectores_texto | text | Texto completo, sin modificar |
| tipo_trabajo | text | |
| inicio | timestamptz | `03:00` + fecha del título |
| fin | timestamptz | Si `fin <= inicio`, cruza la medianoche y se suma un día |
| metodo | enum(`plantilla`, `modelo`, `manual`) | Cómo se extrajo la fila |
| confianza | numeric(3,2) | 0 a 1 |
| huella | char(64) unique | Hash de distribuidora + inicio + fin + sectores normalizados; evita duplicados al republicar |
| creado_en | timestamptz | |

Regla: `CHECK (fin > inicio)`; índice `(inicio, fin)` y GiST sobre `tstzrange(inicio, fin)` para buscar "cortes activos ahora".

### `aviso_sector`
Cada sector de `sectores_texto` separado y ubicado.
| Campo | Tipo | Nota |
|---|---|---|
| aviso_id | bigint FK | |
| sector_texto | text | `SAN JUAN` |
| parroquia_dpa | char(6) FK nullable | Código DPA de la parroquia |
| lugar_id | bigint FK nullable | Barrio o comunidad, si se encontró |
| similitud | numeric(3,2) | Puntaje de `pg_trgm` |
| PK | (aviso_id, sector_texto) | |

Si `similitud < 0,6`, el sector queda sin ubicar y se muestra solo como texto. Nunca se inventa una ubicación.

### `division`
Provincias, cantones y parroquias (INEC).
| Campo | Tipo | Nota |
|---|---|---|
| dpa | varchar(6) PK | 2 dígitos provincia, 4 cantón, 6 parroquia |
| nivel | enum(`provincia`, `canton`, `parroquia`) | |
| nombre | text | |
| nombre_norm | text | Minúsculas, sin tildes; índice `gin_trgm_ops` |
| padre | varchar(6) FK | |
| geom | geometry(MultiPolygon, 4326) | Índice GiST |

### `lugar`
Barrios, comunidades y sectores con nombre.
| Campo | Tipo | Nota |
|---|---|---|
| id | bigint PK | |
| nombre | text | |
| nombre_norm | text | Índice `gin_trgm_ops` |
| tipo | enum(`barrio`, `comunidad`, `sector`, `via`) | |
| parroquia_dpa | varchar(6) FK | Asignada con `ST_Within` |
| geom | geometry(Point, 4326) | |
| origen | enum(`osm`, `inec`, `manual`) | |
| origen_id | text | Id de OSM para atribución |

### Búsqueda de sectores
1. Se acota por la provincia o zona del aviso (`division` del cantón).
2. Se busca `lugar.nombre_norm % sector_norm` dentro de ese cantón, ordenado por `similarity`.
3. Si no hay lugar, se busca entre las parroquias del cantón.

## Cloudflare D1 (SQLite)

### `reporte`
| Campo | Tipo | Nota |
|---|---|---|
| id | TEXT PK | ULID |
| parroquia_dpa | TEXT | Única ubicación que se guarda |
| estado | TEXT CHECK IN (`sin_luz`, `volvio`) | |
| creado_en | INTEGER | Epoch UTC |
| expira_en | INTEGER | `creado_en + 6 h`; se borra al vencer |
| dispositivo | TEXT | HMAC-SHA256(IP + agente, sal del día); la sal se descarta a medianoche |

Índice `(parroquia_dpa, creado_en)`. Límite: 1 reporte por dispositivo y parroquia cada 15 minutos.

### Señal (consulta, no tabla)
"Posible corte en {parroquia}" cuando hay **3 o más dispositivos distintos** con `sin_luz` en los últimos 30 minutos y menos `volvio` que `sin_luz`. Se muestra separado de los avisos oficiales.

### `suscripcion`
| Campo | Tipo | Nota |
|---|---|---|
| id | TEXT PK | ULID |
| canal | TEXT CHECK IN (`webpush`, `telegram`) | |
| destino | TEXT | Endpoint de Web Push o chat de Telegram, cifrado con AES-GCM (clave en variable de entorno) |
| parroquia_dpa | TEXT | |
| creado_en | INTEGER | |

Darse de baja borra la fila. No se guarda nombre ni teléfono.

## Archivos publicados (GitHub Pages)

| Archivo | Contenido |
|---|---|
| `avisos.geojson` | Avisos de los próximos 7 días con geometría de sus sectores |
| `parroquias/{dpa}.json` | Avisos por parroquia |
| `parroquias/{dpa}.ics` | Calendario para suscribirse desde el teléfono |
| `historico/{aaaa-mm}.parquet` | Archivo abierto de avisos |
| `fuentes.json` | Cada documento con su URL oficial, hash y hora de lectura |
