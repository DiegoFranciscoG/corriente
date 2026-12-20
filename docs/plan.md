# Plan de corriente

Mapa y alertas de cortes de luz en Ecuador: avisos oficiales de las distribuidoras más reportes anónimos de la gente, en un solo lugar y con datos abiertos.

## Arquitectura

```
GitHub Actions (cada 3 h)
  └─ recolector (Go)
       ├─ lee la página del MAE y las fuentes de cada distribuidora
       ├─ descarga PDF nuevos (hash SHA-256)
       ├─ extrae filas con la plantilla ZONA / SECTORES / TIPO / HORARIO
       ├─ respaldo opcional: extracción con un modelo de lenguaje (local o por API, clave en variable de entorno)
       ├─ ubica sectores con PostGIS + pg_trgm
       └─ publica GeoJSON, JSON, ICS y Parquet en GitHub Pages

Cloudflare (plan gratis, gestionado con Terraform)
  ├─ Worker "reportes" (TypeScript) + D1: reportes ciudadanos, señal por parroquia
  ├─ Turnstile: verificación humana sin captcha molesto
  └─ Worker "alertas": Web Push y bot de Telegram

web (React + Vite, PWA)
  ├─ mapa con MapLibre GL y teselas libres
  ├─ buscador de parroquia y barrio
  ├─ botón "me quedé sin luz" / "ya volvió"
  └─ suscripción a alertas y calendario
```

## Estructura del repositorio

```
corriente/
├─ recolector/        Go 1.26: cmd/recolector, internal/{mae,pdf,plantilla,geo,publicar}
├─ db/                migraciones SQL (PostGIS, pg_trgm, unaccent) y datos semilla
├─ reportes/          Worker TypeScript + D1
├─ web/               React + Vite + MapLibre
├─ infra/             Terraform (proveedor Cloudflare)
├─ docs/              investigacion.md, modelo-datos.md, plan.md, img/
├─ docker-compose.yml PostgreSQL + PostGIS, recolector, web
└─ .github/workflows/ ci.yml, recolectar.yml
```

## Primera versión (3 semanas)

**Semana 1: datos**
- Recolector en Go: página del MAE, descarga y hash de PDF.
- Lector de la plantilla con pruebas sobre PDF reales guardados como casos de prueba.
- Esquema PostGIS y carga de parroquias de Azuay, Cañar y Morona Santiago; barrios de Cuenca desde OpenStreetMap.

**Semana 2: mapa**
- Publicación de GeoJSON, JSON por parroquia e ICS.
- Web en React con mapa, buscador y detalle del aviso con enlace al PDF oficial.

**Semana 3: la gente**
- Worker de reportes con D1 y Turnstile; señal "posible corte".
- Alertas por Web Push y Telegram.
- Terraform, capturas, README completo.

Después: resto de distribuidoras del MAE, CNEL por unidad de negocio y archivo histórico.

## Calidad y seguridad

- Pruebas: `go test` con casos reales, Vitest en web y Worker, Playwright para el flujo principal, pruebas de las migraciones con Testcontainers.
- CI: gitleaks, Trivy, golangci-lint, `terraform validate` y tflint.
- Sin secretos en el repo: `.env.example` y variables de entorno.
- Cumple el kit de seguridad del portafolio: sin firma de herramientas en commits, docs de investigación y modelo de datos, docker-compose y capturas.

## Decisiones tomadas

- Nombre: corriente.
- Región piloto: Azuay, Cañar y Morona Santiago (Centrosur), porque es donde vives y donde se puede verificar en persona.
- Licencias: código MIT; datos derivados de OpenStreetMap con ODbL y atribución.
- Todo en planes gratuitos: GitHub Pages, GitHub Actions y Cloudflare. Nada se paga.

## Pendiente de tu lado

- Crear el repo vacío `corriente` en GitHub cuando lo digas (desde aquí no se pueden crear repos).
- Opcional: guardar 2 o 3 PDF del MAE en tu PC para usarlos como casos de prueba, porque desde aquí no se puede descargar de ese sitio. Si no, se toman en el primer run de GitHub Actions.
