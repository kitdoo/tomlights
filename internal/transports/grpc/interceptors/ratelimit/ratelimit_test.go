package ratelimit

import (
	"context"
	"fmt"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	authsvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/auth/v1"
	inquirysvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/inquiry/v1"
)

var loginRule = Rules[authsvcpb.AuthService_Login_FullMethodName]

func TestLoginLimitedPerIP(t *testing.T) {
	unary := New().ServerUnaryInterceptor()
	ok := func(context.Context, any) (any, error) { return "ok", nil }
	login := &grpc.UnaryServerInfo{FullMethod: authsvcpb.AuthService_Login_FullMethodName}
	ctxFor := func(ip string) context.Context {
		return metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-forwarded-for", ip+", 10.0.0.1"))
	}

	for n := int64(1); n <= loginRule.PerIP; n++ {
		if _, err := unary(ctxFor("1.2.3.4"), nil, login, ok); err != nil {
			t.Fatalf("attempt %d rejected: %v", n, err)
		}
	}
	_, err := unary(ctxFor("1.2.3.4"), nil, login, ok)
	if status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("attempt %d: want ResourceExhausted, got %v", loginRule.PerIP+1, err)
	}
	if _, err := unary(ctxFor("5.6.7.8"), nil, login, ok); err != nil {
		t.Fatalf("other IP rejected: %v", err)
	}
	other := &grpc.UnaryServerInfo{FullMethod: "/tomlights.grpc.catalog.v1.CatalogService/List"}
	if _, err := unary(ctxFor("1.2.3.4"), nil, other, ok); err != nil {
		t.Fatalf("non-login method limited: %v", err)
	}
}

func TestInquiryLimitedSeparately(t *testing.T) {
	unary := New().ServerUnaryInterceptor()
	ok := func(context.Context, any) (any, error) { return "ok", nil }
	send := &grpc.UnaryServerInfo{FullMethod: inquirysvcpb.InquiryService_Send_FullMethodName}
	login := &grpc.UnaryServerInfo{FullMethod: authsvcpb.AuthService_Login_FullMethodName}
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-forwarded-for", "1.2.3.4"))

	rule := Rules[send.FullMethod]
	for n := int64(1); n <= rule.PerIP; n++ {
		if _, err := unary(ctx, nil, send, ok); err != nil {
			t.Fatalf("inquiry %d rejected: %v", n, err)
		}
	}
	if _, err := unary(ctx, nil, send, ok); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("inquiry %d: want ResourceExhausted, got %v", rule.PerIP+1, err)
	}
	// Inquiries spend their own budget, not the login one.
	if _, err := unary(ctx, nil, login, ok); err != nil {
		t.Fatalf("login rejected after inquiries: %v", err)
	}
}

func TestLoginLimitedGlobally(t *testing.T) {
	unary := New().ServerUnaryInterceptor()
	ok := func(context.Context, any) (any, error) { return "ok", nil }
	login := &grpc.UnaryServerInfo{FullMethod: authsvcpb.AuthService_Login_FullMethodName}
	ctxFor := func(n int) context.Context {
		ip := fmt.Sprintf("10.1.%d.%d", n/256, n%256)
		return metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-forwarded-for", ip))
	}

	// A different IP per attempt never trips the per-IP limit…
	for n := 0; n < int(loginRule.Global); n++ {
		if _, err := unary(ctxFor(n), nil, login, ok); err != nil {
			t.Fatalf("attempt %d rejected: %v", n+1, err)
		}
	}
	// …but the global budget still caps the total.
	_, err := unary(ctxFor(int(loginRule.Global)), nil, login, ok)
	if status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("attempt %d: want ResourceExhausted, got %v", loginRule.Global+1, err)
	}
}
