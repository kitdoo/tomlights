// Package product implements the product.Service interface.
package product

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/altessa-s/go-atlas/domain/normalizer"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/pkg/sku"
	"github.com/kitdoo/tomlights/internal/pkg/slug"
	"github.com/kitdoo/tomlights/internal/services/svclog"
	"github.com/kitdoo/tomlights/internal/storages/products"

	coreerrs "github.com/altessa-s/go-atlas/core/errors"
	slogx "github.com/altessa-s/go-atlas/observability/slog"
	productsvc "github.com/kitdoo/tomlights/internal/services/product"
)

// maxSlugAttempts bounds the "-2", "-3", ... suffixes tried for a derived slug.
const maxSlugAttempts = 50

// maxSKUAttempts bounds the "_2", "_3", ... suffixes tried for a SKU.
const maxSKUAttempts = 50

// modelCode is a valid model code (after upper-casing).
var modelCode = regexp.MustCompile(`^[A-Z0-9]{0,16}$`)

// maxFamilySize bounds one family's members read in a single page.
const maxFamilySize = 200

var _ productsvc.Service = (*Service)(nil)

// Service is the product.Service implementation.
type Service struct {
	storage products.Storage
	logger  *slog.Logger
}

// New builds a Service. Writes that touch a whole family (the product, its
// siblings' shared fields, the family head) are separate writes: MongoDB runs
// standalone, without transactions. The family is re-derived from its members
// on every write, so the next write to any member repairs a half-done one.
func New(storage products.Storage) *Service {
	return &Service{
		storage: storage,
		logger:  slog.Default().With(slogx.Module("service:product")),
	}
}

func (s *Service) Create(ctx context.Context, in *entities.ProductCreate) (_ *entities.Product, err error) {
	defer svclog.OnError(ctx, s.logger, "create product", &err, slog.String("name", in.Name))
	_ = normalizer.Normalize(in) //nolint:errcheck

	p := entities.ProductNew()
	in.Merge(p)
	p.VariantAxes = cleanAxes(p.VariantAxes)
	if err := validateAxes(p.VariantAxes); err != nil {
		return nil, err
	}

	// Joining an existing family adopts its category, variant axes, system,
	// type, model and featured flag, so the family stays consistent.
	if p.InFamily() {
		members, err := s.familyMembers(ctx, *p.FamilyID)
		if err != nil {
			return nil, err
		}
		if len(members) > 0 {
			m := members[0]
			p.Category = m.Category
			p.VariantAxes = slices.Clone(m.VariantAxes)
			p.System, p.Type, p.Model = m.System, m.Type, m.Model
			p.Featured = m.Featured
		}
	} else {
		p.VariantAxes = []string{}
	}
	p.FamilyHead = !p.InFamily()
	if err := validateIdentity(p); err != nil {
		return nil, err
	}

	if p.Slug == "" {
		// Variants get their values in the slug ("spot-s-20-w") instead of a
		// "-2" suffix.
		derived, err := s.uniqueSlug(ctx, slug.Make(p.DisplayName()), "")
		if err != nil {
			return nil, err
		}
		p.Slug = derived
	}

	code, err := s.uniqueSKU(ctx, p.SKUBase())
	if err != nil {
		return nil, err
	}
	p.SKU = &code
	if err := s.storage.Insert(ctx, p); err != nil {
		return nil, err
	}
	if p.InFamily() {
		head, err := s.syncFamily(ctx, *p.FamilyID, nil)
		if err != nil {
			return nil, err
		}
		p.FamilyHead = head == p.ID
	}
	return p, nil
}

func (s *Service) Get(ctx context.Context, id string) (_ *entities.Product, err error) {
	defer svclog.OnError(ctx, s.logger, "get product", &err, slog.String("id", id))
	return s.storage.Get(ctx, id)
}

func (s *Service) GetBatch(ctx context.Context, ids []string) (_ []*entities.Product, err error) {
	defer svclog.OnError(ctx, s.logger, "get products batch", &err, slog.Int("ids", len(ids)))
	found, err := s.storage.GetBatch(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*entities.Product, len(found))
	for _, p := range found {
		byID[p.ID] = p
	}
	out := make([]*entities.Product, 0, len(found))
	for _, id := range ids {
		if p, ok := byID[id]; ok {
			out = append(out, p)
			delete(byID, id) // a repeated id yields one item
		}
	}
	return out, nil
}

func (s *Service) GetIncludingDeleted(ctx context.Context, id string) (_ *entities.Product, err error) {
	defer svclog.OnError(ctx, s.logger, "get product including deleted", &err, slog.String("id", id))
	return s.storage.GetIncludingDeleted(ctx, id)
}

func (s *Service) Update(ctx context.Context, in *entities.ProductUpdate) (_ *entities.Product, err error) {
	defer svclog.OnError(ctx, s.logger, "update product", &err, slog.String("id", in.ID))
	_ = normalizer.Normalize(in) //nolint:errcheck

	p, err := s.storage.Get(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	if in.Etag != nil && *in.Etag != p.Etag {
		return nil, errs.ErrStaleEntity
	}
	oldEtag := p.Etag
	oldFamily := familyOf(p)
	oldCategory, oldAxes, oldFeatured := p.Category, slices.Clone(p.VariantAxes), p.Featured

	in.Merge(p)
	p.VariantAxes = cleanAxes(p.VariantAxes)
	if err := validateAxes(p.VariantAxes); err != nil {
		return nil, err
	}
	if !p.InFamily() {
		p.FamilyID = nil
		p.VariantAxes = []string{}
		p.FamilyHead = true
	}
	p.BeforeUpdate()
	if err := s.storage.Update(ctx, p, oldEtag); err != nil {
		return nil, err
	}

	newFamily := familyOf(p)
	if oldFamily != "" && oldFamily != newFamily {
		if _, err := s.syncFamily(ctx, oldFamily, nil); err != nil {
			return nil, err
		}
	}
	if newFamily != "" {
		// This product's category, axes and featured flag become the
		// family's when they changed or the product just joined.
		var source *entities.Product
		if newFamily != oldFamily || p.Category != oldCategory || !slices.Equal(p.VariantAxes, oldAxes) || p.Featured != oldFeatured {
			source = p
		}
		head, err := s.syncFamily(ctx, newFamily, source)
		if err != nil {
			return nil, err
		}
		p.FamilyHead = head == p.ID
	}
	return p, nil
}

func (s *Service) Delete(ctx context.Context, in *entities.ProductDelete) (err error) {
	defer svclog.OnError(ctx, s.logger, "delete product", &err, slog.String("id", in.ID))
	_ = normalizer.Normalize(in) //nolint:errcheck

	p, err := s.storage.Get(ctx, in.ID)
	if err != nil {
		return err
	}
	if in.Etag != nil && *in.Etag != p.Etag {
		return errs.ErrStaleEntity
	}
	oldEtag := p.Etag
	now := time.Now().UTC()
	p.DeletedAt = &now
	p.BeforeUpdate()
	// The SKU keeps the deletion time, so it frees up for a new product but
	// stays findable in history.
	var newSKU *string
	if p.SKU != nil && *p.SKU != "" {
		stamped := sku.Deleted(*p.SKU, now)
		newSKU = &stamped
	}
	if err := s.storage.SoftDelete(ctx, &entities.ProductSoftDelete{
		SoftDelete: entities.SoftDelete{
			ID: p.ID, Etag: oldEtag,
			NewUpdatedAt: *p.DeletedAt, NewEtag: p.Etag,
		},
		NewSKU: newSKU,
	}); err != nil {
		return err
	}
	if family := familyOf(p); family != "" {
		if _, err := s.syncFamily(ctx, family, nil); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) List(ctx context.Context, in *entities.ProductsList) (_ *entities.List[entities.Product], err error) {
	defer svclog.OnError(ctx, s.logger, "list products", &err)
	_ = normalizer.Normalize(in) //nolint:errcheck
	return s.storage.List(ctx, in)
}

// validateIdentity checks the fields the SKU is built from.
func validateIdentity(p *entities.Product) error {
	if p.System.Code() == "" {
		return fmt.Errorf("%w: system is required", errs.ErrInvalidArgument)
	}
	if p.Type.Code() == "" {
		return fmt.Errorf("%w: type is required", errs.ErrInvalidArgument)
	}
	if !modelCode.MatchString(p.Model) {
		return fmt.Errorf("%w: model: up to 16 letters A-Z and digits", errs.ErrInvalidArgument)
	}
	return nil
}

// uniqueSKU returns base, or base with the first "_2", "_3", ... suffix no
// active product uses. The unique index still guards the race between this
// check and the insert.
func (s *Service) uniqueSKU(ctx context.Context, base string) (string, error) {
	for n := 1; n <= maxSKUAttempts; n++ {
		code := sku.WithSuffix(base, n)
		taken, err := s.storage.SKUExists(ctx, code)
		if err != nil {
			return "", err
		}
		if !taken {
			return code, nil
		}
	}
	return "", errs.ErrProductSKUConflict
}

// uniqueSlug returns base, or base with the first free "-N" suffix. The
// unique index still guards the race between this check and the insert.
func (s *Service) uniqueSlug(ctx context.Context, base, excludeID string) (string, error) {
	if base == "" {
		return "", fmt.Errorf("%w: name has no characters usable in a slug", errs.ErrInvalidArgument)
	}
	candidate := base
	for i := 2; i <= maxSlugAttempts+1; i++ {
		exists, err := s.storage.SlugExists(ctx, candidate, excludeID)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
	return "", errs.ErrProductSlugConflict
}

// syncFamily re-derives the family head and returns its id ("" for an empty
// family). With a source member, its category, variant axes and featured flag
// are copied to every other member first.
func (s *Service) syncFamily(ctx context.Context, familyID string, source *entities.Product) (string, error) {
	members, err := s.familyMembers(ctx, familyID)
	if err != nil {
		return "", err
	}
	if len(members) == 0 {
		return "", nil
	}

	if source != nil {
		for _, m := range members {
			if m.ID == source.ID || (m.Category == source.Category && slices.Equal(m.VariantAxes, source.VariantAxes) && m.Featured == source.Featured) {
				continue
			}
			oldEtag := m.Etag
			m.Category = source.Category
			m.VariantAxes = slices.Clone(source.VariantAxes)
			m.Featured = source.Featured
			m.BeforeUpdate()
			if err := s.storage.Update(ctx, m, oldEtag); err != nil {
				return "", coreerrs.Wrapf(err, "propagate family fields to %s", m.ID)
			}
		}
	}

	head := familyHead(members)
	if err := s.storage.SetFamilyHead(ctx, familyID, head.ID); err != nil {
		return "", err
	}
	return head.ID, nil
}

func (s *Service) familyMembers(ctx context.Context, familyID string) ([]*entities.Product, error) {
	page, err := s.storage.List(ctx, &entities.ProductsList{
		FamilyIDs:  []string{familyID},
		Sort:       entities.ProductsListSort{Field: entities.ProductsListSortFieldSortPosition},
		Pagination: entities.ListPagination{Limit: maxFamilySize},
	})
	if err != nil {
		return nil, err
	}
	return page.Items, nil
}

// familyHead picks the member the catalog lists: published first, then the
// lowest sort position, oldest, and id as a stable tie-break.
func familyHead(members []*entities.Product) *entities.Product {
	return slices.MinFunc(members, func(a, b *entities.Product) int {
		if a.Published != b.Published {
			if a.Published {
				return -1
			}
			return 1
		}
		return cmp.Or(
			cmp.Compare(a.SortPosition, b.SortPosition),
			a.CreatedAt.Compare(b.CreatedAt),
			cmp.Compare(a.ID, b.ID),
		)
	})
}

func familyOf(p *entities.Product) string {
	if !p.InFamily() {
		return ""
	}
	return *p.FamilyID
}

// validateAxes rejects the body color as a variant axis: colors do not
// change the price or the SKU, so one product lists them all in its
// "Boja" detail ("crna, bela") instead of a variant per color.
func validateAxes(axes []string) error {
	for _, a := range axes {
		if strings.EqualFold(a, sku.LabelColor) {
			return fmt.Errorf("%w: variant_axes: %q is a product detail, not a variant axis", errs.ErrInvalidArgument, sku.LabelColor)
		}
	}
	return nil
}

// cleanAxes trims labels and drops blanks and duplicates, keeping order.
func cleanAxes(axes []string) []string {
	out := make([]string, 0, len(axes))
	for _, a := range axes {
		a = strings.TrimSpace(a)
		if a != "" && !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	return out
}
