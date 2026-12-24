package pagina

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

const ejemplo = `<html><head><meta property="article:published_time" content="2026-12-18T05:08:41+00:00"></head>
<body><nav><a href="/menu/">Menú</a></nav>
<article>
 <h1>Suspensión de   servicio</h1>
 <p><strong>HORA:</strong> DE 08:00<br>A 12:00</p>
 <p>Mira el <a href="/aviso/2/#fotos">aviso 2</a></p>
 <table><tr><td>MARÍA PÉREZ</td><td>cuenta 1234567</td><td><a href="/suspensiones/dia-19/">19</a></td></tr></table>
 <iframe src="/archivos/cronograma.pdf"></iframe>
 <a href="https://otro-sitio.example/">fuera</a><a href="mailto:x@y.ec">correo</a>
 <abbr title="2026-12-19">diciembre 19</abbr><img src="a.jpg">
 <script>var x = "no es texto"</script>
</article><footer>Pie</footer></body></html>`

func TestLeer(t *testing.T) {
	base, _ := url.Parse("https://empresa.example/avisos/")
	p, err := Leer(strings.NewReader(ejemplo), base)
	if err != nil {
		t.Fatal(err)
	}
	if p.Titulo != "Suspensión de servicio" || p.Publicado.Format("2006-01-02") != "2026-12-18" || p.Imagenes != 1 {
		t.Errorf("página = %+v", p)
	}
	quiere := []string{"Suspensión de servicio", "HORA: DE 08:00", "A 12:00", "Mira el aviso 2", "fueracorreo diciembre 19"}
	if !reflect.DeepEqual(p.Lineas, quiere) {
		t.Errorf("líneas = %q", p.Lineas)
	}
	var enlaces []string
	for _, e := range p.Enlaces {
		enlaces = append(enlaces, e.URL)
	}
	if !reflect.DeepEqual(enlaces, []string{
		"https://empresa.example/aviso/2/",
		"https://empresa.example/suspensiones/dia-19/",
		"https://empresa.example/archivos/cronograma.pdf",
	}) {
		t.Errorf("enlaces = %q", enlaces)
	}
	if !reflect.DeepEqual(p.Fechas, []string{"2026-12-19"}) {
		t.Errorf("fechas = %q", p.Fechas)
	}
	if strings.Contains(strings.Join(p.Lineas, " "), "MARÍA") {
		t.Error("el texto de las tablas no debe salir de aquí")
	}
}

func TestVariosArticulosUsanMain(t *testing.T) {
	base, _ := url.Parse("https://empresa.example/")
	p, _ := Leer(strings.NewReader(`<main><article>uno</article><article>dos</article></main>`), base)
	if !reflect.DeepEqual(p.Lineas, []string{"uno", "dos"}) {
		t.Errorf("líneas = %q", p.Lineas)
	}
}
