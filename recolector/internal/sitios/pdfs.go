package sitios

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/aviso"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/ficha"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/mae"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/pagina"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/pdf"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/plantilla"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/privacidad"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/sectores"
)

// ExtractorPDF saca el texto con posiciones de un archivo.
type ExtractorPDF interface {
	Bloques(ctx context.Context, ruta string) ([]pdf.Bloque, error)
	Palabras(ctx context.Context, ruta string) ([]pdf.Bloque, error)
}

// Poppler usa pdftotext.
type Poppler struct{}

// Bloques devuelve párrafos y celdas.
func (Poppler) Bloques(ctx context.Context, ruta string) ([]pdf.Bloque, error) {
	return pdf.Extraer(ctx, ruta)
}

// Palabras devuelve palabra por palabra.
func (Poppler) Palabras(ctx context.Context, ruta string) ([]pdf.Bloque, error) {
	return pdf.ExtraerPalabras(ctx, ruta)
}

type formato int

const (
	formatoMinisterio formato = iota
	formatoCentrosur
)

// leerPDF descarga un PDF y lee su tabla. Un PDF que no se entiende no es un
// fallo de la lectura: queda como documento con dudas y se enseña su enlace.
func (l *Lector) leerPDF(ctx context.Context, empresa, direccion string, forma formato) (aviso.Documento, error) {
	d, err := l.Red.Obtener(ctx, direccion)
	if err != nil {
		return aviso.Documento{}, err
	}
	doc := aviso.Documento{Empresa: empresa, URL: direccion, Tipo: "pdf", SHA256: d.SHA256, Bytes: len(d.Datos), Titulo: "Cronograma en PDF"}
	if !strings.HasPrefix(string(d.Datos), "%PDF-") {
		return doc, fmt.Errorf("la dirección no entregó un PDF (tipo %q)", d.Tipo)
	}
	f, err := os.CreateTemp("", "corriente-*.pdf")
	if err != nil {
		return doc, err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(d.Datos)
	if errCierre := f.Close(); err == nil {
		err = errCierre
	}
	if err != nil {
		return doc, err
	}
	var res plantilla.Resultado
	if forma == formatoCentrosur {
		var palabras []pdf.Bloque
		if palabras, err = l.PDF.Palabras(ctx, f.Name()); err == nil {
			res, err = plantilla.LeerCentrosur(palabras)
		}
	} else {
		var bloques []pdf.Bloque
		if bloques, err = l.PDF.Bloques(ctx, f.Name()); err == nil {
			// Aunque la tabla no se entienda, el día sirve para no enseñar como
			// nuevo un cronograma que ya pasó.
			doc.Para = plantilla.UltimoDia(bloques)
			res, err = plantilla.Leer(bloques)
		}
	}
	if err != nil {
		doc.Dudas = append(doc.Dudas, "No se pudo leer la tabla del PDF.")
		return doc, nil
	}
	for _, x := range res.Filas {
		texto := privacidad.Limpiar(x.Sectores)
		canton, resto := l.Territorio.CantonEscrito(empresa, texto)
		if canton == "" && x.Zona != "" {
			canton, _ = l.Territorio.CantonEscrito(empresa, "cantón "+x.Zona)
		}
		doc.Cortes = append(doc.Cortes, aviso.Corte{
			Inicio: x.Inicio, Fin: x.Fin, Texto: texto, Sectores: sectores.Clasificar(resto),
			Motivo: l.motivo(empresa, x.Tipo), Provincia: x.Provincia, Canton: canton, Confianza: x.Confianza,
		})
	}
	if n := len(res.Pendientes); n > 0 {
		doc.Dudas = append(doc.Dudas, contar(n, "fila no se pudo leer con seguridad", "filas no se pudieron leer con seguridad"))
	}
	return doc, nil
}

var reCentrosur = regexp.MustCompile(`https?://[^"'\s<>&]+/SuspensionesProgramadas/[^"'\s<>&]+\.pdf`)

// centrosur busca los PDF diarios incrustados en la página de Cuenca.
func centrosur(ctx context.Context, l *Lector, f Fuente) ([]aviso.Documento, error) {
	d, err := l.Red.Obtener(ctx, f.URL)
	if err != nil {
		return nil, err
	}
	var docs []aviso.Documento
	var viejo aviso.Documento
	reciente := l.Ahora().AddDate(0, 0, -10)
	hallados := unicas(reCentrosur.FindAllString(string(d.Datos), -1))
	for _, dir := range hallados {
		dir = strings.Replace(dir, "http://", "https://", 1)
		if dia, ok := plantilla.FechaDelArchivo(path.Base(dir)); ok && dia.Before(reciente) {
			// La página deja puestos cronogramas de hace meses. No se abren, pero el
			// último dice desde cuándo la empresa no avisa.
			if dia.After(viejo.Publicado) && mismoSitio(dir, f.URL) {
				viejo = l.documento(f, dir, pagina.Pagina{Titulo: "Cronograma en PDF", Lineas: []string{path.Base(dir)}})
				viejo.Publicado = dia
			}
			continue
		}
		if !mismoSitio(dir, f.URL) {
			continue
		}
		doc, err := l.leerPDF(ctx, f.Empresa, dir, formatoCentrosur)
		if err != nil {
			return docs, err
		}
		docs = append(docs, doc)
	}
	if len(docs) == 0 && viejo.URL != "" {
		docs = append(docs, viejo)
	}
	return docs, nil
}

var reSinTrabajos = regexp.MustCompile(`no\s+(?:contamos|tenemos|existen|hay)\s+(?:con\s+)?(?:trabajos|mantenimientos|suspensiones)`)

// unidadCNEL lee la pestaña de una unidad de negocio: o dice que no hay
// trabajos, o enlaza un cronograma en PDF, o escribe el aviso.
func unidadCNEL(ctx context.Context, l *Lector, f Fuente) ([]aviso.Documento, error) {
	p, _, err := l.abrir(ctx, f.URL)
	if err != nil {
		return nil, err
	}
	var docs []aviso.Documento
	for _, dir := range pdfDe(p) {
		doc, err := l.leerPDF(ctx, f.Empresa, dir, formatoMinisterio)
		if err != nil {
			return docs, err
		}
		docs = append(docs, doc)
	}
	zona, err := l.zona(f.Empresa)
	if err != nil {
		return docs, err
	}
	if cortes, dudas := ficha.Leer(p.Lineas, zona); len(cortes)+len(dudas) > 0 {
		d := l.documento(f, f.URL, p)
		l.agregar(&d, cortes, dudas)
		docs = append(docs, d)
	}
	vigentes, err := l.Memoria.Vigentes(ctx, f.Nombre)
	if err != nil {
		return docs, err
	}
	if len(docs) == 0 && slices.Contains(vigentes, f.URL) {
		// Ayer había avisos escritos aquí y hoy no: quedan retirados.
		docs = append(docs, l.documento(f, f.URL, p))
	}
	if len(docs) == 0 && !reSinTrabajos.MatchString(sectores.Normalizar(strings.Join(p.Lineas, " "))) {
		return nil, errCambio
	}
	return docs, nil
}

func pdfDe(p pagina.Pagina) []string {
	var out []string
	for _, e := range p.Enlaces {
		if u, err := url.Parse(e.URL); err == nil && strings.HasSuffix(strings.ToLower(u.Path), ".pdf") &&
			!strings.Contains(sectores.Normalizar(e.Texto), "politica") {
			out = append(out, e.URL)
		}
	}
	return unicas(out)
}

// ministerio lee la página donde el Ministerio reúne los PDF de cada empresa.
func ministerio(ctx context.Context, l *Lector, f Fuente) ([]aviso.Documento, error) {
	enlaces, err := l.enlacesMinisterio(ctx, f.URL)
	if err != nil {
		return nil, err
	}
	if len(enlaces) == 0 {
		return nil, errCambio
	}
	var docs []aviso.Documento
	fallos := 0
	for _, e := range enlaces {
		if _, ok := l.Territorio.Empresa(e.Distribuidora); !ok {
			continue // centrales de generación: sus trabajos no son cortes al público
		}
		conocida, _, err := l.Memoria.Conocida(ctx, e.URL)
		if err != nil {
			return docs, err
		}
		if conocida || l.deOtroMes(e.URL) {
			continue // el Ministerio sube un archivo con otro nombre cada vez y deja los viejos
		}
		doc, err := l.leerPDF(ctx, e.Distribuidora, e.URL, formatoMinisterio)
		if err != nil {
			fallos++
			continue
		}
		docs = append(docs, doc)
	}
	if fallos > 0 {
		return docs, parcial([]string{contar(fallos, "PDF no se pudo abrir", "PDF no se pudieron abrir")})
	}
	return docs, nil
}

var reCarpeta = regexp.MustCompile(`/uploads/(\d{4})/(\d{2})/`)

// deOtroMes dice si el archivo se subió hace más de un mes. La carpeta lleva el
// año y el mes; el cronograma es para esos mismos días.
func (l *Lector) deOtroMes(direccion string) bool {
	m := reCarpeta.FindStringSubmatch(direccion)
	if m == nil {
		return false
	}
	subido, err := time.ParseInLocation("2006-01", m[1]+"-"+m[2], plantilla.ZonaEcuador)
	return err == nil && subido.AddDate(0, 2, 0).Before(l.Ahora())
}

func (l *Lector) enlacesMinisterio(ctx context.Context, indice string) ([]mae.Enlace, error) {
	base, err := url.Parse(indice)
	if err != nil {
		return nil, err
	}
	d, err := l.Red.Obtener(ctx, indice)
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
		// Página intermedia de CNEL: un nivel más, nunca más profundo.
		sub, err := l.Red.Obtener(ctx, e.URL)
		if err != nil {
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

// unPDF lee un archivo que siempre está en la misma dirección (Quito).
func unPDF(ctx context.Context, l *Lector, f Fuente) ([]aviso.Documento, error) {
	d, err := l.leerPDF(ctx, f.Empresa, f.URL, formatoMinisterio)
	if err != nil {
		return nil, err
	}
	return []aviso.Documento{d}, nil
}

func mismoSitio(a, b string) bool {
	x, errX := url.Parse(a)
	y, errY := url.Parse(b)
	return errX == nil && errY == nil && x.Host == y.Host
}

// ahora por defecto.
func ahora() time.Time { return time.Now() }
