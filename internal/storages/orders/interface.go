// Package orders defines the Order storage interface; the MongoDB
// implementation lives in the mongo subpackage.
package orders

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Storage persists orders. All reads filter out soft-deleted rows.
type Storage interface {
	// NextNumber atomically allocates the next "YYYY-NNNN" number for year.
	NextNumber(ctx context.Context, year int) (string, error)
	Insert(ctx context.Context, o *entities.Order) error
	Get(ctx context.Context, id string) (*entities.Order, error)
	List(ctx context.Context, in *entities.OrdersList) (*entities.List[entities.Order], error)
	// SumTotalAmount sums total_amount over every order matching in's
	// filters, ignoring pagination.
	SumTotalAmount(ctx context.Context, in *entities.OrdersList) (int64, error)
	// Update writes o, guarding on oldEtag when non-empty.
	Update(ctx context.Context, o *entities.Order, oldEtag string) error
	// SoftDelete hides an order; the caller supplies the new timestamp and
	// etag, so this method generates nothing.
	SoftDelete(ctx context.Context, in *entities.SoftDelete) error
}
