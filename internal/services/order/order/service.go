// Package order implements the order.Service interface.
package order

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/altessa-s/go-atlas/domain/normalizer"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/pkg/bizdate"
	"github.com/kitdoo/tomlights/internal/services/svclog"
	"github.com/kitdoo/tomlights/internal/storages/orders"

	slogx "github.com/altessa-s/go-atlas/observability/slog"
	ordersvc "github.com/kitdoo/tomlights/internal/services/order"
)

var _ ordersvc.Service = (*Service)(nil)

// Service is the order.Service implementation.
type Service struct {
	storage  orders.Storage
	products ordersvc.ProductGetter
	prices   ordersvc.PriceResolver
	logger   *slog.Logger
}

// New builds a Service.
func New(storage orders.Storage, products ordersvc.ProductGetter, prices ordersvc.PriceResolver) *Service {
	return &Service{
		storage:  storage,
		products: products,
		prices:   prices,
		logger:   slog.Default().With(slogx.Module("service:order")),
	}
}

func (s *Service) Create(ctx context.Context, in *entities.OrderCreate) (_ *entities.Order, err error) {
	defer svclog.OnError(ctx, s.logger, "create order", &err, slog.String("customer", in.Customer))
	_ = normalizer.Normalize(in) //nolint:errcheck

	orderedAt := time.Now()
	if in.OrderedAt != nil {
		orderedAt = *in.OrderedAt
	}
	orderedAt = bizdate.StartOfDay(orderedAt)

	items, err := s.buildItems(ctx, in.Items, nil, orderedAt)
	if err != nil {
		return nil, err
	}

	o := entities.OrderNew(func(o *entities.Order) {
		o.OrderedAt = orderedAt
		o.Customer = in.Customer
		o.Note = in.Note
	})
	o.SetItems(items)

	// MongoDB runs standalone (no transactions): a failed insert after the
	// counter increment leaves a gap in the numbering.
	if o.Number, err = s.storage.NextNumber(ctx, bizdate.Year(orderedAt)); err != nil {
		return nil, err
	}
	if err := s.storage.Insert(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

func (s *Service) Get(ctx context.Context, id string) (_ *entities.Order, err error) {
	defer svclog.OnError(ctx, s.logger, "get order", &err, slog.String("id", id))
	return s.storage.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, in *entities.OrderUpdate) (_ *entities.Order, err error) {
	defer svclog.OnError(ctx, s.logger, "update order", &err, slog.String("id", in.ID))
	_ = normalizer.Normalize(in) //nolint:errcheck

	o, err := s.storage.Get(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	if in.Etag != nil && *in.Etag != o.Etag {
		return nil, errs.ErrStaleEntity
	}
	oldEtag := o.Etag

	in.Merge(o)
	if in.OrderedAt != nil {
		o.OrderedAt = bizdate.StartOfDay(*in.OrderedAt)
	}
	if in.Items != nil {
		if len(in.Items) == 0 {
			return nil, fmt.Errorf("%w: an order needs at least one item", errs.ErrInvalidArgument)
		}
		items, err := s.buildItems(ctx, in.Items, o.Items, o.OrderedAt)
		if err != nil {
			return nil, err
		}
		o.SetItems(items)
	}
	if in.Status != nil {
		o.SetStatus(*in.Status)
	}

	o.BeforeUpdate()
	if err := s.storage.Update(ctx, o, oldEtag); err != nil {
		return nil, err
	}
	return o, nil
}

func (s *Service) Delete(ctx context.Context, in *entities.OrderDelete) (err error) {
	defer svclog.OnError(ctx, s.logger, "delete order", &err, slog.String("id", in.ID))
	_ = normalizer.Normalize(in) //nolint:errcheck

	o, err := s.storage.Get(ctx, in.ID)
	if err != nil {
		return err
	}
	if in.Etag != nil && *in.Etag != o.Etag {
		return errs.ErrStaleEntity
	}
	oldEtag := o.Etag
	now := time.Now().UTC()
	o.DeletedAt = &now
	o.BeforeUpdate()
	if err := s.storage.SoftDelete(ctx, &entities.SoftDelete{
		ID: o.ID, Etag: oldEtag,
		NewUpdatedAt: *o.DeletedAt, NewEtag: o.Etag,
	}); err != nil {
		return err
	}
	return nil
}

func (s *Service) List(ctx context.Context, in *entities.OrdersList) (_ *entities.OrdersPage, err error) {
	defer svclog.OnError(ctx, s.logger, "list orders", &err)
	_ = normalizer.Normalize(in) //nolint:errcheck

	list, err := s.storage.List(ctx, in)
	if err != nil {
		return nil, err
	}
	sum, err := s.storage.SumTotalAmount(ctx, in)
	if err != nil {
		return nil, err
	}
	return &entities.OrdersPage{List: *list, SumTotalAmount: sum}, nil
}

// buildItems turns requested lines into snapshotted order items. A line for a
// product already on the order keeps its name and unit price unless a new
// price is given; a new line needs an active product and takes the price in
// effect on the order date unless one is given.
func (s *Service) buildItems(
	ctx context.Context, inputs []entities.OrderItemInput, existing []entities.OrderItem, orderedAt time.Time,
) ([]entities.OrderItem, error) {
	known := make(map[string]entities.OrderItem, len(existing))
	for _, it := range existing {
		if _, ok := known[it.ProductID]; !ok {
			known[it.ProductID] = it
		}
	}

	items := make([]entities.OrderItem, len(inputs))
	var unpriced []string
	for i, in := range inputs {
		if in.Quantity <= 0 {
			return nil, fmt.Errorf("%w: quantity must be positive", errs.ErrInvalidArgument)
		}
		item := entities.OrderItem{ProductID: in.ProductID, Quantity: in.Quantity}
		if prev, ok := known[in.ProductID]; ok {
			item.ProductName = prev.ProductName
			item.UnitPriceAmount = prev.UnitPriceAmount
		} else {
			p, err := s.products.Get(ctx, in.ProductID)
			if err != nil {
				return nil, err
			}
			item.ProductName = p.DisplayName() // "Spot S · 20 W" for a variant
			if in.UnitPriceAmount == nil {
				unpriced = append(unpriced, in.ProductID)
			}
		}
		if in.UnitPriceAmount != nil {
			item.UnitPriceAmount = *in.UnitPriceAmount
		}
		items[i] = item
	}

	if len(unpriced) == 0 {
		return items, nil
	}
	quotes, err := s.prices.Resolve(ctx, unpriced, bizdate.PricingMoment(orderedAt, time.Now()))
	if err != nil {
		return nil, err
	}
	for i, in := range inputs {
		if _, ok := known[in.ProductID]; ok || in.UnitPriceAmount != nil {
			continue
		}
		q, ok := quotes[in.ProductID]
		if !ok {
			return nil, fmt.Errorf("%w: %s", errs.ErrOrderItemPriceMissing, items[i].ProductName)
		}
		items[i].UnitPriceAmount = q.PriceAmount
	}
	return items, nil
}
