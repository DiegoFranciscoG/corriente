// Package privacidad quita nombres de personas de los avisos. Las empresas
// escriben cosas como "para la propiedad del Sr. Fulano de Tal": ese nombre no
// ayuda a nadie a saber si le cortan la luz.
package privacidad

import (
	"regexp"
	"strings"
)

const (
	// Solo tratos que nunca nombran calles ni parroquias: "Dr. Guillermo Real"
	// es una calle del Puyo y "Dr. Miguel Egas" una parroquia de Otavalo.
	trato = `(?:sr|sra|srta|sres|señor|señora|señorita)`
	// Después de "propiedad de" sí es una persona, aunque lleve título.
	tratoDueno = `(?:sr|sra|srta|sres|señor|señora|señorita|ing|arq|dr|dra|lic|lcdo|lcda|abg|eco|don|doña)`
	// Un nombre son de una a cinco palabras; se corta en signos, en palabras de
	// lugar y en números.
	nombre = `(?:\s+(?:(?:de|del|la|los|y)\s+)*[\p{L}]{2,}){1,5}?`
	limite = `(?:\s*[,;:()–—.]|\s+-|\s+(?:en|sector|barrio|calle|vía|via|av|ubicad[oa]|parroquia|cantón|canton|comunidad)\b|\s*$|\s+\d)`
)

var (
	rePropiedad = regexp.MustCompile(`(?i)(?:\b(para|en|de)\s+)?(?:la\s+)?\bpropiedad\s+(?:privada\s+)?(?:perteneciente\s+(?:al?|a\s+la)\s+interesad[oa],?\s+)?(?:del?\s+(?:la\s+)?|de\s+los\s+)?` + tratoDueno + `\b\.?` + nombre + `(` + limite + `)`)
	reTrato     = regexp.MustCompile(`(?i)(?:\b(del|de\s+la|de\s+los|al|a\s+la|el|la)\s+)?\b` + trato + `\b\.?` + nombre + `(` + limite + `)`)
	reSobra     = regexp.MustCompile(`\s{2,}`)
)

// Limpiar devuelve el texto sin nombres de personas.
func Limpiar(s string) string {
	s = rePropiedad.ReplaceAllStringFunc(s, func(x string) string {
		m := rePropiedad.FindStringSubmatch(x)
		enlace := strings.ToLower(m[1])
		if enlace == "" && !strings.HasPrefix(s, x) {
			enlace = "en"
		}
		return enlace + " una propiedad particular" + m[2]
	})
	s = reTrato.ReplaceAllStringFunc(s, func(x string) string {
		m := reTrato.FindStringSubmatch(x)
		enlace := ""
		switch strings.ToLower(m[1])[:min(1, len(m[1]))] {
		case "d":
			enlace = "de "
		case "a":
			enlace = "a "
		}
		return enlace + "una persona particular" + m[2]
	})
	return strings.TrimSpace(reSobra.ReplaceAllString(s, " "))
}
