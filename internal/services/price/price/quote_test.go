package price

import (
	"errors"
	"testing"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
)

const window = 30 * 24 * time.Hour

var t0 = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func day(n int) time.Time { return t0.AddDate(0, 0, n) }

func regular(start time.Time, amount int64) *entities.PriceRecord {
	return &entities.PriceRecord{Kind: entities.PriceKindRegular, StartsAt: start, PriceAmount: amount, CreatedAt: start}
}

func discount(start time.Time, end *time.Time, amount int64, pct int32) *entities.PriceRecord {
	return &entities.PriceRecord{Kind: entities.PriceKindDiscount, StartsAt: start, EndsAt: end, PriceAmount: amount, DiscountPercentage: pct, CreatedAt: start}
}

func ptr[T any](v T) *T { return &v }

func TestComputeQuoteNoPrice(t *testing.T) {
	if q := computeQuote("p", nil, day(0), window); q != nil {
		t.Fatalf("want nil, got %+v", q)
	}
	future := []*entities.PriceRecord{regular(day(10), 1000)}
	if q := computeQuote("p", future, day(0), window); q != nil {
		t.Fatalf("future-dated price must not apply yet, got %+v", q)
	}
}

func TestComputeQuoteRegularNewestWins(t *testing.T) {
	recs := []*entities.PriceRecord{regular(day(0), 1000), regular(day(5), 1200), regular(day(20), 900)}
	if q := computeQuote("p", recs, day(10), window); q.PriceAmount != 1200 || q.OldPriceAmount != nil {
		t.Fatalf("got %+v", q)
	}
	if q := computeQuote("p", recs, day(20), window); q.PriceAmount != 900 {
		t.Fatalf("at start boundary want 900, got %d", q.PriceAmount)
	}
}

func TestComputeQuoteDiscount(t *testing.T) {
	// 1300 until day 40, briefly 1249 days 45-50, then back to 1300; 20% off from day 60.
	recs := []*entities.PriceRecord{
		regular(day(0), 1300),
		discount(day(45), ptr(day(50)), 1249, 4),
		discount(day(60), ptr(day(70)), 1040, 20),
	}
	q := computeQuote("p", recs, day(65), window)
	if q.PriceAmount != 1040 || *q.OldPriceAmount != 1300 || *q.DiscountPercentage != 20 {
		t.Fatalf("got %+v", q)
	}
	if *q.LowestPrice30dAmount != 1249 {
		t.Fatalf("lowest30d want 1249 (days 45-50 within 30d before day 60), got %d", *q.LowestPrice30dAmount)
	}
	if !q.DiscountEndsAt.Equal(day(70)) {
		t.Fatalf("ends at %v", q.DiscountEndsAt)
	}
	if q := computeQuote("p", recs, day(70), window); q.PriceAmount != 1300 || q.OldPriceAmount != nil {
		t.Fatalf("discount must end exclusively at endsAt, got %+v", q)
	}
}

func TestComputeQuoteLowestOutsideWindowIgnored(t *testing.T) {
	recs := []*entities.PriceRecord{
		regular(day(0), 900),
		regular(day(10), 1300),
		discount(day(60), nil, 1100, 15),
	}
	q := computeQuote("p", recs, day(61), window)
	if *q.LowestPrice30dAmount != 1300 {
		t.Fatalf("900 ended >30d before discount; want 1300, got %d", *q.LowestPrice30dAmount)
	}
}

func TestComputeQuoteLowestFallsBackToRegular(t *testing.T) {
	recs := []*entities.PriceRecord{regular(day(0), 1000), discount(day(0), nil, 800, 20)}
	q := computeQuote("p", recs, day(1), window)
	if *q.LowestPrice30dAmount != 1000 {
		t.Fatalf("want fallback to regular 1000, got %d", *q.LowestPrice30dAmount)
	}
}

func TestDiscountMath(t *testing.T) {
	if got := discountFromPercentage(1299000, 20); got != 1039200 {
		t.Fatalf("got %d", got)
	}
	if got := discountFromPercentage(999, 15); got != 849 { // 849.15 -> 849
		t.Fatalf("got %d", got)
	}
	if got := percentageFromFinal(1000000, 799000); got != 20 { // 20.1% -> 20
		t.Fatalf("got %d", got)
	}
	if got := percentageFromFinal(1000, 995); got != 1 { // 0.5% -> 1
		t.Fatalf("got %d", got)
	}
}

func TestOverlaps(t *testing.T) {
	cases := []struct {
		name string
		aS   time.Time
		aE   *time.Time
		bS   time.Time
		bE   *time.Time
		want bool
	}{
		{"disjoint", day(0), ptr(day(5)), day(5), ptr(day(9)), false},
		{"inside", day(0), ptr(day(10)), day(3), ptr(day(4)), true},
		{"open a", day(0), nil, day(30), ptr(day(31)), true},
		{"open b before a", day(10), ptr(day(12)), day(0), ptr(day(10)), false},
		{"both open", day(0), nil, day(100), nil, true},
	}
	for _, c := range cases {
		if got := overlaps(c.aS, c.aE, c.bS, c.bE); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestStartOfNeverBeforeNow(t *testing.T) {
	now := time.Date(2026, 11, 18, 15, 30, 40, 0, time.UTC)
	at := func(d time.Duration) *time.Time { v := now.Add(d); return &v }

	tests := []struct {
		name    string
		in      *time.Time
		want    time.Time
		wantErr bool
	}{
		{"absent is now", nil, now, false},
		{"same minute clamps to now", at(-40 * time.Second), now, false},
		{"future kept", at(time.Hour), now.Add(time.Hour), false},
		{"past rejected", at(-2 * time.Minute), time.Time{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := startOf(tt.in, now)
			if tt.wantErr {
				if !errors.Is(err, errs.ErrPriceStartsInPast) {
					t.Fatalf("err = %v, want ErrPriceStartsInPast", err)
				}
				return
			}
			if err != nil || !got.Equal(tt.want) {
				t.Fatalf("got %v, %v; want %v", got, err, tt.want)
			}
		})
	}
}
