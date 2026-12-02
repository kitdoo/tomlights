package entities

import (
	"time"

	"github.com/google/uuid"
)

// PriceKind is int32-aligned with tomlights.types.price.PriceKind.
type PriceKind int32

const (
	PriceKindUnspecified PriceKind = iota
	PriceKindRegular
	PriceKindDiscount
)

// PriceRecord is an immutable price entry for a product. A regular record is
// in effect from StartsAt until a newer regular record starts; a discount is
// in effect from StartsAt until EndsAt (nil = open-ended).
type PriceRecord struct {
	ID        string
	ProductID string
	Kind      PriceKind
	// PriceAmount is the final price of this record in basis points (VAT incl.).
	PriceAmount        int64
	DiscountPercentage int32
	StartsAt           time.Time
	EndsAt             *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time // nil = active; only a not-yet-started record is ever deleted
	Etag               string
}

// PriceRecordNew creates a PriceRecord with a fresh ID, timestamps, and etag.
func PriceRecordNew(init ...func(*PriceRecord)) *PriceRecord {
	r := &PriceRecord{ID: uuid.NewString()}
	if len(init) > 0 {
		init[0](r)
	}
	r.UpdateTimestamps()
	r.UpdateEtag()
	return r
}

func (r *PriceRecord) UpdateTimestamps() {
	now := time.Now().UTC()
	r.UpdatedAt = now
	if r.CreatedAt.IsZero() {
		r.CreatedAt = now
	}
}

func (r *PriceRecord) UpdateEtag() { r.Etag = uuid.NewString() }

func (r *PriceRecord) BeforeUpdate() {
	r.UpdateTimestamps()
	r.UpdateEtag()
}

// ActiveAt reports whether r is in effect at t.
func (r *PriceRecord) ActiveAt(t time.Time) bool {
	if r.StartsAt.After(t) {
		return false
	}
	return r.Kind != PriceKindDiscount || r.EndsAt == nil || t.Before(*r.EndsAt)
}

// PriceRecordCreate is the Create input. A regular record needs PriceAmount;
// a discount needs exactly one of DiscountPercentage or PriceAmount (the
// final price). The service fills the other from the regular price.
type PriceRecordCreate struct {
	ProductID          string `normalize:"trim"`
	Kind               PriceKind
	PriceAmount        *int64
	DiscountPercentage *int32
	StartsAt           *time.Time
	EndsAt             *time.Time
}

// PriceRecordDelete is the Delete input.
type PriceRecordDelete struct {
	ID   string  `normalize:"trim"`
	Etag *string `normalize:"trim,nil_on_empty"`
}

// PriceRecordsListSortField is int32-aligned with PriceRecordsListRequest.Sort.Field.
type PriceRecordsListSortField int32

const (
	PriceRecordsListSortFieldCreatedAt PriceRecordsListSortField = iota
	PriceRecordsListSortFieldStartsAt
)

type PriceRecordsListSort struct {
	Field     PriceRecordsListSortField
	Direction SortDirection
}

// PriceRecordsList is the single List input; ProductID is the scope.
type PriceRecordsList struct {
	ProductID         string `normalize:"trim"`
	Kinds             []PriceKind
	StartsAt          *PeriodFilter
	Sort              PriceRecordsListSort
	Pagination        ListPagination
	IncludeTotalCount bool
}

// PriceRecordsFind selects every active record of the given products,
// unpaginated, for price computation.
type PriceRecordsFind struct {
	ProductIDs []string
	Kinds      []PriceKind
	// StartsBefore, when set, keeps only records with StartsAt <= StartsBefore.
	StartsBefore *time.Time
}

// PriceQuote is a product's computed price at a point in time. The discount
// fields are set only while a discount is active.
type PriceQuote struct {
	ProductID          string
	PriceAmount        int64
	OldPriceAmount     *int64
	DiscountPercentage *int32
	// LowestPrice30dAmount is the lowest effective price in the window
	// before the active discount started.
	LowestPrice30dAmount *int64
	DiscountEndsAt       *time.Time
}
