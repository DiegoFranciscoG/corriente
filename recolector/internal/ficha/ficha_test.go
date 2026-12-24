package ficha

import (
	"strings"
	"testing"
	"time"
)

var (
	continente = time.FixedZone("ECT", -5*3600)
	galapagos  = time.FixedZone("GALT", -6*3600)
)

func leer(t *testing.T, texto string, zona *time.Location) []Corte {
	t.Helper()
	cortes, dudas := Leer(strings.Split(strings.TrimSpace(texto), "\n"), zona)
	if len(dudas) > 0 {
		t.Fatalf("dudas: %+v", dudas)
	}
	return cortes
}

func espera(t *testing.T, c Corte, inicio, fin, sectores string) {
	t.Helper()
	const f = "2006-01-02 15:04 -0700"
	if c.Inicio.Format(f) != inicio || c.Fin.Format(f) != fin || c.Sectores != sectores {
		t.Errorf("corte\n  dio    %s | %s | %q\n  quería %s | %s | %q", c.Inicio.Format(f), c.Fin.Format(f), c.Sectores, inicio, fin, sectores)
	}
}

// Textos tomados de los avisos oficiales, vistos el 24 de diciembre de 2026.

func TestEmelnorteUnCorte(t *testing.T) {
	c := leer(t, `
SUSPENSIÓN DE SERVICIO ELÉCTRICO POR ACTUALIZACION DEL PROYECTO ELECTRIFICACION PLANTA DE AGUAS RESIDUALES ( PLANTA PTAR DE LA CIUDAD DE MIRA)
FECHAS: lunes 21 de diciembre de 2026
HORA: DE 08:00 A 12:00
SECTORES AFECTADOS:
Las Parcelas y Vía Chontahuasi
Pedimos disculpas por las molestias ocasionadas y solicitamos su comprensión.
DIRECCIÓN DE DISTRIBUCIÓN`, continente)
	if len(c) != 1 {
		t.Fatalf("cortes = %+v", c)
	}
	espera(t, c[0], "2026-12-21 08:00 -0500", "2026-12-21 12:00 -0500", "Las Parcelas y Vía Chontahuasi")
	if !strings.HasPrefix(c[0].Motivo, "ACTUALIZACION DEL PROYECTO") {
		t.Errorf("motivo = %q", c[0].Motivo)
	}
}

func TestEmelnorteDosHorariosUnaFecha(t *testing.T) {
	c := leer(t, `
SUSPENSIÓN DE SERVICIO ELÉCTRICO POR "CAMBIO DE POSTE EN MAL ESTADO SECTOR JAHUAPAMBA".
FECHAS: Viernes 18 de diciembre de 2026
HORA: DE 10:00 A 11:00 Horas
SECTORES AFECTADOS:
SECTOR PICUASI PUGRO, LOMATICA, JAHUAPAMBA DE CARABUELA,
HORA: DE 10:00 A 14:00 Horas
SECTORES AFECTADOS:
SECTOR PICUASI PUGRO, JAHUAPAMBA DE CARABUELA.`, continente)
	if len(c) != 2 {
		t.Fatalf("cortes = %+v", c)
	}
	espera(t, c[0], "2026-12-18 10:00 -0500", "2026-12-18 11:00 -0500", "SECTOR PICUASI PUGRO, LOMATICA, JAHUAPAMBA DE CARABUELA")
	espera(t, c[1], "2026-12-18 10:00 -0500", "2026-12-18 14:00 -0500", "SECTOR PICUASI PUGRO, JAHUAPAMBA DE CARABUELA")
	if c[1].Motivo != "CAMBIO DE POSTE EN MAL ESTADO SECTOR JAHUAPAMBA" {
		t.Errorf("motivo = %q", c[1].Motivo)
	}
}

func TestGalapagosUsaSuHora(t *testing.T) {
	c := leer(t, `
Fecha: Lunes, 16 de noviembre de 2026
Horario: De 07H30 a 14H00
Sectores: Todo el sector rural de la isla Santa Cruz.
Instituciones Afectadas: GAD Parroquial Bellavista, GAD Parroquial Santa Rosa.
Trabajo a realizar: Reconfiguración de la red de 34,5 kV.`, galapagos)
	if len(c) != 1 {
		t.Fatalf("cortes = %+v", c)
	}
	espera(t, c[0], "2026-11-16 07:30 -0600", "2026-11-16 14:00 -0600", "Todo el sector rural de la isla Santa Cruz")
	if c[0].Motivo != "Reconfiguración de la red de 34,5 kV" {
		t.Errorf("motivo = %q", c[0].Motivo)
	}
}

func TestGalapagosSinEtiquetaDeHora(t *testing.T) {
	c := leer(t, `
Fecha: Viernes, 23 de octubre de 2026
De 08H30 a 12H30
Sectores: Media Luna.
Instalación de transformador y mantenimiento en la red de medio voltaje.`, galapagos)
	if len(c) != 1 {
		t.Fatalf("cortes = %+v", c)
	}
	espera(t, c[0], "2026-10-23 08:30 -0600", "2026-10-23 12:30 -0600", "Media Luna")
	if !strings.HasPrefix(c[0].Motivo, "Instalación de transformador") {
		t.Errorf("motivo = %q", c[0].Motivo)
	}
}

func TestGalapagosSinEtiquetaDeFecha(t *testing.T) {
	c := leer(t, `
15 de diciembre de 2026
Miércoles, 16 de diciembre de 2026
De 08H00 a 12H00
Sector: Barrio Central desde Poza de los Flamengos hasta Iguana Crossing.`, galapagos)
	if len(c) != 1 {
		t.Fatalf("cortes = %+v", c)
	}
	espera(t, c[0], "2026-12-16 08:00 -0600", "2026-12-16 12:00 -0600", "Barrio Central desde Poza de los Flamengos hasta Iguana Crossing")
}

func TestGalapagosConDibujosYFechaEnCifras(t *testing.T) {
	c := leer(t, `
Fecha: Jueves, 24 de septiembre de 2026
🕐 De 00H00 a 05H00
📍 Sectores: Toda la zona urbana y rural.
⚠️ Retiro de reconectador.`, galapagos)
	espera(t, c[0], "2026-09-24 00:00 -0600", "2026-09-24 05:00 -0600", "Toda la zona urbana y rural")
	if c[0].Motivo != "Retiro de reconectador" {
		t.Errorf("motivo = %q", c[0].Motivo)
	}
	c = leer(t, `
Jueves 6/08/2026
08H00 a 11H00
SECTOR: Barrio Pedregal 2
Inspección, limpieza y mantenimiento preventivo de seccionadores y aisladores de la red de media tensión`, galapagos)
	espera(t, c[0], "2026-08-06 08:00 -0600", "2026-08-06 11:00 -0600", "Barrio Pedregal 2")
}

func TestAmbatoVariosCortesEnUnaPagina(t *testing.T) {
	c := leer(t, `
Trabajos Programados
Motivo: Por mantenimiento en redes de medio y bajo voltaje
Fecha: sábado, 26 - diciembre - 2026
Horario: 03:00 a 06:00
Sector: CANTÓN AMBATO, CALLES QUITO, ANTONIO J. DE SUCRE, ROCAFUERTE, GUAYAQUIL, CASTILLO, SECTOR UNIVERSIDAD INDOAMÉRICA
Motivo: MANTENIMIENTO EN REDES DE DISTRIBUCIÓN
Fecha: sábado, 26 - diciembre - 2026
Horario: 07:00 a 09:00
Sector: Sectores sin servicio: canton Pastaza: Av. 9 de octubre entre Gonzales Suarez y Av. 13 de abril; Dr. Guillermo Real;
Motivo: CAMBIO DE ESTRUCTURAS EN MV
Fecha: jueves, 31 - diciembre - 2026
Horario: 10:00 a 12:30
Sector: PROVINCIA: PASTAZA, CANTÓN: SANTA CLARA, SECTOR: PERPETUO SOCORRO
Motivo: REPOTENCIACIÓN TRANSFORMADOR 1A10T # 19445`, continente)
	if len(c) != 3 {
		t.Fatalf("cortes = %d: %+v", len(c), c)
	}
	espera(t, c[0], "2026-12-26 03:00 -0500", "2026-12-26 06:00 -0500",
		"CANTÓN AMBATO, CALLES QUITO, ANTONIO J. DE SUCRE, ROCAFUERTE, GUAYAQUIL, CASTILLO, SECTOR UNIVERSIDAD INDOAMÉRICA")
	espera(t, c[1], "2026-12-26 07:00 -0500", "2026-12-26 09:00 -0500",
		"Sectores sin servicio: canton Pastaza: Av. 9 de octubre entre Gonzales Suarez y Av. 13 de abril; Dr. Guillermo Real")
	espera(t, c[2], "2026-12-31 10:00 -0500", "2026-12-31 12:30 -0500", "PROVINCIA: PASTAZA, CANTÓN: SANTA CLARA, SECTOR: PERPETUO SOCORRO")
	if c[0].Motivo != "MANTENIMIENTO EN REDES DE DISTRIBUCIÓN" {
		t.Errorf("motivo = %q", c[0].Motivo)
	}
}

// Casos límite escritos para la prueba.

func TestFechas(t *testing.T) {
	bien := map[string]int{
		"21 y 22 de diciembre de 2026":                         2,
		"lunes 21, martes 22 y miércoles 23 de diciembre 2026": 3,
		"del 21 al 23 de diciembre de 2026":                    3,
		"Jueves, 1 de octubre del 2026":                        1,
	}
	for s, n := range bien {
		if f, err := Fechas(s, continente); err != nil || len(f) != n {
			t.Errorf("Fechas(%q) = %v, %v", s, f, err)
		}
	}
	for _, s := range []string{"martes 21 de diciembre de 2026", "31 de febrero de 2026", "mañana", "del 1 al 30 de junio de 2026"} {
		if f, err := Fechas(s, continente); err == nil {
			t.Errorf("Fechas(%q) debía fallar y dio %v", s, f)
		}
	}
}

func TestRangos(t *testing.T) {
	casos := map[string]Rango{
		"DE 08:00 A 12:00":        {480, 720},
		"De 07H30 a 14H00":        {450, 840},
		"3:00 am - 5:00 am":       {180, 300},
		"10:00 a. m. a 1:30 p.m.": {600, 810},
		"08h00 hasta las 10h00":   {480, 600},
		"22:00 a 24:00":           {1320, 1440},
	}
	for s, quiere := range casos {
		if r, err := Rangos(s); err != nil || len(r) != 1 || r[0] != quiere {
			t.Errorf("Rangos(%q) = %v, %v; quería %v", s, r, err, quiere)
		}
	}
	if r, err := Rangos("DE 08:00 A 10:00 Y DE 14:00 A 16:00"); err != nil || len(r) != 2 {
		t.Errorf("dos horarios = %v, %v", r, err)
	}
	for _, s := range []string{"", "todo el día", "25:00 a 26:00", "de 10 a 12"} {
		if r, err := Rangos(s); err == nil {
			t.Errorf("Rangos(%q) debía fallar y dio %v", s, r)
		}
	}
}

func TestCruzaMedianoche(t *testing.T) {
	c := leer(t, "Fecha: 24 de septiembre de 2026\nHorario: 22:00 a 02:00\nSectores: Barrio Central", galapagos)
	espera(t, c[0], "2026-09-24 22:00 -0600", "2026-09-25 02:00 -0600", "Barrio Central")
}

func TestLoDudosoNoSePublica(t *testing.T) {
	cortes, dudas := Leer([]string{"Fecha: lunes 22 de diciembre de 2026", "Hora: 08:00 a 10:00", "Sectores: Ayora"}, continente)
	if len(cortes) != 0 || len(dudas) != 1 || !strings.Contains(dudas[0].Motivo, "no calza") {
		t.Fatalf("cortes = %v, dudas = %v", cortes, dudas)
	}
}

// Isabela escribe las calles en su propia línea, y a veces no cierra las comillas.
func TestGalapagosCallesAparteYComillas(t *testing.T) {
	c := leer(t, `
Fecha: lunes 26 de octubre de 2026
Horario: 08:00 a 12:00
Sector: Barrio “Los Jelíes
Calles: Miconia, Roca Unión y El Coral`, galapagos)
	if len(c) != 1 {
		t.Fatalf("cortes = %+v", c)
	}
	espera(t, c[0], "2026-10-26 08:00 -0600", "2026-10-26 12:00 -0600", "Barrio Los Jelíes; Calles Miconia, Roca Unión y El Coral")
	if c[0].Motivo != "" {
		t.Errorf("las calles no son el motivo: %q", c[0].Motivo)
	}
}
