// Package searchtext folds text for simple word search: lower case,
// Serbian Latin diacritics and Cyrillic letters mapped to plain Latin, and
// everything but letters and digits treated as a word break. A stored
// field keeps Fold(text); a query matches when it contains every one of
// Words(query).
package searchtext

import (
	"strings"
	"unicode"
)

// translit maps the letters a plain keyboard lacks.
var translit = map[rune]string{
	'č': "c", 'ć': "c", 'š': "s", 'ž': "z", 'đ': "dj",
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'ђ': "dj", 'е': "e", 'ж': "z", 'з': "z",
	'и': "i", 'ј': "j", 'к': "k", 'л': "l", 'љ': "lj", 'м': "m", 'н': "n", 'њ': "nj", 'о': "o",
	'п': "p", 'р': "r", 'с': "s", 'т': "t", 'ћ': "c", 'у': "u", 'ф': "f", 'х': "h", 'ц': "c",
	'ч': "c", 'џ': "dz", 'ш': "s",
}

// Fold returns text lower-cased and transliterated, its words separated by
// single spaces.
func Fold(text string) string {
	return strings.Join(Words(text), " ")
}

// Words returns the folded words of text.
func Words(text string) []string {
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch t, ok := translit[r]; {
		case ok:
			b.WriteString(t)
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			b.WriteByte(' ')
		}
	}
	return strings.Fields(b.String())
}
