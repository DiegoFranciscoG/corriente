package privacidad

import "testing"

// Las frases copian la forma en que escriben las empresas; los nombres son
// inventados.
func TestLimpiar(t *testing.T) {
	casos := map[string]string{
		"MONTAJE DE TRANSFORMADOR PARA LA PROPIEDAD DEL SR. FULANO MENGANO":                     "MONTAJE DE TRANSFORMADOR para una propiedad particular",
		"PROYECTO ELECTRICO PROPIEDAD DE LA SRA. FULANA MENGANA":                                "PROYECTO ELECTRICO en una propiedad particular",
		"PROPIEDAD PRIVADA PERTENECIENTE AL INTERESADO, SR. FULANO MENGANO – SECTOR COLIMBUELA": "una propiedad particular – SECTOR COLIMBUELA",
		"REUBICACION DE RED EN LA PROPIEDAD DEL SR. FULANO MENGANO, COTACACHI":                  "REUBICACION DE RED en una propiedad particular, COTACACHI",
		"Izado de poste del Sr. Fulano de la Cruz en el sector El Portón":                       "Izado de poste de una persona particular en el sector El Portón",
		"Dr. Guillermo Real; German Valverde":                                                   "Dr. Guillermo Real; German Valverde",
		"PARROQUIA DR. MIGUEL EGAS CABEZAS":                                                     "PARROQUIA DR. MIGUEL EGAS CABEZAS",
		"SEVILLA DON BOSCO, CALLE QUITO":                                                        "SEVILLA DON BOSCO, CALLE QUITO",
		// Cualquier signo corta el nombre, no solo la coma.
		"TRABAJOS «EN LA PROPIEDAD DEL SR. FULANO MENGANO» – COTACACHI": "TRABAJOS «en una propiedad particular» – COTACACHI",
		"trabajos en la propiedad del sr. fulano mengano” cotacachi":    "trabajos en una propiedad particular” cotacachi",
		"Poste del Sr. Fulano Mengano/Colimbuela":                       "Poste de una persona particular/Colimbuela",
		"MONTAJE PARA LA SRA. FULANA M. MENGANA DE ZUTANO SE CAMBIA":    "MONTAJE PARA una persona particular SE CAMBIA",
		"Predio del Sr. Fulano Mengano 2 usuarios":                      "una propiedad particular 2 usuarios",
		"PROPIEDAD DE FULANO MENGANO, SECTOR EL EJIDO":                  "una propiedad particular, SECTOR EL EJIDO",
		"Acometida a nombre de Fulana Mengana (Mira)":                   "Acometida a nombre de una persona particular (Mira)",
		"Solicitante: Fulano Mengano; barrio Central":                   "Solicitante: una persona particular; barrio Central",
		"SR. FULANO MENGANO Y SRA. FULANA ZUTANA":                       "una persona particular Y una persona particular",
		// Lo que no es una persona se queda.
		"BARRIO NUESTRA SEÑORA DEL CARMEN":                                     "BARRIO NUESTRA SEÑORA DEL CARMEN",
		"Barrio Señor de los Milagros":                                         "Barrio Señor de los Milagros",
		"Reubicación de poste que está dentro de predio particular":            "Reubicación de poste que está dentro de predio particular",
		"Vivienda de interés social Los Ceibos":                                "Vivienda de interés social Los Ceibos",
		"ELECTRIFICACION PARA PROPIEDAD DE LA EMPRESA INTEGRACION AVICOLA ORO": "ELECTRIFICACION PARA PROPIEDAD DE LA EMPRESA INTEGRACION AVICOLA ORO",
	}
	for entrada, quiere := range casos {
		if got := Limpiar(entrada); got != quiere {
			t.Errorf("Limpiar(%q)\n  dio   %q\n  quería %q", entrada, got, quiere)
		}
	}
}
