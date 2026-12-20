// Package almacen guarda fuentes, documentos, avisos y geografía en
// PostgreSQL con PostGIS.
package almacen

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DiegoFranciscoG/corriente/db"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/geo"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/plantilla"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/sectores"
)

// Almacen envuelve el pool de conexiones.
type Almacen struct{ Pool *pgxpool.Pool }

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
	return &Almacen{Pool: pool}, nil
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

// GuardarFuente registra (o reactiva) una fuente y devuelve su id.
func (a *Almacen) GuardarFuente(ctx context.Context, distribuidora, url, tipo string) (int64, error) {
	var id int64
	err := a.Pool.QueryRow(ctx, `
		INSERT INTO fuente (distribuidora, url, tipo) VALUES ($1, $2, $3)
		ON CONFLICT (url) DO UPDATE SET activa = true, vista_en = now(), distribuidora = EXCLUDED.distribuidora
		RETURNING id`, distribuidora, url, tipo).Scan(&id)
	return id, err
}

// DocumentoConocido indica si ya se procesó un archivo con esa huella.
func (a *Almacen) DocumentoConocido(ctx context.Context, sha string) (bool, error) {
	var existe bool
	err := a.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM documento WHERE sha256 = $1)`, sha).Scan(&existe)
	return existe, err
}

// Documento es un archivo descargado y su lectura.
type Documento struct {
	FuenteID      int64
	Distribuidora string
	URL           string
	SHA256        string
	Bytes         int
	Texto         string
	Resultado     plantilla.Resultado
	ErrLectura    error
}

// Resumen cuenta lo que pasó al guardar un documento.
type Resumen struct {
	DocumentoID int64 `json:"documento_id"`
	Nuevos      int   `json:"avisos_nuevos"`
	Repetidos   int   `json:"avisos_repetidos"`
	Pendientes  int   `json:"filas_pendientes"`
	Ubicados    int   `json:"sectores_ubicados"`
	Sectores    int   `json:"sectores"`
}

// GuardarDocumento guarda el documento, sus avisos y ubica los sectores, todo
// en una transacción. Un aviso republicado (misma huella) no se duplica.
func (a *Almacen) GuardarDocumento(ctx context.Context, d Documento) (Resumen, error) {
	var r Resumen
	estado, nota := "leido", ""
	switch {
	case d.ErrLectura != nil:
		estado, nota = "error", d.ErrLectura.Error()
	case len(d.Resultado.Pendientes) > 0:
		estado = "revisar"
		nota = fmt.Sprintf("%d filas necesitan revisión", len(d.Resultado.Pendientes))
	}
	err := pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO documento (fuente_id, url, sha256, bytes, texto, estado, nota)
			VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')) RETURNING id`,
			d.FuenteID, d.URL, d.SHA256, d.Bytes, d.Texto, estado, nota).Scan(&r.DocumentoID); err != nil {
			return err
		}
		r.Pendientes = len(d.Resultado.Pendientes)
		for _, f := range d.Resultado.Filas {
			lista := f.ListaSectores()
			var id int64
			err := tx.QueryRow(ctx, `
				INSERT INTO aviso (documento_id, distribuidora, provincia_texto, zona_texto, sectores_texto,
				                   tipo_trabajo, inicio, fin, metodo, confianza, huella)
				VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), $5, NULLIF($6, ''), $7, $8, 'plantilla', $9, $10)
				ON CONFLICT (huella) DO NOTHING RETURNING id`,
				r.DocumentoID, d.Distribuidora, f.Provincia, f.Zona, f.Sectores, f.Tipo,
				f.Inicio, f.Fin, f.Confianza, Huella(d.Distribuidora, f.Inicio, f.Fin, lista)).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				r.Repetidos++
				continue
			}
			if err != nil {
				return err
			}
			r.Nuevos++
			for _, s := range lista {
				if _, err := tx.Exec(ctx, `INSERT INTO aviso_sector (aviso_id, sector_texto) VALUES ($1, $2)
					ON CONFLICT DO NOTHING`, id, s); err != nil {
					return err
				}
			}
			r.Sectores += len(lista)
			var n int
			if err := tx.QueryRow(ctx, `SELECT ubicar_aviso($1)`, id).Scan(&n); err != nil {
				return err
			}
			r.Ubicados += n
		}
		return nil
	})
	return r, err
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

// CargarDivisiones inserta o actualiza provincias, cantones y parroquias, y
// calcula la geometría de cantones y provincias uniendo sus parroquias.
func (a *Almacen) CargarDivisiones(ctx context.Context, divisiones []geo.Division) (int, error) {
	n := 0
	err := pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error {
		for _, d := range divisiones {
			var geom *string
			if len(d.Geometry) > 0 {
				g := string(d.Geometry)
				geom = &g
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO division (dpa, nivel, nombre, padre, geom)
				VALUES ($1, $2, $3, NULLIF($4, ''),
				        CASE WHEN $5::text IS NULL THEN NULL
				             ELSE ST_Multi(ST_MakeValid(ST_SetSRID(ST_GeomFromGeoJSON($5::text), 4326))) END)
				ON CONFLICT (dpa) DO UPDATE SET nombre = EXCLUDED.nombre, geom = COALESCE(EXCLUDED.geom, division.geom)`,
				d.DPA, d.Nivel, d.Nombre, d.Padre, geom); err != nil {
				return fmt.Errorf("división %s: %w", d.DPA, err)
			}
			n++
		}
		for _, nivel := range []string{"canton", "provincia"} {
			if _, err := tx.Exec(ctx, `
				UPDATE division p SET geom = sub.geom
				FROM (SELECT padre, ST_Multi(ST_Union(geom)) AS geom FROM division
				      WHERE geom IS NOT NULL GROUP BY padre) sub
				WHERE p.nivel = $1 AND sub.padre = p.dpa`, nivel); err != nil {
				return err
			}
		}
		return nil
	})
	return n, err
}

// CargarLugares inserta lugares de OSM y les asigna la parroquia que los contiene.
func (a *Almacen) CargarLugares(ctx context.Context, lugares []geo.Lugar) (int, error) {
	n := 0
	err := pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error {
		for _, l := range lugares {
			if _, err := tx.Exec(ctx, `
				INSERT INTO lugar (nombre, tipo, geom, origen, origen_id, parroquia_dpa)
				SELECT $1, $2::tipo_lugar, pt, 'osm', $5,
				       (SELECT dpa FROM division WHERE nivel = 'parroquia' AND ST_Covers(geom, pt) LIMIT 1)
				FROM (SELECT ST_SetSRID(ST_MakePoint($3, $4), 4326) AS pt) p
				ON CONFLICT (origen, origen_id) DO UPDATE SET nombre = EXCLUDED.nombre, geom = EXCLUDED.geom,
				  parroquia_dpa = EXCLUDED.parroquia_dpa`,
				l.Nombre, l.Tipo, l.Lon, l.Lat, l.OrigenID); err != nil {
				return fmt.Errorf("lugar %s: %w", l.OrigenID, err)
			}
			n++
		}
		return nil
	})
	return n, err
}
