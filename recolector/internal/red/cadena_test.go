package red

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type emisor struct {
	cert  *x509.Certificate
	clave *ecdsa.PrivateKey
}

func emitir(t *testing.T, nombre string, ca bool, padre *emisor, firmante string) *emisor {
	t.Helper()
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	serie, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
	p := &x509.Certificate{
		SerialNumber: serie, Subject: pkix.Name{CommonName: nombre},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		BasicConstraintsValid: true, IsCA: ca, KeyUsage: x509.KeyUsageDigitalSignature,
	}
	if ca {
		p.KeyUsage = x509.KeyUsageCertSign
	} else {
		p.IPAddresses = []net.IP{net.IPv4(127, 0, 0, 1)}
		p.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	}
	if firmante != "" {
		p.IssuingCertificateURL = []string{firmante}
	}
	if padre == nil {
		padre = &emisor{p, clave}
	}
	der, err := x509.CreateCertificate(rand.Reader, p, padre.cert, &clave.PublicKey, padre.clave)
	if err != nil {
		t.Fatal(err)
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &emisor{c, clave}
}

// sitioIncompleto manda solo su certificado, sin el intermedio.
func sitioIncompleto(t *testing.T, raiz *emisor) (*httptest.Server, *int) {
	t.Helper()
	var intermedio *emisor
	bajadas := 0
	autoridad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		bajadas++
		_, _ = w.Write(intermedio.cert.Raw)
	}))
	t.Cleanup(autoridad.Close)
	intermedio = emitir(t, "Intermedia de prueba", true, raiz, "")
	hoja := emitir(t, "sitio", false, intermedio, autoridad.URL+"/intermedia.cer")
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("cortes"))
	}))
	srv.TLS = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: [][]byte{hoja.cert.Raw}, PrivateKey: hoja.clave}}}
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv, &bajadas
}

func clienteQueConfia(raiz *emisor) *Cliente {
	c := Nuevo()
	c.Espera = 0
	raices := x509.NewCertPool()
	raices.AddCert(raiz.cert)
	c.HTTP.Transport = &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: raices}}
	return c
}

func TestCompletaLaCadenaQueElSitioNoManda(t *testing.T) {
	raiz := emitir(t, "Raíz de prueba", true, nil, "")
	srv, bajadas := sitioIncompleto(t, raiz)
	c := clienteQueConfia(raiz)
	for range 2 {
		d, err := c.Obtener(context.Background(), srv.URL+"/aviso")
		if err != nil || string(d.Datos) != "cortes" {
			t.Fatalf("Obtener = %q, %v", d.Datos, err)
		}
	}
	if *bajadas != 1 {
		t.Errorf("el intermedio se bajó %d veces, basta una", *bajadas)
	}
}

func TestNoAceptaUnaCadenaDeOtraAutoridad(t *testing.T) {
	srv, _ := sitioIncompleto(t, emitir(t, "Raíz desconocida", true, nil, ""))
	c := clienteQueConfia(emitir(t, "Raíz de prueba", true, nil, ""))
	_, err := c.Obtener(context.Background(), srv.URL+"/aviso")
	var verificacion *tls.CertificateVerificationError
	if !errors.As(err, &verificacion) {
		t.Fatalf("debía rechazar el certificado: %v", err)
	}
}
