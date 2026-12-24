package red

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLeerRobots(t *testing.T) {
	r := leerRobots(strings.NewReader(`
User-agent: otro
Disallow: /

User-agent: *
Disallow: /wp-admin/
Allow: /wp-admin/admin-ajax.php
Disallow: /privado$
`))
	casos := map[string]bool{
		"/wp-content/uploads/a.pdf": true,
		"/wp-admin/":                false,
		"/wp-admin/admin-ajax.php":  true,
		"/privado":                  false,
		"/privado/otro":             true,
	}
	for ruta, esperado := range casos {
		if r.permite(ruta) != esperado {
			t.Errorf("permite(%q) = %v", ruta, !esperado)
		}
	}
}

func TestGrupoPropioGanaAlGeneral(t *testing.T) {
	r := leerRobots(strings.NewReader("User-agent: *\nDisallow: /\n\nUser-agent: corriente\nAllow: /\n"))
	if !r.permite("/cualquier") {
		t.Error("el grupo 'corriente' debe tener prioridad")
	}
}

func cliente(srv *httptest.Server) *Cliente {
	c := Nuevo()
	c.HTTP = srv.Client()
	c.dormir = func(context.Context, time.Duration) error { return nil }
	return c
}

func TestObtenerRespetaRobotsYLimite(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != AgenteUsuario {
			t.Errorf("agente = %q", r.Header.Get("User-Agent"))
		}
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /bloqueado\n"))
		case "/grande.pdf":
			_, _ = w.Write([]byte(strings.Repeat("x", 100)))
		default:
			_, _ = w.Write([]byte("%PDF-1.4 prueba"))
		}
	}))
	defer srv.Close()
	c := cliente(srv)

	d, err := c.Obtener(context.Background(), srv.URL+"/aviso.pdf")
	if err != nil || len(d.SHA256) != 64 || string(d.Datos) != "%PDF-1.4 prueba" {
		t.Fatalf("d = %+v, err = %v", d, err)
	}
	if _, err := c.Obtener(context.Background(), srv.URL+"/bloqueado/a.pdf"); !errors.Is(err, ErrBloqueadoPorRobots) {
		t.Errorf("se esperaba bloqueo por robots, err = %v", err)
	}
	c.MaxBytes = 10
	if _, err := c.Obtener(context.Background(), srv.URL+"/grande.pdf"); err == nil {
		t.Error("se esperaba error por tamaño")
	}
	if _, err := c.Obtener(context.Background(), "http://inseguro.example/a.pdf"); err == nil {
		t.Error("solo se permite https")
	}
}

func TestRobotsInexistentePermiteYErrorDeServidorBloquea(t *testing.T) {
	codigo := http.StatusNotFound
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(codigo)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	if _, err := cliente(srv).Obtener(context.Background(), srv.URL+"/a.pdf"); err != nil {
		t.Errorf("robots 404 debe permitir: %v", err)
	}
	codigo = http.StatusServiceUnavailable
	if _, err := cliente(srv).Obtener(context.Background(), srv.URL+"/a.pdf"); err == nil {
		t.Error("robots 503 debe bloquear")
	}
}

func TestEsperaEntrePeticiones(t *testing.T) {
	c := Nuevo()
	var esperas []time.Duration
	c.dormir = func(_ context.Context, d time.Duration) error { esperas = append(esperas, d); return nil }
	ahora := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	c.ahora = func() time.Time { return ahora }
	_ = c.turno(context.Background(), "a")
	_ = c.turno(context.Background(), "a")
	_ = c.turno(context.Background(), "b")
	if len(esperas) != 1 || esperas[0] != 2*time.Second {
		t.Errorf("esperas = %v", esperas)
	}
}

func TestRobotsConComodines(t *testing.T) {
	r := leerRobots(strings.NewReader("User-agent: *\nDisallow: /*?buscar=\nDisallow: /*.zip$\nDisallow: /privado\nAllow: /privado/avisos\n"))
	for ruta, quiere := range map[string]bool{
		"/trabajos/?unidad=milagro": true,
		"/trabajos/?buscar=luz":     false,
		"/a/b.zip":                  false,
		"/a/b.zip.html":             true,
		"/privado/x":                false,
		"/privado/avisos/1":         true,
	} {
		if got := r.permite(ruta); got != quiere {
			t.Errorf("permite(%q) = %v", ruta, got)
		}
	}
}
