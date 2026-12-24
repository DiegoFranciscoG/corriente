// Package ficha lee los avisos que las empresas escriben como texto, con
// campos del tipo "Fecha:", "Horario:" y "Sectores:". Cada empresa los escribe
// distinto y a veces una misma página trae varios cortes.
package ficha

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/sectores"
)

// Corte es un corte anunciado, con hora de inicio y fin en la zona de la empresa.
type Corte struct {
	Inicio   time.Time
	Fin      time.Time
	Sectores string
	Motivo   string
}

// Duda es un bloque que parece un aviso pero no se pudo leer con seguridad.
type Duda struct {
	Texto  string
	Motivo string
}

type campo int

const (
	ninguno campo = iota
	fecha
	hora
	sector
	instituciones
	motivo
)

const etiquetas = `fechas?|horas?|horarios?|sector(?:es)?(?:\s+afectad[oa]s?)?|calles|instituci(?:ones|[oó]n)\s+afectadas?|trabajos?\s+a\s+(?:realizar|ejecutar)|motivos?`

var (
	reEtiqueta = regexp.MustCompile(`(?i)^[^\p{L}\d]*(` + etiquetas + `)\s*:\s*(.*)$`)
	// Etiquetas que aparecen a media línea y empiezan un campo nuevo. "SECTOR:"
	// en singular no está: hay avisos con "CANTÓN: X, SECTOR: Y" dentro del campo.
	reMedia = regexp.MustCompile(`(?i)\s+((?:fechas?|horas?|horarios?|sectores(?:\s+afectados)?|instituciones\s+afectadas|trabajos?\s+a\s+realizar|motivo)\s*:)`)

	// Hay avisos sin "Fecha:": la línea empieza con el día de la semana. La fecha
	// de publicación no lo lleva, así que no se confunden.
	reDiaSuelto = regexp.MustCompile(`(?i)^[^\p{L}\d]*((?:lunes|martes|mi[eé]rcoles|jueves|viernes|s[aá]bado|domingo)\s*,?\s*\d{1,2}\s*(?:de|/|-).*\d{4}.*)$`)

	reCierre = regexp.MustCompile(`(?i)^(?:pedimos disculpas|agradecemos|direcci[oó]n de |disculpe|lamentamos|deja una respuesta|comparte)`)
	reTitulo = regexp.MustCompile(`(?i)^(?:suspensi[oó]n\s+(?:de\s+)?(?:l\s+)?servicio\s+(?:el[eé]ctrico|de energ[ií]a(?: el[eé]ctrica)?)?\s*(?:por\s+)?)`)
)

// Leer convierte las líneas de una página en cortes. La zona es la hora local
// de la empresa: Galápagos va una hora atrás del continente.
func Leer(lineas []string, zona *time.Location) ([]Corte, []Duda) {
	l := lector{zona: zona}
	for _, linea := range lineas {
		for _, parte := range strings.Split(reMedia.ReplaceAllString(linea, "\n$1"), "\n") {
			l.linea(strings.TrimSpace(parte))
		}
	}
	l.emitir()
	return l.cortes, l.dudas
}

type bloque struct {
	fecha, hora, sectores, motivo string
	previo                        string // motivo del corte anterior del mismo día
}

type lector struct {
	zona   *time.Location
	b      bloque
	ultimo campo
	titulo string
	cortes []Corte
	dudas  []Duda
}

func (l *lector) linea(s string) {
	if s == "" {
		return
	}
	if reCierre.MatchString(s) {
		l.ultimo = ninguno
		return
	}
	m := reEtiqueta.FindStringSubmatch(s)
	if m == nil {
		if d := reDiaSuelto.FindStringSubmatch(s); d != nil {
			m = []string{s, "fecha", d[1]}
		} else if l.b.fecha != "" && reSoloHora.MatchString(s) {
			m = []string{s, "hora", s}
		} else {
			l.suelta(s)
			return
		}
	}
	valor := strings.TrimSpace(m[2])
	switch c := tipo(m[1]); c {
	case fecha:
		if l.b.fecha != "" {
			l.emitir()
			l.b = bloque{}
		}
		l.b.fecha, l.ultimo = valor, fecha
		// "Fecha: 2 de octubre de 2026 De 08H30 a 11H30" trae la hora pegada.
		if h := reHoras.FindString(valor); h != "" {
			l.b.hora = valor[strings.Index(valor, h):]
		}
	case hora:
		if l.b.hora != "" {
			// Otra hora bajo la misma fecha: es otro corte.
			l.emitir()
			l.b = bloque{fecha: l.b.fecha, previo: primero(l.b.motivo, l.b.previo)}
		}
		l.b.hora, l.ultimo = valor, hora
	case sector:
		if strings.HasPrefix(sectores.Normalizar(m[1]), "calles") {
			valor = "Calles " + valor // así se sabe que lo que sigue son vías
		}
		l.b.sectores, l.ultimo = juntar(l.b.sectores, valor), sector
	case motivo:
		if l.b.fecha == "" {
			l.titulo = valor // encabezado de grupo, antes de la primera fecha
			return
		}
		l.b.motivo, l.ultimo = valor, motivo
	default:
		l.ultimo = c
	}
}

// suelta recibe una línea sin etiqueta. Qué significa depende de lo anterior.
func (l *lector) suelta(s string) {
	switch {
	case l.b.fecha == "":
		if t := strings.TrimSpace(reTitulo.ReplaceAllString(s, "")); t != "" && reTitulo.MatchString(s) {
			l.titulo = t
		}
	case l.b.hora == "" && reHoras.MatchString(s):
		l.b.hora, l.ultimo = s, hora
	case l.ultimo == sector && l.b.sectores == "":
		l.b.sectores = s
	case (l.ultimo == sector || l.ultimo == instituciones) && l.b.motivo == "":
		l.b.motivo = s
	}
}

func tipo(etiqueta string) campo {
	n := sectores.Normalizar(etiqueta)
	switch {
	case strings.HasPrefix(n, "fecha"):
		return fecha
	case strings.HasPrefix(n, "hora"):
		return hora
	case strings.HasPrefix(n, "sector"), strings.HasPrefix(n, "calles"):
		return sector
	case strings.HasPrefix(n, "institucion"):
		return instituciones
	}
	return motivo
}

func (l *lector) emitir() {
	b := l.b
	if b.fecha == "" {
		return
	}
	b.motivo = primero(b.motivo, b.previo, l.titulo)
	resumen := unir(b.fecha, b.hora, b.sectores)
	fechas, err := Fechas(b.fecha, l.zona)
	if err != nil {
		l.dudas = append(l.dudas, Duda{resumen, err.Error()})
		return
	}
	rangos, err := Rangos(b.hora)
	if err != nil {
		l.dudas = append(l.dudas, Duda{resumen, err.Error()})
		return
	}
	for _, f := range fechas {
		for _, r := range rangos {
			ini, fin := r.En(f)
			l.cortes = append(l.cortes, Corte{Inicio: ini, Fin: fin, Sectores: limpiar(b.sectores), Motivo: limpiar(b.motivo)})
		}
	}
}

func primero(opciones ...string) string {
	for _, o := range opciones {
		if o != "" {
			return o
		}
	}
	return ""
}

func juntar(a, b string) string {
	if a == "" {
		return b
	}
	return a + "; " + b
}

func unir(partes ...string) string {
	return strings.Join(strings.Fields(strings.Join(partes, " ")), " ")
}

func limpiar(s string) string {
	// Algunas empresas escriben con dibujos: relojes, alfileres, señales. Las
	// comillas también sobran, y a veces falta la que cierra.
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`"“”«»`, r) || r != '°' && unicode.In(r, unicode.So, unicode.Sk, unicode.Cf, unicode.Mn) {
			return -1
		}
		return r
	}, norm.NFC.String(s))
	return strings.Trim(strings.Join(strings.Fields(s), " "), " .,;:")
}

// --- Fechas ---

const listaMeses = `enero|febrero|marzo|abril|mayo|junio|julio|agosto|sep?tiembre|octubre|noviembre|diciembre`

var (
	meses = map[string]time.Month{
		"enero": time.January, "febrero": time.February, "marzo": time.March, "abril": time.April,
		"mayo": time.May, "junio": time.June, "julio": time.July, "agosto": time.August,
		"septiembre": time.September, "setiembre": time.September, "octubre": time.October,
		"noviembre": time.November, "diciembre": time.December,
	}
	dias = map[string]time.Weekday{
		"domingo": time.Sunday, "lunes": time.Monday, "martes": time.Tuesday, "miercoles": time.Wednesday,
		"jueves": time.Thursday, "viernes": time.Friday, "sabado": time.Saturday,
	}
	reDia   = regexp.MustCompile(`\b(domingo|lunes|martes|miercoles|jueves|viernes|sabado)\b\s*,?\s*`)
	reRango = regexp.MustCompile(`(\d{1,2})\s+al\s+(\d{1,2})\s*(?:de|-|/)\s*(` + listaMeses + `)\s*(?:del?|-|/|,)?\s*(\d{4})`)
	reLista = regexp.MustCompile(`((?:\d{1,2}\s*(?:,|y|e)\s*)*\d{1,2})\s*(?:de|-|/)\s*(` + listaMeses + `)\s*(?:del?|-|/|,)?\s*(\d{4})`)
	reNum   = regexp.MustCompile(`\d{1,2}`)
	reCifra = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})/(\d{4})\b`)
)

// Fechas interpreta "sábado 19 de diciembre de 2026", "26 - diciembre - 2026",
// "21 y 22 de diciembre de 2026" o "del 21 al 23 de diciembre de 2026".
func Fechas(s string, zona *time.Location) ([]time.Time, error) {
	n := sectores.Normalizar(s)
	diasEscritos := reDia.FindAllStringSubmatch(n, -1)
	n = reDia.ReplaceAllString(n, "")

	var out []time.Time
	if m := reRango.FindStringSubmatch(n); m != nil {
		desde, _ := strconv.Atoi(m[1])
		hasta, _ := strconv.Atoi(m[2])
		if hasta < desde || hasta-desde > 7 {
			return nil, fmt.Errorf("el rango de fechas no se entiende: %q", s)
		}
		for d := desde; d <= hasta; d++ {
			f, err := armar(d, m[3], m[4], zona)
			if err != nil {
				return nil, err
			}
			out = append(out, f)
		}
		return out, nil
	}
	m := reLista.FindStringSubmatch(n)
	if m == nil {
		m = enCifras(n)
	}
	if m == nil {
		return nil, fmt.Errorf("la fecha no se entiende: %q", s)
	}
	for _, d := range reNum.FindAllString(m[1], -1) {
		dia, _ := strconv.Atoi(d)
		f, err := armar(dia, m[2], m[3], zona)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	// Si escriben el día de la semana y no calza con la fecha, la empresa se
	// equivocó en uno de los dos. Mejor no adivinar cuál.
	if len(diasEscritos) == 1 && len(out) == 1 && out[0].Weekday() != dias[diasEscritos[0][1]] {
		return nil, fmt.Errorf("el día de la semana no calza con la fecha: %q", s)
	}
	return out, nil
}

// enCifras traduce "14/08/2026" a la forma de reLista: día, mes escrito y año.
func enCifras(n string) []string {
	m := reCifra.FindStringSubmatch(n)
	if m == nil {
		return nil
	}
	mes, _ := strconv.Atoi(m[2])
	for nombre, v := range meses {
		if int(v) == mes {
			return []string{m[0], m[1], nombre, m[3]}
		}
	}
	return nil
}

func armar(dia int, mes, anio string, zona *time.Location) (time.Time, error) {
	a, _ := strconv.Atoi(anio)
	f := time.Date(a, meses[mes], dia, 0, 0, 0, 0, zona)
	if dia < 1 || f.Day() != dia || a < 2020 || a > 2100 {
		return time.Time{}, fmt.Errorf("la fecha %d de %s de %s no existe", dia, mes, anio)
	}
	return f, nil
}

// --- Horas ---

// Rango es un horario "de 07H30 a 14H00", en minutos desde la medianoche.
type Rango struct{ Desde, Hasta int }

const unaHora = `(\d{1,2})\s*(?:[:hH.]\s*(\d{2}))?\s*([aApP]\.?\s?[mM]\.?)?`

var reHoras = regexp.MustCompile(`(?i)` + unaHora + `\s*(?:horas?|hrs?\.?)?\s*(?:a|al|hasta(?:\s+las)?|-|–|—)\s*(?:las\s+)?` + unaHora)

// reSoloHora es una línea que no dice nada más: "De 02H00 a 04H00".
var reSoloHora = regexp.MustCompile(`(?i)^[^\p{L}\d]*(?:de\s+)?` + unaHora + `\s*(?:a|-|–)\s*` + unaHora + `[\s.]*$`)

// Rangos encuentra todos los horarios de un texto.
func Rangos(s string) ([]Rango, error) {
	var out []Rango
	for _, m := range reHoras.FindAllStringSubmatch(s, -1) {
		if m[2] == "" && m[3] == "" && m[5] == "" && m[6] == "" {
			continue // "10 a 12" suelto no es seguro que sea una hora
		}
		sufijo1, sufijo2 := m[3], m[6]
		if sufijo1 == "" {
			sufijo1 = sufijo2 // "3:00 a 6:00 am"
		}
		desde, ok1 := minutos(m[1], m[2], sufijo1)
		hasta, ok2 := minutos(m[4], m[5], sufijo2)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("la hora no existe: %q", m[0])
		}
		out = append(out, Rango{desde, hasta})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("el aviso no dice la hora")
	}
	return out, nil
}

func minutos(h, m, sufijo string) (int, bool) {
	hh, _ := strconv.Atoi(h)
	mm := 0
	if m != "" {
		mm, _ = strconv.Atoi(m)
	}
	if sufijo != "" {
		if hh < 1 || hh > 12 {
			return 0, false
		}
		hh %= 12
		if strings.ContainsAny(sufijo, "pP") {
			hh += 12
		}
	}
	return hh*60 + mm, hh <= 24 && mm <= 59 && hh*60+mm <= 24*60
}

// En aplica el rango a un día. Si el fin no es posterior al inicio, el corte
// cruza la medianoche.
func (r Rango) En(dia time.Time) (time.Time, time.Time) {
	y, m, d := dia.Date()
	ini := time.Date(y, m, d, 0, r.Desde, 0, 0, dia.Location())
	fin := time.Date(y, m, d, 0, r.Hasta, 0, 0, dia.Location())
	if !fin.After(ini) {
		fin = fin.AddDate(0, 0, 1)
	}
	return ini, fin
}
