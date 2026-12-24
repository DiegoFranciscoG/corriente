package sitios

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/aviso"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/ficha"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/pagina"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/red"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/sectores"
)

// maxEntradas limita cuántas páginas se abren por fuente en cada corrida.
const maxEntradas = 15

// entradas lee un listado y abre cada aviso nuevo (Emelnorte y Galápagos). Los
// ya leídos solo se vuelven a abrir si anuncian un corte que aún no pasa, por si
// la empresa lo cambió o lo canceló.
func entradas(ruta *regexp.Regexp) func(context.Context, *Lector, Fuente) ([]aviso.Documento, error) {
	return func(ctx context.Context, l *Lector, f Fuente) ([]aviso.Documento, error) {
		listado, _, err := l.abrir(ctx, f.URL)
		if err != nil {
			return nil, err
		}
		direcciones := enlacesDe(listado, ruta)
		if len(direcciones) == 0 {
			return nil, errCambio
		}
		vigentes, err := l.Memoria.Vigentes(ctx, f.Nombre)
		if err != nil {
			return nil, err
		}
		zona, err := l.zona(f.Empresa)
		if err != nil {
			return nil, err
		}
		var docs []aviso.Documento
		fallos := 0
		abiertas := 0
		for _, dir := range unicas(vigentes, direcciones) {
			conocida, vigente, err := l.Memoria.Conocida(ctx, dir)
			if err != nil {
				return docs, err
			}
			if conocida && !vigente {
				continue
			}
			if abiertas == maxEntradas {
				break
			}
			abiertas++
			p, _, err := l.abrir(ctx, dir)
			var estado *red.ErrEstado
			if errors.As(err, &estado) && (estado.Codigo == 404 || estado.Codigo == 410) && vigente {
				// La empresa borró el aviso: sus cortes futuros quedan retirados.
				docs = append(docs, l.documento(f, dir, pagina.Pagina{Titulo: "Aviso retirado"}))
				continue
			}
			if err != nil {
				fallos++
				continue
			}
			d := l.documento(f, dir, p)
			cortes, dudas := ficha.Leer(p.Lineas, zona)
			l.agregar(&d, cortes, dudas)
			if len(d.Cortes) == 0 {
				if dias, err := ficha.Fechas(p.Titulo, zona); err == nil && len(dias) == 1 {
					d.Para = dias[0]
				}
			}
			docs = append(docs, d)
		}
		if fallos > 0 {
			return docs, parcial([]string{contar(fallos, "aviso no se pudo abrir", "avisos no se pudieron abrir")})
		}
		return docs, nil
	}
}

// unaPagina lee las páginas que listan todos los avisos juntos (Ambato).
func unaPagina(ctx context.Context, l *Lector, f Fuente) ([]aviso.Documento, error) {
	p, _, err := l.abrir(ctx, f.URL)
	if err != nil {
		return nil, err
	}
	zona, err := l.zona(f.Empresa)
	if err != nil {
		return nil, err
	}
	d := l.documento(f, f.URL, p)
	cortes, dudas := ficha.Leer(p.Lineas, zona)
	l.agregar(&d, cortes, dudas)
	if len(d.Cortes) == 0 && len(d.Dudas) == 0 && !strings.Contains(sectores.Normalizar(p.Titulo+" "+strings.Join(p.Lineas, " ")), "trabajos programados") {
		return nil, errCambio
	}
	return []aviso.Documento{d}, nil
}

var (
	reEvento    = regexp.MustCompile(`^/suspensiones/[a-z0-9-]*[a-z][a-z0-9-]*/$`)
	reVista     = regexp.MustCompile(`^/suspensiones/(?:mes|hoy|dia|lista|list|today|month|categoria|etiqueta)/$`)
	reOtroMes   = regexp.MustCompile(`^/suspensiones/mes/(\d{4}-\d{2})/$`)
	reHoraEvent = regexp.MustCompile(`@|\d\s*[ap]\.?\s?m`)
)

// calendario lee la agenda de Cotopaxi: el día y la hora son texto, pero los
// sectores van dentro de una imagen, así que el corte queda sin sectores.
func calendario(ctx context.Context, l *Lector, f Fuente) ([]aviso.Documento, error) {
	mes, _, err := l.abrir(ctx, f.URL)
	if err != nil {
		return nil, err
	}
	zona, err := l.zona(f.Empresa)
	if err != nil {
		return nil, err
	}
	eventos := enlacesDe(mes, reEvento)
	// Si hay eventos el mes que viene, el calendario enlaza a ese mes.
	actual := l.Ahora().In(zona).Format("2006-01")
	for _, dir := range enlacesDe(mes, reOtroMes) {
		u, _ := url.Parse(dir)
		if reOtroMes.FindStringSubmatch(u.Path)[1] <= actual {
			continue
		}
		if siguiente, _, err := l.abrir(ctx, dir); err == nil {
			eventos = append(eventos, enlacesDe(siguiente, reEvento)...)
		}
		break
	}
	vigentes, err := l.Memoria.Vigentes(ctx, f.Nombre)
	if err != nil {
		return nil, err
	}
	var docs []aviso.Documento
	var fallos int
	for i, dir := range unicas(vigentes, eventos) {
		u, _ := url.Parse(dir)
		if reVista.MatchString(u.Path) || i >= maxEntradas {
			continue
		}
		conocida, vigente, err := l.Memoria.Conocida(ctx, dir)
		if err != nil {
			return docs, err
		}
		if conocida && !vigente {
			continue
		}
		p, _, err := l.abrir(ctx, dir)
		if err != nil {
			fallos++
			continue
		}
		d := l.documento(f, dir, p)
		if c, err := evento(p, zona); err != nil {
			d.Dudas = append(d.Dudas, err.Error())
		} else {
			c.Motivo = sectores.Frase(d.Titulo)
			d.Cortes = append(d.Cortes, c)
		}
		docs = append(docs, d)
	}
	if fallos > 0 {
		return docs, parcial([]string{contar(fallos, "aviso no se pudo abrir", "avisos no se pudieron abrir")})
	}
	return docs, nil
}

func evento(p pagina.Pagina, zona *time.Location) (aviso.Corte, error) {
	var dia string
	for _, f := range p.Fechas {
		if dia != "" && f != dia {
			return aviso.Corte{}, errors.New("el evento tiene más de un día")
		}
		dia = f
	}
	t, err := time.ParseInLocation("2006-01-02", dia, zona)
	if err != nil {
		return aviso.Corte{}, errors.New("el evento no dice el día")
	}
	for _, linea := range p.Lineas {
		if !reHoraEvent.MatchString(strings.ToLower(linea)) {
			continue
		}
		if r, err := ficha.Rangos(linea); err == nil && len(r) == 1 {
			ini, fin := r[0].En(t)
			return aviso.Corte{Inicio: ini, Fin: fin, Confianza: 1}, nil
		}
	}
	return aviso.Corte{}, errors.New("el evento no dice la hora")
}

var (
	reNoticia    = regexp.MustCompile(`^/noticias/detalle/(\d+)/`)
	reSuspension = regexp.MustCompile(`(?i)^suspensi[oó]n\s+de(?:l)?\s+servicio\s+(?:el[eé]ctrico\s+)?en\s+(?:el\s+|la\s+)?`)
	// Lo que va entre paréntesis o después de un guion suele ser el nombre del
	// cliente que pidió el trabajo.
	rePersona = regexp.MustCompile(`\s*(?:\(.*|\s[-–—]\s.*)$`)
)

// noticias lee el listado de Azogues. Solo se usan el título y la fecha: la hora
// va en una imagen y la página de cada aviso trae una tabla con nombres y
// cuentas de clientes, así que esa página nunca se abre.
func noticias(ctx context.Context, l *Lector, f Fuente) ([]aviso.Documento, error) {
	p, _, err := l.abrir(ctx, f.URL)
	if err != nil {
		return nil, err
	}
	zona, err := l.zona(f.Empresa)
	if err != nil {
		return nil, err
	}
	var docs []aviso.Documento
	vistas := map[string]bool{}
	reconocidas := 0
	for _, e := range p.Enlaces {
		u, _ := url.Parse(e.URL)
		m := reNoticia.FindStringSubmatch(u.Path)
		if m == nil || e.Texto == "" || vistas[m[1]] {
			continue
		}
		vistas[m[1]] = true
		reconocidas++
		if !reSuspension.MatchString(e.Texto) {
			continue
		}
		sector := reSuspension.ReplaceAllString(e.Texto, "")
		direccion := e.URL
		if corto := rePersona.ReplaceAllString(sector, ""); corto != sector {
			// La dirección repite el nombre: se enlaza al listado.
			sector, direccion = corto, f.URL+"#"+m[1]
		}
		sector = titulo(sectores.Legible(sector))
		if sector == "" {
			continue
		}
		d := l.documento(f, direccion, pagina.Pagina{Titulo: sector, Lineas: []string{m[1]}})
		d.Publicado = fechaBajo(p.Lineas, e.Linea, zona)
		docs = append(docs, d)
	}
	if reconocidas == 0 {
		return nil, errCambio
	}
	return docs, nil
}

func fechaBajo(lineas []string, desde int, zona *time.Location) time.Time {
	for i := desde; i < len(lineas) && i < desde+4; i++ {
		if len(lineas[i]) > 40 {
			continue
		}
		if f, err := ficha.Fechas(lineas[i], zona); err == nil && len(f) == 1 {
			return f[0]
		}
	}
	return time.Time{}
}

// enlacesDe devuelve los enlaces cuya ruta cumple el patrón, sin repetir y en el
// orden de la página.
func enlacesDe(p pagina.Pagina, ruta *regexp.Regexp) []string {
	var out []string
	for _, e := range p.Enlaces {
		if u, err := url.Parse(e.URL); err == nil && ruta.MatchString(u.Path) {
			u.RawQuery = ""
			out = append(out, u.String())
		}
	}
	return unicas(out)
}

func unicas(listas ...[]string) []string {
	vistas := map[string]bool{}
	var out []string
	for _, lista := range listas {
		for _, s := range lista {
			if !vistas[s] {
				vistas[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

func contar(n int, uno, varios string) string {
	if n == 1 {
		return "1 " + uno + "."
	}
	return fmt.Sprintf("%d %s.", n, varios)
}
