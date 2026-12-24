// Package pagina saca de una página web lo que sirve para leer un aviso: el
// título, la fecha de publicación, las líneas de texto y los enlaces. El texto
// de las tablas se descarta siempre: una de las empresas publica ahí nombres y
// números de cuenta de sus clientes, y esos datos no deben guardarse. De una
// tabla solo se miran los enlaces, que es como un calendario lleva a sus días.
package pagina

import (
	"io"
	"net/url"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Pagina es una página ya reducida a texto.
type Pagina struct {
	Titulo    string
	Publicado time.Time
	Lineas    []string
	Enlaces   []Enlace
	// Fechas guarda los atributos title con forma 2026-12-19, que algunos
	// calendarios usan para escribir la fecha completa.
	Fechas []string
	// Imagenes cuenta las imágenes dentro del contenido.
	Imagenes int
}

// Enlace es un vínculo con su texto. Linea es la posición en Lineas donde
// aparece, para poder leer lo que la página escribe justo debajo.
type Enlace struct {
	URL   string
	Texto string
	Linea int
}

var reFechaISO = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Leer interpreta el HTML. La base sirve para completar enlaces relativos.
func Leer(r io.Reader, base *url.URL) (Pagina, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return Pagina{}, err
	}
	p := Pagina{Publicado: publicado(doc)}
	if h := buscar(doc, func(n *html.Node) bool { return n.DataAtom == atom.H1 && texto(n) != "" }); h != nil {
		p.Titulo = texto(h)
	}
	raiz := contenido(doc)
	l := &lector{p: &p, base: base}
	l.recorrer(raiz)
	l.cortar()
	return p, nil
}

// contenido elige el bloque principal: el artículo si hay uno solo, si no main.
func contenido(doc *html.Node) *html.Node {
	var articulos []*html.Node
	recorrer(doc, func(n *html.Node) bool {
		if n.DataAtom == atom.Article {
			articulos = append(articulos, n)
			return false
		}
		return true
	})
	if len(articulos) == 1 {
		return articulos[0]
	}
	if m := buscar(doc, func(n *html.Node) bool { return n.DataAtom == atom.Main }); m != nil {
		return m
	}
	if b := buscar(doc, func(n *html.Node) bool { return n.DataAtom == atom.Body }); b != nil {
		return b
	}
	return doc
}

type lector struct {
	p      *Pagina
	base   *url.URL
	actual strings.Builder
}

func (l *lector) cortar() {
	if s := unEspacio(l.actual.String()); s != "" {
		l.p.Lineas = append(l.p.Lineas, s)
	}
	l.actual.Reset()
}

func (l *lector) recorrer(n *html.Node) {
	switch n.Type {
	case html.TextNode:
		l.actual.WriteString(n.Data)
		return
	case html.CommentNode:
		return
	case html.ElementNode:
		switch n.DataAtom {
		case atom.Script, atom.Style, atom.Noscript, atom.Nav, atom.Footer, atom.Aside, atom.Form, atom.Template, atom.Svg:
			l.cortar()
			return
		case atom.Table:
			l.cortar()
			recorrer(n, func(x *html.Node) bool {
				l.anotarEnlace(x)
				return true
			})
			return
		case atom.Iframe, atom.Embed:
			l.anotarEnlace(n)
			return
		case atom.Br:
			l.cortar()
			return
		case atom.Img:
			l.p.Imagenes++
			return
		case atom.A:
			l.anotarEnlace(n)
		}
		if t := Atributo(n, "title"); reFechaISO.MatchString(t) {
			l.p.Fechas = append(l.p.Fechas, t)
		}
	}
	bloque := n.Type == html.ElementNode && esBloque(n.DataAtom)
	if bloque {
		l.cortar()
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		l.recorrer(c)
	}
	if bloque {
		l.cortar()
	}
}

func (l *lector) anotarEnlace(n *html.Node) {
	var u string
	switch n.DataAtom {
	case atom.A:
		u = l.enlace(Atributo(n, "href"))
	case atom.Iframe, atom.Embed:
		u = l.enlace(Atributo(n, "src"))
	}
	if u != "" {
		l.p.Enlaces = append(l.p.Enlaces, Enlace{URL: u, Texto: texto(n), Linea: len(l.p.Lineas)})
	}
}

func (l *lector) enlace(href string) string {
	href = strings.TrimSpace(href)
	if href == "" || strings.HasPrefix(href, "#") {
		return ""
	}
	u, err := l.base.Parse(href)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host != l.base.Host {
		return "" // solo páginas del mismo sitio oficial
	}
	u.Scheme, u.Fragment = l.base.Scheme, ""
	return u.String()
}

func esBloque(a atom.Atom) bool {
	switch a {
	case atom.P, atom.Div, atom.Li, atom.Ul, atom.Ol, atom.Section, atom.Article, atom.Header, atom.Main,
		atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Blockquote, atom.Dl, atom.Dt, atom.Dd,
		atom.Figure, atom.Figcaption, atom.Hr, atom.Pre, atom.Time:
		return true
	}
	return false
}

// publicado busca la fecha que WordPress escribe en los metadatos.
func publicado(doc *html.Node) time.Time {
	var f time.Time
	recorrer(doc, func(n *html.Node) bool {
		if !f.IsZero() {
			return false
		}
		if n.DataAtom == atom.Meta && Atributo(n, "property") == "article:published_time" {
			if t, err := time.Parse(time.RFC3339, Atributo(n, "content")); err == nil {
				f = t
			}
		}
		return true
	})
	return f
}

func recorrer(n *html.Node, f func(*html.Node) bool) {
	if !f(n) {
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		recorrer(c, f)
	}
}

func buscar(n *html.Node, cumple func(*html.Node) bool) *html.Node {
	var hallado *html.Node
	recorrer(n, func(x *html.Node) bool {
		if hallado == nil && cumple(x) {
			hallado = x
		}
		return hallado == nil
	})
	return hallado
}

func texto(n *html.Node) string {
	var b strings.Builder
	recorrer(n, func(x *html.Node) bool {
		if x.Type == html.TextNode {
			b.WriteString(x.Data)
			b.WriteByte(' ')
		}
		return x.DataAtom != atom.Script && x.DataAtom != atom.Style
	})
	return unEspacio(b.String())
}

// Atributo devuelve el valor de un atributo, o "".
func Atributo(n *html.Node, nombre string) string {
	for _, a := range n.Attr {
		if a.Key == nombre {
			return a.Val
		}
	}
	return ""
}

func unEspacio(s string) string { return strings.Join(strings.Fields(s), " ") }
