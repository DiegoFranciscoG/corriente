//go:build integracion

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/almacen"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/basedeprueba"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/red"
)

// Recorre el flujo real: página índice -> PDF -> pdftotext -> plantilla -> PostGIS.
// Necesita CORRIENTE_DB_URL y pdftotext instalado.
func TestRecolectarDeExtremoAExtremo(t *testing.T) {
	dsn := basedeprueba.Nueva(t)
	pdfEEQ, err := os.ReadFile("../../testdata/mae-eeq-2026-10-17.pdf")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /wp-admin/\n"))
		case "/mantenimientos/":
			_, _ = w.Write([]byte(`<html><body><img src="/logo-quito.png">
				<a href="/wp-content/uploads/2026/10/MANTENIMIENTOS-EEQ-10.pdf"><img src="/b.png"></a>
				<a href="/wp-content/uploads/2026/10/roto.pdf">roto</a></body></html>`))
		case "/wp-content/uploads/2026/10/MANTENIMIENTOS-EEQ-10.pdf":
			_, _ = w.Write(pdfEEQ)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	a, err := almacen.Abrir(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Cerrar()
	if _, err := a.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	c := red.Nuevo()
	c.HTTP = srv.Client()
	c.Espera = 0

	r, err := recolectar(ctx, a, c, srv.URL+"/mantenimientos/", nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Enlaces != 2 || r.Nuevos != 1 || len(r.Errores) != 1 || !strings.Contains(r.Errores[0], "404") {
		t.Fatalf("resumen = %+v", r)
	}
	if len(r.Documentos) != 1 || r.Documentos[0].Nuevos+r.Documentos[0].Repetidos != 2 {
		t.Fatalf("documentos = %+v", r.Documentos)
	}

	// Segunda corrida: el PDF no cambió, no se vuelve a procesar. El enlace roto
	// hereda la distribuidora del último logo (EEQ) y vuelve a fallar.
	r2, err := recolectar(ctx, a, c, srv.URL+"/mantenimientos/", map[string]bool{"EEQ": true})
	if err != nil || r2.Conocidos != 1 || r2.Nuevos != 0 || r2.Enlaces != 2 || len(r2.Errores) != 1 {
		t.Fatalf("segunda corrida = %+v, %v", r2, err)
	}
}
