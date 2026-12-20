// Package geo lee las capas geográficas que alimentan la ubicación de sectores:
// parroquias del INEC (GeoJSON exportado de la capa "Parroquias del Ecuador")
// y lugares con nombre de OpenStreetMap (respuesta JSON de Overpass).
package geo

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Division es una provincia, cantón o parroquia con código DPA del INEC.
type Division struct {
	DPA      string          `json:"dpa"`
	Nivel    string          `json:"nivel"`
	Nombre   string          `json:"nombre"`
	Padre    string          `json:"padre,omitempty"`
	Geometry json.RawMessage `json:"-"` // GeoJSON; solo en parroquias
}

// Lugar es un barrio, comunidad o sector con un punto.
type Lugar struct {
	Nombre   string  `json:"nombre"`
	Tipo     string  `json:"tipo"`
	Lon      float64 `json:"lon"`
	Lat      float64 `json:"lat"`
	OrigenID string  `json:"origen_id"`
}

type coleccion struct {
	Features []struct {
		Properties map[string]any  `json:"properties"`
		Geometry   json.RawMessage `json:"geometry"`
	} `json:"features"`
}

// LeerParroquias devuelve provincias, cantones y parroquias (en ese orden)
// a partir del GeoJSON de parroquias del INEC. Las provincias y cantones
// salen sin geometría; se calculan en la base con ST_Union.
func LeerParroquias(r io.Reader) ([]Division, error) {
	var c coleccion
	if err := json.NewDecoder(r).Decode(&c); err != nil {
		return nil, fmt.Errorf("GeoJSON de parroquias ilegible: %w", err)
	}
	var provincias, cantones, parroquias []Division
	vistos := map[string]bool{}
	for i, f := range c.Features {
		p := func(k string) string { return strings.TrimSpace(fmt.Sprint(valor(f.Properties, k))) }
		cp, cc, cq := ceros(p("DPA_PROVIN"), 2), ceros(p("DPA_CANTON"), 4), ceros(p("DPA_PARROQ"), 6)
		if len(cp) != 2 || len(cc) != 4 || len(cq) != 6 || cc[:2] != cp || cq[:4] != cc {
			return nil, fmt.Errorf("parroquia %d con códigos DPA inconsistentes: %q %q %q", i, cp, cc, cq)
		}
		if len(f.Geometry) == 0 || string(f.Geometry) == "null" {
			return nil, fmt.Errorf("parroquia %s sin geometría", cq)
		}
		if !vistos[cp] {
			vistos[cp] = true
			provincias = append(provincias, Division{DPA: cp, Nivel: "provincia", Nombre: titulo(p("DPA_DESPRO"))})
		}
		if !vistos[cc] {
			vistos[cc] = true
			cantones = append(cantones, Division{DPA: cc, Nivel: "canton", Nombre: titulo(p("DPA_DESCAN")), Padre: cp})
		}
		if !vistos[cq] {
			vistos[cq] = true
			parroquias = append(parroquias, Division{DPA: cq, Nivel: "parroquia", Nombre: titulo(p("DPA_DESPAR")), Padre: cc, Geometry: f.Geometry})
		}
	}
	return append(append(provincias, cantones...), parroquias...), nil
}

// valor busca la propiedad sin importar mayúsculas (la capa a veces cambia el formato).
func valor(m map[string]any, clave string) any {
	if v, ok := m[clave]; ok {
		return v
	}
	for k, v := range m {
		if strings.EqualFold(k, clave) {
			return v
		}
	}
	return ""
}

func ceros(s string, n int) string {
	s = strings.TrimSuffix(s, ".0")
	for len(s) > 0 && len(s) < n {
		s = "0" + s
	}
	return s
}

// titulo pasa "SAN JOAQUIN" a "San Joaquin" conservando conectores en minúscula.
func titulo(s string) string {
	palabras := strings.Fields(strings.ToLower(s))
	for i, p := range palabras {
		if i > 0 && (p == "de" || p == "del" || p == "la" || p == "las" || p == "los" || p == "y") {
			continue
		}
		r := []rune(p)
		r[0] = []rune(strings.ToUpper(string(r[0])))[0]
		palabras[i] = string(r)
	}
	return strings.Join(palabras, " ")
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
// dadas por su código ISO 3166-2 (EC-A Azuay, EC-F Cañar, EC-S Morona Santiago).
func ConsultaOverpass(iso []string) string {
	return fmt.Sprintf(`[out:json][timeout:180];
area["ISO3166-2"~"^(%s)$"]->.zona;
nwr(area.zona)["place"~"^(neighbourhood|suburb|quarter|hamlet|village|isolated_dwelling|locality|town)$"]["name"];
out center tags;`, strings.Join(iso, "|"))
}
