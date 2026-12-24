// Package privacidad quita nombres de personas de los avisos. Las empresas
// escriben cosas como "para la propiedad del Sr. Fulano de Tal": ese nombre no
// ayuda a nadie a saber si le cortan la luz.
package privacidad

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/sectores"
)

const (
	// Solo tratos que nunca nombran calles ni parroquias: "Dr. Guillermo Real"
	// es una calle del Puyo y "Dr. Miguel Egas" una parroquia de Otavalo.
	trato = `sres|srta|sra|sr|señorita|señores|señora|señor`
	// Después de "propiedad de" sí es una persona, aunque lleve título.
	tratoDueno = trato + `|ing|arq|dra|dr|lic|lcdo|lcda|abg|eco|don|doña`

	// Un nombre tiene a lo sumo estas palabras, sin contar "de", "del" o "la".
	maxPalabras = 6
)

var (
	// "propiedad del Sr. X", "domicilio de X", "propiedad perteneciente al
	// interesado, Sr. X". Hace falta "de" o un trato: "propiedad privada" sola no
	// nombra a nadie.
	reDueno = regexp.MustCompile(`(?i)(?:\b(para|en|de)\s+)?(?:(?:la|el|una?)\s+)?\b(propiedad|predio|domicilio|vivienda|terreno|residencia|inmueble)\s+` +
		`(?:(?:privad[oa]|particular)\s+)?(?:perteneciente\s+(?:al?|a\s+la)\s+interesad[oa]\P{L}+)?(del?\s+(?:la\s+|los\s+|las\s+)?)?(?:(` + tratoDueno + `)(?:\P{L}+|$))?`)
	reTrato = regexp.MustCompile(`(?i)(?:\b(del|de\s+la|de\s+los|al|a\s+la|el|la|los)\s+)?\b(` + trato + `)(?:\.\s*|\s+)`)
	// "a nombre de X", "solicitante: X".
	reSolicita = regexp.MustCompile(`(?i)\b(?:a\s+nombre\s+de|solicitante|interesad[oa]|beneficiari[oa]|solicitado\s+por)\s*:?\s+`)

	reSobra = regexp.MustCompile(`\s{2,}`)

	conectores = []string{"de", "del", "la", "las", "los", "y", "e"}
	// Palabras que ya no son parte del nombre: empieza un lugar u otra frase.
	paran = []string{
		"a", "al", "en", "con", "por", "para", "desde", "hasta", "entre", "hacia", "junto", "frente", "se", "que", "quien", "su", "sus",
		"sector", "sectores", "barrio", "barrios", "calle", "calles", "via", "vias", "av", "avenida", "ubicado", "ubicada", "parroquia",
		"canton", "provincia", "comunidad", "ciudadela", "cdla", "urbanizacion", "conjunto", "recinto", "km", "poste", "transformador",
		"solicitante", "interesado", "interesada", "sr", "sra", "srta", "sres", "senor", "senora", "senorita",
	}
	// Dueños que no son personas: su nombre sí ayuda a ubicar el corte.
	entidades = []string{
		"empresa", "compania", "cia", "corporacion", "consorcio", "cooperativa", "asociacion", "fundacion", "gad", "gobierno", "municipio",
		"municipalidad", "prefectura", "ministerio", "estado", "junta", "liga", "club", "hacienda", "finca", "granja", "floricola",
		"iglesia", "diocesis", "escuela", "colegio", "unidad", "universidad", "instituto", "hospital", "centro", "banco", "hotel", "hosteria",
		"interes", "camal", "mercado", "estadio", "cementerio", "cnel", "celec", "eeq", "emelnorte", "elecgalapagos",
	}
	// "Nuestra Señora del Carmen" y "Señor de los Milagros" son barrios.
	santos = []string{"nuestra", "nuestro"}
)

// Limpiar devuelve el texto sin nombres de personas. Ante la duda, borra: es
// preferible perder una palabra del motivo que publicar un nombre.
func Limpiar(s string) string {
	s = reemplazar(s, reDueno, func(m []string, antes, sigue string) (string, bool) {
		if m[3] == "" && m[4] == "" {
			return "", false
		}
		if m[4] == "" && slices.Contains(entidades, primera(sigue)) {
			return "", false
		}
		enlace := strings.ToLower(m[1])
		if enlace == "" && strings.TrimSpace(antes) != "" {
			enlace = "en"
		}
		return strings.TrimSpace(enlace + " una propiedad particular"), true
	})
	s = reemplazar(s, reTrato, func(m []string, antes, sigue string) (string, bool) {
		if escrito := sectores.Normalizar(m[2]); strings.HasPrefix(escrito, "sen") {
			if slices.Contains(santos, ultima(antes)) || slices.Contains(conectores, primera(sigue)) {
				return "", false
			}
		}
		enlace := ""
		switch e := strings.ToLower(m[1]); {
		case strings.HasPrefix(e, "d"):
			enlace = "de "
		case strings.HasPrefix(e, "a"):
			enlace = "a "
		}
		return enlace + "una persona particular", true
	})
	s = reemplazar(s, reSolicita, func(m []string, _, sigue string) (string, bool) {
		if slices.Contains(entidades, primera(sigue)) {
			return "", false
		}
		if strings.HasPrefix(sectores.Normalizar(m[0]), "a nombre") {
			return "a nombre de una persona particular", true
		}
		return strings.TrimRight(m[0], " \t") + " una persona particular", true
	})
	return strings.TrimSpace(reSobra.ReplaceAllString(s, " "))
}

// reemplazar busca cada inicio y borra también el nombre que lo sigue. nuevo
// recibe los grupos, lo que va antes y lo que sigue, y dice con qué cambiarlo.
func reemplazar(s string, re *regexp.Regexp, nuevo func(m []string, antes, sigue string) (string, bool)) string {
	var b strings.Builder
	for {
		i := re.FindStringSubmatchIndex(s)
		if i == nil {
			break
		}
		m := make([]string, len(i)/2)
		for g := range m {
			if i[2*g] >= 0 {
				m[g] = s[i[2*g]:i[2*g+1]]
			}
		}
		n := largoNombre(s[i[1]:])
		texto, cambia := "", false
		if n > 0 {
			texto, cambia = nuevo(m, b.String()+s[:i[0]], s[i[1]:])
		}
		if !cambia {
			b.WriteString(s[:i[1]])
			s = s[i[1]:]
			continue
		}
		b.WriteString(s[:i[0]])
		b.WriteString(texto)
		s = s[i[1]+n:]
		if r, _ := utf8.DecodeRuneInString(s); unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteByte(' ')
		}
	}
	b.WriteString(s)
	return b.String()
}

// largoNombre dice cuántos bytes del inicio de s son un nombre de persona. Se
// corta en cualquier signo, en números y en las palabras que ya son otra cosa.
func largoNombre(s string) int {
	fin, palabras := 0, 0
	for i := 0; palabras < maxPalabras; {
		p := palabra(s[i:])
		if p == "" {
			break
		}
		n := sectores.Normalizar(p)
		if slices.Contains(paran, n) && !esInicial(p, s[i+len(p):]) {
			break
		}
		i += len(p)
		if !slices.Contains(conectores, n) {
			palabras++
			if esInicial(p, s[i:]) {
				i++ // el punto de "Juan A. Pérez"
			}
			fin = i
		}
		j := i + len(s[i:]) - len(strings.TrimLeftFunc(s[i:], unicode.IsSpace))
		if j == i && s[i-1] != '.' {
			break
		}
		i = j
	}
	return fin
}

func esInicial(p, resto string) bool {
	return utf8.RuneCountInString(p) == 1 && strings.HasPrefix(resto, ".")
}

// palabra devuelve las letras con las que empieza s, con apóstrofos.
func palabra(s string) string {
	for i, r := range s {
		if !unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r) && (i == 0 || (r != '\'' && r != '’')) {
			return s[:i]
		}
	}
	return s
}

func primera(s string) string { return sectores.Normalizar(palabra(s)) }

func ultima(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return ""
	}
	return sectores.Normalizar(f[len(f)-1])
}
