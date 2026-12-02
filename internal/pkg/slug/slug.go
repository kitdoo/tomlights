// Package slug builds URL slugs from Serbian (Latin or Cyrillic) text.
package slug

import (
	"strings"
	"unicode"
)

// MaxLen bounds a generated slug, leaving room for a "-NN" suffix.
const MaxLen = 120

var translit = map[rune]string{
	'š': "s", 'đ': "dj", 'č': "c", 'ć': "c", 'ž': "z",
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'ђ': "dj", 'е': "e", 'ж': "z",
	'з': "z", 'и': "i", 'ј': "j", 'к': "k", 'л': "l", 'љ': "lj", 'м': "m", 'н': "n",
	'њ': "nj", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'ћ': "c", 'у': "u",
	'ф': "f", 'х': "h", 'ц': "c", 'ч': "c", 'џ': "dz", 'ш': "s",
}

// Translit returns the lower-case ASCII spelling of a lower-case Serbian
// letter (Latin or Cyrillic), e.g. 'š' → "s", 'đ' → "dj".
func Translit(r rune) (string, bool) {
	t, ok := translit[r]
	return t, ok
}

// Make lower-cases s, transliterates Serbian letters to ASCII and joins the
// remaining alphanumeric runs with single dashes.
func Make(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if t, ok := translit[r]; ok {
			b.WriteString(t)
			dash = false
			continue
		}
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.TrimRight(b.String(), "-")
	if len(out) > MaxLen {
		out = strings.TrimRight(out[:MaxLen], "-")
	}
	return out
}
