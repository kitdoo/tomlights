// Package inquiry defines the Inquiry service interface; the implementation
// lives in the inquiry subpackage.
package inquiry

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Service sends visitors' order inquiries to the shop by email.
type Service interface {
	// Send emails the shop the visitor's contact details, the requested
	// SKUs with quantities and the project, with Reply-To set to the
	// visitor. Returns errs.ErrInvalidArgument without an email, products or
	// with an empty SKU, and errs.ErrMailerNotConfigured when no recipient
	// or mailer is set.
	Send(ctx context.Context, in *entities.Inquiry) error
}
