// Package pdf extrae bloques de texto con su posición usando
// `pdftotext -bbox-layout` (poppler-utils).
package pdf

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

// Bloque es un bloque de texto con su caja en puntos PDF (origen arriba a la izquierda).
type Bloque struct {
	Pagina int     `json:"pagina"`
	X0     float64 `json:"x0"`
	Y0     float64 `json:"y0"`
	X1     float64 `json:"x1"`
	Y1     float64 `json:"y1"`
	Texto  string  `json:"texto"`
}

// Extraer ejecuta pdftotext sobre el archivo y devuelve sus bloques.
func Extraer(ctx context.Context, ruta string) ([]Bloque, error) {
	salida, err := ejecutar(ctx, ruta)
	if err != nil {
		return nil, err
	}
	return LeerBBox(salida)
}

// ExtraerPalabras devuelve cada palabra con su caja. Sirve para tablas de filas
// apretadas, donde pdftotext junta varias celdas en un mismo bloque.
func ExtraerPalabras(ctx context.Context, ruta string) ([]Bloque, error) {
	salida, err := ejecutar(ctx, ruta)
	if err != nil {
		return nil, err
	}
	return LeerPalabras(salida)
}

func ejecutar(ctx context.Context, ruta string) (*bytes.Buffer, error) {
	ctx, cancelar := context.WithTimeout(ctx, 60*time.Second)
	defer cancelar()
	var salida, errores bytes.Buffer
	cmd := exec.CommandContext(ctx, "pdftotext", "-bbox-layout", "-enc", "UTF-8", ruta, "-")
	cmd.Stdout = &salida
	cmd.Stderr = &errores
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pdftotext: %w: %s", err, strings.TrimSpace(errores.String()))
	}
	return &salida, nil
}

type palabra struct {
	X0    float64 `xml:"xMin,attr"`
	Y0    float64 `xml:"yMin,attr"`
	X1    float64 `xml:"xMax,attr"`
	Y1    float64 `xml:"yMax,attr"`
	Texto string  `xml:",chardata"`
}

type xhtml struct {
	Paginas []struct {
		Flujos []struct {
			Bloques []struct {
				X0     float64 `xml:"xMin,attr"`
				Y0     float64 `xml:"yMin,attr"`
				X1     float64 `xml:"xMax,attr"`
				Y1     float64 `xml:"yMax,attr"`
				Lineas []struct {
					Palabras []palabra `xml:"word"`
				} `xml:"line"`
			} `xml:"block"`
		} `xml:"flow"`
	} `xml:"body>doc>page"`
}

// LeerBBox interpreta la salida XHTML de `pdftotext -bbox-layout`.
func LeerBBox(r io.Reader) ([]Bloque, error) {
	doc, err := decodificar(r)
	if err != nil {
		return nil, err
	}
	var bloques []Bloque
	for p, pagina := range doc.Paginas {
		for _, flujo := range pagina.Flujos {
			for _, b := range flujo.Bloques {
				var palabras []string
				for _, l := range b.Lineas {
					for _, p := range l.Palabras {
						palabras = append(palabras, p.Texto)
					}
				}
				texto := strings.Join(palabras, " ")
				if strings.TrimSpace(texto) == "" {
					continue
				}
				bloques = append(bloques, Bloque{Pagina: p + 1, X0: b.X0, Y0: b.Y0, X1: b.X1, Y1: b.Y1, Texto: texto})
			}
		}
	}
	return bloques, nil
}

// LeerPalabras interpreta la misma salida, palabra por palabra.
func LeerPalabras(r io.Reader) ([]Bloque, error) {
	doc, err := decodificar(r)
	if err != nil {
		return nil, err
	}
	var out []Bloque
	for n, pagina := range doc.Paginas {
		for _, flujo := range pagina.Flujos {
			for _, b := range flujo.Bloques {
				for _, l := range b.Lineas {
					for _, p := range l.Palabras {
						if t := strings.TrimSpace(p.Texto); t != "" {
							out = append(out, Bloque{Pagina: n + 1, X0: p.X0, Y0: p.Y0, X1: p.X1, Y1: p.Y1, Texto: t})
						}
					}
				}
			}
		}
	}
	return out, nil
}

func decodificar(r io.Reader) (xhtml, error) {
	dec := xml.NewDecoder(r)
	dec.Strict = false
	dec.AutoClose = xml.HTMLAutoClose
	dec.Entity = xml.HTMLEntity
	var doc xhtml
	if err := dec.Decode(&doc); err != nil {
		return doc, fmt.Errorf("salida de pdftotext ilegible: %w", err)
	}
	return doc, nil
}
