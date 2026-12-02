// Package price implements the price.Service interface.
package price

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/altessa-s/go-atlas/domain/normalizer"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/services/svclog"
	"github.com/kitdoo/tomlights/internal/storages/pricerecords"

	slogx "github.com/altessa-s/go-atlas/observability/slog"
	pricesvc "github.com/kitdoo/tomlights/internal/services/price"
)

// startsAtTolerance absorbs the admin form's minute precision and clock
// skew: a start up to this far in the past means "now". Anything earlier is
// rejected, so a record never starts before it was created and the price
// history (the 30-day lowest price, past orders) cannot be rewritten.
const startsAtTolerance = time.Minute

// DefaultLowestPriceWindow is the look-back for the lowest price shown next
// to a discount (Serbian consumer protection / EU Omnibus: 30 days).
const DefaultLowestPriceWindow = 30 * 24 * time.Hour

var _ pricesvc.Service = (*Service)(nil)

// Service is the price.Service implementation.
type Service struct {
	storage  pricerecords.Storage
	products pricesvc.ProductGetter
	window   time.Duration
	logger   *slog.Logger
}

// New builds a Service; window <= 0 falls back to DefaultLowestPriceWindow.
func New(storage pricerecords.Storage, products pricesvc.ProductGetter, window time.Duration) *Service {
	if window <= 0 {
		window = DefaultLowestPriceWindow
	}
	return &Service{
		storage:  storage,
		products: products,
		window:   window,
		logger:   slog.Default().With(slogx.Module("service:price")),
	}
}

func (s *Service) Create(ctx context.Context, in *entities.PriceRecordCreate) (_ *entities.PriceRecord, err error) {
	defer svclog.OnError(ctx, s.logger, "create price record", &err, slog.String("productId", in.ProductID))
	_ = normalizer.Normalize(in) //nolint:errcheck

	if _, err = s.products.Get(ctx, in.ProductID); err != nil {
		return nil, err
	}

	now := time.Now().UTC().Truncate(time.Second)
	startsAt, err := startOf(in.StartsAt, now)
	if err != nil {
		return nil, err
	}

	var rec *entities.PriceRecord
	switch in.Kind {
	case entities.PriceKindRegular:
		rec, err = s.newRegular(in, startsAt)
	case entities.PriceKindDiscount:
		rec, err = s.newDiscount(ctx, in, startsAt)
	default:
		err = fmt.Errorf("%w: unknown price kind", errs.ErrInvalidArgument)
	}
	if err != nil {
		return nil, err
	}

	if err := s.storage.Insert(ctx, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

// startOf is the record's start: now when absent or within
// startsAtTolerance before now, the requested time when in the future.
func startOf(requested *time.Time, now time.Time) (time.Time, error) {
	if requested == nil {
		return now, nil
	}
	at := requested.UTC()
	if at.Before(now.Add(-startsAtTolerance)) {
		return time.Time{}, errs.ErrPriceStartsInPast
	}
	if at.Before(now) {
		return now, nil
	}
	return at, nil
}

func (s *Service) newRegular(in *entities.PriceRecordCreate, startsAt time.Time) (*entities.PriceRecord, error) {
	if in.PriceAmount == nil {
		return nil, fmt.Errorf("%w: priceAmount is required for a regular price", errs.ErrInvalidArgument)
	}
	if in.DiscountPercentage != nil || in.EndsAt != nil {
		return nil, fmt.Errorf("%w: discountPercentage and endsAt apply to discounts only", errs.ErrInvalidArgument)
	}
	return entities.PriceRecordNew(func(r *entities.PriceRecord) {
		r.ProductID = in.ProductID
		r.Kind = entities.PriceKindRegular
		r.PriceAmount = *in.PriceAmount
		r.StartsAt = startsAt
	}), nil
}

func (s *Service) newDiscount(ctx context.Context, in *entities.PriceRecordCreate, startsAt time.Time) (*entities.PriceRecord, error) {
	if (in.PriceAmount == nil) == (in.DiscountPercentage == nil) {
		return nil, fmt.Errorf("%w: a discount takes exactly one of discountPercentage or priceAmount", errs.ErrInvalidArgument)
	}
	var endsAt *time.Time
	if in.EndsAt != nil {
		e := in.EndsAt.UTC()
		if !e.After(startsAt) {
			return nil, fmt.Errorf("%w: endsAt must be after startsAt", errs.ErrInvalidArgument)
		}
		endsAt = &e
	}

	existing, err := s.storage.Find(ctx, &entities.PriceRecordsFind{ProductIDs: []string{in.ProductID}})
	if err != nil {
		return nil, err
	}
	base := regularAt(existing, startsAt)
	if base == nil {
		return nil, errs.ErrPriceNoRegularPrice
	}
	for _, r := range existing {
		if r.Kind == entities.PriceKindDiscount && overlaps(startsAt, endsAt, r.StartsAt, r.EndsAt) {
			return nil, errs.ErrPriceDiscountOverlap
		}
	}

	var final int64
	var pct int32
	if in.DiscountPercentage != nil {
		pct = *in.DiscountPercentage
		final = discountFromPercentage(base.PriceAmount, pct)
	} else {
		final = *in.PriceAmount
		if final >= base.PriceAmount {
			return nil, fmt.Errorf("%w: final price must be below the regular price", errs.ErrPriceInvalidDiscount)
		}
		pct = percentageFromFinal(base.PriceAmount, final)
	}
	if final <= 0 || final >= base.PriceAmount || pct < 1 || pct > 99 {
		return nil, errs.ErrPriceInvalidDiscount
	}

	return entities.PriceRecordNew(func(r *entities.PriceRecord) {
		r.ProductID = in.ProductID
		r.Kind = entities.PriceKindDiscount
		r.PriceAmount = final
		r.DiscountPercentage = pct
		r.StartsAt = startsAt
		r.EndsAt = endsAt
	}), nil
}

func (s *Service) Delete(ctx context.Context, in *entities.PriceRecordDelete) (err error) {
	defer svclog.OnError(ctx, s.logger, "delete price record", &err, slog.String("id", in.ID))
	_ = normalizer.Normalize(in) //nolint:errcheck

	r, err := s.storage.Get(ctx, in.ID)
	if err != nil {
		return err
	}
	if in.Etag != nil && *in.Etag != r.Etag {
		return errs.ErrStaleEntity
	}
	now := time.Now().UTC()
	if !r.StartsAt.After(now) {
		return errs.ErrPriceRecordStarted
	}
	oldEtag := r.Etag
	r.DeletedAt = &now
	r.BeforeUpdate()
	if err := s.storage.SoftDelete(ctx, &entities.SoftDelete{
		ID: r.ID, Etag: oldEtag,
		NewUpdatedAt: *r.DeletedAt, NewEtag: r.Etag,
	}); err != nil {
		return err
	}
	return nil
}

func (s *Service) List(ctx context.Context, in *entities.PriceRecordsList) (_ *entities.List[entities.PriceRecord], err error) {
	defer svclog.OnError(ctx, s.logger, "list price records", &err, slog.String("productId", in.ProductID))
	_ = normalizer.Normalize(in) //nolint:errcheck
	return s.storage.List(ctx, in)
}

func (s *Service) Resolve(ctx context.Context, productIDs []string, at time.Time) (_ map[string]*entities.PriceQuote, err error) {
	defer svclog.OnError(ctx, s.logger, "resolve prices", &err, slog.Int("products", len(productIDs)))
	out := make(map[string]*entities.PriceQuote, len(productIDs))
	if len(productIDs) == 0 {
		return out, nil
	}
	records, err := s.storage.Find(ctx, &entities.PriceRecordsFind{ProductIDs: productIDs, StartsBefore: &at})
	if err != nil {
		return nil, err
	}
	byProduct := make(map[string][]*entities.PriceRecord, len(productIDs))
	for _, r := range records {
		byProduct[r.ProductID] = append(byProduct[r.ProductID], r)
	}
	for id, recs := range byProduct {
		if q := computeQuote(id, recs, at, s.window); q != nil {
			out[id] = q
		}
	}
	return out, nil
}
