# Investigación: cortes de luz en Ecuador

Fecha de la investigación: 19, 20 y 24 de diciembre de 2026. Cada dato lleva su fuente y fecha.

## 1. El problema

- **Cortes programados en 2026.** El Gobierno anunció cortes de hasta 4 horas en 54 cantones de 15 provincias los fines de semana del 30-31 de mayo y 6-7 de junio de 2026 (Vistazo, 28 may 2026).
- **Cortes a la industria.** En octubre de 2026 se ordenó desconectar a clientes de media y alta tensión por la baja hidrología y restricciones de combustible; CNEL Milagro avisó por escrito a una empresa y Centrosur a sus clientes (Primicias, 14 oct 2026).
- **Mantenimientos.** El sábado 17 de octubre de 2026 hubo trabajos de 03:00 a 06:00 en 15 provincias; el Ministerio publicó horarios solo para 12 (Vistazo, 16 oct 2026).
- **Apagones sin aviso.** La noche del 23 de noviembre de 2026 se fue la luz en Quito, Guayaquil y Cuenca (Totoracocha, El Cebollar, Nulti, Paccha, Racar). La gente se enteró y reportó por X; las distribuidoras no dieron un parte oficial en la nota (Vistazo, 23 nov 2026).
- **Sin cronograma nacional.** No hay un cronograma nacional completo de cortes residenciales; cada distribuidora publica en sus propios canales (El Comercio, oct 2026).
- **Apps que dejaron de funcionar.** La app Luz Ecuador quitó su sección de horarios porque CNEL dejó de publicarlos (App Store, versión 1.3.2).

## 2. Cómo avisa cada empresa

Revisado página por página el 24 de diciembre de 2026.

| Empresa | Página | Qué trae | Último aviso visto |
|---|---|---|---|
| Eléctrica Ambato (EEASA) | eeasa.com.ec/trabajos-programados | Todos los avisos en una página, en texto: fecha, horario, sector y motivo | Cortes para el 26, 27 y 31 de diciembre |
| Emelnorte | emelnorte.com/trabajos-programados | Una entrada por aviso: fechas, hora y sectores en texto. Algunas entradas son solo imágenes | Corte del 21 de diciembre |
| Elecgalápagos | elecgalapagos.com.ec, una categoría por isla | Una entrada por aviso, en texto (`07H30 a 14H00`), a veces con dos horarios el mismo día | Publicado el 15 de diciembre |
| Elepco (Cotopaxi) | elepcosa.com.ec/suspensiones | Calendario con fecha y hora en texto; los sectores van en una imagen | Corte del 19 de diciembre |
| Eléctrica Azogues | eea.gob.ec/noticias | Sector y fecha en el título; hora en una imagen | Publicado el 23 de diciembre |
| Centrosur | centrosur.gob.ec/suspensiones-programadas | Un PDF por día, incrustado en la página | 8 de julio de 2026 |
| Eléctrica Quito | eeq.com.ec | Un PDF con la plantilla del Ministerio | 17 de octubre de 2026 |
| CNEL EP | cnelep.gob.ec/trabajos-programados | Una pestaña por cada una de sus 11 unidades | Las que se abrieron decían «no contamos con Trabajos Programados» |
| Eléctrica Riobamba | eersa.com.ec | Pide comprobar que el visitante es una persona | No se puede leer |
| Eléctrica del Sur (Loja) | eerssa.gob.ec | Rechaza la lectura (error 403) | No se puede leer |
| Ministerio de Ambiente y Energía | ambienteyenergia.gob.ec/mantenimientoseedprogramados | Un PDF por empresa | 17 de octubre de 2026 |

### Lo que se aprendió

- **La página y las redes no dicen lo mismo.** El 24 de diciembre la pestaña de CNEL Sucumbíos decía que no
  había trabajos y su cuenta de X anunciaba un corte en Shushufindi para el 28, de 03:00 a 06:00. Por eso
  una empresa que nunca ha publicado un aviso legible no cuenta como «sin cortes», sino como «no se sabe».
- **A veces se avisa con horas.** El aviso de San Cristóbal salió el 14 de diciembre a las 16:31 para un
  corte de las 2:00 de esa madrugada.
- **El mismo aviso sale dos veces.** Emelnorte publicó el corte del 21 de diciembre en Ayora el día 18 y lo
  repitió el 21. Se cuenta una vez, con la primera fecha.
- **Galápagos tiene otra hora** (UTC-6). Un aviso de Santa Cruz leído con la hora del continente estaría
  corrido una hora.
- **Hay datos personales en avisos públicos.** Algunas empresas escriben el nombre del cliente al que le
  cambian el transformador, y una publica tablas con nombres y números de cuenta. No se guardan.
- **Los sectores son texto libre.** Hay que separar las calles de los barrios, porque la calle Cuenca de
  Ambato no es la ciudad de Cuenca.

### La plantilla del Ministerio

Los PDF comparten 4 columnas: `ZONA DE MANTENIMIENTO`, `SECTORES`, `TIPO DE TRABAJO`, `HORARIO`. La fecha
va como título (`SÁBADO 17 DE OCTUBRE DE 2026`) y la provincia como separador. El texto se puede extraer,
pero el orden de lectura no respeta las filas; por eso se usa la posición de cada bloque en la hoja.

## 3. Qué falta y qué hace corriente

| Falta hoy | corriente |
|---|---|
| Avisos repartidos en 20 empresas y sus redes | Un solo lugar, con enlace al aviso oficial |
| Sectores en texto libre, sin buscador | Se busca por calle, barrio, parroquia o cantón |
| Hay que acordarse de volver a mirar | Un calendario por cantón que se actualiza solo |
| «No hay avisos» se confunde con «no hay cortes» | Se dice cuándo no se sabe, y por qué |
| Sin datos históricos | Historia abierta de cada lectura, en la rama `datos` |

## 4. Fuentes de datos geográficos

- **Cantones y parroquias:** Clasificador Geográfico Estadístico 2026 del INEC (24 provincias, 222 cantones,
  1.257 parroquias), a través del paquete `ecuador-utils` 2.0.0 (MIT).
- **Límites de los cantones:** repositorio `Ecuador-geoJSON` (MIT), simplificados sin abrir huecos entre
  vecinos. La capa es anterior a 2013: La Concordia se movió a Santo Domingo.
- **Barrios y comunidades:** no se cargan. OpenStreetMap los tiene (ODbL), pero su servidor de consultas pide
  en `robots.txt` que los programas no lo lean, y aquí se respeta. Por eso un aviso que solo nombra un barrio
  puede quedar sin cantón, y la web lo dice.
- **Área de cada empresa:** Banco Central del Ecuador, Apunte de Economía 31, cuadro 2 (datos del CONELEC);
  para Emelnorte, la lista de sus agencias. Es por provincia: en las que comparten dos empresas, se
  muestran las dos.

## 5. Qué hacer mientras dura el corte

Los tiempos son de los CDC de Estados Unidos (24 de noviembre de 2025): una refrigeradora cerrada conserva
el frío 4 horas; un congelador lleno, 48; a medio llenar, 24. No se encontró una guía ecuatoriana con esos
números.

## 6. Infraestructura gratuita

GitHub Actions hace la lectura cada tres horas y GitHub Pages sirve la web y los datos. La base PostGIS vive
solo durante la corrida; lo que hay que recordar se guarda como texto en la rama `datos`.

## 7. Riesgos

1. **Una empresa cambia su página.** Si ya no se reconoce el aviso, la lectura cuenta como fallida y la web
   lo dice; nunca se toma como «sin cortes».
2. **Un aviso mal leído.** Lo dudoso no se publica como corte: se enseña el enlace oficial. Cada corte
   enlaza a su original.
3. **Un sitio que no quiere programas.** Se respeta `robots.txt` y no se rodea ninguna comprobación.
4. **La tarea programada se atrasa o se apaga.** La web dice cuándo fue la última lectura y avisa si tiene
   más de 9 horas.
5. **Alguien confía en «no hay corte».** Por eso solo se dice donde la empresa de verdad avisa, y se
   recuerda que un daño imprevisto no se anuncia.

## Fuentes

- Vistazo, 23 nov 2026: https://www.vistazo.com/actualidad/2026-11-23-cortes-de-luz-imprevistos-reportados-varias-ciudades-ecuador-especial-quito-FA11334265
- Vistazo, 16 oct 2026: https://www.vistazo.com/actualidad/2026-10-16-mantenimientos-electricos-15-provincias-ecuador-conozca-sectores-horarios-AF11278901
- Vistazo, 28 may 2026: https://www.vistazo.com/actualidad/nacional/2026-05-28-gobierno-anuncia-cortes-energia-programados-dos-fines-semana-mantenimiento-FA11006276
- Primicias, 14 oct 2026: https://www.primicias.ec/economia/empresas-cortes-luz-siete-dias-electricidad-ecuador-134934/
- El Comercio, oct 2026: https://www.elcomercio.com/actualidad/ecuador/empresas-electricas-no-dan-detalles-sobre-cronogramas-de-cortes-de-luz/
- MAE, mantenimientos programados: https://www.ambienteyenergia.gob.ec/mantenimientoseedprogramados/
- Eléctrica Ambato, trabajos programados: https://www.eeasa.com.ec/trabajos-programados/
- Emelnorte, trabajos programados: https://www.emelnorte.com/trabajos-programados/
- Elecgalápagos, mantenimientos programados: https://www.elecgalapagos.com.ec/category/mantenimiento-programado-santa-cruz/
- Elepco, suspensiones: https://elepcosa.com.ec/suspensiones/
- Eléctrica Azogues, noticias: https://www.eea.gob.ec/noticias/
- Centrosur, suspensiones programadas: https://www.centrosur.gob.ec/suspensiones-programadas/
- CNEL EP, trabajos programados: https://www.cnelep.gob.ec/trabajos-programados/
- CNEL EP en X, corte en Shushufindi: https://x.com/CNEL_EP/status/2131482617924997202
- CDC, comida después de una emergencia: https://www.cdc.gov/food-safety/foods/keep-food-safe-after-emergency.html
- MAE, unidades de negocio CNEL: https://www.ambienteyenergia.gob.ec/unidades-de-negocio-cnel-ep-2/
- App Luz Ecuador: https://apps.apple.com/us/app/-/id6736867503
- El Mercurio, 27 oct 2023: https://elmercurio.com.ec/?p=1053321
- Primicias, abr 2024: https://primicias.ec/noticias/economia/horarios-cortes-luz-apagones-consultas-ecuador
- Clasificador del INEC en ecuador-utils: https://www.npmjs.com/package/ecuador-utils
- Límites de cantones: https://github.com/pabl-o-ce/Ecuador-geoJSON
