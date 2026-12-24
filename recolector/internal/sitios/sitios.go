// Package sitios sabe dónde publica cada empresa eléctrica sus cortes y cómo
// leer cada página. Todas son distintas: entradas de blog, una sola página, un
// calendario, un listado de noticias o archivos PDF.
package sitios

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/aviso"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/ficha"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/pagina"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/privacidad"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/red"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/sectores"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/territorio"
)

// Red descarga una dirección respetando las reglas del sitio.
type Red interface {
	Obtener(ctx context.Context, direccion string) (red.Descarga, error)
}

// Memoria recuerda lo que ya se leyó en corridas anteriores.
type Memoria interface {
	// Conocida dice si la dirección ya se leyó y si todavía anuncia cortes futuros.
	Conocida(ctx context.Context, direccion string) (conocida, vigente bool, err error)
	// Vigentes devuelve las direcciones de una fuente con cortes futuros.
	Vigentes(ctx context.Context, fuente string) ([]string, error)
}

// Lector visita las fuentes.
type Lector struct {
	Red        Red
	Memoria    Memoria
	Territorio *territorio.Territorio
	// PDF extrae el texto con posiciones de un PDF.
	PDF   ExtractorPDF
	Ahora func() time.Time
}

// Fuente es una dirección que se visita en cada corrida.
type Fuente struct {
	Nombre  string
	Empresa string
	URL     string
	Canton  string // si la página es de un solo cantón
	leer    func(context.Context, *Lector, Fuente) ([]aviso.Documento, error)
}

// errParcial envuelve una lectura que salió solo en parte: lo leído sirve, pero
// hay que decir que algo falló.
type errParcial struct{ motivos []string }

func (e *errParcial) Error() string { return strings.Join(e.motivos, "; ") }

func parcial(motivos []string) error {
	if len(motivos) == 0 {
		return nil
	}
	return &errParcial{motivos}
}

// Leer visita una fuente. Nunca devuelve error: un fallo queda escrito en la
// lectura, porque también es un dato que la página debe mostrar.
func (l *Lector) Leer(ctx context.Context, f Fuente) aviso.Lectura {
	r := aviso.Lectura{Fuente: f.Nombre, Empresa: f.Empresa, URL: f.URL, En: l.Ahora().UTC().Truncate(time.Second)}
	docs, err := f.leer(ctx, l, f)
	r.Documentos = docs
	r.Bien = err == nil
	if err != nil {
		r.Detalle = explicar(err)
		slog.Warn("lectura con fallos", "fuente", f.Nombre, "error", err)
	}
	return r
}

// explicar pasa un error a una frase que entiende quien visita la página.
func explicar(err error) string {
	var p *errParcial
	var estado *red.ErrEstado
	var certificado *tls.CertificateVerificationError
	var conexion net.Error
	switch {
	case errors.As(err, &p):
		return p.Error()
	case errors.Is(err, red.ErrBloqueadoPorRobots):
		return "La empresa pide que los programas no lean esta página."
	case errors.As(err, &estado):
		return fmt.Sprintf("La página respondió con el error %d.", estado.Codigo)
	case errors.As(err, &certificado):
		return "No se pudo comprobar el certificado de seguridad de la página."
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &conexion) && conexion.Timeout():
		return "La página tardó demasiado en responder."
	case errors.Is(err, errCambio):
		return "La página cambió y ya no se reconoce el aviso."
	}
	return "No se pudo abrir la página."
}

var errCambio = errors.New("la página ya no tiene la forma esperada")

// abrir descarga y reduce una página.
func (l *Lector) abrir(ctx context.Context, direccion string) (pagina.Pagina, red.Descarga, error) {
	d, err := l.Red.Obtener(ctx, direccion)
	if err != nil {
		return pagina.Pagina{}, d, err
	}
	base, err := url.Parse(direccion)
	if err != nil {
		return pagina.Pagina{}, d, err
	}
	p, err := pagina.Leer(strings.NewReader(string(d.Datos)), base)
	return p, d, err
}

// documento arma el registro de una página. La huella sale solo del texto útil:
// así un contador de visitas o una fecha en el pie no la cambian.
func (l *Lector) documento(f Fuente, direccion string, p pagina.Pagina) aviso.Documento {
	suma := sha256.Sum256([]byte(direccion + "\n" + p.Titulo + "\n" + strings.Join(p.Lineas, "\n")))
	n := len(p.Titulo)
	for _, s := range p.Lineas {
		n += len(s)
	}
	return aviso.Documento{
		Empresa: f.Empresa, URL: direccion, Tipo: "html", SHA256: hex.EncodeToString(suma[:]), Bytes: max(n, 1),
		Titulo: titulo(p.Titulo), Publicado: p.Publicado, Canton: f.Canton, Completo: true,
	}
}

// agregar convierte las fichas leídas en cortes del documento.
func (l *Lector) agregar(d *aviso.Documento, cortes []ficha.Corte, dudas []ficha.Duda) {
	limite := l.Ahora().AddDate(0, 4, 0)
	for _, c := range cortes {
		if c.Inicio.After(limite) {
			d.Dudas = append(d.Dudas, "La fecha está demasiado lejos: "+c.Inicio.Format("2006-01-02"))
			continue
		}
		canton, resto := l.Territorio.CantonEscrito(d.Empresa, c.Sectores)
		if canton == "" {
			canton = d.Canton
		}
		if canton == "" {
			canton = l.Territorio.CantonDelMotivo(d.Empresa, c.Motivo)
		}
		d.Cortes = append(d.Cortes, aviso.Corte{
			Inicio: c.Inicio, Fin: c.Fin,
			Texto:     privacidad.Limpiar(c.Sectores),
			Sectores:  sectores.Clasificar(privacidad.Limpiar(resto)),
			Motivo:    l.motivo(d.Empresa, c.Motivo),
			Canton:    canton,
			Confianza: 1,
		})
	}
	for _, x := range dudas {
		d.Dudas = append(d.Dudas, x.Motivo)
	}
}

// motivo deja una frase normal, sin nombres de personas y con los nombres de
// lugares de la zona en mayúscula.
func (l *Lector) motivo(empresa, s string) string {
	return l.Territorio.ConNombres(empresa, privacidad.Limpiar(sectores.Frase(s)))
}

func (l *Lector) zona(empresa string) (*time.Location, error) {
	e, ok := l.Territorio.Empresa(empresa)
	if !ok {
		return nil, fmt.Errorf("empresa desconocida: %q", empresa)
	}
	return e.Horario()
}

func titulo(s string) string {
	return strings.Trim(privacidad.Limpiar(strings.Join(strings.Fields(s), " ")), " .")
}
