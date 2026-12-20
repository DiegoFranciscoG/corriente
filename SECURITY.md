# Política de seguridad

## Reportar una vulnerabilidad
No abras un issue público. Escríbeme por GitHub (perfil DiegoFranciscoG) con los pasos para
reproducir el problema. Respondo en un máximo de 7 días.

## Modelo de amenazas
corriente lee documentos públicos y, desde la semana 3, recibirá reportes anónimos. Protege contra:
- **Documentos maliciosos:** solo descarga `https` del mismo sitio oficial, con límite de 20 MB, y
  verifica la firma `%PDF-` antes de abrirlo con `pdftotext` (con tiempo máximo de 60 s).
- **Abuso de los sitios oficiales:** se identifica con su agente de usuario, respeta `robots.txt`
  (RFC 9309) y espera 2 s entre peticiones al mismo sitio.
- **Avisos falsos o mal leídos:** cada aviso guarda el hash SHA-256 del PDF del que salió; las filas
  dudosas quedan pendientes de revisión y nunca se publican; la base rechaza horarios imposibles.
- **Inyección SQL:** todas las consultas son parametrizadas.

## Prácticas aplicadas
- Sin secretos en el repositorio: `.env.example` y variables de entorno; gitleaks en cada push.
- Docker multi-stage, usuario sin privilegios (uid 10001); en Compose, sistema de archivos de solo
  lectura, sin capacidades y `no-new-privileges`. Trivy en CI.
- Base expuesta solo en `127.0.0.1`.
- Privacidad de los reportes (semana 3): sin nombre, teléfono, cédula ni ubicación exacta; solo
  parroquia, estado y hora. Ver `docs/modelo-datos.md`.
