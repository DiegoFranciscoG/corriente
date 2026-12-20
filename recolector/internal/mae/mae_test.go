package mae

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func descubrir(t *testing.T, archivo, base string) []Enlace {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "..", "testdata", archivo))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	u, _ := url.Parse(base)
	e, err := Descubrir(f, u)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestDescubrirIndice(t *testing.T) {
	e := descubrir(t, "mae-indice.html", "https://www.ambienteyenergia.gob.ec/mantenimientoseedprogramados/")
	esperado := []Enlace{
		{"CNEL", "https://www.ambienteyenergia.gob.ec/unidades-de-negocio-cnel-ep-2/", true},
		{"EEQ", "https://www.ambienteyenergia.gob.ec/wp-content/uploads/2026/10/MANTENIMIENTOS-EEQ-10.pdf", false},
		{"ELEPCO", "https://www.ambienteyenergia.gob.ec/wp-content/uploads/2026/10/MANTENIMIENTOS-ELEPCO-17-5m-1.pdf", false},
		{"EEASA", "https://www.ambienteyenergia.gob.ec/wp-content/uploads/2026/10/MANTENIMIENTOS-EEASA-SABADO-17-3.pdf", false},
		{"CENTROSUR", "https://www.ambienteyenergia.gob.ec/wp-content/uploads/2026/10/Mantenimientos-17-de-octubre-2.pdf", false},
		{"EERSSA", "https://www.ambienteyenergia.gob.ec/wp-content/uploads/2026/10/MANTENIMIENTOS-EERSSA.pdf", false},
		{"CELEC", "https://www.ambienteyenergia.gob.ec/wp-content/uploads/2026/10/final-crono.pdf", false},
	}
	if len(e) != len(esperado) {
		t.Fatalf("enlaces = %d, se esperaban %d: %+v", len(e), len(esperado), e)
	}
	for i := range esperado {
		if e[i] != esperado[i] {
			t.Errorf("enlace %d = %+v, se esperaba %+v", i, e[i], esperado[i])
		}
	}
}

func TestDescubrirCNEL(t *testing.T) {
	e := descubrir(t, "mae-cnel.html", "https://www.ambienteyenergia.gob.ec/unidades-de-negocio-cnel-ep-2/")
	codigos := []string{"CNEL-GLR", "CNEL-GYE", "CNEL-ORO", "CNEL-LRS", "CNEL-ESM", "CNEL-MIL", "CNEL-MAN", "CNEL-SUC"}
	if len(e) != len(codigos) {
		t.Fatalf("enlaces = %+v", e)
	}
	for i, c := range codigos {
		if e[i].Distribuidora != c || e[i].Pagina {
			t.Errorf("enlace %d = %+v, se esperaba %s", i, e[i], c)
		}
	}
}

func TestInferir(t *testing.T) {
	if Inferir("https://x/1-GUAYAS-LOS-RIOS-1.pdf") != "CNEL-GLR" {
		t.Error("Guayas-Los Ríos debe ganar a Los Ríos")
	}
	if Inferir("informe.pdf") != "" {
		t.Error("archivo sin pistas debe dar vacío")
	}
}
