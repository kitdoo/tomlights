package searchtext

import (
	"slices"
	"testing"
)

func TestFold(t *testing.T) {
	for in, want := range map[string]string{
		"Koliko košta šina od 2 m?": "koliko kosta sina od 2 m",
		"Đurđevak, ĆEVAP — žica":    "djurdjevak cevap zica",
		"Колико кошта шина":         "koliko kosta sina",
		"  48V / Zigbee-gateway  ":  "48v zigbee gateway",
	} {
		if got := Fold(in); got != want {
			t.Errorf("Fold(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Words("Šina, 48V"); !slices.Equal(got, []string{"sina", "48v"}) {
		t.Errorf("Words = %q", got)
	}
}
