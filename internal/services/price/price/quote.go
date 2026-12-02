package price

import (
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
)

// regularAt returns the newest regular record started by t. records must be
// ordered by StartsAt then CreatedAt ascending.
func regularAt(records []*entities.PriceRecord, t time.Time) *entities.PriceRecord {
	var found *entities.PriceRecord
	for _, r := range records {
		if r.Kind == entities.PriceKindRegular && !r.StartsAt.After(t) {
			found = r
		}
	}
	return found
}

// discountAt returns the newest discount in effect at t.
func discountAt(records []*entities.PriceRecord, t time.Time) *entities.PriceRecord {
	var found *entities.PriceRecord
	for _, r := range records {
		if r.Kind == entities.PriceKindDiscount && r.ActiveAt(t) {
			found = r
		}
	}
	return found
}

// effectiveAt is the discount price in effect at t, else the regular price.
func effectiveAt(records []*entities.PriceRecord, t time.Time) (int64, bool) {
	if d := discountAt(records, t); d != nil {
		return d.PriceAmount, true
	}
	if r := regularAt(records, t); r != nil {
		return r.PriceAmount, true
	}
	return 0, false
}

// lowestBefore is the lowest effective price in [end-window, end). Prices are
// piecewise constant, changing only at record boundaries, so sampling the
// window start and every boundary inside the window is exact.
func lowestBefore(records []*entities.PriceRecord, end time.Time, window time.Duration) (int64, bool) {
	start := end.Add(-window)
	points := []time.Time{start}
	for _, r := range records {
		if r.StartsAt.After(start) && r.StartsAt.Before(end) {
			points = append(points, r.StartsAt)
		}
		if r.EndsAt != nil && r.EndsAt.After(start) && r.EndsAt.Before(end) {
			points = append(points, *r.EndsAt)
		}
	}
	var lowest int64
	found := false
	for _, p := range points {
		if amount, ok := effectiveAt(records, p); ok && (!found || amount < lowest) {
			lowest, found = amount, true
		}
	}
	return lowest, found
}

// computeQuote prices one product at t from its active records (ordered by
// StartsAt then CreatedAt). Returns nil when no price is in effect.
func computeQuote(productID string, records []*entities.PriceRecord, t time.Time, window time.Duration) *entities.PriceQuote {
	regular := regularAt(records, t)
	discount := discountAt(records, t)
	if discount == nil {
		if regular == nil {
			return nil
		}
		return &entities.PriceQuote{ProductID: productID, PriceAmount: regular.PriceAmount}
	}

	q := &entities.PriceQuote{
		ProductID:          productID,
		PriceAmount:        discount.PriceAmount,
		DiscountPercentage: &discount.DiscountPercentage,
		DiscountEndsAt:     discount.EndsAt,
	}
	if regular != nil {
		old := regular.PriceAmount
		q.OldPriceAmount = &old
	}
	if lowest, ok := lowestBefore(records, discount.StartsAt, window); ok {
		q.LowestPrice30dAmount = &lowest
	} else if q.OldPriceAmount != nil {
		lowest := *q.OldPriceAmount
		q.LowestPrice30dAmount = &lowest
	}
	return q
}

// percent is the whole-percentage base.
const percent = 100

// discountFromPercentage is the final price of a pct% discount off base,
// rounded half up to a whole basis point.
func discountFromPercentage(base int64, pct int32) int64 {
	return (base*int64(percent-pct) + percent/2) / percent
}

// percentageFromFinal is the whole-percent discount that takes base to final,
// rounded half up.
func percentageFromFinal(base, final int64) int32 {
	// (base-final)*100/base rounded half up, kept in integers.
	return int32(((base-final)*percent*2 + base) / (2 * base)) //nolint:gosec,mnd // 0..100 for 0 < final < base
}

// overlaps reports whether discount periods [aStart,aEnd) and [bStart,bEnd)
// intersect; a nil end is open-ended.
func overlaps(aStart time.Time, aEnd *time.Time, bStart time.Time, bEnd *time.Time) bool {
	aBeforeBEnds := bEnd == nil || aStart.Before(*bEnd)
	bBeforeAEnds := aEnd == nil || bStart.Before(*aEnd)
	return aBeforeBEnds && bBeforeAEnds
}
