package bizdate

import (
	"testing"
	"time"
)

func TestStartOfDay(t *testing.T) {
	// 23:30 UTC on Jan 1 is 00:30 on Jan 2 in Belgrade (UTC+1).
	got := StartOfDay(time.Date(2026, 1, 1, 23, 30, 0, 0, time.UTC))
	want := time.Date(2026, 1, 1, 23, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if Year(time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC)) != 2027 {
		t.Fatal("new year in Belgrade must be 2027")
	}
}

func TestPricingMoment(t *testing.T) {
	now := time.Date(2026, 6, 10, 12, 0, 0, 0, time.UTC)
	if got := PricingMoment(now, now); !got.Equal(now) {
		t.Fatalf("today: got %v", got)
	}
	past := time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)
	want := time.Date(2026, 6, 1, 21, 59, 59, 0, time.UTC) // CEST = UTC+2
	if got := PricingMoment(past, now); !got.Equal(want) {
		t.Fatalf("past: got %v want %v", got, want)
	}
}
