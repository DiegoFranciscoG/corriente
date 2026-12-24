package plantilla

import (
	"strings"
	"testing"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/pdf"
)

// celda reparte palabras desde una posición, como las devuelve pdftotext.
func celda(x, y float64, texto string) []pdf.Bloque {
	var out []pdf.Bloque
	for _, p := range strings.Fields(texto) {
		ancho := float64(len([]rune(p))) * 5
		out = append(out, pdf.Bloque{Pagina: 1, X0: x, Y0: y, X1: x + ancho, Y1: y + 9, Texto: p})
		x += ancho + 3
	}
	return out
}

// El orden de columnas y los textos son los de los cronogramas de Centrosur; las
// posiciones están puestas a mano para probar el lector.
func hoja(filas ...[]pdf.Bloque) []pdf.Bloque {
	out := celda(200, 30, "Martes 27 de enero de 2026")
	for x, t := range map[float64]string{40: "Alimentador", 110: "Dirección", 330: "Desde", 380: "Hasta", 430: "Trabajo a ejecutar"} {
		out = append(out, celda(x, 60, t)...)
	}
	for _, f := range filas {
		out = append(out, f...)
	}
	return out
}

func fila(y float64, alimentador, direccion, desde, hasta, trabajo string) []pdf.Bloque {
	out := celda(50, y, alimentador)
	out = append(out, celda(110, y, direccion)...)
	out = append(out, celda(330, y, desde)...)
	out = append(out, celda(380, y, hasta)...)
	return append(out, celda(430, y, trabajo)...)
}

func TestLeerCentrosur(t *testing.T) {
	alta := append(celda(50, 101, "1421"), celda(330, 101, "10:00")...)
	alta = append(alta, celda(380, 101, "14:00")...)
	alta = append(alta, celda(110, 95, "La Victoria, sector")...)
	alta = append(alta, celda(110, 107, "Santa Isabel")...)
	alta = append(alta, celda(430, 101, "Cambio de poste")...)
	r, err := LeerCentrosur(hoja(
		fila(75, "0921", "Panamericana Norte Babarcote", "09:00", "13:00", "Poda"),
		alta,
		fila(125, "0521", "Mozart y Bethoven", "09:00", "13:00", "Mantenimiento de red"),
	))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Filas) != 3 || len(r.Pendientes) != 0 {
		t.Fatalf("filas = %+v\npendientes = %+v", r.Filas, r.Pendientes)
	}
	f := r.Filas[1]
	if f.Sectores != "La Victoria, sector Santa Isabel" || f.Tipo != "Cambio de poste" ||
		f.Inicio.Format("2006-01-02 15:04") != "2026-01-27 10:00" || f.Fin.Format("15:04") != "14:00" {
		t.Errorf("fila de dos líneas = %+v", f)
	}
}

func TestCentrosurNoAdivinaLineasDudosas(t *testing.T) {
	// La segunda línea queda más cerca de la fila de abajo: no se sabe de quién es.
	arriba := append(fila(75, "0921", "Panamericana Norte", "09:00", "13:00", "Poda"), celda(110, 87, "Babarcote")...)
	r, err := LeerCentrosur(hoja(arriba, fila(97, "0521", "Mozart y Bethoven", "09:00", "13:00", "Poda")))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Pendientes) == 0 {
		t.Errorf("debía quedar una fila en duda: %+v", r.Filas)
	}
}

func TestCentrosurSinTabla(t *testing.T) {
	for nombre, hoja := range map[string][]pdf.Bloque{
		"sin fecha": celda(0, 0, "Desde Hasta"),
		"sin tabla": celda(0, 0, "Martes 27 de enero de 2026"),
		"sin filas": hoja(),
	} {
		if _, err := LeerCentrosur(hoja); err == nil {
			t.Errorf("%s: debía fallar", nombre)
		}
	}
}

func TestFechaDelArchivo(t *testing.T) {
	if f, ok := FechaDelArchivo("2026_julio_06PF.pdf"); !ok || f.Format("2006-01-02") != "2026-07-06" {
		t.Errorf("fecha = %v %v", f, ok)
	}
	if _, ok := FechaDelArchivo("cronograma.pdf"); ok {
		t.Error("un nombre sin fecha no debe inventarla")
	}
}
