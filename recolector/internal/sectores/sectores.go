// Package sectores separa y normaliza los nombres de sectores que vienen en
// texto libre en los avisos de las distribuidoras.
package sectores

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// separadores: coma, punto y coma, barra o guion con espacios, y la
// conjunción "y" como palabra suelta.
var separadores = regexp.MustCompile(`(?i)\s*[,;]\s*|\s+[/–-]\s+|\s+y\s+`)

var espacios = regexp.MustCompile(`\s+`)

// Separar divide el texto de sectores de un aviso en nombres individuales.
// Conserva la escritura original (con tildes y mayúsculas) y quita repetidos.
func Separar(texto string) []string {
	partes := partir(texto)
	vistos := make(map[string]bool, len(partes))
	salida := make([]string, 0, len(partes))
	for _, p := range partes {
		p = strings.Trim(espacios.ReplaceAllString(p, " "), " .:\t")
		if p == "" {
			continue
		}
		clave := Normalizar(p)
		if vistos[clave] {
			continue
		}
		vistos[clave] = true
		salida = append(salida, p)
	}
	return salida
}

// partir corta en los separadores, menos en los que están dentro de un
// paréntesis: "Granja Salinas (1 usuario, uso privado)" es un solo lugar.
func partir(texto string) []string {
	var partes []string
	inicio := 0
	for _, i := range separadores.FindAllStringIndex(texto, -1) {
		if antes := texto[:i[0]]; strings.Count(antes, "(") > strings.Count(antes, ")") && strings.Contains(texto[i[1]:], ")") {
			continue
		}
		partes = append(partes, texto[inicio:i[0]])
		inicio = i[1]
	}
	return append(partes, texto[inicio:])
}

// Normalizar devuelve el texto en minúsculas, sin tildes y con espacios
// simples. Es la misma regla que la función SQL normalizar().
func Normalizar(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	limpio, _, err := transform.String(t, s)
	if err != nil {
		limpio = s
	}
	return strings.TrimSpace(espacios.ReplaceAllString(strings.ToLower(limpio), " "))
}
