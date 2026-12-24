// Package prueba sirve a las pruebas las páginas oficiales guardadas en
// testdata, sin salir a internet.
package prueba

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/red"
)

// Red responde con archivos. Lo que no está guardado responde 404.
type Red struct {
	Paginas map[string][]byte
	Pedidas []string
}

// Oficial carga las páginas vistas el 24 de diciembre de 2026.
func Oficial(t testing.TB) *Red {
	t.Helper()
	_, yo, _, _ := runtime.Caller(0)
	carpeta := filepath.Join(filepath.Dir(yo), "../../testdata/oficial")
	b, err := os.ReadFile(filepath.Join(carpeta, "indice.json"))
	if err != nil {
		t.Fatal(err)
	}
	var indice map[string]string
	if err := json.Unmarshal(b, &indice); err != nil {
		t.Fatal(err)
	}
	r := &Red{Paginas: map[string][]byte{}}
	for direccion, archivo := range indice {
		if r.Paginas[direccion], err = os.ReadFile(filepath.Join(carpeta, archivo)); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

// Obtener devuelve la página guardada.
func (r *Red) Obtener(_ context.Context, direccion string) (red.Descarga, error) {
	r.Pedidas = append(r.Pedidas, direccion)
	b, ok := r.Paginas[direccion]
	if !ok {
		return red.Descarga{}, &red.ErrEstado{URL: direccion, Codigo: 404}
	}
	suma := sha256.Sum256(b)
	return red.Descarga{URL: direccion, Datos: b, SHA256: hex.EncodeToString(suma[:]), Tipo: "text/html"}, nil
}
