// Package auth provides the gRPC server interceptor that requires a valid
// admin bearer token on every method except the public catalog,
// inquiries, login, and the health/reflection probes go-atlas exempts by
// default.
//
// Exempting methods is safe only because the gRPC port is reachable solely
// from the Nuxt BFF, never from the public internet.
package auth

import (
	"context"
	"errors"

	"github.com/altessa-s/go-atlas/transport/grpc/interceptors"

	"github.com/kitdoo/tomlights/internal/errs"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	atlasauth "github.com/altessa-s/go-atlas/transport/grpc/interceptors/auth"
	authsvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/auth/v1"
	catalogsvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/catalog/v1"
	inquirysvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/inquiry/v1"
)

// TokenVerifier is the slice of auth.Service this interceptor needs.
type TokenVerifier interface {
	Authenticate(ctx context.Context, token string) error
}

// PublicMethods are reachable without a token.
var PublicMethods = []string{
	authsvcpb.AuthService_Login_FullMethodName,
	catalogsvcpb.CatalogService_Get_FullMethodName,
	catalogsvcpb.CatalogService_List_FullMethodName,
	inquirysvcpb.InquiryService_Send_FullMethodName,
}

// New builds the interceptor.
func New(verifier TokenVerifier) interceptors.ServerInterceptor {
	return atlasauth.ServerInterceptor(
		atlasauth.WithAuthFn(atlasauth.AuthFunc(func(ctx context.Context, req atlasauth.Request) (any, error) {
			tc, ok := req.TokenCredentials()
			if !ok || tc.Token.Expose() == "" {
				return nil, status.Error(codes.Unauthenticated, errs.ErrUnauthenticated.Error())
			}
			if err := verifier.Authenticate(ctx, tc.Token.Expose()); err != nil {
				if errors.Is(err, errs.ErrUnauthenticated) {
					return nil, status.Error(codes.Unauthenticated, errs.ErrUnauthenticated.Error())
				}
				return nil, status.Error(codes.Internal, "internal error")
			}
			return struct{}{}, nil
		})),
		atlasauth.WithClientAuth(atlasauth.ClientAuthFunc(func(ctx context.Context, _ atlasauth.Credentials) (context.Context, error) {
			return ctx, nil
		})),
		atlasauth.WithIgnoreMethods(PublicMethods...),
	)
}
