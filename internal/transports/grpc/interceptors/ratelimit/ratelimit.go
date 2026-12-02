// Package ratelimit rate-limits the public methods that cost something per
// call (AuthService.Login against brute force, InquiryService.Send against
// mail spam) per client IP and globally. The client IP is the first
// x-forwarded-for entry set by the Nuxt BFF (the only peer that can reach
// the gRPC port), falling back to the transport peer.
package ratelimit

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/altessa-s/go-atlas/data/limiters/storages"
	"github.com/altessa-s/go-atlas/data/limiters/storages/memory"
	"github.com/altessa-s/go-atlas/transport/grpc/interceptors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	authsvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/auth/v1"
	inquirysvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/inquiry/v1"
)

const interceptorName = "ratelimit"

const (
	loginPerIP    = 5
	loginGlobal   = 30
	inquiryPerIP  = 5
	inquiryGlobal = 60
)

// Rule limits one method: PerIP calls per Period per client IP, and Global
// calls per Period across all clients — the global budget caps a
// distributed attack (many IPs) at the cost of a temporary lockout.
type Rule struct {
	Key     string // limiter key prefix
	PerIP   int64
	Global  int64
	Period  time.Duration
	Message string // ResourceExhausted message
}

// Rules are the limited methods by full method name.
var Rules = map[string]Rule{
	authsvcpb.AuthService_Login_FullMethodName: {
		Key: "login", PerIP: loginPerIP, Global: loginGlobal, Period: time.Minute,
		Message: "too many login attempts",
	},
	inquirysvcpb.InquiryService_Send_FullMethodName: {
		Key: "inquiry", PerIP: inquiryPerIP, Global: inquiryGlobal, Period: time.Hour,
		Message: "too many inquiries",
	},
}

type interceptor struct {
	store storages.Storage
	rules map[string]Rule
}

// New builds the interceptor backed by an in-memory sliding window.
func New() interceptors.ServerInterceptor {
	return &interceptor{store: memory.New(), rules: Rules}
}

func (i *interceptor) Name() string { return interceptorName }

func (i *interceptor) ServerUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if rule, ok := i.rules[info.FullMethod]; ok {
			// Per-IP first, so one noisy client does not burn the global budget.
			if err := i.allow(ctx, rule.Key+":"+clientIP(ctx), rule.PerIP, rule); err != nil {
				return nil, err
			}
			if err := i.allow(ctx, rule.Key+":*", rule.Global, rule); err != nil {
				return nil, err
			}
		}
		return handler(ctx, req)
	}
}

func (i *interceptor) allow(ctx context.Context, key string, limit int64, rule Rule) error {
	if _, err := i.store.Allow(ctx, key, limit, rule.Period); err != nil {
		if errors.Is(err, storages.ErrLimitExceeded) {
			return status.Error(codes.ResourceExhausted, rule.Message)
		}
		return status.Error(codes.Unavailable, "rate limiter unavailable")
	}
	return nil
}

func (i *interceptor) ServerStreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		return handler(srv, ss)
	}
}

func clientIP(ctx context.Context) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if v := md.Get("x-forwarded-for"); len(v) > 0 {
			if first, _, _ := strings.Cut(v[0], ","); strings.TrimSpace(first) != "" {
				return strings.TrimSpace(first)
			}
		}
	}
	if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
		if host, _, err := net.SplitHostPort(p.Addr.String()); err == nil {
			return host
		}
		return p.Addr.String()
	}
	return "unknown"
}
