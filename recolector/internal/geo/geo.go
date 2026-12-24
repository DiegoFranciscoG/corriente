// Package geo lee los barrios, comunidades y sectores con nombre de
// OpenStreetMap, que sirven para saber de qué cantón es un sector.
package geo

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Lugar es un barrio, comunidad o sector con un punto.
type Lugar struct {
	Nombre   string  `json:"nombre"`
	Tipo     string  `json:"tipo"`
	Lon      float64 `json:"lon"`
	Lat      float64 `json:"lat"`
	OrigenID string  `json:"origen_id"`
}

// lugares de OSM que sirven para ubicar sectores de un aviso.
var tiposPlace = map[string]string{
	"neighbourhood": "barrio", "suburb": "barrio", "quarter": "barrio",
	"hamlet": "comunidad", "village": "comunidad", "isolated_dwelling": "comunidad",
	"locality": "sector", "town": "sector",
}

type overpass struct {
	Elements []struct {
		Type   string                      `json:"type"`
		ID     int64                       `json:"id"`
		Lat    float64                     `json:"lat"`
		Lon    float64                     `json:"lon"`
		Center *struct{ Lat, Lon float64 } `json:"center"`
		Tags   map[string]string           `json:"tags"`
	} `json:"elements"`
}

// LeerLugaresOSM convierte la respuesta de Overpass en lugares con punto.
func LeerLugaresOSM(r io.Reader) ([]Lugar, error) {
	var o overpass
	if err := json.NewDecoder(r).Decode(&o); err != nil {
		return nil, fmt.Errorf("respuesta de Overpass ilegible: %w", err)
	}
	var out []Lugar
	for _, e := range o.Elements {
		tipo, ok := tiposPlace[e.Tags["place"]]
		nombre := strings.TrimSpace(e.Tags["name"])
		if !ok || nombre == "" {
			continue
		}
		lat, lon := e.Lat, e.Lon
		if e.Center != nil {
			lat, lon = e.Center.Lat, e.Center.Lon
		}
		if lat == 0 && lon == 0 {
			continue
		}
		out = append(out, Lugar{Nombre: nombre, Tipo: tipo, Lat: lat, Lon: lon, OrigenID: fmt.Sprintf("%s/%d", e.Type, e.ID)})
	}
	return out, nil
}

// ConsultaOverpass arma la consulta de lugares con nombre para las provincias
// dadas por su código ISO 3166-2 (EC-T es Tungurahua, EC-I Imbabura).
func ConsultaOverpass(iso []string) string {
	return fmt.Sprintf(`[out:json][timeout:180];
area["ISO3166-2"~"^(%s)$"]->.zona;
nwr(area.zona)["place"~"^(neighbourhood|suburb|quarter|hamlet|village|isolated_dwelling|locality|town)$"]["name"];
out center tags;`, strings.Join(iso, "|"))
}
