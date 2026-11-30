package catalog

import (
	"bytes"
	"errors"
	"hash/fnv"
	"html/template"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/httpx"
)

// CoverHandler serves GET /api/covers/{slug}.svg: a generated cover image per product
// (gradient + kind badge + title). We own the artwork, so there is no copyrighted
// box art, no third-party CDN and no broken image links. The platform is not drawn: the
// store card shows it in a strip along the bottom edge of the image.
type CoverHandler struct{ db *pgxpool.Pool }

func NewCoverHandler(db *pgxpool.Pool) *CoverHandler { return &CoverHandler{db: db} }

type coverData struct {
	Lines []string
	Kind  string
	Hue1  uint64
	Hue2  uint64
}

func (h *CoverHandler) Get(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	var name, kind string
	err := h.db.QueryRow(r.Context(),
		`SELECT name, kind FROM products WHERE slug = $1`, slug).Scan(&name, &kind)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(w, httpx.NotFound("cover %q not found", slug))
		return
	}
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	svg, err := renderCover(slug, name, kind)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	// An SVG opened directly is a document; forbid scripts and remote loads.
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(svg)
}

// html/template escapes every interpolated value, so a product name can never
// inject markup into the SVG.
var coverTmpl = template.Must(template.New("cover").Funcs(template.FuncMap{
	"badgeWidth": func(n int) int { return 20 + n*10 },
	// Title block sits in the middle; the bottom ~30px stay free for the card's platform strip.
	"lineY": func(i int) int { return 200 + i*30 },
}).Parse(
	`<svg xmlns="http://www.w3.org/2000/svg" width="300" height="400" viewBox="0 0 300 400" role="img">
<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
<stop offset="0" stop-color="hsl({{.Hue1}}, 70%, 45%)"/>
<stop offset="1" stop-color="hsl({{.Hue2}}, 75%, 20%)"/>
</linearGradient></defs>
<rect width="300" height="400" fill="url(#g)"/>
<rect x="16" y="16" rx="4" width="{{len .Kind | badgeWidth}}" height="26" fill="rgba(0,0,0,0.35)"/>
<text x="26" y="34" font-family="Arial, Helvetica, sans-serif" font-size="12" font-weight="700" letter-spacing="1.5" fill="#fff">{{.Kind}}</text>
{{range $i, $l := .Lines}}<text x="24" y="{{lineY $i}}" font-family="Arial, Helvetica, sans-serif" font-size="24" font-weight="800" fill="#fff">{{$l}}</text>
{{end}}</svg>`))

func renderCover(slug, name, kind string) ([]byte, error) {
	h := fnv.New64a()
	h.Write([]byte(slug))
	sum := h.Sum64()

	d := coverData{
		Lines: wrap(coverTitle(name), 16, 4),
		Kind:  strings.ToUpper(strings.ReplaceAll(kind, "_", " ")),
		Hue1:  sum % 360,
		Hue2:  (sum/360 + 200) % 360,
	}
	var buf bytes.Buffer
	if err := coverTmpl.Execute(&buf, d); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

var storeSuffixes = []string{" Steam", " Epic Games", " GOG", " PSN", " Xbox Live", " eShop"}

// coverTitle drops the edition suffix:
// "Elden Ring (PC) Steam Key GLOBAL" -> "Elden Ring",
// "Steam Gift Card 20 EUR Steam Key EUROPE" -> "Steam Gift Card 20 EUR".
func coverTitle(name string) string {
	if i := strings.Index(name, " ("); i > 0 {
		return name[:i]
	}
	if i := strings.LastIndex(name, " Key "); i > 0 {
		name = name[:i]
		for _, s := range storeSuffixes {
			if t, ok := strings.CutSuffix(name, s); ok {
				return t
			}
		}
	}
	return name
}

// wrap splits text into at most maxLines lines of about width characters.
func wrap(s string, width, maxLines int) []string {
	var lines []string
	cur := ""
	for _, w := range strings.Fields(s) {
		if cur != "" && len(cur)+1+len(w) > width {
			lines = append(lines, cur)
			cur = w
		} else if cur == "" {
			cur = w
		} else {
			cur += " " + w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		lines[maxLines-1] += "…"
	}
	return lines
}
