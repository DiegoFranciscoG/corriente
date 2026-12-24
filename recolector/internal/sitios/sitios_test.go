package sitios

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/aviso"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/pdf"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/prueba"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/territorio"
)

type memoria map[string]bool // dirección conocida -> sigue vigente

func (m memoria) Conocida(_ context.Context, d string) (bool, bool, error) {
	v, ok := m[d]
	return ok, v, nil
}

func (m memoria) Vigentes(context.Context, string) ([]string, error) {
	var out []string
	for d, v := range m {
		if v {
			out = append(out, d)
		}
	}
	return out, nil
}

type sinPDF struct{ err error }

func (s sinPDF) Bloques(context.Context, string) ([]pdf.Bloque, error)  { return nil, s.err }
func (s sinPDF) Palabras(context.Context, string) ([]pdf.Bloque, error) { return nil, s.err }

type conPDF []pdf.Bloque

func (c conPDF) Bloques(context.Context, string) ([]pdf.Bloque, error)  { return c, nil }
func (c conPDF) Palabras(context.Context, string) ([]pdf.Bloque, error) { return c, nil }

func lector(t *testing.T, m memoria) (*Lector, *prueba.Red) {
	t.Helper()
	terr, err := territorio.Leer()
	if err != nil {
		t.Fatal(err)
	}
	r := prueba.Oficial(t)
	l := Nuevo(r, m, terr)
	l.Ahora = func() time.Time { return time.Date(2026, 12, 24, 21, 0, 0, 0, time.UTC) }
	return l, r
}

func leer(t *testing.T, l *Lector, nombre string) aviso.Lectura {
	t.Helper()
	for _, f := range Fuentes() {
		if f.Nombre == nombre {
			return l.Leer(context.Background(), f)
		}
	}
	t.Fatalf("no existe la fuente %q", nombre)
	return aviso.Lectura{}
}

func forma(c aviso.Corte) string {
	var s []string
	for _, x := range c.Sectores {
		if x.EsVia {
			s = append(s, "~"+x.Texto)
		} else {
			s = append(s, x.Texto)
		}
	}
	return fmt.Sprintf("%s-%s [%s] %s", c.Inicio.Format("02/01 15:04"), c.Fin.Format("15:04 -07"), c.Canton, strings.Join(s, " | "))
}

func TestAmbato(t *testing.T) {
	l, _ := lector(t, memoria{})
	r := leer(t, l, "ambato")
	if !r.Bien || len(r.Documentos) != 1 || len(r.Documentos[0].Cortes) != 6 || len(r.Documentos[0].Dudas) != 0 {
		t.Fatalf("lectura = %+v", r)
	}
	c := r.Documentos[0].Cortes
	for i, quiere := range map[int]string{
		0: "26/12 03:00-06:00 -05 [1801] ~CALLES QUITO | ~ANTONIO J. DE SUCRE | ~ROCAFUERTE | ~GUAYAQUIL | ~CASTILLO | UNIVERSIDAD INDOAMÉRICA",
		3: "27/12 03:00-06:00 -05 [1801] ~PASO LATERAL SUR | MIRADOR DE HUACHI SAN FRANCISCO",
		4: "27/12 06:30-08:30 -05 [] ~CALLE ANTONIO VALLEJO VIA AL CEMENTERIO",
		5: "31/12 10:00-12:30 -05 [1603] PERPETUO SOCORRO",
	} {
		if got := forma(c[i]); got != quiere {
			t.Errorf("corte %d\n  dio    %s\n  quería %s", i, got, quiere)
		}
	}
	if c[3].Motivo != "Reemplazo de postes en mal estado con redes de medio y bajo voltaje 3F" {
		t.Errorf("motivo = %q", c[3].Motivo)
	}
}

func TestEmelnorteSoloAbreLoNuevo(t *testing.T) {
	base := "https://www.emelnorte.com/suspension-de-servicio-electrico-"
	viejo, vigente := base+"viernes-13-de-noviembre-de-2026/", base+"sabado-19-de-diciembre-de-2026/"
	l, red := lector(t, memoria{viejo: false, vigente: true})
	r := leer(t, l, "emelnorte")
	if !r.Bien || len(r.Documentos) != 8 {
		t.Fatalf("lectura = %v %q, %d documentos", r.Bien, r.Detalle, len(r.Documentos))
	}
	if slices.Contains(red.Pedidas, viejo) || !slices.Contains(red.Pedidas, vigente) {
		t.Errorf("debía saltarse el aviso viejo y repasar el vigente: %v", red.Pedidas)
	}
	for _, d := range r.Documentos {
		for _, c := range d.Cortes {
			if strings.Contains(strings.ToUpper(c.Motivo+c.Texto+d.Titulo), "NOMBRE DEL CLIENTE") {
				t.Errorf("quedó el nombre de una persona: %q", c.Motivo)
			}
		}
		if strings.HasSuffix(d.URL, "sabado-14-de-noviembre-de-2026/") {
			if len(d.Cortes) != 0 || d.Para.Format("2006-01-02") != "2026-11-14" {
				t.Errorf("un aviso solo con imágenes queda con su día y sin hora: %+v", d)
			}
		}
		if strings.HasSuffix(d.URL, "lunes-21-de-diciembre-de-2026/") && d.Cortes[0].Canton != "0404" {
			t.Errorf("el motivo dice «ciudad de Mira»: cantón = %q", d.Cortes[0].Canton)
		}
	}
}

func TestEmelnorteAvisoBorrado(t *testing.T) {
	borrado := "https://www.emelnorte.com/suspension-de-servicio-electrico-lunes-28-de-diciembre-de-2026/"
	l, _ := lector(t, memoria{borrado: true})
	r := leer(t, l, "emelnorte")
	if !r.Bien || r.Documentos[0].URL != borrado || !r.Documentos[0].Completo || len(r.Documentos[0].Cortes) != 0 {
		t.Fatalf("un aviso borrado debe retirar sus cortes: %+v", r.Documentos[0])
	}
}

func TestGalapagos(t *testing.T) {
	l, _ := lector(t, memoria{})
	r := leer(t, l, "galapagos-san-cristobal")
	if !r.Bien || len(r.Documentos) != 2 || len(r.Documentos[0].Cortes) != 2 {
		t.Fatalf("lectura = %+v", r)
	}
	if got := forma(r.Documentos[0].Cortes[1]); got != "15/12 04:00-05:00 -06 [2001] ~Calle Luz María Pizarro | ~Av. Circunvalación" {
		t.Errorf("segundo corte = %s", got)
	}
}

func TestCotopaxiSinSectores(t *testing.T) {
	l, _ := lector(t, memoria{})
	r := leer(t, l, "cotopaxi")
	if !r.Bien || len(r.Documentos) != 2 {
		t.Fatalf("lectura = %+v", r)
	}
	c := r.Documentos[1].Cortes[0]
	if forma(c) != "19/12 03:00-05:00 -05 [] " || c.Texto != "" || !strings.HasPrefix(c.Motivo, "Trabajos programados de mejora") {
		t.Errorf("corte = %s %q", forma(c), c.Motivo)
	}
}

func TestAzoguesNoAbreLasPaginasConDatosDeClientes(t *testing.T) {
	l, red := lector(t, memoria{})
	r := leer(t, l, "azogues")
	if !r.Bien || len(r.Documentos) != 8 {
		t.Fatalf("lectura = %+v", r)
	}
	if len(red.Pedidas) != 1 {
		t.Errorf("solo debía abrir el listado: %v", red.Pedidas)
	}
	d := r.Documentos[0]
	if d.Titulo != "Corralón de Cojitambo" || d.Publicado.Format("2006-01-02") != "2026-12-23" {
		t.Errorf("documento = %+v", d)
	}
	ultimo := r.Documentos[7]
	if ultimo.Titulo != "Portete de Zumbahuayco" || ultimo.URL != "https://www.eea.gob.ec/noticias/#704" {
		t.Errorf("el nombre del cliente no debe quedar ni en el título ni en el enlace: %+v", ultimo)
	}
}

func TestCentrosurSoloFechaLosCronogramasViejos(t *testing.T) {
	l, red := lector(t, memoria{})
	r := leer(t, l, "centrosur")
	if !r.Bien || len(r.Documentos) != 1 || len(red.Pedidas) != 1 {
		t.Fatalf("lectura = %+v, pedidas = %v", r, red.Pedidas)
	}
	if d := r.Documentos[0]; d.Publicado.Format("2006-01-02") != "2026-07-08" || len(d.Cortes) != 0 {
		t.Errorf("documento = %+v", d)
	}
}

func TestCNEL(t *testing.T) {
	l, red := lector(t, memoria{})
	if r := leer(t, l, "cnel-sucumbios"); !r.Bien || len(r.Documentos) != 0 {
		t.Fatalf("sin trabajos = %+v", r)
	}
	pagina := "https://www.cnelep.gob.ec/trabajos-programados/?unidad=milagro"
	red.Paginas[pagina] = []byte(`<main><p><a href="/wp-content/uploads/2026/12/CRONOGRAMA.pdf">Cronograma</a></p></main>`)
	red.Paginas["https://www.cnelep.gob.ec/wp-content/uploads/2026/12/CRONOGRAMA.pdf"] = []byte("%PDF-1.7 prueba")
	l.PDF = sinPDF{fmt.Errorf("tabla desconocida")}
	r := leer(t, l, "cnel-milagro")
	if !r.Bien || len(r.Documentos) != 1 || len(r.Documentos[0].Dudas) != 1 {
		t.Fatalf("un PDF que no se entiende se enseña con su enlace: %+v", r)
	}
	red.Paginas[pagina] = []byte(`<main><p>Bienvenido</p></main>`)
	if r := leer(t, l, "cnel-milagro"); r.Bien || !strings.Contains(r.Detalle, "cambió") {
		t.Fatalf("una página irreconocible no es «sin cortes»: %+v", r)
	}
}

func TestFallosSeExplican(t *testing.T) {
	l, red := lector(t, memoria{})
	if r := leer(t, l, "quito"); r.Bien || r.Detalle != "La página respondió con el error 404." {
		t.Errorf("quito = %+v", r)
	}
	delete(red.Paginas, "https://www.emelnorte.com/suspension-de-servicio-electrico-lunes-21-de-diciembre-de-2026/")
	r := leer(t, l, "emelnorte")
	if r.Bien || r.Detalle != "1 aviso no se pudo abrir." || len(r.Documentos) != 8 {
		t.Errorf("lectura parcial = %v %q %d", r.Bien, r.Detalle, len(r.Documentos))
	}
	red.Paginas["https://www.eeasa.com.ec/trabajos-programados/"] = []byte("<main><h1>En mantenimiento</h1></main>")
	if r := leer(t, l, "ambato"); r.Bien {
		t.Error("una página en mantenimiento no es «sin cortes»")
	}
}

func TestMinisterio(t *testing.T) {
	l, red := lector(t, memoria{"https://www.ambienteyenergia.gob.ec/a/MANTENIMIENTOS-EEQ-10.pdf": false})
	red.Paginas["https://www.ambienteyenergia.gob.ec/mantenimientoseedprogramados/"] = []byte(`
		<a href="/a/MANTENIMIENTOS-EEQ-10.pdf">EEQ</a><a href="/a/MANTENIMIENTOS-CENTROSUR-12.pdf">Centrosur</a>
		<a href="/a/CELEC.pdf">CELEC</a>`)
	red.Paginas["https://www.ambienteyenergia.gob.ec/a/MANTENIMIENTOS-CENTROSUR-12.pdf"] = []byte("%PDF-1.4")
	l.PDF = sinPDF{fmt.Errorf("ilegible")}
	r := leer(t, l, "ministerio")
	if !r.Bien || len(r.Documentos) != 1 || r.Documentos[0].Empresa != "CENTROSUR" {
		t.Fatalf("lectura = %+v", r)
	}
}

// El Ministerio deja puestos los cronogramas de hace meses.
func TestMinisterioNoAbreLoDeOtrosMeses(t *testing.T) {
	l, red := lector(t, memoria{})
	base := "https://www.ambienteyenergia.gob.ec"
	red.Paginas[base+"/mantenimientoseedprogramados/"] = []byte(`
		<a href="/wp-content/uploads/2026/10/1-GUAYAQUIL.pdf">viejo</a>
		<a href="/wp-content/uploads/2026/11/2-EL-ORO.pdf">del mes pasado</a>
		<a href="/wp-content/uploads/2026/12/3-MANABI.pdf">nuevo</a>`)
	red.Paginas[base+"/wp-content/uploads/2026/11/2-EL-ORO.pdf"] = []byte("%PDF-1.4")
	red.Paginas[base+"/wp-content/uploads/2026/12/3-MANABI.pdf"] = []byte("%PDF-1.4")
	l.PDF = conPDF{{Texto: "Viernes, 18 de diciembre de 2026"}}
	r := leer(t, l, "ministerio")
	if !r.Bien || len(r.Documentos) != 2 {
		t.Fatalf("lectura = %+v", r)
	}
	for _, d := range r.Documentos {
		if d.Para.Format("2006-01-02") != "2026-12-18" || len(d.Dudas) != 1 {
			t.Errorf("aunque la tabla no se entienda, se sabe para qué día era: %+v", d)
		}
	}
}

func TestExplicarFallosDeConexion(t *testing.T) {
	casos := map[string]error{
		"No se pudo comprobar el certificado de seguridad de la página.": fmt.Errorf("get: %w", &tls.CertificateVerificationError{Err: x509.UnknownAuthorityError{}}),
		"La página tardó demasiado en responder.":                        fmt.Errorf("get: %w", &net.OpError{Op: "dial", Err: context.DeadlineExceeded}),
		"No se pudo abrir la página.":                                    fmt.Errorf("get: %w", &net.OpError{Op: "dial", Err: fmt.Errorf("connection refused")}),
	}
	for quiere, err := range casos {
		if got := explicar(err); got != quiere {
			t.Errorf("explicar(%v) = %q, quería %q", err, got, quiere)
		}
	}
}
