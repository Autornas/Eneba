package seed

import (
	"crypto/sha256"
	"encoding/base32"
	"fmt"
	"hash/fnv"
	"regexp"
	"strings"
	"time"
)

// Product is one sellable edition derived from a title.
type Product struct {
	Slug, Name, Description string
	Platform, Region, Kind  string
	Released                *time.Time
	RetailCents             int64
	ImageURL                string
	EditionGroup            string // slug of the title, shared by all its platform/region editions
}

// Offer is one seller's listing for a product, with its fake keys.
type Offer struct {
	ProductSlug string
	Seller      string
	PriceCents  int64
	Keys        []string
}

// Catalog is the complete demo dataset, ready to insert.
type Catalog struct {
	Products []Product
	Offers   []Offer
}

// BuildCatalog expands titles into products, offers and keys.
// It is pure and deterministic: the same input always yields the same output,
// which is what makes re-running the seed a no-op.
func BuildCatalog() (Catalog, error) {
	byPlatform := make(map[string]platform, len(platforms))
	for _, p := range platforms {
		byPlatform[p.Slug] = p
	}
	byRegion := make(map[string]region, len(regions))
	for _, r := range regions {
		byRegion[r.Slug] = r
	}

	var c Catalog
	for _, t := range titles {
		for _, ed := range t.Editions {
			platSlug, regSlug, ok := strings.Cut(ed, "/")
			plat, okP := byPlatform[platSlug]
			reg, okR := byRegion[regSlug]
			if !ok || !okP || !okR {
				return Catalog{}, fmt.Errorf("title %q: unknown edition %q", t.Name, ed)
			}

			name := editionName(t, plat, reg)
			p := Product{
				Slug:        slugify(name),
				Name:        name,
				Description: t.Description,
				Platform:    plat.Slug,
				Region:      reg.Slug,
				Kind:        t.Kind,
				RetailCents: t.RetailCents,
			}
			p.ImageURL = CoverURL(p.Slug)
			p.EditionGroup = slugify(t.Name)
			if t.Released != "" {
				d, err := time.Parse(time.DateOnly, t.Released)
				if err != nil {
					return Catalog{}, fmt.Errorf("title %q: bad release date: %w", t.Name, err)
				}
				p.Released = &d
			}
			c.Products = append(c.Products, p)
			c.Offers = append(c.Offers, offersFor(p)...)
		}
	}
	return c, nil
}

// CoverURL is the same-origin URL of the generated SVG cover for a product.
func CoverURL(slug string) string { return "/api/covers/" + slug + ".svg" }

// editionName follows Eneba's naming, e.g. "Elden Ring (PC) Steam Key GLOBAL".
func editionName(t title, p platform, r region) string {
	switch t.Kind {
	case "game":
		return fmt.Sprintf("%s (%s) %s Key %s", t.Name, p.Device, p.Store, r.Name)
	case "dlc":
		return fmt.Sprintf("%s (DLC) (%s) %s Key %s", t.Name, p.Device, p.Store, r.Name)
	default: // gift cards and subscriptions have no device
		return fmt.Sprintf("%s %s Key %s", t.Name, p.Store, r.Name)
	}
}

// offersFor gives a product 1-5 offers from consecutive sellers, with prices and
// key counts derived from hashes so they look random but never change between runs.
func offersFor(p Product) []Offer {
	h := hash(p.Slug)
	n := 1 + int(h%5)
	start := int((h / 5) % uint64(len(sellers)))

	offers := make([]Offer, 0, n)
	for i := range n {
		s := sellers[(start+i)%len(sellers)]
		ph := hash(p.Slug + "|" + s.Name)

		var pct uint64 // offer price as % of retail
		switch p.Kind {
		case "gift_card":
			pct = 88 + ph%15 // 88-102%: cards trade close to face value
		case "subscription":
			pct = 70 + ph%31 // 70-100%
		default:
			pct = 40 + ph%66 // 40-105%: grey-market discounts, sometimes above retail
		}
		price := max(int64(uint64(p.RetailCents)*pct/100)/10*10-1, 99) // ends in 9, at least 0.99

		keyCount := int(hash(p.Slug+"|"+s.Name+"|keys") % 16) // 0-15; 0 = out of stock
		keys := make([]string, keyCount)
		for k := range keys {
			keys[k] = keyCode(p.Slug, s.Name, k)
		}

		offers = append(offers, Offer{ProductSlug: p.Slug, Seller: s.Name, PriceCents: price, Keys: keys})
	}
	return offers
}

// keyCode builds an obviously fake but unique code, e.g. "DEMO-7QK2M-...".
func keyCode(productSlug, sellerName string, i int) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s|%s|%d", productSlug, sellerName, i))
	s := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:])[:15]
	return "DEMO-" + s[0:5] + "-" + s[5:10] + "-" + s[10:15]
}

func hash(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

var (
	accents  = strings.NewReplacer("ö", "o", "ä", "a", "ü", "u", "é", "e", "è", "e")
	nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)
)

func slugify(s string) string {
	s = accents.Replace(strings.ToLower(s))
	s = strings.ReplaceAll(s, "'", "")
	return strings.Trim(nonAlnum.ReplaceAllString(s, "-"), "-")
}
