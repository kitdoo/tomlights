package product

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
)

// memStorage is an in-memory products.Storage covering what the service uses.
type memStorage struct {
	rows map[string]*entities.Product
}

func newMem() *memStorage { return &memStorage{rows: map[string]*entities.Product{}} }

func clone(p *entities.Product) *entities.Product {
	c := *p
	c.VariantAxes = slices.Clone(p.VariantAxes)
	c.Details = slices.Clone(p.Details)
	return &c
}

// Insert enforces the SKU unique index: active rows only.
func (m *memStorage) Insert(_ context.Context, p *entities.Product) error {
	for _, o := range m.rows {
		if o.DeletedAt == nil && p.SKU != nil && o.SKU != nil && *o.SKU == *p.SKU {
			return errs.ErrProductSKUConflict
		}
	}
	m.rows[p.ID] = clone(p)
	return nil
}

func (m *memStorage) Get(_ context.Context, id string) (*entities.Product, error) {
	p, ok := m.rows[id]
	if !ok || p.DeletedAt != nil {
		return nil, errs.ErrProductNotFound
	}
	return clone(p), nil
}

func (m *memStorage) GetBatch(_ context.Context, ids []string) ([]*entities.Product, error) {
	var out []*entities.Product
	for _, id := range ids {
		if p, ok := m.rows[id]; ok && p.DeletedAt == nil {
			out = append(out, clone(p))
		}
	}
	return out, nil
}

func (m *memStorage) GetIncludingDeleted(_ context.Context, id string) (*entities.Product, error) {
	p, ok := m.rows[id]
	if !ok {
		return nil, errs.ErrProductNotFound
	}
	return clone(p), nil
}

func (m *memStorage) List(_ context.Context, in *entities.ProductsList) (*entities.List[entities.Product], error) {
	var out []*entities.Product
	for _, p := range m.rows {
		if p.DeletedAt != nil {
			continue
		}
		if len(in.FamilyIDs) > 0 && (p.FamilyID == nil || !slices.Contains(in.FamilyIDs, *p.FamilyID)) {
			continue
		}
		if in.Published != nil && p.Published != *in.Published {
			continue
		}
		if in.FamilyHeadsOnly && !p.FamilyHead {
			continue
		}
		out = append(out, clone(p))
	}
	slices.SortFunc(out, func(a, b *entities.Product) int {
		return cmp.Or(cmp.Compare(a.SortPosition, b.SortPosition), cmp.Compare(a.ID, b.ID))
	})
	return &entities.List[entities.Product]{Items: out, Total: int64(len(out))}, nil
}

func (m *memStorage) Update(_ context.Context, p *entities.Product, oldEtag string) error {
	cur, ok := m.rows[p.ID]
	if !ok || cur.DeletedAt != nil {
		return errs.ErrProductNotFound
	}
	if oldEtag != "" && cur.Etag != oldEtag {
		return errs.ErrStaleEntity
	}
	m.rows[p.ID] = clone(p)
	return nil
}

func (m *memStorage) SoftDelete(_ context.Context, in *entities.ProductSoftDelete) error {
	p, ok := m.rows[in.ID]
	if !ok {
		return errs.ErrProductNotFound
	}
	at := in.NewUpdatedAt
	p.DeletedAt = &at
	p.Etag = in.NewEtag
	if in.NewSKU != nil {
		p.SKU = in.NewSKU
	}
	return nil
}

func (m *memStorage) SetFamilyHead(_ context.Context, familyID, headID string) error {
	for _, p := range m.rows {
		if p.DeletedAt == nil && p.FamilyID != nil && *p.FamilyID == familyID {
			p.FamilyHead = p.ID == headID
		}
	}
	return nil
}

func (m *memStorage) SKUExists(_ context.Context, code string) (bool, error) {
	for _, r := range m.rows {
		if r.DeletedAt == nil && r.SKU != nil && *r.SKU == code {
			return true, nil
		}
	}
	return false, nil
}

func (m *memStorage) SlugExists(_ context.Context, slug, excludeID string) (bool, error) {
	for _, p := range m.rows {
		if p.DeletedAt == nil && p.Slug == slug && p.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

const family = "11111111-1111-1111-1111-111111111111"

func ptr[T any](v T) *T { return &v }

func create(t *testing.T, s *Service, name, power string, sortPos int32, published bool) *entities.Product {
	t.Helper()
	p, err := s.Create(context.Background(), &entities.ProductCreate{
		Name:         name,
		Category:     entities.ProductCategoryLights,
		System:       entities.ProductSystemMag48,
		Type:         entities.ProductTypeLightSpot,
		Details:      []entities.ProductDetail{{Label: "Snaga", Value: power}, {Label: "Boja", Value: "crna"}},
		Published:    published,
		SortPosition: sortPos,
		FamilyID:     ptr(family),
		VariantAxes:  []string{"Snaga", " Snaga ", ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func heads(m *memStorage) []string {
	var out []string
	for _, p := range m.rows {
		if p.FamilyHead && p.DeletedAt == nil {
			out = append(out, p.Details[0].Value)
		}
	}
	slices.Sort(out)
	return out
}

func TestFamilyHeadFollowsPublishedSortAndDelete(t *testing.T) {
	m := newMem()
	s := New(m)
	ctx := context.Background()

	a := create(t, s, "Spot S", "10 W", 2, true)
	if !slices.Equal(a.VariantAxes, []string{"Snaga"}) {
		t.Fatalf("axes not cleaned: %q", a.VariantAxes)
	}
	if a.Slug != "spot-s-10-w" {
		t.Fatalf("variant slug = %q", a.Slug)
	}
	b := create(t, s, "Spot S", "20 W", 1, false)
	if got := heads(m); !slices.Equal(got, []string{"10 W"}) {
		t.Fatalf("unpublished member must not be head: %v", got)
	}

	// Publishing the lower sort position moves the head.
	if _, err := s.Update(ctx, &entities.ProductUpdate{ID: b.ID, Published: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if got := heads(m); !slices.Equal(got, []string{"20 W"}) {
		t.Fatalf("head after publish: %v", got)
	}

	// Deleting the head hands it to the remaining member.
	if err := s.Delete(ctx, &entities.ProductDelete{ID: b.ID}); err != nil {
		t.Fatal(err)
	}
	if got := heads(m); !slices.Equal(got, []string{"10 W"}) {
		t.Fatalf("head after delete: %v", got)
	}
}

func TestFamilyCategoryAndAxesPropagate(t *testing.T) {
	m := newMem()
	s := New(m)
	ctx := context.Background()

	a := create(t, s, "Spot S", "10 W", 0, true)
	b := create(t, s, "Spot S", "20 W", 1, true)

	if _, err := s.Update(ctx, &entities.ProductUpdate{
		ID:          a.ID,
		Category:    ptr(entities.ProductCategoryMore),
		VariantAxes: []string{"Snaga", "Ugao"},
	}); err != nil {
		t.Fatal(err)
	}
	got := m.rows[b.ID]
	if got.Category != entities.ProductCategoryMore || !slices.Equal(got.VariantAxes, []string{"Snaga", "Ugao"}) {
		t.Fatalf("sibling not synced: category=%v axes=%v", got.Category, got.VariantAxes)
	}
	if got.Etag == b.Etag {
		t.Fatal("sibling etag not rolled")
	}

	// A new member adopts the family's category and axes.
	c := create(t, s, "Spot S", "30 W", 2, true)
	if c.Category != entities.ProductCategoryMore || !slices.Equal(c.VariantAxes, []string{"Snaga", "Ugao"}) {
		t.Fatalf("new member did not adopt family: category=%v axes=%v", c.Category, c.VariantAxes)
	}
}

func TestFamilyFeaturedPropagates(t *testing.T) {
	m := newMem()
	s := New(m)
	ctx := context.Background()

	a := create(t, s, "Spot S", "10 W", 0, true)
	b := create(t, s, "Spot S", "20 W", 1, true)

	// Featured on one member marks the whole family.
	if _, err := s.Update(ctx, &entities.ProductUpdate{ID: b.ID, Featured: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if !m.rows[a.ID].Featured {
		t.Fatal("sibling not featured")
	}
	// A new member adopts it.
	if c := create(t, s, "Spot S", "30 W", 2, true); !c.Featured {
		t.Fatal("new member not featured")
	}
	// And unmarking clears it everywhere.
	if _, err := s.Update(ctx, &entities.ProductUpdate{ID: a.ID, Featured: ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if m.rows[b.ID].Featured {
		t.Fatal("sibling still featured")
	}
}

func TestLeavingFamilyMakesStandaloneHead(t *testing.T) {
	m := newMem()
	s := New(m)
	ctx := context.Background()

	a := create(t, s, "Spot S", "10 W", 0, true)
	b := create(t, s, "Spot S", "20 W", 1, true)

	p, err := s.Update(ctx, &entities.ProductUpdate{ID: b.ID, FamilyID: ptr("")})
	if err != nil {
		t.Fatal(err)
	}
	if p.FamilyID != nil || len(p.VariantAxes) != 0 || !p.FamilyHead {
		t.Fatalf("detached product: family=%v axes=%v head=%v", p.FamilyID, p.VariantAxes, p.FamilyHead)
	}
	if !m.rows[a.ID].FamilyHead {
		t.Fatal("remaining member lost head")
	}
	if p.DisplayName() != "Spot S" {
		t.Fatalf("standalone display name = %q", p.DisplayName())
	}
}

func TestDisplayName(t *testing.T) {
	p := &entities.Product{
		Name:        "Spot S",
		FamilyID:    ptr(family),
		VariantAxes: []string{"Snaga", "Ugao", "Dužina"},
		Details:     []entities.ProductDetail{{Label: "Ugao", Value: "24°"}, {Label: "Snaga", Value: "20 W"}},
		CreatedAt:   time.Now(),
	}
	if got := p.DisplayName(); got != "Spot S · 20 W · 24°" {
		t.Fatalf("DisplayName = %q", got)
	}
}

func TestCreateGeneratesSKU(t *testing.T) {
	m := newMem()
	s := New(m)
	ctx := context.Background()

	a := create(t, s, "Spot S", "20 W", 0, true)
	if a.SKU == nil || *a.SKU != "TL_MAG48_LIGHT_SPOT_20W" {
		t.Fatalf("sku = %v", a.SKU)
	}

	// A variant adopts the family's system, type and model, whatever it sends.
	v, err := s.Create(ctx, &entities.ProductCreate{
		Name: "Spot S", Category: entities.ProductCategoryLights,
		System: entities.ProductSystemMag220, Type: entities.ProductTypeTrack, Model: "x",
		Details:  []entities.ProductDetail{{Label: "Snaga", Value: "30 W"}, {Label: "Boja", Value: "bela"}},
		FamilyID: ptr(family),
	})
	if err != nil {
		t.Fatal(err)
	}
	if *v.SKU != "TL_MAG48_LIGHT_SPOT_30W" || v.System != entities.ProductSystemMag48 || v.Model != "" {
		t.Fatalf("variant sku = %q system=%v model=%q", *v.SKU, v.System, v.Model)
	}

	// A model code is upper-cased into the SKU.
	f, err := s.Create(ctx, &entities.ProductCreate{
		Name: "Sklopiva grid", Category: entities.ProductCategoryLights,
		System: entities.ProductSystemMag48, Type: entities.ProductTypeLightGrid, Model: " fold ",
		Details: []entities.ProductDetail{{Label: "Snaga", Value: "12 W"}, {Label: "Boja", Value: "crna, bela"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if *f.SKU != "TL_MAG48_LIGHT_GRID_FOLD_12W" {
		t.Fatalf("model sku = %q", *f.SKU)
	}
}

func TestColorIsNotAVariantAxis(t *testing.T) {
	m := newMem()
	s := New(m)
	ctx := context.Background()

	a := create(t, s, "Spot S", "10 W", 0, true)
	_, err := s.Update(ctx, &entities.ProductUpdate{ID: a.ID, VariantAxes: []string{"Snaga", " boja "}})
	if !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("update with color axis: err = %v, want ErrInvalidArgument", err)
	}
	_, err = s.Create(ctx, &entities.ProductCreate{
		Name: "Spot S", Category: entities.ProductCategoryLights,
		System: entities.ProductSystemMag48, Type: entities.ProductTypeLightSpot,
		Details:     []entities.ProductDetail{{Label: "Snaga", Value: "10 W"}},
		VariantAxes: []string{"Boja"},
	})
	if !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("create with color axis: err = %v, want ErrInvalidArgument", err)
	}
}

func TestCreateSKUCollisionSuffixAndDeleteStamp(t *testing.T) {
	m := newMem()
	s := New(m)
	ctx := context.Background()
	in := func() *entities.ProductCreate {
		return &entities.ProductCreate{
			Name: "Napajanje", Category: entities.ProductCategoryOther,
			System: entities.ProductSystemMag48, Type: entities.ProductTypePower,
		}
	}

	var skus []string
	var first *entities.Product
	for i := 0; i < 3; i++ {
		p, err := s.Create(ctx, in())
		if err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = p
		}
		skus = append(skus, *p.SKU)
	}
	if want := []string{"TL_MAG48_POWER", "TL_MAG48_POWER_2", "TL_MAG48_POWER_3"}; !slices.Equal(skus, want) {
		t.Fatalf("skus = %v, want %v", skus, want)
	}

	// Deleting stamps the SKU with the deletion time and frees the base.
	if err := s.Delete(ctx, &entities.ProductDelete{ID: first.ID}); err != nil {
		t.Fatal(err)
	}
	deleted := m.rows[first.ID]
	stamp := deleted.DeletedAt.UTC().Format("20060102150405")
	if *deleted.SKU != "TL_MAG48_POWER_"+stamp {
		t.Fatalf("deleted sku = %q", *deleted.SKU)
	}
	p, err := s.Create(ctx, in())
	if err != nil {
		t.Fatal(err)
	}
	if *p.SKU != "TL_MAG48_POWER" {
		t.Fatalf("freed sku not reused: %q", *p.SKU)
	}
}

func TestCreateRequiresSystemAndType(t *testing.T) {
	s := New(newMem())
	for name, in := range map[string]*entities.ProductCreate{
		"no system": {Name: "X", Category: entities.ProductCategoryLights, Type: entities.ProductTypeLightSpot},
		"no type":   {Name: "X", Category: entities.ProductCategoryLights, System: entities.ProductSystemNone},
		"bad model": {Name: "X", Category: entities.ProductCategoryLights, System: entities.ProductSystemNone, Type: entities.ProductTypeLightDown, Model: "AB-1234"},
	} {
		_, err := s.Create(context.Background(), in)
		if !errors.Is(err, errs.ErrInvalidArgument) || !strings.Contains(err.Error(), strings.Fields(name)[1]) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestGetBatchKeepsRequestOrder(t *testing.T) {
	m := newMem()
	s := New(m)
	a := create(t, s, "Spot A", "10 W", 1, true)
	b := create(t, s, "Spot B", "20 W", 2, true)
	gone := create(t, s, "Spot C", "30 W", 3, true)
	if err := s.Delete(context.Background(), &entities.ProductDelete{ID: gone.ID}); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetBatch(context.Background(), []string{b.ID, "missing", a.ID, gone.ID, b.ID})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, p := range got {
		ids = append(ids, p.ID)
	}
	if want := []string{b.ID, a.ID}; !slices.Equal(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
}
