# Plan de corriente

Que cualquier persona del Ecuador sepa, en unos segundos, si la empresa eléctrica anunció un corte en su
calle. Y que sepa cuándo esa respuesta no se puede dar.

## El recorrido

1. Alguien oye que «van a cortar la luz» y abre la página en el teléfono.
2. Escribe su calle, su parroquia o su cantón, o usa su ubicación.
3. Ve el día, la hora y cuánto dura. El edificio se apaga en esas horas.
4. Decide: carga el teléfono, no abre la refrigeradora, abre la tienda más tarde.
5. Lo manda al grupo del barrio y se suscribe al calendario de su cantón para no volver a preguntar.

## Estructura del repositorio

```
corriente/
├─ recolector/        Go: cmd/recolector e internal/{sitios,ficha,pagina,pdf,plantilla,red,almacen,publicar,ics,…}
├─ db/migraciones/    esquema PostGIS y funciones para ubicar sectores
├─ datos/territorio/  cantones, parroquias, empresas y áreas de servicio
├─ web/               React + Vite; e2e/ con Playwright
├─ arte/              el edificio de la portada, en Blender
├─ herramientas/      programas para preparar datos
├─ docs/              investigación, modelo de datos, plan y capturas
└─ .github/workflows/ ci.yml (pruebas) y recolectar.yml (cada tres horas)
```

## Diseño

- **La idea:** un edificio de bloque a medio pintar, con varillas en la terraza, ropa tendida y tanque de
  agua. Tiene 24 ventanas, una por hora. La respuesta se ve antes de leerla.
- **Colores:** cielo de las seis de la tarde (`#14243c` a `#cf8f7b`), pared turquesa pintada con cal
  (`#a9d5c6`), concreto (`#d3cfc6`), zócalo (`#521812`) y la luz de un foco (`#ffb950`). El ámbar significa
  siempre «prendido».
- **Letras:** Truculenta para títulos y horas, Chivo para leer. Las dos son de Omnibus-Type, una fundición
  argentina.
- **Movimiento:** uno solo, las ventanas que se apagan. Se quita si la persona pidió menos movimiento.

## Hecho

- Lector de la plantilla PDF del Ministerio y de los cronogramas de Centrosur.
- Lectura de 21 páginas de 18 empresas y del Ministerio cada tres horas, con historia de cada intento.
- Ubicación de sectores, avisos repetidos y avisos retirados.
- Web, mapa, 222 calendarios y datos abiertos.

## Después

- **Reportes de vecinos** («me quedé sin luz», «ya volvió») y **alertas al teléfono.** Necesitan un servidor
  que reciba datos de la gente, con verificación contra abusos y sin guardar quién reporta.
- **Puntualidad de cada empresa** cuando haya meses de historia: con cuánta anticipación avisa y cuántas
  veces cambia lo que anunció.
