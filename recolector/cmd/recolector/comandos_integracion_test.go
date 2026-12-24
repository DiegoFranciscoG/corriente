//go:build integracion

package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/basedeprueba"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/prueba"
	"github.com/DiegoFranciscoG/corriente/recolector/internal/publicar"
)

func TestComandos(t *testing.T) {
	ctx := context.Background()
	var salida bytes.Buffer
	if err := ejecutar(ctx, []string{"fuentes"}, &salida); err != nil || !strings.Contains(salida.String(), "cnel-sucumbios") {
		t.Fatalf("fuentes = %v\n%s", err, salida.String())
	}
	salida.Reset()
	if err := ejecutar(ctx, []string{"leer", "--pdf", "../../testdata/mae-eeq-2026-10-17.pdf"}, &salida); err != nil || !strings.Contains(salida.String(), `"filas"`) {
		t.Fatalf("leer = %v\n%s", err, salida.String())
	}
	t.Setenv("CORRIENTE_DB_URL", basedeprueba.Nueva(t))
	estado, datos := t.TempDir(), filepath.Join(t.TempDir(), "datos")
	for _, args := range [][]string{
		{"migrar"}, {"exportar", "--estado", estado}, {"restaurar", "--estado", estado}, {"publicar", "--salida", datos},
	} {
		if err := ejecutar(ctx, args, &salida); err != nil {
			t.Errorf("%v: %v", args, err)
		}
	}
	for _, args := range [][]string{
		nil, {"nada"}, {"leer"}, {"descargar-lugares"}, {"cargar-lugares"}, {"exportar"}, {"publicar"}, {"migrar", "--mal"},
	} {
		if err := ejecutar(ctx, args, &salida); err == nil {
			t.Errorf("%v debía fallar", args)
		}
	}
}

// Un barrio de OpenStreetMap dice de qué cantón es un aviso que no lo nombra.
func TestLugaresDeOpenStreetMap(t *testing.T) {
	ctx := context.Background()
	lugares := filepath.Join(t.TempDir(), "lugares.json")
	// El punto es la plaza central de Otavalo; el nombre, el de un sector del aviso.
	if err := os.WriteFile(lugares, []byte(`{"elements":[
		{"type":"node","id":1,"lat":0.2343,"lon":-78.2611,"tags":{"place":"hamlet","name":"Lomatica"}}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	salida := t.TempDir()
	o := opciones{salida: salida, archivo: lugares, solo: "emelnorte"}
	if err := actualizar(ctx, abrir(t), prueba.Oficial(t), o, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	var d publicar.Datos
	leerJSON(t, &d, salida, "avisos.json")
	for _, a := range d.Avisos {
		if len(a.Sectores) == 3 && a.Sectores[1].Nombre == "Lomatica" {
			if len(a.Cantones) != 1 || a.Cantones[0] != "1004" {
				t.Errorf("cantones = %v", a.Cantones)
			}
			return
		}
	}
	t.Error("no se encontró el aviso de Lomatica")
}
