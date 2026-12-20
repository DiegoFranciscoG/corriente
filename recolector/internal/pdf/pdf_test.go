package pdf

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestLeerBBox(t *testing.T) {
	f, err := os.Open("../../testdata/mae-eeq-2026-10-17.bbox.html")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	b, err := LeerBBox(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 10 || b[0].Texto != "SÁBADO 17 DE OCTUBRE DE 2026" || b[0].Pagina != 1 || b[0].X1 <= b[0].X0 {
		t.Fatalf("bloques = %+v", b[:min(3, len(b))])
	}
}

func TestLeerBBoxIlegible(t *testing.T) {
	if _, err := LeerBBox(strings.NewReader("<html><body><doc><page><flow><block xMin=\"x\">")); err == nil {
		t.Fatal("se esperaba error con coordenadas no numéricas")
	}
}

func TestExtraer(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext no está instalado")
	}
	b, err := Extraer(context.Background(), "../../testdata/mae-centrosur-2026-10-17.pdf")
	if err != nil {
		t.Fatal(err)
	}
	var horas int
	for _, x := range b {
		if strings.Contains(x.Texto, "a 06:00") {
			horas++
		}
	}
	if horas != 3 {
		t.Fatalf("se esperaban 3 bloques de horario, hubo %d", horas)
	}
	if _, err := Extraer(context.Background(), "no-existe.pdf"); err == nil {
		t.Fatal("se esperaba error con archivo inexistente")
	}
}
