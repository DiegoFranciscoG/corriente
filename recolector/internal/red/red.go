// Package red es un cliente HTTP respetuoso: identifica al recolector,
// respeta robots.txt, espera entre peticiones al mismo sitio y limita el
// tamaño de lo que descarga.
package red

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// AgenteUsuario identifica al recolector ante los sitios oficiales.
const AgenteUsuario = "corriente/0.1 (+https://github.com/DiegoFranciscoG/corriente)"

// ErrBloqueadoPorRobots indica que robots.txt no permite leer la URL.
var ErrBloqueadoPorRobots = errors.New("robots.txt no permite esta dirección")

// Cliente descarga documentos de sitios oficiales.
type Cliente struct {
	HTTP     *http.Client
	Espera   time.Duration // pausa mínima entre peticiones al mismo sitio
	MaxBytes int64
	mu       sync.Mutex
	ultima   map[string]time.Time
	reglas   map[string]*robots
	ahora    func() time.Time
	dormir   func(context.Context, time.Duration) error
}

// Nuevo crea un cliente con valores prudentes.
func Nuevo() *Cliente {
	return &Cliente{
		HTTP:     &http.Client{Timeout: 60 * time.Second},
		Espera:   2 * time.Second,
		MaxBytes: 20 << 20,
		ultima:   map[string]time.Time{},
		reglas:   map[string]*robots{},
		ahora:    time.Now,
		dormir: func(ctx context.Context, d time.Duration) error {
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-t.C:
				return nil
			}
		},
	}
}

// Descarga es el contenido recibido con su huella.
type Descarga struct {
	URL    string
	Datos  []byte
	SHA256 string
	Tipo   string
}

// Obtener descarga una URL https si robots.txt lo permite.
func (c *Cliente) Obtener(ctx context.Context, direccion string) (Descarga, error) {
	u, err := url.Parse(direccion)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return Descarga{}, fmt.Errorf("dirección no válida (solo https): %q", direccion)
	}
	permitido, err := c.permitido(ctx, u)
	if err != nil {
		return Descarga{}, err
	}
	if !permitido {
		return Descarga{}, fmt.Errorf("%w: %s", ErrBloqueadoPorRobots, direccion)
	}
	return c.pedir(ctx, u)
}

func (c *Cliente) pedir(ctx context.Context, u *url.URL) (Descarga, error) {
	if err := c.turno(ctx, u.Host); err != nil {
		return Descarga{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Descarga{}, err
	}
	req.Header.Set("User-Agent", AgenteUsuario)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Descarga{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return Descarga{}, &ErrEstado{URL: u.String(), Codigo: resp.StatusCode}
	}
	datos, err := io.ReadAll(io.LimitReader(resp.Body, c.MaxBytes+1))
	if err != nil {
		return Descarga{}, err
	}
	if int64(len(datos)) > c.MaxBytes {
		return Descarga{}, fmt.Errorf("%s supera el límite de %d bytes", u, c.MaxBytes)
	}
	suma := sha256.Sum256(datos)
	return Descarga{URL: u.String(), Datos: datos, SHA256: hex.EncodeToString(suma[:]), Tipo: resp.Header.Get("Content-Type")}, nil
}

// ErrEstado es una respuesta HTTP distinta de 200.
type ErrEstado struct {
	URL    string
	Codigo int
}

func (e *ErrEstado) Error() string { return fmt.Sprintf("%s respondió %d", e.URL, e.Codigo) }

func (c *Cliente) turno(ctx context.Context, sitio string) error {
	c.mu.Lock()
	espera := c.ultima[sitio].Add(c.Espera).Sub(c.ahora())
	if espera < 0 {
		espera = 0
	}
	c.ultima[sitio] = c.ahora().Add(espera)
	c.mu.Unlock()
	if espera > 0 {
		return c.dormir(ctx, espera)
	}
	return nil
}

// permitido consulta (y guarda) robots.txt del sitio. Según RFC 9309: si no
// existe (4xx) todo está permitido; si el sitio falla (5xx o red), nada.
func (c *Cliente) permitido(ctx context.Context, u *url.URL) (bool, error) {
	c.mu.Lock()
	r, ok := c.reglas[u.Host]
	c.mu.Unlock()
	if !ok {
		ru := &url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/robots.txt"}
		d, err := c.pedir(ctx, ru)
		var estado *ErrEstado
		switch {
		case err == nil:
			r = leerRobots(strings.NewReader(string(d.Datos)))
		case errors.As(err, &estado) && estado.Codigo >= 400 && estado.Codigo < 500:
			r = &robots{}
		default:
			return false, fmt.Errorf("no se pudo leer robots.txt de %s: %w", u.Host, err)
		}
		c.mu.Lock()
		c.reglas[u.Host] = r
		c.mu.Unlock()
	}
	return r.permite(u.RequestURI()), nil
}

type regla struct {
	permitir bool
	prefijo  string
}

type robots struct{ reglas []regla }

// leerRobots toma las reglas del grupo "corriente" si existe; si no, las de "*".
func leerRobots(r io.Reader) *robots {
	grupos := map[string][]regla{}
	var agentes []string
	enReglas := false
	s := bufio.NewScanner(r)
	for s.Scan() {
		linea := s.Text()
		if i := strings.IndexByte(linea, '#'); i >= 0 {
			linea = linea[:i]
		}
		clave, valor, ok := strings.Cut(linea, ":")
		if !ok {
			continue
		}
		clave = strings.ToLower(strings.TrimSpace(clave))
		valor = strings.TrimSpace(valor)
		switch clave {
		case "user-agent":
			if enReglas {
				agentes = nil
				enReglas = false
			}
			agentes = append(agentes, strings.ToLower(valor))
		case "allow", "disallow":
			enReglas = true
			if valor == "" {
				continue
			}
			for _, a := range agentes {
				grupos[a] = append(grupos[a], regla{permitir: clave == "allow", prefijo: valor})
			}
		}
	}
	if g, ok := grupos["corriente"]; ok {
		return &robots{g}
	}
	return &robots{grupos["*"]}
}

// permite aplica la regla más larga que calce; en empate gana allow. Un "*"
// dentro de la regla calza con cualquier texto y un "$" al final la hace exacta.
func (r *robots) permite(ruta string) bool {
	if ruta == "" {
		ruta = "/"
	}
	mejor, permitir := -1, true
	for _, rg := range r.reglas {
		if !calza(rg.prefijo, ruta) {
			continue
		}
		if n := len(rg.prefijo); n > mejor || (n == mejor && rg.permitir) {
			mejor, permitir = n, rg.permitir
		}
	}
	return permitir
}

func calza(patron, ruta string) bool {
	exacto := strings.HasSuffix(patron, "$")
	partes := strings.Split(strings.TrimSuffix(patron, "$"), "*")
	if !strings.HasPrefix(ruta, partes[0]) {
		return false
	}
	resto := ruta[len(partes[0]):]
	for i, p := range partes[1:] {
		if exacto && i == len(partes)-2 {
			return strings.HasSuffix(resto, p)
		}
		j := strings.Index(resto, p)
		if j < 0 {
			return false
		}
		resto = resto[j+len(p):]
	}
	return !exacto || resto == ""
}
