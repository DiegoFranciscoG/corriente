package ics

import (
	"strings"
	"testing"
	"time"
)

func TestEscribir(t *testing.T) {
	ini := time.Date(2026, 12, 26, 3, 0, 0, 0, time.FixedZone("ECT", -5*3600))
	c := Calendario{
		Nombre: "Cortes de luz en Ambato", Generado: ini,
		Eventos: []Evento{
			{ID: "abc", Inicio: ini, Fin: ini.Add(3 * time.Hour), Titulo: "Corte de luz: Quito, Sucre; Rocafuerte",
				Detalle: strings.Repeat("Reubicación de línea ", 12) + "\nfin", URL: "https://www.eeasa.com.ec/trabajos-programados/",
				Alarma: ini.Add(-7 * time.Hour)},
			{ID: "def", Inicio: ini, Fin: ini.Add(time.Hour), Titulo: "Retirado", Cancelado: true, Alarma: ini},
		},
	}
	texto := string(c.Escribir())
	for _, l := range strings.Split(strings.TrimSuffix(texto, "\r\n"), "\r\n") {
		if len(l) > 75 {
			t.Errorf("línea de %d octetos: %q", len(l), l)
		}
		if strings.Contains(l, "\n") || !strings.HasPrefix(strings.ToValidUTF8(l, "?"), l) {
			t.Errorf("línea rota: %q", l)
		}
	}
	plano := strings.ReplaceAll(texto, "\r\n ", "")
	for _, x := range []string{
		"UID:abc@corriente", "DTSTART:20261226T080000Z", "DTEND:20261226T110000Z",
		`SUMMARY:Corte de luz: Quito\, Sucre\; Rocafuerte`, `Reubicación de línea \nfin`,
		"STATUS:CANCELLED\r\nSEQUENCE:1", "TRIGGER;VALUE=DATE-TIME:20261226T010000Z", "REFRESH-INTERVAL;VALUE=DURATION:PT3H",
	} {
		if !strings.Contains(plano, x) {
			t.Errorf("falta %q en:\n%s", x, plano)
		}
	}
	if strings.Count(texto, "BEGIN:VALARM") != 1 {
		t.Error("un corte retirado no debe avisar")
	}
}
