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
	svg, err := renderCover("evil", `<script>alert(1)</script> & "quotes"`, "gift_card")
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
	if !strings.Contains(s, "GIFT CARD") {
		t.Errorf("missing kind label:\n%s", s)
	}
}

// Every line of every cover must fit inside the side margins: either its estimated width is
// within the available width, or it is marked to be squeezed with textLength.
func TestLayoutCoverTitleFits(t *testing.T) {
	titles := []string{
		"Elden Ring",
		"Elden Ring: Shadow of the Erdtree", // the reported overflow
		"The Legend of Zelda: Tears of the Kingdom",
		"The Witcher 3: Wild Hunt Complete Edition",
		"Cyberpunk 2077: Phantom Liberty",
		"WWWWWWWW MMMMMMMM WWWWWWWW",                                  // widest letters
		"Supercalifragilisticexpialidociousandthensomemorecharacters", // one word longer than a line
		strings.Repeat("Very Long Title ", 12),
	}
	for _, title := range titles {
		lines := layoutCoverTitle(title)
		if len(lines) == 0 || len(lines) > maxCoverLines {
			t.Errorf("%q: %d lines, want 1-%d", title, len(lines), maxCoverLines)
		}
		for i, l := range lines {
			w := textWidth(l.Text, l.Size)
			if w > coverTextWidth && !l.Squeeze {
				t.Errorf("%q line %q: %.0fpx wide > %dpx and not squeezed", title, l.Text, w, coverTextWidth)
			}
			if l.Y < 60 || l.Y > 340 { // below the badge, above the card's platform strip
				t.Errorf("%q line %d at y=%d outside the title area", title, i, l.Y)
			}
		}
	}
}

func TestLayoutCoverTitleKeepsShortTitlesWhole(t *testing.T) {
	// Real titles fit in 4 lines without truncation, and no word is lost or split.
	for _, title := range []string{"Elden Ring: Shadow of the Erdtree", "The Witcher 3: Wild Hunt Complete Edition"} {
		lines := layoutCoverTitle(title)
		var texts []string
		for _, l := range lines {
			texts = append(texts, l.Text)
		}
		if got := strings.Join(texts, " "); got != title {
			t.Errorf("layout of %q rejoins to %q", title, got)
		}
		if lines[0].Size < 20 {
			t.Errorf("%q shrank to %dpx; expected a readable size", title, lines[0].Size)
		}
	}
}

func TestLayoutCoverTitleTruncatesAndSplits(t *testing.T) {
	long := layoutCoverTitle(strings.Repeat("Very Long Title ", 12))
	if last := long[len(long)-1].Text; !strings.HasSuffix(last, "…") {
		t.Errorf("overlong title should end with …, got %q", last)
	}
	word := layoutCoverTitle("Supercalifragilisticexpialidociousandthensomemorecharacters")
	if len(word) < 2 {
		t.Errorf("a word longer than a line should be split, got %d line(s)", len(word))
	}
}
