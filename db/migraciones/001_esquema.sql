-- Esquema base de corriente: fuentes, documentos, avisos y geografía.
-- Todas las horas en UTC (timestamptz); la web las muestra en America/Guayaquil.

CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS unaccent;
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- unaccent() no es IMMUTABLE; esta envoltura sí lo es para poder indexarla.
CREATE OR REPLACE FUNCTION normalizar(t text) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT AS $$
  SELECT regexp_replace(lower(public.unaccent('public.unaccent'::regdictionary, t)), '\s+', ' ', 'g')
$$;

CREATE TYPE tipo_fuente AS ENUM ('pagina_mae', 'pdf', 'html', 'imagen');
CREATE TYPE estado_documento AS ENUM ('nuevo', 'leido', 'revisar', 'error');
CREATE TYPE metodo_extraccion AS ENUM ('plantilla', 'modelo', 'manual');
CREATE TYPE nivel_division AS ENUM ('provincia', 'canton', 'parroquia');
CREATE TYPE tipo_lugar AS ENUM ('barrio', 'comunidad', 'sector', 'via');
CREATE TYPE origen_lugar AS ENUM ('osm', 'inec', 'manual');

CREATE TABLE distribuidora (
  codigo text PRIMARY KEY,
  nombre text NOT NULL,
  sitio  text
);

CREATE TABLE fuente (
  id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  distribuidora text NOT NULL REFERENCES distribuidora(codigo),
  url           text NOT NULL UNIQUE,
  tipo          tipo_fuente NOT NULL,
  activa        boolean NOT NULL DEFAULT true,
  vista_en      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE documento (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  fuente_id   bigint NOT NULL REFERENCES fuente(id),
  url         text NOT NULL,
  sha256      char(64) NOT NULL UNIQUE CHECK (sha256 ~ '^[0-9a-f]{64}$'),
  obtenido_en timestamptz NOT NULL DEFAULT now(),
  bytes       integer NOT NULL CHECK (bytes > 0),
  texto       text,
  estado      estado_documento NOT NULL DEFAULT 'nuevo',
  nota        text
);

CREATE TABLE division (
  dpa         varchar(6) PRIMARY KEY CHECK (dpa ~ '^[0-9]{2}([0-9]{2}([0-9]{2})?)?$'),
  nivel       nivel_division NOT NULL,
  nombre      text NOT NULL,
  nombre_norm text GENERATED ALWAYS AS (normalizar(nombre)) STORED,
  padre       varchar(6) REFERENCES division(dpa),
  geom        geometry(MultiPolygon, 4326),
  CHECK (
    (nivel = 'provincia' AND length(dpa) = 2 AND padre IS NULL) OR
    (nivel = 'canton'    AND length(dpa) = 4 AND padre = left(dpa, 2)) OR
    (nivel = 'parroquia' AND length(dpa) = 6 AND padre = left(dpa, 4))
  )
);
CREATE INDEX division_geom_idx ON division USING gist (geom);
CREATE INDEX division_nombre_trgm_idx ON division USING gin (nombre_norm gin_trgm_ops);

CREATE TABLE lugar (
  id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  nombre        text NOT NULL,
  nombre_norm   text GENERATED ALWAYS AS (normalizar(nombre)) STORED,
  tipo          tipo_lugar NOT NULL,
  parroquia_dpa varchar(6) REFERENCES division(dpa),
  geom          geometry(Point, 4326) NOT NULL,
  origen        origen_lugar NOT NULL,
  origen_id     text,
  UNIQUE (origen, origen_id)
);
CREATE INDEX lugar_geom_idx ON lugar USING gist (geom);
CREATE INDEX lugar_nombre_trgm_idx ON lugar USING gin (nombre_norm gin_trgm_ops);

CREATE TABLE aviso (
  id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  documento_id    bigint NOT NULL REFERENCES documento(id),
  distribuidora   text NOT NULL REFERENCES distribuidora(codigo),
  provincia_texto text,
  zona_texto      text,
  sectores_texto  text NOT NULL,
  tipo_trabajo    text,
  inicio          timestamptz NOT NULL,
  fin             timestamptz NOT NULL,
  metodo          metodo_extraccion NOT NULL,
  confianza       numeric(3,2) NOT NULL CHECK (confianza BETWEEN 0 AND 1),
  huella          char(64) NOT NULL UNIQUE,
  creado_en       timestamptz NOT NULL DEFAULT now(),
  CHECK (fin > inicio),
  CHECK (fin - inicio <= interval '72 hours')
);
CREATE INDEX aviso_periodo_idx ON aviso USING gist (tstzrange(inicio, fin));
CREATE INDEX aviso_distribuidora_inicio_idx ON aviso (distribuidora, inicio);

CREATE TABLE aviso_sector (
  aviso_id      bigint NOT NULL REFERENCES aviso(id) ON DELETE CASCADE,
  sector_texto  text NOT NULL,
  parroquia_dpa varchar(6) REFERENCES division(dpa),
  lugar_id      bigint REFERENCES lugar(id),
  similitud     numeric(3,2) CHECK (similitud BETWEEN 0 AND 1),
  PRIMARY KEY (aviso_id, sector_texto)
);
CREATE INDEX aviso_sector_parroquia_idx ON aviso_sector (parroquia_dpa);

INSERT INTO distribuidora (codigo, nombre, sitio) VALUES
  ('CENTROSUR', 'Empresa Eléctrica Regional Centro Sur', 'https://www.centrosur.gob.ec'),
  ('EEQ',       'Empresa Eléctrica Quito', 'https://www.eeq.com.ec'),
  ('ELEPCO',    'Empresa Eléctrica Provincial Cotopaxi', NULL),
  ('EEASA',     'Empresa Eléctrica Ambato Regional Centro Norte', NULL),
  ('EERSSA',    'Empresa Eléctrica Regional del Sur', NULL),
  ('CELEC',     'Corporación Eléctrica del Ecuador', NULL),
  ('CNEL',      'CNEL EP (sin unidad identificada)', NULL),
  ('CNEL-GLR',  'CNEL EP Guayas-Los Ríos', NULL),
  ('CNEL-GYE',  'CNEL EP Guayaquil', NULL),
  ('CNEL-ORO',  'CNEL EP El Oro', NULL),
  ('CNEL-LRS',  'CNEL EP Los Ríos', NULL),
  ('CNEL-ESM',  'CNEL EP Esmeraldas', NULL),
  ('CNEL-MIL',  'CNEL EP Milagro', NULL),
  ('CNEL-MAN',  'CNEL EP Manabí', NULL),
  ('CNEL-SUC',  'CNEL EP Sucumbíos', NULL),
  ('DESCONOCIDA', 'Distribuidora no identificada', NULL);
