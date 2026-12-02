package sku

import (
	"testing"
	"time"
)

func TestPart(t *testing.T) {
	for in, want := range map[string]string{
		"16 W":            "16W",
		"3000 K":          "3000K",
		"2 m":             "2M",
		"1,5 m":           "1.5M",
		"24°":             "24DEG",
		"120 °":           "120DEG",
		"AC 230 V":        "AC-230V",
		"šina":            "SINA",
		"čelik ćošak":     "CELIK-COSAK",
		"žuta":            "ZUTA",
		"đon":             "DJON",
		"Đurđevak":        "DJURDJEVAK",
		"  mat  crna  ":   "MAT-CRNA",
		"GU10 (keramika)": "GU10-KERAMIKA",
		"café":            "CAFE",
		"YZ-S5506":        "YZ-S5506",
		"20 mm":           "20MM",
		"2 x 5 W":         "2X-5W",
		"":                "",
		"—":               "",
	} {
		if got := Part(in); got != want {
			t.Errorf("Part(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBaseFormatting(t *testing.T) {
	got := Base(Input{
		System: "MAG48", Type: "LIGHT_SPOT",
		Details: []Detail{
			{Label: "Sistem", Value: "Magnetni 48 V, šina 20 mm"},
			{Label: LabelPower, Value: "16 W"},
			{Label: LabelCCT, Value: "3000 K"},
			{Label: LabelColor, Value: "bela"},
			{Label: "CRI", Value: "> 90"},
		},
	})
	// The color is a plain detail: it never enters the SKU.
	if want := "TL_MAG48_LIGHT_SPOT_16W_3000K"; got != want {
		t.Fatalf("Base = %q, want %q", got, want)
	}
}

func TestBaseOrderIsFixedPerType(t *testing.T) {
	details := []Detail{
		{Label: LabelColor, Value: "crna"},
		{Label: LabelBeam, Value: "24°"},
		{Label: LabelLength, Value: "2 m"},
		{Label: LabelPower, Value: "12 W"},
	}
	reversed := []Detail{details[3], details[2], details[1], details[0]}
	for _, tc := range []struct{ typ, want string }{
		{"LIGHT_GRID", "TL_MAG48_LIGHT_GRID_12W_24DEG_2M"},
		{"TRACK", "TL_MAG48_TRACK_2M_12W_24DEG"},
		{"CONNECTOR", "TL_MAG48_CONNECTOR_12W_2M_24DEG"},
	} {
		for _, ds := range [][]Detail{details, reversed} {
			if got := Base(Input{System: "MAG48", Type: tc.typ, Details: ds}); got != tc.want {
				t.Errorf("%s: Base = %q, want %q", tc.typ, got, tc.want)
			}
		}
	}
}

func TestBaseModelAndExtraAxes(t *testing.T) {
	got := Base(Input{
		System: "MAG220", Type: "LIGHT_PENDANT", Model: "square",
		Details: []Detail{
			{Label: "Oblik", Value: "kvadratna"},
			{Label: LabelPower, Value: "20 W"},
			{Label: "Kabl", Value: "1,5 m"},
		},
		// Snaga is a fixed param already; Oblik and Kabl are appended in axis order.
		Axes: []string{"Snaga", "Kabl", "Oblik"},
	})
	if want := "TL_MAG220_LIGHT_PENDANT_SQUARE_20W_1.5M_KVADRATNA"; got != want {
		t.Fatalf("Base = %q, want %q", got, want)
	}
}

func TestBaseNeverUsesColorEvenAsAxis(t *testing.T) {
	got := Base(Input{
		System: "MAG48", Type: "LIGHT_SPOT",
		Details: []Detail{{Label: LabelPower, Value: "20 W"}, {Label: LabelColor, Value: "bela"}},
		Axes:    []string{LabelPower, LabelColor},
	})
	if want := "TL_MAG48_LIGHT_SPOT_20W"; got != want {
		t.Fatalf("Base = %q, want %q", got, want)
	}
}

func TestBaseSkipsEmptyListsAndRanges(t *testing.T) {
	got := Base(Input{
		System: "NS", Type: "LIGHT_DOWN", Model: "YZ8116",
		Details: []Detail{
			{Label: LabelPower, Value: "12 W"},
			{Label: LabelColor, Value: "crna, bela, siva"},
			{Label: LabelCCT, Value: "2700–6000 K, podesiva"},
			{Label: LabelBeam, Value: "15-38° (zoom)"},
			{Label: LabelVoltage, Value: "AC 85 V–248 V"},
			{Label: LabelLength, Value: "  "},
		},
	})
	if want := "TL_NS_LIGHT_DOWN_YZ8116_12W"; got != want {
		t.Fatalf("Base = %q, want %q", got, want)
	}
	if got := Base(Input{System: "MAG48", Type: "TRACK", Details: []Detail{{Label: LabelCCT, Value: "3000 K / 4000 K"}}}); got != "TL_MAG48_TRACK" {
		t.Fatalf("slash list not skipped: %q", got)
	}
}

func TestSingle(t *testing.T) {
	for v, want := range map[string]bool{
		"1,5 m":           true,
		"crna, bela":      false,
		"crna,bela":       false,
		"3000 K / 4000 K": false,
		"3000–6000 K":     false,
		"15-38°":          false,
		"crna i bela":     false,
		"podesiva":        false,
		"24°":             true,
		"bela":            true,
	} {
		if got := single(v); got != want {
			t.Errorf("single(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestCollisionSuffix(t *testing.T) {
	base := "TL_MAG48_TRACK_SURFACE_2M"
	for n, want := range map[int]string{0: base, 1: base, 2: base + "_2", 3: base + "_3", 12: base + "_12"} {
		if got := WithSuffix(base, n); got != want {
			t.Errorf("WithSuffix(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestDeleted(t *testing.T) {
	at := time.Date(2026, 11, 13, 16, 30, 58, 0, time.FixedZone("CET", 3600))
	if got := Deleted("TL_MAG48_TRACK_2M", at); got != "TL_MAG48_TRACK_2M_20261113153058" {
		t.Fatalf("Deleted = %q", got)
	}
}
