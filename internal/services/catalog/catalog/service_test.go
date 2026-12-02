package catalog

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
)

type fakeProducts struct{ rows []*entities.Product }

func (f *fakeProducts) Get(_ context.Context, id string) (*entities.Product, error) {
	for _, p := range f.rows {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, errs.ErrProductNotFound
}

func (f *fakeProducts) List(_ context.Context, in *entities.ProductsList) (*entities.List[entities.Product], error) {
	var out []*entities.Product
	for _, p := range f.rows {
		if in.Published != nil && p.Published != *in.Published {
			continue
		}
		if in.FamilyHeadsOnly && !p.FamilyHead {
			continue
		}
		if len(in.FamilyIDs) > 0 && (!p.InFamily() || !slices.Contains(in.FamilyIDs, *p.FamilyID)) {
			continue
		}
		out = append(out, p) // rows are already in sort order
	}
	return &entities.List[entities.Product]{Items: out, Total: int64(len(out))}, nil
}

type fakePrices struct{ calls [][]string }

func (f *fakePrices) Resolve(_ context.Context, ids []string, _ time.Time) (map[string]*entities.PriceQuote, error) {
	f.calls = append(f.calls, ids)
	out := map[string]*entities.PriceQuote{}
	for i, id := range ids {
		out[id] = &entities.PriceQuote{ProductID: id, PriceAmount: int64(1000 * (i + 1))}
	}
	return out, nil
}

func TestListGroupsFamilies(t *testing.T) {
	fam := "fam-1"
	product := func(id string, head, published bool, family *string) *entities.Product {
		return &entities.Product{ID: id, FamilyHead: head, Published: published, FamilyID: family}
	}
	products := &fakeProducts{rows: []*entities.Product{
		product("solo", true, true, nil),
		product("v10", true, true, &fam),
		product("v20", false, true, &fam),
		product("v30-draft", false, false, &fam),
	}}
	prices := &fakePrices{}
	s := New(products, prices)

	page, err := s.List(context.Background(), &entities.CatalogList{IncludeTotalCount: true})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || len(page.Items) != 2 {
		t.Fatalf("families must count once: total=%d items=%d", page.Total, len(page.Items))
	}
	if len(page.Items[0].Variants) != 0 {
		t.Fatalf("standalone product got variants: %d", len(page.Items[0].Variants))
	}

	family := page.Items[1]
	var ids []string
	for _, v := range family.Variants {
		if v.Quote == nil || v.Quote.ProductID != v.Product.ID {
			t.Fatalf("variant %s has wrong quote: %+v", v.Product.ID, v.Quote)
		}
		ids = append(ids, v.Product.ID)
	}
	if !slices.Equal(ids, []string{"v10", "v20"}) {
		t.Fatalf("published variants in order expected, got %v", ids)
	}
	if len(prices.calls) != 1 {
		t.Fatalf("prices must resolve in one call, got %d", len(prices.calls))
	}
	if got := prices.calls[0]; len(got) != 3 {
		t.Fatalf("each product priced once, got %v", got)
	}
}
