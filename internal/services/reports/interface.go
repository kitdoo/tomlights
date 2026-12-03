// Package reports defines the admin's downloadable reports service; the
// implementation lives in the reports subpackage.
package reports

import (
	"context"
	"io"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Service renders reports (internal/pkg/reports) straight to w. The data
// is read first, so an error comes before anything is written.
type Service interface {
	// OrdersXLSX writes every order matching filter (all pages, newest
	// first) and their sum as an Excel workbook. Sort and pagination of
	// filter are ignored.
	OrdersXLSX(ctx context.Context, filter *entities.OrdersList, w io.Writer) error
	// PriceTagsDOCX writes a showroom price tag per published product, in
	// catalog order, as a Word document.
	PriceTagsDOCX(ctx context.Context, w io.Writer) error
	// WarrantyDOCX writes the warranty card of the order (its products,
	// purchase date, customer) as a Word document and returns the order
	// number for the file name. errs.ErrOrderNotFound for an unknown id.
	WarrantyDOCX(ctx context.Context, orderID string, w io.Writer) (number string, err error)
}

// ProductGetter is the slice of product.Service this service needs: the
// SKUs printed on a warranty card.
type ProductGetter interface {
	Get(ctx context.Context, id string) (*entities.Product, error)
}
