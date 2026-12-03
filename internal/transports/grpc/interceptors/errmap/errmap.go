// Package errmap is the single place domain sentinels (internal/errs) become
// gRPC status codes. It configures go-atlas' errstatus interceptor, so
// handlers return service errors as-is. An unmapped error becomes
// codes.Internal with an opaque message; the original error stays attached
// for the logger interceptor.
package errmap

import (
	"log/slog"

	"github.com/altessa-s/go-atlas/transport/grpc/interceptors"
	"github.com/altessa-s/go-atlas/transport/grpc/interceptors/errstatus"

	"github.com/kitdoo/tomlights/internal/errs"

	"google.golang.org/grpc/codes"

	slogx "github.com/altessa-s/go-atlas/observability/slog"
)

// mapping maps one sentinel to a code. withDetail keeps the wrapped error's
// full text (the service adds the offending field or product name);
// otherwise the bare sentinel text is sent.
type mapping struct {
	err        error
	code       codes.Code
	withDetail bool
}

// mappings are matched with errors.Is, in order.
var mappings = []mapping{
	{err: errs.ErrProductNotFound, code: codes.NotFound},
	{err: errs.ErrOrderNotFound, code: codes.NotFound},
	{err: errs.ErrFaqNotFound, code: codes.NotFound},
	{err: errs.ErrPriceRecordNotFound, code: codes.NotFound},

	{err: errs.ErrProductSlugConflict, code: codes.AlreadyExists},
	{err: errs.ErrProductSKUConflict, code: codes.AlreadyExists},

	{err: errs.ErrStaleEntity, code: codes.Aborted},

	{err: errs.ErrInvalidListCursor, code: codes.InvalidArgument},
	{err: errs.ErrInvalidArgument, code: codes.InvalidArgument, withDetail: true},
	{err: errs.ErrPriceInvalidDiscount, code: codes.InvalidArgument, withDetail: true},
	{err: errs.ErrPriceStartsInPast, code: codes.InvalidArgument},

	{err: errs.ErrPriceRecordStarted, code: codes.FailedPrecondition},
	{err: errs.ErrPriceNoRegularPrice, code: codes.FailedPrecondition},
	{err: errs.ErrPriceDiscountOverlap, code: codes.FailedPrecondition},
	{err: errs.ErrOrderItemPriceMissing, code: codes.FailedPrecondition, withDetail: true},

	{err: errs.ErrInvalidCredentials, code: codes.Unauthenticated},
	{err: errs.ErrUnauthenticated, code: codes.Unauthenticated},

	{err: errs.ErrMailerNotConfigured, code: codes.Unavailable},
}

// New builds the interceptor.
func New() interceptors.ServerInterceptor {
	opts := make([]errstatus.Option, 0, len(mappings)+2)
	opts = append(opts,
		errstatus.WithLogger(slog.Default().With(slogx.Module("grpc:errstatus"))),
		errstatus.WithFinalizer(errstatus.DefaultFinalizer),
	)
	for _, m := range mappings {
		msg := m.err.Error()
		if m.withDetail {
			msg = "" // errstatus falls back to err.Error()
		}
		opts = append(opts, errstatus.WithErrorMapping(m.err, m.code, msg))
	}
	return errstatus.ServerInterceptor(opts...)
}
