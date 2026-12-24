// Package publicar convierte la base en los archivos que lee la web y cualquier
// otra persona: JSON, GeoJSON, CSV y un calendario por cantón.
package publicar

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DiegoFranciscoG/corriente/recolector/internal/ics"
)

// Sector es un nombre tal como lo escribió la empresa.
type Sector struct {
	Nombre string `json:"nombre"`
	Via    bool   `json:"via,omitempty"`
}

// Aviso es un corte anunciado.
type Aviso struct {
	ID       string     `json:"id"`
	Empresa  string     `json:"empresa"`
	Inicio   time.Time  `json:"inicio"`
	Fin      time.Time  `json:"fin"`
	Sectores []Sector   `json:"sectores"`
	EnImagen bool       `json:"en_imagen,omitempty"` // los sectores solo están en una imagen
	Motivo   *string    `json:"motivo,omitempty"`
	Cantones []string   `json:"cantones"` // vacío: el aviso no dice el cantón
	URL      string     `json:"url"`
	Subido   *time.Time `json:"publicado,omitempty"`
	Visto    time.Time  `json:"visto"`
	Retirado *time.Time `json:"retirado,omitempty"`
}

// SinHora es un aviso oficial que no dice la hora en texto.
type SinHora struct {
	Empresa string     `json:"empresa"`
	Titulo  *string    `json:"titulo,omitempty"`
	Canton  *string    `json:"canton,omitempty"`
	URL     string     `json:"url"`
	Subido  *time.Time `json:"publicado,omitempty"`
	Para    *string    `json:"para,omitempty"` // día del corte, si se conoce
	Dudas   []string   `json:"dudas,omitempty"`
}

// Lectura resume las últimas visitas a las páginas de una empresa.
type Lectura struct {
	En      time.Time  `json:"en"`
	Bien    bool       `json:"bien"`
	Detalle *string    `json:"detalle,omitempty"`
	Buena   *time.Time `json:"ultima_buena,omitempty"`
}

// Empresa es una distribuidora y qué tan bien avisa.
type Empresa struct {
	Codigo       string     `json:"codigo"`
	Nombre       string     `json:"nombre"`
	Corto        string     `json:"corto"`
	Telefono     *string    `json:"telefono,omitempty"`
	Pagina       string     `json:"pagina"`
	Zona         string     `json:"zona"`
	Modo         string     `json:"modo"`
	Nota         *string    `json:"nota,omitempty"`
	Lectura      *Lectura   `json:"lectura,omitempty"`
	UltimoAviso  *time.Time `json:"ultimo_aviso,omitempty"`
	Anticipacion *float64   `json:"anticipacion_horas,omitempty"` // mediana
	Avisos       int        `json:"avisos_leidos"`
}

// Canton es un cantón y las empresas que le dan luz.
type Canton struct {
	DPA        string   `json:"dpa"`
	Nombre     string   `json:"nombre"`
	Provincia  string   `json:"provincia"`
	Empresas   []string `json:"empresas"`
	Tambien    []string `json:"tambien,omitempty"` // llegan solo a una parte
	Parroquias []string `json:"parroquias"`
}

// Datos es todo lo que se publica.
type Datos struct {
	Generado time.Time `json:"generado"`
	Avisos   []Aviso   `json:"avisos"`
	SinHora  []SinHora `json:"sin_hora"`
	Empresas []Empresa `json:"empresas"`
}

// Sitio es la dirección pública de la web, para los enlaces de los calendarios.
const Sitio = "https://diegofranciscog.github.io/corriente/"

// Escribir genera todos los archivos en la carpeta.
func Escribir(ctx context.Context, pool *pgxpool.Pool, carpeta string, ahora time.Time) (Datos, error) {
	p := publicador{pool: pool, carpeta: carpeta, ahora: ahora}
	d := Datos{Generado: ahora.UTC().Truncate(time.Second)}
	var err error
	if d.Avisos, err = p.avisos(ctx, "fin > $1::timestamptz - interval '30 days'"); err != nil {
		return d, err
	}
	if d.SinHora, err = p.sinHora(ctx); err != nil {
		return d, err
	}
	if d.Empresas, err = p.empresas(ctx); err != nil {
		return d, err
	}
	cantones, err := p.cantones(ctx)
	if err != nil {
		return d, err
	}
	todos, err := p.avisos(ctx, "$1::timestamptz IS NOT NULL")
	if err != nil {
		return d, err
	}
	pasos := []func() error{
		func() error { return p.json("avisos.json", d) },
		func() error { return p.json("cantones.json", cantones) },
		func() error { return p.mapa(ctx) },
		func() error { return p.geojson(ctx, d, cantones) },
		func() error { return p.csv(todos, cantones) },
		func() error { return p.porCanton(d, cantones) },
	}
	for _, paso := range pasos {
		if err := paso(); err != nil {
			return d, err
		}
	}
	return d, nil
}

type publicador struct {
	pool    *pgxpool.Pool
	carpeta string
	ahora   time.Time
}

func (p publicador) avisos(ctx context.Context, donde string) ([]Aviso, error) {
	filas, err := p.pool.Query(ctx, `
		SELECT left(a.huella, 16) AS id, a.distribuidora AS empresa, a.inicio, a.fin,
		       COALESCE((SELECT jsonb_agg(jsonb_build_object('nombre', s.sector_texto, 'via', s.es_via) ORDER BY s.orden)
		                 FROM aviso_sector s WHERE s.aviso_id = a.id), '[]') AS sectores,
		       a.sectores_texto IS NULL AS en_imagen, a.tipo_trabajo AS motivo,
		       ARRAY(SELECT DISTINCT c.dpa::text FROM aviso_canton c WHERE c.aviso_id = a.id ORDER BY 1) AS cantones,
		       a.url, a.publicado_en AS subido, a.visto_en AS visto, a.retirado_en AS retirado
		FROM aviso_publicado a WHERE `+donde+` ORDER BY a.inicio, a.fin, a.huella`, p.ahora)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowToStructByPos[Aviso])
}

// sinHora trae los avisos sin hora que todavía pueden importar: los que son para
// hoy o después, y los que se publicaron en la última semana.
func (p publicador) sinHora(ctx context.Context) ([]SinHora, error) {
	filas, err := p.pool.Query(ctx, `
		SELECT empresa, titulo, canton_dpa::text, url, publicado_en, para_el::text, dudas
		FROM documento_sin_hora
		WHERE COALESCE(para_el >= ($1::timestamptz AT TIME ZONE 'America/Guayaquil')::date,
		               COALESCE(publicado_en, obtenido_en) > $1::timestamptz - interval '7 days')
		ORDER BY COALESCE(publicado_en, obtenido_en) DESC, url`, p.ahora)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(filas, pgx.RowToStructByPos[SinHora])
	if out == nil {
		out = []SinHora{}
	}
	return out, err
}

func (p publicador) empresas(ctx context.Context) ([]Empresa, error) {
	filas, err := p.pool.Query(ctx, `
		WITH ultimas AS (
		  SELECT DISTINCT ON (fuente) fuente, distribuidora, leido_en, bien, detalle
		  FROM lectura WHERE distribuidora IS NOT NULL ORDER BY fuente, leido_en DESC
		), buenas AS (
		  SELECT fuente, max(leido_en) AS buena FROM lectura WHERE bien GROUP BY fuente
		), por_empresa AS (
		  SELECT u.distribuidora, min(u.leido_en) AS en, bool_and(u.bien) AS bien,
		         string_agg(DISTINCT u.detalle, ' ') AS detalle,
		         CASE WHEN bool_and(b.buena IS NOT NULL) THEN min(b.buena) END AS buena
		  FROM ultimas u LEFT JOIN buenas b USING (fuente) GROUP BY u.distribuidora
		), avisados AS (
		  -- Si la empresa no pone la fecha en que avisó, cuenta el día en que se vio;
		  -- nunca después del corte, para que un PDF viejo no parezca nuevo.
		  SELECT distribuidora, LEAST(COALESCE(publicado_en, visto_primero), inicio) AS cuando, inicio, publicado_en
		  FROM (SELECT p.*, a.creado_en AS visto_primero FROM aviso_publicado p JOIN aviso a USING (id)) x
		  UNION ALL
		  SELECT empresa, COALESCE(publicado_en, para_el), NULL, NULL FROM documento_sin_hora
		)
		SELECT d.codigo, d.nombre, d.corto, d.telefono, d.pagina, d.zona, d.modo, d.nota,
		       CASE WHEN e.en IS NOT NULL THEN jsonb_strip_nulls(jsonb_build_object(
		         'en', e.en, 'bien', e.bien, 'detalle', e.detalle, 'ultima_buena', e.buena)) END AS lectura,
		       (SELECT max(cuando) FROM avisados v WHERE v.distribuidora = d.codigo) AS ultimo_aviso,
		       (SELECT CASE WHEN count(*) >= 3 THEN
		                 round((percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM v.inicio - v.publicado_en)) / 3600)::numeric, 1)::float8 END
		        FROM avisados v WHERE v.distribuidora = d.codigo AND v.publicado_en < v.inicio) AS anticipacion,
		       (SELECT count(*) FROM avisados v WHERE v.distribuidora = d.codigo)::int AS avisos
		FROM distribuidora d LEFT JOIN por_empresa e ON e.distribuidora = d.codigo
		WHERE d.corto IS NOT NULL ORDER BY d.corto`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowToStructByPos[Empresa])
}

func (p publicador) cantones(ctx context.Context) ([]Canton, error) {
	filas, err := p.pool.Query(ctx, `
		SELECT c.dpa::text, c.nombre, pr.nombre,
		       ARRAY(SELECT s.distribuidora FROM area_servicio s WHERE s.buscar AND c.dpa LIKE s.dpa || '%'
		             GROUP BY s.distribuidora ORDER BY max(length(s.dpa)) DESC, s.distribuidora) AS empresas,
		       ARRAY(SELECT s.distribuidora FROM area_servicio s WHERE c.dpa LIKE s.dpa || '%'
		             GROUP BY s.distribuidora HAVING NOT bool_or(s.buscar) ORDER BY 1) AS tambien,
		       ARRAY(SELECT q.nombre FROM division q WHERE q.nivel = 'parroquia' AND q.padre = c.dpa ORDER BY q.nombre_norm) AS parroquias
		FROM division c JOIN division pr ON pr.dpa = c.padre
		WHERE c.nivel = 'canton' ORDER BY c.dpa`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowToStructByPos[Canton])
}

// El dibujo del mapa. A la altura del ecuador, un grado de longitud y uno de
// latitud miden casi lo mismo, así que basta con escalar. Galápagos va en un
// recuadro, más pequeño y más cerca de lo que está.
const (
	anchoMapa, altoMapa = 1130, 1100
	escala              = 168.0
	oesteContinente     = -81.9
	norteContinente     = 1.52
	escalaGalapagos     = 105.0
	oesteGalapagos      = -91.85
	norteGalapagos      = 0.85
)

func (p publicador) mapa(ctx context.Context) error {
	filas, err := p.pool.Query(ctx, `
		WITH limpio AS (
		  SELECT dpa, ST_CoverageSimplify(geom, 0.006) OVER () AS geom
		  FROM division WHERE nivel = 'canton' AND geom IS NOT NULL
		)
		SELECT dpa::text, CASE WHEN left(dpa, 2) = '20'
		         THEN ST_AsSVG(ST_TransScale(geom, -($1::float8), -($2::float8), $3::float8, $3::float8), 1, 1)
		         ELSE ST_AsSVG(ST_TransScale(geom, -($4::float8), -($5::float8), $6::float8, $6::float8), 1, 1) END
		FROM limpio ORDER BY dpa`,
		oesteGalapagos, norteGalapagos, escalaGalapagos, oesteContinente, norteContinente, escala)
	if err != nil {
		return err
	}
	type trazo struct {
		DPA string `json:"dpa"`
		D   string `json:"d"`
	}
	trazos, err := pgx.CollectRows(filas, pgx.RowToStructByPos[trazo])
	if err != nil {
		return err
	}
	return p.json("mapa.json", map[string]any{
		"ancho": anchoMapa, "alto": altoMapa, "cantones": trazos,
		"continente": map[string]float64{"oeste": oesteContinente, "norte": norteContinente, "escala": escala},
		"galapagos":  map[string]float64{"oeste": oesteGalapagos, "norte": norteGalapagos, "escala": escalaGalapagos},
	})
}

// geojson lista los cortes que no han terminado, uno por cantón, para quien
// quiera abrirlos en un programa de mapas.
func (p publicador) geojson(ctx context.Context, d Datos, cantones []Canton) error {
	filas, err := p.pool.Query(ctx, `
		SELECT dpa::text, ST_AsGeoJSON(ST_SimplifyPreserveTopology(geom, 0.002), 4)
		FROM division WHERE nivel = 'canton' AND geom IS NOT NULL`)
	if err != nil {
		return err
	}
	formas := map[string]json.RawMessage{}
	var dpa, geom string
	if _, err := pgx.ForEachRow(filas, []any{&dpa, &geom}, func() error {
		formas[dpa] = json.RawMessage(geom)
		return nil
	}); err != nil {
		return err
	}
	type rasgo struct {
		Type       string          `json:"type"`
		Properties map[string]any  `json:"properties"`
		Geometry   json.RawMessage `json:"geometry"`
	}
	rasgos := []rasgo{}
	for _, a := range d.Avisos {
		if !a.Fin.After(d.Generado) || a.Retirado != nil {
			continue
		}
		for _, c := range cantones {
			if g, ok := formas[c.DPA]; ok && slices.Contains(a.Cantones, c.DPA) {
				rasgos = append(rasgos, rasgo{"Feature", map[string]any{
					"id": a.ID, "dpa": c.DPA, "canton": c.Nombre, "provincia": c.Provincia, "empresa": a.Empresa,
					"inicio": a.Inicio, "fin": a.Fin, "sectores": nombres(a), "motivo": a.Motivo, "aviso": a.URL,
				}, g})
			}
		}
	}
	return p.json("avisos.geojson", map[string]any{"type": "FeatureCollection", "features": rasgos})
}

func (p publicador) csv(avisos []Aviso, cantones []Canton) error {
	porDPA := map[string]Canton{}
	for _, c := range cantones {
		porDPA[c.DPA] = c
	}
	f, err := os.Create(filepath.Join(p.carpeta, "avisos.csv"))
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	filas := [][]string{{"id", "empresa", "inicio", "fin", "cantones", "sectores", "motivo", "publicado", "retirado", "aviso_oficial"}}
	for _, a := range avisos {
		var donde []string
		for _, dpa := range a.Cantones {
			donde = append(donde, porDPA[dpa].Nombre)
		}
		filas = append(filas, []string{a.ID, a.Empresa, a.Inicio.Format(time.RFC3339), a.Fin.Format(time.RFC3339),
			strings.Join(donde, "; "), nombres(a), texto(a.Motivo), fecha(a.Subido), fecha(a.Retirado), a.URL})
	}
	err = w.WriteAll(filas)
	if errCierre := f.Close(); err == nil {
		err = errCierre
	}
	return err
}

// porCanton escribe un JSON y un calendario para cada cantón. El calendario
// existe aunque esté vacío: así alguien puede seguirlo antes del primer corte.
func (p publicador) porCanton(d Datos, cantones []Canton) error {
	empresas := map[string]Empresa{}
	for _, e := range d.Empresas {
		empresas[e.Codigo] = e
	}
	for _, sub := range []string{"cantones", "calendarios"} {
		if err := os.MkdirAll(filepath.Join(p.carpeta, sub), 0o755); err != nil {
			return err
		}
	}
	for _, c := range cantones {
		suyos := struct {
			Generado time.Time `json:"generado"`
			Canton
			Avisos  []Aviso   `json:"avisos"`
			SinHora []SinHora `json:"sin_hora"`
		}{Generado: d.Generado, Canton: c, Avisos: []Aviso{}, SinHora: []SinHora{}}
		cal := ics.Calendario{
			Nombre:      "Cortes de luz en " + c.Nombre,
			Descripcion: "Cortes programados que anuncian las empresas eléctricas para " + c.Nombre + ", " + c.Provincia + ".",
			URL:         Sitio + "#/canton/" + c.DPA, Generado: d.Generado,
		}
		for _, a := range d.Avisos {
			suyo := slices.Contains(a.Cantones, c.DPA)
			posible := len(a.Cantones) == 0 && slices.Contains(c.Empresas, a.Empresa)
			if !suyo && !posible {
				continue
			}
			suyos.Avisos = append(suyos.Avisos, a)
			if a.Fin.After(d.Generado.AddDate(0, 0, -7)) {
				cal.Eventos = append(cal.Eventos, evento(a, empresas[a.Empresa], c, suyo))
			}
		}
		for _, s := range d.SinHora {
			if (s.Canton != nil && *s.Canton == c.DPA) || (s.Canton == nil && slices.Contains(c.Empresas, s.Empresa)) {
				suyos.SinHora = append(suyos.SinHora, s)
			}
		}
		if err := p.json(filepath.Join("cantones", c.DPA+".json"), suyos); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(p.carpeta, "calendarios", c.DPA+".ics"), cal.Escribir(), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func evento(a Aviso, e Empresa, c Canton, suyo bool) ics.Evento {
	ev := ics.Evento{ID: a.ID, Inicio: a.Inicio, Fin: a.Fin, URL: a.URL, Cancelado: a.Retirado != nil}
	var detalle []string
	sectores := nombres(a)
	switch {
	case suyo:
		ev.Titulo, ev.Lugar = "Corte de luz: "+recortar(sectores, 60), c.Nombre+", "+c.Provincia
		detalle = append(detalle, "Sectores: "+sectores)
	case a.EnImagen:
		ev.Titulo = "Posible corte de luz (" + e.Corto + ")"
		detalle = append(detalle, "Los sectores solo están en la imagen del aviso oficial. Ábrelo para saber si es tu barrio.")
	default:
		ev.Titulo = "Posible corte de luz (" + e.Corto + ")"
		detalle = append(detalle, "El aviso no dice el cantón. Mira si es tu barrio: "+sectores)
	}
	if a.Motivo != nil {
		detalle = append(detalle, "Motivo: "+*a.Motivo)
	}
	if ev.Cancelado {
		ev.Titulo = "Retirado: " + ev.Titulo
		detalle = append(detalle, "La empresa quitó este aviso de su página.")
	}
	ev.Detalle = strings.Join(append(detalle, "Aviso oficial: "+a.URL), "\n")
	if zona, err := time.LoadLocation(e.Zona); err == nil {
		y, m, dia := a.Inicio.In(zona).Date()
		ev.Alarma = time.Date(y, m, dia-1, 20, 0, 0, 0, zona) // la noche anterior, no de madrugada
	}
	return ev
}

func nombres(a Aviso) string {
	out := make([]string, len(a.Sectores))
	for i, s := range a.Sectores {
		out[i] = s.Nombre
	}
	return strings.Join(out, ", ")
}

func recortar(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	corte := strings.LastIndex(string(r[:n]), ",")
	if corte < n/3 {
		corte = len(string(r[:n]))
	}
	return s[:corte] + " y más"
}

func texto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func fecha(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}

func (p publicador) json(nombre string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("%s: %w", nombre, err)
	}
	return os.WriteFile(filepath.Join(p.carpeta, nombre), append(b, '\n'), 0o644)
}
