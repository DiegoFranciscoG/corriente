// Package plantilla lee los PDF de mantenimientos que publica el Ministerio de
// Ambiente y Energía. Todos comparten cuatro columnas: ZONA DE MANTENIMIENTO,
// SECTORES, TIPO DE TRABAJO y HORARIO, con la fecha como título y la provincia
// como fila separadora.
//
// En el texto plano del PDF las celdas de varias líneas quedan mezcladas,
// porque cada celda está centrada en vertical. Por eso el lector trabaja con
// bloques posicionados (pdftotext -bbox-layout): las celdas de una misma fila
// se solapan en vertical y las de filas distintas no. Las filas que no se
// pueden armar con seguridad no se descartan: quedan pendientes de revisión.
package plantilla

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/pdf"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/sectores"
)

const (
	colZona = iota
	colSectores
	colTipo
	colHorario
	numColumnas
)

// UmbralConfianza: por debajo de este valor una fila no se publica como aviso.
const UmbralConfianza = 0.7

// Fila es una fila de la tabla, tal como se pudo leer.
type Fila struct {
	Pagina    int       `json:"pagina"`
	Provincia string    `json:"provincia,omitempty"`
	Zona      string    `json:"zona,omitempty"`
	Sectores  string    `json:"sectores"`
	Tipo      string    `json:"tipo,omitempty"`
	Horario   string    `json:"horario,omitempty"`
	Inicio    time.Time `json:"inicio,omitzero"`
	Fin       time.Time `json:"fin,omitzero"`
	Confianza float64   `json:"confianza"`
	Motivos   []string  `json:"motivos,omitempty"`
}

// ListaSectores devuelve los sectores separados.
func (f Fila) ListaSectores() []string { return sectores.Separar(f.Sectores) }

// Resultado agrupa las filas listas y las que necesitan revisión.
type Resultado struct {
	Filas      []Fila `json:"filas"`
	Pendientes []Fila `json:"pendientes"`
}

var (
	reFecha = regexp.MustCompile(`(?i)(?:lunes|martes|mi[eé]rcoles|jueves|viernes|s[aá]bado|domingo)?\s*,?\s*(\d{1,2})\s+de\s+([a-záéíóú]+)\s+(?:de|del)\s+(\d{4})`)
	reHora  = regexp.MustCompile(`(\d{1,2})\s*[:hH]\s*(\d{2})\s*(?:a|al|hasta|-|–)\s*(\d{1,2})\s*[:hH]\s*(\d{2})`)
)

var meses = map[string]time.Month{
	"enero": time.January, "febrero": time.February, "marzo": time.March,
	"abril": time.April, "mayo": time.May, "junio": time.June, "julio": time.July,
	"agosto": time.August, "septiembre": time.September, "setiembre": time.September,
	"octubre": time.October, "noviembre": time.November, "diciembre": time.December,
}

var provincias = map[string]bool{}

func init() {
	for _, p := range []string{
		"azuay", "bolivar", "canar", "carchi", "chimborazo", "cotopaxi", "el oro",
		"esmeraldas", "galapagos", "guayas", "imbabura", "loja", "los rios", "manabi",
		"morona santiago", "napo", "orellana", "pastaza", "pichincha", "santa elena",
		"santo domingo de los tsachilas", "santo domingo", "sucumbios", "tungurahua",
		"zamora chinchipe",
	} {
		provincias[p] = true
	}
}

// EsProvincia indica si el texto es el nombre de una provincia del Ecuador.
func EsProvincia(s string) bool { return provincias[strings.Trim(sectores.Normalizar(s), " :.")] }

// ZonaEcuador es la hora oficial de Ecuador continental (UTC-5, sin horario de verano).
var ZonaEcuador = func() *time.Location {
	if loc, err := time.LoadLocation("America/Guayaquil"); err == nil {
		return loc
	}
	return time.FixedZone("ECT", -5*3600)
}()

// Leer interpreta los bloques de un PDF con la plantilla del MAE.
func Leer(bloques []pdf.Bloque) (Resultado, error) {
	l := lector{columnas: [numColumnas]float64{-1, -1, -1, -1}}
	l.res = Resultado{Filas: []Fila{}, Pendientes: []Fila{}}
	for _, grupo := range agrupar(bloques) {
		l.procesar(grupo)
	}
	if !l.vioEncabezado {
		return Resultado{}, fmt.Errorf("no se encontró el encabezado de la plantilla (SECTORES / HORARIO)")
	}
	return l.res, nil
}

// agrupar junta los bloques que se solapan en vertical dentro de cada página:
// son las celdas de una misma fila.
func agrupar(bloques []pdf.Bloque) [][]pdf.Bloque {
	ordenados := append([]pdf.Bloque(nil), bloques...)
	sort.SliceStable(ordenados, func(i, j int) bool {
		if ordenados[i].Pagina != ordenados[j].Pagina {
			return ordenados[i].Pagina < ordenados[j].Pagina
		}
		return ordenados[i].Y0 < ordenados[j].Y0
	})
	const holgura = 1.0
	var grupos [][]pdf.Bloque
	var yMax float64
	for i, b := range ordenados {
		nuevo := i == 0 || b.Pagina != ordenados[i-1].Pagina || b.Y0 >= yMax-holgura
		if nuevo {
			grupos = append(grupos, []pdf.Bloque{b})
			yMax = b.Y1
			continue
		}
		g := &grupos[len(grupos)-1]
		*g = append(*g, b)
		if b.Y1 > yMax {
			yMax = b.Y1
		}
	}
	for _, g := range grupos {
		sort.SliceStable(g, func(i, j int) bool { return g[i].X0 < g[j].X0 })
	}
	return grupos
}

type lector struct {
	res           Resultado
	columnas      [numColumnas]float64
	vioEncabezado bool
	fecha         time.Time
	provincia     string
}

func (l *lector) procesar(grupo []pdf.Bloque) {
	texto := textoDe(grupo)
	if strings.TrimSpace(texto) == "" {
		return
	}
	if l.esEncabezado(grupo) {
		return
	}
	if len(grupo) == 1 {
		if f, ok := fechaDe(texto); ok && !reHora.MatchString(texto) {
			l.fecha = f
			return
		}
		if EsProvincia(texto) {
			l.provincia = strings.TrimSpace(texto)
			return
		}
	}
	if !l.vioEncabezado {
		return
	}
	l.fila(grupo)
}

func textoDe(grupo []pdf.Bloque) string {
	partes := make([]string, 0, len(grupo))
	for _, b := range grupo {
		partes = append(partes, b.Texto)
	}
	return strings.Join(partes, " ")
}

// esEncabezado detecta la fila de títulos y guarda dónde empieza cada columna.
func (l *lector) esEncabezado(grupo []pdf.Bloque) bool {
	var cols [numColumnas]float64
	for i := range cols {
		cols[i] = -1
	}
	for _, b := range grupo {
		n := sectores.Normalizar(b.Texto)
		switch {
		case strings.HasPrefix(n, "zona"):
			cols[colZona] = b.X0
		case n == "sectores" || n == "sector" || n == "sectores afectados":
			cols[colSectores] = b.X0
		case strings.HasPrefix(n, "tipo") || strings.Contains(n, "trabajo"):
			cols[colTipo] = b.X0
		case strings.HasPrefix(n, "horario") || n == "hora":
			cols[colHorario] = b.X0
		}
	}
	if cols[colSectores] < 0 || cols[colHorario] < 0 {
		return false
	}
	if cols[colZona] < 0 {
		cols[colZona] = 0
	}
	if cols[colTipo] < 0 {
		cols[colTipo] = (cols[colSectores] + cols[colHorario]) / 2
	}
	l.columnas = cols
	l.vioEncabezado = true
	return true
}

func (l *lector) columnaDe(x float64) int {
	const tolerancia = 4.0
	col := colZona
	for c := colSectores; c < numColumnas; c++ {
		if l.columnas[c] >= 0 && x+tolerancia >= l.columnas[c] {
			col = c
		}
	}
	return col
}

func (l *lector) fila(grupo []pdf.Bloque) {
	var celdas [numColumnas][]string
	var horas []string
	for _, b := range grupo {
		horas = append(horas, reHora.FindAllString(b.Texto, -1)...)
		resto := strings.TrimSpace(reHora.ReplaceAllString(b.Texto, " "))
		resto = strings.TrimSpace(strings.TrimPrefix(resto, "de "))
		if resto == "" || strings.EqualFold(resto, "de") {
			continue
		}
		c := l.columnaDe(b.X0)
		if c == colHorario {
			continue // texto suelto en la columna de horario sin horas
		}
		celdas[c] = append(celdas[c], resto)
	}

	f := Fila{
		Pagina:    grupo[0].Pagina,
		Provincia: l.provincia,
		Zona:      unir(celdas[colZona]),
		Sectores:  unir(celdas[colSectores]),
		Tipo:      unir(celdas[colTipo]),
		Confianza: 1,
	}
	horas = unicos(horas)

	if f.Sectores == "" {
		f.Sectores = f.Zona
		f.Confianza -= 0.2
		f.Motivos = append(f.Motivos, "sin columna de sectores; se usó la zona")
	}
	if f.Sectores == "" {
		return
	}
	if f.Zona == "" {
		f.Confianza -= 0.1
		f.Motivos = append(f.Motivos, "sin zona")
	}
	if f.Tipo == "" {
		f.Confianza -= 0.1
		f.Motivos = append(f.Motivos, "sin tipo de trabajo")
	}
	if len(horas) > 1 {
		f.Confianza -= 0.4
		f.Motivos = append(f.Motivos, "varios horarios en la misma fila: "+strings.Join(horas, "; "))
	}
	switch {
	case len(horas) == 0:
		f.Confianza = 0
		f.Motivos = append(f.Motivos, "sin horario")
	case l.fecha.IsZero():
		f.Horario = horas[0]
		f.Confianza = 0
		f.Motivos = append(f.Motivos, "sin fecha en el documento")
	default:
		f.Horario = horas[0]
		ini, fin, err := Rango(l.fecha, horas[0])
		if err != nil {
			f.Confianza = 0
			f.Motivos = append(f.Motivos, err.Error())
		} else {
			f.Inicio, f.Fin = ini, fin
		}
	}
	if f.Confianza < 0 {
		f.Confianza = 0
	}
	f.Confianza = float64(int(f.Confianza*100+0.5)) / 100
	if f.Confianza >= UmbralConfianza {
		l.res.Filas = append(l.res.Filas, f)
	} else {
		l.res.Pendientes = append(l.res.Pendientes, f)
	}
}

func fechaDe(s string) (time.Time, bool) {
	m := reFecha.FindStringSubmatch(s)
	if m == nil {
		return time.Time{}, false
	}
	dia, _ := strconv.Atoi(m[1])
	mes, ok := meses[sectores.Normalizar(m[2])]
	anio, _ := strconv.Atoi(m[3])
	if !ok || dia < 1 || dia > 31 || anio < 2000 {
		return time.Time{}, false
	}
	f := time.Date(anio, mes, dia, 0, 0, 0, 0, ZonaEcuador)
	if f.Day() != dia {
		return time.Time{}, false // 31 de febrero y similares
	}
	return f, true
}

// UltimoDia devuelve la fecha más tardía escrita en el documento, o cero.
func UltimoDia(bloques []pdf.Bloque) time.Time {
	var ultimo time.Time
	for _, b := range bloques {
		for _, s := range reFecha.FindAllString(b.Texto, -1) {
			if f, ok := fechaDe(s); ok && f.After(ultimo) {
				ultimo = f
			}
		}
	}
	return ultimo
}

// Rango convierte "03:00 a 06:00" en inicio y fin del día dado. Si el fin no es
// posterior al inicio, el corte cruza la medianoche.
func Rango(fecha time.Time, horario string) (time.Time, time.Time, error) {
	n, ok := horas(horario)
	if !ok {
		return time.Time{}, time.Time{}, fmt.Errorf("horario ilegible: %q", horario)
	}
	if n[0] > 24 || n[2] > 24 || n[1] > 59 || n[3] > 59 {
		return time.Time{}, time.Time{}, fmt.Errorf("horario fuera de rango: %q", horario)
	}
	ini := time.Date(fecha.Year(), fecha.Month(), fecha.Day(), n[0], n[1], 0, 0, ZonaEcuador)
	fin := time.Date(fecha.Year(), fecha.Month(), fecha.Day(), n[2], n[3], 0, 0, ZonaEcuador)
	if !fin.After(ini) {
		fin = fin.AddDate(0, 0, 1)
	}
	return ini, fin, nil
}

func horas(s string) ([4]int, bool) {
	var n [4]int
	m := reHora.FindStringSubmatch(s)
	if m == nil {
		return n, false
	}
	for i := range n {
		n[i], _ = strconv.Atoi(m[i+1])
	}
	return n, true
}

func unir(partes []string) string {
	return strings.Join(strings.Fields(strings.Join(partes, " ")), " ")
}

func unicos(xs []string) []string {
	visto := map[[4]int]bool{}
	var out []string
	for _, x := range xs {
		k, _ := horas(x)
		if !visto[k] {
			visto[k] = true
			out = append(out, x)
		}
	}
	return out
}
