package inquiry

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"

	"google.golang.org/grpc"

	coreslices "github.com/altessa-s/go-atlas/core/collections/slices"
	inquirysvc "github.com/kitdoo/tomlights/internal/services/inquiry"
	inquirysvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/inquiry/v1"
)

// Handler implements inquirysvcpb.InquiryServiceServer.
type Handler struct {
	inquirysvcpb.UnimplementedInquiryServiceServer
	svc inquirysvc.Service
}

// New builds a Handler.
func New(svc inquirysvc.Service) *Handler { return &Handler{svc: svc} }

// Register attaches the handler to gs.
func (h *Handler) Register(gs *grpc.Server, _ <-chan struct{}) {
	inquirysvcpb.RegisterInquiryServiceServer(gs, h)
}

func (h *Handler) Send(ctx context.Context, in *inquirysvcpb.InquirySendRequest) (*inquirysvcpb.InquirySendResponse, error) {
	err := h.svc.Send(ctx, &entities.Inquiry{
		Name:    in.GetName(),
		Email:   in.GetEmail(),
		Phone:   in.GetPhone(),
		Message: in.GetMessage(),
		Items: coreslices.To(in.GetItems(), func(it *inquirysvcpb.InquiryItem) entities.InquiryItem {
			return entities.InquiryItem{SKU: it.GetSku(), Quantity: it.GetQuantity()}
		}),
	})
	if err != nil {
		return nil, err
	}
	return &inquirysvcpb.InquirySendResponse{}, nil
}
