-- Avisos publicados como texto en las páginas de las empresas eléctricas,
-- área que sirve cada empresa y registro de cada lectura.

ALTER TABLE distribuidora
  ADD COLUMN corto    text,
  ADD COLUMN telefono text,
  ADD COLUMN pagina   text,
  ADD COLUMN zona     text NOT NULL DEFAULT 'America/Guayaquil',
  ADD COLUMN modo     text NOT NULL DEFAULT 'texto'
    CHECK (modo IN ('texto', 'hora', 'titulo', 'cnel', 'cerrada')),
  ADD COLUMN nota     text;

ALTER TABLE fuente
  ALTER COLUMN distribuidora DROP NOT NULL,  -- la página del Ministerio reúne varias
  ADD COLUMN nombre text UNIQUE;

-- Provincias (2 dígitos) o cantones (4) donde trabaja cada empresa.
-- buscar = false: llega solo a una parte, así que no se usa para ubicar nombres
-- sueltos ni para avisos que no dicen el cantón.
CREATE TABLE area_servicio (
  distribuidora text NOT NULL REFERENCES distribuidora(codigo),
  dpa           varchar(4) NOT NULL REFERENCES division(dpa),
  buscar        boolean NOT NULL DEFAULT true,
  fuente        text NOT NULL,
  PRIMARY KEY (distribuidora, dpa)
);

ALTER TABLE lugar ADD COLUMN canton_dpa varchar(4) REFERENCES division(dpa);

-- Un documento también puede ser una página. Si solo trae imágenes, queda su
-- título para enseñar el enlace oficial.
ALTER TABLE documento
  ADD COLUMN empresa      text REFERENCES distribuidora(codigo),
  ADD COLUMN titulo       text,
  ADD COLUMN publicado_en timestamptz,
  ADD COLUMN para_el      date,
  ADD COLUMN dudas        text[] NOT NULL DEFAULT '{}',
  ADD COLUMN visto_en     timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN canton_dpa   varchar(4) REFERENCES division(dpa);
COMMENT ON COLUMN documento.para_el IS 'Día del corte cuando se conoce el día pero no la hora';
CREATE INDEX documento_url_idx ON documento (url);

ALTER TABLE aviso
  ALTER COLUMN sectores_texto DROP NOT NULL,
  ADD COLUMN canton_dpa varchar(4) REFERENCES division(dpa);

-- Dónde está publicado cada aviso. Una empresa puede subir el mismo aviso dos
-- veces: mientras siga en una de las direcciones, no se da por retirado.
CREATE TABLE publicacion (
  aviso_id     bigint NOT NULL REFERENCES aviso(id) ON DELETE CASCADE,
  url          text NOT NULL,
  fuente_id    bigint NOT NULL REFERENCES fuente(id),
  publicado_en timestamptz,
  visto_en     timestamptz NOT NULL,
  retirado_en  timestamptz,
  PRIMARY KEY (aviso_id, url)
);
CREATE INDEX publicacion_url_idx ON publicacion (url);

ALTER TABLE aviso_sector
  ADD COLUMN orden      smallint NOT NULL DEFAULT 0,
  ADD COLUMN canton_dpa varchar(4) REFERENCES division(dpa),
  ADD COLUMN es_via     boolean NOT NULL DEFAULT false;

-- Cada intento de leer una fuente, salga bien o mal.
CREATE TABLE lectura (
  fuente        text NOT NULL,
  distribuidora text REFERENCES distribuidora(codigo),
  url           text NOT NULL,
  leido_en      timestamptz NOT NULL,
  bien          boolean NOT NULL,
  detalle       text,
  avisos        integer NOT NULL DEFAULT 0,
  PRIMARY KEY (fuente, leido_en)
);

-- Busca un nombre dentro de los cantones o provincias permitidos. Devuelve una
-- fila solo si la respuesta es única: si el nombre calza en dos cantones, no
-- devuelve nada.
CREATE OR REPLACE FUNCTION ubicar_sector(p_sector text, p_prefijos text[])
RETURNS TABLE (canton varchar, parroquia varchar, lugar bigint, similitud real)
LANGUAGE sql STABLE AS $$
  WITH s AS (SELECT limpiar_sector(p_sector) AS t),
  candidatos AS (
    SELECT left(d.dpa, 4)::varchar AS canton, d.dpa AS parroquia, NULL::bigint AS lugar,
           CASE
             WHEN d.nombre_norm = s.t THEN 1.0
             WHEN length(s.t) >= 5 AND d.nombre_norm LIKE '% ' || s.t THEN 0.9             -- "Ayora"
             WHEN length(d.nombre_norm) >= 5 AND s.t LIKE '% de ' || d.nombre_norm THEN 0.85 -- "Corralón de Cojitambo"
             ELSE similarity(d.nombre_norm, s.t)
           END::real AS similitud, 1 AS orden
    FROM division d, s
    WHERE d.nivel = 'parroquia' AND EXISTS (SELECT 1 FROM unnest(p_prefijos) p WHERE d.dpa LIKE p || '%')
    UNION ALL
    SELECT d.dpa, NULL, NULL, 1.0::real, 2
    FROM division d, s
    WHERE d.nivel = 'canton' AND d.nombre_norm = s.t
      AND EXISTS (SELECT 1 FROM unnest(p_prefijos) p WHERE d.dpa LIKE p || '%')
    UNION ALL
    SELECT l.canton_dpa, l.parroquia_dpa, l.id, similarity(l.nombre_norm, s.t), 3
    FROM lugar l, s
    WHERE l.nombre_norm % s.t AND l.canton_dpa IS NOT NULL
      AND EXISTS (SELECT 1 FROM unnest(p_prefijos) p WHERE l.canton_dpa LIKE p || '%')
  ),
  mejores AS (
    SELECT * FROM candidatos c
    WHERE c.similitud >= 0.75 AND c.similitud = (SELECT max(similitud) FROM candidatos)
  )
  SELECT m.canton, m.parroquia, m.lugar, m.similitud
  FROM mejores m
  WHERE (SELECT count(DISTINCT m2.canton) FROM mejores m2) = 1
  ORDER BY m.orden, m.parroquia NULLS LAST, m.lugar
  LIMIT 1
$$;

-- Dónde buscar los sectores de un aviso: su cantón si se conoce, si no la
-- provincia que dice el documento, si no el área de la empresa.
CREATE OR REPLACE FUNCTION prefijos_aviso(p_aviso bigint) RETURNS text[]
LANGUAGE sql STABLE AS $$
  SELECT COALESCE(
    (SELECT ARRAY[a.canton_dpa::text] FROM aviso a WHERE a.id = p_aviso AND a.canton_dpa IS NOT NULL),
    (SELECT ARRAY[d.dpa::text] FROM aviso a
       JOIN division d ON d.nivel = 'provincia' AND d.nombre_norm = normalizar(a.provincia_texto)
      WHERE a.id = p_aviso),
    (SELECT array_agg(s.dpa::text) FROM aviso a
       JOIN area_servicio s ON s.distribuidora = a.distribuidora AND s.buscar
      WHERE a.id = p_aviso),
    ARRAY['']::text[]
  )
$$;

-- Ubica todos los sectores de un aviso. Devuelve cuántos quedaron ubicados.
CREATE OR REPLACE FUNCTION ubicar_aviso(p_aviso bigint) RETURNS integer
LANGUAGE plpgsql AS $$
DECLARE
  v_ubicados integer;
BEGIN
  UPDATE aviso_sector s
     SET canton_dpa = u.canton, parroquia_dpa = u.parroquia, lugar_id = u.lugar,
         similitud = round(u.similitud::numeric, 2)
    FROM (
      SELECT x.sector_texto, r.*
      FROM aviso_sector x
      CROSS JOIN LATERAL ubicar_sector(x.sector_texto, prefijos_aviso(p_aviso)) r
      WHERE x.aviso_id = p_aviso AND NOT x.es_via
    ) u
   WHERE s.aviso_id = p_aviso AND s.sector_texto = u.sector_texto;
  GET DIAGNOSTICS v_ubicados = ROW_COUNT;
  RETURN v_ubicados;
END
$$;

-- Cantones de cada aviso. Un aviso sin filas aquí es de toda el área de la empresa.
CREATE OR REPLACE VIEW aviso_canton AS
SELECT a.id AS aviso_id, a.canton_dpa AS dpa FROM aviso a WHERE a.canton_dpa IS NOT NULL
UNION
SELECT s.aviso_id, s.canton_dpa FROM aviso_sector s WHERE s.canton_dpa IS NOT NULL;

-- Documentos que anuncian un corte sin decir la hora en texto: se enseñan con su
-- enlace oficial y con el cantón, si el título lo deja saber.
CREATE OR REPLACE VIEW documento_sin_hora AS
SELECT d.id, d.empresa, d.url, d.titulo, d.publicado_en, d.para_el, d.dudas, d.visto_en, d.obtenido_en,
       COALESCE(d.canton_dpa, u.canton) AS canton_dpa
FROM documento d
LEFT JOIN LATERAL ubicar_sector(d.titulo, (
  SELECT array_agg(s.dpa::text) FROM area_servicio s WHERE s.distribuidora = d.empresa AND s.buscar
)) u ON d.canton_dpa IS NULL
WHERE NOT EXISTS (SELECT 1 FROM aviso a WHERE a.documento_id = d.id)
  AND NOT EXISTS (SELECT 1 FROM publicacion p WHERE p.url = d.url)
  AND (d.para_el IS NOT NULL OR d.publicado_en IS NOT NULL OR cardinality(d.dudas) > 0);

-- Un aviso con su publicación más reciente. Está retirado cuando ya no aparece
-- en ninguna de las direcciones donde estuvo.
CREATE OR REPLACE VIEW aviso_publicado AS
SELECT a.id, a.huella, a.distribuidora, a.inicio, a.fin, a.sectores_texto, a.tipo_trabajo, a.canton_dpa,
       u.url, p.publicado_en, p.visto_en,
       CASE WHEN p.vivas = 0 THEN p.retirado_en END AS retirado_en
FROM aviso a
JOIN LATERAL (
  SELECT min(publicado_en) AS publicado_en, max(visto_en) AS visto_en, max(retirado_en) AS retirado_en,
         count(*) FILTER (WHERE retirado_en IS NULL) AS vivas
  FROM publicacion WHERE aviso_id = a.id
) p ON true
JOIN LATERAL (
  SELECT url FROM publicacion WHERE aviso_id = a.id
  ORDER BY retirado_en IS NOT NULL, visto_en DESC, url LIMIT 1
) u ON true;

DROP FUNCTION IF EXISTS buscar_parroquia(text, varchar);
DROP FUNCTION IF EXISTS buscar_lugar(text, varchar);

-- Carga filas guardadas como JSON en una tabla, con las columnas que traiga el
-- archivo, y deja la numeración lista para seguir.
CREATE OR REPLACE FUNCTION restaurar(p_tabla regclass, p_filas jsonb) RETURNS void
LANGUAGE plpgsql AS $$
DECLARE
  v_columnas text;
  v_serie    text;
BEGIN
  SELECT string_agg(quote_ident(c.column_name), ', ' ORDER BY c.ordinal_position) INTO v_columnas
  FROM information_schema.columns c
  WHERE c.table_schema = 'public' AND c.table_name = p_tabla::text AND c.is_generated = 'NEVER'
    AND EXISTS (SELECT 1 FROM jsonb_array_elements(p_filas) f WHERE f ? c.column_name);
  EXECUTE format(
    'INSERT INTO %1$s (%2$s) OVERRIDING SYSTEM VALUE SELECT %2$s FROM jsonb_populate_recordset(NULL::%1$s, $1)',
    p_tabla, v_columnas) USING p_filas;
  IF v_columnas LIKE 'id, %' THEN
    v_serie := pg_get_serial_sequence(p_tabla::text, 'id');
    EXECUTE format('SELECT setval(%L, (SELECT max(id) FROM %s))', v_serie, p_tabla);
  END IF;
END
$$;
