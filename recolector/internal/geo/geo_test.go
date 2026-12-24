package geo

import (
	"strings"
	"testing"
)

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
