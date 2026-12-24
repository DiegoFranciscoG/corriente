package red

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Hay sitios oficiales que no mandan el certificado intermedio. Los navegadores
// lo resuelven solos: el certificado del sitio dice dónde está el de quien lo
// firmó. Aquí se hace lo mismo sin apagar la verificación: lo descargado solo
// sirve si lo firma una autoridad que el sistema ya reconoce.

const (
	maxSaltos      = 3
	maxCertificado = 64 << 10
)

// enviar hace la petición y, si a la cadena del sitio le falta un eslabón, lo
// busca y prueba una vez más.
func (c *Cliente) enviar(req *http.Request) (*http.Response, error) {
	resp, err := c.HTTP.Do(req)
	var verificacion *tls.CertificateVerificationError
	var desconocida x509.UnknownAuthorityError
	if err == nil || !errors.As(err, &verificacion) || !errors.As(err, &desconocida) {
		return resp, err
	}
	if errCadena := c.completarCadena(req.Context(), verificacion.UnverifiedCertificates); errCadena != nil {
		return nil, fmt.Errorf("%w (cadena incompleta: %w)", err, errCadena)
	}
	return c.HTTP.Do(req)
}

func (c *Cliente) completarCadena(ctx context.Context, recibidos []*x509.Certificate) error {
	if len(recibidos) == 0 {
		return errors.New("el sitio no mandó certificados")
	}
	raices, err := c.autoridades()
	if err != nil {
		return err
	}
	intermedios := x509.NewCertPool()
	for _, r := range recibidos[1:] {
		intermedios.AddCert(r)
	}
	actual := recibidos[len(recibidos)-1]
	hallados := []*x509.Certificate{}
	for range maxSaltos {
		firmante, err := bajarFirmante(ctx, actual)
		if err != nil {
			return err
		}
		hallados = append(hallados, firmante)
		intermedios.AddCert(firmante)
		if _, err := recibidos[0].Verify(x509.VerifyOptions{Roots: raices, Intermediates: intermedios}); err == nil {
			return c.confiar(raices, hallados)
		}
		actual = firmante
	}
	return errors.New("no lleva a una autoridad reconocida")
}

// confiar agrega los intermedios ya comprobados a los que acepta el cliente.
func (c *Cliente) confiar(raices *x509.CertPool, comprobados []*x509.Certificate) error {
	base, ok := c.HTTP.Transport.(*http.Transport)
	if c.HTTP.Transport == nil {
		base, ok = http.DefaultTransport.(*http.Transport)
	}
	if !ok {
		return errors.New("transporte sin certificados")
	}
	t := base.Clone()
	if t.TLSClientConfig == nil {
		t.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	acepta := raices.Clone()
	for _, x := range comprobados {
		acepta.AddCert(x)
	}
	t.TLSClientConfig.RootCAs = acepta
	c.HTTP.Transport = t
	return nil
}

func (c *Cliente) autoridades() (*x509.CertPool, error) {
	if t, ok := c.HTTP.Transport.(*http.Transport); ok && t.TLSClientConfig != nil && t.TLSClientConfig.RootCAs != nil {
		return t.TLSClientConfig.RootCAs, nil
	}
	return x509.SystemCertPool()
}

// bajarFirmante descarga el certificado de quien firmó a c. La dirección viene en
// el propio certificado y suele ser http: por eso lo que llega no se cree sin
// comprobar su firma.
func bajarFirmante(ctx context.Context, c *x509.Certificate) (*x509.Certificate, error) {
	if len(c.IssuingCertificateURL) == 0 {
		return nil, errors.New("el certificado no dice quién lo firmó")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.IssuingCertificateURL[0], nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", AgenteUsuario)
	cliente := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cliente.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, &ErrEstado{URL: req.URL.String(), Codigo: resp.StatusCode}
	}
	datos, err := io.ReadAll(io.LimitReader(resp.Body, maxCertificado))
	if err != nil {
		return nil, err
	}
	firmante, err := x509.ParseCertificate(datos)
	if err != nil {
		return nil, err
	}
	return firmante, c.CheckSignatureFrom(firmante)
}
