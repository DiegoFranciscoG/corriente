// Package basedeprueba crea una base de datos vacía y desechable para cada
// prueba de integración, a partir de CORRIENTE_DB_URL.
package basedeprueba

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
)

// Nueva devuelve la URL de una base nueva que se borra al terminar la prueba.
// Omite la prueba si CORRIENTE_DB_URL no está definida.
func Nueva(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("CORRIENTE_DB_URL")
	if dsn == "" {
		t.Skip("CORRIENTE_DB_URL no definida")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	nombre := "prueba_" + hex.EncodeToString(b)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+nombre); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP DATABASE IF EXISTS "+nombre+" WITH (FORCE)")
		_ = admin.Close(context.Background())
	})
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + nombre
	return u.String()
}
