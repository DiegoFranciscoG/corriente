//go:build integracion

package almacen

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/basedeprueba"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/geo"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/plantilla"
)

// Prueba contra una base real con PostGIS. Necesita CORRIENTE_DB_URL apuntando
// a un servidor con PostGIS (docker compose up db); cada prueba usa una base nueva. Los datos geográficos son sintéticos.
func abrir(t *testing.T) *Almacen {
	t.Helper()
	dsn := basedeprueba.Nueva(t)
	ctx := context.Background()
	a, err := Abrir(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Cerrar)
	if _, err := a.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	return a
}

const azuay = `{"type":"FeatureCollection","features":[
 {"type":"Feature","properties":{"DPA_PROVIN":"01","DPA_DESPRO":"AZUAY","DPA_CANTON":"0101","DPA_DESCAN":"CUENCA","DPA_PARROQ":"010158","DPA_DESPAR":"PACCHA"},
  "geometry":{"type":"Polygon","coordinates":[[[-78.95,-2.92],[-78.90,-2.92],[-78.90,-2.87],[-78.95,-2.87],[-78.95,-2.92]]]}},
 {"type":"Feature","properties":{"DPA_PROVIN":"01","DPA_DESPRO":"AZUAY","DPA_CANTON":"0101","DPA_DESCAN":"CUENCA","DPA_PARROQ":"010156","DPA_DESPAR":"NULTI"},
  "geometry":{"type":"Polygon","coordinates":[[[-78.90,-2.92],[-78.85,-2.92],[-78.85,-2.87],[-78.90,-2.87],[-78.90,-2.92]]]}}
]}`

func TestFlujoCompleto(t *testing.T) {
	a := abrir(t)
	ctx := context.Background()

	if aplicadas, err := a.Migrar(ctx); err != nil || len(aplicadas) != 0 {
		t.Fatalf("la segunda migración debe ser vacía: %v %v", aplicadas, err)
	}

	divs, err := geo.LeerParroquias(strings.NewReader(azuay))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.CargarDivisiones(ctx, divs); err != nil {
		t.Fatal(err)
	}
	var geomCanton bool
	if err := a.Pool.QueryRow(ctx, `SELECT geom IS NOT NULL FROM division WHERE dpa = '0101'`).Scan(&geomCanton); err != nil || !geomCanton {
		t.Fatalf("el cantón debe tener geometría unida: %v", err)
	}
	if _, err := a.CargarLugares(ctx, []geo.Lugar{
		{Nombre: "Totoracocha", Tipo: "barrio", Lon: -78.93, Lat: -2.90, OrigenID: "node/1"},
	}); err != nil {
		t.Fatal(err)
	}
	var parroquiaLugar string
	if err := a.Pool.QueryRow(ctx, `SELECT parroquia_dpa FROM lugar WHERE origen_id = 'node/1'`).Scan(&parroquiaLugar); err != nil || parroquiaLugar != "010158" {
		t.Fatalf("Totoracocha debe caer en Paccha (polígono sintético): %q %v", parroquiaLugar, err)
	}

	fuente, err := a.GuardarFuente(ctx, "CENTROSUR", "https://www.ambienteyenergia.gob.ec/prueba.pdf", "pdf")
	if err != nil {
		t.Fatal(err)
	}
	ini := time.Date(2026, 12, 21, 9, 0, 0, 0, plantilla.ZonaEcuador)
	fila := plantilla.Fila{Provincia: "AZUAY", Zona: "CUENCA", Sectores: "TOTORACOCHA, Paccha, Calle Inventada",
		Tipo: "PODA", Horario: "09:00 a 12:00", Inicio: ini, Fin: ini.Add(3 * time.Hour), Confianza: 1}
	doc := Documento{FuenteID: fuente, Distribuidora: "CENTROSUR", URL: "https://www.ambienteyenergia.gob.ec/prueba.pdf",
		SHA256: strings.Repeat("a", 64), Bytes: 100, Resultado: plantilla.Resultado{Filas: []plantilla.Fila{fila}}}
	r, err := a.GuardarDocumento(ctx, doc)
	if err != nil {
		t.Fatal(err)
	}
	if r.Nuevos != 1 || r.Sectores != 3 || r.Ubicados != 2 {
		t.Fatalf("resumen = %+v", r)
	}

	filas, err := a.Pool.Query(ctx, `SELECT sector_texto, coalesce(parroquia_dpa, ''), lugar_id IS NOT NULL
		FROM aviso_sector ORDER BY sector_texto`)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for filas.Next() {
		var s, p string
		var conLugar bool
		if err := filas.Scan(&s, &p, &conLugar); err != nil {
			t.Fatal(err)
		}
		if conLugar {
			p += "+lugar"
		}
		got[s] = p
	}
	if got["TOTORACOCHA"] != "010158+lugar" || got["Paccha"] != "010158" || got["Calle Inventada"] != "" {
		t.Fatalf("ubicación = %v", got)
	}

	// El mismo aviso republicado en otro PDF no se duplica.
	doc.SHA256 = strings.Repeat("b", 64)
	r2, err := a.GuardarDocumento(ctx, doc)
	if err != nil || r2.Nuevos != 0 || r2.Repetidos != 1 {
		t.Fatalf("republicación = %+v, %v", r2, err)
	}
	if ok, _ := a.DocumentoConocido(ctx, strings.Repeat("b", 64)); !ok {
		t.Error("el documento debe quedar registrado")
	}

	// La restricción fin > inicio protege contra filas mal leídas.
	fila.Fin = fila.Inicio
	doc.SHA256 = strings.Repeat("c", 64)
	doc.Resultado.Filas = []plantilla.Fila{fila}
	if _, err := a.GuardarDocumento(ctx, doc); err == nil {
		t.Error("un aviso con fin = inicio debe rechazarse")
	}
}
