package entities

import (
	"time"

	"github.com/google/uuid"

	"github.com/altessa-s/go-atlas/domain/converter"
)

// OrderStatus is int32-aligned with tomlights.types.order.OrderStatus.
type OrderStatus int32

const (
	OrderStatusUnspecified OrderStatus = iota
	OrderStatusCreated
	OrderStatusFinished
)

// OrderItem is one line; ProductName and UnitPriceAmount are snapshots.
type OrderItem struct {
	ProductID       string
	ProductName     string
	Quantity        int64
	UnitPriceAmount int64
	LineTotalAmount int64
}

// Order is an internal sales-log entry, not a checkout.
type Order struct {
	ID string
	// Number is "YYYY-NNNN", assigned by storage on Insert from OrderedAt's year.
	Number string
	// OrderedAt is midnight Europe/Belgrade of the order date, in UTC.
	OrderedAt   time.Time
	Status      OrderStatus
	FinishedAt  *time.Time
	Customer    string
	Items       []OrderItem
	TotalAmount int64
	Note        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time // nil = active
	Etag        string
}

// OrderNew creates an Order with a fresh ID, timestamps, and etag.
func OrderNew(init ...func(*Order)) *Order {
	o := &Order{ID: uuid.NewString(), Status: OrderStatusCreated}
	if len(init) > 0 {
		init[0](o)
	}
	o.UpdateTimestamps()
	o.UpdateEtag()
	return o
}

func (o *Order) UpdateTimestamps() {
	now := time.Now().UTC()
	o.UpdatedAt = now
	if o.CreatedAt.IsZero() {
		o.CreatedAt = now
	}
}

func (o *Order) UpdateEtag() { o.Etag = uuid.NewString() }

func (o *Order) BeforeUpdate() {
	o.UpdateTimestamps()
	o.UpdateEtag()
}

// SetItems replaces the lines and recomputes line and order totals.
func (o *Order) SetItems(items []OrderItem) {
	o.TotalAmount = 0
	for i := range items {
		items[i].LineTotalAmount = items[i].Quantity * items[i].UnitPriceAmount
		o.TotalAmount += items[i].LineTotalAmount
	}
	o.Items = items
}

// SetStatus moves the order to status, stamping or clearing FinishedAt.
func (o *Order) SetStatus(status OrderStatus) {
	if o.Status == status {
		return
	}
	o.Status = status
	if status == OrderStatusFinished {
		now := time.Now().UTC()
		o.FinishedAt = &now
		return
	}
	o.FinishedAt = nil
}

// OrderItemInput is one requested line. A nil UnitPriceAmount means the
// product's effective price on the order date.
type OrderItemInput struct {
	ProductID       string `normalize:"trim"`
	Quantity        int64
	UnitPriceAmount *int64
}

// OrderCreate is the Create input. Lines are snapshotted by the service, so
// there is no Merge onto a fresh Order.
type OrderCreate struct {
	OrderedAt *time.Time
	Customer  string `normalize:"trim"`
	Items     []OrderItemInput
	Note      string `normalize:"trim"`
}

// OrderUpdate is the Update input. Nil fields mean "leave unchanged"; Items
// is a full replacement when non-nil.
type OrderUpdate struct {
	ID        string `normalize:"trim"`
	OrderedAt *time.Time
	Customer  *string `normalize:"trim"`
	Items     []OrderItemInput
	Note      *string `normalize:"trim"`
	Status    *OrderStatus
	Etag      *string `normalize:"trim,nil_on_empty"`
}

// OrderDelete is the Delete input.
type OrderDelete struct {
	ID   string  `normalize:"trim"`
	Etag *string `normalize:"trim,nil_on_empty"`
}

// OrdersListSortField is int32-aligned with OrdersListRequest.Sort.Field.
type OrdersListSortField int32

const (
	OrdersListSortFieldOrderedAt OrdersListSortField = iota
	OrdersListSortFieldCreatedAt
	OrdersListSortFieldNumber
)

type OrdersListSort struct {
	Field     OrdersListSortField
	Direction SortDirection
}

// OrdersList is the single List input.
type OrdersList struct {
	Statuses          []OrderStatus
	ProductIDs        []string
	SearchQuery       *string `normalize:"trim,nil_on_empty"`
	OrderedAt         *PeriodFilter
	Sort              OrdersListSort
	Pagination        ListPagination
	IncludeTotalCount bool
}

// OrdersPage is a List result plus the sum of TotalAmount over every order
// matching the filter (all pages).
type OrdersPage struct {
	List[Order]
	SumTotalAmount int64
}

// Merge applies the plain scalar fields; Items, OrderedAt and Status need
// service logic (snapshots, day normalization, FinishedAt) and are skipped.
func (u *OrderUpdate) Merge(dst *Order) *Order {
	if u == nil || dst == nil {
		return dst
	}
	converter.Convert(u, dst,
		converter.WithIgnoreNilValues(),
		converter.WithIgnoreFields("Items", "OrderedAt", "Status"),
	)
	return dst
}
