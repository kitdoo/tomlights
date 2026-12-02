package order

import (
	"context"

	"github.com/altessa-s/go-atlas/domain/converter"
	"github.com/altessa-s/go-atlas/domain/converter/codec/unixtime"
	"github.com/altessa-s/go-atlas/domain/proto/fieldmask"

	"github.com/kitdoo/tomlights/internal/entities"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	coreslices "github.com/altessa-s/go-atlas/core/collections/slices"
	ordersvc "github.com/kitdoo/tomlights/internal/services/order"
	ordersvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/order/v1"
	orderpb "github.com/kitdoo/tomlights/proto/gen/go/types/order"
)

var withUnixTimeCodec = converter.WithCodecs(unixtime.New())

// Handler implements ordersvcpb.OrdersServiceServer.
type Handler struct {
	ordersvcpb.UnimplementedOrdersServiceServer
	svc ordersvc.Service
}

// New builds a Handler.
func New(svc ordersvc.Service) *Handler { return &Handler{svc: svc} }

// Register attaches the handler to gs.
func (h *Handler) Register(gs *grpc.Server, _ <-chan struct{}) {
	ordersvcpb.RegisterOrdersServiceServer(gs, h)
}

func applyReadMask(mask *fieldmaskpb.FieldMask, msg *orderpb.Order) {
	if msg == nil || mask == nil || len(mask.GetPaths()) == 0 {
		return
	}
	fieldmask.FromProtoFieldMask(mask).Filter(msg)
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func toProto(o *entities.Order) *orderpb.Order {
	return converter.Convert(o, &orderpb.Order{}, withUnixTimeCodec)
}

func (h *Handler) Create(ctx context.Context, in *ordersvcpb.OrderCreateRequest) (*ordersvcpb.OrderCreateResponse, error) {
	o, err := h.svc.Create(ctx, converter.Convert(in, &entities.OrderCreate{}, withUnixTimeCodec))
	if err != nil {
		return nil, err
	}
	out := toProto(o)
	applyReadMask(in.GetOptions().GetReadMask(), out)
	return &ordersvcpb.OrderCreateResponse{Order: out}, nil
}

func (h *Handler) Get(ctx context.Context, in *ordersvcpb.OrderGetRequest) (*ordersvcpb.OrderGetResponse, error) {
	o, err := h.svc.Get(ctx, in.GetId())
	if err != nil {
		return nil, err
	}
	out := toProto(o)
	applyReadMask(in.GetOptions().GetReadMask(), out)
	return &ordersvcpb.OrderGetResponse{Order: out}, nil
}

func (h *Handler) Update(ctx context.Context, in *ordersvcpb.OrderUpdateRequest) (*ordersvcpb.OrderUpdateResponse, error) {
	update := &entities.OrderUpdate{Etag: optionalString(in.GetOptions().GetEtag())}

	var fm fieldmask.FieldMask
	if pbMask := in.GetOptions().GetUpdateMask(); pbMask != nil {
		fm = fieldmask.FromProtoFieldMask(pbMask).Union(fieldmask.FromPaths("id"))
		if err := fm.ApplyUpdateMask(in); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	}
	converter.Convert(in, update, withUnixTimeCodec, converter.WithIgnoreNilValues())
	// A repeated field has no wire presence: a masked, empty list must reach
	// the service as "replace with nothing" so it can reject it.
	if fm != nil && fm.Contains("items") && update.Items == nil {
		update.Items = []entities.OrderItemInput{}
	}

	o, err := h.svc.Update(ctx, update)
	if err != nil {
		return nil, err
	}
	return &ordersvcpb.OrderUpdateResponse{Order: toProto(o)}, nil
}

func (h *Handler) Delete(ctx context.Context, in *ordersvcpb.OrderDeleteRequest) (*ordersvcpb.OrderDeleteResponse, error) {
	del := &entities.OrderDelete{ID: in.GetId(), Etag: optionalString(in.GetOptions().GetEtag())}
	if err := h.svc.Delete(ctx, del); err != nil {
		return nil, err
	}
	return &ordersvcpb.OrderDeleteResponse{}, nil
}

func (h *Handler) List(ctx context.Context, in *ordersvcpb.OrdersListRequest) (*ordersvcpb.OrdersListResponse, error) {
	listIn := &entities.OrdersList{IncludeTotalCount: in.GetOptions().GetIncludeTotalCount()}
	if sort := in.GetSort(); sort != nil {
		listIn.Sort = entities.OrdersListSort{
			Field:     entities.OrdersListSortField(sort.GetField()),
			Direction: entities.SortDirection(sort.GetDirection()),
		}
	}
	if pg := in.GetPagination(); pg != nil {
		listIn.Pagination = entities.ListPagination{Limit: pg.GetLimit(), Cursor: pg.GetCursor()}
	}
	if f := in.GetFilter(); f != nil {
		listIn.Statuses = coreslices.To(f.GetStatuses(), func(s orderpb.OrderStatus) entities.OrderStatus { return entities.OrderStatus(s) })
		listIn.ProductIDs = f.GetProductIds()
		listIn.SearchQuery = f.SearchQuery
		if p := f.GetOrderedAt(); p != nil {
			listIn.OrderedAt = converter.Convert(p, &entities.PeriodFilter{}, withUnixTimeCodec)
		}
	}

	page, err := h.svc.List(ctx, listIn)
	if err != nil {
		return nil, err
	}

	readMask := in.GetOptions().GetReadMask()
	out := &ordersvcpb.OrdersListResponse{
		Items: coreslices.To(page.Items, func(o *entities.Order) *orderpb.Order {
			item := toProto(o)
			applyReadMask(readMask, item)
			return item
		}),
		SumTotalAmount: page.SumTotalAmount,
	}
	if listIn.IncludeTotalCount {
		out.Total = &page.Total
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return out, nil
}
