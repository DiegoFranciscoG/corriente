//go:build integracion

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/almacen"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/basedeprueba"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/prueba"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/publicar"
)

func abrir(t *testing.T) *almacen.Almacen {
	t.Helper()
	a, err := almacen.Abrir(context.Background(), basedeprueba.Nueva(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Cerrar)
	a.Ahora = func() time.Time { return time.Date(2026, 12, 24, 21, 17, 0, 0, time.UTC) }
	return a
}

func leerJSON(t *testing.T, destino any, partes ...string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(partes...))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, destino); err != nil {
		t.Fatal(err)
	}
}

// Recorre una corrida completa con las páginas oficiales guardadas: leer,
// ubicar en PostGIS, exportar, publicar, y volver a empezar en otra base.
func TestActualizarDeExtremoAExtremo(t *testing.T) {
	ctx := context.Background()
	salida, estado := t.TempDir(), t.TempDir()
	if d := os.Getenv("CORRIENTE_MUESTRA"); d != "" {
		salida = d // deja los archivos para probar la web con ellos
	}
	red := prueba.Oficial(t)
	// Quito seguía publicando el PDF del 17 de octubre.
	quito := "https://www.eeq.com.ec/documents/d/empresa-electrica-quito/mantenimientos-eeq"
	pdf, err := os.ReadFile("../../testdata/mae-eeq-2026-10-17.pdf")
	if err != nil {
		t.Fatal(err)
	}
	red.Paginas[quito] = pdf
	o := opciones{salida: salida, estado: estado}
	if err := actualizar(ctx, abrir(t), red, o, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}

	var d publicar.Datos
	leerJSON(t, &d, salida, "avisos.json")
	porEmpresa := map[string]int{}
	cantones := map[string]string{}
	for _, a := range d.Avisos {
		porEmpresa[a.Empresa]++
		if len(a.Sectores) > 0 {
			cantones[a.Sectores[0].Nombre] = strings.Join(a.Cantones, ",")
		}
	}
	if porEmpresa["EEASA"] != 6 || porEmpresa["ELEPCO"] != 2 {
		t.Errorf("avisos por empresa = %v", porEmpresa)
	}
	for sector, canton := range map[string]string{
		"San José de Ayora": "1702", // parroquia de Cayambe
		"Ayora":             "1702", // el nombre corto de la misma parroquia
		"Moronga":           "1704", // Moronga no figura, pero Tocachi sí: Pedro Moncayo
		"Las Parcelas":      "0404", // el motivo nombra la ciudad de Mira
		"Perpetuo Socorro":  "1603",
	} {
		if cantones[sector] != canton {
			t.Errorf("%s quedó en %q, debía ser %q", sector, cantones[sector], canton)
		}
	}
	sinHora := map[string]string{}
	for _, s := range d.SinHora {
		if s.Titulo != nil && s.Canton != nil {
			sinHora[*s.Titulo] = *s.Canton
		}
	}
	if sinHora["Corralón de Cojitambo"] != "0301" {
		t.Errorf("avisos sin hora = %v", sinHora)
	}
	for _, e := range d.Empresas {
		if e.Codigo == "EEQ" && (e.Lectura == nil || !e.Lectura.Bien || e.UltimoAviso == nil || e.UltimoAviso.Month() != time.October) {
			t.Errorf("el último aviso de Quito es de octubre: %+v %v", e.Lectura, e.UltimoAviso)
		}
		if e.Codigo == "EERSA" && (e.Lectura != nil || e.Nota == nil) {
			t.Errorf("Riobamba no se lee y tiene que decir por qué: %+v", e)
		}
	}

	calendario, err := os.ReadFile(filepath.Join(salida, "calendarios", "1801.ics"))
	if err != nil {
		t.Fatal(err)
	}
	// Tres cortes escritos para Ambato y uno que no dice el cantón.
	if n := strings.Count(string(calendario), "BEGIN:VEVENT"); n != 4 || strings.Count(string(calendario), "Posible corte") < 1 {
		t.Errorf("el calendario de Ambato tiene %d cortes:\n%s", n, calendario)
	}

	// Otra corrida en una base nueva, con el estado de la anterior. Ambato quita
	// un aviso y Emelnorte no vuelve a pedir las páginas viejas.
	red2 := prueba.Oficial(t)
	ambato := "https://www.eeasa.com.ec/trabajos-programados/"
	texto := string(red2.Paginas[ambato])
	i := strings.LastIndex(texto, "<div>")
	red2.Paginas[ambato] = []byte(texto[:i] + texto[i+strings.Index(texto[i:], "</div>")+6:])
	salida = t.TempDir()
	despues := abrir(t)
	despues.Ahora = func() time.Time { return time.Date(2026, 12, 25, 0, 17, 0, 0, time.UTC) }
	if err := actualizar(ctx, despues, red2, opciones{salida: salida, estado: estado}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if n := len(red2.Pedidas); n >= len(red.Pedidas) {
		t.Errorf("la segunda corrida pidió %d páginas y la primera %d", n, len(red.Pedidas))
	}
	var d2 publicar.Datos
	leerJSON(t, &d2, salida, "avisos.json")
	if len(d2.Avisos) != len(d.Avisos) {
		t.Errorf("no debía haber avisos nuevos ni perdidos: %d y %d", len(d.Avisos), len(d2.Avisos))
	}
	retirados := 0
	for _, a := range d2.Avisos {
		if a.Retirado != nil {
			retirados++
			if a.Cantones[0] != "1603" {
				t.Errorf("retirado = %+v", a)
			}
		}
	}
	if retirados != 1 {
		t.Errorf("retirados = %d, debía ser 1", retirados)
	}
	for _, e := range d2.Empresas {
		if e.Codigo == "EEQ" && (e.Lectura == nil || e.Lectura.Bien || e.Lectura.Buena == nil) {
			t.Errorf("Quito dejó de responder y tiene que constar: %+v", e.Lectura)
		}
	}
}

// Si algo guardado todavía lleva un nombre, la siguiente corrida lo quita.
func TestLoGuardadoSeVuelveALimpiar(t *testing.T) {
	ctx := context.Background()
	estado := t.TempDir()
	if err := actualizar(ctx, abrir(t), prueba.Oficial(t), opciones{salida: t.TempDir(), estado: estado, solo: "emelnorte"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(estado, "aviso.jsonl")
	antes, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	sucio := strings.Replace(string(antes), "en una propiedad particular", "en la propiedad del sr. fulano mengano", 1)
	if sucio == string(antes) {
		t.Fatal("ningún aviso de muestra habla de una propiedad particular")
	}
	if err := os.WriteFile(ruta, []byte(sucio), 0o600); err != nil {
		t.Fatal(err)
	}
	salida := t.TempDir()
	if err := actualizar(ctx, abrir(t), prueba.Oficial(t), opciones{salida: salida, estado: estado, solo: "emelnorte"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{ruta, filepath.Join(salida, "avisos.csv"), filepath.Join(salida, "avisos.json")} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(string(b)), "fulano") {
			t.Errorf("%s todavía tiene el nombre", filepath.Base(f))
		}
	}
}

func TestSiNadaRespondeLoDiceYPublicaIgual(t *testing.T) {
	salida := t.TempDir()
	err := actualizar(context.Background(), abrir(t), &prueba.Red{}, opciones{salida: salida}, &bytes.Buffer{})
	if err != errNadaLeido {
		t.Fatalf("error = %v", err)
	}
	var d publicar.Datos
	leerJSON(t, &d, salida, "avisos.json")
	if len(d.Avisos) != 0 || d.Empresas[0].Codigo == "" {
		t.Fatalf("datos = %+v", d)
	}
}
