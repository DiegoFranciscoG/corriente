// Package db expone las migraciones SQL embebidas en el binario.
package db

import "embed"

// Migraciones contiene los archivos .sql en orden lexicográfico.
//
//go:embed migraciones/*.sql
var Migraciones embed.FS
