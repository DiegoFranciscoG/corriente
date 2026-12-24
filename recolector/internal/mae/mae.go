// Package mae descubre los PDF de mantenimientos en la página del Ministerio de
// Ambiente y Energía y en la página de unidades de negocio de CNEL EP.
package mae

import (
	"io"
	"net/url"
	"path"
	"strings"

	"golang.org/x/net/html"
)

// Enlace es un documento publicado por una distribuidora.
type Enlace struct {
	Distribuidora string `json:"distribuidora"`
	URL           string `json:"url"`
	// Pagina indica que el enlace lleva a otra página con más PDF (caso CNEL).
	Pagina bool `json:"pagina,omitempty"`
}

// reglas para reconocer la distribuidora por el nombre del archivo o del logo.
// El orden importa: las unidades de CNEL van antes que CNEL genérico.
var reglas = []struct {
	claves []string
	codigo string
}{
	{[]string{"guayas-los-rios", "guayas_los_rios"}, "CNEL-GLR"},
	{[]string{"guayaquil"}, "CNEL-GYE"},
	{[]string{"el-oro", "el_oro"}, "CNEL-ORO"},
	{[]string{"los-rios", "los_rios"}, "CNEL-LRS"},
	{[]string{"esmeraldas"}, "CNEL-ESM"},
	{[]string{"milagro"}, "CNEL-MIL"},
	{[]string{"manabi"}, "CNEL-MAN"},
	{[]string{"sucumbios"}, "CNEL-SUC"},
	{[]string{"santa-elena", "santa_elena"}, "CNEL-STE"},
	{[]string{"santo-domingo", "santo_domingo"}, "CNEL-STD"},
	{[]string{"bolivar"}, "CNEL-BOL"},
	{[]string{"cnel"}, "CNEL"},
	{[]string{"centrosur", "centro-sur", "centro_sur"}, "CENTROSUR"},
	{[]string{"eerssa", "regional-del-sur"}, "EERSSA"},
	{[]string{"eeasa", "ambato"}, "EEASA"},
	{[]string{"elepco", "cotopaxi"}, "ELEPCO"},
	{[]string{"eeq", "quito"}, "EEQ"},
	{[]string{"celec"}, "CELEC"},
}

// Inferir devuelve el código de distribuidora a partir de un nombre de archivo
// o URL, o "" si no lo reconoce.
func Inferir(s string) string {
	n := strings.ToLower(path.Base(s))
	for _, r := range reglas {
		for _, c := range r.claves {
			if strings.Contains(n, c) {
				return r.codigo
			}
		}
	}
	return ""
}

// Descubrir lee el HTML de la página del MAE (o de CNEL) y devuelve los
// enlaces a PDF y a páginas con más PDF. Cuando el archivo no dice de qué
// distribuidora es, se usa el último logo que apareció antes del enlace.
func Descubrir(r io.Reader, base *url.URL) ([]Enlace, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}
	var enlaces []Enlace
	vistos := map[string]bool{}
	ultimoLogo := ""
	dentroDeEnlace := 0

	var recorrer func(*html.Node)
	recorrer = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "img":
				if dentroDeEnlace == 0 {
					if d := Inferir(atributo(n, "src")); d != "" {
						ultimoLogo = d
					}
				}
			case "a":
				if e, ok := enlace(n, base, ultimoLogo); ok && !vistos[e.URL] {
					vistos[e.URL] = true
					enlaces = append(enlaces, e)
				}
				dentroDeEnlace++
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					recorrer(c)
				}
				dentroDeEnlace--
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			recorrer(c)
		}
	}
	recorrer(doc)
	return enlaces, nil
}

func enlace(n *html.Node, base *url.URL, logo string) (Enlace, bool) {
	href := strings.TrimSpace(atributo(n, "href"))
	if href == "" {
		return Enlace{}, false
	}
	u, err := base.Parse(href)
	if err != nil || u.Scheme != "https" || u.Host != base.Host {
		return Enlace{}, false // solo documentos del mismo sitio oficial
	}
	u.Fragment = ""
	esPDF := strings.HasSuffix(strings.ToLower(u.Path), ".pdf")
	esCNEL := strings.Contains(strings.ToLower(u.Path), "unidades-de-negocio-cnel")
	if !esPDF && !esCNEL {
		return Enlace{}, false
	}
	d := Inferir(u.Path)
	if d == "" || (d == "CNEL" && logo != "" && strings.HasPrefix(logo, "CNEL-")) {
		d = logo
	}
	if d == "" {
		d = "DESCONOCIDA"
	}
	return Enlace{Distribuidora: d, URL: u.String(), Pagina: esCNEL && !esPDF}, true
}

func atributo(n *html.Node, nombre string) string {
	for _, a := range n.Attr {
		if a.Key == nombre {
			return a.Val
		}
	}
	return ""
}
