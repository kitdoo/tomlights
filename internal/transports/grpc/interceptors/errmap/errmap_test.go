package errmap

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/kitdoo/tomlights/internal/errs"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMapping(t *testing.T) {
	unary := New().ServerUnaryInterceptor()
	info := &grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"}

	tests := []struct {
		name     string
		err      error
		wantCode codes.Code
		wantMsg  string
	}{
		{"sentinel", errs.ErrProductNotFound, codes.NotFound, "product not found"},
		{"wrapped sentinel keeps bare text", fmt.Errorf("load: %w", errs.ErrStaleEntity), codes.Aborted, "stale entity"},
		{"detail kept", fmt.Errorf("%w: model: bad", errs.ErrInvalidArgument), codes.InvalidArgument, "invalid argument: model: bad"},
		{"item price detail", fmt.Errorf("%w: Spot S", errs.ErrOrderItemPriceMissing), codes.FailedPrecondition, "order item has no price: Spot S"},
		{"credentials", errs.ErrInvalidCredentials, codes.Unauthenticated, "invalid credentials"},
		{"mailer", errs.ErrMailerNotConfigured, codes.Unavailable, "mailer not configured"},
		{"status passes through", status.Error(codes.InvalidArgument, "id: must be a valid UUID"), codes.InvalidArgument, "id: must be a valid UUID"},
		{"unknown is opaque", errors.New("mongo: connection refused"), codes.Internal, "Internal Server Error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := unary(context.Background(), nil, info, func(context.Context, any) (any, error) {
				return nil, tt.err
			})
			st, ok := status.FromError(err)
			if !ok {
				t.Fatalf("not a status error: %v", err)
			}
			if st.Code() != tt.wantCode || st.Message() != tt.wantMsg {
				t.Fatalf("got %s %q, want %s %q", st.Code(), st.Message(), tt.wantCode, tt.wantMsg)
			}
		})
	}
}
