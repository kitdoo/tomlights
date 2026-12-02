package slug

import "testing"

func TestMake(t *testing.T) {
	cases := map[string]string{
		"Magnetna šinska rasveta":  "magnetna-sinska-rasveta",
		"  Đak & ŽUTA lampa 12W ":  "djak-zuta-lampa-12w",
		"Шина 2м — црна":           "sina-2m-crna",
		"---":                      "",
		"Kontrolni blok (Zigbee)!": "kontrolni-blok-zigbee",
	}
	for in, want := range cases {
		if got := Make(in); got != want {
			t.Errorf("Make(%q) = %q, want %q", in, got, want)
		}
	}
}
