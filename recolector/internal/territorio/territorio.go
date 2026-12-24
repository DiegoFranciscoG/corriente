// Package territorio lee la división política (INEC 2026), los límites de los
// cantones y el catálogo de empresas que van dentro del binario.
package territorio

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/DiegoFranciscoG/corriente/datos"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/sectores"
)

// Division es una provincia, cantón o parroquia del INEC.
type Division struct {
	DPA      string
	Nivel    string
	Nombre   string
	Geometry json.RawMessage // solo cantones
}

// Empresa es una distribuidora y la página donde avisa.
type Empresa struct {
	Codigo, Nombre, Corto, Telefono, Pagina string
	Zona                                    string
	Modo                                    string
	Nota                                    string
}

// Horario devuelve la hora local de la empresa.
func (e Empresa) Horario() (*time.Location, error) { return time.LoadLocation(e.Zona) }

// Area es una provincia o cantón que sirve una empresa.
type Area struct {
	Codigo, DPA, Fuente string
	Buscar              bool
}

// Territorio reúne todo.
type Territorio struct {
	Divisiones []Division
	Empresas   []Empresa
	Areas      []Area
}

// Leer carga los archivos embebidos.
func Leer() (*Territorio, error) {
	t := &Territorio{}
	geometrias, err := leerGeometrias()
	if err != nil {
		return nil, err
	}
	err = leerCSV("territorio/divisiones.csv", 3, func(f []string) {
		t.Divisiones = append(t.Divisiones, Division{DPA: f[0], Nivel: f[1], Nombre: f[2], Geometry: geometrias[f[0]]})
	})
	if err != nil {
		return nil, err
	}
	err = leerCSV("territorio/empresas.csv", 8, func(f []string) {
		t.Empresas = append(t.Empresas, Empresa{f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7]})
	})
	if err != nil {
		return nil, err
	}
	err = leerCSV("territorio/areas.csv", 4, func(f []string) {
		t.Areas = append(t.Areas, Area{Codigo: f[0], DPA: f[1], Buscar: f[2] == "si", Fuente: f[3]})
	})
	return t, err
}

// Empresa busca por código.
func (t *Territorio) Empresa(codigo string) (Empresa, bool) {
	for _, e := range t.Empresas {
		if e.Codigo == codigo {
			return e, true
		}
	}
	return Empresa{}, false
}

var reMotivo = regexp.MustCompile(`\bciudad\s+de\s+|["”]\s*[-–—]\s*|\s[–—]\s+`)

var reCanton = regexp.MustCompile(`\bcanton\s*:?\s+`)

// CantonEscrito busca "cantón Ambato" dentro del área de la empresa y devuelve
// el código del cantón y el texto sin esa parte. Si nombra dos cantones
// distintos no elige ninguno.
func (t *Territorio) CantonEscrito(empresa, texto string) (dpa, resto string) {
	n := sectores.Normalizar(texto)
	hallados := map[string]string{}
	for _, m := range reCanton.FindAllStringIndex(n, -1) {
		if codigo, nombre := t.cantonAlInicio(empresa, n[m[1]:]); codigo != "" {
			hallados[codigo] = nombre
		}
	}
	if len(hallados) != 1 {
		return "", texto
	}
	for codigo, nombre := range hallados {
		dpa = codigo
		// El texto original puede llevar tildes: se quita por palabras.
		n := len(strings.Fields(nombre))
		re := regexp.MustCompile(`(?i)(?:\bdel?\s+)?cant[oóOÓ]n\s*:?\s+(?:\S+\s*){` + fmt.Sprint(n) + `}[,;:]?\s*`)
		resto = strings.TrimSpace(re.ReplaceAllString(texto, ""))
	}
	return dpa, resto
}

// CantonDelMotivo saca el cantón de motivos como "PLANTA DE LA CIUDAD DE MIRA"
// o "REUBICACIÓN DE RED" – COTACACHI. Un guion simple no cuenta: "SAN GABRIEL -
// TULCÁN" es una línea que une dos cantones. Si el motivo también nombra un
// lugar de otro cantón, no elige.
func (t *Territorio) CantonDelMotivo(empresa, motivo string) string {
	n := sectores.Normalizar(motivo)
	hallado := ""
	for _, m := range reMotivo.FindAllStringIndex(n, -1) {
		codigo, nombre := t.cantonAlInicio(empresa, n[m[1]:])
		final := strings.Trim(n[m[1]:], ` ."`) == nombre
		if codigo == "" || (!final && !strings.Contains(n[m[0]:m[1]], "ciudad")) {
			continue
		}
		if hallado != "" && hallado != codigo {
			return ""
		}
		hallado = codigo
	}
	if hallado == "" {
		return ""
	}
	for _, d := range t.Divisiones {
		if d.Nivel == "provincia" || strings.HasPrefix(d.DPA, hallado) || !t.sirve(empresa, d.DPA) {
			continue
		}
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(sectores.Normalizar(d.Nombre)) + `\b`).MatchString(n) {
			return ""
		}
	}
	return hallado
}

// ConNombres devuelve a su forma los nombres de lugares que quedaron en minúscula
// dentro de una frase: "ciudad de mira" pasa a "ciudad de Mira". Solo después de
// una preposición, para no tocar palabras comunes.
func (t *Territorio) ConNombres(empresa, frase string) string {
	for _, d := range t.Divisiones {
		if d.Nivel == "provincia" || !t.sirve(empresa, d.DPA) {
			continue
		}
		nombres := []string{d.Nombre}
		if i := strings.LastIndex(d.Nombre, " de "); i >= 0 {
			nombres = append(nombres, d.Nombre[i+4:]) // "San José de Ayora" se conoce como Ayora
		}
		for _, n := range nombres {
			if !strings.Contains(frase, strings.ToLower(n)) {
				continue
			}
			re := regexp.MustCompile(`(\b(?:de|en|a|sector|barrio|–|-)\s+)` + regexp.QuoteMeta(strings.ToLower(n)) + `(\P{L}|$)`)
			frase = re.ReplaceAllString(frase, "${1}"+n+"${2}")
		}
	}
	return frase
}

func (t *Territorio) cantonAlInicio(empresa, s string) (codigo, nombre string) {
	for _, d := range t.Divisiones {
		if d.Nivel != "canton" || !t.sirve(empresa, d.DPA) {
			continue
		}
		c := sectores.Normalizar(d.Nombre)
		if len(c) > len(nombre) && strings.HasPrefix(s, c) && (len(s) == len(c) || !esLetra(s[len(c)])) {
			codigo, nombre = d.DPA, c
		}
	}
	return codigo, nombre
}

func esLetra(b byte) bool { return b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b >= 0x80 }

func (t *Territorio) sirve(empresa, canton string) bool {
	for _, a := range t.Areas {
		if a.Codigo == empresa && strings.HasPrefix(canton, a.DPA) {
			return true
		}
	}
	return false
}

// EmpresasDe devuelve los códigos de las empresas que sirven un cantón. Van
// primero las que tienen el cantón escrito y luego las de toda la provincia.
func (t *Territorio) EmpresasDe(canton string) []string {
	var out []Area
	for _, a := range t.Areas {
		if strings.HasPrefix(canton, a.DPA) {
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Buscar != out[j].Buscar {
			return out[i].Buscar
		}
		return len(out[i].DPA) > len(out[j].DPA)
	})
	codigos := make([]string, len(out))
	for i, a := range out {
		codigos[i] = a.Codigo
	}
	return codigos
}

func leerCSV(ruta string, columnas int, fila func([]string)) error {
	f, err := datos.Territorio.Open(ruta)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	r := csv.NewReader(f)
	r.FieldsPerRecord = columnas
	filas, err := r.ReadAll()
	if err != nil {
		return fmt.Errorf("%s: %w", ruta, err)
	}
	for _, x := range filas[1:] {
		fila(x)
	}
	return nil
}

func leerGeometrias() (map[string]json.RawMessage, error) {
	b, err := datos.Territorio.ReadFile("territorio/cantones.geojson")
	if err != nil {
		return nil, err
	}
	var c struct {
		Features []struct {
			Properties struct{ DPA string }
			Geometry   json.RawMessage
		}
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("cantones.geojson: %w", err)
	}
	m := make(map[string]json.RawMessage, len(c.Features))
	for _, f := range c.Features {
		m[f.Properties.DPA] = f.Geometry
	}
	return m, nil
}
