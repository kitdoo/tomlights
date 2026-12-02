// Package product defines the Product service interface; the implementation
// lives in the product subpackage.
package product

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Service orchestrates product business rules on top of products.Storage.
type Service interface {
	// Create derives the slug from the name when none is given.
	Create(ctx context.Context, in *entities.ProductCreate) (*entities.Product, error)
	Get(ctx context.Context, id string) (*entities.Product, error)
	// GetBatch returns the active products among ids, in the order of ids;
	// unknown or deleted ids are left out.
	GetBatch(ctx context.Context, ids []string) ([]*entities.Product, error)
	// GetIncludingDeleted resolves historical references (order lines).
	GetIncludingDeleted(ctx context.Context, id string) (*entities.Product, error)
	Update(ctx context.Context, in *entities.ProductUpdate) (*entities.Product, error)
	Delete(ctx context.Context, in *entities.ProductDelete) error
	List(ctx context.Context, in *entities.ProductsList) (*entities.List[entities.Product], error)
}
