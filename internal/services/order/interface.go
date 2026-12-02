// Package order defines the Order service interface; the implementation
// lives in the order subpackage.
package order

import (
	"context"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Service manages the internal sales log.
type Service interface {
	// Create snapshots each line's product name and effective price on the
	// order date, unless a unit price is given.
	Create(ctx context.Context, in *entities.OrderCreate) (*entities.Order, error)
	Get(ctx context.Context, id string) (*entities.Order, error)
	Update(ctx context.Context, in *entities.OrderUpdate) (*entities.Order, error)
	Delete(ctx context.Context, in *entities.OrderDelete) error
	List(ctx context.Context, in *entities.OrdersList) (*entities.OrdersPage, error)
}

// ProductGetter is the slice of product.Service this service needs.
type ProductGetter interface {
	Get(ctx context.Context, id string) (*entities.Product, error)
}

// PriceResolver is the slice of price.Service this service needs.
type PriceResolver interface {
	Resolve(ctx context.Context, productIDs []string, at time.Time) (map[string]*entities.PriceQuote, error)
}
