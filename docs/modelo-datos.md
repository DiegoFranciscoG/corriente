# Modelo de datos

Derivado de [`investigacion.md`](investigacion.md). Hay tres lugares donde viven los datos:

- **PostgreSQL 18 + PostGIS:** se arma en cada corrida para ubicar sectores y comparar con lo anterior.
- **Rama `datos`:** lo que hay que recordar entre corridas, una tabla por archivo, en JSON por líneas.
- **GitHub Pages:** los archivos que lee la web y que cualquiera puede bajar.

Las horas se guardan en UTC (`timestamptz`) y se muestran en la hora del cantón: UTC-5 en el continente,
UTC-6 en Galápagos.

## Diagrama

```mermaid
erDiagram
    distribuidora ||--o{ fuente : publica
    distribuidora ||--o{ area_servicio : atiende
    distribuidora ||--o{ lectura : "se visita"
    fuente ||--o{ documento : produce
    documento ||--o{ aviso : contiene
    aviso ||--o{ publicacion : "aparece en"
    aviso ||--o{ aviso_sector : afecta
    division ||--o{ division : contiene
    division ||--o{ area_servicio : "es atendida"
    division ||--o{ lugar : contiene
    division ||--o{ aviso_sector : ubica
    lugar ||--o{ aviso_sector : ubica
```

## Quién avisa

### `distribuidora`
| Campo | Tipo | Nota |
|---|---|---|
| codigo | text PK | `EEASA`, `EMELNORTE`, `CNEL-SUC`, … |
| nombre, corto | text | Nombre oficial y el que se usa en la web |
| telefono, pagina | text | Para preguntar y para abrir el original |
| zona | text | `America/Guayaquil` o `Pacific/Galapagos` |
| modo | text | `texto`, `hora` (sectores en imagen), `titulo` (hora en imagen), `cnel` o `cerrada` (no deja entrar) |
| nota | text | Lo que conviene saber de su página, con fecha |

### `area_servicio`
Provincias o cantones que atiende cada empresa. `buscar = false` significa que llega solo a una parte: se
menciona en la web, pero no se usa para ubicar un sector que no dice el cantón.

### `fuente` y `lectura`
`fuente` es cada página que se visita. `lectura` guarda cada intento, salga bien o mal: cuándo, si se pudo
leer y por qué no. De ahí sale «se leyó hace 23 minutos» y «no abrió».

## Qué anuncia

### `documento`
Cada página o PDF leído, con su dirección, su huella SHA-256 y la fecha en que la empresa lo publicó. Si
solo trae una imagen, queda el título, el día (`para_el`) y qué no se pudo leer (`dudas`).

### `aviso`
Un corte: empresa, `inicio`, `fin`, texto de los sectores sin modificar y motivo.

| Regla | Para qué |
|---|---|
| `CHECK (fin > inicio)` | Si la hora final es menor, el corte cruza la medianoche y se suma un día |
| `CHECK (fin - inicio <= 72 horas)` | Un corte más largo es un error de lectura |
| `huella` única | Empresa, horario y sectores normalizados: el mismo aviso publicado dos veces cuenta una |
| GiST sobre `tstzrange(inicio, fin)` | Buscar qué cortes hay en un momento dado |

### `publicacion`
En qué direcciones está cada aviso y cuándo se vio por última vez. Un aviso está **retirado** cuando deja de
aparecer en todas las direcciones donde estuvo y todavía no llegaba su fecha.

### `aviso_sector`
Cada lugar del aviso por separado, en su orden, con su cantón, su parroquia o su barrio si se encontró.
`es_via` marca las calles, que no se buscan en el mapa: la calle Cuenca de Ambato no es Cuenca.

## Dónde es

### `division`
Provincias (2 dígitos), cantones (4) y parroquias (6) con el código DPA del INEC. Los cantones llevan su
forma en `geom`.

### `lugar`
Barrios y comunidades con el cantón en el que caen (`ST_Covers`). Está vacía en la web publicada: se puede
llenar a mano con `cargar-lugares --archivo`, a partir de una descarga propia de OpenStreetMap (ODbL).

### Cómo se ubica un sector
1. Se busca solo donde puede estar: el cantón que dice el aviso; si no lo dice, la provincia del documento;
   si no, el área de la empresa.
2. Se compara contra parroquias, cantones y barrios con `pg_trgm`, sin tildes ni mayúsculas. «Ayora» calza
   con la parroquia San José de Ayora.
3. Por debajo de 0,75 de similitud, o si el nombre calza en dos cantones, queda sin ubicar. El aviso se
   muestra igual, y la web dice que no se sabe el cantón.

## Archivos publicados

| Archivo | Contenido |
|---|---|
| `datos/avisos.json` | Lo que usa la web: cortes vigentes y recientes, avisos sin hora y empresas |
| `datos/avisos.csv` | Todos los cortes leídos, para una hoja de cálculo |
| `datos/avisos.geojson` | Los cortes que vienen, con la forma de sus cantones |
| `datos/cantones.json` | Los 222 cantones con sus empresas y parroquias |
| `datos/mapa.json` | El mapa ya dibujado, simplificado para pantalla |
| `datos/cantones/{dpa}.json` | Los cortes de un cantón, para usarlos desde otro programa |
| `datos/calendarios/{dpa}.ics` | El calendario de un cantón |

Cada evento del calendario tiene un identificador fijo: si el corte cambia o se retira, el teléfono
actualiza el mismo evento en vez de crear otro.
