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
// (gradient + title + platform). We own the artwork, so there is no copyrighted
// box art, no third-party CDN and no broken image links.
type CoverHandler struct{ db *pgxpool.Pool }

func NewCoverHandler(db *pgxpool.Pool) *CoverHandler { return &CoverHandler{db: db} }

type coverData struct {
	Lines    []string
	Platform string
	Kind     string
	Hue1     uint64
	Hue2     uint64
}

func (h *CoverHandler) Get(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	var name, kind, platform string
	err := h.db.QueryRow(r.Context(), `
		SELECT p.name, p.kind, pl.name
		FROM products p
		JOIN platforms pl ON pl.id = p.platform_id
		WHERE p.slug = $1`, slug).Scan(&name, &kind, &platform)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.WriteError(w, httpx.ErrNotFound)
		return
	}
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	svg, err := renderCover(slug, name, kind, platform)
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
	"badgeWidth": func(n int) int { return 24 + n*9 },
	"lineY":      func(i int) int { return 230 + i*32 },
}).Parse(
	`<svg xmlns="http://www.w3.org/2000/svg" width="300" height="400" viewBox="0 0 300 400" role="img">
<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
<stop offset="0" stop-color="hsl({{.Hue1}}, 70%, 45%)"/>
<stop offset="1" stop-color="hsl({{.Hue2}}, 75%, 20%)"/>
</linearGradient></defs>
<rect width="300" height="400" fill="url(#g)"/>
<rect x="16" y="16" rx="6" width="{{len .Platform | badgeWidth}}" height="28" fill="rgba(0,0,0,0.35)"/>
<text x="28" y="35" font-family="Inter, Arial, sans-serif" font-size="14" font-weight="700" fill="#fff">{{.Platform}}</text>
{{range $i, $l := .Lines}}<text x="24" y="{{lineY $i}}" font-family="Inter, Arial, sans-serif" font-size="26" font-weight="800" fill="#fff">{{$l}}</text>
{{end}}<text x="24" y="376" font-family="Inter, Arial, sans-serif" font-size="13" letter-spacing="2" fill="rgba(255,255,255,0.75)">{{.Kind}}</text>
</svg>`))

func renderCover(slug, name, kind, platform string) ([]byte, error) {
	h := fnv.New64a()
	h.Write([]byte(slug))
	sum := h.Sum64()

	d := coverData{
		Lines:    wrap(coverTitle(name), 18, 4),
		Platform: platform,
		Kind:     strings.ToUpper(strings.ReplaceAll(kind, "_", " ")),
		Hue1:     sum % 360,
		Hue2:     (sum/360 + 200) % 360,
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
