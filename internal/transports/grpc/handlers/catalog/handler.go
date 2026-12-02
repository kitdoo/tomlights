package catalog

import (
	"context"

	"github.com/altessa-s/go-atlas/domain/converter"
	"github.com/altessa-s/go-atlas/domain/converter/codec/unixtime"

	"github.com/kitdoo/tomlights/internal/entities"

	"google.golang.org/grpc"

	coreslices "github.com/altessa-s/go-atlas/core/collections/slices"
	catalogsvc "github.com/kitdoo/tomlights/internal/services/catalog"
	catalogsvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/catalog/v1"
	productpb "github.com/kitdoo/tomlights/proto/gen/go/types/product"
)

var withUnixTimeCodec = converter.WithCodecs(unixtime.New())

// Handler implements catalogsvcpb.CatalogServiceServer.
type Handler struct {
	catalogsvcpb.UnimplementedCatalogServiceServer
	svc catalogsvc.Service
}

// New builds a Handler.
func New(svc catalogsvc.Service) *Handler { return &Handler{svc: svc} }

// Register attaches the handler to gs.
func (h *Handler) Register(gs *grpc.Server, _ <-chan struct{}) {
	catalogsvcpb.RegisterCatalogServiceServer(gs, h)
}

// toProto flattens the quote's fields (name-aligned with CatalogItem) next
// to the product.
func toProto(item *entities.CatalogItem) *catalogsvcpb.CatalogItem {
	out := &catalogsvcpb.CatalogItem{Product: converter.Convert(item.Product, &productpb.Product{}, withUnixTimeCodec)}
	if item.Quote != nil {
		converter.Convert(item.Quote, out, withUnixTimeCodec)
	}
	out.Variants = coreslices.To(item.Variants, toProto)
	return out
}

func (h *Handler) Get(ctx context.Context, in *catalogsvcpb.CatalogItemGetRequest) (*catalogsvcpb.CatalogItemGetResponse, error) {
	item, err := h.svc.Get(ctx, in.GetId())
	if err != nil {
		return nil, err
	}
	return &catalogsvcpb.CatalogItemGetResponse{Item: toProto(item)}, nil
}

func (h *Handler) List(ctx context.Context, in *catalogsvcpb.CatalogItemsListRequest) (*catalogsvcpb.CatalogItemsListResponse, error) {
	listIn := &entities.CatalogList{IncludeTotalCount: in.GetOptions().GetIncludeTotalCount()}
	if pg := in.GetPagination(); pg != nil {
		listIn.Pagination = entities.ListPagination{Limit: pg.GetLimit(), Cursor: pg.GetCursor()}
	}
	if f := in.GetFilter(); f != nil {
		listIn.Categories = coreslices.To(f.GetCategories(), func(c productpb.ProductCategory) entities.ProductCategory {
			return entities.ProductCategory(c)
		})
	}

	result, err := h.svc.List(ctx, listIn)
	if err != nil {
		return nil, err
	}
	out := &catalogsvcpb.CatalogItemsListResponse{Items: coreslices.To(result.Items, toProto)}
	if listIn.IncludeTotalCount {
		out.Total = &result.Total
	}
	if result.NextCursor != "" {
		out.NextCursor = &result.NextCursor
	}
	return out, nil
}
