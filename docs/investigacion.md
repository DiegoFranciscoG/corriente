# Investigación: cortes de luz en Ecuador

Fecha de la investigación: 19 y 20 de diciembre de 2026. Cada dato lleva su fuente y fecha.

## 1. El problema

- **Cortes programados en 2026.** El Gobierno anunció cortes de hasta 4 horas en 54 cantones de 15 provincias los fines de semana del 30-31 de mayo y 6-7 de junio de 2026 (Vistazo, 28 may 2026).
- **Cortes a la industria.** En octubre de 2026 se ordenó desconectar a clientes de media y alta tensión por la baja hidrología y restricciones de combustible; CNEL Milagro avisó por escrito a una empresa y Centrosur a sus clientes (Primicias, 14 oct 2026).
- **Mantenimientos.** El sábado 17 de octubre de 2026 hubo trabajos de 03:00 a 06:00 en 15 provincias; el Ministerio publicó horarios solo para 12 (Vistazo, 16 oct 2026).
- **Apagones sin aviso.** La noche del 23 de noviembre de 2026 se fue la luz en Quito, Guayaquil y Cuenca (Totoracocha, El Cebollar, Nulti, Paccha, Racar). La gente se enteró y reportó por X; las distribuidoras no dieron un parte oficial en la nota (Vistazo, 23 nov 2026).
- **Sin cronograma nacional.** No hay un cronograma nacional completo de cortes residenciales; cada distribuidora publica en sus propios canales (El Comercio, oct 2026).
- **Apps que dejaron de funcionar.** La app Luz Ecuador quitó su sección de horarios porque CNEL dejó de publicarlos (App Store, versión 1.3.2).

## 2. Cómo se publica hoy la información

### Ministerio de Ambiente y Energía (MAE)

Página `ambienteyenergia.gob.ec/mantenimientoseedprogramados/` (revisada el 20 dic 2026):

- Un bloque por distribuidora (CNEL, EEQ, ELEPCO, EEASA, Centrosur, EERSSA, CELEC), cada uno con un enlace a un **PDF**.
- CNEL tiene una página aparte con **8 PDF**, uno por unidad de negocio (Guayas-Los Ríos, Guayaquil, El Oro, Los Ríos, Esmeraldas, Milagro, Manabí, Sucumbíos).
- Los PDF comparten una plantilla con 4 columnas: `ZONA DE MANTENIMIENTO`, `SECTORES`, `TIPO DE TRABAJO`, `HORARIO`. La fecha va como título (`SÁBADO 17 DE OCTUBRE DE 2026`) y la provincia como separador.
- El texto **sí se puede extraer** (no son imágenes escaneadas), pero el orden de lectura no respeta las filas: en el PDF de Centrosur, horas y sectores quedan mezclados y algunas filas no se pueden asignar con certeza.

Ejemplos (texto tal como aparece):

| Zona | Sectores | Tipo de trabajo | Horario |
|---|---|---|---|
| SANGOLQUÍ | VÍA AMAGUAÑA, SAN JUAN, SAN LUIS | MANTENIMIENTO PERIÓDICO | 03:00 a 06:00 |
| TUMBACO | TUMBACO, EL CHICHE - AV. OSWALDO GUAYASAMÍN | MANTENIMIENTO EMERGENTE | 03:00 a 06:00 |
| (Morona Santiago) | La Delicia, Nuevo Triunfo, Plan Grande, … Sucúa, Huambi, Logroño | MANTENIMIENTO DE ESTRUCTURAS DE SOPORTE | 03:00 a 06:00 |

### Centrosur (Azuay, Cañar, Morona Santiago)

- Sitio web con sección de interrupciones programadas; en la crisis de 2023-2024 publicaba el cronograma en **PDF** y tenía búsqueda por sector, búsqueda personalizada y polígonos para industrias (El Mercurio, 27 oct 2023; Primicias, abr 2024).
- También informa por Instagram, X y Facebook (@centrosurec), WhatsApp y la línea 136 (El Mercurio, 2023). Estos canales pueden haber cambiado.

### CNEL EP

- Consulta web por cuenta contrato, código único o cédula, con verificación humana; colapsó por demanda en abril de 2024 (Primicias, abr 2024).

## 3. Qué falta y qué hace corriente

| Falta hoy | corriente |
|---|---|
| Avisos repartidos en ~15 PDF y redes | Un solo lugar, con enlace al PDF oficial de cada aviso |
| Sectores en texto libre, sin mapa | Cada sector ubicado en su parroquia (INEC) y, si se puede, en su barrio (OpenStreetMap) |
| Sin alertas | Calendario ICS y alertas por parroquia (notificación web y Telegram) |
| Apagones sin aviso solo se saben por X | Reportes anónimos "me quedé sin luz / volvió" agregados por parroquia |
| Sin datos históricos | Archivo abierto de avisos con huella (hash) del documento original |

## 4. Fuentes de datos geográficos

- **Parroquias (INEC):** capa "Parroquias del Ecuador" con códigos DPA de provincia, cantón y parroquia y polígonos; datos editados el 4 feb 2025. Nota: no trae las parroquias urbanas de las ciudades grandes, y los shapefile nacionales de DPA oficiales llegan hasta 2012. Hay que completar Cuenca, Quito y Guayaquil con otra fuente.
- **Barrios y comunidades:** OpenStreetMap (licencia ODbL, exige atribución y compartir igual los datos derivados).
- **Marco geoestadístico 2026 (INEC):** revisar para las parroquias urbanas.

## 5. Infraestructura gratuita

- **Cloudflare D1, plan gratis:** 5 millones de filas leídas y 100.000 escritas por día, 5 GB (documentación de Cloudflare, consultada el 20 dic 2026). Alcanza para los reportes ciudadanos de una región.
- **GitHub Actions + GitHub Pages:** recolección programada y publicación de archivos estáticos (mismo esquema que norte).

## 6. Riesgos

1. **Cambio de formato** de los PDF o de la página del MAE. Mitigación: pruebas con documentos reales guardados, alerta cuando un PDF no se puede leer, extracción asistida por modelo como respaldo y cola de revisión manual.
2. **Avisos equivocados.** corriente nunca reemplaza al aviso oficial: cada aviso muestra el enlace al PDF y la hora en que se leyó.
3. **Reportes falsos.** Verificación humana de Cloudflare Turnstile, límite por dispositivo, señal solo con 3 o más reportes distintos en 30 minutos, y reportes que vencen en 6 horas.
4. **Privacidad (LOPDP).** No se guarda nombre, teléfono, cédula ni ubicación exacta: solo parroquia, estado y hora. La IP se guarda como hash con sal que cambia cada día.
5. **Acceso a las fuentes.** El sitio de Centrosur bloquea lectores automáticos en algunos momentos (robots.txt no disponible el 20 dic 2026). Se respeta robots.txt y se lee con poca frecuencia.

## Fuentes

- Vistazo, 23 nov 2026: https://www.vistazo.com/actualidad/2026-11-23-cortes-de-luz-imprevistos-reportados-varias-ciudades-ecuador-especial-quito-FA11334265
- Vistazo, 16 oct 2026: https://www.vistazo.com/actualidad/2026-10-16-mantenimientos-electricos-15-provincias-ecuador-conozca-sectores-horarios-AF11278901
- Vistazo, 28 may 2026: https://www.vistazo.com/actualidad/nacional/2026-05-28-gobierno-anuncia-cortes-energia-programados-dos-fines-semana-mantenimiento-FA11006276
- Primicias, 14 oct 2026: https://www.primicias.ec/economia/empresas-cortes-luz-siete-dias-electricidad-ecuador-134934/
- El Comercio, oct 2026: https://www.elcomercio.com/actualidad/ecuador/empresas-electricas-no-dan-detalles-sobre-cronogramas-de-cortes-de-luz/
- MAE, mantenimientos programados: https://www.ambienteyenergia.gob.ec/mantenimientoseedprogramados/
- MAE, unidades de negocio CNEL: https://www.ambienteyenergia.gob.ec/unidades-de-negocio-cnel-ep-2/
- App Luz Ecuador: https://apps.apple.com/us/app/-/id6736867503
- El Mercurio, 27 oct 2023: https://elmercurio.com.ec/?p=1053321
- Primicias, abr 2024: https://primicias.ec/noticias/economia/horarios-cortes-luz-apagones-consultas-ecuador
- Capa de parroquias (INEC): https://services7.arcgis.com/iFGeGXTAJXnjq0YN/ArcGIS/rest/services/Parroquias_del_Ecuador/FeatureServer/layers
- Cloudflare D1, precios: https://developers.cloudflare.com/d1/platform/pricing/
