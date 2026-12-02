// Package products defines the Product storage interface; the MongoDB
// implementation lives in the mongo subpackage.
package products

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Storage persists products. All reads filter out soft-deleted rows.
type Storage interface {
	// Insert returns errs.ErrProductSlugConflict or errs.ErrProductSKUConflict
	// on a natural-key collision with another active product (the unique
	// indexes guard the race after the service's SKUExists/SlugExists check).
	Insert(ctx context.Context, p *entities.Product) error
	Get(ctx context.Context, id string) (*entities.Product, error)
	// GetBatch returns the active products among ids, in no particular order.
	GetBatch(ctx context.Context, ids []string) ([]*entities.Product, error)
	// GetIncludingDeleted looks a product up regardless of soft delete, for
	// callers holding a historical reference (order lines).
	GetIncludingDeleted(ctx context.Context, id string) (*entities.Product, error)
	List(ctx context.Context, in *entities.ProductsList) (*entities.List[entities.Product], error)
	// Update writes p, guarding on oldEtag when non-empty.
	Update(ctx context.Context, p *entities.Product, oldEtag string) error
	// SoftDelete hides a product by stamping deleted_at (and the SKU with
	// the deletion time); the caller supplies the new values, so this
	// method generates nothing.
	SoftDelete(ctx context.Context, in *entities.ProductSoftDelete) error
	// SetFamilyHead marks headID as the head of familyID and every other
	// active member as not, without touching etags.
	SetFamilyHead(ctx context.Context, familyID, headID string) error
	// SKUExists reports whether an active product uses sku.
	SKUExists(ctx context.Context, sku string) (bool, error)
	// SlugExists reports whether an active product other than excludeID uses slug.
	SlugExists(ctx context.Context, slug, excludeID string) (bool, error)
}
