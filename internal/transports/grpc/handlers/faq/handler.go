// Package faq is the gRPC handler of faq.v1.FaqService.
package faq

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
	faqsvc "github.com/kitdoo/tomlights/internal/services/faq"
	faqsvcpb "github.com/kitdoo/tomlights/proto/gen/go/services/grpc/faq/v1"
	faqpb "github.com/kitdoo/tomlights/proto/gen/go/types/faq"
)

var withUnixTimeCodec = converter.WithCodecs(unixtime.New())

// Handler implements faqsvcpb.FaqServiceServer.
type Handler struct {
	faqsvcpb.UnimplementedFaqServiceServer
	svc faqsvc.Service
}

// New builds a Handler.
func New(svc faqsvc.Service) *Handler { return &Handler{svc: svc} }

// Register attaches the handler to gs.
func (h *Handler) Register(gs *grpc.Server, _ <-chan struct{}) {
	faqsvcpb.RegisterFaqServiceServer(gs, h)
}

func applyReadMask(mask *fieldmaskpb.FieldMask, msg *faqpb.Faq) {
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

func toProto(f *entities.Faq) *faqpb.Faq {
	return converter.Convert(f, &faqpb.Faq{}, withUnixTimeCodec)
}

func (h *Handler) Create(ctx context.Context, in *faqsvcpb.FaqCreateRequest) (*faqsvcpb.FaqCreateResponse, error) {
	f, err := h.svc.Create(ctx, converter.Convert(in, &entities.FaqCreate{}, withUnixTimeCodec))
	if err != nil {
		return nil, err
	}
	out := toProto(f)
	applyReadMask(in.GetOptions().GetReadMask(), out)
	return &faqsvcpb.FaqCreateResponse{Faq: out}, nil
}

func (h *Handler) Get(ctx context.Context, in *faqsvcpb.FaqGetRequest) (*faqsvcpb.FaqGetResponse, error) {
	f, err := h.svc.Get(ctx, in.GetId())
	if err != nil {
		return nil, err
	}
	out := toProto(f)
	applyReadMask(in.GetOptions().GetReadMask(), out)
	return &faqsvcpb.FaqGetResponse{Faq: out}, nil
}

func (h *Handler) Update(ctx context.Context, in *faqsvcpb.FaqUpdateRequest) (*faqsvcpb.FaqUpdateResponse, error) {
	update := &entities.FaqUpdate{Etag: optionalString(in.GetOptions().GetEtag())}
	if pbMask := in.GetOptions().GetUpdateMask(); pbMask != nil {
		fm := fieldmask.FromProtoFieldMask(pbMask).Union(fieldmask.FromPaths("id"))
		if err := fm.ApplyUpdateMask(in); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	}
	converter.Convert(in, update, withUnixTimeCodec, converter.WithIgnoreNilValues())

	f, err := h.svc.Update(ctx, update)
	if err != nil {
		return nil, err
	}
	return &faqsvcpb.FaqUpdateResponse{Faq: toProto(f)}, nil
}

func (h *Handler) Delete(ctx context.Context, in *faqsvcpb.FaqDeleteRequest) (*faqsvcpb.FaqDeleteResponse, error) {
	del := &entities.FaqDelete{ID: in.GetId(), Etag: optionalString(in.GetOptions().GetEtag())}
	if err := h.svc.Delete(ctx, del); err != nil {
		return nil, err
	}
	return &faqsvcpb.FaqDeleteResponse{}, nil
}

func (h *Handler) List(ctx context.Context, in *faqsvcpb.FaqsListRequest) (*faqsvcpb.FaqsListResponse, error) {
	listIn := &entities.FaqsList{IncludeTotalCount: in.GetOptions().GetIncludeTotalCount()}
	if sort := in.GetSort(); sort != nil {
		listIn.Sort = entities.FaqsListSort{
			Field:     entities.FaqsListSortField(sort.GetField()),
			Direction: entities.SortDirection(sort.GetDirection()),
		}
	}
	if pg := in.GetPagination(); pg != nil {
		listIn.Pagination = entities.ListPagination{Limit: pg.GetLimit(), Cursor: pg.GetCursor()}
	}
	if f := in.GetFilter(); f != nil {
		listIn.SearchQuery = f.SearchQuery
	}

	page, err := h.svc.List(ctx, listIn)
	if err != nil {
		return nil, err
	}
	readMask := in.GetOptions().GetReadMask()
	out := &faqsvcpb.FaqsListResponse{
		Items: coreslices.To(page.Items, func(f *entities.Faq) *faqpb.Faq {
			item := toProto(f)
			applyReadMask(readMask, item)
			return item
		}),
	}
	if listIn.IncludeTotalCount {
		out.Total = &page.Total
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return out, nil
}
