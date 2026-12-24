package almacen

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5"
)

// La base vive solo mientras dura la corrida en GitHub Actions. Lo aprendido se
// guarda como texto, una fila por línea, en la rama `datos`: así git lleva la
// historia y cada cambio se puede leer en un diff.
var tablas = []struct{ nombre, consulta string }{
	{"fuente", `SELECT * FROM fuente ORDER BY id`},
	{"documento", `SELECT id, fuente_id, empresa, url, sha256, obtenido_en, visto_en, bytes, estado, titulo, publicado_en, para_el, dudas, canton_dpa
	                   FROM documento ORDER BY id`},
	{"aviso", `SELECT * FROM aviso ORDER BY id`},
	{"aviso_sector", `SELECT aviso_id, orden, sector_texto, es_via FROM aviso_sector ORDER BY aviso_id, orden, sector_texto`},
	{"publicacion", `SELECT * FROM publicacion ORDER BY aviso_id, url`},
	{"lectura", `SELECT * FROM lectura WHERE leido_en > $1::timestamptz - interval '30 days' ORDER BY fuente, leido_en`},
}

// Exportar escribe el estado en una carpeta.
func (a *Almacen) Exportar(ctx context.Context, carpeta string) error {
	if err := os.MkdirAll(carpeta, 0o755); err != nil {
		return err
	}
	for _, t := range tablas {
		var args []any
		if strings.Contains(t.consulta, "$1") {
			args = append(args, a.Ahora())
		}
		filas, err := a.Pool.Query(ctx, `SELECT row_to_json(x)::text FROM (`+t.consulta+`) x`, args...)
		if err != nil {
			return fmt.Errorf("%s: %w", t.nombre, err)
		}
		lineas, err := pgx.CollectRows(filas, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("%s: %w", t.nombre, err)
		}
		var b bytes.Buffer
		for _, l := range lineas {
			b.WriteString(l)
			b.WriteByte('\n')
		}
		if err := os.WriteFile(filepath.Join(carpeta, t.nombre+".jsonl"), b.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Restaurar carga el estado en una base recién migrada y con territorio. Una
// carpeta vacía es la primera corrida. Los sectores se vuelven a ubicar, por si
// la geografía mejoró desde la última vez.
func (a *Almacen) Restaurar(ctx context.Context, carpeta string) (int, error) {
	total := 0
	err := pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error {
		for _, t := range tablas {
			filas, err := leerLineas(filepath.Join(carpeta, t.nombre+".jsonl"))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			if len(filas) == 0 {
				continue
			}
			lista, err := json.Marshal(filas)
			if err != nil {
				return err
			}
			// Solo las columnas que vienen en el archivo: las que faltan toman su
			// valor por defecto.
			if _, err := tx.Exec(ctx, `SELECT restaurar($1, $2::jsonb)`, t.nombre, string(lista)); err != nil {
				return fmt.Errorf("%s: %w", t.nombre, err)
			}
			total += len(filas)
		}
		_, err := tx.Exec(ctx, `SELECT ubicar_aviso(id) FROM aviso WHERE fin > $1::timestamptz - interval '30 days'`, a.Ahora())
		return err
	})
	return total, err
}

func leerLineas(ruta string) ([]json.RawMessage, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var out []json.RawMessage
	s := bufio.NewScanner(f)
	s.Buffer(nil, 4<<20)
	for s.Scan() {
		if l := bytes.TrimSpace(s.Bytes()); len(l) > 0 {
			if !json.Valid(l) {
				return nil, fmt.Errorf("%s: línea que no es JSON", filepath.Base(ruta))
			}
			out = append(out, append(json.RawMessage(nil), l...))
		}
	}
	return out, s.Err()
}

// Vacia dice si todavía no se guardó ninguna lectura.
func (a *Almacen) Vacia(ctx context.Context) (bool, error) {
	var hay bool
	err := a.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM lectura) OR EXISTS (SELECT 1 FROM aviso)`).Scan(&hay)
	return !hay, err
}
