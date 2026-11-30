package seed

import (
	"reflect"
	"regexp"
	"testing"
)

// Checks the generated demo data without a database: shape, ranges and determinism.
func TestBuildCatalog(t *testing.T) {
	c, err := BuildCatalog()
	if err != nil {
		t.Fatal(err)
	}

	if n := len(c.Products); n < 75 || n > 90 {
		t.Errorf("products = %d, want ~80", n)
	}

	slugRe := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`) // same rule as the DB CHECK
	retail := map[string]int64{}
	for _, p := range c.Products {
		if !slugRe.MatchString(p.Slug) {
			t.Errorf("invalid slug %q", p.Slug)
		}
		if _, dup := retail[p.Slug]; dup {
			t.Errorf("duplicate product slug %q", p.Slug)
		}
		retail[p.Slug] = p.RetailCents
	}

	offersPer := map[string]int{}
	codes := map[string]bool{}
	outOfStock := 0
	for _, o := range c.Offers {
		offersPer[o.ProductSlug]++
		if o.PriceCents <= 0 || o.PriceCents > retail[o.ProductSlug]*106/100 {
			t.Errorf("%s/%s: price %d out of range (retail %d)", o.ProductSlug, o.Seller, o.PriceCents, retail[o.ProductSlug])
		}
		if len(o.Keys) > 15 {
			t.Errorf("%s/%s: %d keys, want <= 15", o.ProductSlug, o.Seller, len(o.Keys))
		}
		if len(o.Keys) == 0 {
			outOfStock++
		}
		for _, k := range o.Keys {
			if codes[k] {
				t.Errorf("duplicate key code %s", k)
			}
			codes[k] = true
		}
	}
	for slug := range retail {
		if n := offersPer[slug]; n < 1 || n > 5 {
			t.Errorf("%s: %d offers, want 1-5", slug, n)
		}
	}
	if outOfStock == 0 {
		t.Error("want at least one out-of-stock offer")
	}

	again, _ := BuildCatalog()
	if !reflect.DeepEqual(c, again) {
		t.Error("BuildCatalog is not deterministic")
	}
}

func TestEditionName(t *testing.T) {
	steam, ps := platforms[0], platforms[3]
	global, europe := regions[0], regions[1]
	cases := []struct {
		t    title
		p    platform
		r    region
		want string
	}{
		{title{Name: "Elden Ring", Kind: "game"}, steam, global, "Elden Ring (PC) Steam Key GLOBAL"},
		{title{Name: "Elden Ring", Kind: "game"}, ps, europe, "Elden Ring (PS5) PSN Key EUROPE"},
		{title{Name: "Cyberpunk 2077: Phantom Liberty", Kind: "dlc"}, steam, global, "Cyberpunk 2077: Phantom Liberty (DLC) (PC) Steam Key GLOBAL"},
		{title{Name: "Steam Gift Card 20 EUR", Kind: "gift_card"}, steam, europe, "Steam Gift Card 20 EUR Steam Key EUROPE"},
	}
	for _, tc := range cases {
		if got := editionName(tc.t, tc.p, tc.r); got != tc.want {
			t.Errorf("editionName = %q, want %q", got, tc.want)
		}
	}
	if got := slugify("God of War Ragnarök (PS5) PSN Key EUROPE"); got != "god-of-war-ragnarok-ps5-psn-key-europe" {
		t.Errorf("slugify = %q", got)
	}
}
