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
		"ELECTRIFICACION PARA PROPIEDAD DE LA EMPRESA INTEGRACION AVICOLA ORO":                  "ELECTRIFICACION PARA PROPIEDAD DE LA EMPRESA INTEGRACION AVICOLA ORO",
	}
	for entrada, quiere := range casos {
		if got := Limpiar(entrada); got != quiere {
			t.Errorf("Limpiar(%q)\n  dio   %q\n  quería %q", entrada, got, quiere)
		}
	}
}
