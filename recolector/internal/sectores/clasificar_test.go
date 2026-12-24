package sectores

import (
	"fmt"
	"strings"
	"testing"
)

func forma(ss []Sector) string {
	var out []string
	for _, s := range ss {
		if s.EsVia {
			out = append(out, "vía:"+s.Texto)
		} else {
			out = append(out, s.Texto)
		}
	}
	return strings.Join(out, " | ")
}

// Textos de avisos oficiales vistos el 24 de diciembre de 2026.
func TestClasificar(t *testing.T) {
	casos := map[string]string{
		"MORONGA, TOCACHI": "MORONGA | TOCACHI",
		"CALLES BOLIVAR ENTRE GUAYAQUIL Y CONSTANTINO FERNANDEZ, ELOY ALFARO, MERA, MONTALVO, CUENCA, SECTOR UNIVERSIDAD INDOAMÉRICA": "vía:CALLES BOLIVAR ENTRE GUAYAQUIL y CONSTANTINO FERNANDEZ | vía:ELOY ALFARO | vía:MERA | vía:MONTALVO | vía:CUENCA | UNIVERSIDAD INDOAMÉRICA",
		"AYORA, CALLE QUITO Y AV. DEL EJERCITO, SE DESCONECTARÁ UN TRANSFORMADOR PRIVADO (37,5KVA) DE USO PUBLICO":                    "AYORA | vía:CALLE QUITO | vía:AV. DEL EJERCITO",
		"San José de Ayora, desconexión de seccionador 1S100T en poste 21306":                                                         "San José de Ayora",
		"CLIENTES DEL SECTOR CALLE ANTONIO VALLEJO VIA AL CEMENTERIO":                                                                 "vía:CALLE ANTONIO VALLEJO VIA AL CEMENTERIO",
		"GRANJA SALINAS (1 USUARIO – 50 KVA)":                                                                                         "GRANJA SALINAS",
		"PISQUER ALTO 1 TRANSFORMADOR":                                                                                                "PISQUER ALTO",
		"Granja Salinas (1 Usuario), Cascajo":                                                                                         "Granja Salinas | Cascajo",
		"Barrio Central (Poza, Iguana Crossing), El Cura":                                                                             "Barrio Central (Poza, Iguana Crossing) | El Cura",
		"Barrio Los Jelíes; Calles Miconia, Roca Unión y El Coral":                                                                    "Barrio Los Jelíes | vía:Calles Miconia | vía:Roca Unión | vía:El Coral",
	}
	for texto, quiere := range casos {
		if got := forma(Clasificar(texto)); got != quiere {
			t.Errorf("Clasificar(%q)\n  dio    %s\n  quería %s", texto, got, quiere)
		}
	}
}

func TestLegible(t *testing.T) {
	casos := [][3]string{
		{"MORONGA, TOCACHI", "Moronga, Tocachi", "Moronga, tocachi"},
		{"CAMBIO DE ESTRUCTURAS EN MV", "Cambio de Estructuras en MV", "Cambio de estructuras en MV"},
		{"LUIS A MARTÍNEZ, VIA A BAÑOS", "Luis A Martínez, Via a Baños", "Luis a martínez, via a baños"},
		{"HACIENDA SAN ESTEBAN BAJO", "Hacienda San Esteban Bajo", "Hacienda San Esteban Bajo"},
		{"TRANSFORMADOR 1A10T # 19445", "Transformador 1A10T # 19445", "Transformador 1A10T # 19445"},
		{"Las Parcelas y Vía Chontahuasi", "Las Parcelas y Vía Chontahuasi", "Las Parcelas y Vía Chontahuasi"},
		{"PASO LATERAL SUR Y MIRADOR DE HUACHI", "Paso Lateral Sur y Mirador de Huachi", "Paso lateral sur y mirador de huachi"},
	}
	for _, c := range casos {
		if l, f := Legible(c[0]), Frase(c[0]); l != c[1] || f != c[2] {
			t.Errorf("%s", fmt.Sprintf("%q: Legible = %q, Frase = %q", c[0], l, f))
		}
	}
}
