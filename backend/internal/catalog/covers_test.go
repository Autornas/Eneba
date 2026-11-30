package catalog

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestCoverTitle(t *testing.T) {
	cases := map[string]string{
		"Elden Ring (PC) Steam Key GLOBAL":                          "Elden Ring",
		"Cyberpunk 2077: Phantom Liberty (DLC) (PC) GOG Key GLOBAL": "Cyberpunk 2077: Phantom Liberty",
		"Steam Gift Card 20 EUR Steam Key EUROPE":                   "Steam Gift Card 20 EUR",
		"Xbox Game Pass Ultimate 1 Month Xbox Live Key GLOBAL":      "Xbox Game Pass Ultimate 1 Month",
		"Plain name": "Plain name",
	}
	for in, want := range cases {
		if got := coverTitle(in); got != want {
			t.Errorf("coverTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRenderCoverIsWellFormedAndEscaped(t *testing.T) {
	svg, err := renderCover("evil", `<script>alert(1)</script> & "quotes"`, "gift_card", "Steam")
	if err != nil {
		t.Fatal(err)
	}
	s := string(svg)
	if strings.Contains(s, "<script>") {
		t.Fatal("product name was not escaped")
	}
	// Must parse as XML, otherwise browsers show a broken image.
	if err := xml.Unmarshal(svg, new(struct{})); err != nil {
		t.Fatalf("invalid SVG: %v\n%s", err, s)
	}
	if !strings.Contains(s, "GIFT CARD") || !strings.Contains(s, "Steam") {
		t.Errorf("missing kind or platform label:\n%s", s)
	}
}

func TestWrap(t *testing.T) {
	got := wrap("The Legend of Zelda: Tears of the Kingdom", 18, 4)
	for _, l := range got {
		if len(l) > 18 && !strings.Contains(l, " ") {
			continue // a single long word may exceed the width
		}
		if len(l) > 18 {
			t.Errorf("line too long: %q", l)
		}
	}
	if len(got) < 2 {
		t.Errorf("expected wrapping, got %q", got)
	}
}
