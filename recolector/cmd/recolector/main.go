// Comando recolector: descubre, descarga y lee los avisos de cortes de luz
// publicados por el Ministerio de Ambiente y Energía, y carga la geografía
// que se usa para ubicarlos.
//
// Uso:
//
//	recolector migrar
//	recolector leer --pdf aviso.pdf
//	recolector descubrir [--indice URL]
//	recolector recolectar [--indice URL] [--solo CENTROSUR,EEQ]
//	recolector descargar-parroquias --provincias 01,03,14 --salida parroquias.geojson
//	recolector descargar-lugares --iso EC-A,EC-F,EC-S --salida lugares.json
//	recolector cargar-parroquias --archivo parroquias.geojson
//	recolector cargar-lugares --archivo lugares.json
//
// La base se toma de la variable CORRIENTE_DB_URL.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/almacen"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/geo"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/mae"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/pdf"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/plantilla"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/red"
)

const (
	indiceMAE   = "https://www.ambienteyenergia.gob.ec/mantenimientoseedprogramados/"
	capaINEC    = "https://services7.arcgis.com/iFGeGXTAJXnjq0YN/ArcGIS/rest/services/Parroquias_del_Ecuador/FeatureServer/0/query"
	apiOverpass = "https://overpass-api.de/api/interpreter"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	ctx, cancelar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelar()
	if err := ejecutar(ctx, os.Args[1:], os.Stdout); err != nil {
		slog.Error("falló", "error", err)
		os.Exit(1)
	}
}

func ejecutar(ctx context.Context, args []string, salida io.Writer) error {
	if len(args) == 0 {
		return errors.New("falta el comando: migrar, leer, descubrir, recolectar, descargar-parroquias, descargar-lugares, cargar-parroquias o cargar-lugares")
	}
	comando, resto := args[0], args[1:]
	fs := flag.NewFlagSet(comando, flag.ContinueOnError)
	var (
		archivoPDF = fs.String("pdf", "", "PDF a leer")
		indice     = fs.String("indice", indiceMAE, "página del MAE con los mantenimientos")
		solo       = fs.String("solo", "", "códigos de distribuidora separados por coma (vacío = todas)")
		provs      = fs.String("provincias", "01,03,14", "códigos DPA de provincia (Azuay, Cañar, Morona Santiago)")
		iso        = fs.String("iso", "EC-A,EC-F,EC-S", "códigos ISO 3166-2 de provincia para OpenStreetMap")
		archivo    = fs.String("archivo", "", "archivo de entrada")
		destino    = fs.String("salida", "", "archivo de salida")
	)
	if err := fs.Parse(resto); err != nil {
		return err
	}

	switch comando {
	case "leer":
		if *archivoPDF == "" {
			return errors.New("indica --pdf")
		}
		bloques, err := pdf.Extraer(ctx, *archivoPDF)
		if err != nil {
			return err
		}
		res, err := plantilla.Leer(bloques)
		if err != nil {
			return err
		}
		return escribirJSON(salida, res)

	case "descubrir":
		enlaces, err := descubrir(ctx, red.Nuevo(), *indice)
		if err != nil {
			return err
		}
		return escribirJSON(salida, enlaces)

	case "descargar-parroquias":
		return descargarParroquias(ctx, red.Nuevo(), strings.Split(*provs, ","), *destino)

	case "descargar-lugares":
		u := apiOverpass + "?data=" + url.QueryEscape(geo.ConsultaOverpass(strings.Split(*iso, ",")))
		d, err := red.Nuevo().Obtener(ctx, u)
		if err != nil {
			return err
		}
		return guardar(*destino, d.Datos)
	}

	dsn := os.Getenv("CORRIENTE_DB_URL")
	if dsn == "" {
		return errors.New("define CORRIENTE_DB_URL (ver .env.example)")
	}
	a, err := almacen.Abrir(ctx, dsn)
	if err != nil {
		return err
	}
	defer a.Cerrar()

	switch comando {
	case "migrar":
		aplicadas, err := a.Migrar(ctx)
		if err != nil {
			return err
		}
		return escribirJSON(salida, map[string]any{"aplicadas": aplicadas})

	case "recolectar":
		if _, err := a.Migrar(ctx); err != nil {
			return err
		}
		resumen, err := recolectar(ctx, a, red.Nuevo(), *indice, filtro(*solo))
		if errJSON := escribirJSON(salida, resumen); errJSON != nil {
			return errJSON
		}
		return err

	case "cargar-parroquias":
		f, err := abrirArchivo(*archivo)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		divs, err := geo.LeerParroquias(f)
		if err != nil {
			return err
		}
		n, err := a.CargarDivisiones(ctx, divs)
		if err != nil {
			return err
		}
		return escribirJSON(salida, map[string]int{"divisiones": n})

	case "cargar-lugares":
		f, err := abrirArchivo(*archivo)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		lugares, err := geo.LeerLugaresOSM(f)
		if err != nil {
			return err
		}
		n, err := a.CargarLugares(ctx, lugares)
		if err != nil {
			return err
		}
		return escribirJSON(salida, map[string]int{"lugares": n})
	}
	return fmt.Errorf("comando desconocido: %q", comando)
}

func descubrir(ctx context.Context, c *red.Cliente, indice string) ([]mae.Enlace, error) {
	base, err := url.Parse(indice)
	if err != nil {
		return nil, err
	}
	d, err := c.Obtener(ctx, indice)
	if err != nil {
		return nil, err
	}
	enlaces, err := mae.Descubrir(strings.NewReader(string(d.Datos)), base)
	if err != nil {
		return nil, err
	}
	var todos []mae.Enlace
	for _, e := range enlaces {
		if !e.Pagina {
			todos = append(todos, e)
			continue
		}
		// Páginas intermedias (CNEL): un nivel más, nunca más profundo.
		sub, err := c.Obtener(ctx, e.URL)
		if err != nil {
			slog.Warn("no se pudo leer la página intermedia", "url", e.URL, "error", err)
			continue
		}
		u, _ := url.Parse(e.URL)
		hijos, err := mae.Descubrir(strings.NewReader(string(sub.Datos)), u)
		if err != nil {
			return nil, err
		}
		for _, h := range hijos {
			if !h.Pagina {
				todos = append(todos, h)
			}
		}
	}
	return todos, nil
}

// ResumenRecoleccion es lo que imprime `recolectar`.
type ResumenRecoleccion struct {
	Enlaces    int               `json:"enlaces"`
	Nuevos     int               `json:"documentos_nuevos"`
	Conocidos  int               `json:"documentos_conocidos"`
	Errores    []string          `json:"errores,omitempty"`
	Documentos []almacen.Resumen `json:"documentos,omitempty"`
}

func recolectar(ctx context.Context, a *almacen.Almacen, c *red.Cliente, indice string, solo map[string]bool) (ResumenRecoleccion, error) {
	var r ResumenRecoleccion
	enlaces, err := descubrir(ctx, c, indice)
	if err != nil {
		return r, err
	}
	dir, err := os.MkdirTemp("", "corriente-")
	if err != nil {
		return r, err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	for _, e := range enlaces {
		if len(solo) > 0 && !solo[e.Distribuidora] {
			continue
		}
		r.Enlaces++
		if err := procesarEnlace(ctx, a, c, e, dir, &r); err != nil {
			slog.Warn("documento con error", "url", e.URL, "error", err)
			r.Errores = append(r.Errores, fmt.Sprintf("%s: %v", e.URL, err))
		}
	}
	if r.Enlaces > 0 && len(r.Errores) == r.Enlaces {
		return r, errors.New("ningún documento se pudo procesar")
	}
	return r, nil
}

func procesarEnlace(ctx context.Context, a *almacen.Almacen, c *red.Cliente, e mae.Enlace, dir string, r *ResumenRecoleccion) error {
	fuente, err := a.GuardarFuente(ctx, e.Distribuidora, e.URL, "pdf")
	if err != nil {
		return err
	}
	d, err := c.Obtener(ctx, e.URL)
	if err != nil {
		return err
	}
	conocido, err := a.DocumentoConocido(ctx, d.SHA256)
	if err != nil {
		return err
	}
	if conocido {
		r.Conocidos++
		return nil
	}
	if !strings.HasPrefix(string(d.Datos), "%PDF-") {
		return fmt.Errorf("no es un PDF (tipo %q)", d.Tipo)
	}
	ruta := filepath.Join(dir, d.SHA256+".pdf")
	if err := os.WriteFile(ruta, d.Datos, 0o600); err != nil {
		return err
	}
	doc := almacen.Documento{FuenteID: fuente, Distribuidora: e.Distribuidora, URL: e.URL, SHA256: d.SHA256, Bytes: len(d.Datos)}
	bloques, err := pdf.Extraer(ctx, ruta)
	if err == nil {
		textos := make([]string, len(bloques))
		for i, b := range bloques {
			textos[i] = b.Texto
		}
		doc.Texto = strings.Join(textos, "\n")
		doc.Resultado, err = plantilla.Leer(bloques)
	}
	doc.ErrLectura = err
	res, errGuardar := a.GuardarDocumento(ctx, doc)
	if errGuardar != nil {
		return errGuardar
	}
	r.Nuevos++
	r.Documentos = append(r.Documentos, res)
	return err
}

func descargarParroquias(ctx context.Context, c *red.Cliente, provincias []string, destino string) error {
	for _, p := range provincias {
		if len(p) != 2 || strings.Trim(p, "0123456789") != "" {
			return fmt.Errorf("código de provincia no válido: %q", p)
		}
	}
	type pagina struct {
		Type                  string            `json:"type"`
		Features              []json.RawMessage `json:"features"`
		ExceededTransferLimit bool              `json:"exceededTransferLimit"`
		Properties            struct {
			ExceededTransferLimit bool `json:"exceededTransferLimit"`
		} `json:"properties"`
	}
	where := "DPA_PROVIN IN ('" + strings.Join(provincias, "','") + "')"
	var todas []json.RawMessage
	for desde := 0; ; desde += 1000 {
		q := url.Values{
			"where": {where}, "outFields": {"DPA_PROVIN,DPA_DESPRO,DPA_CANTON,DPA_DESCAN,DPA_PARROQ,DPA_DESPAR"},
			"outSR": {"4326"}, "f": {"geojson"}, "resultOffset": {fmt.Sprint(desde)}, "resultRecordCount": {"1000"},
			"orderByFields": {"DPA_PARROQ"},
		}
		d, err := c.Obtener(ctx, capaINEC+"?"+q.Encode())
		if err != nil {
			return err
		}
		var p pagina
		if err := json.Unmarshal(d.Datos, &p); err != nil {
			return fmt.Errorf("respuesta de la capa del INEC ilegible: %w", err)
		}
		todas = append(todas, p.Features...)
		if (!p.ExceededTransferLimit && !p.Properties.ExceededTransferLimit) || len(p.Features) == 0 {
			break
		}
	}
	if len(todas) == 0 {
		return errors.New("la capa del INEC no devolvió parroquias")
	}
	datos, err := json.Marshal(map[string]any{"type": "FeatureCollection", "features": todas})
	if err != nil {
		return err
	}
	return guardar(destino, datos)
}

func filtro(s string) map[string]bool {
	m := map[string]bool{}
	for _, c := range strings.Split(s, ",") {
		if c = strings.ToUpper(strings.TrimSpace(c)); c != "" {
			m[c] = true
		}
	}
	return m
}

func abrirArchivo(ruta string) (*os.File, error) {
	if ruta == "" {
		return nil, errors.New("indica --archivo")
	}
	return os.Open(ruta)
}

func guardar(destino string, datos []byte) error {
	if destino == "" {
		return errors.New("indica --salida")
	}
	return os.WriteFile(destino, datos, 0o644)
}

func escribirJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
