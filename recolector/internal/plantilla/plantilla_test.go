package plantilla

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/pdf"
)

func cargar(t *testing.T, nombre string) []pdf.Bloque {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "..", "testdata", nombre))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	bloques, err := pdf.LeerBBox(f)
	if err != nil {
		t.Fatal(err)
	}
	return bloques
}

func TestLeerEEQ(t *testing.T) {
	res, err := Leer(cargar(t, "mae-eeq-2026-10-17.bbox.html"))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Pendientes) != 0 {
		t.Fatalf("pendientes inesperados: %+v", res.Pendientes)
	}
	if len(res.Filas) != 2 {
		t.Fatalf("filas = %d, se esperaban 2: %+v", len(res.Filas), res.Filas)
	}
	f := res.Filas[0]
	if f.Provincia != "PICHINCHA" || f.Zona != "SANGOLQUÍ" || f.Tipo != "MANTENIMIENTO PERIÓDICO" {
		t.Errorf("fila 1 mal leída: %+v", f)
	}
	if got := f.ListaSectores(); len(got) != 3 || got[0] != "VÍA AMAGUAÑA" || got[2] != "SAN LUIS" {
		t.Errorf("sectores = %q", got)
	}
	ini := time.Date(2026, 10, 17, 3, 0, 0, 0, ZonaEcuador)
	if !f.Inicio.Equal(ini) || !f.Fin.Equal(ini.Add(3*time.Hour)) {
		t.Errorf("horario = %s - %s", f.Inicio, f.Fin)
	}
	if f.Inicio.UTC().Hour() != 8 {
		t.Errorf("03:00 en Ecuador debe ser 08:00 UTC, fue %s", f.Inicio.UTC())
	}
	if s := res.Filas[1].ListaSectores(); len(s) != 3 || s[2] != "AV. OSWALDO GUAYASAMÍN" {
		t.Errorf("sectores fila 2 = %q", s)
	}
}

// Las celdas de varias líneas están centradas en vertical: en el texto plano
// la zona y la hora quedan en la línea del medio. Este caso es el que rompe
// una lectura línea por línea.
func TestLeerCeldasCentradasCentrosur(t *testing.T) {
	res, err := Leer(cargar(t, "mae-centrosur-2026-10-17.bbox.html"))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Filas) != 3 || len(res.Pendientes) != 0 {
		t.Fatalf("filas = %d, pendientes = %d: %+v %+v", len(res.Filas), len(res.Pendientes), res.Filas, res.Pendientes)
	}
	f := res.Filas[0]
	if f.Zona != "SUCÚA Y LOGROÑO" || f.Tipo != "MANTENIMIENTO DE ESTRUCTURAS DE SOPORTE" {
		t.Errorf("fila 1: %+v", f)
	}
	if n := len(f.ListaSectores()); n != 10 {
		t.Errorf("fila 1 tiene %d sectores, se esperaban 10: %q", n, f.ListaSectores())
	}
	if res.Filas[1].Horario != "05:00 a 06:00" || res.Filas[1].Zona != "SUCÚA" {
		t.Errorf("fila 2: %+v", res.Filas[1])
	}
	if got := res.Filas[1].ListaSectores(); len(got) != 2 || got[1] != "EL TESORO" {
		t.Errorf("fila 2 sectores = %q", got)
	}
	if res.Filas[2].Tipo != "CAMBIO DE SECCIONADORES Y PARARRAYOS" {
		t.Errorf("fila 3: %+v", res.Filas[2])
	}
	for _, f := range res.Filas {
		if f.Provincia != "MORONA SANTIAGO" {
			t.Errorf("provincia = %q", f.Provincia)
		}
	}
}

func bloque(y float64, x float64, texto string) pdf.Bloque {
	return pdf.Bloque{Pagina: 1, X0: x, Y0: y, X1: x + 50, Y1: y + 9, Texto: texto}
}

func encabezado(y float64) []pdf.Bloque {
	return []pdf.Bloque{
		bloque(y, 40, "ZONA DE MANTENIMIENTO"), bloque(y, 190, "SECTORES"),
		bloque(y, 520, "TIPO DE TRABAJO"), bloque(y, 710, "HORARIO"),
	}
}

func TestSinEncabezadoEsError(t *testing.T) {
	if _, err := Leer([]pdf.Bloque{bloque(10, 40, "Comunicado oficial")}); err == nil {
		t.Fatal("se esperaba error sin encabezado")
	}
}

func TestFilaSinHorarioQuedaPendiente(t *testing.T) {
	bl := append([]pdf.Bloque{bloque(5, 300, "LUNES 21 DE DICIEMBRE DE 2026")}, encabezado(20)...)
	bl = append(bl, bloque(40, 40, "CUENCA"), bloque(40, 190, "TOTORACOCHA"), bloque(40, 520, "PODA"))
	res, err := Leer(bl)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Filas) != 0 || len(res.Pendientes) != 1 || res.Pendientes[0].Motivos[0] != "sin horario" {
		t.Fatalf("res = %+v", res)
	}
}

func TestDosHorariosEnUnaFilaQuedaPendiente(t *testing.T) {
	bl := append([]pdf.Bloque{bloque(5, 300, "LUNES 21 DE DICIEMBRE DE 2026")}, encabezado(20)...)
	bl = append(bl, bloque(40, 40, "CUENCA"), bloque(40, 190, "EL CEBOLLAR"), bloque(40, 520, "PODA"),
		bloque(40, 710, "03:00 a 06:00 05:00 a 06:00"))
	res, _ := Leer(bl)
	if len(res.Pendientes) != 1 || res.Pendientes[0].Confianza >= UmbralConfianza {
		t.Fatalf("res = %+v", res)
	}
}

func TestSinFechaQuedaPendiente(t *testing.T) {
	bl := append(encabezado(20), bloque(40, 40, "NULTI"), bloque(40, 190, "PACCHA"), bloque(40, 710, "09:00 a 12:00"))
	res, _ := Leer(bl)
	if len(res.Pendientes) != 1 || res.Pendientes[0].Motivos[len(res.Pendientes[0].Motivos)-1] != "sin fecha en el documento" {
		t.Fatalf("res = %+v", res)
	}
}

func TestRango(t *testing.T) {
	dia := time.Date(2026, 12, 21, 0, 0, 0, 0, ZonaEcuador)
	casos := []struct {
		horario    string
		ini, horas int
		err        bool
	}{
		{"03:00 a 06:00", 3, 3, false},
		{"de 09h00 a 12h00", 9, 3, false},
		{"22:00 - 02:00", 22, 4, false},
		{"9:00 – 12:00", 9, 3, false},
		{"25:00 a 26:00", 0, 0, true},
		{"todo el día", 0, 0, true},
	}
	for _, c := range casos {
		ini, fin, err := Rango(dia, c.horario)
		if c.err {
			if err == nil {
				t.Errorf("%q: se esperaba error", c.horario)
			}
			continue
		}
		if err != nil || ini.Hour() != c.ini || fin.Sub(ini) != time.Duration(c.horas)*time.Hour {
			t.Errorf("%q: %s - %s, %v", c.horario, ini, fin, err)
		}
	}
}

func TestFechaDe(t *testing.T) {
	if f, ok := fechaDe("SÁBADO 17 DE OCTUBRE DE 2026"); !ok || f.Month() != time.October || f.Day() != 17 {
		t.Errorf("fecha = %v %v", f, ok)
	}
	if _, ok := fechaDe("31 de febrero de 2026"); ok {
		t.Error("31 de febrero no existe")
	}
	if _, ok := fechaDe("Domingo, 6 de setiembre del 2026"); !ok {
		t.Error("setiembre y 'del' deben aceptarse")
	}
}

func TestEsProvincia(t *testing.T) {
	for _, p := range []string{"AZUAY", "Cañar", "MORONA SANTIAGO:", "Los Ríos"} {
		if !EsProvincia(p) {
			t.Errorf("%q debería ser provincia", p)
		}
	}
	if EsProvincia("CUENCA") {
		t.Error("CUENCA es cantón, no provincia")
	}
}

func TestUltimoDia(t *testing.T) {
	b := []pdf.Bloque{{Texto: "Sábado, 17 de octubre de 2026"}, {Texto: "del 18 de octubre de 2026 al 20 de octubre de 2026"}, {Texto: "31 de febrero de 2027"}}
	if d := UltimoDia(b); d.Format("2006-01-02") != "2026-10-20" {
		t.Errorf("último día = %s", d)
	}
	if !UltimoDia(nil).IsZero() {
		t.Error("sin fechas no hay último día")
	}
}
