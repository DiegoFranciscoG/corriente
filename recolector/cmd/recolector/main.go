// Comando recolector: lee los cortes de luz que anuncian las empresas eléctricas
// del Ecuador, los ubica en su cantón y publica datos y calendarios.
//
// Uso:
//
//	recolector fuentes                                  páginas que se visitan
//	recolector actualizar --estado estado --salida datos    una corrida completa
//	recolector descargar-lugares --salida lugares.json  barrios de OpenStreetMap
//	recolector leer --pdf aviso.pdf                     un PDF, sin base de datos
//
// `actualizar` junta los pasos que también se pueden correr por separado:
// migrar, cargar-lugares, restaurar, recolectar, exportar y publicar.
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
	"strings"
	"syscall"
	"time"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/almacen"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/geo"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/pdf"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/plantilla"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/publicar"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/red"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/sitios"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/territorio"
)

const (
	apiOverpass = "https://overpass-api.de/api/interpreter"
	// Provincias de las empresas que escriben sus avisos como texto o PDF.
	provinciasOSM = "EC-A,EC-C,EC-F,EC-I,EC-N,EC-P,EC-S,EC-T,EC-W,EC-X,EC-Y"
)

// errNadaLeido indica que ninguna fuente respondió: la corrida debe verse en rojo.
var errNadaLeido = errors.New("ninguna fuente se pudo leer")

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	ctx, cancelar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelar()
	if err := ejecutar(ctx, os.Args[1:], os.Stdout); err != nil {
		slog.Error("falló", "error", err)
		os.Exit(1)
	}
}

type opciones struct {
	pdf, solo, iso, archivo, salida, estado string
}

func ejecutar(ctx context.Context, args []string, salida io.Writer) error {
	if len(args) == 0 {
		return errors.New("falta el comando: fuentes, actualizar, leer, descargar-lugares, migrar, cargar-lugares, restaurar, recolectar, exportar o publicar")
	}
	comando, resto := args[0], args[1:]
	var o opciones
	fs := flag.NewFlagSet(comando, flag.ContinueOnError)
	fs.StringVar(&o.pdf, "pdf", "", "PDF a leer")
	fs.StringVar(&o.solo, "solo", "", "nombres de fuentes separados por coma (vacío = todas)")
	fs.StringVar(&o.iso, "iso", provinciasOSM, "códigos ISO 3166-2 de provincia para OpenStreetMap")
	fs.StringVar(&o.archivo, "archivo", "", "archivo de lugares de OpenStreetMap")
	fs.StringVar(&o.salida, "salida", "", "archivo o carpeta de salida")
	fs.StringVar(&o.estado, "estado", "", "carpeta con lo leído en corridas anteriores")
	if err := fs.Parse(resto); err != nil {
		return err
	}

	switch comando {
	case "leer":
		if o.pdf == "" {
			return errors.New("indica --pdf")
		}
		bloques, err := pdf.Extraer(ctx, o.pdf)
		if err != nil {
			return err
		}
		res, err := plantilla.Leer(bloques)
		if err != nil {
			return err
		}
		return escribirJSON(salida, res)

	case "fuentes":
		for _, f := range sitios.Fuentes() {
			if _, err := fmt.Fprintf(salida, "%-26s %-10s %s\n", f.Nombre, f.Empresa, f.URL); err != nil {
				return err
			}
		}
		return nil

	case "descargar-lugares":
		if o.salida == "" {
			return errors.New("indica --salida")
		}
		c := red.Nuevo()
		c.HTTP.Timeout = 4 * time.Minute
		d, err := c.Obtener(ctx, apiOverpass+"?data="+url.QueryEscape(geo.ConsultaOverpass(strings.Split(o.iso, ","))))
		if err != nil {
			return err
		}
		return os.WriteFile(o.salida, d.Datos, 0o644)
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
	return conBase(ctx, a, comando, o, salida)
}

func conBase(ctx context.Context, a *almacen.Almacen, comando string, o opciones, salida io.Writer) error {
	switch comando {
	case "migrar":
		return migrar(ctx, a)
	case "cargar-lugares":
		return cargarLugares(ctx, a, o.archivo)
	case "restaurar":
		return restaurar(ctx, a, o.estado)
	case "recolectar":
		if err := migrar(ctx, a); err != nil {
			return err
		}
		return recolectar(ctx, a, red.Nuevo(), o.solo, salida)
	case "exportar":
		if o.estado == "" {
			return errors.New("indica --estado")
		}
		return a.Exportar(ctx, o.estado)
	case "publicar":
		return publicarDatos(ctx, a, o.salida)
	case "actualizar":
		return actualizar(ctx, a, red.Nuevo(), o, salida)
	}
	return fmt.Errorf("comando desconocido: %q", comando)
}

// actualizar es la corrida completa. Aunque fallen fuentes, guarda y publica lo
// que se pudo: la página tiene que poder decir qué falló.
func actualizar(ctx context.Context, a *almacen.Almacen, c sitios.Red, o opciones, salida io.Writer) error {
	if err := migrar(ctx, a); err != nil {
		return err
	}
	if o.archivo != "" {
		// Los lugares de OpenStreetMap ayudan a ubicar, pero no son indispensables.
		if err := cargarLugares(ctx, a, o.archivo); err != nil {
			slog.Warn("sin lugares de OpenStreetMap", "error", err)
		}
	}
	if err := restaurar(ctx, a, o.estado); err != nil {
		return err
	}
	errLectura := recolectar(ctx, a, c, o.solo, salida)
	if errLectura != nil && !errors.Is(errLectura, errNadaLeido) {
		return errLectura
	}
	if o.estado != "" {
		if err := a.Exportar(ctx, o.estado); err != nil {
			return err
		}
	}
	if err := publicarDatos(ctx, a, o.salida); err != nil {
		return err
	}
	return errLectura
}

func migrar(ctx context.Context, a *almacen.Almacen) error {
	aplicadas, err := a.Migrar(ctx)
	if err != nil {
		return err
	}
	t, err := territorio.Leer()
	if err != nil {
		return err
	}
	if err := a.CargarTerritorio(ctx, t); err != nil {
		return err
	}
	slog.Info("base lista", "migraciones", len(aplicadas), "divisiones", len(t.Divisiones), "empresas", len(t.Empresas))
	return nil
}

func cargarLugares(ctx context.Context, a *almacen.Almacen, archivo string) error {
	if archivo == "" {
		return errors.New("indica --archivo")
	}
	f, err := os.Open(archivo)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	lugares, err := geo.LeerLugaresOSM(f)
	if err != nil {
		return err
	}
	n, err := a.CargarLugares(ctx, lugares)
	slog.Info("lugares de OpenStreetMap", "cargados", n)
	return err
}

func restaurar(ctx context.Context, a *almacen.Almacen, carpeta string) error {
	if carpeta == "" {
		return nil
	}
	vacia, err := a.Vacia(ctx)
	if err != nil || !vacia {
		return err
	}
	n, err := a.Restaurar(ctx, carpeta)
	slog.Info("estado anterior", "filas", n)
	return err
}

func recolectar(ctx context.Context, a *almacen.Almacen, c sitios.Red, solo string, salida io.Writer) error {
	t, err := territorio.Leer()
	if err != nil {
		return err
	}
	l := sitios.Nuevo(c, a, t)
	l.Ahora = a.Ahora
	elegidas := filtro(solo)
	resumenes := []almacen.Resumen{}
	buenas := 0
	for _, f := range sitios.Fuentes() {
		if len(elegidas) > 0 && !elegidas[f.Nombre] {
			continue
		}
		r, err := a.GuardarLectura(ctx, l.Leer(ctx, f))
		if err != nil {
			return fmt.Errorf("al guardar %s: %w", f.Nombre, err)
		}
		slog.Info("fuente", "nombre", r.Fuente, "bien", r.Bien, "detalle", r.Detalle, "cortes", r.Cortes, "nuevos", r.Nuevos)
		if r.Bien {
			buenas++
		}
		resumenes = append(resumenes, r)
	}
	if err := escribirJSON(salida, resumenes); err != nil {
		return err
	}
	if buenas == 0 {
		return errNadaLeido
	}
	return nil
}

func publicarDatos(ctx context.Context, a *almacen.Almacen, carpeta string) error {
	if carpeta == "" {
		return errors.New("indica --salida")
	}
	if err := os.MkdirAll(carpeta, 0o755); err != nil {
		return err
	}
	d, err := publicar.Escribir(ctx, a.Pool, carpeta, a.Ahora())
	if err != nil {
		return err
	}
	slog.Info("datos publicados", "carpeta", carpeta, "avisos", len(d.Avisos), "sin_hora", len(d.SinHora))
	return nil
}

func filtro(s string) map[string]bool {
	m := map[string]bool{}
	for _, c := range strings.Split(s, ",") {
		if c = strings.ToLower(strings.TrimSpace(c)); c != "" {
			m[c] = true
		}
	}
	return m
}

func escribirJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
