// Package catalog defines the public Catalog service interface; the
// implementation lives in the catalog subpackage.
package catalog

import (
	"context"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Service is the read-only public view of published products with prices.
type Service interface {
	Get(ctx context.Context, id string) (*entities.CatalogItem, error)
	List(ctx context.Context, in *entities.CatalogList) (*entities.List[entities.CatalogItem], error)
}

// ProductsLister is the slice of product.Service this service needs.
type ProductsLister interface {
	Get(ctx context.Context, id string) (*entities.Product, error)
	List(ctx context.Context, in *entities.ProductsList) (*entities.List[entities.Product], error)
}

// PriceResolver is the slice of price.Service this service needs.
type PriceResolver interface {
	Resolve(ctx context.Context, productIDs []string, at time.Time) (map[string]*entities.PriceQuote, error)
}
