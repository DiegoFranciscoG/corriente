-- Ubicación de sectores: de texto libre a parroquia o lugar, sin inventar nada.
-- Umbral mínimo de similitud: 0,6. Por debajo, el sector queda solo como texto.

CREATE OR REPLACE FUNCTION limpiar_sector(t text) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT AS $$
  SELECT btrim(regexp_replace(
    normalizar(t),
    '^(sector|sectores|barrio|barrios|comunidad|comunidades|cdla\.?|ciudadela|urb\.?|urbanizacion|lotizacion|recinto|parroquia|via|av\.?|avenida)\s+',
    ''
  ))
$$;

-- Parroquias candidatas dentro de una provincia (o de todo el país si no se conoce).
CREATE OR REPLACE FUNCTION buscar_parroquia(sector text, provincia_dpa varchar DEFAULT NULL)
RETURNS TABLE (dpa varchar, nombre text, similitud real)
LANGUAGE sql STABLE AS $$
  SELECT d.dpa, d.nombre, similarity(d.nombre_norm, limpiar_sector(sector))
  FROM division d
  WHERE d.nivel = 'parroquia'
    AND (provincia_dpa IS NULL OR left(d.dpa, 2) = provincia_dpa)
    AND d.nombre_norm % limpiar_sector(sector)
  ORDER BY 3 DESC, d.dpa
  LIMIT 3
$$;

-- Lugares (barrios, comunidades) candidatos dentro de una provincia.
CREATE OR REPLACE FUNCTION buscar_lugar(sector text, provincia_dpa varchar DEFAULT NULL)
RETURNS TABLE (id bigint, nombre text, parroquia_dpa varchar, similitud real)
LANGUAGE sql STABLE AS $$
  SELECT l.id, l.nombre, l.parroquia_dpa, similarity(l.nombre_norm, limpiar_sector(sector))
  FROM lugar l
  WHERE (provincia_dpa IS NULL OR left(l.parroquia_dpa, 2) = provincia_dpa)
    AND l.nombre_norm % limpiar_sector(sector)
  ORDER BY 4 DESC, l.id
  LIMIT 3
$$;

-- Ubica todos los sectores de un aviso. Devuelve cuántos quedaron ubicados.
CREATE OR REPLACE FUNCTION ubicar_aviso(p_aviso bigint) RETURNS integer
LANGUAGE plpgsql AS $$
DECLARE
  v_provincia varchar(6);
  v_ubicados  integer := 0;
  r           record;
  v_lugar     record;
  v_parroquia record;
BEGIN
  SELECT d.dpa INTO v_provincia
  FROM aviso a
  JOIN division d ON d.nivel = 'provincia' AND d.nombre_norm = normalizar(a.provincia_texto)
  WHERE a.id = p_aviso;

  FOR r IN SELECT sector_texto FROM aviso_sector WHERE aviso_id = p_aviso LOOP
    SELECT * INTO v_lugar FROM buscar_lugar(r.sector_texto, v_provincia) LIMIT 1;
    SELECT * INTO v_parroquia FROM buscar_parroquia(r.sector_texto, v_provincia) LIMIT 1;

    IF v_lugar.id IS NOT NULL AND v_lugar.similitud >= 0.6
       AND (v_parroquia.dpa IS NULL OR v_lugar.similitud >= v_parroquia.similitud) THEN
      UPDATE aviso_sector
         SET lugar_id = v_lugar.id, parroquia_dpa = v_lugar.parroquia_dpa,
             similitud = round(v_lugar.similitud::numeric, 2)
       WHERE aviso_id = p_aviso AND sector_texto = r.sector_texto;
      v_ubicados := v_ubicados + 1;
    ELSIF v_parroquia.dpa IS NOT NULL AND v_parroquia.similitud >= 0.6 THEN
      UPDATE aviso_sector
         SET lugar_id = NULL, parroquia_dpa = v_parroquia.dpa,
             similitud = round(v_parroquia.similitud::numeric, 2)
       WHERE aviso_id = p_aviso AND sector_texto = r.sector_texto;
      v_ubicados := v_ubicados + 1;
    END IF;
  END LOOP;
  RETURN v_ubicados;
END
$$;

-- Avisos vigentes en un instante, con sus parroquias.
CREATE OR REPLACE VIEW aviso_vigente AS
SELECT a.*, s.sector_texto, s.parroquia_dpa, s.lugar_id, s.similitud
FROM aviso a
JOIN aviso_sector s ON s.aviso_id = a.id
WHERE tstzrange(a.inicio, a.fin) @> now();
