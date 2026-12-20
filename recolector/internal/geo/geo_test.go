package geo

import (
	"strings"
	"testing"
)

// Datos sintéticos de prueba: dos parroquias con polígonos cuadrados.
const parroquias = `{"type":"FeatureCollection","features":[
 {"type":"Feature","properties":{"DPA_PROVIN":"01","DPA_DESPRO":"AZUAY","DPA_CANTON":"0101","DPA_DESCAN":"CUENCA","DPA_PARROQ":"010151","DPA_DESPAR":"BAÑOS"},
  "geometry":{"type":"Polygon","coordinates":[[[-79.10,-2.95],[-79.05,-2.95],[-79.05,-2.90],[-79.10,-2.90],[-79.10,-2.95]]]}},
 {"type":"Feature","properties":{"dpa_provin":1,"dpa_despro":"AZUAY","dpa_canton":101,"dpa_descan":"CUENCA","dpa_parroq":10158,"dpa_despar":"PACCHA"},
  "geometry":{"type":"Polygon","coordinates":[[[-78.95,-2.92],[-78.90,-2.92],[-78.90,-2.87],[-78.95,-2.87],[-78.95,-2.92]]]}}
]}`

func TestLeerParroquias(t *testing.T) {
	d, err := LeerParroquias(strings.NewReader(parroquias))
	if err != nil {
		t.Fatal(err)
	}
	if len(d) != 4 {
		t.Fatalf("divisiones = %+v", d)
	}
	if d[0].DPA != "01" || d[0].Nivel != "provincia" || d[0].Nombre != "Azuay" || d[0].Geometry != nil {
		t.Errorf("provincia = %+v", d[0])
	}
	if d[1].DPA != "0101" || d[1].Padre != "01" || d[1].Nombre != "Cuenca" {
		t.Errorf("cantón = %+v", d[1])
	}
	if d[3].DPA != "010158" || d[3].Nombre != "Paccha" || len(d[3].Geometry) == 0 {
		t.Errorf("parroquia con códigos numéricos = %+v", d[3])
	}
}

func TestLeerParroquiasRechazaCodigosInconsistentes(t *testing.T) {
	mal := strings.Replace(parroquias, `"DPA_CANTON":"0101"`, `"DPA_CANTON":"0201"`, 1)
	if _, err := LeerParroquias(strings.NewReader(mal)); err == nil {
		t.Fatal("se esperaba error")
	}
}

func TestLeerLugaresOSM(t *testing.T) {
	l, err := LeerLugaresOSM(strings.NewReader(`{"elements":[
	 {"type":"node","id":1,"lat":-2.89,"lon":-78.97,"tags":{"place":"neighbourhood","name":"Totoracocha"}},
	 {"type":"way","id":2,"center":{"lat":-2.91,"lon":-78.93},"tags":{"place":"village","name":"Nulti"}},
	 {"type":"node","id":3,"lat":-2.9,"lon":-79,"tags":{"place":"city","name":"Cuenca"}},
	 {"type":"node","id":4,"lat":-2.9,"lon":-79,"tags":{"place":"hamlet"}}
	]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(l) != 2 || l[0].Tipo != "barrio" || l[1].OrigenID != "way/2" || l[1].Lat != -2.91 {
		t.Fatalf("lugares = %+v", l)
	}
}

func TestTitulo(t *testing.T) {
	if got := titulo("SAN JOSÉ DE RARANGA"); got != "San José de Raranga" {
		t.Errorf("got %q", got)
	}
}
