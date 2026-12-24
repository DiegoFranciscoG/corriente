package plantilla

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"time"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/pdf"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/sectores"
)

// Los PDF de Centrosur traen un día por archivo y una tabla con las columnas
// Alimentador, Dirección, Desde, Hasta y Trabajo a ejecutar. Las filas van
// apretadas, así que se lee palabra por palabra: las dos horas de cada fila son
// el ancla, y cada palabra va con la fila más cercana en vertical.

var (
	reHoraSola = regexp.MustCompile(`^(\d{1,2})[:hH](\d{2})$`)
	reDosHoras = regexp.MustCompile(`^(\d{1,2}[:hH]\d{2})-?(\d{1,2}[:hH]\d{2})$`)
)

type ancla struct {
	pagina       int
	desde, hasta string
	x0, x1       float64 // borde izquierdo de "desde" y derecho de "hasta"
	y            float64 // centro vertical
	direccion    []pdf.Bloque
	trabajo      []pdf.Bloque
}

// LeerCentrosur interpreta las palabras de un PDF de suspensiones programadas.
func LeerCentrosur(palabras []pdf.Bloque) (Resultado, error) {
	res := Resultado{Filas: []Fila{}, Pendientes: []Fila{}}
	fecha, ok := fechaDe(textoDe(enOrden(palabras)))
	if !ok {
		return res, fmt.Errorf("el PDF no dice la fecha")
	}
	encabezado := map[int]float64{} // borde inferior del encabezado por página
	izquierda := map[int]float64{}  // borde derecho de la columna del alimentador
	for _, p := range palabras {
		switch sectores.Normalizar(p.Texto) {
		case "desde", "hasta":
			encabezado[p.Pagina] = math.Max(encabezado[p.Pagina], p.Y1)
		case "alimentador":
			izquierda[p.Pagina] = p.X1
		}
	}
	if len(encabezado) == 0 {
		return res, fmt.Errorf("no se encontró la tabla (Desde / Hasta)")
	}
	anclas := buscarAnclas(palabras, encabezado)
	if len(anclas) == 0 {
		return res, fmt.Errorf("la tabla no tiene filas con hora")
	}
	for _, p := range palabras {
		if p.Y0 < encabezado[p.Pagina]-1 || reHoraSola.MatchString(p.Texto) || reDosHoras.MatchString(p.Texto) {
			continue
		}
		a := masCercana(anclas, p)
		if a == nil {
			continue
		}
		centro := (p.X0 + p.X1) / 2
		switch {
		case centro <= izquierda[p.Pagina] && regexp.MustCompile(`^\d{3,4}$`).MatchString(p.Texto):
			// número de alimentador: no le dice nada a quien busca su barrio
		case p.X1 <= a.x0:
			a.direccion = append(a.direccion, p)
		case p.X0 >= a.x1:
			a.trabajo = append(a.trabajo, p)
		}
	}
	for _, a := range anclas {
		f := Fila{
			Pagina: a.pagina, Sectores: textoDe(enOrden(a.direccion)), Tipo: textoDe(enOrden(a.trabajo)),
			Horario: a.desde + " a " + a.hasta, Confianza: 1,
		}
		ini, fin, err := Rango(fecha, f.Horario)
		switch {
		case err != nil:
			f.Confianza, f.Motivos = 0, append(f.Motivos, err.Error())
		case f.Sectores == "":
			f.Confianza, f.Motivos = 0, append(f.Motivos, "sin dirección")
		case !centrada(a.direccion, a.y):
			// Una línea de la dirección puede ser de la fila vecina.
			f.Confianza, f.Motivos = 0.5, append(f.Motivos, "la dirección no calza con su fila")
		}
		if err == nil {
			f.Inicio, f.Fin = ini, fin
		}
		if f.Confianza >= UmbralConfianza {
			res.Filas = append(res.Filas, f)
		} else {
			res.Pendientes = append(res.Pendientes, f)
		}
	}
	return res, nil
}

func buscarAnclas(palabras []pdf.Bloque, encabezado map[int]float64) []*ancla {
	var horas []pdf.Bloque
	var anclas []*ancla
	for _, p := range palabras {
		if y, ok := encabezado[p.Pagina]; ok && p.Y0 < y-1 {
			continue
		}
		if m := reDosHoras.FindStringSubmatch(p.Texto); m != nil {
			anclas = append(anclas, &ancla{pagina: p.Pagina, desde: m[1], hasta: m[2], x0: p.X0, x1: p.X1, y: (p.Y0 + p.Y1) / 2})
		} else if reHoraSola.MatchString(p.Texto) {
			horas = append(horas, p)
		}
	}
	horas = enOrden(horas)
	for i := 0; i+1 < len(horas); i++ {
		a, b := horas[i], horas[i+1]
		if a.Pagina == b.Pagina && math.Abs(a.Y0-b.Y0) < 3 && a.X1 <= b.X0 {
			anclas = append(anclas, &ancla{pagina: a.Pagina, desde: a.Texto, hasta: b.Texto, x0: a.X0, x1: b.X1, y: (a.Y0 + a.Y1) / 2})
			i++
		}
	}
	return anclas
}

func masCercana(anclas []*ancla, p pdf.Bloque) *ancla {
	var mejor *ancla
	distancia := math.Inf(1)
	y := (p.Y0 + p.Y1) / 2
	for _, a := range anclas {
		if d := math.Abs(a.y - y); a.pagina == p.Pagina && d < distancia {
			mejor, distancia = a, d
		}
	}
	return mejor
}

// centrada comprueba que las líneas de una celda estén repartidas alrededor de
// la hora, o que empiecen a su altura: así se nota una línea mal asignada.
func centrada(palabras []pdf.Bloque, y float64) bool {
	alto, bajo := math.Inf(1), math.Inf(-1)
	for _, p := range palabras {
		c := (p.Y0 + p.Y1) / 2
		alto, bajo = math.Min(alto, c), math.Max(bajo, c)
	}
	return math.Abs((alto+bajo)/2-y) < 3.5 || math.Abs(alto-y) < 3.5
}

// enOrden ordena las palabras como se leen: por página, por línea y de
// izquierda a derecha.
func enOrden(ps []pdf.Bloque) []pdf.Bloque {
	out := append([]pdf.Bloque(nil), ps...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Pagina != b.Pagina {
			return a.Pagina < b.Pagina
		}
		if math.Abs(a.Y0-b.Y0) >= 3 {
			return a.Y0 < b.Y0
		}
		return a.X0 < b.X0
	})
	return out
}

// FechaDelArchivo lee el día de nombres como "2026_julio_06PF.pdf".
func FechaDelArchivo(nombre string) (time.Time, bool) {
	m := regexp.MustCompile(`(\d{4})_([a-z]+)_(\d{1,2})`).FindStringSubmatch(sectores.Normalizar(nombre))
	if m == nil {
		return time.Time{}, false
	}
	return fechaDe(m[3] + " de " + m[2] + " de " + m[1])
}
