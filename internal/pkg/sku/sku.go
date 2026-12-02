// Package sku builds product SKUs:
//
//	TL_{SYSTEM}_{TYPE}[_{MODEL}]_{params…}
//
// e.g. TL_MAG48_LIGHT_SPOT_20W. Params are the product's price/identity
// details in a fixed per-type order (see order), then the values of any
// other variant axes in axis order. The body color is never a param: one
// product covers all its colors ("Boja: crna, bela") at one price. A detail
// that lists several values or a range ("GU10 / MR16", "3000–6000 K,
// podesiva") is one product covering all of them, so it is skipped. Every part is upper-case
// ASCII: Serbian letters are transliterated (š→S, č/ć→C, ž→Z, đ→DJ), the
// space between a number and its unit is dropped ("16 W" → "16W"), "°"
// becomes "DEG", and other separators inside a part become "-"; "_" only
// separates parts.
package sku

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/kitdoo/tomlights/internal/pkg/slug"
)

// Prefix is the company prefix every SKU starts with.
const Prefix = "TL"

// deletedLayout is the deletion timestamp appended to a deleted product's SKU.
const deletedLayout = "20060102150405"

// Detail labels the SKU params are read from.
const (
	LabelLength  = "Dužina"
	LabelPower   = "Snaga"
	LabelCCT     = "Temperatura boje"
	LabelBeam    = "Ugao snopa"
	LabelVoltage = "Napon"
)

// LabelColor is the body color detail. It is a plain detail: it never
// enters the SKU and is not allowed as a variant axis.
const LabelColor = "Boja"

var (
	lightOrder   = []string{LabelPower, LabelCCT, LabelBeam, LabelVoltage, LabelLength}
	trackOrder   = []string{LabelLength, LabelPower, LabelVoltage, LabelCCT, LabelBeam}
	defaultOrder = []string{LabelPower, LabelVoltage, LabelLength, LabelCCT, LabelBeam}
)

// order is the fixed param order for a type code.
func order(typeCode string) []string {
	switch {
	case strings.HasPrefix(typeCode, "LIGHT"):
		return lightOrder
	case typeCode == "TRACK":
		return trackOrder
	default:
		return defaultOrder
	}
}

// Detail is one "label: value" product detail.
type Detail struct {
	Label string
	Value string
}

// Input is what a SKU is derived from.
type Input struct {
	System  string // system code, e.g. "MAG48" or "NS"
	Type    string // type code, e.g. "LIGHT_SPOT"
	Model   string // optional model code, e.g. "FOLD"
	Details []Detail
	// Axes are the variant axes; those outside the fixed params are
	// appended in this order.
	Axes []string
}

// Base is the SKU before any collision suffix.
func Base(in Input) string {
	// System and type are fixed enum codes ("LIGHT_SPOT" keeps its "_").
	parts := []string{Prefix, in.System, in.Type, Part(in.Model)}
	used := map[string]bool{LabelColor: true}
	for _, label := range order(in.Type) {
		used[label] = true
		parts = append(parts, param(in.Details, label))
	}
	for _, axis := range in.Axes {
		if !used[axis] {
			used[axis] = true
			parts = append(parts, param(in.Details, axis))
		}
	}
	out := parts[:0]
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "_")
}

// WithSuffix is base for n ≤ 1, else base_N: the n-th product with the same base.
func WithSuffix(base string, n int) string {
	if n <= 1 {
		return base
	}
	return base + "_" + strconv.Itoa(n)
}

// Deleted is a deleted product's SKU: the deletion time (UTC,
// YYYYMMDDhhmmss) appended, so the SKU frees up but stays findable.
func Deleted(sku string, at time.Time) string {
	return sku + "_" + at.UTC().Format(deletedLayout)
}

func param(details []Detail, label string) string {
	for _, d := range details {
		if d.Label != label {
			continue
		}
		v := strings.TrimSpace(d.Value)
		if v == "" || !single(v) {
			return ""
		}
		return Part(v)
	}
	return ""
}

var (
	listComma   = regexp.MustCompile(`,(?:\D|$)|(?:^|\D),`) // a comma that is not a decimal comma
	numberRange = regexp.MustCompile(`\d\s*[-–—]\s*\d`)
	rangeWords  = regexp.MustCompile(`(?i)\b(ili|i|do|podesiv[aeiou]?)\b|[–—/;+]`)
)

// single reports whether v is one value, not a list ("crna, bela",
// "GU10 / MR16") or a range ("3000–6000 K", "15-38°").
func single(v string) bool {
	return !listComma.MatchString(v) && !numberRange.MatchString(v) && !rangeWords.MatchString(v)
}

// Part normalizes one SKU part: upper-case ASCII with Serbian letters
// transliterated, "°" → "DEG", a decimal comma → ".", the space between a
// number and its unit dropped, other separator runs → "-".
func Part(s string) string {
	runes := []rune(strings.ToLower(strings.TrimSpace(s)))
	var b strings.Builder
	sep := false
	flush := func() {
		if sep && b.Len() > 0 {
			b.WriteByte('-')
		}
		sep = false
	}
	for i, r := range runes {
		switch {
		case r == '°':
			b.WriteString("DEG")
			sep = false
		case (r == ',' || r == '.') && i > 0 && i+1 < len(runes) && unicode.IsDigit(runes[i-1]) && unicode.IsDigit(runes[i+1]):
			b.WriteByte('.')
			sep = false
		case unicode.IsSpace(r) && i > 0 && unicode.IsDigit(runes[i-1]) && unitFollows(runes[i+1:]):
			// "16 W" → "16W": skip the space before a unit.
		default:
			if t, ok := slug.Translit(r); ok {
				flush()
				b.WriteString(strings.ToUpper(t))
				continue
			}
			if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
				flush()
				b.WriteRune(unicode.ToUpper(r))
				continue
			}
			if folded := fold(r); folded != "" {
				flush()
				b.WriteString(folded)
				continue
			}
			sep = true
		}
	}
	return strings.Trim(b.String(), "-.")
}

// unitFollows reports whether the rest starts with a short unit word
// ("W", "K", "m", "mm", "V", "°") rather than another word.
func unitFollows(rest []rune) bool {
	n := 0
	for _, r := range rest {
		if unicode.IsSpace(r) && n == 0 {
			return false
		}
		if r == '°' {
			return n == 0
		}
		if !unicode.IsLetter(r) {
			break
		}
		n++
	}
	return n > 0 && n <= 3
}

// fold spells a few non-Serbian Latin letters with diacritics in ASCII.
func fold(r rune) string {
	switch r {
	case 'á', 'à', 'â', 'ä', 'ã', 'å':
		return "A"
	case 'é', 'è', 'ê', 'ë':
		return "E"
	case 'í', 'ì', 'î', 'ï':
		return "I"
	case 'ó', 'ò', 'ô', 'ö', 'õ', 'ø':
		return "O"
	case 'ú', 'ù', 'û', 'ü':
		return "U"
	case 'ñ':
		return "N"
	case 'ç':
		return "C"
	default:
		return ""
	}
}
