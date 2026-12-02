package product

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
	productsvc "github.com/kitdoo/tomlights/internal/services/product"
	productsvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/product/v1"
	productpb "github.com/kitdoo/tomlights/proto/gen/go/types/product"
)

// unixtime.New() bridges int64 Unix-second proto fields with time.Time
// entity fields — see PROTO_DEVELOPMENT_STANDARD.md § Timestamps.
var withUnixTimeCodec = converter.WithCodecs(unixtime.New())

// Handler implements productsvcpb.ProductsServiceServer.
type Handler struct {
	productsvcpb.UnimplementedProductsServiceServer
	svc productsvc.Service
}

// New builds a Handler.
func New(svc productsvc.Service) *Handler { return &Handler{svc: svc} }

// Register attaches the handler to gs.
func (h *Handler) Register(gs *grpc.Server, _ <-chan struct{}) {
	productsvcpb.RegisterProductsServiceServer(gs, h)
}

func applyReadMask(mask *fieldmaskpb.FieldMask, msg *productpb.Product) {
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

func toProto(p *entities.Product) *productpb.Product {
	return converter.Convert(p, &productpb.Product{}, withUnixTimeCodec)
}

func (h *Handler) Create(ctx context.Context, in *productsvcpb.ProductCreateRequest) (*productsvcpb.ProductCreateResponse, error) {
	p, err := h.svc.Create(ctx, converter.Convert(in, &entities.ProductCreate{}, withUnixTimeCodec))
	if err != nil {
		return nil, err
	}
	out := toProto(p)
	applyReadMask(in.GetOptions().GetReadMask(), out)
	return &productsvcpb.ProductCreateResponse{Product: out}, nil
}

func (h *Handler) Get(ctx context.Context, in *productsvcpb.ProductGetRequest) (*productsvcpb.ProductGetResponse, error) {
	p, err := h.svc.Get(ctx, in.GetId())
	if err != nil {
		return nil, err
	}
	out := toProto(p)
	applyReadMask(in.GetOptions().GetReadMask(), out)
	return &productsvcpb.ProductGetResponse{Product: out}, nil
}

func (h *Handler) GetBatch(ctx context.Context, in *productsvcpb.ProductsGetBatchRequest) (*productsvcpb.ProductsGetBatchResponse, error) {
	items, err := h.svc.GetBatch(ctx, in.GetIds())
	if err != nil {
		return nil, err
	}
	return &productsvcpb.ProductsGetBatchResponse{Items: coreslices.To(items, toProto)}, nil
}

func (h *Handler) Update(ctx context.Context, in *productsvcpb.ProductUpdateRequest) (*productsvcpb.ProductUpdateResponse, error) {
	update := &entities.ProductUpdate{Etag: optionalString(in.GetOptions().GetEtag())}

	var fm fieldmask.FieldMask
	if pbMask := in.GetOptions().GetUpdateMask(); pbMask != nil {
		fm = fieldmask.FromProtoFieldMask(pbMask).Union(fieldmask.FromPaths("id"))
		if err := fm.ApplyUpdateMask(in); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	}
	converter.Convert(in, update, withUnixTimeCodec, converter.WithIgnoreNilValues())
	// A repeated field has no wire presence: a masked, empty list means
	// "clear", which the converter would otherwise read as "unchanged".
	if fm != nil && fm.Contains("images") && update.Images == nil {
		update.Images = []entities.ProductImage{}
	}
	if fm != nil && fm.Contains("details") && update.Details == nil {
		update.Details = []entities.ProductDetail{}
	}
	if fm != nil && fm.Contains("variantAxes") && update.VariantAxes == nil {
		update.VariantAxes = []string{}
	}

	p, err := h.svc.Update(ctx, update)
	if err != nil {
		return nil, err
	}
	return &productsvcpb.ProductUpdateResponse{Product: toProto(p)}, nil
}

func (h *Handler) Delete(ctx context.Context, in *productsvcpb.ProductDeleteRequest) (*productsvcpb.ProductDeleteResponse, error) {
	del := &entities.ProductDelete{ID: in.GetId(), Etag: optionalString(in.GetOptions().GetEtag())}
	if err := h.svc.Delete(ctx, del); err != nil {
		return nil, err
	}
	return &productsvcpb.ProductDeleteResponse{}, nil
}

func (h *Handler) List(ctx context.Context, in *productsvcpb.ProductsListRequest) (*productsvcpb.ProductsListResponse, error) {
	listIn := &entities.ProductsList{IncludeTotalCount: in.GetOptions().GetIncludeTotalCount()}
	if sort := in.GetSort(); sort != nil {
		listIn.Sort = entities.ProductsListSort{
			Field:     entities.ProductsListSortField(sort.GetField()),
			Direction: entities.SortDirection(sort.GetDirection()),
		}
	}
	if pg := in.GetPagination(); pg != nil {
		listIn.Pagination = entities.ListPagination{Limit: pg.GetLimit(), Cursor: pg.GetCursor()}
	}
	if f := in.GetFilter(); f != nil {
		listIn.Categories = coreslices.To(f.GetCategories(), func(c productpb.ProductCategory) entities.ProductCategory {
			return entities.ProductCategory(c)
		})
		listIn.Published = f.Published
		listIn.SearchQuery = f.SearchQuery
		if p := f.GetCreatedAt(); p != nil {
			listIn.CreatedAt = converter.Convert(p, &entities.PeriodFilter{}, withUnixTimeCodec)
		}
		listIn.FamilyIDs = f.GetFamilyIds()
		listIn.FamilyHeadsOnly = f.GetFamilyHeadsOnly()
	}

	result, err := h.svc.List(ctx, listIn)
	if err != nil {
		return nil, err
	}

	readMask := in.GetOptions().GetReadMask()
	out := &productsvcpb.ProductsListResponse{
		Items: coreslices.To(result.Items, func(p *entities.Product) *productpb.Product {
			item := toProto(p)
			applyReadMask(readMask, item)
			return item
		}),
	}
	if listIn.IncludeTotalCount {
		out.Total = &result.Total
	}
	if result.NextCursor != "" {
		out.NextCursor = &result.NextCursor
	}
	return out, nil
}
