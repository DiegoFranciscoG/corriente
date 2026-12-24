// Package datos lleva dentro del binario la división política del país, el
// catálogo de empresas eléctricas y el área que sirve cada una.
package datos

import "embed"

// Territorio contiene divisiones.csv, cantones.geojson, empresas.csv y areas.csv.
//
//go:embed territorio/*.csv territorio/*.geojson
var Territorio embed.FS
