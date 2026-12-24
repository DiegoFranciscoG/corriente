// Package aviso define lo que se lee de una empresa: cortes con hora, documentos
// que los contienen y el resultado de cada intento de lectura.
package aviso

import (
	"time"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/sectores"
)

// Corte es un corte de luz anunciado, con día y hora.
type Corte struct {
	Inicio, Fin time.Time
	// Texto es lo que escribió la empresa en el campo de sectores. Vacío si los
	// sectores solo están dentro de una imagen.
	Texto    string
	Sectores []sectores.Sector
	Motivo   string
	// Provincia es el nombre escrito en el documento; Canton, el código DPA.
	Provincia string
	Canton    string
	Confianza float64
}

// Documento es una página o un PDF ya leído.
type Documento struct {
	Empresa   string
	URL       string
	Tipo      string // "html" o "pdf"
	SHA256    string
	Bytes     int
	Titulo    string
	Publicado time.Time
	// Para es el día del corte cuando se conoce el día pero no la hora.
	Para   time.Time
	Canton string
	Cortes []Corte
	// Dudas explica qué partes no se pudieron leer con seguridad.
	Dudas []string
	// Completo indica que el documento lista todo lo vigente en esa dirección:
	// si un corte futuro ya no está, la empresa lo retiró o lo cambió.
	Completo bool
}

// Lectura es el resultado de visitar una fuente.
type Lectura struct {
	Fuente     string
	Empresa    string // vacío si la fuente reúne varias empresas
	URL        string
	En         time.Time
	Bien       bool
	Detalle    string
	Documentos []Documento
}
