package price

import (
	"context"
	"time"

	"github.com/altessa-s/go-atlas/domain/converter"
	"github.com/altessa-s/go-atlas/domain/converter/codec/unixtime"
	"github.com/altessa-s/go-atlas/domain/proto/fieldmask"

	"github.com/kitdoo/tomlights/internal/entities"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	coreslices "github.com/altessa-s/go-atlas/core/collections/slices"
	pricesvc "github.com/kitdoo/tomlights/internal/services/price"
	pricesvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/price/v1"
	pricepb "github.com/kitdoo/tomlights/proto/gen/go/types/price"
)

var withUnixTimeCodec = converter.WithCodecs(unixtime.New())

// Handler implements pricesvcpb.PricesServiceServer.
type Handler struct {
	pricesvcpb.UnimplementedPricesServiceServer
	svc pricesvc.Service
}

// New builds a Handler.
func New(svc pricesvc.Service) *Handler { return &Handler{svc: svc} }

// Register attaches the handler to gs.
func (h *Handler) Register(gs *grpc.Server, _ <-chan struct{}) {
	pricesvcpb.RegisterPricesServiceServer(gs, h)
}

func applyReadMask(mask *fieldmaskpb.FieldMask, msg *pricepb.PriceRecord) {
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

func (h *Handler) Create(ctx context.Context, in *pricesvcpb.PriceRecordCreateRequest) (*pricesvcpb.PriceRecordCreateResponse, error) {
	r, err := h.svc.Create(ctx, converter.Convert(in, &entities.PriceRecordCreate{}, withUnixTimeCodec))
	if err != nil {
		return nil, err
	}
	out := converter.Convert(r, &pricepb.PriceRecord{}, withUnixTimeCodec)
	applyReadMask(in.GetOptions().GetReadMask(), out)
	return &pricesvcpb.PriceRecordCreateResponse{PriceRecord: out}, nil
}

func (h *Handler) Delete(ctx context.Context, in *pricesvcpb.PriceRecordDeleteRequest) (*pricesvcpb.PriceRecordDeleteResponse, error) {
	del := &entities.PriceRecordDelete{ID: in.GetId(), Etag: optionalString(in.GetOptions().GetEtag())}
	if err := h.svc.Delete(ctx, del); err != nil {
		return nil, err
	}
	return &pricesvcpb.PriceRecordDeleteResponse{}, nil
}

// GetBatch prices productIds now; products without a price are left out.
func (h *Handler) GetBatch(ctx context.Context, in *pricesvcpb.PricesGetBatchRequest) (*pricesvcpb.PricesGetBatchResponse, error) {
	quotes, err := h.svc.Resolve(ctx, in.GetProductIds(), time.Now().UTC())
	if err != nil {
		return nil, err
	}
	out := &pricesvcpb.PricesGetBatchResponse{Items: make([]*pricepb.PriceQuote, 0, len(quotes))}
	for _, id := range in.GetProductIds() {
		if q, ok := quotes[id]; ok {
			out.Items = append(out.Items, converter.Convert(q, &pricepb.PriceQuote{}, withUnixTimeCodec))
		}
	}
	return out, nil
}

func (h *Handler) List(ctx context.Context, in *pricesvcpb.PriceRecordsListRequest) (*pricesvcpb.PriceRecordsListResponse, error) {
	listIn := &entities.PriceRecordsList{
		ProductID:         in.GetProductId(),
		IncludeTotalCount: in.GetOptions().GetIncludeTotalCount(),
	}
	if sort := in.GetSort(); sort != nil {
		listIn.Sort = entities.PriceRecordsListSort{
			Field:     entities.PriceRecordsListSortField(sort.GetField()),
			Direction: entities.SortDirection(sort.GetDirection()),
		}
	}
	if pg := in.GetPagination(); pg != nil {
		listIn.Pagination = entities.ListPagination{Limit: pg.GetLimit(), Cursor: pg.GetCursor()}
	}
	if f := in.GetFilter(); f != nil {
		listIn.Kinds = coreslices.To(f.GetKinds(), func(k pricepb.PriceKind) entities.PriceKind { return entities.PriceKind(k) })
		if p := f.GetStartsAt(); p != nil {
			listIn.StartsAt = converter.Convert(p, &entities.PeriodFilter{}, withUnixTimeCodec)
		}
	}

	result, err := h.svc.List(ctx, listIn)
	if err != nil {
		return nil, err
	}

	readMask := in.GetOptions().GetReadMask()
	out := &pricesvcpb.PriceRecordsListResponse{
		Items: coreslices.To(result.Items, func(r *entities.PriceRecord) *pricepb.PriceRecord {
			item := converter.Convert(r, &pricepb.PriceRecord{}, withUnixTimeCodec)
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
