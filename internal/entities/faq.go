package entities

import (
	"time"

	"github.com/google/uuid"

	"github.com/altessa-s/go-atlas/domain/converter"
)

// Faq is a frequently asked question with its answer: an internal answer
// base for consulting customers, kept in SortPosition order (admin only).
type Faq struct {
	ID           string
	Question     string
	Answer       string // plain text; blank lines separate paragraphs
	SortPosition int32
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time // nil = active
	Etag         string     // OCC token; rolled on every write
}

// FaqNew creates a Faq with a fresh ID, timestamps, and etag.
func FaqNew() *Faq {
	f := &Faq{ID: uuid.NewString()}
	f.BeforeUpdate()
	return f
}

// BeforeUpdate stamps UpdatedAt (and CreatedAt once) and rolls the etag.
func (f *Faq) BeforeUpdate() {
	now := time.Now().UTC()
	f.UpdatedAt = now
	if f.CreatedAt.IsZero() {
		f.CreatedAt = now
	}
	f.Etag = uuid.NewString()
}

// FaqCreate is the Create input.
type FaqCreate struct {
	Question     string `normalize:"trim"`
	Answer       string `normalize:"trim"`
	SortPosition int32
}

func (c *FaqCreate) Merge(dst *Faq) *Faq {
	if c == nil || dst == nil {
		return dst
	}
	converter.Convert(c, dst, converter.WithIgnoreNilValues())
	return dst
}

// FaqUpdate is the Update input. Nil fields mean "leave unchanged".
type FaqUpdate struct {
	ID           string  `normalize:"trim"`
	Question     *string `normalize:"trim"`
	Answer       *string `normalize:"trim"`
	SortPosition *int32
	Etag         *string `normalize:"trim,nil_on_empty"` // client OCC precondition
}

func (u *FaqUpdate) Merge(dst *Faq) *Faq {
	if u == nil || dst == nil {
		return dst
	}
	converter.Convert(u, dst, converter.WithIgnoreNilValues())
	return dst
}

// FaqDelete is the Delete input.
type FaqDelete struct {
	ID   string  `normalize:"trim"`
	Etag *string `normalize:"trim,nil_on_empty"`
}

// FaqsListSortField is int32-aligned with FaqsListRequest.Sort.Field.
type FaqsListSortField int32

const (
	FaqsListSortFieldSortPosition FaqsListSortField = iota
	FaqsListSortFieldCreatedAt
)

type FaqsListSort struct {
	Field     FaqsListSortField
	Direction SortDirection
}

// FaqsList is the single List input.
type FaqsList struct {
	// SearchQuery matches questions containing every word of it, ignoring
	// case and Serbian diacritics (see package searchtext).
	SearchQuery       *string `normalize:"trim,nil_on_empty"`
	Sort              FaqsListSort
	Pagination        ListPagination
	IncludeTotalCount bool
}
