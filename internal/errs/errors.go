// Package errs holds sentinel errors shared across services, storages, and
// transports. Compare with errors.Is, never string equality.
package errs

import "errors"

var (
	// ErrProductNotFound is returned when a product lookup finds no active row.
	ErrProductNotFound = errors.New("product not found")

	// ErrProductSlugConflict is returned when a product's slug collides with
	// another active product's slug.
	ErrProductSlugConflict = errors.New("product slug conflict")

	// ErrProductSKUConflict is returned when a product's SKU collides with
	// another active product's SKU.
	ErrProductSKUConflict = errors.New("product sku conflict")

	// ErrPriceRecordNotFound is returned when a price-record lookup finds no
	// active row.
	ErrPriceRecordNotFound = errors.New("price record not found")

	// ErrPriceRecordStarted is returned when canceling a price record whose
	// start time has already passed.
	ErrPriceRecordStarted = errors.New("price record has already started")

	// ErrPriceNoRegularPrice is returned when a discount is created for a
	// moment with no regular price in effect to discount from.
	ErrPriceNoRegularPrice = errors.New("no regular price in effect at discount start")

	// ErrPriceDiscountOverlap is returned when a new discount's period
	// overlaps another active discount of the same product.
	ErrPriceDiscountOverlap = errors.New("discount overlaps an existing discount")

	// ErrPriceInvalidDiscount is returned when a discount's input does not
	// produce a final price strictly between zero and the regular price.
	ErrPriceInvalidDiscount = errors.New("invalid discount")

	// ErrPriceStartsInPast is returned when a price record would start
	// before it is created: price history is append-only.
	ErrPriceStartsInPast = errors.New("price cannot start in the past")

	// ErrOrderNotFound is returned when an order lookup finds no active row.
	ErrOrderNotFound = errors.New("order not found")

	// ErrFaqNotFound is returned when a FAQ lookup finds no active row.
	ErrFaqNotFound = errors.New("faq not found")

	// ErrOrderItemPriceMissing is returned when an order line has no unit
	// price given and its product has no price on the order date.
	ErrOrderItemPriceMissing = errors.New("order item has no price")

	// ErrInvalidCredentials is returned when Login is given a wrong
	// username/password pair.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrAdminNotFound is returned when no admin credentials are stored for
	// a username. Internal: Login reports it as ErrInvalidCredentials.
	ErrAdminNotFound = errors.New("admin not found")

	// ErrUnauthenticated is returned when a request carries no valid
	// session token.
	ErrUnauthenticated = errors.New("unauthenticated")

	// ErrStaleEntity is returned when a write's OCC precondition (etag) no
	// longer matches the stored row.
	ErrStaleEntity = errors.New("stale entity")

	// ErrInvalidListCursor is returned when a list cursor fails validation.
	ErrInvalidListCursor = errors.New("invalid list cursor")

	// ErrInvalidArgument is returned when a request argument fails domain
	// validation.
	ErrInvalidArgument = errors.New("invalid argument")

	// ErrMailerNotConfigured is returned by mailer.Service.Send when
	// neither AppConfig.Resend nor AppConfig.Smtp is set.
	ErrMailerNotConfigured = errors.New("mailer not configured")
)
