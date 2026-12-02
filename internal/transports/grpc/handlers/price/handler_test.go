package price

import (
	"testing"
	"time"

	"github.com/altessa-s/go-atlas/domain/converter"

	"github.com/kitdoo/tomlights/internal/entities"

	pricepb "github.com/kitdoo/tomlights/proto/gen/go/types/price"
)

func TestQuoteToProto(t *testing.T) {
	old, lowest, pct := int64(120000), int64(110000), int32(20)
	ends := time.Unix(1_800_000_000, 0).UTC()
	got := converter.Convert(&entities.PriceQuote{
		ProductID: "p1", PriceAmount: 96000, OldPriceAmount: &old,
		DiscountPercentage: &pct, LowestPrice30dAmount: &lowest, DiscountEndsAt: &ends,
	}, &pricepb.PriceQuote{}, withUnixTimeCodec)

	if got.GetProductId() != "p1" || got.GetPriceAmount() != 96000 || got.GetOldPriceAmount() != old ||
		got.GetDiscountPercentage() != pct || got.GetLowestPrice30DAmount() != lowest ||
		got.GetDiscountEndsAt() != ends.Unix() {
		t.Fatalf("converted quote = %v", got)
	}
}
