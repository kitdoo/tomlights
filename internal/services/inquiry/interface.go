// Package inquiry defines the Inquiry service interface; the implementation
// lives in the inquiry subpackage.
package inquiry

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"
)

// ProductsLister is the slice of product.Service the inquiry email needs:
// the products behind the requested SKUs.
type ProductsLister interface {
	List(ctx context.Context, in *entities.ProductsList) (*entities.List[entities.Product], error)
}

// Service sends visitors' order inquiries to the shop by email.
type Service interface {
	// Send emails the shop the visitor's contact details, the requested
	// products (name, variant, voltage and SKU) with quantities and the
	// project, with Reply-To set to the
	// visitor. Returns errs.ErrInvalidArgument without an email, products,
	// with an empty SKU or a quantity outside 1–entities.InquiryMaxQuantity,
	// and errs.ErrMailerNotConfigured when no recipient or mailer is set.
	Send(ctx context.Context, in *entities.Inquiry) error
}
