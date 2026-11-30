package catalog

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Title layout for the generated covers. An SVG <text> doesn't wrap, and an <img> SVG can't
// measure its own text, so we estimate widths on the server:
//
//  1. Estimate each line's width from per-character widths of a bold sans-serif (Arial Bold).
//  2. Try font sizes from large to small and wrap words by that width; use the first size that
//     fits in maxCoverLines. Words longer than a line are hard-split.
//  3. Safety net: a line whose estimate is close to the limit gets textLength, which makes the
//     renderer squeeze it to exactly the available width, whatever font it really uses.
const (
	coverTextX     = 24
	coverTextWidth = 300 - 2*coverTextX // 252px between the side margins
	maxCoverLines  = 4
	coverCenterY   = 210 // vertical centre of the title block (bottom stays free for the strip)
)

var coverFontSizes = []int{26, 24, 22, 20, 18}

type coverLine struct {
	Text    string
	Size    int
	Y       int
	Squeeze bool // render with textLength = coverTextWidth
}

// charWidth is an approximate advance width in ems for Arial Bold. Deliberately a little
// generous: overestimating only wraps earlier, underestimating would overflow.
func charWidth(r rune) float64 {
	switch {
	case r == ' ':
		return 0.30
	case strings.ContainsRune("ijl.,:;'!|", r):
		return 0.32
	case strings.ContainsRune("ft()-r", r):
		return 0.40
	case strings.ContainsRune("MWmw@%", r):
		return 0.92
	case unicode.IsUpper(r):
		return 0.74
	case unicode.IsDigit(r):
		return 0.58
	default:
		return 0.60
	}
}

func textWidth(s string, size int) float64 {
	w := 0.0
	for _, r := range s {
		w += charWidth(r)
	}
	return w * float64(size)
}

// wrapByWidth greedily fills lines up to maxWidth pixels at the given font size.
func wrapByWidth(s string, size int, maxWidth float64) []string {
	var lines []string
	cur := ""
	for _, word := range strings.Fields(s) {
		for _, piece := range splitLongWord(word, size, maxWidth) {
			switch {
			case cur == "":
				cur = piece
			case textWidth(cur+" "+piece, size) <= maxWidth:
				cur += " " + piece
			default:
				lines = append(lines, cur)
				cur = piece
			}
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// splitLongWord breaks a word that can't fit on one line into line-sized chunks.
func splitLongWord(word string, size int, maxWidth float64) []string {
	if textWidth(word, size) <= maxWidth {
		return []string{word}
	}
	var parts []string
	cur := ""
	for _, r := range word {
		if cur != "" && textWidth(cur+string(r), size) > maxWidth {
			parts = append(parts, cur)
			cur = ""
		}
		cur += string(r)
	}
	if cur != "" {
		parts = append(parts, cur)
	}
	return parts
}

// layoutCoverTitle picks the largest font size at which the title fits in maxCoverLines,
// truncating with "…" only if even the smallest size doesn't fit.
func layoutCoverTitle(title string) []coverLine {
	var texts []string
	size := coverFontSizes[len(coverFontSizes)-1]
	for _, s := range coverFontSizes {
		texts = wrapByWidth(title, s, coverTextWidth)
		size = s
		if len(texts) <= maxCoverLines {
			break
		}
	}
	if len(texts) > maxCoverLines {
		texts = texts[:maxCoverLines]
		last := texts[maxCoverLines-1]
		for last != "" && textWidth(last+"…", size) > coverTextWidth {
			_, n := utf8.DecodeLastRuneInString(last)
			last = strings.TrimRight(last[:len(last)-n], " ")
		}
		texts[maxCoverLines-1] = last + "…"
	}

	lineHeight := size * 6 / 5
	firstY := coverCenterY - (len(texts)-1)*lineHeight/2
	lines := make([]coverLine, len(texts))
	for i, t := range texts {
		lines[i] = coverLine{
			Text:    t,
			Size:    size,
			Y:       firstY + i*lineHeight,
			Squeeze: textWidth(t, size) > 0.9*coverTextWidth,
		}
	}
	return lines
}
