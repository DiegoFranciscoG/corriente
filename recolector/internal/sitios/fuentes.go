package sitios

import (
	"regexp"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/territorio"
)

const (
	cnel      = "https://www.cnelep.gob.ec/trabajos-programados/?unidad="
	galapagos = "https://www.elecgalapagos.com.ec/category/mantenimiento-programado-"
)

var (
	rutaEmelnorte = regexp.MustCompile(`^/suspension-`)
	rutaGalapagos = regexp.MustCompile(`^/\d{4}/\d{2}/\d{2}/mantenimientos?-programados?-`)
)

// Fuentes son las páginas que se visitan en cada corrida. Faltan Riobamba y la
// Empresa del Sur a propósito: sus sitios no dejan entrar a un programa.
func Fuentes() []Fuente {
	fs := []Fuente{
		{Nombre: "ambato", Empresa: "EEASA", URL: "https://www.eeasa.com.ec/trabajos-programados/", leer: unaPagina},
		{Nombre: "emelnorte", Empresa: "EMELNORTE", URL: "https://www.emelnorte.com/category/trabajos-programados/", leer: entradas(rutaEmelnorte)},
		{Nombre: "galapagos-santa-cruz", Empresa: "GALAPAGOS", URL: galapagos + "santa-cruz/", Canton: "2003", leer: entradas(rutaGalapagos)},
		{Nombre: "galapagos-san-cristobal", Empresa: "GALAPAGOS", URL: galapagos + "san-cristobal/", Canton: "2001", leer: entradas(rutaGalapagos)},
		{Nombre: "galapagos-isabela", Empresa: "GALAPAGOS", URL: galapagos + "isabela/", Canton: "2002", leer: entradas(rutaGalapagos)},
		{Nombre: "cotopaxi", Empresa: "ELEPCO", URL: "https://elepcosa.com.ec/suspensiones/", leer: calendario},
		{Nombre: "azogues", Empresa: "AZOGUES", URL: "https://www.eea.gob.ec/noticias/", leer: noticias},
		{Nombre: "centrosur", Empresa: "CENTROSUR", URL: "https://www.centrosur.gob.ec/suspensiones-programadas/", leer: centrosur},
		{Nombre: "quito", Empresa: "EEQ", URL: "https://www.eeq.com.ec/documents/d/empresa-electrica-quito/mantenimientos-eeq", leer: unPDF},
		{Nombre: "ministerio", URL: "https://www.ambienteyenergia.gob.ec/mantenimientoseedprogramados/", leer: ministerio},
	}
	// Una pestaña por unidad de negocio; el nombre es el que usa la propia página.
	for _, u := range [][2]string{
		{"CNEL-BOL", "bolivar"}, {"CNEL-ORO", "eloro"}, {"CNEL-ESM", "esmeralda"}, {"CNEL-GYE", "guayaquil"},
		{"CNEL-GLR", "guayaslosrios"}, {"CNEL-LRS", "losrios"}, {"CNEL-MAN", "manabi"}, {"CNEL-MIL", "milagro"},
		{"CNEL-STE", "santaelena"}, {"CNEL-STD", "santodomingo"}, {"CNEL-SUC", "sucumbios"},
	} {
		fs = append(fs, Fuente{Nombre: "cnel-" + u[1], Empresa: u[0], URL: cnel + u[1], leer: unidadCNEL})
	}
	return fs
}

// Nuevo arma un lector con la red y la memoria dadas.
func Nuevo(r Red, m Memoria, t *territorio.Territorio) *Lector {
	return &Lector{Red: r, Memoria: m, Territorio: t, PDF: Poppler{}, Ahora: ahora}
}
