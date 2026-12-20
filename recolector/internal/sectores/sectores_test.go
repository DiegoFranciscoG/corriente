package sectores

import (
	"reflect"
	"testing"
)

func TestSeparar(t *testing.T) {
	casos := map[string][]string{
		"VÍA AMAGUAÑA, SAN JUAN, SAN LUIS":            {"VÍA AMAGUAÑA", "SAN JUAN", "SAN LUIS"},
		"TUMBACO, EL CHICHE - AV. OSWALDO GUAYASAMÍN": {"TUMBACO", "EL CHICHE", "AV. OSWALDO GUAYASAMÍN"},
		"SEIPA / EL TESORO":                           {"SEIPA", "EL TESORO"},
		"Sucúa y Logroño; Huambi.":                    {"Sucúa", "Logroño", "Huambi"},
		"San Juan, SAN JUAN,  san   juan":             {"San Juan"},
		"Yunguilla":                                   {"Yunguilla"},
		"  ,  ":                                       {},
	}
	for entrada, esperado := range casos {
		if got := Separar(entrada); !reflect.DeepEqual(got, esperado) {
			t.Errorf("Separar(%q) = %q, se esperaba %q", entrada, got, esperado)
		}
	}
}

func TestSepararNoCortaPalabrasConY(t *testing.T) {
	got := Separar("YUNGUILLA, MAYANCELA")
	if !reflect.DeepEqual(got, []string{"YUNGUILLA", "MAYANCELA"}) {
		t.Errorf("got %q", got)
	}
}

func TestNormalizar(t *testing.T) {
	if got := Normalizar("  Cañar   SUCÚA "); got != "canar sucua" {
		t.Errorf("got %q", got)
	}
}
