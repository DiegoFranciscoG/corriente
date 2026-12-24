// Package ics escribe calendarios iCalendar (RFC 5545) que el teléfono puede
// seguir: cuando la empresa cambia o retira un corte, el calendario cambia solo.
package ics

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Evento es un corte dentro del calendario.
type Evento struct {
	ID          string // estable: el mismo corte conserva su lugar en el calendario
	Inicio, Fin time.Time
	Titulo      string
	Lugar       string
	Detalle     string
	URL         string
	Alarma      time.Time // cuándo debe sonar; vacía si no debe
	Cancelado   bool
}

// Calendario reúne los cortes de un cantón.
type Calendario struct {
	Nombre      string
	Descripcion string
	URL         string
	Generado    time.Time
	Eventos     []Evento
}

const formatoUTC = "20060102T150405Z"

// Escribir devuelve el archivo .ics.
func (c Calendario) Escribir() []byte {
	var b strings.Builder
	linea := func(clave, valor string) { b.WriteString(doblar(clave + ":" + valor)) }
	linea("BEGIN", "VCALENDAR")
	linea("VERSION", "2.0")
	linea("PRODID", "-//corriente//cortes de luz//ES")
	linea("CALSCALE", "GREGORIAN")
	linea("METHOD", "PUBLISH")
	linea("NAME", escapar(c.Nombre))
	linea("X-WR-CALNAME", escapar(c.Nombre))
	linea("X-WR-CALDESC", escapar(c.Descripcion))
	linea("X-WR-TIMEZONE", "America/Guayaquil")
	linea("REFRESH-INTERVAL;VALUE=DURATION", "PT3H")
	linea("X-PUBLISHED-TTL", "PT3H")
	if c.URL != "" {
		linea("URL", c.URL)
	}
	for _, e := range c.Eventos {
		linea("BEGIN", "VEVENT")
		linea("UID", e.ID+"@corriente")
		linea("DTSTAMP", c.Generado.UTC().Format(formatoUTC))
		linea("DTSTART", e.Inicio.UTC().Format(formatoUTC))
		linea("DTEND", e.Fin.UTC().Format(formatoUTC))
		linea("SUMMARY", escapar(e.Titulo))
		if e.Lugar != "" {
			linea("LOCATION", escapar(e.Lugar))
		}
		if e.Detalle != "" {
			linea("DESCRIPTION", escapar(e.Detalle))
		}
		if e.URL != "" {
			linea("URL", e.URL)
		}
		linea("TRANSP", "TRANSPARENT")
		if e.Cancelado {
			linea("STATUS", "CANCELLED")
			linea("SEQUENCE", "1")
		} else {
			linea("STATUS", "CONFIRMED")
			linea("SEQUENCE", "0")
			if !e.Alarma.IsZero() {
				linea("BEGIN", "VALARM")
				linea("ACTION", "DISPLAY")
				linea("DESCRIPTION", escapar(e.Titulo))
				linea("TRIGGER;VALUE=DATE-TIME", e.Alarma.UTC().Format(formatoUTC))
				linea("END", "VALARM")
			}
		}
		linea("END", "VEVENT")
	}
	linea("END", "VCALENDAR")
	return []byte(b.String())
}

var escapes = strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`)

func escapar(s string) string { return escapes.Replace(s) }

// doblar corta las líneas a 75 octetos sin partir una letra con tilde.
func doblar(s string) string {
	var b strings.Builder
	limite := 75
	for len(s) > limite {
		i := limite
		for !utf8.RuneStart(s[i]) {
			i--
		}
		b.WriteString(s[:i])
		b.WriteString("\r\n ")
		s = s[i:]
		limite = 74 // la línea que sigue ya lleva un espacio
	}
	b.WriteString(s)
	b.WriteString("\r\n")
	return b.String()
}
