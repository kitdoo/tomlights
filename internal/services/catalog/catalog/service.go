// Package catalog implements the catalog.Service interface. It owns no
// storage; it composes the products and prices services.
package catalog

import (
	"context"
	"log/slog"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/services/svclog"

	coreslices "github.com/altessa-s/go-atlas/core/collections/slices"
	slogx "github.com/altessa-s/go-atlas/observability/slog"
	catalogsvc "github.com/kitdoo/tomlights/internal/services/catalog"
)

var _ catalogsvc.Service = (*Service)(nil)

// Service is the catalog.Service implementation.
type Service struct {
	products catalogsvc.ProductsLister
	prices   catalogsvc.PriceResolver
	logger   *slog.Logger
}

// New builds a Service.
func New(products catalogsvc.ProductsLister, prices catalogsvc.PriceResolver) *Service {
	return &Service{
		products: products,
		prices:   prices,
		logger:   slog.Default().With(slogx.Module("service:catalog")),
	}
}

func (s *Service) Get(ctx context.Context, id string) (_ *entities.CatalogItem, err error) {
	defer svclog.OnError(ctx, s.logger, "get catalog item", &err, slog.String("id", id))
	p, err := s.products.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !p.Published {
		return nil, errs.ErrProductNotFound
	}
	items, err := s.withQuotes(ctx, []*entities.Product{p})
	if err != nil {
		return nil, err
	}
	return items[0], nil
}

// maxFamilyMembers bounds the variants read for one catalog page.
const maxFamilyMembers = 200

func (s *Service) List(ctx context.Context, in *entities.CatalogList) (_ *entities.List[entities.CatalogItem], err error) {
	defer svclog.OnError(ctx, s.logger, "list catalog", &err)
	published := true
	// One row per family: pagination and the total count families once.
	page, err := s.products.List(ctx, &entities.ProductsList{
		Categories:        in.Categories,
		Published:         &published,
		FamilyHeadsOnly:   true,
		Sort:              entities.ProductsListSort{Field: entities.ProductsListSortFieldSortPosition},
		Pagination:        in.Pagination,
		IncludeTotalCount: in.IncludeTotalCount,
	})
	if err != nil {
		return nil, err
	}
	items, err := s.withQuotes(ctx, page.Items)
	if err != nil {
		return nil, err
	}
	return &entities.List[entities.CatalogItem]{Items: items, Total: page.Total, NextCursor: page.NextCursor}, nil
}

// withQuotes prices products and attaches each family's published members as
// Variants, all in one price lookup.
func (s *Service) withQuotes(ctx context.Context, products []*entities.Product) ([]*entities.CatalogItem, error) {
	members, err := s.familyMembers(ctx, products)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{}, len(products))
	var priced []string
	addPriced := func(p *entities.Product) {
		if _, dup := seen[p.ID]; !dup && !p.PriceOnRequest {
			seen[p.ID] = struct{}{}
			priced = append(priced, p.ID)
		}
	}
	for _, p := range products {
		addPriced(p)
	}
	for _, list := range members {
		for _, p := range list {
			addPriced(p)
		}
	}
	quotes, err := s.prices.Resolve(ctx, priced, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	toItem := func(p *entities.Product) *entities.CatalogItem {
		item := &entities.CatalogItem{Product: p}
		if !p.PriceOnRequest {
			item.Quote = quotes[p.ID]
		}
		return item
	}
	return coreslices.To(products, func(p *entities.Product) *entities.CatalogItem {
		item := toItem(p)
		if p.InFamily() {
			item.Variants = coreslices.To(members[*p.FamilyID], toItem)
		}
		return item
	}), nil
}

// familyMembers returns the published members of the families in products,
// by family id, in sort order.
func (s *Service) familyMembers(ctx context.Context, products []*entities.Product) (map[string][]*entities.Product, error) {
	out := make(map[string][]*entities.Product)
	var ids []string
	for _, p := range products {
		if p.InFamily() {
			if _, dup := out[*p.FamilyID]; !dup {
				out[*p.FamilyID] = nil
				ids = append(ids, *p.FamilyID)
			}
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	published := true
	page, err := s.products.List(ctx, &entities.ProductsList{
		FamilyIDs:  ids,
		Published:  &published,
		Sort:       entities.ProductsListSort{Field: entities.ProductsListSortFieldSortPosition},
		Pagination: entities.ListPagination{Limit: maxFamilyMembers},
	})
	if err != nil {
		return nil, err
	}
	for _, m := range page.Items {
		out[*m.FamilyID] = append(out[*m.FamilyID], m)
	}
	return out, nil
}
