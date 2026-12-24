// Package almacen guarda fuentes, documentos, avisos y geografía en
// PostgreSQL con PostGIS.
package almacen

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DiegoFranciscoG/corriente/db"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/aviso"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/geo"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/sectores"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/territorio"
)

// Almacen envuelve el pool de conexiones. Ahora es el reloj de toda la corrida:
// las pruebas lo fijan en el día de los avisos guardados.
type Almacen struct {
	Pool  *pgxpool.Pool
	Ahora func() time.Time
}

// Abrir conecta con la base indicada por la URL.
func Abrir(ctx context.Context, dsn string) (*Almacen, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("no hay conexión con la base: %w", err)
	}
	return &Almacen{Pool: pool, Ahora: time.Now}, nil
}

// Cerrar libera las conexiones.
func (a *Almacen) Cerrar() { a.Pool.Close() }

// Migrar aplica en orden las migraciones que falten, con un candado para que
// dos recolectores no migren a la vez.
func (a *Almacen) Migrar(ctx context.Context) ([]string, error) {
	nombres, err := fs.Glob(db.Migraciones, "migraciones/*.sql")
	if err != nil {
		return nil, err
	}
	sort.Strings(nombres)
	conn, err := a.Pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(7262017)`); err != nil {
		return nil, err
	}
	defer conn.Exec(context.Background(), `SELECT pg_advisory_unlock(7262017)`) //nolint:errcheck
	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS migracion (
		nombre text PRIMARY KEY, aplicada_en timestamptz NOT NULL DEFAULT now())`); err != nil {
		return nil, err
	}
	var aplicadas []string
	for _, n := range nombres {
		var existe bool
		if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM migracion WHERE nombre = $1)`, n).Scan(&existe); err != nil {
			return nil, err
		}
		if existe {
			continue
		}
		sql, err := fs.ReadFile(db.Migraciones, n)
		if err != nil {
			return nil, err
		}
		err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("%s: %w", n, err)
			}
			_, err := tx.Exec(ctx, `INSERT INTO migracion (nombre) VALUES ($1)`, n)
			return err
		})
		if err != nil {
			return aplicadas, err
		}
		aplicadas = append(aplicadas, n)
	}
	return aplicadas, nil
}

// Resumen cuenta lo que pasó al guardar una lectura.
type Resumen struct {
	Fuente     string `json:"fuente"`
	Bien       bool   `json:"bien"`
	Detalle    string `json:"detalle,omitempty"`
	Documentos int    `json:"documentos"`
	Cortes     int    `json:"cortes"`
	Nuevos     int    `json:"cortes_nuevos"`
	Retirados  int    `json:"cortes_retirados"`
	Sectores   int    `json:"sectores"`
	Ubicados   int    `json:"sectores_ubicados"`
	Dudas      int    `json:"dudas"`
}

// GuardarLectura guarda en una transacción el resultado de visitar una fuente:
// el intento, los documentos, sus cortes y dónde quedan.
func (a *Almacen) GuardarLectura(ctx context.Context, l aviso.Lectura) (Resumen, error) {
	r := Resumen{Fuente: l.Fuente, Bien: l.Bien, Detalle: l.Detalle, Documentos: len(l.Documentos)}
	err := pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error {
		var fuente int64
		if err := tx.QueryRow(ctx, `
			INSERT INTO fuente (distribuidora, url, tipo, nombre) VALUES (NULLIF($1, ''), $2, 'html', $3)
			ON CONFLICT (nombre) DO UPDATE SET url = EXCLUDED.url, activa = true, vista_en = now()
			RETURNING id`, l.Empresa, l.URL, l.Fuente).Scan(&fuente); err != nil {
			return err
		}
		for _, d := range l.Documentos {
			if err := guardarDocumento(ctx, tx, fuente, l.En, d, &r); err != nil {
				return fmt.Errorf("%s: %w", d.URL, err)
			}
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO lectura (fuente, distribuidora, url, leido_en, bien, detalle, avisos)
			VALUES ($1, NULLIF($2, ''), $3, $4, $5, NULLIF($6, ''), $7)
			ON CONFLICT (fuente, leido_en) DO NOTHING`, l.Fuente, l.Empresa, l.URL, l.En, l.Bien, l.Detalle, r.Cortes)
		return err
	})
	return r, err
}

func guardarDocumento(ctx context.Context, tx pgx.Tx, fuente int64, leido time.Time, d aviso.Documento, r *Resumen) error {
	estado := "leido"
	if len(d.Dudas) > 0 {
		estado = "revisar"
	}
	dudas := d.Dudas
	if dudas == nil {
		dudas = []string{}
	}
	var id int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO documento (fuente_id, empresa, url, sha256, bytes, estado, titulo, publicado_en, para_el, dudas, canton_dpa, obtenido_en, visto_en)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, $9, $10, NULLIF($11, ''), $12, $12)
		ON CONFLICT (sha256) DO UPDATE SET visto_en = EXCLUDED.visto_en, dudas = EXCLUDED.dudas, estado = EXCLUDED.estado
		RETURNING id`,
		fuente, d.Empresa, d.URL, d.SHA256, d.Bytes, estado, d.Titulo, cuando(d.Publicado), dia(d.Para), dudas, d.Canton, leido).Scan(&id); err != nil {
		return err
	}
	r.Dudas += len(d.Dudas)
	vistos := []int64{}
	for _, c := range d.Cortes {
		r.Cortes++
		avisoID, err := guardarCorte(ctx, tx, id, leido, d, c, r)
		if err != nil {
			return err
		}
		vistos = append(vistos, avisoID)
		if _, err := tx.Exec(ctx, `
			INSERT INTO publicacion (aviso_id, url, fuente_id, publicado_en, visto_en) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (aviso_id, url) DO UPDATE SET visto_en = EXCLUDED.visto_en, retirado_en = NULL`,
			avisoID, d.URL, fuente, cuando(d.Publicado), leido); err != nil {
			return err
		}
	}
	if !d.Completo || len(d.Dudas) > 0 {
		return nil // con dudas no se sabe si un corte se retiró o no se pudo leer
	}
	t, err := tx.Exec(ctx, `
		UPDATE publicacion p SET retirado_en = $2 FROM aviso a
		WHERE a.id = p.aviso_id AND p.url = $1 AND p.retirado_en IS NULL AND a.fin > $2 AND NOT (a.id = ANY($3))`,
		d.URL, leido, vistos)
	if err != nil {
		return err
	}
	r.Retirados += int(t.RowsAffected())
	return nil
}

func guardarCorte(ctx context.Context, tx pgx.Tx, documento int64, leido time.Time, d aviso.Documento, c aviso.Corte, r *Resumen) (int64, error) {
	lista := make([]string, len(c.Sectores))
	for i, s := range c.Sectores {
		lista[i] = s.Texto
	}
	if len(lista) == 0 {
		lista = []string{d.URL} // sin sectores, lo que distingue al aviso es su página
	}
	huella := Huella(d.Empresa, c.Inicio, c.Fin, append(lista, c.Canton))
	var id int64
	var nuevo bool
	if err := tx.QueryRow(ctx, `
		INSERT INTO aviso (documento_id, distribuidora, provincia_texto, sectores_texto, tipo_trabajo,
		                   inicio, fin, metodo, confianza, huella, canton_dpa, creado_en)
		VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''), $6, $7, 'plantilla', $8, $9, NULLIF($10, ''), $11)
		ON CONFLICT (huella) DO UPDATE SET tipo_trabajo = EXCLUDED.tipo_trabajo
		RETURNING id, xmax = 0`,
		documento, d.Empresa, c.Provincia, c.Texto, c.Motivo, c.Inicio, c.Fin, c.Confianza, huella, c.Canton, leido).Scan(&id, &nuevo); err != nil {
		return 0, err
	}
	if !nuevo {
		return id, nil
	}
	r.Nuevos++
	for i, s := range c.Sectores {
		if _, err := tx.Exec(ctx, `INSERT INTO aviso_sector (aviso_id, orden, sector_texto, es_via) VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING`, id, i, sectores.Legible(s.Texto), s.EsVia); err != nil {
			return 0, err
		}
	}
	r.Sectores += len(c.Sectores)
	var n int
	if err := tx.QueryRow(ctx, `SELECT ubicar_aviso($1)`, id).Scan(&n); err != nil {
		return 0, err
	}
	r.Ubicados += n
	return id, nil
}

func cuando(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func dia(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := t.Format("2006-01-02")
	return &s
}

// Conocida dice si una dirección ya se leyó y si todavía anuncia cortes futuros.
func (a *Almacen) Conocida(ctx context.Context, direccion string) (conocida, vigente bool, err error) {
	err = a.Pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM documento WHERE url = $1),
		       EXISTS (SELECT 1 FROM publicacion p JOIN aviso a ON a.id = p.aviso_id
		               WHERE p.url = $1 AND p.retirado_en IS NULL AND a.fin > $2)`, direccion, a.Ahora()).Scan(&conocida, &vigente)
	return conocida, vigente, err
}

// Vigentes devuelve las direcciones de una fuente que anuncian cortes futuros.
func (a *Almacen) Vigentes(ctx context.Context, fuente string) ([]string, error) {
	filas, err := a.Pool.Query(ctx, `
		SELECT DISTINCT p.url FROM publicacion p JOIN aviso a ON a.id = p.aviso_id JOIN fuente f ON f.id = p.fuente_id
		WHERE f.nombre = $1 AND p.retirado_en IS NULL AND a.fin > $2 ORDER BY p.url`, fuente, a.Ahora())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowTo[string])
}

// Huella identifica un aviso aunque se republique en otro PDF.
func Huella(distribuidora string, inicio, fin time.Time, lista []string) string {
	norm := make([]string, len(lista))
	for i, s := range lista {
		norm[i] = sectores.Normalizar(s)
	}
	sort.Strings(norm)
	h := sha256.Sum256([]byte(strings.Join([]string{
		distribuidora, inicio.UTC().Format(time.RFC3339), fin.UTC().Format(time.RFC3339), strings.Join(norm, "|"),
	}, "\x1f")))
	return hex.EncodeToString(h[:])
}

// CargarTerritorio guarda la división política, las empresas y el área de cada
// una. Los límites de los cantones vienen en el repositorio; los de las
// provincias se calculan uniendo sus cantones.
func (a *Almacen) CargarTerritorio(ctx context.Context, t *territorio.Territorio) error {
	return pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error {
		lote := &pgx.Batch{}
		for _, d := range t.Divisiones {
			var geom *string
			if len(d.Geometry) > 0 {
				g := string(d.Geometry)
				geom = &g
			}
			padre := ""
			if len(d.DPA) > 2 {
				padre = d.DPA[:len(d.DPA)-2]
			}
			lote.Queue(`
				INSERT INTO division (dpa, nivel, nombre, padre, geom)
				VALUES ($1, $2, $3, NULLIF($4, ''),
				        CASE WHEN $5::text IS NOT NULL
				             THEN ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_SetSRID(ST_GeomFromGeoJSON($5::text), 4326)), 3)) END)
				ON CONFLICT (dpa) DO UPDATE SET nombre = EXCLUDED.nombre, geom = COALESCE(EXCLUDED.geom, division.geom)`,
				d.DPA, d.Nivel, d.Nombre, padre, geom)
		}
		lote.Queue(`
			UPDATE division p SET geom = sub.geom
			FROM (SELECT padre, ST_Multi(ST_Union(geom)) AS geom FROM division
			      WHERE nivel = 'canton' AND geom IS NOT NULL GROUP BY padre) sub
			WHERE p.nivel = 'provincia' AND sub.padre = p.dpa`)
		for _, e := range t.Empresas {
			lote.Queue(`
				INSERT INTO distribuidora (codigo, nombre, corto, telefono, pagina, zona, modo, nota)
				VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, $7, NULLIF($8, ''))
				ON CONFLICT (codigo) DO UPDATE SET nombre = EXCLUDED.nombre, corto = EXCLUDED.corto,
				  telefono = EXCLUDED.telefono, pagina = EXCLUDED.pagina, zona = EXCLUDED.zona,
				  modo = EXCLUDED.modo, nota = EXCLUDED.nota`,
				e.Codigo, e.Nombre, e.Corto, e.Telefono, e.Pagina, e.Zona, e.Modo, e.Nota)
		}
		lote.Queue(`DELETE FROM area_servicio`)
		for _, x := range t.Areas {
			lote.Queue(`INSERT INTO area_servicio (distribuidora, dpa, buscar, fuente) VALUES ($1, $2, $3, $4)`,
				x.Codigo, x.DPA, x.Buscar, x.Fuente)
		}
		return tx.SendBatch(ctx, lote).Close()
	})
}

// CargarLugares inserta lugares de OSM y les asigna el cantón y la parroquia que
// los contienen.
func (a *Almacen) CargarLugares(ctx context.Context, lugares []geo.Lugar) (int, error) {
	n := 0
	err := pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error {
		for _, l := range lugares {
			if _, err := tx.Exec(ctx, `
				INSERT INTO lugar (nombre, tipo, geom, origen, origen_id, parroquia_dpa, canton_dpa)
				SELECT $1, $2::tipo_lugar, pt, 'osm', $5,
				       (SELECT dpa FROM division WHERE nivel = 'parroquia' AND ST_Covers(geom, pt) LIMIT 1),
				       (SELECT dpa FROM division WHERE nivel = 'canton' AND ST_Covers(geom, pt) LIMIT 1)
				FROM (SELECT ST_SetSRID(ST_MakePoint($3, $4), 4326) AS pt) p
				ON CONFLICT (origen, origen_id) DO UPDATE SET nombre = EXCLUDED.nombre, geom = EXCLUDED.geom,
				  parroquia_dpa = EXCLUDED.parroquia_dpa, canton_dpa = EXCLUDED.canton_dpa`,
				l.Nombre, l.Tipo, l.Lon, l.Lat, l.OrigenID); err != nil {
				return fmt.Errorf("lugar %s: %w", l.OrigenID, err)
			}
			n++
		}
		return nil
	})
	return n, err
}
