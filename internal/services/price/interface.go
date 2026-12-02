// Package price defines the PriceRecord service interface; the
// implementation lives in the price subpackage.
package price

import (
	"context"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Service manages immutable price records and computes effective prices.
type Service interface {
	// Create returns errs.ErrPriceNoRegularPrice or errs.ErrPriceDiscountOverlap
	// when a discount cannot be placed.
	Create(ctx context.Context, in *entities.PriceRecordCreate) (*entities.PriceRecord, error)
	// Delete cancels a record that has not started yet.
	Delete(ctx context.Context, in *entities.PriceRecordDelete) error
	List(ctx context.Context, in *entities.PriceRecordsList) (*entities.List[entities.PriceRecord], error)
	// Resolve computes each product's price at the given moment. Products
	// with no price in effect are absent from the result.
	Resolve(ctx context.Context, productIDs []string, at time.Time) (map[string]*entities.PriceQuote, error)
}

// ProductGetter is the slice of product.Service this service needs.
type ProductGetter interface {
	Get(ctx context.Context, id string) (*entities.Product, error)
}
