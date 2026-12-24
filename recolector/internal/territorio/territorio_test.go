package territorio

import (
	"reflect"
	"strings"
	"testing"
)

func cargar(t *testing.T) *Territorio {
	t.Helper()
	x, err := Leer()
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestDatosCompletos(t *testing.T) {
	x := cargar(t)
	cuenta, conLimite := map[string]int{}, 0
	codigos := map[string]bool{}
	for _, d := range x.Divisiones {
		cuenta[d.Nivel]++
		codigos[d.DPA] = true
		if len(d.Geometry) > 0 {
			conLimite++
		}
	}
	if cuenta["provincia"] != 24 || cuenta["canton"] != 222 || cuenta["parroquia"] != 1257 {
		t.Errorf("divisiones = %v", cuenta)
	}
	if conLimite != 221 { // falta Sevilla Don Bosco, el cantón más nuevo
		t.Errorf("cantones con límite = %d", conLimite)
	}
	for _, a := range x.Areas {
		if !codigos[a.DPA] {
			t.Errorf("el área %s de %s no existe en el INEC", a.DPA, a.Codigo)
		}
		if _, ok := x.Empresa(a.Codigo); !ok {
			t.Errorf("área de una empresa sin catálogo: %s", a.Codigo)
		}
	}
	for _, e := range x.Empresas {
		if _, err := e.Horario(); err != nil {
			t.Errorf("%s: %v", e.Codigo, err)
		}
		if !strings.HasPrefix(e.Pagina, "https://") {
			t.Errorf("%s sin página oficial", e.Codigo)
		}
	}
	// Todo cantón tiene al menos una empresa.
	for _, d := range x.Divisiones {
		if d.Nivel == "canton" && len(x.EmpresasDe(d.DPA)) == 0 {
			t.Errorf("nadie sirve %s", d.Nombre)
		}
	}
}

func TestCantonEscrito(t *testing.T) {
	x := cargar(t)
	casos := []struct{ texto, dpa, resto string }{
		{"CANTÓN AMBATO, CALLES QUITO, ANTONIO J. DE SUCRE", "1801", "CALLES QUITO, ANTONIO J. DE SUCRE"},
		{"Sectores sin servicio: canton Pastaza: Av. 9 de octubre", "1601", "Sectores sin servicio: Av. 9 de octubre"},
		{"PROVINCIA: PASTAZA, CANTÓN: SANTA CLARA, SECTOR: PERPETUO SOCORRO", "1603", "PROVINCIA: PASTAZA, SECTOR: PERPETUO SOCORRO"},
		{"PASO LATERAL SUR Y MIRADOR DE HUACHI SAN FRANCISCO DEL CANTÓN AMBATO", "1801", "PASO LATERAL SUR Y MIRADOR DE HUACHI SAN FRANCISCO"},
		{"CLIENTES DEL SECTOR CALLE ANTONIO VALLEJO VIA AL CEMENTERIO", "", "CLIENTES DEL SECTOR CALLE ANTONIO VALLEJO VIA AL CEMENTERIO"},
		{"cantón Ambato y cantón Pastaza", "", "cantón Ambato y cantón Pastaza"},
	}
	for _, c := range casos {
		if dpa, resto := x.CantonEscrito("EEASA", c.texto); dpa != c.dpa || resto != c.resto {
			t.Errorf("CantonEscrito(%q)\n  dio    %q %q\n  quería %q %q", c.texto, dpa, resto, c.dpa, c.resto)
		}
	}
}

func TestEmpresasDe(t *testing.T) {
	x := cargar(t)
	casos := map[string][]string{
		"1702": {"EMELNORTE", "EEQ"},                  // Cayambe
		"2003": {"GALAPAGOS"},                         // Santa Cruz
		"1001": {"EMELNORTE"},                         // Ibarra
		"0801": {"CNEL-ESM", "CNEL-STD", "EMELNORTE"}, // Esmeraldas
	}
	for canton, quiere := range casos {
		if got := x.EmpresasDe(canton); !reflect.DeepEqual(got, quiere) {
			t.Errorf("EmpresasDe(%s) = %v, quería %v", canton, got, quiere)
		}
	}
}

func TestCantonDelMotivo(t *testing.T) {
	terr, err := Leer()
	if err != nil {
		t.Fatal(err)
	}
	casos := map[string]string{
		"PROYECTO ELECTRIFICACION PLANTA DE AGUAS RESIDUALES ( PLANTA PTAR DE LA CIUDAD DE MIRA)": "0404",
		`REUBICACION DE RED MONOFASICA DE MEDIO VOLTAJE" – COTACACHI`:                             "1003",
		"MANTENIMIENTO DE LA LST 69KV SAN GABRIEL - TULCÁN":                                       "", // nombra dos cantones
		"CAMBIO DE POSTE EN MAL ESTADO SECTOR JAHUAPAMBA":                                         "",
		"CAMBIO DE POSTE EN LA CALLE BOLIVAR":                                                     "", // calle, no el cantón Bolívar
	}
	for motivo, quiere := range casos {
		if got := terr.CantonDelMotivo("EMELNORTE", motivo); got != quiere {
			t.Errorf("CantonDelMotivo(%q) = %q, quería %q", motivo, got, quiere)
		}
	}
}

func TestConNombres(t *testing.T) {
	terr, err := Leer()
	if err != nil {
		t.Fatal(err)
	}
	casos := map[string]string{
		"Planta PTAR de la ciudad de mira":               "Planta PTAR de la ciudad de Mira",
		"Montaje para la urbanizacion jardines de ayora": "Montaje para la urbanizacion jardines de Ayora",
		"Se mira el poste":                               "Se mira el poste",
	}
	for frase, quiere := range casos {
		if got := terr.ConNombres("EMELNORTE", frase); got != quiere {
			t.Errorf("ConNombres(%q) = %q", frase, got)
		}
	}
}
