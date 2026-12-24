# Política de seguridad

## Reportar una vulnerabilidad
No abras un issue público. Escríbeme por GitHub (perfil DiegoFranciscoG) con los pasos para
reproducir el problema. Respondo en un máximo de 7 días.

## Modelo de amenazas
corriente lee páginas públicas y publica archivos estáticos. No tiene cuentas, formularios ni servidor que
reciba datos de la gente. Protege contra:
- **Páginas y documentos maliciosos:** solo descarga `https` del mismo sitio oficial, con límite de 20 MB;
  verifica la firma `%PDF-` antes de abrir un PDF y le da un tiempo máximo a `pdftotext`. El texto leído se
  muestra siempre como texto, nunca como HTML.
- **Abuso de los sitios oficiales:** se identifica con su agente de usuario, respeta `robots.txt`
  (RFC 9309), espera 2 s entre peticiones al mismo sitio y no rodea comprobaciones ni bloqueos.
- **Certificados incompletos:** si un sitio no manda el certificado intermedio, se baja de la dirección que
  dice el propio certificado y se usa solo si lo firma una autoridad reconocida. La verificación nunca se
  apaga.
- **Avisos falsos o mal leídos:** cada corte enlaza a su original y guarda su huella SHA-256; lo dudoso no
  se publica como corte; la base rechaza horarios imposibles.
- **Inyección SQL:** todas las consultas son parametrizadas.

## Datos personales
- Algunas empresas publican nombres y cuentas de clientes. Esas páginas no se abren, y los nombres que se
  reconocen en títulos, lugares y motivos se borran antes de guardar y otra vez en cada corrida.
- Si ves el nombre de una persona en la web o en la rama `datos`, escríbeme por GitHub, no en un issue. Se
  quita de los datos y de su historia.
- La web no usa cookies, analítica ni servicios de terceros. La ubicación se compara con el mapa dentro del
  teléfono y no se envía. El cantón elegido se recuerda solo en ese navegador.

## Prácticas aplicadas
- Sin secretos en el repositorio: `.env.example` y variables de entorno; gitleaks en cada push.
- Política de contenido (CSP) que solo permite archivos del mismo sitio.
- GitHub Actions con permisos de solo lectura; escribir en la rama `datos` y publicar en Pages se permite
  únicamente en el trabajo que lo hace. Los cambios propuestos por otros no ejecutan esos trabajos.
- Docker multi-stage, usuarios sin privilegios, sistema de archivos de solo lectura, sin capacidades y
  `no-new-privileges`. Trivy en CI y Dependabot cada semana.
- La base se expone solo en `127.0.0.1`.
