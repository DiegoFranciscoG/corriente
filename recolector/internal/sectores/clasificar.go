package sectores

import (
	"regexp"
	"strings"
)

// Sector es una parte del texto de sectores. EsVia marca calles y avenidas:
// "calle Montalvo" en Ambato no es la parroquia Montalvo, así que las vías no
// se usan para ubicar el aviso en el mapa.
type Sector struct {
	Texto string
	EsVia bool
}

var (
	reVia = regexp.MustCompile(`^(?:calles?|av|avs|avda|avenidas?|via|vias|pasajes?|psje|intersecci[oó]n|panamericana|paso lateral|carretera|transversal)\b\.?`)
	// Palabras que vuelven a nombrar un lugar después de una lista de calles.
	reLugar = regexp.MustCompile(`^(?:sector(?:es)?|barrios?|bario|parroquias?|cant[oó]n|provincia|comunidad(?:es)?|comuna|recinto|urbanizacion|urb|ciudadelas?|cdla|lotizacion|conjunto|isla|zona|clientes|mirador|mercado|parque|plaza|terminal|hospital|escuela|colegio|unidad educativa|universidad|hacienda|granja|playa)\b`)
	// Detalles técnicos que las empresas mezclan con los sectores.
	reTecnico = regexp.MustCompile(`\b(?:desconexion|desconectara|seccionador|transformador(?:es)?|trafo|kva|voltios|alimentador|uso publico|propiedad privada|propiedad particular|persona particular|poste \d+)\b`)

	// "PISQUER ALTO 1 TRANSFORMADOR": el sector sirve, la cuenta de equipos no.
	reEquipos = regexp.MustCompile(`(?i)\s+\(?\d+\s+(?:transformador(?:es)?|usuarios?|clientes?|abonados?)\b.*$`)

	reTramo = regexp.MustCompile(`(?i)(\bentre\s+[^,;]+?)\s+y\s+`)

	reAdorno = regexp.MustCompile(`(?i)^(?:sectores\s+sin\s+servicio|clientes\s+del\s+sector|clientes\s+de(?:l| la)?|provincia\s*:\s*[^,;]+|sector(?:es)?)\s*:?\s*`)
)

// juntos reemplaza la "y" que no separa. Es un carácter que no aparece en avisos.
const juntos = "\u2060"

// Clasificar separa el texto en sectores y dice cuáles son calles. En una
// lista "CALLES QUITO, SUCRE, MONTALVO" todo lo que sigue a CALLES es calle
// hasta que aparezca otra palabra de lugar.
func Clasificar(texto string) []Sector {
	var out []Sector
	enCalles := false
	// "Bolívar entre Guayaquil y Quito" es un solo tramo: esa "y" no separa.
	texto = reTramo.ReplaceAllString(reAdorno.ReplaceAllString(strings.TrimSpace(texto), ""), "$1"+juntos)
	for _, s := range Separar(texto) {
		s = reEquipos.ReplaceAllString(strings.ReplaceAll(s, juntos, " y "), "")
		n := Normalizar(s)
		switch {
		case reVia.MatchString(n):
			enCalles = true
		case reLugar.MatchString(n):
			enCalles = false
		}
		if reTecnico.MatchString(n) {
			continue
		}
		s = strings.Trim(reAdorno.ReplaceAllString(s, ""), " .:;")
		if s == "" {
			continue
		}
		out = append(out, Sector{Texto: s, EsVia: enCalles})
	}
	return out
}

// Legible pasa a minúsculas los textos escritos enteros en mayúsculas y deja
// en mayúscula la inicial de cada nombre. Los textos normales no se tocan.
func Legible(s string) string {
	letras, altas := 0, 0
	for _, r := range s {
		if strings.ToUpper(string(r)) != strings.ToLower(string(r)) {
			letras++
			if string(r) == strings.ToUpper(string(r)) {
				altas++
			}
		}
	}
	if letras == 0 || altas*10 < letras*7 {
		return s
	}
	originales := strings.Fields(s)
	palabras := strings.Fields(strings.ToLower(s))
	for i, p := range palabras {
		limpia := strings.Trim(p, ".,;:()")
		switch {
		case limpia == "a" && i > 0 && !antesDeA[strings.ToLower(strings.Trim(palabras[i-1], ".,;:()"))]:
			palabras[i] = strings.ToUpper(p) // "Luis A Martínez": es una inicial
		case i > 0 && conector[limpia]:
		case siglas[limpia] || conCifra(p):
			palabras[i] = originales[i]
		default:
			palabras[i] = inicial(p)
		}
	}
	return strings.Join(palabras, " ")
}

// antesDeA son las palabras tras las que una "a" es preposición: "vía a Baños".
var antesDeA = map[string]bool{"via": true, "vía": true, "camino": true, "frente": true, "junto": true, "carretera": true, "voltios": true, "redes": true, "entrada": true, "ingreso": true, "hacia": true}

func conCifra(p string) bool { return strings.ContainsAny(p, "0123456789") }

// Frase deja solo la primera letra en mayúscula: sirve para los motivos. Si el
// motivo es el nombre de un lugar, conserva las mayúsculas del nombre.
func Frase(s string) string {
	l := Legible(s)
	if l == s || reLugar.MatchString(Normalizar(s)) {
		return l
	}
	originales := strings.Fields(s)
	palabras := strings.Fields(strings.ToLower(s))
	for i, p := range palabras {
		if siglas[strings.Trim(p, ".,;:()")] || conCifra(p) {
			palabras[i] = originales[i]
		}
	}
	palabras[0] = inicial(palabras[0])
	return strings.Join(palabras, " ")
}

var conector = map[string]bool{
	"de": true, "del": true, "la": true, "las": true, "los": true, "el": true, "y": true, "e": true, "a": true,
	"al": true, "en": true, "entre": true, "hasta": true, "desde": true, "con": true, "por": true, "para": true,
	"hacia": true, "que": true, "se": true, "un": true, "una": true,
}

var siglas = map[string]bool{
	"mv": true, "bv": true, "lst": true, "ptar": true, "gad": true, "ha": true, "cnel": true, "celec": true, "ep": true,
	"3f": true, "2f": true, "1f": true, "kv": true, "69kv": true,
}

func inicial(p string) string {
	r := []rune(p)
	for i := range r {
		alto := []rune(strings.ToUpper(string(r[i])))[0]
		if alto != r[i] {
			r[i] = alto
			return string(r)
		}
		if r[i] >= '0' && r[i] <= '9' {
			return p
		}
	}
	return p
}
