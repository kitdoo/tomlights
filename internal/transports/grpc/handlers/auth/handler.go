package auth

import (
	"context"

	"github.com/altessa-s/go-atlas/domain/converter"
	"github.com/altessa-s/go-atlas/domain/converter/codec/unixtime"

	"github.com/kitdoo/tomlights/internal/entities"

	"google.golang.org/grpc"

	authsvc "github.com/kitdoo/tomlights/internal/services/auth"
	authsvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/auth/v1"
)

var withUnixTimeCodec = converter.WithCodecs(unixtime.New())

// Handler implements authsvcpb.AuthServiceServer.
type Handler struct {
	authsvcpb.UnimplementedAuthServiceServer
	svc authsvc.Service
}

// New builds a Handler.
func New(svc authsvc.Service) *Handler { return &Handler{svc: svc} }

// Register attaches the handler to gs.
func (h *Handler) Register(gs *grpc.Server, _ <-chan struct{}) {
	authsvcpb.RegisterAuthServiceServer(gs, h)
}

func (h *Handler) Login(ctx context.Context, in *authsvcpb.AuthLoginRequest) (*authsvcpb.AuthLoginResponse, error) {
	sess, err := h.svc.Login(ctx, converter.Convert(in, &entities.AuthLogin{}))
	if err != nil {
		return nil, err
	}
	return converter.Convert(sess, &authsvcpb.AuthLoginResponse{}, withUnixTimeCodec), nil
}
